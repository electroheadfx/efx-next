package tui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/electroheadfx/efx-next/internal/render"
)

// The UI-SPEC's hard floor. Below it the frame is the guard view and nothing
// else; at or above it the log renders.
const (
	minWidth  = 24
	minHeight = 4
)

// tierFullWidth is the LOG-07 content boundary: at W >= 45 a row renders its
// full field set, below it the compact graph + hash + subject form. It is a
// frame-width constant, like the floor above, so it lives with the frame's
// other geometry rather than with the row builder it selects.
const tierFullWidth = 45

// Copy fixed by the UI-SPEC's Copywriting Contract. No string in this file is
// invented at execution time.
const (
	guardCopy     = "need 24x4"
	emptyHeading  = "no commits yet"
	emptyBody     = "make a commit and it will appear here without relaunching"
	loadingLabel  = "loading..."
	endOfHistory  = "end of history"
	headNotLoaded = "HEAD not loaded - r refreshes"
	// The filter surfaces. `filter:` is the footer marker's token and the state
	// zone renders it immediately before the reconstructed query;
	// zeroMatchHeading is the filtered view's own empty state (never the
	// unfiltered `no commits yet`) and its hint names the documented way back.
	searchingLabel    = "searching..."
	filterPrefix      = "filter:"
	copiedPrefix      = "copied "
	zeroMatchHeading  = "no commits match this filter"
	zeroMatchHint     = "Esc clears the filter"
	promptLabel       = "filter: "
	promptPlaceholder = "author:  path:"
	// promptCharLimit is the UI-SPEC's input cap: the grammar has no length
	// rule of its own (a 300-character query parses), so the limit is a UI
	// concern and lives here beside the other prompt literals.
	promptCharLimit = 256
	// The banner row's four literals: the death pair (bold red) and the
	// reduced-coverage pair (dim), each selected by width in live.go's banner().
	bannerLong      = "! live updates stopped - r to retry"
	bannerShort     = "! stopped - r to retry"
	coverageLong    = "! watcher coverage reduced - r to rebuild"
	coverageShort   = "! coverage reduced - r"
	helpGrammarLine = "search  /   text = subject | author:<text> | path:<text> | Enter runs, Esc clears"
	// helpConfigLine is D-05's disclosure: the one line in the overlay that is
	// not a key, and the only place inside the product that says what the run
	// bindings above it will actually do. It is one sentence and it is short
	// because the overlay's own body does not wrap — it pans — so a sentence
	// longer than the narrowest pane would be met mid-word and read as a
	// fragment. Forty-five cells is exactly that pane's width: the worst case
	// shows it whole.
	//
	// It says the two facts a reader has to have before pressing the key: the
	// command is executed as it was written, with no shell to reinterpret it,
	// and the authority being spent is the reader's own. The rest of the story
	// — which file, which keys, what timeout — is the README's, because a
	// disclosure that grows into a manual stops being read.
	helpConfigLine = "commands run as written, with your privileges"
)

// The UI-SPEC's two-column layout rule: two columns at W >= 60, one below. The
// boundary is one number rather than one per surface — the help overlay's key
// groups and the recap root's sections fold at the same width, so a pane that
// has room for two columns has room for both — and the gap is plain spaces: the
// overlay and the root paint no background and style nothing of their own
// (view.go's no-floating-box rule).
const (
	twoColumnWidth = 60
	columnGap      = "  "
)

// The footer's own constants. zoneGap is the UI-SPEC's two-cell blank gap
// between zones (never a styled glyph: one over-wide separator would wrap the
// frame); minStateCells is the smallest room the state zone is still rendered
// in — an ellipsis plus one character of its head says something, anything
// narrower does not.
const (
	zoneGap       = "  "
	minStateCells = 4
	ellipsis      = "..."
)

// View returns the frame. AltScreen is a View field in bubbletea v2, not a
// program option, so no code path can render a frame outside the alternate
// screen.
//
// MouseMode is CellMotion: the terminal reports presses, releases and the wheel,
// and nothing else. Hover reporting is deliberately NOT asked for — all-motion
// would stream a report per cell crossed, which is traffic the product has no
// answer for and which captures the pointer for hovers — so the field is set to
// the level the pointer's own grammar needs and not one step further
// (T-260916il5-03, and CLAUDE.md's re-aimed row records the reasoning).
//
// The keyboard stays primary everywhere and the pointer is additive on every
// screen: the click, the synthesized double click and the wheel live in mouse.go
// and move only what the keys could have moved. The cost is recorded rather than
// hidden: herdr's drag-select-to-copy now needs the terminal's own modifier, a
// trade the product decision of 2026-09-16 (quick 260916-il5) took knowingly
// against the earlier refusal of any reporting.
func (m *model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// render assembles the frame: guard first, then the optional banner row, the
// recap's breadcrumb band (that view only), the body, the trailing status row
// and the footer. It reads no clock — every relative label was stamped into a
// row string when the window arrived — so two consecutive calls on an
// unmodified model return identical bytes and the renderer's frame-skip holds
// (Pitfall 4, T-02-05).
func (m *model) render() string {
	// The guard is branch one, so W=0/H=0 — the size the model's first View()
	// sees before the resize message arrives — is a correct frame, not a
	// panic (Pitfall 7).
	if m.width < minWidth || m.height < minHeight {
		return m.guardFrame()
	}

	bands := make([]string, 0, 5)
	if m.bannerVisible() {
		bands = append(bands, m.bannerRow())
	}
	if m.view == viewRecap {
		// The breadcrumb band names the path the recap is showing (D-01). The
		// log keeps the UI-SPEC's three-band frame; the recap's body band is one
		// row shorter for this line, so the frame still measures exactly the pane.
		bands = append(bands, m.recapBreadcrumb())
	}
	bands = append(bands, m.body()...)
	bands = append(bands, m.footer())
	return strings.Join(bands, "\n")
}

// guardFrame is the below-floor view: the requirement, then the current size
// when the pane has room for a second row. The size uses ASCII `x` because
// U+00D7 is width-ambiguous in a narrow pane. Nothing else is drawn and the
// program keeps watching: the log returns on the next resize with no key
// press, because this is a View branch and no quit message is produced.
func (m *model) guardFrame() string {
	rows := []string{guardCopy}
	if m.height >= 2 {
		rows = append(rows, render.Style(
			fmt.Sprintf("current %dx%d", m.width, m.height), render.SGRDim, m.profile.Enabled))
	}
	return strings.Join(rows, "\n")
}

// bannerRow is the D-12 degraded state: one row, a fixed literal, two
// width-keyed forms (four across the two degradation kinds), styled bold red
// for watcher death and dim for reduced coverage. The underlying error is never
// rendered — it reaches the user through stderr only (T-02-04, T-02-23).
func (m *model) bannerRow() string {
	text, red := m.banner()
	sgr := render.SGRDim
	if red {
		sgr = render.SGRBoldRed
	}
	return render.Style(text, sgr, m.profile.Enabled)
}

// body is the body band: the loaded region's rows plus the trailing status
// row, cut and padded to the pane by the viewport. The status row is not a
// reserved band — it is one more content line, so when it appears it shifts
// the last commit row up by one.
//
// In help mode the overlay takes the band over instead, through a viewport of
// its own: the same cut and pad, so a line wider than the pane is cut rather
// than wrapped, and the overlay's 19 single-column lines scroll instead of
// overflowing a frame the renderer would then trim from the top (CR-02).
func (m *model) body() []string {
	if m.mode == modeHelp {
		return strings.Split(m.helpVp.View(), "\n")
	}
	if m.view == viewRecap {
		return m.recapBodyLines()
	}
	return strings.Split(m.vp.View(), "\n")
}

// recapBodyLines is the recap's body band: the composed frame, whatever level
// or state it is showing.
//
// The frame is a cache: recapPublish composes it once per event, exactly the
// pane's width and exactly the band's height, and this function returns it as
// it stands. Nothing is composed while a frame is being drawn, which is what
// keeps View() a slice and the idle cost at zero (T-260916bej-03).
func (m *model) recapBodyLines() []string {
	if len(m.recap.frame) == 0 {
		// A pane narrower than the composition floor (or a frame not yet placed):
		// the band is the blanks the frame would have been, so the frame around it
		// keeps measuring exactly the pane.
		return blankLines(m.recapBodyRows())
	}
	return append([]string(nil), m.recap.frame...)
}

// blankLines is n empty rows, the shape a band nothing has drawn renders as.
func blankLines(n int) []string {
	lines := make([]string, 0, max(0, n))
	for i := 0; i < n; i++ {
		lines = append(lines, "")
	}
	return lines
}

// footer is exactly one row, always last: the counter zone, the state zone,
// then the hints. D-14's quiet-by-default means the state zone appears only
// when abnormal — a filter marker, an in-flight search or a copy confirmation
// — while the counter and the hints are always composed.
//
// In prompt mode the prompt line is the footer's leftmost zone instead of the
// counter, and the ladder composes exactly as it always does; at the UI-SPEC's
// prompt width the input fills the row, so the ladder finds no room and the
// prompt is the row — the same bytes the zone arithmetic's totality clamp
// would produce. The input is built with zero styles, so nothing in this row
// can carry an escape byte.
func (m *model) footer() string {
	if m.view == viewRecap {
		// The recap's footer carries its own ladder alone (the log's counter
		// describes a horizontal offset the recap does not have, D-04) and its
		// own state zone: D-16's freshness literals arrive through footerState,
		// and they pass through the same budget and drop ladder as every other
		// state literal — a freshness word is the first thing to truncate or
		// yield, never the counter or `? help`.
		return footerZones(m.width, "", m.footerState(), m.keys.hintLadder(viewRecap), m.help)
	}
	left, state := m.counterZone(), m.stateZone()
	if m.mode == modePrompt {
		left, state = m.prompt.View(), ""
	}
	return footerZones(m.width, left, state, m.keys.hintLadder(viewLog), m.help)
}

// syncPromptWidth sizes the prompt's horizontal scroll window from the footer:
// the pane minus the label minus one cell of breathing room (UI-SPEC). The
// input scrolls rather than wraps, so the footer stays exactly one row.
func (m *model) syncPromptWidth() {
	m.prompt.SetWidth(max(0, m.width-lipgloss.Width(m.prompt.Prompt)-1))
}

// narrowestHint is the width of the active view's ladder tail — `? help`, the
// group that is never dropped — measured with the help component at an
// unbounded width exactly as footerZones renders it. It is the room the
// footer guarantees to the hints at every width.
func (m *model) narrowestHint() int {
	ladder := m.keys.hintLadder(m.view)
	if len(ladder) == 0 {
		return 0
	}
	h := m.help
	h.SetWidth(1 << 20)
	return lipgloss.Width(h.ShortHelpView(ladder[len(ladder)-1]))
}

// stateBudget is the room the state zone may occupy before the counter or
// `? help` would be at risk: the pane minus the left zone, both zone gaps and
// the narrowest ladder entry. The growable state — the filter marker — is
// fitted to this budget before footerZones ever measures it, so the marker
// truncates first and the zones that must never drop are never the ones to
// give way.
func (m *model) stateBudget() int {
	return m.width - lipgloss.Width(m.counterZone()) - 2*len(zoneGap) - m.narrowestHint()
}

// counterZone is the footer's left zone: `[<]N/M[>]`, the body's current offset
// in cells over the loaded region's largest overflow (LOG-06). The two edge
// cells are the only markers that content is hidden: `<` appears only when the
// body is panned and `>` only when more content is still to the right, and each
// is replaced by a blank cell of the same width when absent. N is right-aligned
// to M's digit count for the same reason — the field's width is then a function
// of M alone, so it never jitters as the offset crosses either end or as N gains
// a digit, and the hint ladder beside it cannot shift mid-pan. The counter is
// never dropped.
//
// M is the model's maxXOffset, computed in syncBody from the padded content the
// viewport was given — so it is by construction the offset the pan actually
// reaches, never an independent estimate.
func (m *model) counterZone() string {
	n, max := m.vp.XOffset(), m.maxXOffset
	less, more := " ", " "
	if n > 0 {
		less = "<"
	}
	if n < max {
		more = ">"
	}
	mx := strconv.Itoa(max)
	return "[" + less + "]" + fmt.Sprintf("%*d", len(mx), n) + "/" + mx + "[" + more + "]"
}

// stateZone is the footer's middle zone: the UI-SPEC's copy literals only, and
// empty for D-14's quiet default. Which literal wins is live.go's single
// precedence list (footerState); this function is only the frame's way of
// reading it, so the ordering cannot be re-derived here.
func (m *model) stateZone() string {
	return m.footerState()
}

// footerZones assembles the footer's three zones into exactly one unwrapped
// row. It is a pure function of (width, zones, ladder) so the ladder is
// testable without a terminal.
//
// The priority is the UI-SPEC's: the counter is never dropped and `? help` is
// never dropped; the hint groups drop by importance along the ladder; the state
// zone tail-truncates before `? help` is at risk. The ladder is scanned widest
// first, so the first entry that fits with the state whole wins; failing that,
// the first that still leaves the state minStateCells of room wins and the state
// truncates into it; failing that the ladder's narrowest entry renders and the
// state is dropped rather than rendered as a stub.
//
// Truncation is the frame's job, never the help component's: the component is
// measured at an unbounded width and each ladder entry renders whole, because a
// post-hoc cut of a rendered hint string can sever an escape sequence exactly at
// the width this function exists for (T-02-19).
func footerZones(width int, counter, state string, ladder [][]key.Binding, h help.Model) string {
	if width < 1 {
		return ""
	}
	h.SetWidth(1 << 20)

	counterW := lipgloss.Width(counter)
	hints := ""
	for _, set := range ladder {
		out := h.ShortHelpView(set)
		outW := lipgloss.Width(out)
		if state == "" {
			if counterW+len(zoneGap)+outW <= width {
				hints = out
				break
			}
			continue
		}
		room := width - counterW - 2*len(zoneGap) - outW
		if room >= lipgloss.Width(state) {
			return joinZones(counter, state, out)
		}
		if room >= minStateCells {
			hints, state = out, truncateCells(state, room)
			break
		}
	}
	if hints == "" && len(ladder) > 0 {
		// Nothing on the ladder fits beside the state: keep the narrowest entry
		// (`? help`) and give the state whatever is left of the row, or
		// nothing at all.
		hints = h.ShortHelpView(ladder[len(ladder)-1])
		room := width - counterW - 2*len(zoneGap) - lipgloss.Width(hints)
		if state != "" && room >= minStateCells {
			state = truncateCells(state, room)
		} else {
			state = ""
		}
	}

	row := joinZones(counter, state, hints)
	// Totality, not policy: a counter wider than the whole row (an M of eleven
	// digits at a 24-cell pane) could still overflow, and a wrapped footer would
	// break the frame's row count. Every supported width with a reachable M
	// returns above this line.
	if lipgloss.Width(row) > width {
		row = ansi.Cut(row, 0, width)
	}
	return row
}

// joinZones joins the footer's non-empty zones with the UI-SPEC's two-cell gap,
// so an empty zone leaves no orphan gap behind.
func joinZones(zones ...string) string {
	parts := make([]string, 0, len(zones))
	for _, zone := range zones {
		if zone != "" {
			parts = append(parts, zone)
		}
	}
	return strings.Join(parts, zoneGap)
}

// truncateCells shortens s to at most `cells` columns, keeping its head and
// marking the cut with the ASCII ellipsis. The cut is ANSI-aware, so a styled
// literal is never severed mid-sequence.
func truncateCells(s string, cells int) string {
	if cells <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= cells {
		return s
	}
	if cells <= len(ellipsis) {
		return ansi.Cut(s, 0, cells)
	}
	return ansi.Cut(s, 0, cells-len(ellipsis)) + ellipsis
}

// helpBody is the `?` overlay's content: the active view's binding groups plus
// that view's footnote, in the body region (no floating box — a box would need
// a painted background). The 2-column/1-column split is decided here, on the
// frame's width, because the component's own FullHelpView places the groups it
// is handed side by side and would never stack them: the split is the frame's
// decision, not the component's (UI-SPEC Help mode).
func (m *model) helpBody() string {
	groups := m.keys.fullHelp(m.view)
	h := m.help
	h.SetWidth(1 << 20) // the frame, not the component, owns the column split

	if m.width < twoColumnWidth {
		return strings.Join(helpColumn(groups, h), "\n") + m.helpFootnote()
	}
	// The halves keep the declared order: the viewport's keys (the log's Move,
	// Page and Pan; the recap's Move and Page) stay in the left column, the
	// actions take the right one. The log splits 9 lines against 10 now that
	// its View group carries the switch; the recap splits 6 against 6, its
	// Enter/Esc group having joined its switch and quit groups.
	mid := len(groups) / 2
	left := strings.Join(helpColumn(groups[:mid], h), "\n")
	right := strings.Join(helpColumn(groups[mid:], h), "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top, left, columnGap, right) +
		m.helpFootnote()
}

// helpFootnote is the overlay's closing line: each view's one sentence about
// something other than a key.
//
// The log gets its search grammar, because the log is where the filter exists
// and the overlay is where a reader learns keys they have not used. The recap
// gets the code-execution disclosure, and only for a project whose
// configuration declares a command: this is the view where those commands are
// run, so this is the overlay under which they can be pressed, and a project
// with nothing declared has nothing to disclose — the same rule the bindings
// themselves obey, so the sentence and the keys it explains cannot disagree
// about whether the feature exists (T-05-33).
//
// The recap returns nothing at all when it has nothing to say, and that is
// deliberate rather than incidental: the footnote is the overlay's last line,
// and a blank one would spend a row of a narrow pane on nothing.
func (m *model) helpFootnote() string {
	if m.view == viewRecap {
		if !m.measuredDeclaresCommands() {
			return ""
		}
		return "\n" + helpConfigLine
	}
	return "\n" + helpGrammarLine
}

// helpColumn stacks one set of binding groups vertically: each group is
// rendered on its own — one binding per line, the component's per-group
// layout — and the blocks follow in declaration order.
func helpColumn(groups [][]key.Binding, h help.Model) []string {
	parts := make([]string, 0, len(groups))
	for _, g := range groups {
		parts = append(parts, h.FullHelpView([][]key.Binding{g}))
	}
	return parts
}
