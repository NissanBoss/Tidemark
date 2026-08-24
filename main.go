package main

// Tidemark tells you what an installer did to your machine.
//
// A tidemark is the line left on a wall showing how high the water came.
// You take one before running something you are not sure about, and one
// after, and the difference between them is what it left behind.
//
// It watches a short list of places rather than the whole disk, and the
// list is the whole argument: these are the places where a change gets
// something run, or gets somebody in. Everything else is cache and logs,
// and a tool that reported all of it would be a tool nobody reads.

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var version = "unreleased"

const (
	exitQuiet   = 0
	exitChanged = 1 // something that runs, or lets somebody in, is different
	exitBroken  = 2
	exitPartial = 3 // both snapshots were blind to somewhere
)

func main() {
	file := flag.String("f", "before.tidemark", "where the snapshot is kept")
	reveal := flag.Bool("reveal", false, "print paths and lines in full")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = usage

	// The subcommand is taken off the front by hand before the flags are
	// parsed. Go stops parsing flags at the first argument that is not one,
	// so "tidemark mark -f somewhere" would otherwise ignore the -f, and
	// that is the order everybody writes it in.
	arguments := os.Args[1:]
	command := ""
	if len(arguments) > 0 && !strings.HasPrefix(arguments[0], "-") {
		command = arguments[0]
		arguments = arguments[1:]
	}
	if err := flag.CommandLine.Parse(arguments); err != nil {
		os.Exit(exitBroken)
	}

	if *showVersion {
		fmt.Println("Tidemark " + version)
		return
	}

	switch command {
	case "mark":
		os.Exit(mark(*file))
	case "", "diff":
		os.Exit(diffAgainst(*file, *reveal))
	default:
		fmt.Fprintf(os.Stderr, "tidemark: %q is not something this does\n", command)
		usage()
		os.Exit(exitBroken)
	}
}

// mark takes the first snapshot.
func mark(path string) int {
	s := take()
	if err := s.save(path); err != nil {
		fmt.Fprintf(os.Stderr, "tidemark: %v\n", err)
		return exitBroken
	}

	full, err := filepath.Abs(path)
	if err != nil {
		full = path
	}
	fmt.Println()
	fmt.Printf("  Marked %d files and %d other things.\n", len(s.Files), len(s.Values))
	fmt.Printf("  Written to %s\n", full)
	if len(s.Missed) > 0 {
		fmt.Println()
		fmt.Printf("  %d places could not be read. They are recorded as unread,\n", len(s.Missed))
		fmt.Println("  so the comparison will say so rather than call them unchanged.")
	}
	fmt.Println()
	fmt.Println("  Now run whatever you wanted to watch, then run tidemark again.")
	fmt.Println()
	return exitQuiet
}

// diffAgainst takes the second snapshot and compares.
func diffAgainst(path string, reveal bool) int {
	before, err := load(path)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr,
				"tidemark: there is no snapshot at %s yet.\n"+
					"Run \"tidemark mark\" first, then whatever you want to watch,\n"+
					"then this again.\n", path)
			return exitBroken
		}
		fmt.Fprintf(os.Stderr, "tidemark: %s: %v\n", path, err)
		return exitBroken
	}
	if before.Format != format {
		fmt.Fprintf(os.Stderr,
			"tidemark: %s was written by a different version and cannot be "+
				"compared against. Take a fresh one.\n", path)
		return exitBroken
	}

	d := compare(before, take())
	report := inspect(d, reveal)
	report.render(os.Stdout, "Between the two marks  ("+summary(d)+")")

	switch {
	case report.worst() == Opens:
		return exitChanged
	case len(report.Gaps) > 0:
		return exitPartial
	}
	return exitQuiet
}

func usage() {
	fmt.Fprintln(os.Stderr, `Tidemark - what that installer did to your machine

  tidemark mark      take a snapshot now
  ...run the thing you want to watch...
  tidemark           take another and say what changed

  -f FILE            keep the snapshot somewhere else
  --reveal           print paths and lines in full
  --version

It watches the places where a change means something: the files that run
when you open a terminal or log in, what starts with the machine, what runs
on a schedule, your PATH, who can log in as you, and where names resolve.
Not the whole disk, which would bury the one line that matters.

Reading changes nothing. The only thing it writes is the snapshot file you
asked for.`)
}
