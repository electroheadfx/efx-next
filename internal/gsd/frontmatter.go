package gsd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// bom is the UTF-8 byte-order mark, tolerated before the opening fence.
var bom = []byte{0xef, 0xbb, 0xbf}

// frontmatterReadCap bounds the frontmatter region read, the same 64 KB cap
// gsd-core's plan scanner uses. It is a DoS guard, not a parse failure, and it
// bounds the frontmatter region only: a body larger than the cap is unaffected
// because the body is read whole, so a document with a 100 KB body and a
// 20-line frontmatter decodes completely.
//
// The cap alone does not bound every decode cost — a small document can carry
// an alias-expansion bomb (A7) — so the decoder's own rejection remains the
// backstop for that class, and this constant's job is only to keep a hostile
// frontmatter region from being read whole.
const frontmatterReadCap = 64 * 1024

// frontmatterState is the boundary contract of a bounded frontmatter read: what
// the head of a document proved about its frontmatter region.
type frontmatterState int

const (
	// fmNoRegion: no fence opens the document. The whole file is body, which is
	// a state and owes no problem.
	fmNoRegion frontmatterState = iota
	// fmRegion: the fence closed inside the budget and raw holds the region.
	fmRegion
	// fmUnterminated: a fence opened and the whole file was read without a
	// closing fence. The region never closed — damage.
	fmUnterminated
	// fmTruncated: a fence opened and the read filled the budget without a
	// closing fence. The region is longer than the cap — damage, and the caller
	// must report it rather than publishing an empty frontmatter, because a
	// silently empty region would strip an artifact of its identity and its
	// status while leaving it in the inventory (RECAP-04).
	fmTruncated
)

// SplitFrontmatter splits a markdown artifact into its leading YAML frontmatter
// region and its body.
//
// The opening fence is a line whose trimmed content is exactly three hyphens at
// the very start of the file, after an optional UTF-8 BOM; the closing fence is
// the next such line. CRLF endings are tolerated because the line scan compares
// trimmed content, not raw bytes. A body may contain further `---` thematic
// breaks: the first one after the opening fence closes the region, and anything
// after it is body.
//
// An unterminated fence — no closing `---` — is not a frontmatter region at
// all: ok is false and the whole input is returned as body, so a document that
// merely starts with a horizontal rule parses as ordinary markdown.
func SplitFrontmatter(data []byte) (raw []byte, body []byte, ok bool) {
	start := data
	if bytes.HasPrefix(start, bom) {
		start = start[len(bom):]
	}

	first, pos, found := nextLine(start, 0)
	if !found || !isFence(first) {
		return nil, data, false
	}
	regionStart := pos
	for {
		line, next, found := nextLine(start, pos)
		if !found {
			// No closing fence inside the input: not a frontmatter region.
			return nil, data, false
		}
		if isFence(line) {
			raw = start[regionStart:pos]
			body = start[next:]
			return raw, body, true
		}
		if next <= pos {
			// Defensive: a zero-width step would loop forever.
			return nil, data, false
		}
		pos = next
	}
}

// nextLine returns the line starting at from (excluding its terminator) and the
// offset just past the terminator. A final line without a newline is returned
// with next == len(data). found is false once from is at or past the end.
func nextLine(data []byte, from int) (line []byte, next int, found bool) {
	if from >= len(data) {
		return nil, len(data), false
	}
	idx := bytes.IndexByte(data[from:], '\n')
	if idx < 0 {
		return data[from:], len(data), true
	}
	return data[from : from+idx], from + idx + 1, true
}

// isFence reports whether a line is a frontmatter fence: its trimmed content is
// exactly three hyphens.
func isFence(line []byte) bool {
	return bytes.Equal(bytes.TrimSpace(line), []byte("---"))
}

// classifyFrontmatterHead classifies the bounded head of an artifact — the
// first frontmatterReadCap bytes, or the whole file when it is shorter — into
// its frontmatter region and the state the read proved.
//
// It is pure: no file is opened here, and the caller supplies both the bytes
// and the one fact it has and these bytes do not — full, whether the head is
// the whole file (false) or a prefix of it (true). The distinction only matters
// for a fence that opened without closing: inside the whole file that region
// never closed (fmUnterminated), inside a prefix it may close past the budget
// (fmTruncated). SplitFrontmatter cannot make the distinction on its own — an
// unterminated fence is not a region at all — which is why the first line is
// re-read here: a region that never opened answers fmNoRegion whatever full
// says, so a document that merely starts with a horizontal rule is never
// damage.
func classifyFrontmatterHead(head []byte, full bool) (raw []byte, state frontmatterState) {
	if raw, _, ok := SplitFrontmatter(head); ok {
		return raw, fmRegion
	}
	data := head
	if bytes.HasPrefix(data, bom) {
		data = data[len(bom):]
	}
	line, _, found := nextLine(data, 0)
	if !found || !isFence(line) {
		return nil, fmNoRegion
	}
	if full {
		return nil, fmTruncated
	}
	return nil, fmUnterminated
}

// readFrontmatter reads at most frontmatterReadCap bytes of an artifact and
// returns its frontmatter region and the state the read proved.
//
// A region that does not close inside the cap is fmTruncated: the caller learns
// the read was cut short rather than receiving a silently empty region. An
// artifact with no frontmatter at all is fmNoRegion and a nil error, which is a
// state, not damage — and a zero-byte artifact is exactly that state: a
// readable file with nothing in it owes no problem, so the EOF a read of it
// reports is folded into "no region" rather than being published as an
// unreadable artifact. Only a read that produced no bytes at all for any other
// reason is an error.
func readFrontmatter(file string) (raw []byte, state frontmatterState, err error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, fmNoRegion, err
	}
	defer f.Close()
	head := make([]byte, frontmatterReadCap)
	n, err := io.ReadFull(f, head)
	if n == 0 {
		if errors.Is(err, io.EOF) {
			return nil, fmNoRegion, nil
		}
		return nil, fmNoRegion, err
	}
	// A short read (io.EOF or io.ErrUnexpectedEOF) is the whole file: what is
	// in hand is all there is, and the fence scan over it is exact.
	raw, state = classifyFrontmatterHead(head[:n], n == frontmatterReadCap)
	return raw, state, nil
}

// malformedFrontmatterProblem is the exactly-one problem a frontmatter that
// opens but does not decode produces, at high severity, naming the file. The
// message is fixed rather than the YAML error's: a decoder error can quote the
// offending line, and artifact text belongs in fields, sanitized, not in a
// diagnostic string.
func malformedFrontmatterProblem(path string) Problem {
	rel := planningRel(path)
	return newProblem(rel, KindMalformedFrontmatter, SeverityHigh,
		"%s: frontmatter did not decode; the file's fields are unavailable", rel)
}

// truncatedFrontmatterProblem is the exactly-one problem a frontmatter region
// longer than the read cap produces, at the same high severity, naming the file
// and the cap that was exceeded.
//
// The message deliberately differs from the decode failure's: the two are
// different damage classes — one says the document is too large to read, the
// other that its bytes are not valid YAML — and a reader that had to guess
// which happened could not tell a truncated region from a broken one. It names
// no artifact text, only the cap this package owns.
func truncatedFrontmatterProblem(path string) Problem {
	rel := planningRel(path)
	return newProblem(rel, KindMalformedFrontmatter, SeverityHigh,
		"%s: frontmatter region exceeds the %d KB read cap; the file's fields are unavailable",
		rel, frontmatterReadCap/1024)
}

// decodeFrontmatter decodes a frontmatter region permissively into a map.
//
// A strict typed struct is never used: the corpus proves at least three
// type-drift classes (`gsd_state_version: 1.0`, `current_phase: 02`,
// `artifacts:` items that are maps in one plan and plain strings in the next),
// and a strict decode turns each of them into a failed parse.
func decodeFrontmatter(raw []byte) (map[string]any, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, nil
}

// scalarString renders a decoded YAML scalar as a string, preserving what the
// author wrote wherever the decoder can have preserved it. Non-scalar values
// (maps, lists) render as their Go formatting rather than being dropped, so a
// type drift is visible in the output instead of silently empty.
func scalarString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		return fmt.Sprint(v)
	}
}

// scalarStringList renders a decoded YAML value as a list of strings. A single
// scalar is a one-element list (the corpus carries both shapes for the same
// key), a list maps element-wise through scalarString, and anything else is
// rendered as one string so nothing is silently dropped.
func scalarStringList(v any) []string {
	switch t := v.(type) {
	case nil:
		return []string{}
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			out = append(out, scalarString(item))
		}
		return out
	case []string:
		out := make([]string, 0, len(t))
		out = append(out, t...)
		return out
	default:
		return []string{scalarString(v)}
	}
}

// rawScalar re-reads one identifier scalar from the raw frontmatter text,
// before YAML resolution can reinterpret it.
//
// This is what preserves `1.0`, `02` and `"52.2"`: a YAML decoder sees the
// first as a float, the second as an integer, and only the third as the string
// it is — but all three are identifiers here, and the recap must report them
// exactly as written. The scan is line-anchored (leading indentation is
// tolerated so a nested counter is reachable) and requires the key to end at
// the colon, so `status` never matches a `status_detail` key. One layer of
// surrounding quotes is removed.
func rawScalar(raw []byte, key string) (string, bool) {
	for _, line := range bytes.Split(raw, []byte{'\n'}) {
		s := strings.TrimLeft(string(line), " \t")
		if !strings.HasPrefix(s, key) {
			continue
		}
		s = strings.TrimLeft(s[len(key):], " \t")
		if !strings.HasPrefix(s, ":") {
			continue
		}
		return unquote(strings.TrimSpace(s[1:])), true
	}
	return "", false
}

// unquote removes one layer of matching surrounding single or double quotes.
func unquote(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}
