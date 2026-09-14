package gsd

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// bom is the UTF-8 byte-order mark, tolerated before the opening fence.
var bom = []byte{0xef, 0xbb, 0xbf}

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
