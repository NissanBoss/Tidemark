//go:build darwin

package main

// The places that are particular to macOS.

import (
	"os"
	"path/filepath"
)

func forThisSystem(home string) []Place {
	at := func(parts ...string) string {
		return filepath.Join(append([]string{home}, parts...)...)
	}

	return []Place{
		// launchd is how anything starts itself on a Mac. An agent runs as
		// you when you log in; a daemon runs as root when the machine boots.
		{at("Library", "LaunchAgents"), AFolder, "starts when you log in", Opens},
		{"/Library/LaunchAgents", AFolder, "starts when anybody logs in", Opens},
		{"/Library/LaunchDaemons", AFolder, "starts as root when the machine boots", Opens},

		// A name pointing somewhere it did not point before.
		{"/etc/hosts", AFile, "decides where a name resolves to", Opens},

		// Where installers put things they want on your PATH.
		{"/usr/local/bin", AFolder, "a folder on your PATH", Narrows},
		{"/opt/homebrew/bin", AFolder, "a folder on your PATH", Narrows},
	}
}

func takeValues(s *Snapshot) {
	s.Values["PATH"] = os.Getenv("PATH")
	s.Values["DYLD_INSERT_LIBRARIES"] = os.Getenv("DYLD_INSERT_LIBRARIES")
}
