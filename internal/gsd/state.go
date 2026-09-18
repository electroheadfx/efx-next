package gsd

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/electroheadfx/efx-next/internal/log"
)

// stateFile is the one place STATE.md's name is spelled.
const stateFile = "STATE.md"

// readState reads STATE.md and returns the D-03 extract plus the milestone
// label the file carries.
//
// The extract is deliberately small: the frontmatter's status and identity
// scalars, the Current Position block, the Blockers/Concerns list, the Pending
// Todos list and the resume pointer. Performance Metrics, Accumulated Context
// and the per-plan metrics tables are not read.
//
// A missing STATE.md yields the zero State and no problem: a project with no
// STATE is a state, not damage. An unreadable one is damage reported as data.
// A damaged frontmatter region — one that never closed, one that does not decode
// and one read through the cap — degrades the extract to the empty State with
// exactly one problem, because a body that may sit inside an unterminated region
// must not be published as if it were settled.
func readState(root string) (State, string, []Problem) {
	state := State{
		Blockers:     []string{},
		PendingTodos: []string{},
	}
	problems := make([]Problem, 0)
	path := filepath.Join(planningDir(root), stateFile)

	data, err := readArtifact(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return state, "", problems
		}
		problems = append(problems, newProblem(
			relTo(root, path), KindUnreadable, SeverityHigh, "read %s: %v", relTo(root, path), err))
		return state, "", problems
	}

	raw, fmProblems := classifyFrontmatterRegion(path)
	if len(fmProblems) > 0 {
		// Damaged frontmatter degrades the extract to the empty State with
		// exactly one problem rather than reading a body that may sit inside an
		// unterminated region: the file keeps its place in the model, none of
		// its fields are published, and the damage is what the model says about
		// it.
		return state, "", fmProblems
	}

	milestone := ""
	body := data
	if raw != nil {
		// Frontmatter scalars are re-read from the raw text, never from the
		// decoded value: `current_phase: 02` and `gsd_state_version: 1.0` are
		// identifiers, and a YAML decode would render them 2 and 1.
		state.Status = frontmatterScalar(raw, "status")
		state.CurrentPhase = frontmatterScalar(raw, "current_phase")
		state.StoppedAt = frontmatterScalar(raw, "stopped_at")
		state.LastUpdated = frontmatterScalar(raw, "last_updated")
		milestone = frontmatterScalar(raw, "milestone")
		state.ResumeFile = firstScalar(raw, "resume_file", "resume-file", "resume file")
		state.Progress = RawProgress{
			TotalPhases:     frontmatterScalar(raw, "total_phases"),
			CompletedPhases: frontmatterScalar(raw, "completed_phases"),
			TotalPlans:      frontmatterScalar(raw, "total_plans"),
			CompletedPlans:  frontmatterScalar(raw, "completed_plans"),
		}
		if _, b, ok := SplitFrontmatter(data); ok {
			body = b
		}
	}

	lines := splitLines(body)
	state.Position = scanCurrentPosition(lines)
	state.Blockers = scanBulletBlock(lines, "Blockers/Concerns")
	state.PendingTodos = scanBulletBlock(lines, "Pending Todos")
	if state.ResumeFile == "" {
		state.ResumeFile = resumeLine(lines)
	}
	state = sanitizeState(state)
	return state, log.Sanitize(milestone), problems
}

// frontmatterScalar re-reads one frontmatter scalar as written, sanitized.
func frontmatterScalar(raw []byte, key string) string {
	v, _ := rawScalar(raw, key)
	return log.Sanitize(v)
}

// firstScalar returns the first of several alternative spellings.
func firstScalar(raw []byte, keys ...string) string {
	for _, key := range keys {
		if v, ok := rawScalar(raw, key); ok {
			return log.Sanitize(v)
		}
	}
	return ""
}

// sanitizeState runs every extracted string through the parse-boundary
// sanitizer. It is applied once, here, at model entry — never at render time.
func sanitizeState(s State) State {
	s.Status = log.Sanitize(s.Status)
	s.CurrentPhase = log.Sanitize(s.CurrentPhase)
	s.StoppedAt = log.Sanitize(s.StoppedAt)
	s.LastUpdated = log.Sanitize(s.LastUpdated)
	s.Position.Phase = log.Sanitize(s.Position.Phase)
	s.Position.Plan = log.Sanitize(s.Position.Plan)
	s.Position.Status = log.Sanitize(s.Position.Status)
	s.Position.LastActivity = log.Sanitize(s.Position.LastActivity)
	s.ResumeFile = log.Sanitize(s.ResumeFile)
	return s
}

// scanCurrentPosition reads the `## Current Position` block's four lines.
func scanCurrentPosition(lines []string) Position {
	var pos Position
	start, end, ok := sectionBounds(lines, "current position")
	if !ok {
		return pos
	}
	for _, line := range lines[start:end] {
		text := strings.TrimSpace(line)
		switch {
		case hasLabel(text, "Phase"):
			pos.Phase = strings.TrimSpace(stripLabel(text, "Phase"))
		case hasLabel(text, "Plan"):
			pos.Plan = strings.TrimSpace(stripLabel(text, "Plan"))
		case hasLabel(text, "Status"):
			pos.Status = strings.TrimSpace(stripLabel(text, "Status"))
		case hasLabel(text, "Last activity"):
			pos.LastActivity = strings.TrimSpace(stripLabel(text, "Last activity"))
		}
	}
	return pos
}

// scanBulletBlock reads a section's `- ` bullets, the shape both the
// Blockers/Concerns and the Pending Todos blocks use.
func scanBulletBlock(lines []string, want string) []string {
	out := make([]string, 0)
	for i, line := range lines {
		text, isHeading := headingText(line)
		if !isHeading || !strings.Contains(strings.ToLower(strings.TrimSpace(text)), strings.ToLower(want)) {
			continue
		}
		lv, _ := headingLevel(line)
		start, end := sectionEndAt(lines, i, lv)
		for _, body := range lines[start:end] {
			item, ok := bulletItem(body)
			if !ok {
				continue
			}
			out = append(out, log.Sanitize(item))
		}
		return out
	}
	return out
}

// bulletItem strips a markdown bullet marker from a line.
func bulletItem(line string) (string, bool) {
	trimmed := strings.TrimLeft(line, " \t")
	if !strings.HasPrefix(trimmed, "- ") && !strings.HasPrefix(trimmed, "* ") {
		return "", false
	}
	item := strings.TrimSpace(trimmed[2:])
	if item == "" || item == "---" {
		return "", false
	}
	return item, true
}

// resumeLine finds the body's `Resume file:` pointer.
func resumeLine(lines []string) string {
	for _, line := range lines {
		text := strings.TrimSpace(line)
		if hasLabel(text, "Resume file") {
			return strings.TrimSpace(stripLabel(text, "Resume file"))
		}
	}
	return ""
}

// hasLabel reports whether a line carries a `Label:` prefix.
func hasLabel(text, label string) bool {
	if len(text) <= len(label) {
		return false
	}
	if !strings.EqualFold(text[:len(label)], label) {
		return false
	}
	return strings.HasPrefix(text[len(label):], ":")
}

// stripLabel returns a line's value after its `Label:` prefix.
func stripLabel(text, label string) string {
	return strings.TrimPrefix(text[len(label):], ":")
}
