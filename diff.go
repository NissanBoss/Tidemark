package main

// Comparing two snapshots.

import (
	"sort"
	"strings"
)

type Change struct {
	Path string
	// What happened to it.
	Appeared bool
	Vanished bool
	Edited   bool
	// Added and Removed are the lines, for the small text files that keep
	// them. This is what turns "your .bashrc changed" into "your .bashrc
	// now has this line in it".
	Added   []string
	Removed []string
}

type ValueChange struct {
	Name   string
	Before string
	After  string
}

type Diff struct {
	Before, After *Snapshot
	Changes       []Change
	Values        []ValueChange
	// Blind are the places neither snapshot could read. Two snapshots with
	// the same hole in them agree perfectly about a place neither looked,
	// and that has to reach the screen.
	Blind []string
}

func compare(before, after *Snapshot) *Diff {
	d := &Diff{Before: before, After: after}

	seen := map[string]bool{}
	for _, path := range before.paths() {
		seen[path] = true
	}
	for _, path := range after.paths() {
		seen[path] = true
	}

	paths := make([]string, 0, len(seen))
	for path := range seen {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	for _, path := range paths {
		was, existedBefore := before.Files[path]
		is, existsNow := after.Files[path]

		switch {
		case !existedBefore && existsNow:
			d.Changes = append(d.Changes, Change{
				Path: path, Appeared: true, Added: is.Lines,
			})
		case existedBefore && !existsNow:
			d.Changes = append(d.Changes, Change{Path: path, Vanished: true})
		case was.Digest != is.Digest:
			added, removed := lineDiff(was.Lines, is.Lines)
			d.Changes = append(d.Changes, Change{
				Path: path, Edited: true, Added: added, Removed: removed,
			})
		}
	}

	d.Values = compareValues(before.Values, after.Values)
	d.Blind = bothMissed(before.Missed, after.Missed)
	return d
}

func compareValues(before, after map[string]string) []ValueChange {
	names := map[string]bool{}
	for name := range before {
		names[name] = true
	}
	for name := range after {
		names[name] = true
	}

	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	sort.Strings(ordered)

	var out []ValueChange
	for _, name := range ordered {
		was, is := before[name], after[name]
		if was == is {
			continue
		}
		// A value that was empty and is still empty is not a change, and
		// an empty environment variable is the usual case for most of them.
		if strings.TrimSpace(was) == "" && strings.TrimSpace(is) == "" {
			continue
		}
		out = append(out, ValueChange{Name: name, Before: was, After: is})
	}
	return out
}

// bothMissed is the list of places neither snapshot could read.
func bothMissed(before, after []string) []string {
	inBefore := map[string]bool{}
	for _, what := range before {
		inBefore[what] = true
	}

	var out []string
	for _, what := range after {
		if inBefore[what] {
			out = append(out, what)
		}
	}
	sort.Strings(out)
	return out
}

// lineDiff works out which lines are new and which are gone.
//
// It compares sets rather than sequences, which is the right trade here: a
// program that appends to your shell profile has added a line, and moving
// an existing line up or down is not something worth an entry in the
// report. A proper sequence diff would say more and be read less.
func lineDiff(before, after []string) (added, removed []string) {
	count := map[string]int{}
	for _, line := range before {
		count[line]++
	}
	for _, line := range after {
		if count[line] > 0 {
			count[line]--
			continue
		}
		if strings.TrimSpace(line) != "" {
			added = append(added, line)
		}
	}

	count = map[string]int{}
	for _, line := range after {
		count[line]++
	}
	for _, line := range before {
		if count[line] > 0 {
			count[line]--
			continue
		}
		if strings.TrimSpace(line) != "" {
			removed = append(removed, line)
		}
	}
	return added, removed
}

func (d *Diff) empty() bool {
	return len(d.Changes) == 0 && len(d.Values) == 0
}
