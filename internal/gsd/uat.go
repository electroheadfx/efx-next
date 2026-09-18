// This file is the UAT.md decode: the frontmatter's own status, the per-item
// results, and the filename family that decides which UAT artifact a phase
// owns.
//
// It is the same idiom as verify.go — line-anchored scanning that discards what
// does not match rather than erroring, one decode function per artifact family,
// and a raw-preserving model — so the two decoders stay recognisably one
// implementation rather than two dialects.
package gsd

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/electroheadfx/efx-next/internal/log"
)

// The UAT filename family's ranks. A smaller rank is a better candidate, and
// the order is the canonical one: the plain UAT, then the human UAT, then the
// numbered variants in ascending order. The rank is computed in exactly one
// function and read nowhere else.
const (
	uatRankPlain    = 0
	uatRankHuman    = 1
	uatRankNumbered = 2 // plus twice the variant number, plus the family
	uatFamilyPlain  = 0
	uatFamilyHuman  = 1
	uatNoCandidate  = -1
)

// uatItemFields are the per-item field names a heading block may carry. Only
// these keys are read: the artifacts carry bookkeeping beside them
// (`coverage_id`, `source_summary`, `blocked_by`) and a key this model does not
// name is not an item's business.
var uatItemFields = map[string]string{
	"expected": "expected",
	"result":   "result",
	"reported": "notes",
	"reason":   "notes",
	"notes":    "notes",
}

// uatFileRank ranks one filename as a candidate for a phase's UAT artifact, or
// returns uatNoCandidate when it is not one.
//
// A candidate's stem is the phase's prefix, a hyphen, then the family token —
// `UAT` or `HUMAN-UAT`, case-insensitively — optionally followed by a variant
// suffix (`-2`, `-r2`). A derivative file such as `01-POST-UAT.md` is not a
// candidate: its tail is neither token, so the predicate refuses it rather than
// the caller filtering it afterwards.
func uatFileRank(name, prefix string) int {
	ext := filepath.Ext(name)
	if !strings.EqualFold(ext, ".md") {
		return uatNoCandidate
	}
	stem := name[:len(name)-len(ext)]
	if !strings.HasPrefix(stem, prefix+"-") {
		return uatNoCandidate
	}
	tail := stem[len(prefix)+1:]
	family := uatFamilyPlain
	switch {
	case strings.EqualFold(tail, "UAT"):
		return uatRankPlain
	case strings.EqualFold(tail, "HUMAN-UAT"):
		return uatRankHuman
	case hasPrefixFold(tail, "HUMAN-UAT-"):
		family = uatFamilyHuman
		tail = tail[len("HUMAN-UAT-"):]
	case hasPrefixFold(tail, "UAT-"):
		tail = tail[len("UAT-"):]
	default:
		return uatNoCandidate
	}
	num, ok := variantNumber(tail)
	if !ok {
		return uatNoCandidate
	}
	// The numbered variants rank after both unnumbered forms, ordered by their
	// number; the family is the tie-break and never reorders the numbers.
	return uatRankNumbered + 2*num + family
}

// hasPrefixFold is a case-insensitive strings.HasPrefix.
func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

// variantNumber parses a variant suffix: a bare number (`2`) or an `r`-prefixed
// one (`r2`).
func variantNumber(s string) (int, bool) {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "r"), "R")
	if s == "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

// findUAT returns the path of the best-ranked UAT artifact in a phase
// directory, or "" when the directory holds none — the normal pre-testing
// state, which produces nothing, problems included.
//
// The read is one level deep by construction: os.ReadDir on the phase directory
// itself, so the `quick/` and `debug/` trees that hold their own UAT files are
// never descended into, and only a regular file is ever returned. A candidate
// the walk cannot read — a symlink, a FIFO, a device node — is refused with
// exactly one `unreadable` problem and skipped, so a lower-ranked readable
// candidate is still found rather than the whole lookup collapsing to "no UAT".
func findUAT(dir, prefix string) (string, []Problem) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil
	}
	problems := make([]Problem, 0, 1)
	best, bestPath := uatNoCandidate, ""
	for _, entry := range entries {
		name := entry.Name()
		if unsafeEntryName(name) || entry.IsDir() {
			continue
		}
		rank := uatFileRank(name, prefix)
		if rank == uatNoCandidate {
			continue
		}
		path := filepath.Join(dir, name)
		if !underDir(dir, path) {
			problems = append(problems, refuseName(dir, name, "resolves outside this directory; refused"))
			continue
		}
		if !isRegularFile(path) {
			problems = append(problems, refuseName(dir, name, "is not a regular file; refused"))
			continue
		}
		// os.ReadDir's sorted order makes an (impossible) rank tie resolve the
		// same way on every run, so the choice is deterministic.
		if best == uatNoCandidate || rank < best {
			best, bestPath = rank, path
		}
	}
	return bestPath, problems
}

// decodeUAT decodes one UAT artifact. Like the other decoders it never returns
// an error: its second return value is the problem list, and a decode failure
// costs the artifact its fields, never its identity or its place in the phase.
func decodeUAT(path string) (UAT, []Problem) {
	uat := UAT{
		File:  log.Sanitize(filepath.Base(path)),
		Items: []UATItem{},
	}
	problems := make([]Problem, 0, 1)

	raw, problem, err := artifactFrontmatter(path)
	switch {
	case err != nil:
		rel := planningRel(path)
		return uat, []Problem{newProblem(rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err)}
	case problem != nil:
		// The damaged region costs the UAT its frontmatter scalars; the body
		// below still decodes, because the items live outside the region.
		problems = append(problems, *problem)
	case raw != nil:
		fields, derr := decodeFrontmatter(raw)
		if derr != nil {
			problems = append(problems, malformedFrontmatterProblem(path))
			break
		}
		status, ok := rawScalar(raw, "status")
		if !ok {
			status = scalarString(fields["status"])
		}
		uat.Status = log.Sanitize(status)
		class, classProblems := classifyValue(path, "status", uat.Status, knownUATStatus)
		uat.StatusClass = class
		problems = append(problems, classProblems...)
	}

	data, rerr := readArtifact(path)
	if rerr != nil {
		rel := planningRel(path)
		problems = append(problems, newProblem(rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, rerr))
		return uat, problems
	}
	if _, body, ok := SplitFrontmatter(data); ok {
		data = body
	}
	lines := splitLines(data)

	// The per-test heading block is the template's own shape and wins when
	// present; the table form is decoded otherwise. A UAT written as prose in
	// neither shape yields zero items and no problem: it is still a UAT, and its
	// frontmatter status is still read.
	uat.Items = decodeUATBlocks(lines)
	if len(uat.Items) == 0 {
		uat.Items = decodeUATTable(lines)
	}
	// Each item's result is classified over the head the cell normalises to, so
	// a bracket-annotated or `⚠`-prefixed form resolves to the same class as
	// its bare spelling while the raw cell stays published in full.
	for i := range uat.Items {
		class, classProblems := classifyResult(path, uat.Items[i].Result)
		uat.Items[i].ResultClass = class
		problems = append(problems, classProblems...)
	}
	return uat, problems
}

// decodeUATBlocks decodes the per-test blocks the template writes: a `### N.
// Name` heading, then `expected:` / `result:` lines, optionally with the
// reporter's prose beside them.
//
// A heading shallower than `###` is a section boundary: it closes the block
// above it and opens none, so `## Summary`'s counters are never read as items.
// A block only becomes an item when it carries an expected or a result line, so
// a documentation heading with prose under it stays documentation.
func decodeUATBlocks(lines []string) []UATItem {
	items := make([]UATItem, 0)
	var item *UATItem
	flush := func() {
		if item == nil {
			return
		}
		if item.Expected != "" || item.Result != "" {
			items = append(items, *item)
		}
		item = nil
	}
	for _, line := range lines {
		if text, isHeading := headingText(line); isHeading {
			flush()
			if lv, ok := headingLevel(line); !ok || lv < 3 {
				continue
			}
			if name, ok := uatItemName(text); ok {
				item = &UATItem{Name: log.Sanitize(name)}
			}
			continue
		}
		if item == nil {
			continue
		}
		// Only a field at column zero is an item field: the corpus nests
		// bookkeeping blocks under item fields, and an indented line is part of
		// one of those, never a field of the item itself.
		if line != strings.TrimLeft(line, " \t") {
			continue
		}
		key, value, ok := fieldLine(line)
		if !ok {
			continue
		}
		switch uatItemFields[key] {
		case "expected":
			item.Expected = log.Sanitize(value)
		case "result":
			item.Result = log.Sanitize(value)
		case "notes":
			if item.Notes == "" {
				item.Notes = log.Sanitize(value)
			} else {
				item.Notes += "\n" + log.Sanitize(value)
			}
		}
	}
	flush()
	return items
}

// uatItemName renders a per-test heading's text as the item's name: a leading
// ordinal is removed, and a heading with nothing left is not an item.
func uatItemName(text string) (string, bool) {
	text = strings.TrimSpace(stripEmphasis(text))
	if m := truthOrdinalRe.FindStringIndex(text); m != nil {
		text = strings.TrimSpace(text[m[1]:])
	}
	return text, text != ""
}

// fieldLine splits a `key: value` line, reporting false for anything else. The
// key must be a bare word so a value containing a colon — a URL, a sentence —
// is never mistaken for a key.
func fieldLine(line string) (key, value string, ok bool) {
	i := strings.IndexByte(line, ':')
	if i <= 0 {
		return "", "", false
	}
	key = line[:i]
	for j := 0; j < len(key); j++ {
		c := key[j]
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') {
			return "", "", false
		}
	}
	// One layer of surrounding quotes is removed, the same rule the frontmatter
	// scalar reader applies: the corpus writes a reporter's prose as
	// `reported: "…"` and the quotes are YAML's, not the author's.
	return strings.ToLower(key), unquote(strings.TrimSpace(line[i+1:])), true
}

// uatTableColumns is a qualifying UAT item-table header: the indexes of the
// columns the decode reads. A missing optional column stays -1 and simply
// contributes an empty field.
type uatTableColumns struct {
	Name     int
	Expected int
	Result   int
	Notes    int
}

// classifyUATHeader reads a candidate header row by its column names and
// reports whether it qualifies as the UAT item table's header. The qualifying
// pair is a test/name-shaped column and a result-shaped column, so a UAT that
// opens with some other table still decodes its items.
func classifyUATHeader(cells []string) (uatTableColumns, bool) {
	cols := uatTableColumns{Name: -1, Expected: -1, Result: -1, Notes: -1}
	for i, cell := range cells {
		name := strings.ToLower(strings.TrimSpace(cell))
		switch {
		case cols.Result < 0 && strings.Contains(name, "result"):
			cols.Result = i
		case cols.Expected < 0 && strings.Contains(name, "expected"):
			cols.Expected = i
		case cols.Name < 0 && (strings.Contains(name, "test") || strings.Contains(name, "name")):
			cols.Name = i
		case cols.Notes < 0 && (strings.Contains(name, "notes") || strings.Contains(name, "reason")):
			cols.Notes = i
		}
	}
	return cols, cols.Name >= 0 && cols.Result >= 0
}

// decodeUATTable scans the document for its item table and returns one item per
// data row, located by header names and decoded cell-count-independently
// exactly as verify.go's truth table is. A `|`-line that does not fit the
// header is skipped silently.
func decodeUATTable(lines []string) []UATItem {
	items := make([]UATItem, 0)
	cols := uatTableColumns{Name: -1, Expected: -1, Result: -1, Notes: -1}
	width := 0
	rows := 0
	for _, line := range lines {
		if !isTableRow(line) {
			if rows > 0 {
				break
			}
			continue
		}
		cells := splitTableRow(line)
		if cols.Name < 0 {
			candidate, ok := classifyUATHeader(cells)
			if !ok {
				continue
			}
			cols = candidate
			width = len(cells)
			continue
		}
		if isTableSeparator(cells) || len(cells) != width {
			continue
		}
		item := UATItem{
			Name:   log.Sanitize(stripTruthText(cells[cols.Name])),
			Result: log.Sanitize(cells[cols.Result]),
		}
		if cols.Expected >= 0 {
			item.Expected = log.Sanitize(cells[cols.Expected])
		}
		if cols.Notes >= 0 {
			item.Notes = log.Sanitize(cells[cols.Notes])
		}
		items = append(items, item)
		rows++
	}
	return items
}
