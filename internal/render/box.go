package render

// This file owns the product's first block primitives: a bordered, padded
// rectangle and the ANSI-aware wrap that fills it. They sit beside Style
// because they obey the same two rules the rest of this package does — every
// width is measured ANSI-aware, and every styled span goes through one gate, so
// toggling colour never changes a cell of the logical content (D-05).
//
// Two properties are contract rather than decoration, and both are asserted:
//
//   - every emitted line measures exactly the requested width in cells. A frame
//     is a grid; a block that spent one cell more or less than it was asked for
//     would break the vp's soft wrap and the pane's fit contract with it.
//   - the border is drawn in printable runes rather than in colour. A monochrome
//     terminal has no hue to spend, so the shape of the block — the enclosure,
//     the padding, the isolated figure — is what has to survive it. Colour is
//     never the only signal (the rule measuredMarker is written under).
//
// Nothing here reads a clock, formats a number or touches the model: the
// primitive receives composed strings and returns composed strings.

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// The card's border runes: light box drawing, one cell each, so the structure
// is printable rather than painted.
const (
	BoxTopLeft     = "┌"
	BoxTopRight    = "┐"
	BoxBottomLeft  = "└"
	BoxBottomRight = "┘"
	BoxHorizontal  = "─"
	BoxVertical    = "│"

	// BoxRail is the two cells that open every interior line — the left border
	// and its padding. It is exported because the recap's cursor marker
	// replaces exactly these two cells when a selectable line inside a card is
	// selected, which is what keeps the line's body text in its own column
	// (recapReplaceRail).
	BoxRail = BoxVertical + " "
)

// BoxInset is the cells a boxed line spends on its two rails and their padding:
// four, so a card's interior is its width less four.
const BoxInset = 4

// BoxRailPrefix is the exact byte prefix every interior line of a Box opens
// with under a profile: the light vertical, its dim sequence when colour is on,
// and the one cell of padding behind it. It is exported because the recap's
// cursor marker replaces exactly these cells — the rail of a selected row
// inside a card, or the two plain cells of a row outside one — so the row's
// body text keeps its column however the row is drawn (recapReplaceRail).
func BoxRailPrefix(p Profile) string {
	return Style(BoxVertical, SGRDim, p.Enabled) + " "
}

// boxMinWidth is the narrowest width the primitive draws a rectangle at. Below
// it there is no interior left to put content in, and a degenerate rectangle
// would be a border with nothing inside it; the caller gets its own lines
// wrapped to the width instead, so a narrow pane degrades to plain wrapped text
// rather than to broken box drawing.
const boxMinWidth = BoxInset + 2

// BoxDrawn reports whether Box draws a rectangle at width — a top rule, the
// content beneath it, a bottom rule — rather than degrading to the content's own
// wrapped lines. It is the threshold Box itself branches on, exported because a
// caller that has to know where a boxed block's content begins (the recap places
// a selectable card's identity on the figure's own line) must ask the primitive
// rather than count lines and re-derive a width it does not own.
func BoxDrawn(width int) bool {
	return width >= boxMinWidth
}

// Box draws a bordered block: a top rule, every content line wrapped to the
// interior and padded to it, and a bottom rule. Every returned line measures
// exactly width cells.
//
// The content lines are wrapped word-aware and character-fallback — the same
// ladder ansi's own wrapping uses, and the one the recap's 45-cell frames
// already show (a long word breaks mid-word rather than overflowing the pane).
// Wrapping is ANSI-aware: a styled span that straddles a line break is closed
// at the break and re-opened on the next line, so the styled text survives the
// wrap and stripping every escape sequence still yields the plain bytes.
func Box(content []string, width int, p Profile) []string {
	if width <= 0 {
		return nil
	}
	if !BoxDrawn(width) {
		lines := make([]string, 0, len(content))
		for _, c := range content {
			lines = append(lines, wrapCells(c, width)...)
		}
		return lines
	}

	interior := width - BoxInset
	rail := BoxRailPrefix(p)
	// Each rule is one styled span rather than a sequence per rune: the frames
	// carry these bytes to a terminal and into the colour overlay's stripped
	// comparison, and one span per rule is the same picture in a fraction of
	// the bytes.
	edge := Style(strings.Repeat(BoxHorizontal, width-2), SGRDim, p.Enabled)

	lines := make([]string, 0, len(content)+2)
	lines = append(lines, Style(BoxTopLeft, SGRDim, p.Enabled)+edge+Style(BoxTopRight, SGRDim, p.Enabled))
	for _, c := range content {
		for _, line := range wrapCells(c, interior) {
			lines = append(lines, rail+padCells(line, interior)+" "+Style(BoxVertical, SGRDim, p.Enabled))
		}
	}
	lines = append(lines, Style(BoxBottomLeft, SGRDim, p.Enabled)+edge+Style(BoxBottomRight, SGRDim, p.Enabled))
	return lines
}

// BoxFocusMarker is the focused block's monochrome signal: one printable cell
// written before the title inside the top rule, so focus survives a terminal
// with no colour to spend (the rule Box itself is written under). It is a
// logical rune rather than a style, and it is replaced in exactly the two cells
// the block's rail occupies when a selectable row inside it is selected, so
// neither signal is ever carried by colour alone.
const BoxFocusMarker = "◆"

// BoxTitle is a block's title band: its text, and whether the block is the
// focused one. The text is empty for a block that draws an untitled rule.
type BoxTitle struct {
	Text    string
	Focused bool
}

// boxTitleMinCells is the room a top rule spends before its title: the two
// corner cells, the one dash the title is set behind, and the two spaces that
// delimit it. A title that does not fit inside the rule's remaining cells is
// not drawn at all rather than cut, because a half-drawn title is a word the
// reader has to guess at.
const boxTitleMinCells = 5

// BoxTitled draws a bordered block whose title is embedded in its top rule: the
// rule is `┌─ <title> ───┐`, so the block spends no row of its interior on a
// heading. It obeys every contract Box obeys — nil at a non-positive width, the
// content's own wrapped lines when !BoxDrawn(width), and every emitted line
// measuring exactly width cells — and it adds one of its own: the rule is drawn
// untitled when the delimited title plus the two corners do not fit the width.
//
// Styling goes through the one gate, Style. The title is the chrome accent
// (SGRBoldMagenta) whether or not the block is focused, because the title names
// the block rather than its state; the corners and rules take the accent for
// the focused block and the dim register for every other, which is the focus
// ring. The rail stays BoxRailPrefix at every profile, because the cursor
// marker's contract is written against that exact prefix — a rail painted in
// the accent would be a rail the marker could no longer replace.
//
// A focused title leads with BoxFocusMarker, inside the same rule: the marker
// is part of the title's own bytes, so stripping the SGR returns one logical
// string per block and a monochrome pane still shows which block has the
// keyboard.
func BoxTitled(content []string, width int, title BoxTitle, p Profile) []string {
	if width <= 0 {
		return nil
	}
	if !BoxDrawn(width) {
		return wrapColumns(content, width)
	}

	interior := width - BoxInset
	rail := BoxRailPrefix(p)
	frame := SGRDim
	if title.Focused {
		frame = SGRBoldMagenta
	}

	lines := make([]string, 0, len(content)+2)
	lines = append(lines, boxTopRule(width, title, frame, p))
	for _, c := range content {
		for _, line := range wrapCells(c, interior) {
			lines = append(lines, rail+padCells(line, interior)+" "+Style(BoxVertical, frame, p.Enabled))
		}
	}
	lines = append(lines, Style(BoxBottomLeft, frame, p.Enabled)+
		Style(strings.Repeat(BoxHorizontal, width-2), frame, p.Enabled)+
		Style(BoxBottomRight, frame, p.Enabled))
	return lines
}

// boxTopRule is the titled top rule: the left corner, one dash, the delimited
// title, the filler dashes that spend the rest of the width, and the right
// corner. Its width is exactly width cells by construction, and a title that
// would leave the rule without its delimiter is not drawn.
func boxTopRule(width int, title BoxTitle, frame string, p Profile) string {
	text := title.Text
	if title.Focused && text != "" {
		text = BoxFocusMarker + " " + text
	}
	if text != "" && width >= ansi.StringWidth(text)+boxTitleMinCells {
		filler := width - boxTitleMinCells - ansi.StringWidth(text)
		return Style(BoxTopLeft+BoxHorizontal+" ", frame, p.Enabled) +
			Style(text, SGRBoldMagenta, p.Enabled) +
			Style(" "+strings.Repeat(BoxHorizontal, filler)+BoxTopRight, frame, p.Enabled)
	}
	return Style(BoxTopLeft, frame, p.Enabled) +
		Style(strings.Repeat(BoxHorizontal, width-2), frame, p.Enabled) +
		Style(BoxTopRight, frame, p.Enabled)
}

// wrapColumns is the primitives' shared degraded path — Box's and BoxTitled's —
// of wrapping a content block to a width too narrow to enclose.
func wrapColumns(content []string, width int) []string {
	lines := make([]string, 0, len(content))
	for _, c := range content {
		lines = append(lines, wrapCells(c, width)...)
	}
	return lines
}

// padCells returns s padded on the right to exactly w cells. A line that is
// already wider is cut rather than allowed through: the box's width guarantee
// is the reason the pane's fit contract survives the block, so the primitive
// refuses to emit an over-wide line even if a caller handed it one.
func padCells(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if got := ansi.StringWidth(s); got > w {
		return ansi.Cut(s, 0, w)
	} else if got < w {
		return s + strings.Repeat(" ", w-got)
	}
	return s
}

// WrapLine wraps s to lines of at most width cells, word-aware with a
// character fallback, and ANSI-aware: a styled span that straddles a break is
// closed at the break and re-opened on the next line, so the lines carry the
// same styling they would as one line and stripping every escape sequence
// yields the plain bytes.
//
// It is the block primitive's own ladder, exported because a line that breaks in
// this product has to break at the same cell wherever it is drawn: the recap's
// root wraps each of its columns to its own width before laying them side by
// side, and a second wrap living beside this one is exactly the drift that would
// put a joined line one cell over the pane. The break-space rule is this
// ladder's: the space a break lands on is dropped, and a space between a count
// and the word it counts is not a preferred break.
func WrapLine(s string, width int) []string {
	return wrapCells(s, width)
}

// wrapCells wraps s to lines of at most w cells.
//
// The wrap is written here rather than taken from a wrapper because the input
// carries the product's own SGR constants: the styled spans are decoded into
// cells first, so the break decisions are made on the cell widths alone and are
// therefore identical with colour on and colour off — which is what makes
// stripping a coloured block return the monochrome bytes exactly.
func wrapCells(s string, w int) []string {
	if w <= 0 {
		return nil
	}
	cells := boxCells(s)
	if len(cells) == 0 {
		return []string{""}
	}
	lines := make([]string, 0, 1+len(cells)/w)
	for start := 0; start < len(cells); {
		width, end := 0, start
		for end < len(cells) {
			cw := ansi.StringWidth(string(cells[end].r))
			if width+cw > w {
				break
			}
			width += cw
			end++
		}
		if end <= start {
			// A single cell wider than the line: it cannot be split, so it is
			// taken alone rather than looping on it.
			end = start + 1
		}
		if end >= len(cells) {
			lines = append(lines, boxLine(cells[start:end]))
			break
		}
		// The break prefers the last space inside the line, and falls back to a
		// character break when the line holds no usable space. A space between a
		// count and the noun it counts is not a preferred break: `1` on one line
		// and `conflict` on the next is the width talking rather than the reader
		// reading, and the measured figures are counts above all. When such a
		// space is the line's only one it is still taken — the alternative is a
		// break inside a word.
		cut := -1
		for i := end - 1; i > start; i-- {
			if cells[i].r == ' ' && !countGap(cells, i) {
				cut = i
				break
			}
		}
		if cut <= start {
			for i := end - 1; i > start; i-- {
				if cells[i].r == ' ' {
					cut = i
					break
				}
			}
		}
		if cut <= start {
			cut = end
		}
		lines = append(lines, boxLine(cells[start:cut]))
		start = cut
		for start < len(cells) && cells[start].r == ' ' {
			start++
		}
	}
	return lines
}

// countGap reports whether the space at i separates a count from the word it
// counts — `1 conflict`, `3 errors` — which is the one space a break avoids. It
// is read off the neighbouring cells rather than from a pattern over the line,
// so it costs nothing and cannot disagree with the cells the break is computed
// on.
func countGap(cells []boxCell, i int) bool {
	return i > 0 && i+1 < len(cells) &&
		unicode.IsDigit(cells[i-1].r) && unicode.IsLetter(cells[i+1].r)
}

// boxCell is one printable cell with the SGR sequence that was active when it
// was written, so a line can be re-emitted with its styling re-opened at a wrap.
type boxCell struct {
	r   rune
	sgr string
}

// boxCells decodes s into cells, consuming the SGR sequences the product's own
// vocabulary writes and attaching the active one to each rune behind it. A
// reset clears the active sequence; any other sequence replaces it, which is
// what a terminal does with the independent sequences this package emits.
func boxCells(s string) []boxCell {
	cells := make([]boxCell, 0, len(s))
	active := ""
	for i := 0; i < len(s); {
		if s[i] == 0x1b && strings.HasPrefix(s[i:], "\x1b[") {
			if j := strings.IndexByte(s[i:], 'm'); j > 0 {
				seq := s[i : i+j+1]
				if seq == SGRReset {
					active = ""
				} else {
					active = seq
				}
				i += j + 1
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		cells = append(cells, boxCell{r: r, sgr: active})
		i += size
	}
	return cells
}

// boxLine re-emits a run of cells as one line, writing a style's sequence only
// where the active style changes and closing an open style at the line's end,
// so no line leaks a span onto the row beneath it.
func boxLine(cells []boxCell) string {
	var b strings.Builder
	active := ""
	for _, c := range cells {
		if c.sgr != active {
			if c.sgr == "" {
				b.WriteString(SGRReset)
			} else {
				b.WriteString(c.sgr)
			}
			active = c.sgr
		}
		b.WriteRune(c.r)
	}
	if active != "" {
		b.WriteString(SGRReset)
	}
	return b.String()
}
