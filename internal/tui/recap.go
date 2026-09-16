package tui

// This file is the recap view: the interactive half of D-10's report grammar.
// The root level IS the mirror's sectioned report — the same headings, the same
// glyphs, the same count column — rendered through internal/render's exported
// vocabulary rather than a second spelling of it, so the screen and the text
// mirror cannot drift apart.
//
// Below the root the recap is D-01's drill-down: Enter descends from the
// project into a phase and from a phase into one plan, Esc comes back up, and
// each level owns the whole body band. Three disciplines bind every line here.
//
// The recap renders what the parsed model derived and derives nothing itself
// (D-12): the current phase, every glyph, every count and every problem clause
// arrive on the model. The one grouping the view performs — a phase's plans by
// the wave their own frontmatter declares (D-02) — is a row layout, never a
// second derivation of a fact.
//
// The body is a page of blocks (recap_layout.go): every block is a bordered
// rectangle whose title sits in its top rule, every block carries its own
// viewport, and the page is composed — once per event, never per frame — into
// m.recap.frame, which body() slices. The composed frame measures exactly the
// pane, so the page never scrolls as a unit: a block that outgrows its rows
// scrolls inside them, and soft wrap is off inside a block, which is what gives
// the focused block's pan keys something to move.
//
// The root and the phase level are drawn through that mechanism; the plan and
// build levels still ride the shipping single-viewport path until task 3 moves
// them onto the same pages and deletes that path, viewport included.
//
// The cursor is an identity, never an offset — the anchor Phase 2 D-10
// established. Every level's selection is the entity's own key, so a level
// switch can restore it and a refresh can find the row again, and every level
// stores its own place — per block, the focus included — so ascending restores
// the level above rather than recomputing it (D-06).

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/lmarques/efx-next/internal/gsd"
	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/measured"
	"github.com/lmarques/efx-next/internal/render"
)

// recapLoadError is the recap's no-model failure state: one fixed literal, the
// same one-line shape the log's empty states use, naming the one action that
// can change it. The underlying parse error never enters the frame — it says
// nothing a reader can act on beyond the retry (T-02-04's discipline).
const recapLoadError = "could not read the project root - r retries"

// recapConfigError is the recap's refused-configuration statement: one fixed
// literal, in recapLoadError's shape, naming the file that was refused, the
// consequence the reader is meeting — no command is bound, which is why the run
// keys do nothing — and the one remedy the tool actually implements.
//
// The loader's own message never enters the frame, for recapLoadError's reason
// and one more worth stating here because the temptation is stronger: this text
// is produced by the user's own file, so it feels like the user's own words. It
// is not — it is a parser's diagnostic about a line number, and the frame's job
// is the one fact the reader acts on. m.measured.configErr is therefore read for
// whether it is set and never for what it says (T-05-41).
//
// The remedy is the user's edit, seen by the next launch: the configuration is
// read once, in the constructor, and no key re-reads it — so a line promising
// that some key retries the read would be the same class of lie as the silence
// this constant repairs. Should a reload key ever land, this literal is the one
// place that must change with it (A-05-21).
//
// The file is named through measured.ConfigFileName rather than spelled, so a
// rename moves the loader and the sentence that reports on it together.
const recapConfigError = measured.ConfigFileName +
	" refused - no commands bound; fix it and restart"

// D-07's empty state, in the log's empty-state convention: a heading, then a
// dim body line naming what the recap reads and the GSD commands that create
// it. It is a state, not an error — frame composition, key handling and the
// exit code are the populated case's, and Tab still returns to the log.
const (
	recapEmptyHeading = "no .planning/ found"
	recapEmptyBody    = "reads .planning/ROADMAP.md, .planning/STATE.md and the phase directories - create them with the GSD commands (/gsd-new-project, /gsd-plan-phase)"
)

// The phase level's own copy: a phase with no plan files states the zero in one
// line rather than descending into an empty band. It follows the log's
// empty-state convention — lower case, a state and not an error.
const recapNoPlans = "no plans in this phase"

// The two states an absent value renders as. `not declared` is what an optional
// the frontmatter never carried renders as — a wave, an autonomy — and `none`
// is what a list the artifact declares empty renders as. Neither is a default,
// and neither is reachable by a present value: 0, `false` and an empty list all
// render as themselves (T-04-07: an unknown must never read as a claim).
const (
	recapAbsent = "not declared"
	recapNone   = "none"
)

// vanishedLabel is D-17's announcement: the refresh found the level's subject
// gone and moved the view up to its nearest existing parent. It is a state
// literal, not an error — nothing is broken, the tree simply changed — and it
// clears on the next key press like every other state literal, never on a
// timer. The silent alternative would leave the user reading the root while
// believing they were still on the plan page they left.
const vanishedLabel = "selection removed - moved up"

// The wave header's fold glyphs: expanded and collapsed. They sit in the column
// the mirror's phase glyphs occupy, so the two levels read as one vertical
// grammar.
const (
	recapFoldOpen   = "▾"
	recapFoldClosed = "▸"
)

// recapIndent2 is the second indent step, on top of the mirror's one level:
// a list's entries sit one step under their label, and the plan page's blocks
// one step under the page's own lines.
const recapIndent2 = render.RecapIndent + render.RecapIndent

// recapLevel is the drill-down level a frame shows (D-01). The levels replace
// each other: every level owns the whole body band, and the breadcrumb band in
// the frame's header is what names the path between them.
type recapLevel int

const (
	// recapLevelRoot is the project: the mirror's sectioned report.
	recapLevelRoot recapLevel = iota
	// recapLevelPhase is one phase's page: its plans grouped by wave (D-02).
	recapLevelPhase
	// recapLevelPlan is one plan's complete page (D-03).
	recapLevelPlan
	// recapLevelBuild is one configured command's output, whole — the run D-07
	// bounds on the measured line and then lets the reader open. It is a level
	// rather than a view for the reason the reader's two keys are two keys: the
	// way in is Enter on the line that named the count and the way out is the
	// same Escape every other page answers, so the drill-down has one grammar
	// and not two.
	recapLevelBuild
)

// recapRowKind is what a row is, and the row's kind — never its position — is
// what decides what Enter means on it.
type recapRowKind int

const (
	// recapRowText is a plain body line: never selectable, carrying no marker.
	recapRowText recapRowKind = iota
	// recapRowPhase is a phase row at the root: Enter descends into it.
	recapRowPhase
	// recapRowWave is a wave header at the phase level: Enter folds it (D-02).
	recapRowWave
	// recapRowPlan is a plan row at the phase level: Enter descends into it.
	recapRowPlan
	// recapRowBuild is one of the Measured section's two command rows: Enter
	// opens the run's output page, and only while a result stands behind it.
	recapRowBuild
)

// recapRow is one body line with the identity it carries. The identity is the
// entity's canonical key — a phase's ID, a plan's ID, a wave's phase-scoped
// key — never a row index: offsets are recomputed on every render and identity
// is not, which is what lets a level restore its cursor and a refresh find the
// row it was on again (Phase 2 D-10's anchor).
type recapRow struct {
	kind recapRowKind
	id   string
	text string
	// run is which of the two configured commands a recapRowBuild row names,
	// carried the way a phase row carries its phase: the level Enter opens is
	// the row's own subject, and a row that re-derived it from its text would be
	// a second answer to a question the row already answered. It is zero on
	// every other kind.
	run measuredRunKind
}

// recapTextRows wraps plain strings as unselectable rows.
func recapTextRows(lines ...string) []recapRow {
	rows := make([]recapRow, 0, len(lines))
	for _, line := range lines {
		rows = append(rows, recapRow{kind: recapRowText, text: line})
	}
	return rows
}

// recapOffset is one level's stored state: the identity of the row its cursor
// sat on and the offset its viewport was scrolled to, in the viewport's own
// wrapped-line unit. Storing the pair per level is what makes ascending restore
// the level above rather than recomputing it (D-06).
//
// A level drawn as a page of blocks stores its state through the other two
// fields instead, one recapBlockPlace per block. The legacy pair above belongs
// to the levels still riding the single viewport and is read by them alone; the
// pair is written into the same entry rather than beside it, so an excursion
// through a state page — which rides the frame path at every level — cannot
// clear a place the reader left.
type recapOffset struct {
	cursor string
	offset int
	// focus is the block the keyboard was in when the level was left, so a
	// return does not silently fall back to the page's primary block (D-06).
	focus string
	// places is one entry per block of the level's page — the cursor identity,
	// the scroll offset and the pan each block was left at. A block the page
	// does not draw at the moment (single-block mode) keeps its entry, so the
	// excursion costs no place.
	places map[string]recapBlockPlace
}

// recapState is the recap view's own state: the parsed model it renders, the
// load state around that parse, the level the user has walked to and the
// drawing path's own state. It lives on the model rather than being rebuilt on
// entry, which is what makes the Tab cycle lossless (D-06).
type recapState struct {
	// model is the parsed project, rendered as-is: every figure the recap shows
	// is read from it and nothing is recomputed here (D-12).
	model gsd.Model
	// valid is true once a parse has landed. It is what separates "no model
	// yet" from a model that carries no phases, which render differently.
	valid bool
	// failed is true when a parse returned an error and no model has landed: the
	// body then carries the fixed retry line rather than a blank band. A failed
	// re-parse never discards a model already on screen — a refresh keeps the
	// last good read (D-05's keep-last-good discipline).
	failed bool
	// vp is the legacy levels' body band, and it is deliberately separate from
	// the log's — two viewports, one owner each (Pitfall 8). Soft wrap is on for
	// its whole life: under it a long line wraps instead of being cut, which is
	// the shipping D-04 behaviour the plan and build levels keep until task 3
	// moves them onto the block path, after which this field and its readers are
	// deleted.
	vp viewport.Model
	// focus is the id of the block the keyboard is in. Tab walks the placement's
	// focus order and every movement key acts on this block alone (Pitfall 8's
	// one owner, read as one block rather than one view).
	focus string
	// placement is the last placed page: the drawn blocks, the page's whole
	// focus order and the band's dimensions. The key table reads it to find the
	// focused block's rows, its height and its viewport.
	placement recapPlacement
	// frame is the last composed frame — exactly the body band, exactly the
	// pane's width. body() returns it for the levels drawn as pages, so View()
	// slices a cache and composes nothing (the zero-idle-CPU promise,
	// T-260916bej-03).
	frame []string

	// level is the drill-down level on screen. It is state rather than a render
	// parameter, so the Tab cycle leaves the recap where the user left it
	// (D-06).
	level recapLevel
	// phaseID and planID are the canonical identities of the phase page and the
	// plan page being shown, empty at the levels above them.
	phaseID string
	planID  string
	// run is the command whose output page is being shown, and it is the build
	// page's identity exactly as phaseID and planID are the other pages': it is
	// what the level's slot is keyed by, so walking into the build page and back
	// out of the test page restores each one's own place. It is zero at every
	// level but the build one, and it is the reason the commands could not share
	// a single slot.
	run measuredRunKind
	// selectedID is the identity of the row the cursor sits on at the current
	// level — a phase ID at the root, a wave key or a plan ID inside a phase. It
	// is resolved against the level's rows on every publish, so a selection
	// whose entity left the model falls back to the level's default instead of
	// pointing at whatever row inherited its index.
	selectedID string
	// cursors is the per-level store: one entry per level slot — the root, every
	// phase and every plan page — holding the cursor identity and the scroll
	// offset that level was left at. No level can reset another, and ascending
	// restores rather than recomputes (D-06).
	cursors map[string]recapOffset
	// collapsed is the per-phase wave fold state, keyed by the wave's
	// phase-scoped key. Every wave starts expanded and a user's folds are
	// remembered for the session (the flagged assumption: collapsing is an
	// opt-in gesture, never a hidden default that makes a phase look empty).
	collapsed map[string]bool
	// vanished is D-17's announcement flag: the last published model no longer
	// carried the level's subject, so the view ascended and said so. It is set
	// only by recapReanchor beside a publication — a refresh that kept its
	// entity sets nothing — and cleared by the next key press (updateKey), the
	// state literals' clearing convention, never by a timer.
	vanished bool
}

// newRecapState builds the recap's zero state and the legacy viewport.
//
// Soft wrap is set here and belongs to the levels that still ride that
// viewport. The block viewports are not built here at all: the placement
// constructs them (recapPlaceBlock), each with soft wrap off, because their
// geometry is a function of the pane the page was placed in — a viewport built
// before the page is known would be a second, disagreeing answer.
func newRecapState() recapState {
	vp := viewport.New()
	vp.SoftWrap = true
	return recapState{
		vp:        vp,
		cursors:   map[string]recapOffset{},
		collapsed: map[string]bool{},
	}
}

// enterRecap starts the recap's planning source: every entry creates one and
// runs its first parse immediately, so the frame is populated within
// milliseconds on a warm tree (D-14). What the view already holds is not
// discarded — the model on screen stays while the fresh parse runs (D-06) —
// but it is re-read rather than trusted, because an agent may have written the
// tree since the last visit.
func (m *model) enterRecap() tea.Cmd {
	return m.startPlanningSource()
}

// recapKey is the recap view's key table. It runs after the mode ladder and
// after the shared switch binding, so the prompt and the help overlay already
// own their keys by the time this is reached. No movement key reaches a
// viewport while a level's cursor can move: the cursor owns the motion
// (Pitfall 8) and the follow below derives the offset from it — a movement key
// falls through to the band only when the cursor has no move left in that
// direction, so the rows below the last selectable row are reachable by
// keyboard (B-1, WINDOWS #36). The horizontal keys pan the focused block (D-04
// is superseded by the block model, whose own content clamps the pan), and
// `g`/`G` jump inside it rather than to the ends of a whole level.
func (m *model) recapKey(msg tea.KeyPressMsg) tea.Cmd {
	switch {
	case keyMatches(msg, m.keys.Help):
		m.openHelp()
	case keyMatches(msg, m.keys.Quit):
		return tea.Quit
	case keyMatches(msg, m.keys.Esc):
		// Esc has two jobs and the level decides which: below the root it
		// ascends one level (D-01), and at the root it leaves the recap for the
		// log — the way out Tab used to be, now that Tab belongs to the focus
		// cycle. It is still never a quit: `q` and ctrl+c keep those jobs
		// (RECAP-02's resolved edge).
		//
		// The leave runs cycleView's own teardown rather than a bare setView, so
		// the planning source is retired with the view: a watch must not outlive
		// the only surface that shows what it watches (D-14).
		if m.recap.level == recapLevelRoot {
			return m.cycleView()
		}
		m.ascend()
	case keyMatches(msg, m.keys.Enter):
		// Enter acts on the selected row: it descends into a phase or a plan and
		// folds a wave header. Which of the two it means is the row's kind, never
		// its position, and on the plan page it is a no-op.
		m.descend()
	case keyMatches(msg, m.keys.Refresh):
		// `r` re-reads the project root: the retry the failure line advertises,
		// and an explicit user action rather than a schedule. A model already on
		// screen stays while the new parse runs. The request goes to the running
		// source — it bypasses the debounce but never the serialization — and a
		// source that is not running is started instead, which is the recovery
		// for one that could not register.
		//
		// D-10's second trigger rides the same key for the same reason: `r` asks
		// the model to re-read what it is showing, and the measured figures are
		// part of what the recap root shows. It is not conditional on the parse
		// succeeding, and it is not a schedule.
		if src := m.planningRunning(); src != nil {
			src.Force()
			return m.startMeasuredRefresh()
		}
		return tea.Batch(m.startPlanningSource(), m.startMeasuredRefresh())
	case keyMatches(msg, m.keys.Build, m.keys.Test):
		// D-03's run keys: the two bindings exist only in a project whose
		// configuration declares the command, so this branch is reached only
		// for a command the user actually wrote — and pressing it is the only
		// thing in the program that starts a process (T-05-31). Which command
		// is the key's, never the row's: the measured section may be scrolled
		// away, and a key that ran whatever happened to be selected would be a
		// second, invisible owner of what executes.
		if keyMatches(msg, m.keys.Build) {
			return m.startMeasuredRun(runBuild)
		}
		return m.startMeasuredRun(runTest)
	case keyMatches(msg, m.keys.Up, m.keys.Down, m.keys.PageDown, m.keys.PageUp,
		m.keys.HalfDown, m.keys.HalfUp):
		if m.recapScrollsViewport() {
			// The plan page is a reader with no cursor — the one level where
			// Enter is a no-op — so movement scrolls it, exactly as the help
			// overlay's own viewport is scrolled. Nothing is bypassed: the
			// one-owner rule is about a cursor's rows, and this level has none.
			//
			// The reader's place is stored too, so a resize or a refresh
			// re-publishes the page at the offset it was left at (D-06).
			return m.recapViewportKey(msg)
		}
		// The cursor owns the motion while it can move (Pitfall 8): a press it
		// consumed returns here, the move's own publish having followed the
		// selection.
		if delta := m.recapMoveDelta(msg); delta != 0 && m.recapMove(delta) {
			return nil
		}
		// The one press the cursor cannot consume falls through to the focused
		// block, through the reader branch's own calls: the offset the block is
		// left scrolled to is stored under its own place, so a resize or a
		// refresh re-publishes the page where the reader left it (D-06). The
		// rows below the last selectable row — the KPI block's figures, and a
		// command row only while a result stands behind it — are reachable by
		// keyboard because of it (B-1, WINDOWS #36).
		return m.recapViewportKey(msg)
	case keyMatches(msg, m.keys.Top, m.keys.Bottom):
		// g/G jump inside the focused block: the cursor to its first or last
		// selectable row, and to the block's own top or bottom when it has
		// neither a row to land on nor a cursor at all.
		m.recapJump(keyMatches(msg, m.keys.Top))
	case keyMatches(msg, m.keys.Left, m.keys.Right):
		// h/l pan the focused block. The press goes to the block's own viewport
		// so the component's keymap applies the step the placement configured
		// (panStep), which is what makes the frame's behaviour and the
		// help overlay's claim about these keys one claim (T-260916bej-02).
		return m.recapViewportKey(msg)
	case keyMatches(msg, m.keys.Zero):
		// 0 resets the focused block's pan — the log's own meaning of the key,
		// read inside a block instead of inside the log's body.
		if vp := m.recapFocusedVP(); vp != nil {
			vp.SetXOffset(0)
			m.recapRepaint()
			m.recapStore()
		}
	}
	return nil
}

// recapViewportKey routes one press to the viewport it belongs to: the focused
// block's while the level is drawn as a page, and the legacy viewport alone at
// the levels that still ride it. It is the single place a key reaches a
// viewport, and it is where the offset the reader was left at is stored — so
// every path that scrolls or pans has the same two effects in the same order.
//
// A page that draws no block (a pre-page state, rule 11) has no viewport for
// any key to reach, and the press is inert: the frame is already exactly the
// pane and there is nothing inside it to move.
func (m *model) recapViewportKey(msg tea.KeyPressMsg) tea.Cmd {
	vp := m.recapFocusedVP()
	if vp == nil {
		if m.recapFramed() {
			return nil
		}
		vp = &m.recap.vp
	}
	var cmd tea.Cmd
	*vp, cmd = vp.Update(msg)
	m.recapRepaint()
	m.recapStore()
	return cmd
}

// recapJump is g/G over the focused block: the cursor moves to the block's first
// or last selectable row, and a block with no selectable row — the legacy
// reader levels, and a block whose only content is prose — scrolls to its own
// top or bottom instead. Publishing is the move's own follow, so a jump lands
// the row in view rather than only moving the selection.
func (m *model) recapJump(toTop bool) {
	if ids := m.recapSelectableIDs(m.recapCursorRows()); len(ids) > 0 {
		want := ids[0]
		if !toTop {
			want = ids[len(ids)-1]
		}
		m.recap.selectedID = want
		m.recapPublish()
		return
	}
	vp := m.recapFocusedVP()
	if vp == nil {
		if m.recapFramed() {
			return
		}
		vp = &m.recap.vp
	}
	if toTop {
		vp.GotoTop()
	} else {
		vp.GotoBottom()
	}
	m.recapRepaint()
	m.recapStore()
}

// recapScrollsViewport reports whether movement scrolls the recap's viewport
// instead of moving a cursor: true at the reader levels — the plan page and the
// output page — the levels with no selectable row.
//
// It is the whole of the output page's scrolling design. A reader with no rows
// to select is the case the plan page already is, so the page needs no mechanism
// of its own: the movement keys fall through to the viewport because this
// answers true, and they stop before the cursor arithmetic that would have
// nothing to move.
//
// The cursor levels reach the same band through the mirror of this rule: a
// movement key falls through to the viewport there exactly when the cursor
// cannot consume it, so the two mechanisms are one rule read from either side —
// the viewport is scrolled precisely when no cursor can take the key.
func (m *model) recapScrollsViewport() bool {
	return m.recap.level == recapLevelPlan || m.recap.level == recapLevelBuild
}

// recapMoveDelta is the row count a movement key moves the cursor by. The page
// keys move by the visible band and the half-page keys by half of it — computed
// in selectable rows rather than in wrapped lines, because the cursor lands on
// a row and not on a line.
func (m *model) recapMoveDelta(msg tea.KeyPressMsg) int {
	switch {
	case keyMatches(msg, m.keys.Down):
		return 1
	case keyMatches(msg, m.keys.Up):
		return -1
	case keyMatches(msg, m.keys.PageDown):
		return m.recapPageDelta(false)
	case keyMatches(msg, m.keys.PageUp):
		return -m.recapPageDelta(false)
	case keyMatches(msg, m.keys.HalfDown):
		return m.recapPageDelta(true)
	case keyMatches(msg, m.keys.HalfUp):
		return -m.recapPageDelta(true)
	}
	return 0
}

// recapPageDelta is one page step in rows: the focused block's visible band, or
// half of it for a half-page key, never below one row. The band is the block's
// rather than a pane-wide viewport's, because the block is the scroll unit now:
// a page key inside a short block must not step a tall neighbour's height.
func (m *model) recapPageDelta(half bool) int {
	delta := max(1, m.recapBandHeight())
	if half {
		delta = max(1, delta/2)
	}
	return delta
}

// recapBandHeight is the height of the band the cursor's page step reads: the
// focused block's content rows while the level is drawn as a page, and the
// legacy viewport's otherwise. Both are the rows the reader can see at once,
// which is the only thing the step is a function of.
func (m *model) recapBandHeight() int {
	if vp := m.recapFocusedVP(); vp != nil {
		return vp.Height()
	}
	return m.recap.vp.Height()
}

// descend acts on the selected row: Enter on a phase row opens that phase's
// page, Enter on a plan row opens that plan's page, Enter on a wave header
// folds it, Enter on a measured command row opens its output page, and Enter on
// a reader level is a no-op.
func (m *model) descend() {
	row, ok := m.recapSelectedRow()
	if !ok {
		return
	}
	switch row.kind {
	case recapRowWave:
		// Toggling changes the fold set and nothing else: the cursor stays on
		// the header it toggled, so a second Enter undoes the first (D-02).
		m.toggleWave(row.id)
	case recapRowPhase:
		m.recapEnter(recapLevelPhase, row.id, "")
	case recapRowPlan:
		m.recapEnter(recapLevelPlan, m.recap.phaseID, row.id)
	case recapRowBuild:
		m.recapEnterRun(row.run)
	}
}

// ascend leaves the current level for the one above it: the plan page returns
// to its phase, the output page returns to the report it was opened from, a
// phase returns to the root, and the root stays put (D-01).
func (m *model) ascend() {
	switch m.recap.level {
	case recapLevelPlan:
		m.recapEnter(recapLevelPhase, m.recap.phaseID, "")
	case recapLevelBuild:
		m.recapEnter(recapLevelRoot, "", "")
	case recapLevelPhase:
		m.recapEnter(recapLevelRoot, "", "")
	}
}

// recapEnter moves to a level: the current level's cursor and scroll are stored
// under its own slot before the move, the new level's are looked up and applied,
// and the body is re-published. Storing before the move is what makes the round
// trip lossless in both directions (D-06).
func (m *model) recapEnter(level recapLevel, phaseID, planID string) {
	m.adoptLevel(level, phaseID, planID, 0)
}

// recapEnterRun opens one command's output page. It is the same move as
// recapEnter with the third identity filled in instead of the first two, so the
// build page inherits the storage, the restore and the publish rather than
// re-implementing them beside the cursor levels.
func (m *model) recapEnterRun(kind measuredRunKind) {
	m.adoptLevel(recapLevelBuild, "", "", kind)
}

// adoptLevel is the one move: the level, the identities it names and the
// cursor. Every identity is parked here rather than left over from the level
// being left, so a level cannot inherit a subject it does not show — a phase ID
// standing while the build page is open would key the build page's slot to a
// phase, and walking back into the phase would restore the wrong place.
func (m *model) adoptLevel(level recapLevel, phaseID, planID string, run measuredRunKind) {
	m.recapStore()
	m.recap.level, m.recap.phaseID, m.recap.planID, m.recap.run = level, phaseID, planID, run
	// The place belongs to the level that owned it: the level being entered
	// restores its own cursor — and, on a page, the block the keyboard was in —
	// from its own store, and its defaults when it has neither (the page's
	// primary block, then the level's first selectable row).
	entry := m.recap.cursors[m.recapSlot()]
	m.recap.selectedID, m.recap.focus = entry.cursor, entry.focus
	m.recapPublish()
}

// toggleWave folds one wave group open or closed (D-02).
func (m *model) toggleWave(key string) {
	if m.recap.collapsed == nil {
		m.recap.collapsed = map[string]bool{}
	}
	m.recap.collapsed[key] = !m.recap.collapsed[key]
	m.recapPublish()
}

// recapSlot is the current level's storage key: the root, one slot per phase
// page and one per plan page. The phase level is keyed by the phase, so walking
// into a second phase never inherits the first one's place.
func (m *model) recapSlot() string {
	switch m.recap.level {
	case recapLevelPhase:
		return "phase:" + m.recap.phaseID
	case recapLevelPlan:
		return "plan:" + m.recap.planID
	case recapLevelBuild:
		// One slot per command, so the build's place is the build's: the two
		// pages are opened independently and neither may inherit the other's
		// scroll just because both are output pages.
		return "build:" + m.recap.run.label()
	}
	return "root"
}

// recapStore records the current level's state under its own slot: the pair the
// legacy levels read, the focus and the per-block places a page reads, or — at
// a pre-page state, which is drawn as a page at every level — the focus and
// whatever places the level already carried.
//
// The two halves are merged into the entry rather than one replacing the other,
// and that is what makes an excursion through a state page lossless: a level
// that shows a state while its model is loading writes the page half, and the
// level it becomes when the model lands still finds the pair it left.
func (m *model) recapStore() {
	if m.recap.cursors == nil {
		m.recap.cursors = map[string]recapOffset{}
	}
	entry := m.recap.cursors[m.recapSlot()]
	entry.cursor = m.recap.selectedID
	if m.recapFramed() {
		entry.focus = m.recap.focus
		entry.places = m.recapFramePlaces(entry.places)
	} else {
		entry.offset = m.recap.vp.YOffset()
	}
	m.recap.cursors[m.recapSlot()] = entry
}

// recapFramePlaces is the level's per-block store, updated from the frame's
// drawn blocks: every block the page drew contributes the scroll and pan it is
// at — and its cursor, while the keyboard is in it — and every block the page
// did not draw keeps the entry it had, which is what makes the single-block
// degrade cost no place.
func (m *model) recapFramePlaces(prev map[string]recapBlockPlace) map[string]recapBlockPlace {
	out := make(map[string]recapBlockPlace, len(prev)+len(m.recap.placement.blocks))
	for id, place := range prev {
		out[id] = place
	}
	for i := range m.recap.placement.blocks {
		block := &m.recap.placement.blocks[i]
		place := out[block.spec.id]
		place.offset, place.pan = block.vp.YOffset(), block.vp.XOffset()
		if block.spec.id == m.recap.focus {
			place.cursor = m.recap.selectedID
		}
		out[block.spec.id] = place
	}
	return out
}

// recapStored is the offset the current level was left at, zero when it has
// never been left. It is the legacy levels' reader; a level drawn as a page
// restores through its focused block's own place instead.
func (m *model) recapStored() int { return m.recap.cursors[m.recapSlot()].offset }

// recapSelectable reports whether a row of this kind is selectable at the
// current level. The kinds are the level's own vocabulary: the root selects
// phases and the Measured section's command rows, a phase selects wave headers
// and plans, and the two reader levels — the plan page and the output page,
// the levels that complete a drill-down — select nothing.
//
// A command row's kind being selectable here is only half the gate: the row
// carries an identity exactly while a result stands behind it, and the cursor
// path is built from rows that carry one. A reader level has no cursor at all,
// so nothing needs saying about it — the fallthrough below is the answer and
// not an omission.
func (m *model) recapSelectable(kind recapRowKind) bool {
	switch m.recap.level {
	case recapLevelRoot:
		return kind == recapRowPhase || kind == recapRowBuild
	case recapLevelPhase:
		return kind == recapRowWave || kind == recapRowPlan
	}
	return false
}

// recapSelectableIDs is the level's cursor path: the identities of its
// selectable rows, in the order they are drawn.
func (m *model) recapSelectableIDs(rows []recapRow) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.id != "" && m.recapSelectable(row.kind) {
			ids = append(ids, row.id)
		}
	}
	return ids
}

// recapResolved is the identity the cursor is on: the stored selection while it
// still names a selectable row of the rows it is asked about, and otherwise the
// rows' default — the current phase, while the root's Phases block owns the
// keyboard and the model has one, and the first selectable row everywhere else.
// Resolving against the rows on every publish is what turns a selection whose
// entity left the model into a fallback rather than a cursor pointing at
// whatever row inherited its index.
//
// The rows are the focused block's: the cursor lives in one block at a time, so
// a stored selection that names a row of another block is not a selection this
// block can keep and resolves to this block's default (D-06's per-block place).
func (m *model) recapResolved(rows []recapRow) string {
	ids := m.recapSelectableIDs(rows)
	if len(ids) == 0 {
		return ""
	}
	if m.recap.selectedID != "" {
		for _, id := range ids {
			if id == m.recap.selectedID {
				return id
			}
		}
	}
	if m.recap.level == recapLevelRoot && m.recap.focus == recapBlockPhases {
		if current := m.recap.model.Project.Current; current != nil {
			for _, id := range ids {
				if id == current.ID {
					return id
				}
			}
		}
	}
	return ids[0]
}

// recapSelectedRow is the row the cursor is on, resolved against the rows the
// cursor walks so the answer is the one the frame was drawn from.
func (m *model) recapSelectedRow() (recapRow, bool) {
	rows := m.recapCursorRows()
	if selected := m.recapResolved(rows); selected != "" {
		m.recap.selectedID = selected
		if i := recapRowIndex(rows, selected); i >= 0 {
			return rows[i], true
		}
	}
	return recapRow{}, false
}

// recapCursorRows is the row list the cursor walks at the current level: the
// focused block's own rows while the level is drawn as a page, and the whole
// body at the levels that still ride the legacy viewport.
//
// The rows come off the standing placement, which is the frame on screen — the
// same rows the composer drew and the follow measured — rather than from a
// second build of the page. A pre-page state draws no block, so the page path
// answers with nothing and every cursor key is inert there (rule 11).
func (m *model) recapCursorRows() []recapRow {
	if !m.recapFramed() {
		return m.recapBody()
	}
	for i := range m.recap.placement.blocks {
		if m.recap.placement.blocks[i].spec.id == m.recap.focus {
			return m.recap.placement.blocks[i].spec.rows
		}
	}
	return nil
}

// recapMove moves the level's cursor by delta selectable rows and reports
// whether the selection changed. The move is bounded by the level's own path,
// so a movement key can never leave the level it is on.
//
// The report is what keeps one keypress to one owner: true only when the
// selection actually changed and the publish followed it with the frame. It is
// false when the level has no cursor path, when delta is zero, and when the
// clamp left the cursor where it was — and in those cases nothing is published,
// because a key the cursor cannot consume must leave the frame untouched: the
// caller owns the response to it, which is the fall-through that scrolls the
// band (B-1, WINDOWS #36).
func (m *model) recapMove(delta int) bool {
	if delta == 0 {
		return false
	}
	rows := m.recapCursorRows()
	m.recap.selectedID = m.recapResolved(rows)
	ids := m.recapSelectableIDs(rows)
	if len(ids) == 0 {
		return false
	}
	at := 0
	for i, id := range ids {
		if id == m.recap.selectedID {
			at = i
			break
		}
	}
	moved := ids[min(max(at+delta, 0), len(ids)-1)]
	if moved == m.recap.selectedID {
		return false
	}
	m.recap.selectedID = moved
	m.recapPublish()
	return true
}

// recapPublish is the recap body's single write path. Which of its two paths a
// level takes is recapFramed's answer and nothing else's: a page is built,
// placed and composed, and a level still riding the shared viewport builds the
// body's rows and publishes those.
func (m *model) recapPublish() {
	if m.recapFramed() {
		m.recapPublishFrame()
		return
	}
	m.recapPublishLegacy()
}

// recapPublishLegacy publishes a level's rows through the shared viewport: the
// body, the cursor resolved against those very rows, the level's stored scroll,
// and the follow. The follow corrects the offset only when the selected row is
// outside the band, so a level the user left scrolled stays where it was
// (D-06).
//
// The body and not the level's rows: the cursor is resolved against exactly the
// lines the viewport received, which is what keeps a selection from pointing at
// a row that is not on screen. It is the shipping path, kept for the plan and
// build levels until task 3 moves them onto the page mechanism and deletes it —
// this viewport included.
func (m *model) recapPublishLegacy() {
	rows := m.recapBody()
	m.recap.selectedID = m.recapResolved(rows)
	lines := m.recapLines(rows, m.recap.selectedID)
	m.recap.vp.SetContentLines(lines)
	m.recap.vp.SetYOffset(m.recapStored())
	m.recapFollowCursor(rows, lines)
	m.recapStore()
}

// recapPublishFrame publishes a page: the page is built once, the focus and the
// selection are resolved against it, the page is placed, every drawn block is
// restored to the place it was left at, the focused block's follow lands its
// selected row in view, the frame is composed with the cursor's marker, and
// every block's place is written back.
//
// The blocks are the scroll unit, so the place a block returns to is the
// block's own: a refresh or a resize re-places the page and hands each block the
// offset and the pan it had, which is what keeps the reader's eye where it was
// (D-06). The store is written last, from the very viewports the composer read,
// so the model's blocks and the store cannot disagree about where a block is.
func (m *model) recapPublishFrame() {
	page := m.recapPage()
	m.recap.focus = recapResolvedFocus(page.blocks, m.recap.focus)
	m.recap.selectedID = m.recapResolved(recapBlockRows(page.blocks, m.recap.focus))
	m.recap.placement = recapPlacePage(page, m.recapPaneWidth(), m.recapBodyRows(), m.profile, m.recap.focus)
	places := m.recap.cursors[m.recapSlot()].places
	for i := range m.recap.placement.blocks {
		block := &m.recap.placement.blocks[i]
		place := places[block.spec.id]
		block.vp.SetYOffset(place.offset)
		block.vp.SetXOffset(place.pan)
	}
	m.recapFollowFocused()
	m.recap.frame = recapCompose(m.recap.placement, m.profile, m.recapMarkFor())
	m.recapStore()
}

// recapFramed reports whether the current body is drawn through the frame path:
// true at the root and at the phase level, and true at every pre-page state
// however it was reached — a level that has no model to show is drawn as a page
// whose head is its whole body (rule 11), because the state is the view's and
// not the level's, and the state arm has to land once for all four levels. The
// plan and build levels ride the legacy viewport until task 3 migrates them and
// deletes it.
func (m *model) recapFramed() bool {
	if m.recapPrePage() {
		return true
	}
	switch m.recap.level {
	case recapLevelRoot, recapLevelPhase:
		return true
	}
	return false
}

// recapPrePage reports whether the body is one of the view's before-a-model
// states: no parse has landed, or the parse found no GSD project.
func (m *model) recapPrePage() bool {
	return !m.recap.valid || !m.recap.model.Project.HasPlanning
}

// recapFocusedBlock is the drawn block the keyboard is in, or false while no
// block is drawn: the legacy levels, and a pre-page state. The block is read
// from the standing placement — the thing the frame was drawn from — and its
// viewport is a pointer, so the caller mutates the block on screen.
func (m *model) recapFocusedBlock() (recapPlacedBlock, bool) {
	for i := range m.recap.placement.blocks {
		if m.recap.placement.blocks[i].spec.id == m.recap.focus {
			return m.recap.placement.blocks[i], true
		}
	}
	return recapPlacedBlock{}, false
}

// recapFocusedVP is the focused block's viewport, or nil when the page drew no
// block for the keyboard to be in — the legacy levels and a pre-page state,
// where every key that would act on the focused block is inert.
func (m *model) recapFocusedVP() *viewport.Model {
	if block, ok := m.recapFocusedBlock(); ok {
		return block.vp
	}
	return nil
}

// recapFollowFocused scrolls the focused block so the selected row is inside its
// window. Every row was wrapped to the block's interior before the box drew it
// and the block's viewport has soft wrap off, so a row's top and bottom are two
// lookups in the block's own line table (recapPlacedBlock.starts): there is no
// cell measurement in the follow at all, and no way for the table and the
// component to disagree by a line.
//
// It moves the offset only when the row is outside the window, so a block the
// reader scrolled stays where it was through every publish that does not move
// the cursor. A row taller than the window aligns its tail — the selection ends
// where the row does — which is also what makes the offset advance within one
// row on a very long line.
func (m *model) recapFollowFocused() {
	block, ok := m.recapFocusedBlock()
	if !ok || m.recap.selectedID == "" {
		return
	}
	index := recapRowIndex(block.spec.rows, m.recap.selectedID)
	height := block.vp.Height()
	if index < 0 || index+1 >= len(block.starts) || height <= 0 {
		return
	}
	top, bottom := block.starts[index], block.starts[index+1]-1
	offset := block.vp.YOffset()
	switch {
	case top < offset:
		offset = top
	case bottom >= offset+height:
		offset = bottom - height + 1
	}
	block.vp.SetYOffset(offset)
}

// recapMarkFor is the composed line the cursor's marker belongs to: the focused
// block's id and the line index inside that block's content where the selected
// row starts. The zero value — a block id no block carries — is a page with no
// marked line, which is what no focused row and a pre-page state both produce.
//
// A row outside its block's window is marked nowhere: recapBlockLines applies
// the marker only to a line the block actually draws, because a marker for a row
// the reader cannot see would be a signal about nothing.
func (m *model) recapMarkFor() recapMarkedLine {
	block, ok := m.recapFocusedBlock()
	if !ok || m.recap.selectedID == "" {
		return recapMarkedLine{}
	}
	if index := recapRowIndex(block.spec.rows, m.recap.selectedID); index >= 0 && index < len(block.starts) {
		return recapMarkedLine{block: block.spec.id, line: block.starts[index]}
	}
	return recapMarkedLine{}
}

// recapRepaint re-composes the standing placement into the frame without
// placing anything again. It follows every viewport mutation — a pan, a jump, a
// movement key the cursor could not consume — because the frame is a cache of
// what the blocks hold: the viewports are the truth, and the composed lines are
// read back out of them.
func (m *model) recapRepaint() {
	if !m.recapFramed() {
		return
	}
	m.recap.frame = recapCompose(m.recap.placement, m.profile, m.recapMarkFor())
}

// recapFocus moves the keyboard to the next block of the page's reading order,
// or to the previous one, wrapping at either end: Tab walks the blocks and the
// cycle has no first or last, so a reader who overshoots the block they wanted
// presses the key once more rather than finding the walk stopped.
//
// The block being entered restores the cursor it was left with, and the block
// being left keeps the place its viewport holds — the publish re-places the page
// and hands every block its own offset back, which is what makes a walk through
// the page as lossless as a walk through the levels (D-06). A page that draws
// no block has no order to walk and no place to store, so the key is inert there
// (rule 11).
func (m *model) recapFocus(delta int) {
	order := m.recap.placement.order
	if delta == 0 || len(order) == 0 {
		return
	}
	at := 0
	for i, id := range order {
		if id == m.recap.focus {
			at = i
			break
		}
	}
	next := order[((at+delta)%len(order)+len(order))%len(order)]
	if next == m.recap.focus {
		return
	}
	m.recap.focus = next
	m.recap.selectedID = m.recap.cursors[m.recapSlot()].places[next].cursor
	m.recapPublish()
}

// recapLines renders the rows with the cursor's marker applied. The marker is
// the log's own gutter cell, styled the way the log styles it, and it replaces
// the row's leading two cells rather than being prepended: a selected row's text
// keeps the column it had, which is what keeps the level's layout still while
// the cursor moves through it.
func (m *model) recapLines(rows []recapRow, selected string) []string {
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.id != "" && row.id == selected {
			lines = append(lines, render.Style(gutterMarker, render.SGRBoldYellow, m.profile.Enabled)+
				" "+m.recapMarkerText(row.text))
			continue
		}
		lines = append(lines, row.text)
	}
	return lines
}

// recapMarkerText is a selected row's text with its leading two cells removed:
// the row's own indent, or the rail of the card it sits inside — the same two
// cells the marker spends, so the body text keeps its column whichever of the
// two the row is drawn with. The rail is matched through render.BoxRailPrefix,
// the exact prefix the block primitive writes, so the two cannot drift.
func (m *model) recapMarkerText(text string) string {
	if body, ok := strings.CutPrefix(text, render.BoxRailPrefix(m.profile)); ok {
		return body
	}
	return strings.TrimPrefix(text, render.RecapIndent)
}

// recapWrappedHeights is the viewport's own line arithmetic, run on the very
// rows the viewport is about to receive: how many *wrapped* lines each row
// occupies at the body width — its cell width divided by the width, ceiling,
// and never less than one.
//
// It exists because YOffset is measured in wrapped lines under soft wrap, so
// copying the log's line-index follow into this view would scroll to the wrong
// line for every row that wraps. The table is derived from the marked rows at
// the same width the viewport wraps at (recapBodyWidth), so the table and the
// component cannot disagree by one line at a long row.
func recapWrappedHeights(lines []string, width int) []int {
	heights := make([]int, len(lines))
	for i, line := range lines {
		heights[i] = 1
		if width > 0 {
			heights[i] = max(1, (ansi.StringWidth(line)+width-1)/width)
		}
	}
	return heights
}

// recapBodyWidth is the width the viewport wraps at, read from the viewport
// itself with the component's own arithmetic: its width less its frame and its
// gutter. It is the one width the height table and the component share — a
// second, parallel computation of it is precisely the drift this helper exists
// to prevent.
func recapBodyWidth(vp viewport.Model) int {
	var gutter int
	if vp.LeftGutterFunc != nil {
		gutter = ansi.StringWidth(vp.LeftGutterFunc(viewport.GutterContext{}))
	}
	return max(0, vp.Width()-vp.Style.GetHorizontalFrameSize()-gutter)
}

// recapFollowCursor scrolls the viewport so the selected row is inside its band, in
// the viewport's own wrapped-line unit. It moves the offset only when the row
// is outside the band, so a reader's scroll survives every publish that does
// not move the cursor.
//
// A row taller than the band cannot show both of its ends. Its tail is what the
// band aligns to — the selection ends where the row does — which is also what
// makes the offset advance *within* one row on a very long line.
func (m *model) recapFollowCursor(rows []recapRow, lines []string) {
	index := recapRowIndex(rows, m.recap.selectedID)
	height := m.recap.vp.Height()
	if index < 0 || height <= 0 {
		return
	}
	heights := recapWrappedHeights(lines, recapBodyWidth(m.recap.vp))
	top := 0
	for i := 0; i < index && i < len(heights); i++ {
		top += heights[i]
	}
	bottom := top + heights[index] - 1
	offset := m.recap.vp.YOffset()
	switch {
	case top < offset:
		offset = top
	case bottom >= offset+height:
		offset = bottom - height + 1
	}
	m.recap.vp.SetYOffset(offset)
}

// recapRowIndex is the index of the row carrying an identity, or -1 when the
// rows do not carry it.
func recapRowIndex(rows []recapRow, id string) int {
	if id == "" {
		return -1
	}
	for i, row := range rows {
		if row.id == id {
			return i
		}
	}
	return -1
}

// recapBodyRows is the recap's body band: the log's band less the one row the
// breadcrumb band takes. It is floored at one row so a pane at the 4-row floor
// still composes a frame of exactly its height (banner + breadcrumb + body +
// footer).
func (m *model) recapBodyRows() int { return max(1, m.paneBodyRows()-1) }

// recapBody is the legacy path's body: the current level's rows with the refused
// configuration's statement above them. It is reached only at the levels that
// still ride the shared viewport — the root and every pre-page state take the
// page path — so the statement can never double with the page path's own copy
// of it.
//
// A state the reader can be in before any model lands — a failed registration,
// a parse still running, a directory that is not a GSD project — is the view's
// state and not a level's, so it is answered here exactly as recapPage answers
// it (rule 11): the body of a level that rides the shared viewport is the same
// page the framed levels draw. Without that arm the legacy levels would render
// a report out of a model that never landed, which is the one thing the state
// page exists to prevent.
//
// The statement is prepended rather than substituted, and it rides above the rows
// rather than replacing them: a configuration the loader refused is a fact about
// the project, not about the page the reader happens to be on, and it disables
// the feature rather than the dashboard — blanking a working report would trade
// one silence for another. The reader whose file was refused before any model
// landed is exactly the reader who needs the sentence, which is why it cannot
// live in a branch that only decorates a loaded report (A-05-18, T-05-43).
func (m *model) recapBody() []recapRow {
	var rows []recapRow
	if m.recapPrePage() {
		rows = m.recapPrePageRows()
	} else {
		rows = m.recapRows()
	}
	if m.measured.configErr != nil {
		rows = append(m.recapStatementRows(), rows...)
	}
	return rows
}

// recapStatementRows is the refused-configuration statement as rows: one fixed
// literal in the dim register, never the loader's own message (T-05-43). It is
// composed in one place because the page path and the legacy path both carry it.
func (m *model) recapStatementRows() []recapRow {
	return recapTextRows(render.Style(recapConfigError, render.SGRDim, m.profile.Enabled))
}

// recapPrePageRows is one of the view's before-a-model states as rows: the load
// failure, the loading label, or the outside-a-project frame, each in the
// styling it already carries. The states belong to the view and not to a level,
// which is why the page builder reaches them before any level arm: the state
// page at the phase level is the same page as the state page at the root.
func (m *model) recapPrePageRows() []recapRow {
	switch {
	case !m.recap.valid && m.recap.failed:
		return recapTextRows(render.Style(recapLoadError, render.SGRDim, m.profile.Enabled))
	case !m.recap.valid:
		return recapTextRows(render.Style(loadingLabel, render.SGRBoldYellow, m.profile.Enabled))
	}
	// Outside a GSD project the recap says so deliberately rather than rendering
	// a zero-phase report that would read as a broken project (D-07, RECAP-05).
	return recapTextRows(m.recapEmptyState()...)
}

// recapPage is the current level's page, whole: a pre-page state's head, or the
// current level's own page, with the refused-configuration statement riding
// above either as a head row. The statement rides above state and level pages
// alike — a refused configuration is a fact about the project, not about the
// page the reader is on — and its wrapped lines come out of the band before any
// block is placed (rule 1).
//
// A level page always carries at least one block, so rule 9's focus order and
// rule 1's allocation are untouched by the state arm: a state page has nothing
// to focus and nothing to allocate.
func (m *model) recapPage() recapPage {
	page := recapPage{}
	if m.recapPrePage() {
		page.head = m.recapPrePageRows()
	} else {
		page = m.recapLevelPage()
	}
	if m.measured.configErr != nil {
		page.head = append(m.recapStatementRows(), page.head...)
	}
	return page
}

// recapRows is the current level's rows, flat: the level pages' blocks
// concatenated in stack order. It is what the levels that still ride the shared
// viewport draw — the plan and build pages until task 3 moves them onto the
// block path — and it is deliberately the flattening of the very pages that
// task will place, so the level switch has one owner and the two paths cannot
// name two different pages. A page's head and card band are not rows: they are
// chrome the composer spends above the band, so they are not flattened here.
func (m *model) recapRows() []recapRow {
	blocks := m.recapLevelPage().blocks
	rows := make([]recapRow, 0, len(blocks)*4)
	for i := range blocks {
		rows = append(rows, blocks[i].rows...)
	}
	return rows
}

// recapLevelPage is the current level's page, without the state arm and without
// the refused-configuration statement — those belong to recapPage, which wraps
// this. A level whose subject has left the model — a refresh can remove a phase
// — falls back to the root, so the body and the breadcrumb never name two
// different pages.
func (m *model) recapLevelPage() recapPage {
	switch m.recap.level {
	case recapLevelPhase:
		if i := m.recapPhaseIndex(); i >= 0 {
			return m.recapPhaseBody(m.recap.model, &m.recap.model.Phases[i], m.recap.collapsed)
		}
	case recapLevelPlan:
		// The phase is resolved once and the plan lookup is justified by that
		// one resolution, so the index this arm indexes with is the value it
		// guarded rather than a second call's answer.
		//
		// This is a repair and not a refactor, and the defect it removes is
		// latent rather than reached: the expression this replaces called
		// recapPhaseIndex a second time and used that result as the slice index,
		// so the index's safety rested on the absence of any mutation between
		// the two calls rather than on a guard. The calls are adjacent and
		// nothing between them mutates the model, so the two cannot in fact
		// disagree and no reader has ever hit this. It is repaired anyway
		// because the next edit to that expression — a log line, a metric, a
		// callback — would remove the accident, and an index whose safety
		// depends on the code between two statements is a guard only by accident
		// (T-05-51).
		if pi := m.recapPhaseIndex(); pi >= 0 {
			if i := m.recapPlanIndex(); i >= 0 {
				return m.recapFlatPage(m.recapPlanBody(m.recap.model.Phases[pi].Plans[i]))
			}
		}
	case recapLevelBuild:
		// No existence check beside the other two: a held result is never
		// discarded, so there is no refresh that can take this page's subject
		// away while the reader is on it. The page's own empty state covers the
		// case where none was ever held.
		return m.recapFlatPage(m.buildPageRows())
	}
	return m.recapRootPage()
}

// recapFlatPage is a level that has not migrated to its designed page yet: its
// whole body as one untitled block, spanning the band. The page is real — it is
// what recapRows flattens — but nothing draws it as a block yet: the plan and
// build levels keep drawing through the shared viewport until task 3 places
// their own blocks. The id is stable so a block place stored under it survives
// the migration.
func (m *model) recapFlatPage(rows []recapRow) recapPage {
	return recapPage{blocks: []recapBlockSpec{{
		id:      recapFlatBlock,
		rows:    rows,
		weight:  1,
		stack:   0,
		primary: true,
	}}}
}

// recapPhaseIndex is the index of the phase page's subject in the model's own
// inventory, or -1 when the model no longer carries it.
func (m *model) recapPhaseIndex() int {
	for i := range m.recap.model.Phases {
		if m.recap.model.Phases[i].ID == m.recap.phaseID {
			return i
		}
	}
	return -1
}

// recapPlanIndex is the index of the plan page's subject inside the phase being
// shown, or -1 when it is gone.
func (m *model) recapPlanIndex() int {
	pi := m.recapPhaseIndex()
	if pi < 0 {
		return -1
	}
	plans := m.recap.model.Phases[pi].Plans
	for i := range plans {
		if plans[i].ID == m.recap.planID {
			return i
		}
	}
	return -1
}

// recapReanchor is D-17 applied to a freshly published model: the level, the
// selected entity's identity and the scroll offset are preserved while the
// entity still exists — which the publish path already does by identity, never
// by index (recapResolved resolves the stored selection against the new rows
// and recapStore restores the level's own offset) — and a level whose subject
// the new model no longer carries ascends to its nearest existing parent and
// says so.
//
// The ascent is deliberately loud. A vanished plan falls to its phase and a
// vanished phase to the root; a plan whose phase vanished too falls straight to
// the root, because a phase page for an absent phase would render the root's
// rows under the phase's breadcrumb. Silence would be worse than the move: the
// user would read a page they did not ask for while believing they were still
// where they left.
//
// It is called only beside a publication. A parse the keep-last-good policy
// discarded changed nothing on screen, so it ascends nowhere and announces
// nothing; an entity absent from the model on screen is still there as far as
// the user can see.
func (m *model) recapReanchor() {
	switch m.recap.level {
	case recapLevelPlan:
		if m.recapPlanIndex() >= 0 {
			return
		}
		// The plan is gone. Its own phase is the nearest existing parent —
		// unless that vanished in the same refresh, in which case the root is.
		level, phaseID := recapLevelPhase, m.recap.phaseID
		if m.recapPhaseIndex() < 0 {
			level, phaseID = recapLevelRoot, ""
		}
		m.recapEnter(level, phaseID, "")
		m.recap.vanished = true
	case recapLevelPhase:
		if m.recapPhaseIndex() >= 0 {
			return
		}
		m.recapEnter(recapLevelRoot, "", "")
		m.recap.vanished = true
	}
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
// name, the project it is showing and the path the user has walked. The project
// part is the parsed model's published Root — the path the CLI resolved, never
// os.Getwd — and it appears only once a model has landed, because a breadcrumb
// naming a root the recap has not read yet would claim a read that has not
// happened.
//
// The path grows as Enter descends and shortens as Esc ascends (D-01). It
// never wraps and never hides the view's name: a band is exactly one row, so
// when the line does not fit the milestone clause is dropped first — the part
// of the line that is not the path — and only then is the line cut, which is
// the frame chrome's rule and not the body's (D-04).
func (m *model) recapBreadcrumb() string {
	line := "recap"
	if m.recap.valid {
		if root := m.recap.model.Project.Root; root != "" {
			// The directory name is a filesystem string, not an artifact: it
			// crosses the same sanitizing boundary as the filter text before it
			// can reach the frame (T-04-01).
			line += " > " + log.Sanitize(filepath.Base(root))
		}
		milestone := ""
		if m.recap.model.Project.Milestone != "" {
			milestone = " · milestone " + m.recap.model.Project.Milestone
		}
		path := m.recapPath()
		styled := func(s string) string {
			return truncateCells(render.Style(s, render.SGRBoldYellow, m.profile.Enabled), m.width)
		}
		whole := line + path + milestone
		if lipglossWidth(whole) <= m.width || milestone == "" {
			return styled(whole)
		}
		return styled(line + path)
	}
	return truncateCells(render.Style(line, render.SGRBoldYellow, m.profile.Enabled), m.width)
}

// recapPath is the walked path's breadcrumb tail: the phase the frame shows and
// the plan under it, each named the way its own level names it. An ascending
// Esc shortens it by one segment; a level whose subject left the model names no
// segment, because the body has fallen back to the root.
func (m *model) recapPath() string {
	path := ""
	if m.recap.level == recapLevelRoot {
		return path
	}
	if m.recap.level == recapLevelBuild {
		// The level has no phase and no plan to name, so it names its command:
		// the early return here is the difference between a breadcrumb that says
		// which page the reader is on and one that goes blank the moment they
		// open it.
		return " > " + m.recap.run.label()
	}
	pi := m.recapPhaseIndex()
	if pi < 0 {
		return path
	}
	phase := m.recap.model.Phases[pi]
	path += " > " + phase.Num
	if phase.Name != "" {
		path += " " + phase.Name
	}
	if m.recap.level == recapLevelPhase {
		return path
	}
	if i := m.recapPlanIndex(); i >= 0 {
		path += " > " + m.recap.model.Phases[pi].Plans[i].ID
	}
	return path
}

// lipglossWidth is the cell width the frame's width arithmetic is written in,
// spelled once so the breadcrumb's fit test and the truncation beneath it
// measure the same string the same way.
func lipglossWidth(s string) int { return ansi.StringWidth(s) }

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

// recapRootPage is the root level: D-10's sectioned report as the design's four
// blocks (rule 7) — KPI and Phases in the first column, Position and Warming in
// the second, and stacked KPI, Position, Phases, Warming below the fold
// threshold, the shipped single-column order. The specs are in stack order,
// which is what gives the stacked layout that order and the wide one its
// columns; the weights are the design's own, 2:3 in either column.
//
// Nothing here derives a fact: every glyph, every count and every clause arrives
// on the parsed model (D-12), and every body is built by the shared builders the
// mirror reads, so the two surfaces cannot drift apart. The sections' headings
// are no longer rows — each is its block's title now, drawn in the top rule.
func (m *model) recapRootPage() recapPage {
	mdl := m.recap.model
	return recapPage{blocks: []recapBlockSpec{
		{
			id:     recapBlockKPI,
			title:  recapMeasuredHeading,
			rows:   m.recapKPIRows(),
			weight: 2,
			column: 0,
			stack:  0,
		},
		{
			id:     recapBlockPosition,
			title:  render.RecapHeadingPosition,
			rows:   m.recapPositionRows(mdl),
			weight: 2,
			column: 1,
			stack:  1,
		},
		{
			id:      recapBlockPhases,
			title:   render.RecapHeadingPhases,
			rows:    m.recapPhasesRows(mdl),
			weight:  3,
			column:  0,
			stack:   2,
			primary: true,
		},
		{
			id:     recapBlockWarming,
			title:  render.RecapHeadingWarming,
			rows:   m.recapWarmingRows(mdl),
			weight: 3,
			column: 1,
			stack:  3,
		},
	}}
}

// recapPhasesRows is the Phases block's body: one row per phase, the mirror's
// own row over the model the recap actually rendered, each carrying the phase's
// ID as its identity. The phase pointer is an element of that model's inventory,
// so the current-phase glyph resolves by pointer identity against the model's own
// derived field — the renderer asks the model, it never re-runs the derivation
// (D-12). The section's heading is the block's title, not a row.
func (m *model) recapPhasesRows(mdl gsd.Model) []recapRow {
	countColumn := render.RecapCountColumn(mdl)
	rows := make([]recapRow, 0, len(mdl.Phases))
	for i := range mdl.Phases {
		rows = append(rows, recapRow{
			kind: recapRowPhase,
			id:   mdl.Phases[i].ID,
			text: m.recapPhaseRow(&mdl.Phases[i], countColumn),
		})
	}
	return rows
}

// recapWarmingRows is the Warming block's body: the mirror's own lines, each
// entry marked with the bullet and consecutive entries separated by exactly one
// blank line (rule 2). It is the mirror's function and not a second spelling of
// it, which is what makes the block and the `efx-next text` mirror one body on
// two surfaces (D-10).
func (m *model) recapWarmingRows(mdl gsd.Model) []recapRow {
	return recapTextRows(m.recapWarmingBody(mdl)...)
}

// recapPositionRows is the Position block's body (rule 10): the mirror's own
// three lines followed by the TUI's progress line, presented in the figure form.
// Every row is built by splitting the line the mirror publishes — never by
// re-joining the model's fields — so the text is the mirror's and stripping the
// SGR returns `render.RecapPositionLines` followed by the progress line, byte for
// byte (the equality the Position block's test asserts).
//
// The split is the one thing this presentation adds: a row's label tokens
// (`Phase`, `status:`, `stopped at:`, `coverage`, `phases`, `plans`) render in
// the dim register and the values they introduce take the colour map's tone for
// their reading, so a figure a reader scans for is a figure and not a sentence.
func (m *model) recapPositionRows(mdl gsd.Model) []recapRow {
	return recapTextRows(
		m.recapPositionRow(mdl),
		m.recapStatusRow(mdl),
		m.recapCoverageRow(mdl),
		m.recapProgressRow(mdl),
	)
}

// recapPositionRow is the Position block's phase row: `Phase` dim and the phase
// it names in the in-progress register — or the whole line in one tone for the
// two shapes that carry no label, the empty inventory (dim) and the complete one
// (green, the complete register a pair with nothing outstanding reads in).
func (m *model) recapPositionRow(mdl gsd.Model) string {
	line := render.RecapPositionLine(mdl)
	if mdl.Project.Current == nil {
		tone := toneOK
		if len(mdl.Phases) == 0 {
			tone = toneDim
		}
		return render.RecapIndent + render.Style(line, tone, m.profile.Enabled)
	}
	return render.RecapIndent +
		render.Style("Phase", toneDim, m.profile.Enabled) + " " +
		render.Style(strings.TrimPrefix(line, "Phase "), toneWarn, m.profile.Enabled)
}

// recapStatusRow is the Position block's status row: STATE.md's own status in
// the register its reading earns, and the derived stopped-at clause — its label
// dim, the complete phase it names green — appended only when a complete phase
// exists, exactly where RecapStatusLine appends it.
func (m *model) recapStatusRow(mdl gsd.Model) string {
	value, clause, hasClause := strings.Cut(render.RecapStatusLine(mdl), " · stopped at:")
	row := render.RecapIndent +
		render.Style("status:", toneDim, m.profile.Enabled) +
		render.Style(strings.TrimPrefix(value, "status:"), m.recapStatusTone(mdl), m.profile.Enabled)
	if !hasClause {
		return row
	}
	return row +
		render.Style(" · stopped at:", toneDim, m.profile.Enabled) +
		render.Style(" Phase", toneDim, m.profile.Enabled) +
		render.Style(strings.TrimPrefix(clause, " Phase"), toneOK, m.profile.Enabled)
}

// recapStatusTone is the register the status value reads in: the absent status
// renders its `unknown` spelling dim — it is the absence of the claim, not a
// claim — and every present one reads as in progress, green only once no phase
// is current any more.
func (m *model) recapStatusTone(mdl gsd.Model) string {
	if mdl.State.Status == "" {
		return toneDim
	}
	if mdl.Project.Current == nil {
		return toneOK
	}
	return toneWarn
}

// recapCoverageRow is the Position block's coverage row: the mirror's own line,
// its label dim and its figure in the one coverage register — 100% green, below
// it amber — read through the selector the phase page's Coverage card reads too,
// so one reading cannot be spelled in two tones on two surfaces.
func (m *model) recapCoverageRow(mdl gsd.Model) string {
	line := render.RecapCoverageLine(mdl)
	return render.RecapIndent +
		render.Style("coverage", toneDim, m.profile.Enabled) + " " +
		render.Style(strings.TrimPrefix(line, "coverage "), recapCoverageTone(mdl.Totals.Coverage), m.profile.Enabled)
}

// recapProgressRow is the Position block's derived progress row: the phase and
// plan counts, read from Totals, each figure in the complete register its own
// pair earns and each followed by D-09's inline annotation when the model reports
// a divergence about it. It is the mirror's progress line in the figure form —
// the same bytes, one token at a time — so stripping the SGR returns the line the
// block has always carried.
//
// STATE.md's own counters are deliberately not an input — the whole point of the
// row is that a derived figure and a declared one can disagree (D-09), and the
// derived one is the number the screen shows. The annotations are appended from
// the model's divergence list, so there is no tolerance test here and a project
// whose sources agree renders the bare pairs.
func (m *model) recapProgressRow(mdl gsd.Model) string {
	on := m.profile.Enabled
	return render.RecapIndent +
		render.Style("phases", toneDim, on) + " " +
		render.Style(fmt.Sprintf("%d/%d", mdl.Totals.CompletePhases, mdl.Totals.Phases),
			recapCompleteTone(mdl.Totals.CompletePhases, mdl.Totals.Phases), on) +
		m.recapFigureAnnotations(mdl.Divergences, "phases") +
		render.Style(" · plans", toneDim, on) + " " +
		render.Style(fmt.Sprintf("%d/%d", mdl.Totals.Summaries, mdl.Totals.Plans),
			recapCompleteTone(mdl.Totals.Summaries, mdl.Totals.Plans), on) +
		m.recapFigureAnnotations(mdl.Divergences, "plans")
}

// recapPaneWidth is the width the recap's page composes at: the pane's own. The
// body and the pane are the same width — the recap's body carries no frame and
// no gutter — so one helper answers for the page's wrap, the columns' fold and
// every block's width, and none of them can measure against a different pane.
func (m *model) recapPaneWidth() int { return max(0, m.width) }

// recapPhaseBody is the phase level's page (rule 7): one chrome row — the
// phase's own identity row, the mirror's, so the page opens on the same line
// the root showed, followed by its own inline dim annotations when the
// ROADMAP's declared counts disagree with its artifacts — then its three-figure
// band, then its plans grouped by the wave their own frontmatter declares
// (D-02), split across two wave blocks.
//
// The band is this phase's own figures: Coverage, Verification and Blocked UAT,
// each a card whose figure is the shared helper the mirror's line composes from
// (render.RecapCoverageFigure and its two neighbours), so the line and the card
// cannot spell one reading twice. They live here because a phase can be in
// trouble while the project total reads zero — a reader on the phase's page
// must not have to ascend to learn it.
//
// The grouping reads Plan.Wave and nothing else: never a re-parse of the
// ROADMAP's prose, never a plan's position in the list. Groups ascend by wave
// number and the plans inside a group keep the model's canonical order, because
// a stable order is what makes cursor-follow predictable across refreshes. The
// groups are then split ceil(g/2) into the left block and the rest into the
// right, each block titled from its own groups; a page with at most one group
// carries one block spanning the full width instead, and a phase with no plans
// at all gets that lone block titled `Waves` carrying the dim no-plans line.
func (m *model) recapPhaseBody(mdl gsd.Model, phase *gsd.Phase, collapsed map[string]bool) recapPage {
	identity := m.recapPhaseRow(phase, render.RecapCountColumn(mdl)) + m.recapAnnotations(phase.Divergences)
	page := recapPage{
		head: recapTextRows(identity),
		cards: []recapCardSpec{
			{
				title:  recapCardCoverage,
				figure: render.RecapCoverageFigure(phase.Coverage),
				tone:   recapCoverageTone(phase.Coverage),
			},
			{
				title:  recapCardVerification,
				figure: render.RecapVerificationFigure(phase.Flags),
				tone:   recapVerificationTone(phase.Flags),
			},
			{
				title:  recapCardBlockedUAT,
				figure: render.RecapBlockedUATFigure(phase.Flags),
				tone:   recapBlockedUATTone(phase.Flags),
			},
		},
	}
	if len(phase.Plans) == 0 {
		page.blocks = []recapBlockSpec{{
			id:      recapBlockWaves,
			title:   recapWavesHeading,
			rows:    recapTextRows(render.Style(recapNoPlans, render.SGRDim, m.profile.Enabled)),
			weight:  1,
			stack:   0,
			span:    2,
			primary: true,
		}}
		return page
	}
	groups := recapWaves(phase.Plans)
	if len(groups) <= 1 {
		page.blocks = []recapBlockSpec{{
			id:      recapBlockWaves,
			title:   recapWavesTitle(groups),
			rows:    m.recapWaveRows(phase, groups, collapsed),
			weight:  1,
			stack:   0,
			span:    2,
			primary: true,
		}}
		return page
	}
	half := (len(groups) + 1) / 2
	left, right := groups[:half], groups[half:]
	page.blocks = []recapBlockSpec{
		{
			id:      recapBlockWavesLeft,
			title:   recapWavesTitle(left),
			rows:    m.recapWaveRows(phase, left, collapsed),
			weight:  1,
			column:  0,
			stack:   0,
			primary: true,
		},
		{
			id:     recapBlockWavesRight,
			title:  recapWavesTitle(right),
			rows:   m.recapWaveRows(phase, right, collapsed),
			weight: 1,
			column: 1,
			stack:  1,
		},
	}
	return page
}

// The phase band's three card labels, in the fixed order the band draws them.
// The words are the section's own: the same nouns the mirror's Warming line
// carries, which is what lets a reader who learned the line read the band.
const (
	recapCardCoverage     = "Coverage"
	recapCardVerification = "Verification"
	recapCardBlockedUAT   = "Blocked UAT"
)

// recapWavesHeading titles the phase page's lone block when the page has no
// wave to name: a phase with no plans at all states the zero under this title
// rather than under a wave number it does not have.
const recapWavesHeading = "Waves"

// recapWaveRows is one wave block's body: the groups' own header rows and the
// plan rows beneath them, built exactly as the phase's single body built them
// before the split — a re-grouping, not a re-derivation. Each wave header stays
// a selectable row carrying the phase-scoped wave key; each plan row carries
// the plan's ID; the fold state is read, never written, here.
func (m *model) recapWaveRows(phase *gsd.Phase, groups []recapWaveGroup, collapsed map[string]bool) []recapRow {
	rows := make([]recapRow, 0, len(groups)*2)
	for _, group := range groups {
		key := recapWaveKey(phase.ID, group.wave)
		folded := collapsed[key]
		rows = append(rows, recapWaveHeader(key, group, folded))
		if folded {
			continue
		}
		for _, plan := range group.plans {
			rows = append(rows, recapRow{kind: recapRowPlan, id: plan.ID, text: recapPlanRow(plan)})
		}
	}
	return rows
}

// recapWavesTitle names a wave block from its own groups: a lone group by its
// own wave number, a run by its first and last, and a run that reaches the
// undeclared group with a trailing `?` — the group whose plans declared no wave
// is named rather than numbered (D-02's flagged assumption), and a block that
// holds nothing but it falls back to the heading the planless page uses.
func recapWavesTitle(groups []recapWaveGroup) string {
	if len(groups) == 0 || groups[0].wave == nil {
		return recapWavesHeading
	}
	first := *groups[0].wave
	last := groups[len(groups)-1].wave
	switch {
	case len(groups) == 1:
		return fmt.Sprintf("Wave %d", first)
	case last == nil:
		return fmt.Sprintf("Waves %d–?", first)
	default:
		return fmt.Sprintf("Waves %d–%d", first, *last)
	}
}

// recapWaveHeader is the wave group's own selectable row: the fold glyph in the
// column the mirror's phase glyphs occupy, then the header text — the wave number
// and the group's plan count, always both, folded or not (D-02).
func recapWaveHeader(key string, group recapWaveGroup, folded bool) recapRow {
	fold := recapFoldOpen
	if folded {
		fold = recapFoldClosed
	}
	return recapRow{
		kind: recapRowWave,
		id:   key,
		text: render.RecapIndent + fold + " " + recapWaveLabel(group),
	}
}

// recapWaveGroup is one wave's plans: the wave number the frontmatter declared
// — nil when the plans declare none — and the plans that declared it, in the
// model's own order.
type recapWaveGroup struct {
	wave  *int
	plans []gsd.Plan
}

// recapWaves groups a phase's plans by the wave each one's own frontmatter
// declares: ascending by wave number, with the plans that declare none in a
// final group (the flagged assumption — an absent wave is named, never folded
// into wave 0 or wave 1). The order inside a group is the model's, untouched.
func recapWaves(plans []gsd.Plan) []recapWaveGroup {
	groups := make([]recapWaveGroup, 0, 4)
	at := map[int]int{}
	var absent []gsd.Plan
	for _, plan := range plans {
		if plan.Wave == nil {
			absent = append(absent, plan)
			continue
		}
		i, ok := at[*plan.Wave]
		if !ok {
			groups = append(groups, recapWaveGroup{wave: plan.Wave})
			i = len(groups) - 1
			at[*plan.Wave] = i
		}
		groups[i].plans = append(groups[i].plans, plan)
	}
	sort.SliceStable(groups, func(i, j int) bool { return *groups[i].wave < *groups[j].wave })
	if len(absent) > 0 {
		groups = append(groups, recapWaveGroup{plans: absent})
	}
	return groups
}

// recapWaveKey is a wave group's identity: the phase it belongs to and the wave
// it names, so two phases' wave 1 folds never collide.
func recapWaveKey(phaseID string, wave *int) string {
	if wave == nil {
		return phaseID + "/wave:none"
	}
	return phaseID + "/wave:" + strconv.Itoa(*wave)
}

// recapWaveLabel is the header's own text: the wave number and the group's plan
// count, always both. Collapsing hides the plans, never the magnitude (D-02),
// and a group whose plans declared no wave says so rather than showing a number
// the frontmatter never carried.
func recapWaveLabel(group recapWaveGroup) string {
	count := "plans"
	if len(group.plans) == 1 {
		count = "plan"
	}
	if group.wave == nil {
		return fmt.Sprintf("Wave not declared · %d %s", len(group.plans), count)
	}
	return fmt.Sprintf("Wave %d · %d %s", *group.wave, len(group.plans), count)
}

// recapPlanRow is one plan row under its wave header: the plan's own id and the
// status the model derived for it. Both are published fields; the row formats
// neither.
func recapPlanRow(plan gsd.Plan) string {
	text := render.RecapIndent + render.RecapIndent + plan.ID
	if plan.Status != "" {
		text += "  " + plan.Status
	}
	return text
}

// recapPlanBody is the plan page: the complete plan of D-03, section by
// section. Every line is a published field formatted for reading — the page
// recomputes no status, no count and no flag, and an absent optional renders as
// its absence rather than as a default that would read as a claim (T-04-07).
func (m *model) recapPlanBody(plan gsd.Plan) []recapRow {
	lines := m.recapPlanIdentity(plan)
	lines = append(lines, "")
	lines = append(lines, m.recapPlanExecution(plan)...)
	lines = append(lines, "")
	lines = append(lines, m.recapMustHaves(plan.MustHaves)...)
	lines = append(lines, "")
	lines = append(lines, m.recapSummaryBlock(plan)...)
	lines = append(lines, "")
	return recapTextRows(lines...)
}

// recapPlanIdentity is the page's identity block: the plan's file name and its
// id. A page always names what it shows, falling back to the other identity the
// model publishes when the frontmatter left one empty.
func (m *model) recapPlanIdentity(plan gsd.Plan) []string {
	lines := []string{m.recapSectionHeader(recapPlanTitle(plan))}
	if plan.File != "" {
		lines = append(lines, render.RecapIndent+"file: "+plan.File)
	}
	return lines
}

// recapPlanTitle is the identity block's heading.
func recapPlanTitle(plan gsd.Plan) string {
	switch {
	case plan.ID != "":
		return "Plan " + plan.ID
	case plan.File != "":
		return "Plan " + plan.File
	}
	return "Plan"
}

// recapPlanExecution is the execution block: the plan's status, its wave, its
// declared dependencies — one entry per line, so a long list wraps rather than
// being cut — and its autonomy. The wave and the autonomy arrive as pointers: an
// absent one renders as `not declared`, never as 0 or false, because a default
// there would tell the reader the artifact says something it does not (T-04-07).
// A false autonomy is the human-checkpoint signal and renders as the fact it
// is, never as a warning.
func (m *model) recapPlanExecution(plan gsd.Plan) []string {
	status := plan.Status
	if status == "" {
		status = recapAbsent
	}
	lines := []string{
		render.RecapIndent + "status: " + status,
		render.RecapIndent + "wave: " + recapOptionalInt(plan.Wave),
	}
	lines = append(lines, recapEntries(render.RecapIndent, "depends_on", plan.DependsOn)...)
	lines = append(lines, render.RecapIndent+"autonomous: "+recapOptionalBool(plan.Autonomous))
	return lines
}

// recapOptionalInt renders a pointer-carried integer: its value, or the absence.
func recapOptionalInt(value *int) string {
	if value == nil {
		return recapAbsent
	}
	return strconv.Itoa(*value)
}

// recapOptionalBool renders a pointer-carried boolean: `true` or `false`, or
// the absence — never a defaulted value.
func recapOptionalBool(value *bool) string {
	if value == nil {
		return recapAbsent
	}
	return strconv.FormatBool(*value)
}

// recapMustHaves is the must_haves block: the plan's four declared lists, each
// under its own subheading and each rendered verbatim from the artifact. A list
// the frontmatter left empty renders as an explicit `none` rather than being
// omitted, so a reader can tell "declares nothing" from "was not read".
//
// The prohibitions are prose: the page never evaluates one, never marks one
// satisfied or violated, and never invents a verdict the model does not carry.
func (m *model) recapMustHaves(mustHaves gsd.MustHaves) []string {
	lines := []string{render.RecapIndent + "must_haves:"}
	lines = append(lines, recapEntries(render.RecapIndent, "truths", mustHaves.Truths)...)
	lines = append(lines, recapEntries(render.RecapIndent, "artifacts", recapMustHaveItems(mustHaves.Artifacts))...)
	lines = append(lines, recapEntries(render.RecapIndent, "key_links", recapMustHaveItems(mustHaves.KeyLinks))...)
	lines = append(lines, recapEntries(render.RecapIndent, "prohibitions", mustHaves.Prohibitions)...)
	return lines
}

// recapMustHaveItems renders an artifacts or key_links list's entries as lines:
// the item's own published fields joined, never a field the model did not
// publish, and an item that publishes nothing renders nothing.
func recapMustHaveItems(items []gsd.MustHaveItem) []string {
	entries := make([]string, 0, len(items))
	for _, item := range items {
		if text := recapMustHaveItem(item); text != "" {
			entries = append(entries, text)
		}
	}
	return entries
}

// recapMustHaveItem is one artifact or key-link entry as one line. A string item
// keeps its text in Path; a structured artifact carries path and provides; a
// key link carries the from/to/via endpoints.
func recapMustHaveItem(item gsd.MustHaveItem) string {
	switch {
	case item.Path != "" && item.Provides != "":
		return item.Path + " — " + item.Provides
	case item.Path != "":
		return item.Path
	case item.From != "" || item.To != "":
		text := item.From
		if item.To != "" {
			if text != "" {
				text += " -> "
			}
			text += item.To
		}
		if item.Via != "" {
			text += " via " + item.Via
		}
		return text
	}
	return item.Raw
}

// recapSummaryBlock is the plan's summary section: the plan's own coverage
// contribution, then the summary's status, its coverage entries and the key
// files it says it created and modified. No summary renders as `summary: none`
// — a state, not a blank band — and a summary whose frontmatter could not be
// decoded says so rather than rendering its empty decode as truth.
func (m *model) recapSummaryBlock(plan gsd.Plan) []string {
	lines := []string{render.RecapIndent + "coverage: " + recapPlanCoverage(plan)}
	if plan.Summary == nil {
		return append(lines, render.RecapIndent+"summary: "+recapNone)
	}
	summary := plan.Summary
	lines = append(lines, render.RecapIndent+"summary:")
	if summary.Unread {
		return append(lines, recapIndent2+"unread - the frontmatter could not be decoded")
	}
	status := summary.Status
	if status == "" {
		status = recapAbsent
	}
	lines = append(lines, recapIndent2+"status: "+status)
	lines = append(lines, recapEntries(recapIndent2, "coverage", recapCoverageEntries(summary.Coverage))...)
	lines = append(lines, recapEntries(recapIndent2, "key files created", summary.KeyFiles.Created)...)
	lines = append(lines, recapEntries(recapIndent2, "key files modified", summary.KeyFiles.Modified)...)
	return lines
}

// recapPlanCoverage is the plan page's coverage contribution: the coverage
// figure counts plans whose paired summary is countable, and one plan is one
// unit of it, so the page states which of the two states this plan is in — the
// counted one or the uncounted one. The state read here is the model's own
// published verdict (Plan.SummaryCounted), never the summary pointer's
// nil-ness: a plan whose only summary is `blocked` pairs with it and still
// counts zero, and the line above it must agree with the phase and project
// figures derived from the same count. The fraction's unit is the plan itself;
// a per-plan percentage would be a figure the model does not publish (D-12),
// and the flagged ordering rule places coverage percentages in the position
// grammar alone.
func recapPlanCoverage(plan gsd.Plan) string {
	if !plan.SummaryCounted {
		return "0/1 plan"
	}
	return "1/1 plan"
}

// recapCoverageEntries is the summary's coverage list as lines: each entry's id
// and description, the two text fields that name it.
func recapCoverageEntries(coverage []gsd.SummaryCoverage) []string {
	entries := make([]string, 0, len(coverage))
	for _, entry := range coverage {
		switch {
		case entry.ID != "" && entry.Description != "":
			entries = append(entries, entry.ID+" — "+entry.Description)
		case entry.ID != "":
			entries = append(entries, entry.ID)
		default:
			entries = append(entries, entry.Description)
		}
	}
	return entries
}

// recapEntries renders one labelled list at one indent: the label, then one line
// per entry one step deeper, and the explicit `none` when the artifact declares
// nothing — a list's emptiness is said, never left to read as a section that was
// not rendered.
func recapEntries(indent, label string, entries []string) []string {
	if len(entries) == 0 {
		return []string{indent + label + ": " + recapNone}
	}
	lines := make([]string, 0, len(entries)+1)
	lines = append(lines, indent+label+":")
	for _, entry := range entries {
		lines = append(lines, indent+render.RecapIndent+"- "+entry)
	}
	return lines
}

// recapAnnotations is a divergence list as the inline dim run a row carries:
// every entry the model published about the row's figure, in the model's own
// order — the fixed counts-then-completion order phaseDivergences writes. An
// empty list produces no bytes at all, which is what makes the phase row's
// annotation visibility structural: a phase whose declared counts agree renders
// the bare row (T-04-21).
func (m *model) recapAnnotations(divergences []gsd.Divergence) string {
	var b strings.Builder
	for _, d := range divergences {
		b.WriteString(m.recapDivergenceAnnotation(d))
	}
	return b.String()
}

// recapFigureAnnotations is one figure's annotation run: every divergence the
// model published about that figure, in the model's own order — the fixed order
// projectDivergences writes, phases then plans. A subject no figure names
// produces nothing here; at this level the model derives the two subjects the
// line's two figures carry.
func (m *model) recapFigureAnnotations(divergences []gsd.Divergence, subject string) string {
	var b strings.Builder
	for _, d := range divergences {
		if d.Subject == subject {
			b.WriteString(m.recapDivergenceAnnotation(d))
		}
	}
	return b.String()
}

// recapDivergenceAnnotation is one divergence as D-09's inline annotation: the
// figure the reader has already met stays the number, and the declaring
// source's pair is named beside it in parentheses, derived first and declared
// second — the shape D-09 fixes (`phases 3/5 (state: 4/5)`). It is dim on
// purpose: a diagnostic note beside the figure, never a second figure
// competing with it.
func (m *model) recapDivergenceAnnotation(d gsd.Divergence) string {
	text := fmt.Sprintf(" (%s: %d/%d)", recapDivergenceSource(d.Source), d.DeclaredDone, d.DeclaredTotal)
	return render.Style(text, render.SGRDim, m.profile.Enabled)
}

// recapDivergenceSource is the declaring artifact's display name — the one
// token the annotation spends on saying where the contradicted figure was
// written. The two paths are the ones internal/gsd publishes as its declaring
// sources (metrics.go's sourceStateFile and sourceRoadmapFile); anything else
// falls back to the file's base name so a future source is named rather than
// dropped.
func recapDivergenceSource(source string) string {
	switch source {
	case ".planning/STATE.md":
		return "state"
	case ".planning/ROADMAP.md":
		return "ROADMAP"
	}
	return filepath.Base(source)
}

// recapWarmingBody is the Warming block's body: the mirror's own function, so
// the block and the `efx-next text` mirror carry one body — every blocker in
// model order, the three KPI-03 roll-ups in their fixed order and the
// parse-problems statement, each entry marked with the bullet and separated from
// the next by exactly one blank line (rule 2). It delegates rather than
// re-spelling, which is what keeps the two surfaces from drifting apart (D-10);
// the one-grammar leg of TestRecapKPIRules asserts the delegation itself.
func (m *model) recapWarmingBody(mdl gsd.Model) []string {
	return render.RecapWarmingLines(mdl)
}

// The KPI block's title. It is a constant of this package rather than of
// internal/render for D-13's reason: the headless mirror carries no measured
// value, and a mirrored heading would advertise a section the mirror never
// renders. The word is the design's rename of the Measured section — these are
// the report's key figures, named as such — and it no longer heads a line of
// rows: it is the block's title, drawn in its top rule.
const recapMeasuredHeading = "KPI"

// measuredMarker is D-17's provenance mark, and it is a word rather than a
// colour or a glyph for the three constraints the mark has to survive. A
// monochrome terminal has no colour to spend, so a hue change alone would leave
// the two kinds of figure indistinguishable exactly where the pane is
// narrowest. The mark sits on each measured line rather than once on the
// heading, because a reader who has scrolled past the heading — or whose pane
// cannot afford it — must still meet the mark where the figure is. And it is
// short, because two figures and a shortfall share one wrapped row at 45 cells.
//
// `counted` is the word because it is the distinction itself: these figures were
// obtained by counting, where every other figure in the report was inferred by
// reading `.planning/`. It is deliberately not `measured`: the heading already
// says which section this is, and repeating the section's name on its lines
// spends the reader's attention without adding the fact.
const measuredMarker = "counted"

// The two ways a run's line has to qualify its count, and the two words it says
// them in. They are words rather than symbols for the mark's reason: a
// monochrome terminal has no colour to spend, and a run that was killed must
// read as killed in exactly the pane where the reader has least room to wonder.
//
// Neither is a count, so neither is styled as one: the register in this section
// is spent on a number the reader has to act on, and these are qualifications of
// the number beside them.
const (
	// runTimedOut is the run that was stopped by its configured timeout.
	runTimedOut = "timed out"
	// runCouldNotRun is the run that never started: the command could not be
	// executed at all, which is a fact about the configuration and not about the
	// code. Without it the line would carry the previous run's count with no
	// sign that the press did nothing, which is the one reading worse than an
	// empty line.
	runCouldNotRun = "could not run"
	// measuredRefreshFailed is the statement a measured row carries when the
	// traversal that would have renewed its figure did not run — the same
	// discipline as the two above, applied to the section's own measurements. A
	// reader who keeps a figure the tool stopped renewing is trusting it, and a
	// figure that silently stopped being refreshed is worse than no figure at
	// all; without this clause the ROW would be silent about the failure while
	// the silence read as a clean result.
	//
	// One literal for both figures: a failure is the section's fact and not
	// either traversal's, and two spellings of it would be two grammars for one
	// state. It is deliberately neither a count nor an age — a row that says the
	// refresh failed carries no figure and no age, because an age is a claim
	// about a measurement and there is none (T-05-42).
	measuredRefreshFailed = "refresh failed"
)

// measuredStaleAfter is D-08's age half: how old a measured value may be before
// the section stops presenting it as current.
//
// The number is Claude's Discretion and the reasoning is the phase's. The git
// state is the figure it applies to (measuredAge's expires argument records why
// the code figure is exempt): a working tree changes without the tool being
// asked anything, so a count of it is a claim about now, and a claim about now
// that is minutes old is a claim the tool cannot stand behind. Five minutes is
// short enough that a reader who has stepped away is told, and long enough that
// a figure taken while reading is not marked stale in front of them. It is not
// a poll and not a validity clock: nothing re-measures when it passes, and the
// only thing that changes is the word the row ends with — the reader's own `r`
// is the remedy, and the key that produced the counts is the key that clears
// the mark.
const measuredStaleAfter = 5 * time.Minute

// recapKPIRows is the report's KPI block: the measured figures in their fixed
// order, each group's figure line followed by the qualifications beneath it, and
// consecutive groups separated by one blank row. It leads the root (G-05-1)
// rather than closing it — the UAT's supersede of D-13's reserved
// after-Attention slot — and it is the design's replacement for the per-figure
// bordered cards: inside a titled block one border is the rule, so the figures
// are plain rows now and the block's own border frames them.
//
// The title renders whether or not anything has been measured (A-05-11): the
// block is a fixed part of the report's shape, and a section that appeared and
// vanished as measurements landed and expired would make the frame's layout
// depend on timing. Its figures do not follow it there. Each group is appended
// only when its value has actually been measured — no placeholder, no zero —
// because a zero standing where a measurement should be reads as a measurement,
// and that is T-04-22's intent kept rather than deleted.
//
// The order inside the block is fixed and asserted (A-05-10): the code figure
// first, the git state after it, then the configured commands in the order the
// configuration declares them — build before test. A reader who has learned the
// block's shape must not find it rearranged by whichever measurement happened
// to land first, and each figure arrives from an independent traversal or a
// key press, so their landing order is genuinely arbitrary.
//
// It is a method because the block is built from values the model holds, never
// from anything the view could derive: presenters derive nothing (Phase 3 D-01,
// Phase 4 D-12). The rows it reads are strings composed on the update goroutine,
// so nothing here formats a number or reads a clock; the only thing this method
// adds is the grouping — one blank row between groups — and every value, the
// provenance mark and the staleness rendering arrive byte-identical.
func (m *model) recapKPIRows() []recapRow {
	groups := make([][]recapRow, 0, 4)
	for _, stored := range [...]string{m.measured.locRow, m.measured.gitRow} {
		groups = append(groups, m.measuredFigureRows(stored))
	}
	for _, kind := range [...]measuredRunKind{runBuild, runTest} {
		runRows, ok := m.measuredRunLine(kind)
		if !ok {
			continue
		}
		groups = append(groups, runRows)
	}
	rows := make([]recapRow, 0, len(groups)*3)
	for _, group := range groups {
		if len(group) == 0 {
			continue
		}
		if len(rows) > 0 {
			rows = append(rows, recapTextRows("")...)
		}
		rows = append(rows, group...)
	}
	return rows
}

// measuredFigureRows renders one stored measured row into the KPI block's rows.
// A stored row carrying a line break is a measured figure: its first line is the
// figure — isolated and emphasised, the block's own answer — and the lines
// beneath it are its qualifications, from the provenance mark to the age. A
// stored row with no break is the figure-less statement a failure arm composes:
// there is no figure to isolate and nothing to qualify, so it renders as the
// plain indented row it is, with no mark and no age.
//
// The split is read off the stored string itself rather than from a flag beside
// it, because the two shapes are exactly "the whole section's answer for this
// figure" and "the statement that there is none"; the composition sites in
// measuredLocRow and measuredGitRow are the one place either is written.
//
// The figure's own first row is the row a selectable group's identity belongs
// on: the cursor's marker replaces the leading cells of the row it lands on, so
// the identity has to sit on the line the figure is read on. It is therefore
// always the group's first row, which is what the caller marks.
func (m *model) measuredFigureRows(stored string) []recapRow {
	if stored == "" {
		return nil
	}
	content := strings.Split(stored, "\n")
	if len(content) == 1 {
		return recapTextRows(stored)
	}
	content[0] = render.Style(content[0], render.SGRBoldYellow, m.profile.Enabled)
	return recapTextRows(content...)
}

// measuredRunLine is one command's rows in the section, or false when the
// section says nothing about it — the same rule the two figures obey, for the
// same reason: a command that has never been run has no count, and a zero
// standing where a count should be would read as a clean run.
//
// The rows are the block's own lines, drawn by the block's one composer
// (measuredFigureRows) rather than by a second one of its own, so a run's figure
// is emphasised and qualified exactly as the code and git figures are.
// The identity sits on the group's figure line — its first row — because that is
// the line the cursor's marker replaces and the line Enter opens the page from:
// a reader's selection is the figure, and the qualifications beneath it are
// read, not stepped onto.
//
// The identity is set exactly when a page stands behind it, which is the one
// thing that makes it reachable: the cursor path is built from rows that carry
// an identity, so "selectable only while there is somewhere to go" is a property
// of the row rather than a second condition for the Enter handler to remember.
// The identity is the command's own name, in a namespace of its own beside the
// phase IDs it shares the root level with.
func (m *model) measuredRunLine(kind measuredRunKind) ([]recapRow, bool) {
	text := m.measured.runRow(kind)
	if text == "" {
		return nil, false
	}
	rows := m.measuredFigureRows(text)
	if !m.measuredRun(kind).held {
		return rows, true
	}
	rows[0].kind = recapRowBuild
	rows[0].run = kind
	rows[0].id = kind.label()
	return rows, true
}

// measuredLocRow is the code figure's line: the three numbers D-15 splits the
// figure into, in the order and with the labels the decision names, the
// omissions the walk recorded, and the age of the walk that produced them.
//
// The numbers are grouped the way D-15's own example groups them (`loc 8,000
// code`), because a four-digit count with no separator is a number the reader
// has to parse rather than read. The figure leads and its constituents follow:
// one total is the answer, the split is why the answer is trustworthy.
//
// The stored row is the card's content, one line per content line: the figure
// alone on the first — the line the block composer emphasises — and the
// qualifications beneath it, the provenance mark leading. The shortfall clause
// is KPI-02's transparency requirement on the frame; it sits with the age and
// the failure statement rather than inside the figure, so the number the reader
// scans for is the number and nothing else. A figure that silently omitted the
// files it could not classify would be the approximate number this phase exists
// to replace, so what was left out is still stated, short, in the reader's
// terms, and naming the kind of omission rather than the paths (the paths
// belong to the walk's result, which the page renders when it has one; a frame
// is not a log).
//
// Its age never expires (measuredAge's second argument records the asymmetry):
// the figure is a pure function of the commit, so an old one is still this
// commit's answer, and marking it stale would raise an alarm the reader cannot
// clear — `r` re-walks only when the commit has moved, and the commit is
// exactly what has not.
func (m *model) measuredLocRow(now time.Time) string {
	res := m.measured.loc
	clause := m.measuredFailureClause(m.measured.locErr)
	if !m.measured.haveLoc {
		// The failure with no figure behind it, mirroring measuredRunRow's
		// `could not run` arm: a reader who expects a figure and finds nothing
		// must be told the walk did not run rather than left to read the absence
		// as a clean result. One plain line, not a card: it carries no count, no
		// `counted` marker and no age, and an age is a claim about a measurement
		// there is none of.
		if clause == "" {
			return ""
		}
		return render.RecapIndent + "loc: " + clause
	}
	figure := fmt.Sprintf("loc %s code · %s comment · %s blank",
		groupThousands(res.Code), groupThousands(res.Comment), groupThousands(res.Blank))
	qualification := measuredMarker + recapLocShortfall(res) + " · " +
		m.measuredAge(res.MeasuredAt, now, false)
	// The statement is appended after the figure, the shortfall and the age, so
	// the row reads the count first, then what is missing from it, then how old
	// it is, and last whether the walk that produced it still runs — and it is
	// appended rather than substituted, because D-17's keep-last-good is why the
	// reader keeps a figure a later walk could not renew.
	if clause != "" {
		qualification += " · " + clause
	}
	return figure + "\n" + qualification
}

// measuredFailureClause is the statement a measured row carries when its
// traversal did not run: the fixed literal in the dim register, or the empty
// string when nothing failed. It is stated once for both figures — the phase
// already argues that a rule shared by two figures belongs to the model and not
// to either figure, and a clause written twice would be two spellings of one
// fact.
//
// The dim register is staleMark's, for staleMark's reason: a refresh that could
// not run is a fact about the frame rather than an alarm inside it, and the
// error register is spent on the conflict and error counts. The error value is
// read for whether it is set and never for what it says, so a traversal's own
// message — a path, a stderr line — reaches no row (T-05-42).
func (m *model) measuredFailureClause(err error) string {
	if err == nil {
		return ""
	}
	return render.Style(measuredRefreshFailed, render.SGRDim, m.profile.Enabled)
}

// measuredGitRow is the git-state card's content: the three figures D-11
// defines on their own line — the line the block composer emphasises — and the
// age of the traversal that produced them beneath it, behind the provenance
// mark.
//
// The context's own reading of these figures still holds: modified is every
// path differing from HEAD, untracked counts a directory once, and conflicts is
// the unmerged set — the numbers are read here, never recomputed (D-12).
//
// The conflict clause takes the error register as soon as it is non-zero and
// stays quiet at zero (D-12): it is the one of the three that blocks the user
// before anything else can proceed, and a colour that appears only when
// something is wrong is a colour that means something. The other two figures
// are never styled — being dirty is a normal state, not an alarm — and the
// register is spent on the clause rather than on the line, because the
// provenance mark and the figures beside an alarming count are not themselves
// alarming. The accessor is named for the fact the decision turns on: the
// figures are read, never recomputed.
func (m *model) measuredGitRow(now time.Time) string {
	g := m.measured.git
	label := "git: "
	clause := m.measuredFailureClause(m.measured.err)
	if !m.measured.haveGit {
		// The failure with no figure behind it, mirroring measuredRunRow's
		// `could not run` arm: a reader who expects the block's first figure
		// and finds nothing must be told the traversal did not run rather than
		// left to read the absence as a clean tree. It is the systematic case —
		// a refused configuration makes every traversal fail — which is why the
		// statement is a row of its own and not only a clause on a figure
		// (A-05-19). One plain line, not a card: it carries no count, no
		// `counted` marker and no age, and an age is a claim about a measurement
		// there is none of.
		if clause == "" {
			return ""
		}
		return render.RecapIndent + label + clause
	}
	noun := "conflicts"
	if g.Counts.Conflicts == 1 {
		noun = "conflict"
	}
	conflicts := fmt.Sprintf("%d %s", g.Counts.Conflicts, noun)
	if g.Counts.Conflicts > 0 {
		conflicts = render.Style(conflicts, render.SGRBoldRed, m.profile.Enabled)
	}
	figure := fmt.Sprintf("%s%d modified · %d untracked · %s",
		label, g.Counts.Modified, g.Counts.Untracked, conflicts)
	qualification := measuredMarker + " · " + m.measuredAge(g.MeasuredAt, now, true)
	// The statement is appended rather than substituted, and it sits beside the
	// age rather than replacing it: the counts were measured, the age is a fact
	// about when, and D-17's keep-last-good is why the reader keeps both while a
	// refresh they expected did not run (A-05-20).
	if clause != "" {
		qualification += " · " + clause
	}
	return figure + "\n" + qualification
}

// measuredRunRow is one configured command's card content in the Measured
// section: the figure D-09 asks for — the count the rule accepted, with the
// outcome the count alone cannot state — isolated on the card's first line, and
// the rule's own name with the age of the acceptance on the line beneath it.
//
// It is composed on the update goroutine, never here at render time, and the
// instant it uses is the one the label refresh was handed: the renderer reads a
// string and never a clock, which is what keeps two renders of an unchanged
// model byte-identical. The break between the two lines is the same one the
// other figures carry (measuredFigureRows reads it), so the run's card is drawn
// by the block's one composer rather than by a second one of its own.
//
// The method is read out of the classification rather than recomposed from the
// configuration: the count and the rule that produced it are one value, and a
// line that re-derived the rule could name a rule the count did not come from
// (T-05-32).
//
// The register is D-12's rule for conflicts, applied to a count of errors: a
// non-zero count draws the eye and a zero does not. Like the git card's, it is
// spent inside the figure — on the count alone — because the command's name and
// the rule's name beside an alarming count are not themselves alarming, and
// because the card's emphasis is a claim about the figure rather than an alarm.
//
// A row is written for a command that has never produced a result in two cases:
// while a run is in flight, where the word is the footer's own and stands in the
// age's place because the age is what the reader is waiting to see replaced, and
// after a dispatch that failed outright, where the row states that the command
// could not be started. Both are one plain line rather than a card, on the
// figures' rule: there is no count behind them, so there is no figure to isolate
// and nothing to qualify. The second case is the reason the failure is a row and
// not an empty one: a reader who pressed a key and watched the section say
// nothing has been told that the key did nothing, and a binding that appears to
// run nothing is exactly the disagreement T-05-31 rates high. A command that
// simply has not been asked for yet — no run, no failure — still renders
// nothing, because a zero standing where a count should be reads as a clean run.
func (m *model) measuredRunRow(kind measuredRunKind, now time.Time) string {
	r := m.measuredRun(kind)
	inFlight := m.measured.running && m.measured.runKind == kind
	// A card's figure line is not indented: the card's own rail is the gutter the
	// block's figures are drawn behind, and an indent on top of it would set the
	// run's figure two cells right of the code and git figures it stands beside.
	// The figure-less statements below are plain rows outside any card, so they
	// carry the indent those rows carry.
	label := kind.label() + ": "
	if !r.held {
		if inFlight {
			return render.RecapIndent + label + m.updatingMark()
		}
		if r.err != nil {
			return render.RecapIndent + label + runCouldNotRun
		}
		return ""
	}
	figure := label + m.measuredRunCount(r.res)
	if qual := measuredRunQualifier(r); qual != "" {
		figure += " · " + qual
	}
	clauses := r.res.Classification.Method
	if inFlight {
		return figure + "\n" + clauses + " · " + m.updatingMark()
	}
	return figure + "\n" + clauses + " · " + m.measuredRunAge(kind, now)
}

// measuredRunCount is the run's count clause as D-09's example writes it, in the
// git row's register: a non-zero count takes the error colour and a zero stays
// plain. The singular is the git row's rule too — one error is not one errors —
// because a second spelling of the same count in the same section would be a
// second grammar for the reader to learn.
func (m *model) measuredRunCount(res measured.Result) string {
	count := fmt.Sprintf("%d %s", res.Classification.Count, errorNoun(res.Classification.Count))
	if res.Classification.Count > 0 {
		return render.Style(count, render.SGRBoldRed, m.profile.Enabled)
	}
	return count
}

// errorNoun is the count's noun, singular at one.
func errorNoun(n int) string {
	if n == 1 {
		return "error"
	}
	return "errors"
}

// measuredRunQualifier is what the count alone cannot say, and the empty string
// when it says everything.
//
// A zero with no qualification reads as a clean run, and two outcomes are not
// clean ones: a command the runner could not start at all, and a command that
// was stopped by its timeout rather than by finishing. A third case is quieter
// and just as misleading: a command that failed while the rule accepted nothing
// — the count says zero and the exit status says otherwise, so the status is
// what has to appear. The order is the order of what the reader needs first: a
// command that never ran has no exit status worth naming.
func measuredRunQualifier(r measuredRunResult) string {
	switch {
	case r.err != nil:
		return runCouldNotRun
	case r.res.TimedOut:
		return runTimedOut
	case r.res.ExitCode != 0 && r.res.Classification.Count == 0:
		return fmt.Sprintf("exit %d", r.res.ExitCode)
	}
	return ""
}

// measuredRunAge is the age clause D-09's third fact lands in, and the single
// place D-08's two halves meet: the marker stands when the run has outlived the
// age bound and when the commit the run was stamped at is no longer the one the
// model is showing. One marker for both, because the reader's question is one
// question — can this figure still be stood behind — and two words for it would
// be two vocabularies for one fact.
//
// The commit half is asked first and is not an expiry: a result whose commit has
// moved is marked while it is seconds old, and the marker is the honest answer,
// because the count describes a tree that is not the one on screen. The age half
// is measuredAge's, reused rather than re-derived, so the bound and the literal
// are the ones the section's other rows already use.
func (m *model) measuredRunAge(kind measuredRunKind, now time.Time) string {
	if !m.measuredRunCurrent(kind) {
		return m.staleMark()
	}
	return m.measuredAge(m.measuredRun(kind).at, now, true)
}

// staleMark is the marker a measured value wears once it can no longer be stood
// behind: the footer's own `stale`, in the dim register, because a figure that
// has outlived its usefulness is a fact about the frame rather than an error in
// it. It is spelled once so the two ways a value goes stale cannot end up with
// two words.
func (m *model) staleMark() string {
	return render.Style(staleLabel, render.SGRDim, m.profile.Enabled)
}

// updatingMark is the footer's in-flight word, in the footer's register: a run
// the reader has started is the same fact as a refresh the tool is performing —
// something is under way and the frame is not yet final.
func (m *model) updatingMark() string {
	return render.Style(updatingLabel, render.SGRBoldRed, m.profile.Enabled)
}

// measuredAge is the age clause a measured row ends with: the distance from the
// value's own instant to now, or the staleness literal once that distance
// exceeds measuredStaleAfter and the figure is one whose validity the distance
// can end.
//
// expires is the whole asymmetry between the section's two rows, and it is
// stated per call rather than per figure name so the reason travels with the
// line. The git state expires: it describes a working tree, which changes
// whether or not the tool is watching, so an old count is a claim about a
// present that has moved on. The code figure does not: it is a pure function of
// the commit (D-14), so an old one is still the right answer for the commit it
// names, and marking it stale would ask the reader to act on a problem that is
// not there — `r` re-walks only when the commit has moved, and the commit is
// exactly what has not.
//
// Both forms go through the project's existing vocabulary rather than a second
// one. The age is render.AgeLabel — the one relative-date ladder this project
// has — and the staleness literal is the footer's own `stale`, in the dim
// register, because a figure that has outlived its usefulness is a fact about
// the frame rather than an error in it. D-17's requirement that every measured
// value carries its own age is kept for the git state by the mark replacing the
// age only at the point where the age has stopped meaning "current": past
// measuredStaleAfter, what the reader needs is the warning, and the warning is
// what the value's age has become.
func (m *model) measuredAge(at time.Time, now time.Time, expires bool) string {
	if expires && now.Sub(at) >= measuredStaleAfter {
		return m.staleMark()
	}
	return render.AgeLabel(at.Format(time.RFC3339), now)
}

// recapLocShortfall is the qualification the figure carries when the walk left
// anything out of it, and the empty string when it left nothing out.
//
// The four lists are the four ways a file can be missing from the totals
// (KPI-02, T-05-24), and each is named by its own count rather than folded into
// one number: `1 excluded, 1 unresolved` tells the reader which kind of gap the
// figure has and therefore what kind of doubt to hold. A list that is empty
// contributes nothing, and zeros are never printed — a clause that renders
// `0 failed` on every frame teaches the reader to skip the clause, which is the
// one habit this line cannot afford. Only the counts are rendered: the paths
// are the walk's result, and a frame is not a log.
func recapLocShortfall(res measured.LOCResult) string {
	clauses := make([]string, 0, 4)
	for _, clause := range [...]struct {
		count int
		noun  string
	}{
		{len(res.Excluded), "excluded"},
		{len(res.Unresolved), "unresolved"},
		{len(res.Failed), "failed"},
		{len(res.Partial), "partial"},
	} {
		if clause.count > 0 {
			clauses = append(clauses, fmt.Sprintf("%d %s", clause.count, clause.noun))
		}
	}
	if len(clauses) == 0 {
		return ""
	}
	return " · left out: " + strings.Join(clauses, ", ")
}

// groupThousands renders a count with its thousands separated by commas, the
// convention D-15's own example uses. It is written out rather than taken from
// a library for the reason the whole package avoids them: a locale-aware
// formatter would make the frame depend on the user's environment, and these
// are counts of lines, not currency.
func groupThousands(n int) string {
	digits := strconv.Itoa(n)
	sign := ""
	if strings.HasPrefix(digits, "-") {
		sign, digits = "-", digits[1:]
	}
	var b strings.Builder
	b.WriteString(sign)
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}
