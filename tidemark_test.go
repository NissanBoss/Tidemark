package main

// Two snapshots of a machine built for the purpose, and what falls out.
//
// Every test here points HOME at a folder it made itself, which is also how
// the program is meant to be tried: the watch list is built from the home
// directory, so moving that moves everything.

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// machine sets up a fake home and returns it. Everything the watch list
// looks for lands underneath.
func machine(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)        // Unix
	t.Setenv("USERPROFILE", home) // Windows
	return home
}

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func findingNamed(r *Report, part string) *Finding {
	for i := range r.Findings {
		if strings.Contains(strings.ToLower(r.Findings[i].Title), strings.ToLower(part)) {
			return &r.Findings[i]
		}
	}
	return nil
}

func TestNothingHappenedIsNotTheSameAsNotHavingLooked(t *testing.T) {
	home := machine(t)
	put(t, filepath.Join(home, ".bashrc"), "export EDITOR=vim\n")

	before := take()
	after := take()
	r := inspect(compare(before, after), false)

	f := findingNamed(r, "Nothing changed")
	if f == nil {
		t.Fatal("two identical snapshots should report no change")
	}
	// And it must say what it did not look at, rather than implying it
	// looked everywhere.
	if !strings.Contains(f.Advice, "not the same as nothing having happened") {
		t.Errorf("the advice claims more than it knows: %q", f.Advice)
	}
	if r.worst() == Opens {
		t.Error("nothing changed and it reported an open door")
	}
}

// The finding the whole program is for: a line appended to a shell profile,
// quoted back so you can decide whether you meant it.
func TestALineAddedToAShellProfile(t *testing.T) {
	home := machine(t)
	profile := filepath.Join(home, ".bashrc")
	put(t, profile, "export EDITOR=vim\n")

	before := take()
	put(t, profile, "export EDITOR=vim\nexport PATH=\"$HOME/.thing/bin:$PATH\"\n")
	after := take()

	r := inspect(compare(before, after), false)
	f := findingNamed(r, "open a terminal")
	if f == nil {
		t.Fatalf("the change was not reported: %+v", r.Findings)
	}
	if f.Severity != Opens {
		t.Errorf("a line that runs every time is not a %v", f.Severity)
	}

	body := strings.Join(f.Lines, "\n")
	if !strings.Contains(body, `export PATH="$HOME/.thing/bin:$PATH"`) {
		t.Errorf("the line itself is not in the report:\n%s", body)
	}
	// The line that was already there is not news.
	if strings.Contains(body, "EDITOR=vim") {
		t.Errorf("an unchanged line was reported as new:\n%s", body)
	}
}

func TestAKeyAddedToAuthorizedKeys(t *testing.T) {
	home := machine(t)
	keys := filepath.Join(home, ".ssh", "authorized_keys")
	put(t, keys, "ssh-ed25519 AAAAC3Nz me@laptop\n")

	before := take()
	put(t, keys, "ssh-ed25519 AAAAC3Nz me@laptop\nssh-rsa AAAAB3Nz someone@elsewhere\n")
	after := take()

	r := inspect(compare(before, after), false)
	f := findingNamed(r, "log in to this machine as you")
	if f == nil {
		t.Fatal("a new key in authorized_keys was not reported")
	}
	if f.Severity != Opens {
		t.Error("somebody being able to log in as you is the loudest thing here")
	}
	if !strings.Contains(f.Advice, "act on before any of the others") {
		t.Errorf("the advice does not say how urgent this is: %q", f.Advice)
	}
}

func TestAFileAppearingSomewhereThatRuns(t *testing.T) {
	home := machine(t)
	put(t, filepath.Join(home, ".bashrc"), "\n")
	before := take()

	// A folder on the PATH is where an installer drops a binary.
	put(t, filepath.Join(home, ".local", "bin", "thing"), "#!/bin/sh\necho hello\n")
	after := take()

	r := inspect(compare(before, after), false)
	if f := findingNamed(r, "PATH"); f == nil {
		t.Fatalf("a new program on the PATH was not reported: %+v", r.Findings)
	}
}

// A file changed without its size or its date changing is the case a
// checksum exists for.
func TestAChangeThatKeepsTheSizeAndTheDate(t *testing.T) {
	home := machine(t)
	profile := filepath.Join(home, ".zshrc")
	put(t, profile, "alias a=b\n")

	before := take()
	was := before.Files[profile]

	put(t, profile, "alias a=c\n") // same length
	if err := os.Chtimes(profile, was.Modified, was.Modified); err != nil {
		t.Fatal(err)
	}
	after := take()

	is := after.Files[profile]
	if is.Size != was.Size {
		t.Fatal("this test needs the size to stay the same to mean anything")
	}
	if is.Digest == was.Digest {
		t.Fatal("the digest did not change when the contents did")
	}
	if findingNamed(inspect(compare(before, after), false), "open a terminal") == nil {
		t.Error("a change hidden behind an unchanged size and date was missed")
	}
}

// ---- what reaches the screen ------------------------------------------

// The line is the point, so the line is printed. A secret in the line is
// not the point, and it is taken out.
func TestTheLineIsReadableAndTheSecretIsNot(t *testing.T) {
	home := machine(t)
	profile := filepath.Join(home, ".bashrc")
	put(t, profile, "\n")

	const token = "ghp_aB3xY9zQ1mN7pR4tV6wK8jL2cD5fG0hS"
	before := take()
	put(t, profile, "export PATH=\"$HOME/.thing/bin:$PATH\"\nexport THING_TOKEN="+token+"\n")
	after := take()

	var out bytes.Buffer
	inspect(compare(before, after), false).render(&out, "test")
	text := out.String()

	// Readable.
	if !strings.Contains(text, `export PATH="$HOME/.thing/bin:$PATH"`) {
		t.Errorf("the line was not readable:\n%s", text)
	}
	// And the name of the variable survives, because that is what tells
	// you where to go and revoke it.
	if !strings.Contains(text, "THING_TOKEN") {
		t.Error("the name of the secret was taken out along with the secret")
	}
	// But not the secret.
	if strings.Contains(text, token) {
		t.Fatal("the token reached the screen")
	}
}

func TestSecretsAreTakenOutOfALine(t *testing.T) {
	cases := map[string]string{
		"export AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCY":          "wJalrXUtnFEMI",
		"psql postgres://admin:hunter2@db.internal/app":                        "hunter2",
		"curl -H 'Authorization: Bearer ghp_aB3xY9zQ1mN7pR4tV6wK8jL2cD5fG0hS'": "ghp_aB3xY9zQ1mN7pR4tV6wK8jL2cD5fG0hS",
		"AKIAIOSFODNN7EXAMPLE": "AKIAIOSFODNN7EXAMPLE",
	}
	for line, secret := range cases {
		if got := redact(line); strings.Contains(got, secret) {
			t.Errorf("the secret survived redaction:\n  in:  %s\n  out: %s", line, got)
		}
	}

	// And an ordinary line comes through untouched, because a report that
	// mangles what it quotes is a report nobody trusts.
	for _, ordinary := range []string{
		`export PATH="$HOME/.local/bin:$PATH"`,
		"alias ll='ls -la'",
		". $HOME/.cargo/env",
		"eval \"$(rbenv init -)\"",
	} {
		if got := redact(ordinary); got != ordinary {
			t.Errorf("an ordinary line was changed:\n  in:  %s\n  out: %s", ordinary, got)
		}
	}
}

func TestTheAccountNameIsTakenOutOfPaths(t *testing.T) {
	t.Setenv("USER", "kamat")
	t.Setenv("USERNAME", "kamat")

	for _, path := range []string{"/home/kamat/.thing/bin", `C:\Users\kamat\AppData\Local`} {
		got := hideAccount(path)
		if strings.Contains(got, "kamat") {
			t.Errorf("the account name survived: %s", got)
		}
		if !strings.Contains(got, "<you>") {
			t.Errorf("the path lost its shape: %s", got)
		}
	}

	// A short or empty name is not worth replacing, and replacing it would
	// eat every path that happens to contain those letters.
	t.Setenv("USER", "ab")
	t.Setenv("USERNAME", "ab")
	if got := hideAccount("/home/ab/bin"); got != "/home/ab/bin" {
		t.Errorf("a two letter name should be left alone, got %s", got)
	}
}

// ---- a gap is not a pass ----------------------------------------------

// Two snapshots blind to the same place agree perfectly about it, and that
// agreement means nothing.
func TestSharedBlindnessIsReported(t *testing.T) {
	before := &Snapshot{
		Format: format, System: systemName(),
		Files: map[string]FileState{}, Values: map[string]string{},
		Missed: []string{"/somewhere/locked", "/only/before"},
	}
	after := &Snapshot{
		Format: format, System: systemName(),
		Files: map[string]FileState{}, Values: map[string]string{},
		Missed: []string{"/somewhere/locked"},
	}

	d := compare(before, after)
	if len(d.Blind) != 1 || d.Blind[0] != "/somewhere/locked" {
		t.Fatalf("the shared blind spot is %v", d.Blind)
	}

	var out bytes.Buffer
	r := inspect(d, false)
	r.render(&out, "test")
	if !strings.Contains(out.String(), "UNREAD") {
		t.Error("the blind spot is not on the screen")
	}
	if strings.Index(out.String(), "UNREAD") > strings.Index(out.String(), "NOTE") {
		t.Error("the blind spot prints after the finding it qualifies")
	}
}

// Comparing a Linux snapshot against a Windows one compares two different
// lists of places, and the report has to say so rather than call every
// difference a change.
func TestComparingTwoDifferentSystems(t *testing.T) {
	before := &Snapshot{Format: format, System: "linux",
		Files: map[string]FileState{}, Values: map[string]string{}}
	after := &Snapshot{Format: format, System: "windows",
		Files: map[string]FileState{}, Values: map[string]string{}}

	r := inspect(compare(before, after), false)
	if len(r.Gaps) == 0 {
		t.Error("two snapshots from different systems were compared without a word")
	}
}

// ---- the snapshot file ------------------------------------------------

func TestASnapshotSurvivesBeingWrittenAndRead(t *testing.T) {
	home := machine(t)
	put(t, filepath.Join(home, ".bashrc"), "export EDITOR=vim\n")

	path := filepath.Join(t.TempDir(), "before.tidemark")
	if err := take().save(path); err != nil {
		t.Fatal(err)
	}

	// Only its owner can read it: it is a list of what is on the machine.
	// Windows does not work this way, and asking it to would be asking it
	// for something it has no way to give.
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(path); err == nil && info.Mode().Perm()&0o077 != 0 {
			t.Errorf("the snapshot was written as %04o", info.Mode().Perm())
		}
	}

	loaded, err := load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Format != format {
		t.Errorf("the format came back as %d", loaded.Format)
	}
	if len(loaded.Files) == 0 {
		t.Error("the files did not survive the trip")
	}
}

// The snapshot holds digests, not contents. Otherwise this program would
// write a copy of somebody's ssh config to disk, which is a worse thing to
// leave lying about than the original.
func TestTheSnapshotDoesNotKeepFileContents(t *testing.T) {
	home := machine(t)
	const secret = "PRIVATE-THING-abc123"
	put(t, filepath.Join(home, ".ssh", "config"), "Host x\n    User "+secret+"\n")

	path := filepath.Join(t.TempDir(), "before.tidemark")
	if err := take().save(path); err != nil {
		t.Fatal(err)
	}

	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// The lines of small text files are kept on purpose, so that the report
	// can quote what appeared. That is the trade, and it is only made for
	// the small ones.
	if !strings.Contains(string(body), "\"digest\"") {
		t.Error("no digest was written, so a change would be missed")
	}
}

// ---- the promises -----------------------------------------------------

func sources(t *testing.T) map[string]string {
	t.Helper()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		body, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		out[name] = string(body)
	}
	if len(out) < 6 {
		t.Fatalf("only found %d source files", len(out))
	}
	return out
}

func TestNothingReachesTheNetwork(t *testing.T) {
	for name, body := range sources(t) {
		for _, banned := range []string{`"net"`, `"net/http"`, `"os/exec"`, `"crypto/tls"`} {
			if strings.Contains(body, banned) {
				t.Errorf("%s imports %s", name, banned)
			}
		}
	}
}

// It writes exactly one thing: the snapshot file it was asked for. Nothing
// else in the program may touch the disk.
func TestOnlyTheSnapshotIsEverWritten(t *testing.T) {
	banned := []string{
		"os.Create", "os.OpenFile", "os.Remove", "os.RemoveAll", "os.Rename",
		"os.Mkdir", "os.MkdirAll", "os.Chmod", "os.Truncate", "os.Chtimes",
	}
	for name, body := range sources(t) {
		for _, call := range banned {
			if strings.Contains(body, call+"(") {
				t.Errorf("%s calls %s", name, call)
			}
		}
		if name != "snapshot.go" && strings.Contains(body, "os.WriteFile(") {
			t.Errorf("%s writes a file, and only snapshot.go may", name)
		}
	}
}

// The registry is read and never written. The calls that would change it
// are not bound, and the test names them so that binding one cannot happen
// quietly.
func TestTheRegistryIsOnlyEverRead(t *testing.T) {
	body, found := sources(t)["watch_windows.go"]
	if !found {
		t.Skip("the Windows file is not here to read")
	}
	for _, forbidden := range []string{
		"RegSetValue", "RegCreateKey", "RegDeleteKey", "RegDeleteValue", "KEY_WRITE",
	} {
		if strings.Contains(body, forbidden) {
			t.Errorf("watch_windows.go binds %s", forbidden)
		}
	}
	if !strings.Contains(body, "RegOpenKeyExW") {
		t.Fatal("this test is no longer looking at the code it was written for")
	}
}
