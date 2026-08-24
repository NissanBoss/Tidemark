package main

// The places worth watching.
//
// This list is the whole argument of the program. Something that recorded
// every file on the disk would notice ten thousand changes after an
// install, nearly all of them cache and log files nobody cares about, and
// the one line that matters would be lost in them.
//
// So the list is short and every entry earns its place by answering the
// same question: if something new appears here, does it get to run, or does
// it get somebody in?

import (
	"path/filepath"
	"runtime"
	"strings"
)

type Kind int

const (
	AFile Kind = iota
	AFolder
)

type Place struct {
	Path string
	Kind Kind
	// Why is what makes a change here worth reporting, written out so the
	// report can explain itself rather than just listing a path.
	Why string
	// Severity is how loud a change here should be.
	Level Severity
}

// The places every system has, in one form or another.
func common(home string) []Place {
	if home == "" {
		return nil
	}
	at := func(parts ...string) string {
		return filepath.Join(append([]string{home}, parts...)...)
	}

	return []Place{
		// Shell startup files. Anything written here runs every time a
		// terminal is opened, which is the cheapest persistence there is.
		{at(".bashrc"), AFile, "runs every time you open a terminal", Opens},
		{at(".bash_profile"), AFile, "runs every time you log in", Opens},
		{at(".bash_login"), AFile, "runs every time you log in", Opens},
		{at(".profile"), AFile, "runs every time you log in", Opens},
		{at(".zshrc"), AFile, "runs every time you open a terminal", Opens},
		{at(".zshenv"), AFile, "runs for every zsh, even non interactive ones", Opens},
		{at(".zprofile"), AFile, "runs every time you log in", Opens},
		{at(".config", "fish", "config.fish"), AFile, "runs every time you open a terminal", Opens},

		// ssh. A key appearing in authorized_keys is somebody being handed
		// the ability to log in as you, and it is the loudest thing here.
		{at(".ssh", "authorized_keys"), AFile, "says who can log in to this machine as you", Opens},
		{at(".ssh", "config"), AFile, "decides where ssh goes and what it hands over", Opens},

		// git runs programs on your behalf, and a config can name them.
		{at(".gitconfig"), AFile, "can name programs git runs for you", Opens},

		// Where a downloaded tool usually lands.
		{at(".local", "bin"), AFolder, "a folder on your PATH", Narrows},
		{at("bin"), AFolder, "a folder on your PATH", Narrows},
	}
}

// watched is everything to look at on this machine.
func watched(home string) []Place {
	places := append(common(home), forThisSystem(home)...)

	// The same path can be reached twice, through a link or through two
	// lists that overlap. Recording it twice would report it twice.
	seen := map[string]bool{}
	var out []Place
	for _, p := range places {
		key := strings.ToLower(p.Path)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, p)
	}
	return out
}

// why looks up what a path is for, so the report can explain a change
// rather than just naming a file.
func why(home, path string) (string, Severity) {
	for _, p := range watched(home) {
		if strings.EqualFold(p.Path, path) {
			return p.Why, p.Level
		}
		// A file found inside a watched folder inherits the folder's reason.
		if p.Kind == AFolder && strings.HasPrefix(strings.ToLower(path),
			strings.ToLower(p.Path)+string(filepath.Separator)) {
			return p.Why, p.Level
		}
	}
	return "", Narrows
}

func systemName() string {
	return runtime.GOOS
}

func join(parts ...string) string {
	return filepath.Join(parts...)
}
