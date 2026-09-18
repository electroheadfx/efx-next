package tui

// This file owns the recap's block page: the page and block specs a level hands
// to the layout, the vertical allocation over the band, the per-block viewports
// and the composer that draws the frame. It sits beside recap.go because what it
// composes is the level's own rows (recapRow): a block's rows are the level's
// rows re-grouped, never a second derivation of them.
//
// Three properties are contract rather than decoration, and every one of them is
// asserted:
//
//   - the frame measures exactly the pane. Every drawn line is exactly the
//     page's width in cells and the composed frame is exactly the band's height
//     in lines, at every tier — the 80-cell pane, the 45-cell one, the
//     10-row one — so the frame arithmetic around the body keeps holding
//     whatever the terminal is.
//   - the block is the scroll unit. Each drawn block carries its own viewport,
//     so the place a block was left at is that block's own and a refresh or a
//     resize restores it rather than resetting the page (D-06).
//   - the content is wrapped once. Every row is pre-wrapped to its block's
//     interior before the border is drawn, so the box's own wrap finds nothing
//     left to break and the row-to-line table the cursor's follow reads is
//     exact.
//
// Nothing here reads a clock, formats a number or touches the model: the layer
// receives composed rows and returns composed lines. The block page draws what
// the model derived and derives nothing itself (D-12).

import (
	"sort"
	"strings"

	"charm.land/bubbles/v2/viewport"
	"github.com/charmbracelet/x/ansi"

	"github.com/electroheadfx/efx-next/internal/gsd"
	"github.com/electroheadfx/efx-next/internal/render"
)

// The block ids: the stable names of the blocks the pages draw. An id is what
// keys a block's stored place and what the focus cycle walks, so it must not
// move between publishes — the page's own layout numbers may, the names may not.
const (
	recapBlockKPI      = "kpi"
	recapBlockPosition = "position"
	recapBlockPhases   = "phases"
	recapBlockWarming  = "warming"
	// The phase page's wave blocks: the left and right halves of the wave list,
	// and the lone block a page carries when it has at most one group — where it
	// spans the full width and the first two ids are not spent, because a page of
	// one block has one place to store rather than two.
	recapBlockWavesLeft  = "waves-left"
	recapBlockWavesRight = "waves-right"
	recapBlockWaves      = "waves"
	// The plan page's four blocks: the execution facts beside the status figures,
	// then the declared must-haves and the paired summary. Each is a named
	// destination for the Tab cycle and a slot of its own in the per-block store,
	// so walking off the page and back restores the block the reader was in
	// (D-06).
	recapBlockExecution = "execution"
	recapBlockStatus    = "status"
	recapBlockMustHaves = "must-haves"
	recapBlockSummary   = "summary"
	// recapBlockBuild is the output page's one block — one output, one block,
	// whatever command produced it. The block's place is keyed together with the
	// level's slot, so the build's and the test's places stay distinct.
	recapBlockBuild = "output"
)

// The colour map's registers, spelled once. Each is one of the shipping
// palette's own constants — the design adds no colour to the terminal, only the
// meaning of the ones already spent — and every one of them goes through the one
// gate (render.Style), so colour stays a pure overlay on the logical content.
const (
	// toneNeutral is the plain foreground: values that carry no reading.
	toneNeutral = render.SGRWhite
	// toneAccent is the block chrome's hue: titles and the focused frame.
	toneAccent = render.SGRBoldMagenta
	// toneOK is the green register: complete, zero, 100%.
	toneOK = render.SGRBoldGreen
	// toneWarn is the amber register: in progress, below the bound.
	toneWarn = render.SGRBoldYellow
	// toneBad is the red register: blocked, conflicting, non-zero errors.
	toneBad = render.SGRBoldRed
	// toneDim is the dim register: labels and secondary text.
	toneDim = render.SGRDim
)

// The layout's numbers, from the design's rules 1 and 6. recapBlockMinRows is
// the shortest a boxed block may be (a top rule, one content row, a bottom
// rule); each page band must hold its own blocks at that height, and when the
// bands' minimums cannot fit together at all — their sum is the test — the page
// degrades to single-block mode rather than drawing a degenerate rectangle.
const (
	recapBlockMinRows = 3
	// recapCardBandWidth is the width at which a three-card KPI band goes
	// across: three cards of twenty cells with two-cell gaps (3*20 + 2*2).
	// Below it the band renders one card per line.
	recapCardBandWidth = 64
	// recapCardGap is the cells between two cards of an across band.
	recapCardGap = 2
	// recapCardMinCells is the narrowest a card may be drawn at; it is what the
	// band's threshold is derived from and is kept so the two cannot drift.
	recapCardMinCells = 20
	// recapFactGap is the cells between the two cells of a paired facts row: ONE
	// cell, not the page's columnGap. A paired row is a table's two cells, not
	// the page's two columns — the two cells are one fact row read left to
	// right, and the page's wider gap would read them as two columns. The number
	// is what the plan page's Execution grid spends: the box's content column is
	// 51 cells at the 112-cell layout, splitting 30 and 20, and the two facts the
	// box carries — the fixture's joined dependencies at 24 cells and its status
	// at 15 — fill their cells there. At the 80-cell layout that column is 35 and
	// the pair's 40 cells do not fit, so the block draws one fact per line: the
	// grid's ratio and this one-cell gap earn their keep even in a tier that
	// cannot seat a pair, because they are what a tier that can reads.
	// Do not "fix" it to columnGap.
	recapFactGap = " "
)

// recapCoverageTone is the one reading of a coverage figure: green at 100%,
// amber below it — a project or phase whose plans are not all paired with
// summaries is in progress, and a complete one is not. It is read by every
// surface that renders a coverage figure (the Position block's coverage row and
// the phase band's Coverage card), so one reading cannot be spelled in two
// tones.
func recapCoverageTone(c gsd.Coverage) string {
	if c.Percent >= 100 {
		return toneOK
	}
	return toneWarn
}

// recapCompleteTone reads a done-over-total pair the same way: green once every
// unit is done, amber while any is outstanding. A zero-total pair reads green —
// nothing is outstanding — which is the same answer the zero-plan coverage
// figure gives, for the same reason.
func recapCompleteTone(done, total int) string {
	if done >= total {
		return toneOK
	}
	return toneWarn
}

// recapVerificationTone reads a phase's verification figures: green while there
// is nothing to report — no gaps and no human checkpoint — and amber above it.
// Amber and never red: a phase holding failures is in progress, not blocked, and
// the red register is spent on the figure that does name a block.
func recapVerificationTone(f gsd.Flags) string {
	if f.VerificationFailures == 0 && f.HumanCheckpoints == 0 {
		return toneOK
	}
	return toneWarn
}

// recapBlockedUATTone reads the blocked-UAT figure: green at zero, red above it.
// A blocked item is a stop rather than a warning, which is what makes this the
// one phase figure the red register names.
func recapBlockedUATTone(f gsd.Flags) string {
	if f.BlockedUAT == 0 {
		return toneOK
	}
	return toneBad
}

// recapPlanStatusFigure is the plan page's status figure: the status the plan's
// own frontmatter publishes, or the absence. Both boxes that state it — the
// Execution block's status fact and the Status block's own row — read it here.
// The figure is never defaulted — a plan whose status is unread says so rather
// than reading as planned (T-04-07).
func recapPlanStatusFigure(plan gsd.Plan) string {
	if plan.Status == "" {
		return recapAbsent
	}
	return plan.Status
}

// recapPlanStatusTone reads a plan's status: an absent status is dim — nothing
// was claimed — complete is green, the planned state is amber because the plan
// is in progress by definition, and every other non-empty reading is red. The
// register answers what the word means, so a status the model has never seen
// still lands on the loud end rather than on the quiet one.
func recapPlanStatusTone(status string) string {
	switch status {
	case "":
		return toneDim
	case "complete":
		return toneOK
	case "planned":
		return toneWarn
	}
	return toneBad
}

// recapPlanWaveTone reads a plan's wave: dim while none is declared, neutral
// otherwise. A wave number is a position rather than a reading, so it carries no
// judgement — the neutral register is the row's own claim that the cell says
// what it says and no more.
func recapPlanWaveTone(wave *int) string {
	if wave == nil {
		return toneDim
	}
	return toneNeutral
}

// recapPlanAutonomyFigure is the autonomy fact's figure: `auto` or `human` from
// the plan's pointer, or the absence. The Status block's own row reads it. An
// absent autonomy keeps its absent spelling rather than defaulting to a value
// that would read as a claim (T-04-07).
func recapPlanAutonomyFigure(autonomous *bool) string {
	if autonomous == nil {
		return recapAbsent
	}
	if *autonomous {
		return "auto"
	}
	return "human"
}

// recapPlanAutonomyTone reads a plan's autonomy: dim while none is declared,
// green for auto, amber for human. A human checkpoint is the warn tier and not a
// failure — someone must look, which is a state to notice rather than a fault —
// and the red register stays spent on the readings that name one.
func recapPlanAutonomyTone(autonomous *bool) string {
	if autonomous == nil {
		return toneDim
	}
	if *autonomous {
		return toneOK
	}
	return toneWarn
}

// recapBandSpec is one row of a page's block band: its share of the rows the
// head and the cards leave, and the ratio its columns split at. A page that
// declares no bands has exactly one, taking every leftover row at the three
// fifths the root's columns are budgeted at, so a single-band page keeps the
// arithmetic and the bytes it has always had.
type recapBandSpec struct {
	weight int
	num    int
	den    int
}

// recapBlockSpec is one block of a level's page, before placement. id is the
// block's stable name; rows are the level's own rows in order, with the
// section's heading left out (the title lives in the border now); weight is the
// block's share of its band's rows; the block's place is band + column + stack —
// the band it sits in, its column inside that band and its order inside that
// column — span is how many of a row's columns the block fills, 1 everywhere
// but a page's lone full-width block, and primary marks the block the page
// focuses when no stored focus stands. band's zero value is the page's first
// band, so a single-band page sets no field.
//
// pair declares the block's rows a grid of facts laid two across. It is the
// rows' own statement about their shape and not a layout instruction: the
// composer seats a pair in one line when the interior has the cells for both
// and draws them one per line when it does not, so the flag never decides a
// width. The plan page's Execution block is the one block that sets it — its
// facts are status and depends_on, and two facts per line is what makes them a
// table instead of a list.
type recapBlockSpec struct {
	id      string
	title   string
	rows    []recapRow
	weight  int
	band    int
	column  int
	stack   int
	span    int
	primary bool
	pair    bool
}

// recapCardSpec is one card of a page's KPI band: its label, its figure and the
// register the figure is drawn in. The tone is selected by the reading's own
// selector (recapCoverageTone and its neighbours), never by the card.
type recapCardSpec struct {
	title  string
	figure string
	tone   string
}

// recapPage is a level's whole body: the head chrome above the band, the KPI
// band, and the blocks laid into the band rows the page declares. A page with a
// head and nothing else is a pre-page state (rule 11) — the composer draws it
// without a border, a title or a viewport.
//
// The bands are the page's own geometry and its ratio budget: nil means one
// band, taking every leftover row at the three fifths the root's columns are
// budgeted at, so a page that declares none keeps the arithmetic and the bytes
// it has always had.
type recapPage struct {
	head   []recapRow
	cards  []recapCardSpec
	blocks []recapBlockSpec
	bands  []recapBandSpec
}

// recapBlockPlace is one block's stored place at one level: the identity its
// cursor was left on, the line offset its viewport was scrolled to, and the
// cells it was panned by. Storing the triple per block is what makes a level
// return to the place it was left at — focus included — rather than to a
// recomputed default (D-06).
type recapBlockPlace struct {
	cursor string
	offset int
	pan    int
}

// recapPlacedBlock is one drawn block: its spec, the frame cell it starts at,
// its size, its own viewport, and the line index each of its rows starts at
// (len(rows)+1 entries, the last one the content's line count) — the table the
// cursor's follow reads, exact because the content was wrapped here.
type recapPlacedBlock struct {
	spec   recapBlockSpec
	x, y   int
	w, h   int
	vp     *viewport.Model
	starts []int
}

// recapPlacement is a placed page: the composed head and card lines, the drawn
// blocks, the page's focus order and the band's dimensions. order names every
// block of the page — drawn or not — because single-block mode draws one block
// while the focus cycle still walks the whole page's reading order. bands holds
// the rows each page band was given, in page order, and is nil when the page
// drew no block; the composer draws each band at exactly the rows recorded here
// and derives no height of its own.
type recapPlacement struct {
	head   []string
	cards  []string
	blocks []recapPlacedBlock
	order  []string
	focus  string
	bands  []int
	width  int
	height int
}

// recapMarkedLine is the composed line the cursor's marker replaces: the block
// it lives in and the line's index inside that block's content (not the frame),
// so the composer can find the drawn line without re-deriving anything.
type recapMarkedLine struct {
	block string
	line  int
}

// recapResolvedFocus is the block a page keeps focused: the caller's focus while
// the page still carries it, otherwise the page's primary block, otherwise the
// first one. Resolving against the page on every publish is what turns a focus
// whose block left the page into a fallback rather than a focus on nothing.
func recapResolvedFocus(specs []recapBlockSpec, focused string) string {
	if focused != "" {
		for _, spec := range specs {
			if spec.id == focused {
				return spec.id
			}
		}
	}
	for _, spec := range specs {
		if spec.primary {
			return spec.id
		}
	}
	if len(specs) == 0 {
		return ""
	}
	return specs[0].id
}

// recapBlockRows is the rows of one block of a page, or nil when the page does
// not carry it.
func recapBlockRows(specs []recapBlockSpec, id string) []recapRow {
	for i := range specs {
		if specs[i].id == id {
			return specs[i].rows
		}
	}
	return nil
}

// recapSpansFullWidth reports whether a band carries a block that fills every
// column of its row. Such a band is drawn as one full-width column: the lone
// spanning block is the only one the product builds, and a third layout for a
// single case would be a branch nothing else exercises.
func recapSpansFullWidth(specs []recapBlockSpec) bool {
	for _, spec := range specs {
		if spec.span > 1 {
			return true
		}
	}
	return false
}

// recapBandLayout is one band of a page laid out: the specs that sit in it, the
// columns they are drawn in, and each column's cells. It is the one answer about
// a band — the focus order and the placing pass both read it — so the two cannot
// disagree about which column a block is in or how wide it was given.
type recapBandLayout struct {
	specs   []recapBlockSpec
	columns [][]int
	widths  []int
	xs      []int
}

// recapBandLayouts groups a page's specs by the band each one names and lays
// each band out at its own ratio. A spec naming a band the page does not
// declare is clamped to the last one rather than dropped: a page's bands and the
// band its blocks name are written together by the page builders, and a block
// the arithmetic cannot seat is a page that shows less than it built.
func recapBandLayouts(specs []recapBlockSpec, width int, bands []recapBandSpec) []recapBandLayout {
	grouped := make([][]recapBlockSpec, len(bands))
	for _, spec := range specs {
		at := spec.band
		if at < 0 {
			at = 0
		}
		if at >= len(bands) {
			at = len(bands) - 1
		}
		// Write the clamp back: the composer selects a band's drawn blocks by
		// this field, so a clamped copy still naming the missing band would be
		// placed and never drawn.
		spec.band = at
		grouped[at] = append(grouped[at], spec)
	}
	layouts := make([]recapBandLayout, len(bands))
	for i := range grouped {
		columns, widths, xs := recapColumns(grouped[i], width, bands[i].num, bands[i].den)
		layouts[i] = recapBandLayout{specs: grouped[i], columns: columns, widths: widths, xs: xs}
	}
	return layouts
}

// recapColumns groups a band's blocks into the columns they are drawn in and
// returns each column's cells: the columns in reading order, then their widths
// and x offsets. Specs are in stack order, so the blocks inside a column come
// out in that order and the focus order — columns left to right, blocks top to
// bottom — is the flattening of the result. num/den are the band's own ratio:
// the fold and the share are the band's properties, and this function states
// neither.
//
// The wide layout folds at the shared two-column threshold; below it, on a band
// whose blocks span a row, and on a band that populates a single column, the
// band is one full-width column. A band with more columns than the arithmetic
// can open — it is asked for only what the page builders declare — falls back to
// that same single column rather than drawing cells nobody can read.
func recapColumns(specs []recapBlockSpec, width, num, den int) (columns [][]int, widths, xs []int) {
	all := make([]int, len(specs))
	for i := range specs {
		all[i] = i
	}
	if width < twoColumnWidth || recapSpansFullWidth(specs) {
		return [][]int{all}, []int{width}, []int{0}
	}
	keys := make([]int, 0, 2)
	byKey := map[int][]int{}
	for i, spec := range specs {
		if _, seen := byKey[spec.column]; !seen {
			keys = append(keys, spec.column)
		}
		byKey[spec.column] = append(byKey[spec.column], i)
	}
	sort.Ints(keys)
	columns = make([][]int, 0, len(keys))
	for _, key := range keys {
		columns = append(columns, byKey[key])
	}
	if len(columns) == 1 {
		// A band that populates one column — the build page's single block, a
		// page's first band of one — is that column, and the split would leave
		// three fifths of the pane empty.
		return columns, []int{width}, []int{0}
	}
	widths, ok := columnWidthsN(width, columnGap, len(columns), num, den)
	if !ok {
		return [][]int{all}, []int{width}, []int{0}
	}
	xs = make([]int, len(widths))
	for i := 1; i < len(widths); i++ {
		xs[i] = xs[i-1] + widths[i-1] + ansi.StringWidth(columnGap)
	}
	return columns, widths, xs
}

// recapAllocateMin divides a band of rows over elements by weight, each element
// floored at its OWN minimum: the minimums are seated before the shares are
// split, so a minimum is a requirement while a weight is a preference. Every
// share is floored at its element's minimum, the last element takes what the
// others left, and a repair pass raises any element still under its minimum by
// moving a row at a time off the currently largest element that is above its own
// minimum (ties to the earliest) — a donor is only ever an element that can spare
// the row.
//
// The last-taking-the-remainder rule is what makes the call spend the band
// exactly: a weighted share rounded down leaves rows nobody owns, and the last
// element is where they land without a second rounding pass.
//
// mins is one minimum per weight, and the minimums must fit within the band —
// their sum must not exceed it. A caller that violates that gets a short or
// negative last element, the same contract the column level's allocation has
// always carried; the one guard is the page's own gate, not a second clamp here.
func recapAllocateMin(weights, mins []int, band int) []int {
	out := make([]int, len(weights))
	if len(weights) == 0 {
		return out
	}
	total := 0
	for _, weight := range weights {
		total += max(0, weight)
	}
	for i := range out {
		if total <= 0 {
			out[i] = max(mins[i], band/len(weights))
			continue
		}
		out[i] = max(mins[i], band*max(0, weights[i])/total)
	}
	sum := 0
	for i := 0; i < len(out)-1; i++ {
		sum += out[i]
	}
	out[len(out)-1] = band - sum

	for i := range out {
		for out[i] < mins[i] {
			donor := -1
			for j := range out {
				if out[j] <= mins[j] {
					continue
				}
				if donor < 0 || out[j] > out[donor] {
					donor = j
				}
			}
			if donor < 0 {
				break
			}
			out[donor]--
			out[i]++
		}
	}
	return out
}

// recapAllocate is the column level's entry into the rule above: every block's
// floor is recapBlockMinRows, so the minimums it hands the core are that one
// constant at every element. The column level's bytes are therefore identical by
// construction rather than by a second implementation kept in step — the two
// call sites cannot drift from the rule because there is only one rule.
func recapAllocate(weights []int, band int) []int {
	mins := make([]int, len(weights))
	for i := range mins {
		mins[i] = recapBlockMinRows
	}
	return recapAllocateMin(weights, mins, band)
}

// recapPlacePage places a page in a pane: it wraps the head at the pane's width,
// composes the card band, divides the rows left over between the page's bands,
// and lays each band's blocks into its columns, building one viewport per drawn
// block. It is a pure function of its arguments — the page, the pane, the
// profile and the focus — so the same page at the same size places identically
// however it was reached.
//
// The layout ladder, in order: the head and the card band are spent first; each
// band's minimum is its block count at recapBlockMinRows, and those minimums are
// seated BEFORE the weight split — a band short of its minimum is raised a row at
// a time off the largest band that can spare one (ties to the earliest, the same
// repair the allocator runs per column), so a band's weight is a preference and
// its minimum a requirement; the page degrades to single-block mode only when the
// minimums cannot fit together at all — their sum exceeds the leftover — where
// only the focused block is drawn at the pane's full width over the whole
// leftover; otherwise the weight split decides the surplus and each band's blocks
// take their column's rows by weight, band after band, top to bottom. Nothing is
// written to the model: the caller publishes what this returns.
func recapPlacePage(page recapPage, width, height int, profile render.Profile, focused string) recapPlacement {
	if width <= 0 || height <= 0 {
		return recapPlacement{}
	}
	pl := recapPlacement{width: width, height: height}
	for _, row := range page.head {
		for _, line := range render.WrapLine(row.text, width) {
			pl.head = append(pl.head, columnPad(line, width))
		}
	}
	if len(pl.head) > height {
		pl.head = pl.head[:height]
	}
	pl.cards = recapCardLines(page.cards, width, profile)
	if extra := len(pl.head) + len(pl.cards) - height; extra > 0 {
		pl.cards = pl.cards[:max(0, len(pl.cards)-extra)]
	}

	leftover := height - len(pl.head) - len(pl.cards)
	specs := page.blocks
	if leftover <= 0 || len(specs) == 0 {
		return pl
	}
	bands := page.bands
	if len(bands) == 0 {
		bands = []recapBandSpec{{weight: 1, num: 3, den: 5}}
	}
	layouts := recapBandLayouts(specs, width, bands)
	pl.order = make([]string, 0, len(specs))
	for _, layout := range layouts {
		for _, column := range layout.columns {
			for _, i := range column {
				pl.order = append(pl.order, layout.specs[i].id)
			}
		}
	}
	pl.focus = recapResolvedFocus(specs, focused)

	weights := make([]int, len(bands))
	for i := range bands {
		weights[i] = bands[i].weight
	}
	// Each band's minimum is what the layout it actually holds needs: its block
	// count at recapBlockMinRows. Deriving it from the layouts — rather than from
	// the page's block list — is what keeps this gate and the allocation from
	// disagreeing about what a band must have.
	mins := make([]int, len(layouts))
	needed := 0
	for i := range layouts {
		mins[i] = len(layouts[i].specs) * recapBlockMinRows
		needed += mins[i]
	}
	if needed > leftover {
		// Single-block mode: the minimums cannot fit together, so only the focused
		// block is drawn — at the pane's full width and over the whole leftover,
		// because the pane that is short of rows is not short of cells, and a band
		// that cannot seat its blocks must not be handed a zero-height one. There
		// is one run to find the block in, so its spec is copied with band 0 and
		// the placement records that one run. The focus order above stays whole,
		// so the cycle still walks the page.
		//
		// The test is the minimums' sum and not a per-band check, because the two
		// are one condition once the allocation seats the minimums: a band left
		// under its minimum after recapAllocateMin is impossible unless they did
		// not fit at all, which is exactly this test.
		at := 0
		for j := range specs {
			if specs[j].id == pl.focus {
				at = j
				break
			}
		}
		spec := specs[at]
		spec.band = 0
		pl.bands = []int{leftover}
		pl.blocks = []recapPlacedBlock{recapPlaceBlock(spec, 0, 0, width, leftover)}
		return pl
	}
	pl.bands = recapAllocateMin(weights, mins, leftover)

	y := 0
	for i, layout := range layouts {
		for ci, column := range layout.columns {
			weights := make([]int, 0, len(column))
			for _, j := range column {
				weights = append(weights, layout.specs[j].weight)
			}
			heights := recapAllocate(weights, pl.bands[i])
			columnY := y
			for k, j := range column {
				pl.blocks = append(pl.blocks, recapPlaceBlock(layout.specs[j], layout.xs[ci], columnY, layout.widths[ci], heights[k]))
				columnY += heights[k]
			}
		}
		y += pl.bands[i]
	}
	return pl
}

// recapPlaceBlock builds one drawn block: its rows wrapped to the interior the
// border leaves, and its own viewport. Soft wrap is off and the horizontal step
// is the product's pan step, so a line wider than the block pans instead of
// re-wrapping and the offset is a plain line index — which is what lets the
// follow read the row-to-line table with no cell measurement at all.
//
// A block under the minimum height renders unboxed, so its interior is the whole
// block width and its viewport loses the title's one row rather than a border's
// two.
func recapPlaceBlock(spec recapBlockSpec, x, y, w, h int) recapPlacedBlock {
	interior := max(1, w-render.BoxInset)
	rows := max(0, h-2)
	if h < recapBlockMinRows {
		interior = max(1, w)
		rows = max(0, h-1)
	}
	lines, starts := recapBlockContent(spec.rows, interior, spec.pair)
	vp := viewport.New()
	vp.SoftWrap = false
	vp.SetWidth(interior)
	vp.SetHeight(rows)
	vp.SetHorizontalStep(panStep)
	vp.SetContentLines(lines)
	return recapPlacedBlock{spec: spec, x: x, y: y, w: w, h: h, vp: &vp, starts: starts}
}

// recapBlockContent wraps every row of a block to the block's interior width and
// returns the content lines with the line index each row starts at. The table is
// what the cursor's follow reads: with soft wrap off the viewport's offset is a
// line index, so a row's top and bottom are two table lookups and the follow
// never measures a cell. Its inverse is recapRowAtLine, which is the one place a
// line is turned back into a row.
//
// pair declares the block's rows a grid of facts laid two across, and this is
// the one place the decision is made — the one place the interior is known. The
// rows are walked in adjacent pairs; when BOTH texts fit the cells the split
// leaves, the pair spends ONE line, the left cell padded to its width and the
// right cell after the grid gap. A pair that does not fit stays two lines, each
// wrapped to the interior exactly as an unpaired row is, so the degrade is per
// pair and content-driven rather than a mode the block drops into: a long fact
// costs its own pair's line and nothing else. An odd last row stands alone.
//
// The starts table keeps one entry per row whichever form a pair took — a
// paired row and its partner share a start — and stays non-decreasing, because
// the follow and the marker read it and must keep reading it.
func recapBlockContent(rows []recapRow, interior int, pair bool) ([]string, []int) {
	lines := make([]string, 0, len(rows))
	starts := make([]int, 0, len(rows)+1)
	if !pair {
		for _, row := range rows {
			starts = append(starts, len(lines))
			lines = append(lines, render.WrapLine(row.text, interior)...)
		}
		starts = append(starts, len(lines))
		return lines, starts
	}
	left, right, ok := columnWidthsSplit(interior, recapFactGap)
	for i := 0; i < len(rows); i += 2 {
		starts = append(starts, len(lines))
		if i+1 == len(rows) {
			lines = append(lines, render.WrapLine(rows[i].text, interior)...)
			break
		}
		leftText, rightText := rows[i].text, rows[i+1].text
		if ok && ansi.StringWidth(leftText) <= left && ansi.StringWidth(rightText) <= right {
			starts = append(starts, len(lines))
			lines = append(lines, columnPad(leftText, left)+recapFactGap+rightText)
			continue
		}
		lines = append(lines, render.WrapLine(leftText, interior)...)
		starts = append(starts, len(lines))
		lines = append(lines, render.WrapLine(rightText, interior)...)
	}
	starts = append(starts, len(lines))
	return lines, starts
}

// recapRowAtLine is the starts table's inverse: the row of the block's own rows
// that carries content line, or false for a line past the content's end. It is
// the one place a line becomes a row, read by every caller that has to name the
// row a drawn line belongs to — the cursor's follow reads the table forwards,
// the pointer's hit test reads it backwards, and neither derives the mapping
// again.
//
// The table's contract is one entry per row, non-decreasing: a row whose text
// wrapped to nothing (only reachable at a zero-width interior, which the
// placement floors away) contributes a start equal to its successor's and is
// simply not reachable by a line, which is what the strict upper bound says. A
// paired facts row shares its start with its partner the same way, so the shared
// line names the partner and only the partner — the two cells are one drawn line
// and the line belongs to the last row that starts on it.
func recapRowAtLine(starts []int, line int) (int, bool) {
	if line < 0 {
		return 0, false
	}
	for i := 0; i+1 < len(starts); i++ {
		if starts[i] <= line && line < starts[i+1] {
			return i, true
		}
	}
	return 0, false
}

// recapCardLines composes a page's KPI band: the cards across at the band's
// threshold, one card per line below it. An empty band is nil — a page with no
// cards spends no row on one.
//
// The across form draws every card as a bordered block of its own and pads the
// shorter cards' interiors so the band is a rectangle: a card that stopped early
// would let the rule under it sit at a different row than its neighbours'.
func recapCardLines(cards []recapCardSpec, width int, profile render.Profile) []string {
	if len(cards) == 0 {
		return nil
	}
	if width < recapCardBandWidth || len(cards) < 2 {
		lines := make([]string, 0, len(cards))
		for _, card := range cards {
			lines = append(lines, columnPad(recapCardLine(card, profile), width))
		}
		return lines
	}
	cardWidth := (width - (len(cards)-1)*recapCardGap) / len(cards)
	if cardWidth < recapCardMinCells {
		lines := make([]string, 0, len(cards))
		for _, card := range cards {
			lines = append(lines, columnPad(recapCardLine(card, profile), width))
		}
		return lines
	}
	interior := max(1, cardWidth-render.BoxInset)
	contents := make([][]string, len(cards))
	tallest := 0
	for i, card := range cards {
		contents[i] = render.WrapLine(render.Style(card.figure, card.tone, profile.Enabled), interior)
		tallest = max(tallest, len(contents[i]))
	}
	drawn := make([][]string, len(cards))
	for i, card := range cards {
		drawn[i] = render.BoxTitled(recapFitLines(contents[i], tallest, interior), cardWidth,
			render.BoxTitle{Text: card.title}, profile)
	}
	lines := make([]string, 0, tallest+2)
	for line := 0; line < tallest+2; line++ {
		var b strings.Builder
		for i := range drawn {
			if i > 0 {
				b.WriteString(strings.Repeat(" ", recapCardGap))
			}
			b.WriteString(drawn[i][line])
		}
		lines = append(lines, columnPad(b.String(), width))
	}
	return lines
}

// recapCardLine is one card of the stacked band: its label in the chrome accent
// and its figure in the register of its reading, on one line.
func recapCardLine(card recapCardSpec, profile render.Profile) string {
	return render.Style(card.title, toneAccent, profile.Enabled) + "  " +
		render.Style(card.figure, card.tone, profile.Enabled)
}

// recapCompose draws a placed page as the frame's lines: the head, the card
// band, and the block band — each column composed into its own vertical run and
// the runs joined side by side — padded to exactly the page's height and width.
//
// The marker replaces the two rail cells of the line it lands on, exactly as the
// single-viewport path's marker replaces a row's leading cells, so a selected
// row keeps the column it had whether the block is boxed or not. A page with no
// blocks is the state page: the head alone, top-aligned and padded.
func recapCompose(pl recapPlacement, profile render.Profile, marked recapMarkedLine) []string {
	if pl.width <= 0 || pl.height <= 0 {
		return nil
	}
	lines := make([]string, 0, pl.height)
	lines = append(lines, pl.head...)
	lines = append(lines, pl.cards...)
	if band := pl.height - len(lines); band > 0 && len(pl.blocks) > 0 {
		lines = append(lines, recapBlockBand(pl, band, profile, marked)...)
	}
	blank := strings.Repeat(" ", pl.width)
	for len(lines) < pl.height {
		lines = append(lines, blank)
	}
	if len(lines) > pl.height {
		lines = lines[:pl.height]
	}
	for i, line := range lines {
		lines[i] = columnPad(line, pl.width)
	}
	return lines
}

// recapBlockBand draws the block band: each page band taken at exactly the rows
// the placement gave it, its own columns composed into runs of that height and
// the runs joined by the shared gap, the bands stacked in page order. The
// composer derives no height of its own — the rows it draws are the rows
// recapPlacePage allocated — so the join and the placement cannot disagree about
// where a band ends. A band with no block draws the rows it was given as blanks.
func recapBlockBand(pl recapPlacement, band int, profile render.Profile, marked recapMarkedLine) []string {
	gap := strings.Repeat(" ", ansi.StringWidth(columnGap))
	lines := make([]string, 0, band)
	for i, height := range pl.bands {
		if len(lines) >= band {
			break
		}
		var runs [][]string
		for _, column := range recapPlacedColumns(recapBandBlocks(pl.blocks, i)) {
			runs = append(runs, recapColumnRun(column, height, profile, marked, pl.focus))
		}
		for line := 0; line < height && len(lines) < band; line++ {
			var b strings.Builder
			for j, run := range runs {
				if j > 0 {
					b.WriteString(gap)
				}
				b.WriteString(run[line])
			}
			lines = append(lines, b.String())
		}
	}
	for len(lines) < band {
		lines = append(lines, strings.Repeat(" ", pl.width))
	}
	return lines
}

// recapBandBlocks selects one band's drawn blocks in placement order: the
// blocks whose spec names that band. A block the placement did not draw is not
// here, and a band with no block draws its rows as blanks.
func recapBandBlocks(blocks []recapPlacedBlock, band int) []recapPlacedBlock {
	var out []recapPlacedBlock
	for _, block := range blocks {
		if block.spec.band == band {
			out = append(out, block)
		}
	}
	return out
}

// recapPlacedColumns groups the drawn blocks by the x they start at: the
// columns in reading order, each holding its blocks top to bottom. Grouping by
// the placed cell rather than by the spec's column number is deliberate — what
// the composer joins is what the placement drew, and the two cannot disagree
// about which blocks share a row.
func recapPlacedColumns(blocks []recapPlacedBlock) [][]recapPlacedBlock {
	keys := make([]int, 0, 2)
	byKey := map[int][]recapPlacedBlock{}
	for _, block := range blocks {
		if _, seen := byKey[block.x]; !seen {
			keys = append(keys, block.x)
		}
		byKey[block.x] = append(byKey[block.x], block)
	}
	sort.Ints(keys)
	columns := make([][]recapPlacedBlock, 0, len(keys))
	for _, key := range keys {
		columns = append(columns, byKey[key])
	}
	return columns
}

// recapColumnRun draws one column's blocks into a run of exactly band lines:
// each block at its own offset, and the space a column's blocks do not spend
// filled with blanks so the neighbouring column's lines keep their rows.
func recapColumnRun(column []recapPlacedBlock, band int, profile render.Profile, marked recapMarkedLine, focus string) []string {
	run := make([]string, 0, band)
	for _, block := range column {
		run = append(run, recapBlockLines(block, profile, block.spec.id == focus, marked)...)
	}
	for len(run) < band {
		run = append(run, strings.Repeat(" ", column[0].w))
	}
	if len(run) > band {
		run = run[:band]
	}
	return run
}

// recapBlockLines draws one block: the cursor marker's line when the marker
// lives here, the wrapped content behind the rail, the title in the top rule.
//
// The marker is applied after the border is drawn, replacing the rail cells of
// the line the cursor's row starts at — or nothing at all when that line is
// outside the block's window, because a marker for a row the reader cannot see
// would be a signal about nothing.
//
// The mark is local to the block's own lines, wherever the composer places the
// block: recapColumnRun concatenates each block's own lines and the runs are
// joined only afterwards, so the rail cells rewritten here belong to this block
// and to no other. A block in a later column therefore draws the marker for its
// own cursor — the phase page's right-hand wave block carries selectable rows
// and takes the keyboard like every other block, and its selection must be as
// visible as the one it would draw in the first column.
func recapBlockLines(block recapPlacedBlock, profile render.Profile, focused bool, marked recapMarkedLine) []string {
	content := recapViewportLines(block.vp)
	if block.h < recapBlockMinRows {
		lines := []string{recapBlockTitle(block, profile, focused)}
		return append(lines, recapFitLines(content, max(0, block.h-1), block.w)...)
	}
	lines := render.BoxTitled(
		recapFitLines(content, max(0, block.h-2), max(1, block.w-render.BoxInset)),
		block.w, render.BoxTitle{Text: block.spec.title, Focused: focused}, profile)
	if marked.block != block.spec.id {
		return lines
	}
	if at := 1 + marked.line - block.vp.YOffset(); at >= 1 && at < len(lines)-1 {
		lines[at] = recapReplaceRail(lines[at], profile)
	}
	return lines
}

// recapBlockContentLine maps a block-local drawn row to the content line it
// draws, or false for every local row that draws chrome rather than content:
// a boxed block's top rule and bottom rule, an unboxed block's title row, and
// every row past the window the block was given.
//
// It is the draw's own arithmetic, and it is stated once for exactly that
// reason: recapBlockLines below is the one function that knows the two shapes a
// block is drawn in, so the one function that has to map a drawn row back to a
// line reads it here rather than restating the shapes beside it. The mapping is
// the same in both shapes — the visible window's local row n-1 is the content
// line the viewport's offset was moved to — which is why the box's inset cancels
// out and no cell measurement is involved.
func recapBlockContentLine(block recapPlacedBlock, local int) (int, bool) {
	if block.vp == nil || local < 1 || local > block.vp.Height() {
		return 0, false
	}
	return block.vp.YOffset() + local - 1, true
}

// recapBlockTitle is an unboxed block's title line: the accent text, behind the
// focus marker when the block has the keyboard, padded to the block's width so
// the row keeps the frame's grid.
func recapBlockTitle(block recapPlacedBlock, profile render.Profile, focused bool) string {
	text := block.spec.title
	if focused && text != "" {
		text = render.BoxFocusMarker + " " + text
	}
	return columnPad(render.Style(text, toneAccent, profile.Enabled), block.w)
}

// recapReplaceRail swaps a drawn line's leading rail cells for the cursor's
// marker. Both are two cells — the rail's bar and its padding, the marker and
// its padding — so the replacement never moves the body text: a selected row
// keeps the column it had. A line that does not open with the rail is returned
// untouched.
func recapReplaceRail(line string, profile render.Profile) string {
	rail := render.BoxRailPrefix(profile)
	if !strings.HasPrefix(line, rail) {
		return line
	}
	return render.Style(gutterMarker, render.SGRBoldYellow, profile.Enabled) + " " + line[len(rail):]
}

// recapViewportLines is a viewport's visible window as lines: exactly its height
// of lines, each padded to its width by the component. An unsized viewport
// renders nothing, which the callers turn into blanks rather than into a short
// frame.
func recapViewportLines(vp *viewport.Model) []string {
	if vp == nil {
		return nil
	}
	view := vp.View()
	if view == "" {
		return nil
	}
	return strings.Split(view, "\n")
}

// recapFitLines returns exactly n lines: the lines it was given padded with
// blanks, or clipped when there are more of them. Every line is padded to width,
// so a caller can join lines from different blocks without measuring them.
func recapFitLines(lines []string, n, width int) []string {
	out := make([]string, 0, max(0, n))
	for i := 0; i < n; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		out = append(out, columnPad(line, width))
	}
	return out
}
