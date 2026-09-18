package gsd

import (
	"fmt"

	"github.com/electroheadfx/efx-next/internal/log"
)

// Problem kinds. A kind names the *damage class*, not the file: the same
// corrupt frontmatter in two artifacts is two problems of one kind.
const (
	// KindTorn reports that the tree changed under every read attempt of the
	// guarded extraction, so the published model is the last snapshot rather
	// than a settled read. It is the one kind that describes the whole model,
	// not one file.
	KindTorn = "torn"
	// KindMalformedFrontmatter reports a frontmatter fence that opens but never
	// closes inside the bounded read, or a region that does not decode as YAML.
	KindMalformedFrontmatter = "malformed-frontmatter"
	// KindUnreadable reports an artifact that exists but cannot be read as a
	// regular file: a permission error, a directory where a file was expected,
	// or a symlink/FIFO/device node the walk refuses to open.
	KindUnreadable = "unreadable"
	// KindVocabulary reports a value outside a known set. It is always low
	// severity: the value is preserved raw and the parse continues, so the
	// drift costs the classification and never the data.
	KindVocabulary = "vocabulary"
)

// Problem severities. They are an ordered ladder — low < medium < high — and a
// consumer renders the worst first.
const (
	SeverityLow = "low"
	// SeverityMedium is declared, ranked and reserved, but is emitted by NO
	// rule in this phase. It exists so the ladder is complete and so a later
	// rule has a rung to land on; a reader must not go hunting for a producer.
	// In particular, a phase the ROADMAP declares whose directory does not
	// exist is deliberately not one: absence is state, not damage.
	SeverityMedium = "medium"
	SeverityHigh   = "high"
)

// Problem is one reported damage. File is relative to the project root so a
// reported path never leaks the absolute location of the tree; Message is
// sanitized at construction, because it is rendered like any other model
// string.
type Problem struct {
	File     string
	Kind     string
	Severity string
	Message  string
}

// newProblem builds a sanitized problem. The single constructor is the reason
// neither File nor Message can reach a presenter unsanitized: a path component
// is filesystem-supplied text like any other, so it passes the same
// parse-boundary filter the model's other strings do (ROBUST-03).
func newProblem(file, kind, severity, format string, args ...any) Problem {
	return Problem{
		File:     log.Sanitize(file),
		Kind:     kind,
		Severity: severity,
		Message:  log.Sanitize(fmt.Sprintf(format, args...)),
	}
}

// AddProblem appends a problem to the model's list. It keeps the append site
// single so `problems` is never accidentally left nil.
func (m *Model) AddProblem(p Problem) {
	if m.Problems == nil {
		m.Problems = make([]Problem, 0, 1)
	}
	m.Problems = append(m.Problems, p)
}
