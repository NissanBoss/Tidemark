package main

// Turning a difference into an answer.
//
// The value of this program is not in noticing that a file changed. Any
// checksum does that. It is in saying what that particular file is for, so
// that "your .zshrc changed" becomes "something now runs every time you
// open a terminal, and here is the line".

import (
	"fmt"
	"sort"
	"strings"
)

func inspect(d *Diff, reveal bool) *Report {
	r := &Report{}

	// The places neither snapshot could read come first. Two snapshots
	// with the same hole in them agree perfectly about somewhere neither
	// looked, and a report that did not say so would be reassuring on the
	// strength of not having looked.
	for _, blind := range d.Blind {
		r.gap("Neither snapshot could read " + show(blind, reveal) +
			", so anything that happened there is not in this report. It " +
			"agrees with the earlier snapshot because both were blind to it, " +
			"not because nothing changed.")
	}

	if d.Before.System != d.After.System {
		r.gap("The earlier snapshot was taken on " + d.Before.System +
			" and this one on " + d.After.System + ". The two watch different " +
			"places, so most of what follows is the difference between two " +
			"lists rather than the difference between two moments.")
	}

	if d.empty() {
		r.add(Finding{
			Severity: Note,
			Title:    "Nothing changed in any of the places worth watching",
			Advice: "That is not the same as nothing having happened. This " +
				"watches the handful of places where a change gets something " +
				"run or gets somebody in; a program can write a great many " +
				"files without touching any of them.",
		})
		return r
	}

	checkFiles(d, r, reveal)
	checkValues(d, r, reveal)
	return r
}

func checkFiles(d *Diff, r *Report, reveal bool) {
	home := d.After.Home

	// Group by what the place is for, so that four shell profiles changing
	// is one finding rather than four.
	type group struct {
		why     string
		level   Severity
		changes []Change
	}
	groups := map[string]*group{}
	var order []string

	for _, c := range d.Changes {
		reason, level := why(home, c.Path)
		if reason == "" {
			reason = "changed"
		}
		g, found := groups[reason]
		if !found {
			g = &group{why: reason, level: level}
			groups[reason] = g
			order = append(order, reason)
		}
		g.changes = append(g.changes, c)
		// A file appearing where things run is worse than one being edited
		// there, and the loudest change sets the level for the group.
		if level > g.level {
			g.level = level
		}
	}
	sort.Strings(order)

	for _, reason := range order {
		g := groups[reason]
		lines := make([]string, 0, len(g.changes)*3)

		for _, c := range g.changes {
			lines = append(lines, "  "+describe(c)+" "+show(short(home, c.Path), reveal))
			for _, line := range trim(c.Added, 4) {
				lines = append(lines, "    + "+show(truncate(line, 54), reveal))
			}
			for _, line := range trim(c.Removed, 2) {
				lines = append(lines, "    - "+show(truncate(line, 54), reveal))
			}
		}

		r.add(Finding{
			Severity: g.level,
			Title:    strings.ToUpper(reason[:1]) + reason[1:],
			Lines:    atMost(lines, 18),
			Advice:   adviceFor(reason, g.changes),
		})
	}
}

// describe says what happened to one file in one word.
func describe(c Change) string {
	switch {
	case c.Appeared:
		return "appeared:"
	case c.Vanished:
		return "gone:    "
	}
	return "edited:  "
}

func adviceFor(reason string, changes []Change) string {
	appeared := 0
	for _, c := range changes {
		if c.Appeared {
			appeared++
		}
	}

	switch {
	case strings.Contains(reason, "log in to this machine as you"):
		return "A key added here can log in as you, from anywhere, without a " +
			"password, until somebody takes the line out again. If you did not " +
			"add it, this is the finding to act on before any of the others."
	// The startup cases come first, because "starts when you log in" also
	// contains "log in" and would otherwise be told it runs in a terminal.
	case strings.Contains(reason, "on a schedule"),
		strings.Contains(reason, "starts on its own"),
		strings.Contains(reason, "starts when"):
		return "This runs whether or not you are using the machine, and it will " +
			"keep running after you have forgotten what installed it. Worth " +
			"knowing what it is now rather than in a year."
	case strings.Contains(reason, "open a terminal"),
		strings.Contains(reason, "log in"),
		strings.Contains(reason, "non interactive"):
		return "Whatever was added here runs on its own, every time, before " +
			"anything you type. That is the cheapest way for something to stay " +
			"on a machine, and it is also how a great many installers legitimately " +
			"put themselves on your PATH. Read the line and decide which of the " +
			"two this was."
	case strings.Contains(reason, "name resolves"):
		return "An entry here sends a name somewhere other than where the rest " +
			"of the world sends it. That is how a development machine points at " +
			"a local server, and it is also how traffic gets quietly redirected."
	case strings.Contains(reason, "PATH"):
		if appeared > 0 {
			return "A new program in a folder on your PATH is one you can now run " +
				"by typing its name. If its name is the same as something you " +
				"already had, the one earlier in your PATH is the one that runs."
		}
		return "A program on your PATH was replaced. The name you type has not " +
			"changed and what it runs has."
	case strings.Contains(reason, "programs git runs"),
		strings.Contains(reason, "ssh goes"):
		return "This file can name other programs to run. That is what it is for, " +
			"and it is also why something that wants to run without being asked " +
			"finds it interesting."
	}
	return "Something changed here between the two snapshots."
}

func checkValues(d *Diff, r *Report, reveal bool) {
	if len(d.Values) == 0 {
		return
	}

	var path, registry, other []ValueChange
	for _, v := range d.Values {
		switch {
		case v.Name == "PATH":
			path = append(path, v)
		case strings.HasPrefix(v.Name, "registry:"):
			registry = append(registry, v)
		default:
			other = append(other, v)
		}
	}

	for _, v := range path {
		added, removed := lineDiff(splitPath(v.Before), splitPath(v.After))
		if len(added) == 0 && len(removed) == 0 {
			continue
		}
		lines := make([]string, 0, len(added)+len(removed))
		for _, entry := range added {
			lines = append(lines, "  + "+show(entry, reveal))
		}
		for _, entry := range removed {
			lines = append(lines, "  - "+show(entry, reveal))
		}
		r.add(Finding{
			Severity: Opens,
			Title:    "Your PATH is not what it was",
			Lines:    atMost(lines, 10),
			Advice: "PATH decides which program answers when you type a name, and " +
				"the folders are searched in order. A folder added at the front " +
				"gets asked first, so anything in it with a familiar name is what " +
				"runs when you type that name.",
		})
	}

	if len(registry) > 0 {
		lines := make([]string, 0, len(registry)*2)
		for _, v := range registry {
			name := strings.TrimPrefix(v.Name, "registry:")
			switch {
			case v.Before == "":
				lines = append(lines, "  appeared: "+show(name, reveal))
				lines = append(lines, "    + "+show(truncate(v.After, 54), reveal))
			case v.After == "":
				lines = append(lines, "  gone:     "+show(name, reveal))
			default:
				lines = append(lines, "  changed:  "+show(name, reveal))
				lines = append(lines, "    + "+show(truncate(v.After, 54), reveal))
			}
		}
		r.add(Finding{
			Severity: Opens,
			Title:    "Something was added to what starts with Windows",
			Lines:    atMost(lines, 14),
			Advice: "These keys are read when the machine starts and whatever is " +
				"in them runs. Legitimate software puts itself here, and so does " +
				"everything that wants to still be there tomorrow. The line " +
				"shows what will run.",
		})
	}

	for _, v := range other {
		r.add(Finding{
			Severity: Opens,
			Title:    v.Name + " was set",
			Lines: []string{
				"  before: " + show(orNothing(v.Before), reveal),
				"  after:  " + show(orNothing(v.After), reveal),
			},
			Advice: "This variable makes the system load a library into every " +
				"program that starts. There are honest uses for it and it is also " +
				"one of the oldest ways to make code run inside somebody else's " +
				"program.",
		})
	}
}

func orNothing(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(not set)"
	}
	return s
}

func splitPath(value string) []string {
	separator := ":"
	if strings.Contains(value, ";") {
		separator = ";"
	}
	var out []string
	for _, entry := range strings.Split(value, separator) {
		if entry = strings.TrimSpace(entry); entry != "" {
			out = append(out, entry)
		}
	}
	return out
}

// short takes the home directory off the front, because a path is easier to
// read as ~/.bashrc than in full and there is less of it to mask.
func short(home, path string) string {
	if home != "" && strings.HasPrefix(path, home) {
		return "~" + path[len(home):]
	}
	return path
}

func trim(lines []string, most int) []string {
	if len(lines) <= most {
		return lines
	}
	return append(lines[:most:most], fmt.Sprintf("and %d more lines", len(lines)-most))
}

func truncate(s string, width int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= width {
		return string(r)
	}
	return string(r[:width-3]) + "..."
}

// A line under the heading, so the reader knows what was compared.
func summary(d *Diff) string {
	gap := d.After.Taken.Sub(d.Before.Taken)
	switch {
	case gap < 0:
		return "the snapshots are the wrong way round"
	case gap.Hours() >= 48:
		return fmt.Sprintf("%d days apart", int(gap.Hours()/24))
	case gap.Hours() >= 2:
		return fmt.Sprintf("%d hours apart", int(gap.Hours()))
	case gap.Minutes() >= 2:
		return fmt.Sprintf("%d minutes apart", int(gap.Minutes()))
	}
	return fmt.Sprintf("%d seconds apart", int(gap.Seconds()))
}
