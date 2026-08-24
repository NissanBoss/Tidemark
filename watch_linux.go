//go:build linux

package main

// The places that are particular to Linux.

import (
	"os"
	"path/filepath"
)

func forThisSystem(home string) []Place {
	at := func(parts ...string) string {
		return filepath.Join(append([]string{home}, parts...)...)
	}

	return []Place{
		// Anything dropped in here starts when the desktop does.
		{at(".config", "autostart"), AFolder, "starts when you log in to the desktop", Opens},
		{at(".config", "systemd", "user"), AFolder, "a service that starts on its own", Opens},
		{at(".local", "share", "systemd", "user"), AFolder, "a service that starts on its own", Opens},

		// Jobs that run whether anybody is at the machine or not.
		{"/etc/cron.d", AFolder, "runs on a schedule, as root", Opens},
		{at(".config", "cron"), AFolder, "runs on a schedule", Opens},
		{"/etc/systemd/system", AFolder, "a system service that starts on its own", Opens},

		// A name pointing somewhere it did not point before.
		{"/etc/hosts", AFile, "decides where a name resolves to", Opens},
		{"/etc/resolv.conf", AFile, "decides who answers your name lookups", Narrows},

		// Where installers put things they want on your PATH.
		{"/usr/local/bin", AFolder, "a folder on your PATH", Narrows},
	}
}

func takeValues(s *Snapshot) {
	s.Values["PATH"] = os.Getenv("PATH")
	s.Values["LD_PRELOAD"] = os.Getenv("LD_PRELOAD")
}
