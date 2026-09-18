// This file is the vocabulary classifier: the one place a decoded value is
// judged against a known set, and the one place that judgement becomes a
// problem entry.
//
// Its shape is the log tier's named-token style (internal/log/parse.go): every
// set is a package-level declaration with the template or the corpus reading it
// comes from written beside it, so the question "what does this tool consider
// known?" has exactly one answer and one location. Its functions are pure and
// total like Slice (internal/log/window.go:21-38) — no I/O, no shared state,
// deterministic, and safe on any input including the empty string. A value
// outside a known set is never rewritten: it is preserved raw and only the
// classification is affected (D-06).
//
// Severity is a property of the rule, never of the value. A value this file
// does not recognise is always exactly one low-severity `vocabulary` problem;
// the structural rules keep the high rung (torn read, malformed frontmatter,
// unreadable or non-regular file). SeverityMedium is declared and ranked but
// emitted by NO rule in this phase; it is reserved for a future
// dangling-reference rule (03-01's LOCK), and severityRank below is where that
// ladder is asserted rather than merely ordered.
package gsd

import (
	"strings"

	"github.com/electroheadfx/efx-next/internal/log"
)

// The two classification results. `unknown` is shared by both vocabularies —
// a verdict cell and a status value that nothing recognises are the same
// answer to a consumer: published raw, flagged once, never rewritten.
const (
	classKnown   = "known"
	classUnknown = "unknown"

	// The verdict classifications. They are ordered by the rule that produces
	// them: failure before success before human before unknown, so a cell that
	// says both is classified by its worst signal.
	verdictSuccess = "success"
	verdictFailure = "failure"
	verdictHuman   = "human"
)

// knownVerificationStatus is a VERIFICATION.md frontmatter status. The three
// members are the template floor —
// `.claude/gsd-core/templates/verification-report.md`: `passed | gaps_found |
// human_needed`. The older-vintage readings (`verified`, `failed_superseded`)
// are deliberately not members: they are preserved raw and reported as drift.
// `failed_superseded` still counts as a failure — see verificationFailureStatus
// — because the counting rule and the vocabulary rule are separate answers to
// separate questions.
var knownVerificationStatus = map[string]bool{
	"passed":       true,
	"gaps_found":   true,
	"human_needed": true,
}

// knownUATStatus is a UAT.md frontmatter status: the four values the template
// declares (`.claude/gsd-core/templates/UAT.md`: `testing | partial | complete |
// diagnosed`). A tree's `resolved`, `passed` or `failed_superseded` is drift,
// not damage — and `resolved` is exactly what an older vintage writes.
var knownUATStatus = map[string]bool{
	"testing":   true,
	"partial":   true,
	"complete":  true,
	"diagnosed": true,
}

// knownUATResult is a UAT item's `result`, judged by its head (see resultHead):
// the template's `pass | issue | skipped | blocked | [pending]`, plus the
// corpus's `passed` spelling. Every bracket or `⚠` annotation around one of
// these heads resolves to the same member.
var knownUATResult = map[string]bool{
	"pass":    true,
	"passed":  true,
	"issue":   true,
	"skipped": true,
	"blocked": true,
	"pending": true,
}

// knownSummaryStatus is a SUMMARY.md frontmatter status: the trio the summary
// template declares (`complete | halted | blocked`). `blocked` is a member even
// though it is not a completion record — the vocabulary question ("is this a
// value the format declares?") and the counting question ("does this summary
// complete its plan?") have different answers, and isCountableSummary owns the
// second one.
var knownSummaryStatus = map[string]bool{
	"complete": true,
	"halted":   true,
	"blocked":  true,
}

// verificationFailureStatus is the D-13 failure set, and it is exactly two
// values: the template's `gaps_found` and the corpus's `failed_superseded`.
// Membership is the whole rule — `verified` is not a failure and neither is an
// unrecognised status, because the failure count must never be a guess.
var verificationFailureStatus = map[string]bool{
	"gaps_found":        true,
	"failed_superseded": true,
}

// verificationStatusPassed is the one status that promotes a completed phase to
// `verified` (derivePhaseStatus). It is the template's own pass value; the
// older `verified` spelling does not promote, because D-13's only non-known
// value the model interprets is the failure set above.
const verificationStatusPassed = "passed"

// classify answers whether a value is a member of a known set: `known` when it
// is, `unknown` otherwise. Membership is compared case-insensitively and
// trimmed, because the corpus proves the casing of a status is not its meaning.
//
// An empty value is `unknown` here like any other non-member; callers that must
// tell "no value written" from "a value nothing recognises" use classifyValue
// below, which answers absence with no classification and no problem.
func classify(value string, known map[string]bool) string {
	if known[normalizedValue(value)] {
		return classKnown
	}
	return classUnknown
}

// normalizedValue is the comparison form a decoded scalar is judged in:
// trimmed and lower-cased. It is the same normalisation the plan and summary
// readers apply to their own status markers, stated once here so a set lookup
// and a status comparison cannot disagree about what "the same value" means.
func normalizedValue(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// verdictClass classifies a truth's verdict cell as `success`, `failure`,
// `human` or `unknown` by its head, never by its whole text: the corpus's
// cells are compound (`VERIFIED (code) / ? (runtime)`) and the raw cell is
// published in full beside this class.
//
// The order of the tests is the contract: failure before success before human
// before unknown, so a cell that carries both a cross and the word VERIFIED is
// classified by its worst signal.
func verdictClass(cell string) string {
	text := strings.TrimSpace(stripEmphasis(cell))
	if strings.HasPrefix(text, "[") {
		text = strings.TrimSpace(strings.TrimPrefix(text, "["))
	}
	upper := strings.ToUpper(text)
	switch {
	case strings.HasPrefix(upper, "✗"), strings.HasPrefix(upper, "✘"),
		strings.HasPrefix(upper, "FAILED"), strings.HasPrefix(upper, "FAIL"):
		return verdictFailure
	case strings.HasPrefix(upper, "✓"),
		strings.HasPrefix(upper, "VERIFIED"), strings.HasPrefix(upper, "PASSED"),
		strings.HasPrefix(upper, "PASS"):
		return verdictSuccess
	case strings.Contains(upper, "HUMAN"):
		return verdictHuman
	default:
		return classUnknown
	}
}

// resultHead renders the head of a UAT `result` cell: the first word, after a
// leading `[...]` annotation, a leading warning sign and surrounding whitespace
// are removed. It is the one place a bracket form is normalised, so
// `[blocked — needs ≥2 tracks]`, `blocked` and `⚠ blocked` produce the same
// head — and the raw cell is what the model publishes; only the classification
// and the roll-up read this.
func resultHead(raw string) string {
	head := strings.TrimSpace(stripEmphasis(raw))
	if strings.HasPrefix(head, "[") {
		head = strings.TrimPrefix(head, "[")
		if i := strings.IndexByte(head, ']'); i >= 0 {
			head = head[:i]
		}
		head = strings.TrimSpace(head)
	}
	// The warning sign is written with and without its variation selector
	// (U+FE0F), so both spellings normalise to the same head.
	head = strings.TrimLeft(head, "⚠️ \t")
	if i := strings.IndexAny(head, " \t"); i >= 0 {
		head = head[:i]
	}
	return head
}

// isBlockedResult reports whether a UAT head is the blocked one. It is true
// only for `blocked`: `superseded_deferred` is drift the classifier flags at
// low severity and it is deliberately NOT a blocked item (RESEARCH A7), because
// a deferred item is not a blocked one.
func isBlockedResult(head string) bool {
	return normalizedValue(head) == "blocked"
}

// severityRank orders the ladder: high is the worst, low the mildest, and a
// severity outside the ladder ranks below all of them. The function exists so
// "structural damage outranks drift" is asserted in a test rather than implied
// by the order of a const block.
func severityRank(s string) int {
	switch s {
	case SeverityLow:
		return 1
	case SeverityMedium:
		return 2
	case SeverityHigh:
		return 3
	}
	return 0
}

// vocabularyProblem is the exactly-one problem an unrecognised value owes,
// naming the file, the field and the raw value. The value is quoted in its
// sanitized form, so the message can never carry a byte the model itself would
// not have kept.
func vocabularyProblem(path, field, raw string) Problem {
	rel := planningRel(path)
	return newProblem(rel, KindVocabulary, SeverityLow,
		"%s: %s %q is outside the recognised vocabulary; it is preserved as written",
		rel, field, log.Sanitize(raw))
}

// classifyValue classifies one decoded status-like value. An absent value —
// nothing, or only whitespace — is unclassified and owes nothing, because
// absence is a state and never drift; a present value outside its set is
// `unknown` with the one problem it owes.
func classifyValue(path, field, value string, known map[string]bool) (string, []Problem) {
	if strings.TrimSpace(value) == "" {
		return "", nil
	}
	if classify(value, known) == classKnown {
		return classKnown, nil
	}
	return classUnknown, []Problem{vocabularyProblem(path, field, value)}
}

// classifyVerdict is classifyValue for a truth's verdict cell: same absence
// rule, and the classification is verdictClass's four-valued one.
func classifyVerdict(path, cell string) (string, []Problem) {
	if strings.TrimSpace(cell) == "" {
		return "", nil
	}
	if class := verdictClass(cell); class != classUnknown {
		return class, nil
	}
	return classUnknown, []Problem{vocabularyProblem(path, "verdict", cell)}
}

// classifyResult is classifyValue for a UAT item's result cell: the value
// judged is the result's head, and the value reported is the cell exactly as
// the model stores it.
func classifyResult(path, raw string) (string, []Problem) {
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	if classify(resultHead(raw), knownUATResult) == classKnown {
		return classKnown, nil
	}
	return classUnknown, []Problem{vocabularyProblem(path, "result", raw)}
}
