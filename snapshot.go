package main

// What a snapshot is, and how one is taken.
//
// The idea behind the whole program: most tools that answer "what did that
// installer do to my machine" answer it by recording everything, and
// everything is thousands of lines nobody reads. This records a short list
// of places where a change actually means something, and then the report is
// short enough to be read.
//
// The list of places is in watch.go and the files named for each system.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"sort"
	"strings"
	"time"
)

const format = 1

// Snapshot is the state of the places worth watching, at one moment.
type Snapshot struct {
	Format int       `json:"format"`
	Taken  time.Time `json:"taken"`
	System string    `json:"system"`
	Home   string    `json:"home"`

	// Files, by path. Contents are not kept: a digest is enough to notice
	// a change, and keeping the contents would mean this program wrote a
	// copy of somebody's ssh config to disk.
	Files map[string]FileState `json:"files"`

	// Values are the things that are not files: the PATH, and on Windows
	// the registry entries that start programs.
	Values map[string]string `json:"values"`

	// Missed are the places that could not be read. A snapshot with holes
	// in it compared against another with holes in the same places will
	// find nothing, and that is not the same as nothing having happened.
	Missed []string `json:"missed,omitempty"`
}

type FileState struct {
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
	// Digest is a sha256 of the contents, so a change made without
	// changing the size or putting the clock forward is still noticed.
	Digest string `json:"digest"`
	// Lines is kept only for the small text files where the report wants
	// to show which line appeared. Anything large or binary has none.
	Lines []string `json:"lines,omitempty"`
}

func (s *Snapshot) miss(what string) {
	for _, seen := range s.Missed {
		if seen == what {
			return
		}
	}
	s.Missed = append(s.Missed, what)
}

// take records the state of everywhere worth watching.
func take() *Snapshot {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}

	s := &Snapshot{
		Format: format,
		Taken:  time.Now(),
		System: systemName(),
		Home:   home,
		Files:  map[string]FileState{},
		Values: map[string]string{},
	}

	for _, place := range watched(home) {
		switch place.Kind {
		case AFile:
			s.takeFile(place.Path)
		case AFolder:
			s.takeFolder(place.Path)
		}
	}
	takeValues(s)
	return s
}

func (s *Snapshot) takeFile(path string) {
	info, err := os.Stat(path)
	if err != nil {
		// A file that is not there is not a hole in the snapshot: half of
		// these do not exist on any given machine, and one appearing is
		// exactly what this is looking for.
		if !os.IsNotExist(err) {
			s.miss(path)
		}
		return
	}
	if info.IsDir() {
		return
	}

	body, err := os.ReadFile(path)
	if err != nil {
		s.miss(path)
		return
	}

	state := FileState{
		Size:     info.Size(),
		Modified: info.ModTime(),
		Digest:   digest(body),
	}
	// Only small text files keep their lines, because the report wants to
	// show the line that appeared in a shell profile and has no use for
	// the bytes of a binary.
	if info.Size() < 256*1024 && looksLikeText(body) {
		state.Lines = splitLines(string(body))
	}
	s.Files[path] = state
}

func (s *Snapshot) takeFolder(path string) {
	entries, err := os.ReadDir(path)
	if err != nil {
		if !os.IsNotExist(err) {
			s.miss(path)
		}
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		s.takeFile(join(path, entry.Name()))
	}
}

func digest(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// looksLikeText decides whether keeping the lines is worth it. A zero byte
// in the first stretch of a file means it is not something anybody wants
// quoted at them.
func looksLikeText(body []byte) bool {
	for _, b := range body[:min(len(body), 8000)] {
		if b == 0 {
			return false
		}
	}
	return true
}

func splitLines(text string) []string {
	// A byte order mark at the front of a file is not part of the first
	// line, and quoting it back at somebody looks like corruption.
	text = strings.TrimPrefix(text, string(rune(0xFEFF)))
	var lines []string
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] != '\n' {
			continue
		}
		line := text[start:i]
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		lines = append(lines, line)
		start = i + 1
	}
	if start < len(text) {
		lines = append(lines, text[start:])
	}
	return lines
}

// ---- saving and loading -----------------------------------------------

func (s *Snapshot) save(path string) error {
	body, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	// Readable only by its owner. It is a list of what is on the machine
	// and where, which is not something to leave open.
	return os.WriteFile(path, body, 0o600)
}

func load(path string) (*Snapshot, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Snapshot
	if err := json.Unmarshal(body, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// paths returns the files in a snapshot, in a fixed order, so that two runs
// produce the same report.
func (s *Snapshot) paths() []string {
	out := make([]string, 0, len(s.Files))
	for path := range s.Files {
		out = append(out, path)
	}
	sort.Strings(out)
	return out
}
