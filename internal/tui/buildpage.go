package tui

// This file is D-07's output page: the run the measured line bounds, whole. It
// owns the page's composition and nothing else — the level it joins already
// owns the scrolling, the frame and the keys, and Enter and Escape reach it
// through the same handlers as every other page.
//
// It builds []recapRow through the same helpers the other bodies use, so the
// page builder, recapPublish and the block viewport accept it without knowing it
// exists. The command's name is the block's title, so the rows no longer lead
// with a heading of their own.
// The retained diagnostics are rendered as they were captured: the runner
// sanitized each line at the parse boundary, before the classifier and before
// retention, so Result.Errors is safe by construction and a second pass here
// would rewrite content that has already been through the boundary once. That
// is why this file contains no call to the sanitizer and never will: the gate
// that asserts it is the reminder that the boundary is upstream.

import (
	"fmt"
	"time"

	"github.com/electroheadfx/efx-next/internal/measured"
	"github.com/electroheadfx/efx-next/internal/render"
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
// run's outcome, the retained diagnostics, and the two closing notices — how
// many lines the reader had to shorten, and how many accepted diagnostics did
// not fit. Both are stated from the result's own tally rather than from a
// comparison against the retained lines, so neither notice and the capture can
// disagree about what was cut or dropped.
//
// The outcome line is composed from the result alone and carries no age: the
// page is built when the level is entered and the age lives on the measured line
// the reader left, which is the line that is recomposed as the instant moves.
func (m *model) buildPageRows() []recapRow {
	var rows []recapRow
	r := m.measuredRun(m.recap.run)
	if !r.held {
		// reachable only if a page were opened with nothing behind it, which the
		// row's identity rule prevents; it exists so the page states its own
		// emptiness instead of rendering an outcome over nothing.
		return recapTextRows(m.buildPageDim(buildPageNoRun))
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
	// The two closing notices, in the order the reader needs them: what they are
	// looking at before what they are not. The truncation notice qualifies the
	// lines above it, and the omission notice accounts for the lines that were
	// never printed. The reverse order also reads plausibly — the page would
	// still state every fact either way — which is why the argument is written
	// down here rather than left for the next editor to rediscover.
	if r.res.TruncatedLines > 0 {
		rows = append(rows, recapTextRows(m.buildPageDim(buildPageTruncation(r.res.TruncatedLines)))...)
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

// buildPageTruncation is the page's other closing notice: how many of the lines
// above it the reader had to cut, and the bound they were cut to. It is a
// sentence rather than a bare number for buildPageOmission's reason — a reader
// who counted the lines would otherwise be told nothing about their shape — and
// the count is the result's own, passed in rather than recomputed, because a page
// that derived its own figure could state a number the capture never had.
//
// It qualifies the evidence rather than the count. A cut line is still observed
// by the rule, so the figure above it stands, but a diagnostic whose message ran
// long is a line the run could only partly hold: Result.TruncatedLines was
// written for exactly this sentence, and until this notice existed nothing read
// it (T-05-14, T-05-50).
//
// The notice lives on this page and not on the measured row, deliberately: the
// row is one line at the narrow tier's width and already carries the figure, the
// shortfall and the age, while a shortened line is a fact about the run's
// evidence — and the evidence is what this page holds.
func buildPageTruncation(truncated int) string {
	return fmt.Sprintf("%d %s shortened to %d bytes", truncated, lineNoun(truncated), measured.MaxLineBytes)
}

// lineNoun is the truncation notice's noun, singular at one. It is errorNoun's
// sibling in shape and its neighbour in purpose — a count's noun lives beside
// the sentence that spends it — which is why it is declared here rather than
// moved beside errorNoun in recap.go: each of the two sits where it is read.
func lineNoun(n int) string {
	if n == 1 {
		return "line"
	}
	return "lines"
}
