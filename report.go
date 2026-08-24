package main

// What a finding is, and how it reaches the screen.

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// Answer is three valued because "this key has no passphrase" and "this
// file could not be read well enough to say" are different sentences, and
// a tool that cannot tell them apart will eventually print the first when
// it means the second.
type Answer int

const (
	Unknown Answer = iota
	Yes
	No
)

func answer(b bool) Answer {
	if b {
		return Yes
	}
	return No
}

type Severity int

const (
	// Note is worth knowing.
	Note Severity = iota
	// Narrows is a change that matters without being a way in.
	Narrows
	// Opens is a change somewhere that gets to run, or that lets
	// somebody in.
	Opens
)

func (s Severity) tag() string {
	switch s {
	case Opens:
		return "RUNS   "
	case Narrows:
		return "CHANGED"
	}
	return "NOTE   "
}

type Finding struct {
	Severity Severity
	Title    string
	Lines    []string
	// Advice is what somebody does about it. A finding without it is a
	// finding nobody acts on.
	Advice string
}

type Report struct {
	Findings []Finding
	// Gaps are the things this run could not read. They print first,
	// because they change how everything under them should be read.
	Gaps []string
}

func (r *Report) add(f Finding) { r.Findings = append(r.Findings, f) }

func (r *Report) gap(text string) {
	for _, seen := range r.Gaps {
		if seen == text {
			return
		}
	}
	r.Gaps = append(r.Gaps, text)
}

func (r *Report) worst() Severity {
	worst := Note
	for _, f := range r.Findings {
		if f.Severity > worst {
			worst = f.Severity
		}
	}
	return worst
}

const (
	indent = "             "
	wrap   = 62
)

func (r *Report) render(out io.Writer, title string) {
	fmt.Fprintf(out, "\n  %s\n  %s\n\n", title, strings.Repeat("=", min(len(title), wrap+13)))

	for _, g := range r.Gaps {
		block(out, "UNREAD ", "Something here could not be read", nil, g)
	}

	// Loudest first. Somebody who reads the first screen and stops should
	// have read the part that mattered.
	sorted := make([]Finding, len(r.Findings))
	copy(sorted, r.Findings)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Severity > sorted[j].Severity
	})
	for _, f := range sorted {
		block(out, f.Severity.tag(), f.Title, f.Lines, f.Advice)
	}

	fmt.Fprintln(out, "    Nothing on this machine was changed by reading it.")
	fmt.Fprintln(out)
}

func block(out io.Writer, tag, title string, lines []string, advice string) {
	fmt.Fprintf(out, "    [%s] %s\n", tag, title)
	for _, line := range lines {
		fmt.Fprintf(out, "%s%s\n", indent, strings.TrimRight(line, " "))
	}
	if advice != "" {
		if len(lines) > 0 {
			fmt.Fprintln(out)
		}
		for _, line := range wrapText(advice, wrap) {
			fmt.Fprintf(out, "%s%s\n", indent, line)
		}
	}
	fmt.Fprintln(out)
}

func wrapText(s string, width int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	line := words[0]
	for _, w := range words[1:] {
		if len(line)+1+len(w) > width {
			lines = append(lines, line)
			line = w
			continue
		}
		line += " " + w
	}
	return append(lines, line)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

// atMost keeps a list readable. Somebody with four hundred known hosts does
// not need all four hundred printed to take the point.
func atMost(lines []string, n int) []string {
	if len(lines) <= n {
		return lines
	}
	kept := make([]string, 0, n+1)
	kept = append(kept, lines[:n]...)
	return append(kept, fmt.Sprintf("... and %d more", len(lines)-n))
}
