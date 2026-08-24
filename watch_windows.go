//go:build windows

package main

// The places that are particular to Windows.
//
// The registry is read through advapi32 rather than through a package,
// which keeps this building from nothing but a compiler. Only four keys are
// opened, all with read access, and they are the four that decide what runs
// when the machine starts. Nothing here can write to the registry: the call
// that would do that is not bound.

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

func forThisSystem(home string) []Place {
	at := func(parts ...string) string {
		return filepath.Join(append([]string{home}, parts...)...)
	}
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = at("AppData", "Roaming")
	}
	systemRoot := os.Getenv("SystemRoot")
	if systemRoot == "" {
		systemRoot = `C:\Windows`
	}

	return []Place{
		// Anything dropped in here starts when you log in.
		{filepath.Join(appData, "Microsoft", "Windows", "Start Menu",
			"Programs", "Startup"), AFolder, "starts when you log in", Opens},

		// PowerShell runs its profile before anything you type.
		{filepath.Join(home, "Documents", "WindowsPowerShell",
			"Microsoft.PowerShell_profile.ps1"), AFile,
			"runs every time you open PowerShell", Opens},
		{filepath.Join(home, "Documents", "PowerShell",
			"Microsoft.PowerShell_profile.ps1"), AFile,
			"runs every time you open PowerShell", Opens},

		// A name pointing somewhere it did not point before.
		{filepath.Join(systemRoot, "System32", "drivers", "etc", "hosts"), AFile,
			"decides where a name resolves to", Opens},

		// Scheduled jobs, which run whether anybody is at the machine.
		{filepath.Join(systemRoot, "System32", "Tasks"), AFolder,
			"runs on a schedule", Opens},
	}
}

func takeValues(s *Snapshot) {
	s.Values["PATH"] = os.Getenv("PATH")
	for name, entries := range runKeys(s) {
		for value, data := range entries {
			s.Values["registry:"+name+`\`+value] = data
		}
	}
}

// The four keys that decide what starts with Windows.
var startupKeys = []struct {
	root uintptr
	path string
	name string
}{
	{hkeyCurrentUser, `Software\Microsoft\Windows\CurrentVersion\Run`, `HKCU\...\Run`},
	{hkeyCurrentUser, `Software\Microsoft\Windows\CurrentVersion\RunOnce`, `HKCU\...\RunOnce`},
	{hkeyLocalMachine, `Software\Microsoft\Windows\CurrentVersion\Run`, `HKLM\...\Run`},
	{hkeyLocalMachine, `Software\Microsoft\Windows\CurrentVersion\RunOnce`, `HKLM\...\RunOnce`},
}

func runKeys(s *Snapshot) map[string]map[string]string {
	out := map[string]map[string]string{}
	for _, key := range startupKeys {
		values, err := readValues(key.root, key.path)
		if err != nil {
			// A key that is not there is normal. One that refuses to open
			// is a hole in the snapshot and has to be said.
			if err != errNotThere {
				s.miss("registry " + key.name)
			}
			continue
		}
		out[key.name] = values
	}
	return out
}

// ---- the small part of advapi32 this needs ----------------------------

const (
	hkeyCurrentUser  = uintptr(0x80000001)
	hkeyLocalMachine = uintptr(0x80000002)

	keyRead           = 0x20019
	errorMore         = 234
	errorNoMore       = 259
	errorFileNotFound = 2
)

var errNotThere = syscall.Errno(errorFileNotFound)

var (
	advapi32     = syscall.NewLazyDLL("advapi32.dll")
	regOpenKeyEx = advapi32.NewProc("RegOpenKeyExW")
	regEnumValue = advapi32.NewProc("RegEnumValueW")
	regCloseKey  = advapi32.NewProc("RegCloseKey")
)

// readValues lists the values under one key. Read access only: the calls
// that create or set a value are deliberately not bound in this file.
func readValues(root uintptr, path string) (map[string]string, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}

	var handle syscall.Handle
	ret, _, _ := regOpenKeyEx.Call(root, uintptr(unsafe.Pointer(name)), 0,
		keyRead, uintptr(unsafe.Pointer(&handle)))
	if ret != 0 {
		return nil, syscall.Errno(ret)
	}
	defer regCloseKey.Call(uintptr(handle))

	out := map[string]string{}
	for index := 0; ; index++ {
		// The names and the data are both short here: these are command
		// lines, not files.
		nameBuffer := make([]uint16, 1024)
		dataBuffer := make([]uint16, 8192)
		nameLength := uint32(len(nameBuffer))
		dataLength := uint32(len(dataBuffer) * 2)
		var kind uint32

		ret, _, _ := regEnumValue.Call(uintptr(handle), uintptr(index),
			uintptr(unsafe.Pointer(&nameBuffer[0])),
			uintptr(unsafe.Pointer(&nameLength)), 0,
			uintptr(unsafe.Pointer(&kind)),
			uintptr(unsafe.Pointer(&dataBuffer[0])),
			uintptr(unsafe.Pointer(&dataLength)))

		switch ret {
		case 0:
		case errorNoMore:
			return out, nil
		case errorMore:
			continue // a value too big for the buffer, which is not a command line
		default:
			return out, nil
		}

		valueName := syscall.UTF16ToString(nameBuffer[:nameLength])
		// Only the string kinds carry something that runs. REG_SZ is 1 and
		// REG_EXPAND_SZ is 2.
		if kind != 1 && kind != 2 {
			continue
		}
		out[valueName] = syscall.UTF16ToString(dataBuffer[:dataLength/2])
	}
}
