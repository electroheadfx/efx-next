package measured

import (
	"fmt"
	"regexp"
	"strings"
)

// RetainedErrorLines bounds how many *accepted* error lines a run keeps: the
// first N lines the classification rule took, in the order they streamed past.
//
// It bounds what is kept, never what is read. It is deliberately not a stopping
// condition for the reader — the rule runs over the whole run, so a diagnostic
// printed after thousands of ordinary lines is still counted, and only the
// retained list can end up shorter than the count. Declared here, beside the
// rule that produces those lines, so the runner's retention loop and the output
// page's omission notice read one number instead of two that could drift apart
// (D-07, and the reading A-05-05 was flagged for).
const RetainedErrorLines = 200

// MaxLineBytes is the longest single output line the reader will hold before it
// is cut to this length: one pathological line — a minified bundle dumped to
// stderr, a progress bar written without a newline — cannot become unbounded
// memory.
//
// It is a bound on the reader, not on the rule. A line cut to this length is
// still observed, so a diagnostic whose message ran long is counted rather than
// dropped unclassified; the cut itself is what the runner records (T-05-14).
const MaxLineBytes = 64 * 1024

// The classification methods, as a closed vocabulary rather than free text.
//
// D-09 renders the method on the measured line itself, which makes the string a
// published fact rather than an internal detail: a closed set of two is what a
// test can hold still, and what a renderer can name without knowing the rules.
const (
	// MethodGeneric names the built-in rule: Classifier's own matchers for the
	// line shapes the common compilers share.
	MethodGeneric = "generic"

	// MethodPattern names the user's own `error_pattern` from .efx-next.yaml.
	// It reads as "the rule you wrote", which is the fact the line should
	// convey — the default changed, not the tool.
	MethodPattern = "pattern"
)

// Classification is what one rule observed over one stream: how many distinct
// errors it accepted, which rule accepted them, and — when that rule was the
// user's — the pattern text that did the accepting.
//
// It is a value rather than a pointer into the classifier's own state, so a
// caller holding one cannot watch it mutate, and the count always travels with
// the method that produced it (T-05-18: a displayed figure must be able to say
// how it was derived).
type Classification struct {
	// Count is the number of distinct errors the rule accepted over the run.
	Count int

	// Method is MethodGeneric or MethodPattern.
	Method string

	// Pattern is the user's pattern text when Method is MethodPattern, and
	// empty otherwise. It is carried so the output page can name the rule
	// without re-reading the configuration.
	Pattern string
}

// Classifier is the classification rule as a streaming component: one line in,
// one verdict out, and a running count of the distinct errors it accepted.
//
// It is fed the stream rather than the retained head, and that is what makes
// D-07's "first N error lines" mean the first N *distinct errors*: the caller
// retains what Observe accepts, and the count is complete whether the caller
// kept anything or not. Classification itself is unbounded; only the retained
// list is bounded, by RetainedErrorLines.
//
// A Classifier belongs to one run and is not safe for concurrent use: the
// runner feeds it from the single goroutine reading the command's output.
type Classifier struct {
	pattern     *regexp.Regexp // non-nil when the user's pattern is the active rule
	patternText string         // the pattern as the user wrote it, for Classification.Pattern
	seen        map[string]struct{}
	count       int
}

// NewClassifier builds the one rule a run will use, from the configuration the
// user wrote: their `error_pattern` when the file declares one, the generic
// rule otherwise. A run never reports a count under two rules at once, because
// D-09's line names one method and a label covering both would be ambiguous.
//
// The pattern is compiled here, once:
//
//   - Once, because recompiling per line would be a cost proportional to the
//     run's verbosity.
//   - Here, rather than at the first line that arrives, because an unusable
//     pattern must be discovered before anything is executed rather than
//     mid-run (ASVS V5: validate the input before the operation it gates).
//
// A pattern the engine cannot compile is a typed *ConfigError carrying the
// `error_pattern` key and naming the pattern, wrapping ErrConfigMalformed so
// the caller classifies it with the loader's other refusals. The panic-on-
// invalid constructor is never used: the pattern is user input, and a typo must
// be a message the user can act on rather than a crash (T-05-16).
//
// On error the returned Classifier is nil, so a caller cannot accidentally run
// with half a rule.
func NewClassifier(cfg Config) (*Classifier, error) {
	c := &Classifier{seen: make(map[string]struct{})}
	if cfg.ErrorPattern == "" {
		return c, nil
	}
	re, err := regexp.Compile(cfg.ErrorPattern)
	if err != nil {
		return nil, &ConfigError{Key: "error_pattern", Err: fmt.Errorf(
			"%w: error_pattern %q is not a valid regular expression: %v", ErrConfigMalformed, cfg.ErrorPattern, err)}
	}
	c.pattern = re
	c.patternText = cfg.ErrorPattern
	return c, nil
}

// Observe feeds one already-sanitized line to the active rule and reports
// whether it is a new error: true for a line the rule accepts whose identity
// has not been seen, false for a line the rule does not accept and for one it
// has already counted.
//
// The caller retains what returns true and nothing else, which is exactly how
// the retained head becomes the first N error lines rather than the first N
// output lines.
//
// The line must have crossed internal/log's sanitize boundary before it gets
// here. The classifier neither sanitizes nor displays; its input is already
// sanitized text, so there is exactly one sanitize site in the program and no
// second rule that could disagree with it (T-05-15).
func (c *Classifier) Observe(line string) bool {
	key, ok := c.identity(line)
	if !ok {
		return false
	}
	if _, dup := c.seen[key]; dup {
		return false
	}
	c.seen[key] = struct{}{}
	c.count++
	return true
}

// Classification returns the run's classification so far. It copies, so a
// caller cannot hold a view that keeps mutating under it.
func (c *Classifier) Classification() Classification {
	if c.pattern != nil {
		return Classification{Count: c.count, Method: MethodPattern, Pattern: c.patternText}
	}
	return Classification{Count: c.count, Method: MethodGeneric}
}

// identity reduces a line to the thing that makes it a distinct error, or
// reports that the line is not one at all. Which reduction applies is the
// active rule's business:
//
//   - The user's pattern: the matched text. The pattern is the user's own
//     statement of what identifies an error, so its match is the identity — a
//     pattern matching only a shared prefix counts one error where a pattern
//     matching the distinguishing part counts each. The pattern is the
//     granularity knob, and that is worth knowing when writing one.
//   - The generic rule: the diagnostic's position, never the raw line. The same
//     file and line reported once with a message and once again with a note
//     from a later toolchain stage is one error; keying the whole line would
//     count it twice.
func (c *Classifier) identity(line string) (string, bool) {
	if c.pattern == nil {
		return diagnosticIdentity(line)
	}
	loc := c.pattern.FindStringIndex(line)
	if loc == nil {
		return "", false
	}
	if loc[0] == loc[1] {
		// A pattern that can match the empty string matches every line, and its
		// match text is the same empty string for all of them; the line itself
		// is the only identity that distinguishes one from another.
		return line, true
	}
	return line[loc[0]:loc[1]], true
}

// diagnosticIdentity is D-06's generic rule: the two line shapes the common
// toolchains share, looked for at the line's leading token.
//
// Matching at the start rather than searching the line is the rule. A line of
// prose that happens to contain a colon and a number is not a diagnostic, and a
// rule that counted prose would report errors that do not exist. Leading
// whitespace is skipped first, because a diagnostic nested under a tool's own
// indentation is still that tool's diagnostic.
func diagnosticIdentity(line string) (string, bool) {
	s := strings.TrimLeft(line, " \t")
	if s == "" {
		return "", false
	}
	if key, ok := bracketForm(s); ok {
		return key, true
	}
	return positionForm(s)
}

// bracketForm recognizes rustc's diagnostic header — `error[E0308]: mismatched
// types` — which is the one shape this rule has for the compilers that bracket
// an error code instead of printing a position. Its identity is the header
// through the closing bracket, so a repeated header is one error while two
// distinct codes are two.
//
// The bracket must close and must introduce something (`:`), which is what
// keeps a line that merely opens a bracket from reading as a diagnostic.
func bracketForm(s string) (string, bool) {
	const prefix = "error["
	if !strings.HasPrefix(s, prefix) {
		return "", false
	}
	end := strings.IndexByte(s, ']')
	if end <= len(prefix) {
		// No closing bracket at all, or an empty one: neither is rustc's shape.
		return "", false
	}
	if end+1 >= len(s) || s[end+1] != ':' {
		return "", false
	}
	return s[:end+1], true
}

// positionForm recognizes the shape gcc, clang, go and tsc share — a path, a
// line number and an optional column, each colon-separated, at the start of the
// line: `src/main.go:12:5: undefined: x`, `main.c:12: error: ...`.
//
// Its identity is `path:line`, with the column dropped: two stages reporting
// the same line are one error, and the message that follows the position is no
// part of an error's identity. A third field is accepted only as a column — a
// run of digits followed by the position's closing colon or the end of the line
// — so prose that reached this far cannot be read as a position.
func positionForm(s string) (string, bool) {
	colon := strings.IndexByte(s, ':')
	if colon <= 0 {
		return "", false
	}
	path := s[:colon]
	if !looksLikePath(path) {
		return "", false
	}
	end, ok := digits(s, colon+1)
	if !ok || end == len(s) || s[end] != ':' {
		// Not a line number where the line number belongs.
		return "", false
	}
	next, hasColumn := digits(s, end+1)
	if hasColumn && next < len(s) && s[next] != ':' {
		// `path:12:5 - message` is not this shape: the field after the line
		// number was not a column, so the run is not a position.
		return "", false
	}
	return path + ":" + s[colon+1:end], true
}

// looksLikePath keeps the position form from matching ordinary prose. The token
// before the first colon must be a single word that looks like a file: at least
// one directory separator or extension. That is what separates `main.go:12:`
// from `Note: 12:30`, and the cost of the rule — a built artifact named with no
// extension at all is not recognized — is a line the user's own pattern can
// still catch.
func looksLikePath(p string) bool {
	if p == "" || strings.ContainsAny(p, " \t") {
		return false
	}
	return strings.ContainsAny(p, `/\\.`)
}

// digits consumes the run of ASCII digits at at, reporting where it ends and
// whether it found any.
func digits(s string, at int) (end int, ok bool) {
	end = at
	for end < len(s) && '0' <= s[end] && s[end] <= '9' {
		end++
	}
	return end, end > at
}
