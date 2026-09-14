package tui

// This file is the recap view: the interactive half of D-10's report grammar.
// The root level IS the mirror's sectioned report — the same headings, the same
// glyphs, the same count column — rendered through internal/render's exported
// vocabulary rather than a second spelling of it, so the screen and the text
// mirror cannot drift apart.
//
// Two disciplines bind every line here. The recap renders what the parsed model
// derived and derives nothing itself (D-12): the current phase, the stopped-at
// phase, every glyph, every count and every problem clause arrive on the model.
// And the body wraps rather than cuts (D-04): the viewport is created with soft
// wrap on, under which the component wraps a long line and SetXOffset is a
// documented no-op, so a narrow pane costs no content and the recap has nothing
// to pan.

import (
	"fmt"
	"path/filepath"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/lmarques/efx-next/internal/gsd"
	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/render"
)

// recapLoadError is the recap's no-model failure state: one fixed literal, the
// same one-line shape the log's empty states use, naming the one action that
// can change it. The underlying parse error never enters the frame — it says
// nothing a reader can act on beyond the retry (T-02-04's discipline).
const recapLoadError = "could not read the project root - r retries"

// D-07's empty state, in the log's empty-state convention: a heading, then a
// dim body line naming what the recap reads and the GSD commands that create
// it. It is a state, not an error — frame composition, key handling and the
// exit code are the populated case's, and Tab still returns to the log.
const (
	recapEmptyHeading = "no .planning/ found"
	recapEmptyBody    = "reads .planning/ROADMAP.md, .planning/STATE.md and the phase directories - create them with the GSD commands (/gsd-new-project, /gsd-plan-phase)"
)

// recapMsg carries one parse result onto the update goroutine. gen is the parse
// epoch that produced it: a result a retry has superseded is dropped rather
// than published.
type recapMsg struct {
	gen   int
	model gsd.Model
	err   error
}

// recapState is the recap view's own state: the parsed model it renders, the
// load state around that parse and the view's own viewport. It lives on the
// model rather than being rebuilt on entry, which is what makes the Tab cycle
// lossless (D-06). The viewport is deliberately separate from the log's — two
// viewports, one owner each (Pitfall 8): no recap code path writes m.vp, and no
// log code path writes this one.
type recapState struct {
	// model is the parsed project, rendered as-is: every figure the recap shows
	// is read from it and nothing is recomputed here (D-12).
	model gsd.Model
	// valid is true once a parse has landed. It is what separates "no model
	// yet" from a model that carries no phases, which render differently.
	valid bool
	// loading is true while one parse is in flight; a second parse is a no-op
	// while it holds.
	loading bool
	// failed is true when a parse returned an error and no model has landed: the
	// body then carries the fixed retry line rather than a blank band. A failed
	// re-parse never discards a model already on screen — a refresh keeps the
	// last good read (D-05's keep-last-good discipline).
	failed bool
	// vp is the body band's window. Soft wrap is on for the viewport's whole
	// life: under it a long line wraps instead of being cut and SetXOffset is a
	// no-op, which is the whole of D-04's wrap-not-pan rule. The scroll
	// position is a wrapped-line offset, the component's own unit under soft
	// wrap.
	vp viewport.Model
}

// newRecapState builds the recap's zero state and its viewport.
func newRecapState() recapState {
	vp := viewport.New()
	vp.SoftWrap = true
	return recapState{vp: vp}
}

// enterRecap starts the recap's first parse, and is a no-op once a parse has
// landed or is already in flight: entering the view never discards what it
// holds (D-06).
func (m *model) enterRecap() tea.Cmd {
	if m.recap.valid || m.recap.loading {
		return nil
	}
	return m.startRecapParse()
}

// startRecapParse launches one parse under a fresh epoch. The work leaves the
// update goroutine as a command — the parse reads the filesystem, and Update
// performs no I/O — and the epoch guard drops a result a later parse has
// superseded.
func (m *model) startRecapParse() tea.Cmd {
	if m.recapParse == nil {
		return nil
	}
	m.recapGen++
	m.recap.loading = true
	m.recap.failed = false
	return parseRecap(m.recapParse, m.recapGen)
}

// parseRecap is the parse seam's command half: it runs the seam and returns its
// result as a recapMsg. It is a package-level function so the message a real
// parse produces and the message a test produces have one shape.
func parseRecap(parse func() (gsd.Model, error), gen int) tea.Cmd {
	return func() tea.Msg {
		model, err := parse()
		return recapMsg{gen: gen, model: model, err: err}
	}
}

// recapKey is the recap view's key table. It runs after the mode ladder and
// after the shared switch binding, so the prompt and the help overlay already
// own their keys by the time this is reached. The vertical movement keys scroll
// the recap's own viewport; the horizontal ones are deliberately absent,
// because D-04 leaves the recap nothing to pan.
func (m *model) recapKey(msg tea.KeyPressMsg) tea.Cmd {
	switch {
	case keyMatches(msg, m.keys.Help):
		m.openHelp()
	case keyMatches(msg, m.keys.Quit):
		return tea.Quit
	case keyMatches(msg, m.keys.Esc):
		// Esc at the root level is a no-op: it never leaves the program — q and
		// ctrl+c keep the only quit jobs (RECAP-02's resolved edge).
	case keyMatches(msg, m.keys.Refresh):
		// `r` re-reads the project root: the retry the failure line advertises,
		// and an explicit user action rather than a schedule. A model already on
		// screen stays while the new parse runs.
		return m.startRecapParse()
	case keyMatches(msg, m.keys.Up, m.keys.Down, m.keys.PageDown, m.keys.PageUp,
		m.keys.HalfDown, m.keys.HalfUp):
		var cmd tea.Cmd
		m.recap.vp, cmd = m.recap.vp.Update(msg)
		return cmd
	}
	return nil
}

// recapBodyRows is the recap's body band: the log's band less the one row the
// breadcrumb band takes. It is floored at one row so a pane at the 4-row floor
// still composes a frame of exactly its height (banner + breadcrumb + body +
// footer).
func (m *model) recapBodyRows() int { return max(1, m.paneBodyRows()-1) }

// recapBody is the recap's body, whole: the two states the view has before a
// model lands, and otherwise the root level's sectioned report. The band is
// never blank — a view with nothing to say says which state it is in.
func (m *model) recapBody() []string {
	switch {
	case !m.recap.valid && m.recap.failed:
		return []string{render.Style(recapLoadError, render.SGRDim, m.profile.Enabled)}
	case !m.recap.valid:
		return []string{render.Style(loadingLabel, render.SGRBoldYellow, m.profile.Enabled)}
	case !m.recap.model.Project.HasPlanning:
		// Outside a GSD project the recap says so deliberately rather than
		// rendering a zero-phase report that would read as a broken project
		// (D-07, RECAP-05).
		return m.recapEmptyState()
	}
	return m.recapRootBody()
}

// recapEmptyState is D-07's outside-a-project frame: the log's empty-state
// convention — a heading, then the dim body naming what the recap reads and how
// to get one. The heading is unstyled and the body dim, exactly as the log's
// empty states are, because this is a state and not an error to alert on.
func (m *model) recapEmptyState() []string {
	return []string{
		recapEmptyHeading,
		render.Style(recapEmptyBody, render.SGRDim, m.profile.Enabled),
	}
}

// recapBreadcrumb is the frame's header band in the recap view: the view's own
// name and the project it is showing. The project part is the parsed model's
// published Root — the path the CLI resolved, never os.Getwd — and it appears
// only once a model has landed, because a breadcrumb naming a root the recap
// has not read yet would claim a read that has not happened. The line is cut
// rather than wrapped: a band is exactly one row, and this is the frame's
// chrome, not the body the wrap rule governs (D-04).
func (m *model) recapBreadcrumb() string {
	line := "recap"
	if m.recap.valid {
		if root := m.recap.model.Project.Root; root != "" {
			// The directory name is a filesystem string, not an artifact: it
			// crosses the same sanitizing boundary as the filter text before it
			// can reach the frame (T-04-01).
			line += " > " + log.Sanitize(filepath.Base(root))
		}
		if milestone := m.recap.model.Project.Milestone; milestone != "" {
			line += " · milestone " + milestone
		}
	}
	return truncateCells(render.Style(line, render.SGRBoldYellow, m.profile.Enabled), m.width)
}

// recapSectionHeader is one section's heading line. The headings are the
// mirror's own exported constants, styled the way the mirror styles them, so
// the two surfaces cannot end up with two spellings of one grammar (D-10).
func (m *model) recapSectionHeader(title string) string {
	return render.Style(title, render.SGRBoldYellow, m.profile.Enabled)
}

// recapPhaseRow is one Phases-section row: the mirror's own row builder over
// the model the recap actually rendered. The phase pointer is an element of
// that model's inventory, so the current-phase glyph resolves by pointer
// identity against the model's own derived field — the renderer asks the model,
// it never re-runs the derivation (D-12).
func (m *model) recapPhaseRow(ph *gsd.Phase, countColumn int) string {
	return render.RecapPhaseLine(m.recap.model, ph, countColumn, m.profile)
}

// recapRootBody is the root level: D-10's sectioned report, assembled from the
// mirror's exported vocabulary — the same heading constants, the same glyphs,
// the same measured count column and the same body lines the headless mirror
// writes. Nothing here derives a fact: every glyph, every count and every
// clause arrives on the parsed model (D-12). The one line the mirror does not
// carry is the Position section's progress line, and it too is read from the
// model — from Totals, never from STATE.md's declared counters (D-09).
func (m *model) recapRootBody() []string {
	mdl := m.recap.model
	countColumn := render.RecapCountColumn(mdl)

	lines := make([]string, 0, len(mdl.Phases)+len(mdl.State.Blockers)+10)
	lines = append(lines, m.recapSectionHeader(render.RecapHeadingPosition))
	lines = append(lines, render.RecapPositionLines(mdl)...)
	lines = append(lines, recapProgressLine(mdl))
	lines = append(lines, "")

	lines = append(lines, m.recapSectionHeader(render.RecapHeadingPhases))
	for i := range mdl.Phases {
		lines = append(lines, m.recapPhaseRow(&mdl.Phases[i], countColumn))
	}
	lines = append(lines, "")

	lines = append(lines, m.recapSectionHeader(render.RecapHeadingAttention))
	lines = append(lines, render.RecapAttentionLines(mdl)...)
	lines = append(lines, "")
	return lines
}

// recapProgressLine is the Position section's derived progress: the phase and
// plan counts, read from Totals. STATE.md's own counters are deliberately not
// an input — the whole point of the line is that a derived figure and a
// declared one can disagree (D-09), and the derived one is the number the
// screen shows.
func recapProgressLine(mdl gsd.Model) string {
	return fmt.Sprintf("%sphases %d/%d · plans %d/%d", render.RecapIndent,
		mdl.Totals.CompletePhases, mdl.Totals.Phases, mdl.Totals.Summaries, mdl.Totals.Plans)
}
