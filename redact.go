package main

// Hiding the parts that should not be read out loud, and only those.
//
// The other tools I have written mask nearly everything by default, because
// in those the data itself was the secret: the network names, the host
// names, the addresses. Here it is the other way round. The whole value of
// this report is being able to read the line that appeared in your shell
// profile and decide whether you meant it, and a line masked into
// `e****t P*********E/.a**o/b********` helps nobody.
//
// So lines are printed as they are, and the two things that genuinely
// should not be are taken out: the account name, which is in every absolute
// path, and anything shaped like a secret, because an installer that writes
// a token into your profile has put it somewhere this report would
// otherwise copy it out of.

import (
	"os"
	"regexp"
	"strings"
)

var (
	// Assignments where the name says the value is a secret. The value is
	// taken out and the name is kept, because the name is the useful half.
	assignment = regexp.MustCompile(
		`(?i)\b([A-Z0-9_]*(?:TOKEN|SECRET|PASSWORD|PASSWD|APIKEY|API_KEY|ACCESS_KEY|PRIVATE_KEY|CREDENTIAL)[A-Z0-9_]*)\s*[=:]\s*("[^"]*"|'[^']*'|\S+)`)

	// A password sitting in a URL, which is how database connection
	// strings carry one.
	inURL = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://[^:/\s]+):([^@/\s]+)@`)

	// The shapes that are a secret whatever they are called. These are the
	// prefixes the issuers themselves put on so that scanners can find
	// them, which is exactly what this is doing.
	knownShapes = regexp.MustCompile(
		`\b(gh[pousr]_[A-Za-z0-9]{16,}|github_pat_[A-Za-z0-9_]{20,}|AKIA[0-9A-Z]{16}|xox[baprs]-[A-Za-z0-9-]{10,}|sk-[A-Za-z0-9]{20,}|sk_live_[A-Za-z0-9]{16,}|npm_[A-Za-z0-9]{30,}|pypi-[A-Za-z0-9_-]{16,}|eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,})`)

	// A long run of base64, which is what a key or a token looks like when
	// nothing labels it.
	longRun = regexp.MustCompile(`\b[A-Za-z0-9+/]{40,}={0,2}\b`)
)

// redact takes the secrets out of a line and leaves the rest readable.
func redact(line string) string {
	line = assignment.ReplaceAllString(line, "$1=<taken out>")
	line = inURL.ReplaceAllString(line, "$1:<taken out>@")
	line = knownShapes.ReplaceAllStringFunc(line, shorten)
	line = longRun.ReplaceAllStringFunc(line, shorten)
	return line
}

// shorten keeps enough of a token to recognise which one it is, and not
// enough to use. The first characters of these are the issuer's prefix,
// which is the part that tells you where to go and revoke it.
func shorten(secret string) string {
	keep := 4
	if cut := strings.IndexAny(secret, "_-"); cut > 0 && cut < 12 {
		keep = cut + 1
	}
	if len(secret) <= keep+4 {
		return "<taken out>"
	}
	return secret[:keep] + "<taken out, " + itoa(len(secret)) + " characters>"
}

// hideAccount takes the account name out of an absolute path. Everything
// else about the path is worth reading: nobody's privacy is served by
// turning System32 into S******2.
func hideAccount(path string) string {
	user := accountName()
	if user == "" || len(user) < 3 {
		return path
	}
	// Whole segments only, so a user called "bin" does not eat every path
	// that has bin in it.
	out := path
	for _, separator := range []string{"/", "\\"} {
		out = strings.ReplaceAll(out, separator+user+separator, separator+"<you>"+separator)
		if strings.HasSuffix(out, separator+user) {
			out = strings.TrimSuffix(out, separator+user) + separator + "<you>"
		}
	}
	return out
}

func accountName() string {
	for _, name := range []string{"USER", "USERNAME", "LOGNAME"} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		if cut := strings.LastIndexAny(home, `/\`); cut >= 0 {
			return home[cut+1:]
		}
	}
	return ""
}

// show is how every path and every line reaches the screen.
func show(text string, reveal bool) string {
	if reveal {
		return text
	}
	return hideAccount(redact(text))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
