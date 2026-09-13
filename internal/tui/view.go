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
	"github.com/lmarques/efx-next/internal/render"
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
	// The banner row's four literals: the death pair (bold red) and the
	// reduced-coverage pair (dim), each selected by width in live.go's banner().
	bannerLong      = "! live updates stopped - r to retry"
	bannerShort     = "! stopped - r to retry"
	coverageLong    = "! watcher coverage reduced - r to rebuild"
	coverageShort   = "! coverage reduced - r"
	helpGrammarLine = "search  /   text = subject | author:<text> | path:<text> | Enter runs, Esc clears"
)

// The UI-SPEC's overlay layout rule: two columns at W >= 60, one below. The
// gap is plain spaces — the overlay paints no background and styles nothing of
// its own.
const (
	helpTwoColumnWidth = 60
	helpColumnGap      = "  "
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
// screen. MouseMode is deliberately left at its zero value (MouseModeNone):
// mouse reporting would break herdr's drag-select-to-copy.
func (m *model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

// render assembles the frame: guard first, then the optional banner row, the
// body, the trailing status row and the footer. It reads no clock — every
// relative label was stamped into a row string when the window arrived — so
// two consecutive calls on an unmodified model return identical bytes and the
// renderer's frame-skip holds (Pitfall 4, T-02-05).
func (m *model) render() string {
	// The guard is branch one, so W=0/H=0 — the size the model's first View()
	// sees before the resize message arrives — is a correct frame, not a
	// panic (Pitfall 7).
	if m.width < minWidth || m.height < minHeight {
		return m.guardFrame()
	}

	bands := make([]string, 0, 4)
	if m.bannerVisible() {
		bands = append(bands, m.bannerRow())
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
// the last commit row up by one. In help mode the overlay takes the region
// over instead.
func (m *model) body() []string {
	if m.mode == modeHelp {
		return strings.Split(m.helpBody(), "\n")
	}
	return strings.Split(m.vp.View(), "\n")
}

// footer is exactly one row, always last: the counter zone, the state zone,
// then the hints. The state zone is empty in this plan — D-14's quiet-by-default
// means state appears only when abnormal — while the counter and the hints are
// always composed; the filter marker and copy confirmation arrive with the plans
// that own them.
func (m *model) footer() string {
	return footerZones(m.width, m.counterZone(), m.stateZone(), m.keys.hintLadder(), m.help)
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

// helpBody is the `?` overlay's content: the binding groups plus the search
// grammar line, in the body region (no floating box — a box would need a
// painted background). The 2-column/1-column split is decided here, on the
// frame's width, because the component's own FullHelpView places the groups it
// is handed side by side and would never stack them: the split is the frame's
// decision, not the component's (UI-SPEC Help mode).
func (m *model) helpBody() string {
	groups := m.keys.FullHelp()
	h := m.help
	h.SetWidth(1 << 20) // the frame, not the component, owns the column split

	if m.width < helpTwoColumnWidth {
		return strings.Join(helpColumn(groups, h), "\n") + "\n" + helpGrammarLine
	}
	// The halves keep the declared order: Move, Page and Pan are the
	// viewport's keys and stay in the left column, Search, View, Copy and
	// Quit are actions and take the right one. At seven groups that is 9
	// lines against 9, so the two columns read as a block.
	mid := len(groups) / 2
	left := strings.Join(helpColumn(groups[:mid], h), "\n")
	right := strings.Join(helpColumn(groups[mid:], h), "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top, left, helpColumnGap, right) +
		"\n" + helpGrammarLine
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
