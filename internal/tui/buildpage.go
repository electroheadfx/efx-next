package tui

// This file is D-07's output page: the run the measured line bounds, whole. It
// owns the page's composition and nothing else — the level it joins already
// owns the scrolling, the frame and the keys, and Enter and Escape reach it
// through the same handlers as every other page.
//
// It builds []recapRow through the same helpers the other bodies use, so
// recapRows, recapPublish and the viewport accept it without knowing it exists.
// The retained diagnostics are rendered as they were captured: the runner
// sanitized each line at the parse boundary, before the classifier and before
// retention, so Result.Errors is safe by construction and a second pass here
// would rewrite content that has already been through the boundary once. That
// is why this file contains no call to the sanitizer and never will: the gate
// that asserts it is the reminder that the boundary is upstream.

import (
	"fmt"
	"time"

	"github.com/lmarques/efx-next/internal/measured"
	"github.com/lmarques/efx-next/internal/render"
)

// The page's two empty states. They are different sentences because they are
// different facts: nothing has been run, or something was and it had nothing to
// say. A blank page would be a third statement — one the tool cannot make — and
// it would be read as a rendering fault, which is exactly what a reader would
// then report.
const (
	buildPageNoRun = "no run yet"
	// buildPageNoOutput says what was counted rather than what was read,
	// because that is what the page holds: the runner retains the diagnostics
	// its rule accepted, not the command's whole output, so "no output" would be
	// a claim about a stream the page never received.
	buildPageNoOutput = "the run counted no diagnostics"
)

// buildPageRows is the output page for the command the level is showing: the
// heading its siblings lead with, the run's outcome, the retained diagnostics,
// and the count of what did not fit — stated from the result's own tally rather
// than from a comparison against the retained lines, so the notice and the
// capture cannot disagree about what was dropped.
//
// The outcome line is composed from the result alone and carries no age: the
// page is built when the level is entered and the age lives on the measured line
// the reader left, which is the line that is recomposed as the instant moves.
func (m *model) buildPageRows() []recapRow {
	rows := recapTextRows(m.recapSectionHeader(m.recap.run.label()))
	r := m.measuredRun(m.recap.run)
	if !r.held {
		// reachable only if a page were opened with nothing behind it, which the
		// row's identity rule prevents; it exists so the page states its own
		// emptiness instead of rendering a heading over nothing.
		return append(rows, recapTextRows(m.buildPageDim(buildPageNoRun))...)
	}
	rows = append(rows, recapTextRows(m.buildPageDim(m.buildPageOutcome(r.res)))...)
	if len(r.res.Errors) == 0 {
		rows = append(rows, recapTextRows(m.buildPageDim(buildPageNoOutput))...)
	}
	// The retained lines are rendered verbatim, with the body's own indent: a
	// diagnostic is quoted evidence, and a page that reflowed it would be the
	// reader's second source of truth about a line the runner already read. The
	// viewport's soft wrap is on for the view's whole life, so a long line wraps
	// rather than being cut — the page gets the narrow-pane behaviour from the
	// component instead of truncating what it captured.
	for _, line := range r.res.Errors {
		rows = append(rows, recapTextRows(render.RecapIndent+line)...)
	}
	if r.res.DroppedErrors > 0 {
		rows = append(rows, recapTextRows(m.buildPageDim(buildPageOmission(r.res.DroppedErrors)))...)
	}
	return rows
}

// buildPageDim is the page's non-evidence register: the outcome and the two
// states that are not output are facts about the run rather than the run's own
// words, and the dim register is what tells the reader which of the two they are
// looking at. The diagnostics themselves are never dimmed — they are the page.
func (m *model) buildPageDim(s string) string {
	return render.Style(s, render.SGRDim, m.profile.Enabled)
}

// buildPageOutcome is the run's status: how it ended, how long it took, and the
// count with the rule that produced it — the same four facts the measured line
// carries, in the same order, so the page's headline and the line the reader
// pressed Enter on cannot read as two different runs.
//
// The status is named and not styled: the register belongs to the count, which
// keeps it through the same helper the measured line uses, so a page and the
// line that opened it cannot colour the same number two ways. A timeout replaces
// the exit status rather than joining it, because a signalled process's status is
// not a status a reader can act on, while being stopped by the bound is.
func (m *model) buildPageOutcome(res measured.Result) string {
	status := fmt.Sprintf("exit %d", res.ExitCode)
	if res.TimedOut {
		status = runTimedOut
	}
	count := m.measuredRunCount(res)
	return fmt.Sprintf("%s · %s · %s · %s",
		status, res.Duration.Round(time.Millisecond), count, res.Classification.Method)
}

// buildPageOmission is the closing notice: how many diagnostics the rule
// accepted that the retained head could not hold. The number is the result's own
// dropped count, passed in rather than recomputed, because a page that derived
// its own notice could state a total the capture never had.
//
// It is a sentence and not a bare count for the same reason the section's rows
// qualify their figures: a reader who counted the lines below it would otherwise
// find fewer than the run reported and have no way to tell whether the page had
// dropped them or never received them.
func buildPageOmission(dropped int) string {
	return fmt.Sprintf("%d more %s not shown", dropped, errorNoun(dropped))
}
