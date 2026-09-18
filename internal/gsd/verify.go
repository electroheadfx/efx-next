// This file is the VERIFICATION.md decode: the frontmatter's own status and
// score, the Observable-Truths table located by its header names, and the
// document's truth list.
//
// Its shape is the log tier's parser idiom (internal/log/parse.go): line-
// anchored scanning that discards what does not match rather than erroring, and
// named token sets declared as constants with their reason beside them. A
// VERIFICATION that grows an unfamiliar column, an unfamiliar verdict spelling
// or a second table costs the decode nothing it can read, and a value this file
// cannot interpret is preserved raw rather than dropped — the classifier that
// judges values is 03-03's, and it judges, never rewrites.
package gsd

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/electroheadfx/efx-next/internal/log"
)

// verificationMarker is the tail an artifact's stem must carry to be a phase's
// verification report: `<prefix>-VERIFICATION.md`, case-insensitively. It is a
// distinct predicate from isScopedName because the marker follows the phase
// token directly — there is no per-plan ordinal in the name.
const verificationMarker = "VERIFICATION"

// scoreFractionRe matches the dominant score kernel: a leading `N/M`, with
// optional whitespace around the slash. It is anchored at the start, so
// `administrative closure; 8/8 child evidence phases reviewed` does NOT match —
// the survey found that score is free text by nature (RESEARCH V2), and a
// fraction that does not lead is prose, not a ratio.
var scoreFractionRe = regexp.MustCompile(`^(\d+)\s*/\s*(\d+)`)

// truthOrdinalRe matches the table's leading row ordinal (`1.`, `12)`) and the
// same ordinal as a numbered-list marker.
var truthOrdinalRe = regexp.MustCompile(`^\d+[.)]`)

// parseScore derives the integer pair from a score string. It returns the two
// integers when the text begins with an `N/M` fraction, and nil for both
// otherwise. An unusual score is never a problem: the raw text is the published
// field, and this pair is additive.
func parseScore(s string) (*int, *int) {
	m := scoreFractionRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return nil, nil
	}
	num, errNum := strconv.Atoi(m[1])
	den, errDen := strconv.Atoi(m[2])
	if errNum != nil || errDen != nil {
		return nil, nil
	}
	return &num, &den
}

// isVerificationName reports whether name is a phase's own verification
// artifact: the phase's token, a hyphen, then exactly the VERIFICATION marker,
// with a `.md` extension. Case-insensitive on the marker, never on the token.
func isVerificationName(name, prefix string) bool {
	ext := filepath.Ext(name)
	if !strings.EqualFold(ext, ".md") {
		return false
	}
	stem := name[:len(name)-len(ext)]
	if !strings.HasPrefix(stem, prefix+"-") {
		return false
	}
	return strings.EqualFold(stem[len(prefix)+1:], verificationMarker)
}

// findVerificationFile returns the path of the phase directory's verification
// artifact, or "" when the directory holds none — the normal pre-verification
// state, which produces nothing, problems included.
//
// The lookup is one level deep by construction, like every other read of a
// phase directory: os.ReadDir on that directory, a regular-file check before
// the path can be opened, and no descent into `plans/` or anywhere else. A name
// the convention claims but the walk cannot read — a symlink, a FIFO, a device
// node — is refused with exactly one `unreadable` problem rather than silently
// vanishing: a verification the parse cannot read must not read as "there was
// no verification".
func findVerificationFile(dir, prefix string) (string, []Problem) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil
	}
	problems := make([]Problem, 0, 1)
	for _, entry := range entries {
		name := entry.Name()
		if unsafeEntryName(name) || entry.IsDir() || !isVerificationName(name, prefix) {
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
		return path, problems
	}
	return "", problems
}

// decodeVerification decodes one VERIFICATION.md. It never returns an error:
// its second return value is the problem list, and a decode failure costs the
// artifact its fields, never its identity or its place in the phase.
//
// Only two failures are problems at all: an artifact that cannot be read as a
// regular file, and a frontmatter region that opened but did not decode. Every
// other variation — an unknown status, a free-text score, a table with an
// unfamiliar shape — is data, and the truth list is decoded from the body in
// every case where the bytes are readable.
func decodeVerification(path string) (Verification, []Problem) {
	verification := Verification{
		File:   log.Sanitize(filepath.Base(path)),
		Truths: []VerificationTruth{},
	}
	problems := make([]Problem, 0, 1)

	raw, problem, err := artifactFrontmatter(path)
	switch {
	case err != nil:
		rel := planningRel(path)
		return verification, []Problem{newProblem(rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err)}
	case problem != nil:
		verification.Unread = true
		problems = append(problems, *problem)
	case raw != nil:
		fields, derr := decodeFrontmatter(raw)
		if derr != nil {
			verification.Unread = true
			problems = append(problems, malformedFrontmatterProblem(path))
			break
		}
		// Both scalars are read through rawScalar first, so a quoted `"failed/
		// superseded"` keeps its quote-free content and an unquoted
		// `score: 12/12 must-haves verified` is read verbatim instead of being
		// reinterpreted by YAML.
		status, ok := rawScalar(raw, "status")
		if !ok {
			status = scalarString(fields["status"])
		}
		verification.Status = log.Sanitize(status)
		class, classProblems := classifyValue(path, "status", verification.Status, knownVerificationStatus)
		verification.StatusClass = class
		problems = append(problems, classProblems...)
		score, ok := rawScalar(raw, "score")
		if !ok {
			score = scalarString(fields["score"])
		}
		verification.Score = log.Sanitize(score)
		verification.ScoreNum, verification.ScoreDen = parseScore(verification.Score)
	}

	data, rerr := readArtifact(path)
	if rerr != nil {
		rel := planningRel(path)
		problems = append(problems, newProblem(rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, rerr))
		return verification, problems
	}
	// The body is the document minus its frontmatter region: the truth table and
	// the truth list both live there. A document with no frontmatter region at
	// all is entirely body, which is the same answer.
	if _, body, ok := SplitFrontmatter(data); ok {
		data = body
	}
	lines := splitLines(data)

	// The two inputs are independent artifacts of the same report: the list and
	// the table are each read whole, and the longer one wins the published list.
	verification.Truths = mergeTruths(decodeTruthList(lines), decodeTruthTable(lines))
	// Every verdict is classified here, once, over the merged list: the two
	// sources have been folded into the published one by this point, so a truth
	// cannot be classified twice or missed because its source was the list.
	for i := range verification.Truths {
		class, classProblems := classifyVerdict(path, verification.Truths[i].Verdict)
		verification.Truths[i].VerdictClass = class
		problems = append(problems, classProblems...)
	}
	return verification, problems
}

// truthTableColumns is a qualifying truth-table header: the indexes of the two
// columns the decode requires. Every other column is named but not needed —
// evidence and reason are carried by the artifact, not by this model — so a
// missing one is tolerated.
type truthTableColumns struct {
	Truth   int
	Verdict int
}

// classifyTruthHeader reads a candidate header row by its column names and
// reports whether it qualifies as the Observable-Truths table's header.
//
// A header qualifies only when it carries a truth-shaped column (`truth` or
// `observable`) AND a verdict-shaped column (`verdict` or `status`). A
// `|`-line that lacks them is some other table — the `| File | Nature |` table
// this repository's phase 2 opens with, the `| Artifact | Expected | Status |
// Details |` table below its truths — so the scan advances instead of adopting
// it. Adopting one would both discard the real verdict rows and hand raw prose
// cells to the verdict classifier.
func classifyTruthHeader(cells []string) (truthTableColumns, bool) {
	cols := truthTableColumns{Truth: -1, Verdict: -1}
	for i, cell := range cells {
		name := strings.ToLower(strings.TrimSpace(cell))
		switch {
		case cols.Truth < 0 && (strings.Contains(name, "truth") || strings.Contains(name, "observable")):
			cols.Truth = i
		case cols.Verdict < 0 && (strings.Contains(name, "verdict") || strings.Contains(name, "status")):
			cols.Verdict = i
		}
	}
	return cols, cols.Truth >= 0 && cols.Verdict >= 0
}

// isTableRow reports whether a line is a markdown table row: its first
// non-space byte is a pipe. It is the guard the shared splitTableRow's callers
// need, kept beside the split rather than inlined at each site.
func isTableRow(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "|")
}

// isTableSeparator reports whether a row is a markdown header separator: every
// cell is made of dashes and optional alignment colons, and none is empty.
func isTableSeparator(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		if !strings.Contains(cell, "-") || strings.Trim(cell, ":- ") != "" {
			return false
		}
	}
	return true
}

// decodeTruthTable scans the document for its Observable-Truths table and
// returns one truth per data row.
//
// The table is located by its header names, never by position or column count,
// so the current four-column form and the older five-column form both resolve
// through the same code path (Pitfall 9). Once the header is adopted, every
// subsequent `|`-line whose cell count equals the header's is a data row; any
// other `|`-line is skipped silently, so the non-truth tables the corpus
// carries never become truth rows. The scan stops at the first non-`|` line
// after at least one data row, so a later table is not folded into this one.
func decodeTruthTable(lines []string) []VerificationTruth {
	truths := make([]VerificationTruth, 0)
	cols := truthTableColumns{Truth: -1, Verdict: -1}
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
		if cols.Truth < 0 {
			candidate, ok := classifyTruthHeader(cells)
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
		truths = append(truths, VerificationTruth{
			Text:    stripTruthText(cells[cols.Truth]),
			Verdict: log.Sanitize(cells[cols.Verdict]),
		})
		rows++
	}
	return truths
}

// stripTruthText renders a truth cell as the published truth text: a leading
// row ordinal is removed and emphasis markers are stripped, so the text is what
// the truth column says and not the table's scaffolding.
func stripTruthText(cell string) string {
	cell = strings.TrimSpace(cell)
	if m := truthOrdinalRe.FindStringIndex(cell); m != nil {
		cell = strings.TrimSpace(cell[m[1]:])
	}
	return stripEmphasis(cell)
}

// decodeTruthList extracts the document's truth list when it is present as a
// bulleted or numbered list under a heading containing `truth`.
//
// The list is the report's second, independent spelling of its truths: a
// document may carry both a list and a table, and neither is derived from the
// other. Zero items is a state, never a problem.
func decodeTruthList(lines []string) []string {
	items := make([]string, 0)
	underTruthHeading := false
	for _, line := range lines {
		if text, isHeading := headingText(line); isHeading {
			if underTruthHeading {
				break
			}
			underTruthHeading = strings.Contains(strings.ToLower(text), "truth")
			continue
		}
		if !underTruthHeading {
			continue
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		item, ok := listItemText(strings.TrimSpace(line))
		if !ok {
			break
		}
		items = append(items, item)
	}
	return items
}

// listItemText renders one markdown list-item line as its text: the `-`, `*`
// or `+` marker or a numbered ordinal is removed, a leading checkbox is
// removed, and emphasis is stripped. It reports false for a line that is not a
// list item, which is what ends a list scan.
func listItemText(line string) (string, bool) {
	var rest string
	switch {
	case strings.HasPrefix(line, "- "), strings.HasPrefix(line, "* "), strings.HasPrefix(line, "+ "):
		rest = line[2:]
	case line == "-" || line == "*" || line == "+":
		return "", true
	default:
		m := truthOrdinalRe.FindStringIndex(line)
		if m == nil {
			return "", false
		}
		rest = strings.TrimLeft(line[m[1]:], " \t")
	}
	rest = strings.TrimSpace(rest)
	if len(rest) >= 3 && rest[0] == '[' && rest[2] == ']' {
		// A checkbox marker (`[ ]`, `[x]`, `[X]`) is scaffolding, not text.
		switch rest[1] {
		case ' ', 'x', 'X':
			rest = strings.TrimSpace(rest[3:])
		}
	}
	return stripEmphasis(rest), true
}

// mergeTruths folds the document's truth list and its verdict table into the
// published truth list: the longer of the two sets the length, list entries
// take their verdict from the table row with the same ordinal position when
// the table has one, and a surplus table row contributes its own text and
// verdict.
//
// Neither source is invented from the other and a disagreement in length is
// never a problem — the two are separate artifacts of the same report, and
// discarding either would lose a truth the author wrote.
func mergeTruths(list []string, table []VerificationTruth) []VerificationTruth {
	n := len(list)
	if len(table) > n {
		n = len(table)
	}
	if n == 0 {
		return []VerificationTruth{}
	}
	out := make([]VerificationTruth, 0, n)
	for i := 0; i < n; i++ {
		truth := VerificationTruth{}
		if i < len(table) {
			truth.Verdict = table[i].Verdict
			truth.VerdictClass = table[i].VerdictClass
		}
		if i < len(list) {
			truth.Text = list[i]
		} else {
			truth.Text = table[i].Text
		}
		out = append(out, truth)
	}
	return out
}
