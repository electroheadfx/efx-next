package git

import (
	"crypto/rand"
	"encoding/hex"
	"strconv"
)

// NewToken returns a fresh 16-hex-character sentinel token, read from
// crypto/rand.
//
// The token is generated once per invocation and never a package-level
// constant: git emits it immediately after the graph prefix and before any
// user-controlled field, so splitting on its first occurrence is exact even
// against a commit subject that literally contains the token.
func NewToken() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// LogArgs returns the argv for the bounded, read-only graph extraction.
//
// Option position is load-bearing, not cosmetic: --no-pager is a git-wide
// option and must precede the subcommand, while --no-show-signature is a
// `git log` option and must follow it (as a git-wide option git rejects it
// with exit 129 and prints no stdout).
//
// The format string must never contain a colour placeholder (no %C of any
// form) — that single omission is what makes ROBUST-03 tractable: git derives
// no escape byte from commit data, and the only code path that writes to
// stdout is ours.
//
// --max-count counts commits, not rendered lines: raccord (continuation) lines
// are extra and may push the output past maxCommits lines.
func LogArgs(token string, maxCommits int) []string {
	return []string{
		"--no-pager",          // git-wide: defeats the user's pager
		"log",                 // subcommand
		"--no-show-signature", // git-log option: defeats log.showSignature=true
		"--graph",             // D-01: git's own lane rendering is the source of truth
		"--all",               // D-03: every ref, like lg1/lg2/gitlglive
		"--abbrev=7",          // decision lock: pin the short-hash width
		"--max-count=" + strconv.Itoa(maxCommits),
		// tformat:, never format: — format: omits the trailing newline on the
		// final record. ISO 8601 strict dates (%aI/%cI) are config-independent.
		"--format=tformat:" + token + "%H\x1f%h\x1f%P\x1f%D\x1f%s\x1f%an\x1f%ae\x1f%aI\x1f%cI",
	}
}
