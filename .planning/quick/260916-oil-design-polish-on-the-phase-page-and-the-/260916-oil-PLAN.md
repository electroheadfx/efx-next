---
phase: quick-260916-oil
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/tui/columns.go
  - internal/tui/columns_test.go
  - internal/tui/recap_layout.go
  - internal/tui/recap.go
  - internal/tui/recap_test.go
  - internal/tui/mouse_test.go
  - internal/tui/testdata/golden-recap-plan-80x24.golden
  - internal/tui/testdata/golden-recap-phase-80x24.golden
  - internal/tui/testdata/golden-recap-kpi-phase-45x24.golden
autonomous: true
requirements: [RECAP-02]
estimate:
  tokens: 60000
  raw_tokens: 60000
  tasks: 3
  confidence: low
must_haves:
  truths:
    - "The waves page's two wave boxes split the pane evenly: at 80 cells each is 39 cells beside the 2-cell gap, and below the shared 60-cell fold the page still stacks its blocks in one full-width column."
    - "The plan page's first row is the Execution box beside one Status box that carries status, wave and autonomy together; Execution takes three quarters of the row and keeps exactly two facts — `Depends on:` and `status:` — which share one drawn line at 80 cells and draw one per line where the cells cannot seat them (at 61 cells the 3/4 band leaves the left cell 23 wide against the 24-cell fact)."
    - "The word `autonomous` appears nowhere on the plan page: the autonomy fact is stated once, in the Status box, as the human label."
    - "The plan page's second row is Must haves beside Summary, each half the pane; neither box repeats its own title as a raw key (no `must_haves:` line, no bare `summary:` container line) and the must-have lists render under human sub-headings with an empty list still reading its explicit `none`."
    - "Statuses are tone-coded consistently with the recap root and the coverage map: complete green, planned/partial amber, blocked/error red, labels and counts dim, and every raw YAML key that surfaces is rendered as a human label on all three recap surfaces."
    - "A plan row carries a single-width status glyph beside its tone-coded status word and a wave header colours its name while its count stays gray — while the plain text of both rows stays byte-identical."
    - "Every frame still fits its pane at 80x24, at 61 cells, and below the 45-cell fold, and the app stays read-only: no page writes, no new dependency, no change to the `internal/render` mirror's output."
  artifacts:
    - "internal/tui/columns.go — the ratio split every band's columns are cut with, one implementation"
    - "internal/tui/columns_test.go — the pinned ratios (3/5 unchanged, 1/2, 3/4) and the fold"
    - "internal/tui/recap_layout.go — the band dimension (recapBandSpec, recapBlockSpec.band, recapPlacement.bands), the `recapBlockStatus` id in the block-id const block, and the band-aware placement and composer"
    - "internal/tui/recap.go — the phase page's 1/2 band, the plan page's two bands and four blocks, the two-fact Execution and three-fact Status builders, the humanized labels and the toned tone/glyph rows"
    - "internal/tui/recap_test.go, internal/tui/mouse_test.go — the re-aimed legs and the re-aimed chrome-band click"
    - "internal/tui/testdata/golden-recap-plan-80x24.golden, golden-recap-phase-80x24.golden, golden-recap-kpi-phase-45x24.golden — regenerated, with their digest entries re-recorded in the task that moves their bytes"
  key_links:
    - "recapBandSpec.num/den -> recapColumns -> columnWidthsRatio -> each block's width and x: one ratio, read by the placement, and the composer joins with the same gap — columns.go's header forbids a second computation, and a copy under the composer is exactly that drift"
    - "recapPlacement.bands -> recapBlockBand: the composer draws each band at exactly the rows the placement allocated, so a band's blocks can never be joined at a height the placement did not give them"
    - "recapPlanStatusTone -> the status word's tone and the plan row's glyph: one selector, two readings, so the glyph and its colour cannot disagree"
    - "the three golden files <- the digest tables: each moved frame is pinned at its new bytes with a one-line reason in every table that carries it, and the log-side canaries never move"
    - "the Status box's rows <- recapPlanStatusFigure / recapOptionalInt / recapPlanAutonomyFigure, the figures the removed cards published: the merge keeps every reading the band carried"
---

<objective>
Design polish round 3 for the recap's two derived pages (rounds 1 and 2 were quicks 260916-bej and 260916-il5). Both pages are re-cut from the main recap page's column grammar, and the three surfaces get one colour and label system. Four changes, each accepted at the phase-05 UAT and routed here as a quick:

1. **The waves page's two wave boxes split evenly (1/2 — 1/2).** Today they take 3/5 and 2/5 through the same helper the recap root uses; the root's 3/5 is its own published budget (its pinned digests), so the ratio becomes a per-page (band) property rather than a constant.
2. **The plan page's first row becomes [Execution 3/4 | Status 1/4].** The Execution box moves up beside one merged box carrying status, wave and autonomy; Execution drops `wave:` and `autonomous:` and keeps exactly two facts (`Depends on:` and `status:`), and the word `autonomous` leaves the page.
3. **The plan page's second row becomes [Must haves 1/2 | Summary 1/2]**, with the raw `must_haves:` line gone and the four lists under human sub-headings.
4. **Colour and glyphs.** Statuses tone-coded on the coverage map, labels dim, wave names accented with gray counts, plan rows carrying a single-width status glyph, and every raw YAML key that surfaces rendered as a human label.

Purpose: the round's target is "a graphic ui, lisible and not white text overall" — hierarchy from colour and geometry, not more content. The pages must read as one product on all three surfaces.

Output: the band-aware column arithmetic with the waves page at 1/2; the plan page re-cut into two bands and four blocks with the Status box merged; the label/tone/glyph system applied on both pages; the three moved goldens regenerated with every digest table re-recorded; `internal/render` and the text mode byte-stable; every gate green.
</objective>

<execution_context>
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/workflows/execute-plan.md
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/STATE.md
@.claude/CLAUDE.md
@.planning/quick/260916-oil-design-polish-on-the-phase-page-and-the-/260916-oil-CONTEXT.md
@.planning/quick/260916-oil-design-polish-on-the-phase-page-and-the-/260916-oil-RESEARCH.md
@internal/tui/columns.go
@internal/tui/recap_layout.go
@internal/tui/recap.go

Read these regions rather than whole files; the anchors below were measured against the live tree at HEAD e7f8a3c.

The column arithmetic (task 1):
- `internal/tui/columns.go:19-33` — `columnWidths` (the fold at `twoColumnWidth` then the 3/5 split), `:36-62` — `columnWidthsSplit` (the same split without the fold; `recapBlockContent`'s pair grid is its one production caller, :51-62), `:64-107` — `columnWidthsN` (n==1 whole; n==2 -> `columnWidths`; n>=3 equal split), `:3-11` — the file header: the arithmetic is read by the placement and the composer "and by nothing else", and a second computation of either is the drift the helpers exist to prevent.
- `internal/tui/columns_test.go:13-38` — `TestColumnWidths`: the sum rule, "left is the wider one", the 80-cell 46/32 pin (:29-31), and the below-threshold stack (:32-37).

The layout (task 1):
- `internal/tui/recap_layout.go:240-250` — `recapBlockSpec{id,title,rows,weight,column,stack,span,primary,pair}`; `:255-259` — `recapCardSpec{title,figure,tone}`; `:264-268` — `recapPage{head,cards,blocks}`; `:285-291` — `recapPlacedBlock{spec,x,y,w,h,vp,starts}`; `:297-305` — `recapPlacement{head,cards,blocks,order,focus,width,height}`.
- `:373-408` — `recapColumns(specs, width)`: the fold at `:378` (`width < twoColumnWidth` OR a spanning block -> one full-width column), the single-column shortcut at `:394`, `columnWidthsN` at `:399`, the x offsets at `:403-406`.
- `:418-459` — `recapAllocate(weights, band)`: floored shares, the last block taking the remainder, the repair pass to the `recapBlockMinRows` floor.
- `:472-534` — `recapPlacePage(page, width, height, profile, focused)`: head wrap, card band (`:485-488`), `band := height - len(head) - len(cards)` at `:490`, the whole-page early return at `:492`, single-block mode at `:504-519` (`band < len(specs)*recapBlockMinRows`), the placement loop at `:521-532`.
- `:545-560` — `recapPlaceBlock`; `:581-611` — `recapBlockContent` with the pair grid's `columnWidthsSplit` at `:592`; `:706-727` — `recapCompose` (head, cards, then the block band at the leftover); `:731-750` — `recapBlockBand` (columns by x, runs of exactly `band`); `:757-772` — `recapPlacedColumns`; `:777-789` — `recapColumnRun`.
- `recapPlacePage` has exactly one caller: `internal/tui/recap.go:789` (`recapPublish`). `recapColumns` is called only from `recapPlacePage`.

The two pages (tasks 1-3):
- `internal/tui/recap.go:1454-1523` — `recapPhaseBody`: the three cards (:1458-1474), the planless and lone-wave blocks (span 2), and the two wave blocks at `:1501-1521` (`half := (len(groups)+1)/2`, `column: 0/1`, `weight: 1`, ids `recapBlockWavesLeft`/`recapBlockWavesRight`).
- `internal/tui/recap.go:1534-1550` — the plan band's card labels (`recapCardStatus`/`Wave`/`Autonomy`, :1538-1541) and the three block titles (:1547-1549).
- `internal/tui/recap.go:1562-1576` — `recapWaveRows`; `:1602-1612` — `recapWaveHeader` (`indent + fold + " " + recapWaveLabel`); `:1663-1672` — `recapWaveLabel` (`"Wave %d · %d %s"` / `"Wave not declared · %d %s"`); `:1677-1683` — `recapPlanRow` (`indent2 + ID + "  " + status`, and nothing when the status is empty).
- `internal/tui/recap.go:1699-1748` — `recapPlanPage`: three cards (:1702-1718) and three blocks — Execution (`weight: 2, column: 0, stack: 0, primary, pair`, :1720-1729), Must haves (`weight: 3, column: 0, stack: 1`), Summary (`weight: 1, column: 1, stack: 2`).
- `internal/tui/recap.go:1789-1800` — `recapPlanExecution` (four facts: status, wave, depends_on, autonomous); `:1807-1812` — `recapDependencies`; `:1838-1845` — `recapMustHaves` (the `must_haves:` line then four `recapEntries`); `:1890-1909` — `recapSummaryBlock` (the coverage line, then `summary: none` / the bare `summary:` container line and its `recapIndent2` children); `:1950-1960` — `recapEntries` (the explicit-`none` carrier — its empty branch STAYS).
- The tone vocabulary: `internal/tui/recap_layout.go:72-85` (`toneNeutral`/`toneAccent`/`toneOK`/`toneWarn`/`toneBad`/`toneDim`); the selectors `recapPlanStatusTone` (:174-187: ""->dim, complete->OK, planned->WARN, else->BAD), `recapPlanWaveTone` (:190-198), `recapPlanAutonomyTone` (:215-224), `recapPlanStatusFigure` (:162-172), `recapPlanAutonomyFigure` (:201-212: nil->`not declared`, true->`auto`, false->`human`), `recapCoverageTone`.
- The pattern to match for labels: `internal/tui/recap.go:1362-1374` (`recapStatusRow`: the label token in `toneDim`, the value in the reading's tone) and `:1394-1399` (`recapCoverageRow`) — "colorized consistently with the root" means exactly these two rows' shape.
- The steps that must NOT change: `internal/render` (the text mirror — `test/live_tree_test.go` pins its bytes) and the raw goldens' monochrome property (`render.Style(s, sgr, false)` is the identity, and every test model is built with `render.Profile{}`; `internal/tui/golden_test.go:442`'s `TestGoldenColourOverlay` proves stripping SGR returns the golden).

The arithmetic this plan lands (band = placement height 22 - head 2 - cards 0 = 20 at 80x24):
- free = 80 - 2 (`columnGap`) = 78; 3/5 (root, unchanged) = 46/32; 1/2 = 39/39 (xs 0/41); 3/4 = 58/20 (xs 0/60).
- Plan page bands: `{weight: 2, num: 3, den: 4}` then `{weight: 3, num: 1, den: 2}` -> `recapAllocate([2,3], 20)` = 8/12. Above the fold each band's column holds exactly one block, so the per-column allocation hands every block its band's whole height — Execution 8 / Status 8, Must haves 12 / Summary 12. A band's weights bite only where one column holds more than one block, which is the folded case below.
- Execution interior 54 -> the pair split 31/22: `Depends on: 01-01, 01-02` (24) seats left, `status: planned` (15) seats right, right fact at cell 32.
- The degrade tier is 61 cells: 3/4 of 59 = 44, interior 40, split 23/16 -> the 24-cell dependency fact cannot seat (24 > 23) and the pair draws one per line. At 64 cells the split is 24/17 and the same fact seats exactly at the cell's width (the `<=` test's boundary): one drawn line.
- Status interior 16: `status: planned` (15) seats; the absent spellings (`wave: not declared`, `autonomy: not declared`) wrap, which is the block's own honest wrap.
- Below `twoColumnWidth` (60) every band folds to one full-width column, so the 45-cell plan page stacks a band's blocks in that one column and the band's weights split its rows: band 0, Execution 3 + Status 5; band 1, Must haves 8 + Summary 4. `placedColumnCount` is 1.

The tests and digests (all three tasks):
- `internal/tui/recap_test.go:5099-5177` — the phase body's grouping leg (two blocks, row ids, headers `"Wave 1 · 2 plans"`, titles `Waves 1–2`/`Waves 3–?`); `:5556-5609` — "every block of the fixture plan is on the page" (raw keys list, then the three `pageCard` reads); `:5611-5642` — "the whole page is reachable in the pane" (blocks to their bottom, then frame wants); `:5644-5685` — the frozen 80x24 plan frame; `:5687-5722` — the pair two-across leg (interior 42, split 24/17, right fact at cell 25 today); `:5724-5753` — the 64-cell degrade leg; `:5755-5782` — the summary leg; `:5784-5847` — the blocked-summary leg; `:5849-5902` — the absent wave/autonomy leg (four drawn lines today) and the no-defaults negatives; `:5904-5942` — the hostile-frontmatter leg (reads `recapBlockExecution`'s content); `:6102-6153` — the 45-cell wrap leg (`placedColumnCount == 1`, the tails read from `recapBlockExecution`/`recapBlockMustHaves`); `:6713-6748` — `followFixture` (nine phases, the ninth carrying eight plans) and `:6804-6865` — `TestRecapCursorFollow`'s walk at a ten-row tier, where the plan page is in single-block mode and the plan level is scrolled by hand (it has no cursor row of its own), so the walk's non-vacuity rests on the must-haves block's content overflowing the four-row window its tier gives it.
- `internal/tui/mouse_test.go:237-256` — "the page's own bands move nothing" requires `len(m.recap.placement.cards) != 0` on the plan page and clicks the card band; with the plan page's cards gone the leg fatals.
- Helpers: `rowTexts` (:4750 — raw row text, no SGR strip; every model is monochrome so text assertions survive colour), `strippedRowTexts` (:4826), `pageCard` (:4838), `placedColumnCount` (:1168), `placedBlock`, `drawnBlockLines`, `drawnCellColumn`, `assertRows` (:5027), `enterFixturePlan` (:5400), `planPageFixture` (:5416), `planAbsentFixture` (:5465), `planPageModel` (:5480), `assertRecapFits`, `assertFrameFits`, `cellOf`.
- The goldens' writers: `golden-recap-phase-80x24` inside `TestRecapPhaseBody` (recap_test.go:5323), `golden-recap-plan-80x24` inside `TestRecapPlanPage` (:5649), `golden-recap-kpi-phase-45x24` inside `TestRecapKPIRules` (:3219).
- The three digest tables (there is no fourth): `recap_test.go:1648-1680` (`TestJoinedFrameIntegrity`: empty, phase-80, plan-80, buildoutput-80, measured-45, kpi-phase-45), `:1764-1786` (`TestRecapFoldBoundary`: measured-45, kpi-phase-45, `compact-30x10`), `:3267-3285` (`TestRecapKPIRules`: eight log frames, empty-80, plan-80). `golden-recap-plan-80x24` appears in tables 1 and 3, `golden-recap-phase-80x24` in table 1, `golden-recap-kpi-phase-45x24` in tables 1 and 2. Every re-record lands in EVERY table that carries the digest, in the task that moves the bytes, with a one-line reason beside it (the tables' house style: the prior reason is kept as history, the new one is added). No log-side entry ever moves — a moved canary is a leak to find, never a value to re-record.
- Golden writes go through the package's `-update` run; the scope of an update run is the tests it selects, so each regeneration selects exactly the test that writes the frame and then audits `git diff --name-only -- internal/tui/testdata/`.

Out of scope by resolution (do not "fix" while here): the recap root's 3/5 budget (its 46/32 pin and its digests stay), `internal/render`'s builders, `recapEntries`' explicit-`none` branch, and the text mode.
</context>

<tasks>

<task type="tracer">
  <name>Task 1: The ratio-aware, band-aware column arithmetic, end to end on the waves page — its two boxes split 1/2</name>
  <files>internal/tui/columns.go, internal/tui/columns_test.go, internal/tui/recap_layout.go, internal/tui/recap.go, internal/tui/recap_test.go</files>
  <action>
Wire ONE path through every layer this quick touches and prove it end to end: the split ratio becomes a parameter (columns.go), a page's block band becomes a list of rows with their own ratio and height (recap_layout.go), the phase page declares the 1/2 band (recap.go), and the waves page's two boxes are visibly 39/39 where they were 46/32. Every other page must come out byte-identical, which the no-golden gate below asserts.

(1) `internal/tui/columns.go` — the ratio is the parameter; the arithmetic stays stated once:
   - add `columnWidthsRatio(body int, gap string, num, den int) (left, right int, ok bool)`: the same guards as today's `columnWidthsSplit` (`gapCells <= 0 || body <= gapCells` -> false; a cell with no cells -> false), then `left = (body - gapCells) * num / den` (integer floor, the existing 3/5 style) and `right = body - gapCells - left`.
   - `columnWidthsSplit(body, gap)` becomes `columnWidthsRatio(body, gap, 3, 5)` — its comment keeps saying why the pair grid needs a split below the page's fold, and gains that 3/5 is the pair grid's ratio.
   - `columnWidths(body, gap)` keeps its fold and becomes the fold check plus `columnWidthsRatio(body, gap, 3, 5)`: the 46/32 pin and the root's budget are its callers' contract.
   - `columnWidthsN(body, gap string, n, num, den int) ([]int, bool)`: n==1 whole and n>=3 equal-split are unchanged; the n==2 arm calls `columnWidthsRatio(body, gap, num, den)` instead of `columnWidths`. Note in its comment that the fold is NOT this helper's job — `recapColumns` folds the page first (`recap_layout.go:378`) and this arm is reached only above it, so a page-level fold check here would be a second copy of a decision already made.
   - Rewrite the file header's "the placement and the composer, and by nothing else" sentence to include the ratio: one ratio per band, read by the placement, and the composer joining with the same gap.
(2) `internal/tui/columns_test.go` — extend `TestColumnWidths` (do not delete its pins): a table of `(body, num, den) -> left, right` legs asserting `left + gap + right == body` at several tiers and ratios, including 80 cells at 1/2 = 39/39 and 3/4 = 58/20, and that the left cell is the floored share (`(body-gap)*num/den`); `columnWidthsN(80, columnGap, 2, 3, 5) == [46, 32]` and `columnWidthsN(80, columnGap, 2, 1, 2) == [39, 39]`; degenerate ratios (`num <= 0` or `den <= 0` given a body of no free cells, `body <= gap`) return ok=false rather than a negative or empty cell. The 80-cell 46/32 pin and the below-60 stack legs stay as they are.
(3) `internal/tui/recap_layout.go` — the band dimension, nothing more:
   - add `recapBandSpec{weight, num, den int}` (one row of a page's block band: its share of the leftover rows and the ratio its columns split at) and the edit to `recapPage`: `bands []recapBandSpec`. `nil` means ONE band — this file's own default, `{weight: 1, num: 3, den: 5}` — so every page that declares none keeps today's bytes. `recapBlockSpec` gains `band int` (which of the page's bands the block sits in; zero value = the first, so single-band pages need no field set). `recapPlacement` gains `bands []int` (the rows each page band was given; nil when the page drew no blocks).
   - `recapColumns(specs []recapBlockSpec, width, num, den int)`: unchanged apart from the ratio reaching `columnWidthsN`; the fold at the top and the single-column shortcut stay, and its comment gains that the fold and the ratio are the band's own, so a band below the threshold stacks its blocks full-width while its neighbours keep their columns.
   - `recapPlacePage`: after the head and cards are spent, allocate the leftover over the page's bands with the existing `recapAllocate` (band weights; the last band takes the remainder), record the heights in `pl.bands`, place one band at a time with a running y offset, and per band group that band's specs by `column` and lay them out with that band's ratio and its own `recapAllocate(weights, bandHeight)` heights. `pl.order` stays the focus order — columns left to right, blocks top to bottom, band after band. Single-block mode is unchanged in form and now triggers per band: the page degrades when ANY band is shorter than its own block count times `recapBlockMinRows` (a band that cannot hold its blocks at the minimum must not be handed a zero-height block; today's whole-page test `band < len(specs)*recapBlockMinRows` cannot see a band). In that mode the focused block is drawn at full width over the whole leftover band, `pl.bands` records that one run, and the block is placed with a copy of its spec whose `band` is 0 so the composer finds it.
   - `recapBlockBand`: iterate `pl.bands`, and for each band take that band's drawn blocks (a small helper beside `recapPlacedColumns`, selecting by `block.spec.band`), group them by x, compose each column's run at THAT band's height, and join with the same gap; a placement whose bands are nil (a page that drew no blocks) draws nothing, as today. The band total must spend the leftover exactly — the composer draws the rows the placement allocated and derives no height of its own.
   - Rewrite the doc comments that the band dimension changes: `recapPlacePage`'s layout ladder (the degrade is per band now), `recapBlockBand`'s, `recapColumns`'s, and `recapBlockSpec`'s `column`/`stack` sentence so it says the block's place is band + column + stack.
(4) `internal/tui/recap.go` — the phase page declares its ratio: the two-block path of `recapPhaseBody` (:1503-1521) sets `page.bands = []recapBandSpec{{weight: 1, num: 1, den: 2}}` and nothing else changes (both blocks keep `weight: 1`, `column: 0/1`). The planless, lone-wave and span paths set no bands, which is what keeps them on the default 3/5 arithmetic of one band.
(5) `internal/tui/recap_test.go` — the end-to-end pin in the grouping leg (:5099-5177): after the existing block/row/title assertions, place the page (`recapPlacePage(page, 80, 24, render.Profile{}, "")`) and assert the two wave blocks are 39 and 39 cells at x 0 and 41 — the ratio read off the placement, not restated in the test. Add the fold leg beside it: the same page at 45 cells places one full-width column with the two blocks stacked (`placedColumnCount` 1, each block's width 45). Do not touch the leg's header/title assertions; the wave label's bytes do not move in this task.
  </action>
  <verify>
    <automated>go build ./...</automated>
    <automated>go test ./internal/tui/ -count=1</automated>
    <automated>go test ./test/ -count=1</automated>
    <automated>test -z "$(git diff --name-only -- internal/tui/testdata/)"</automated>
    <automated>test -z "$(git diff --name-only -- internal/render/)"</automated>
    <automated>grep -q 'columnWidthsRatio' internal/tui/columns.go && grep -q 'columnWidthsRatio' internal/tui/recap_test.go</automated>
    <automated>grep -q 'recapBandSpec' internal/tui/recap_layout.go && grep -q 'recapBandSpec' internal/tui/recap.go</automated>
    <automated>test -z "$(gofmt -l internal/tui/columns.go internal/tui/columns_test.go internal/tui/recap_layout.go internal/tui/recap.go internal/tui/recap_test.go)"</automated>
  </verify>
  <done>A page's block band is a list of rows, each with its own allocation weight and its own column ratio, and the placement and the composer both read that list rather than a constant; the wave page's two boxes split 39/39 beside the 2-cell gap at 80 cells and stack full-width below 60, both asserted off the placement; every single-band page — the root, the empty, the build, the 45-cell and 30x10 tiers — is byte-identical (no golden and no digest moved, `internal/render` untouched); the ratio arithmetic has one implementation and its guards are pinned by `TestColumnWidths`' new legs; build, both test packages and gofmt are green.</done>
</task>

<task type="auto" tdd="false">
  <name>Task 2: The plan page re-cut — Execution beside a merged Status box on the first row, Must haves beside Summary on the second</name>
  <files>internal/tui/recap.go, internal/tui/recap_layout.go, internal/tui/recap_test.go, internal/tui/mouse_test.go, internal/tui/testdata/golden-recap-plan-80x24.golden</files>
  <action>
(1) `internal/tui/recap.go` — `recapPlanPage` (:1699-1748) becomes two bands and four blocks, and its three cards go:
   - delete the card slice (:1702-1718) and the three card-label constants `recapCardStatus`/`recapCardWave`/`recapCardAutonomy` (:1537-1541); add one block-title constant `recapStatusHeading = "Status"` beside the other three headings (:1546-1550).
   - `bands: []recapBandSpec{{weight: 2, num: 3, den: 4}, {weight: 3, num: 1, den: 2}}` — the first row takes 8 of the 20 rows and a 3/4 split, the second takes 12 and a 1/2 split.
   - band 0: Execution (`band: 0, column: 0, weight: 1, primary: true, pair: true`, title `recapExecutionHeading`) and the new Status block (`id: recapBlockStatus, band: 0, column: 1, weight: 2`, title `recapStatusHeading`, rows from the new builder below). Add `recapBlockStatus = "status"` to the block-id const block (recap_layout.go:43-66) beside `recapBlockExecution`/`recapBlockMustHaves`/`recapBlockSummary`, and re-aim that block's `// The plan page's three blocks` comment (:55-58) to the four blocks the page now draws — an id is the key of a block's stored place and the name the focus cycle walks, so a block left without one would key both on the empty string.
   - band 1: Must haves (`band: 1, column: 0, weight: 2`) and Summary (`band: 1, column: 1, weight: 1`).
   - `recapPlanPage`'s doc comment is rewritten: the page is two bands — the first the Execution facts beside one box carrying the three figures the old band showed as cards, the second the must-haves beside the paired summary — and the block's own rules are the separation, not blank lines.
(2) `internal/tui/recap.go` — the two fact builders:
   - `recapPlanExecution(plan)` (:1789-1800) returns exactly TWO rows, wide fact first so the pair grid seats it on the left cell: `"Depends on: " + recapDependencies(plan.DependsOn)` then `"status: " + recapPlanStatusFigure(plan)`. The status spelling comes from `recapPlanStatusFigure` (the selector the card used) — never a second `recapAbsent` branch here. Its doc comment is rewritten: two facts, the label `Depends on:` because a raw `depends_on:` is a key and not a label, whether a pair shares a line is `recapBlockContent`'s decision made where the interior is known, and the absent-value rule (T-04-07) is restated for the two rows that remain.
   - new `recapPlanStatusBlock(plan) []string`: three rows, `"status: " + recapPlanStatusFigure(plan)`, `"wave: " + recapOptionalInt(plan.Wave)`, `"autonomy: " + recapPlanAutonomyFigure(plan.Autonomous)`. The spellings are the figures the removed cards published (`2`, `human`, `not declared`), the label for the autonomy fact is the human word `autonomy:` and the string `autonomous` must appear nowhere on this page. Its doc comment says what the merge is: the three readings the plan band carried as cards, stated as facts beside the Execution box that used to duplicate two of them.
   - sweep the comments that still describe the old shape: `recap_layout.go:158-172` and `:197-212`'s `recapPlanStatusFigure`/`recapPlanAutonomyFigure` docs call themselves "the plan page's Status card figure"/"the Autonomy card's figure" — re-aim both to the Status box's rows; and `recapFactGap`'s comment (`:102-109`), whose "its interior is 42 cells at the 80-cell layout" rationale was measured on the four-fact box, re-derives its numbers for the two-fact one (interior 54 at 80 cells) while keeping its reason for the one-cell gap.
(3) `internal/tui/recap_test.go` — re-aim the plan page's legs to the new geometry. Every model here is built with `render.Profile{}`, so text assertions are unaffected by colour; what moves is layout and words:
   - "every block of the fixture plan is on the page" (:5556-5609): the three `pageCard` reads become reads of the Status block's own content (figures unchanged: the model's derived status, `2`, `human`); keep the raw-key list otherwise (the must-haves labels move in the next task, not this one).
   - "the frozen 80x24 plan frame" (:5644-5685): the wants `Status`, `Execution`, `Must haves`, `Summary` stay; `Wave` and `Autonomy` (the card titles) become `wave: 2` and `autonomy: human`; `depends_on: 01-01, 01-02` becomes `Depends on: 01-01, 01-02`; `status: ` stays. The page's drawn blocks now start at THREE distinct cells — 0 and 60 in the 3/4 band, 0 and 41 in the 1/2 band — so `placedColumnCount` is 3, not a single band's 2: assert 3 and put the origins in the comment, whose one-line reason is that a page whose bands split at different ratios has more origins than either band alone.
   - the pair leg (:5687-5722): re-derive the arithmetic in the comment and the assertions — the Execution interior is 54 now, the split spends 31 and 22, the right fact (the status) starts at cell 32, the 24-cell dependency fact seats in the 31-cell left cell, and the block draws ONE content line carrying `Depends on: 01-01, 01-02` beside `status: planned`.
   - the degrade leg (:5724-5753): retarget it to 61 cells (`renderRecapFrame(t, m, 61, 24)`), where the 3/4 band leaves the Execution box 44 wide (interior 40, split 23/16) and the 24-cell dependency fact cannot seat (24 > 23) — the pair draws two lines, the first the dependency fact, the second the status fact, each at the interior's first cell. Rewrite the leg's comment to the new pair order and name why 64 is no longer the degrade tier: 3/4 of 62 = 46, interior 42, split 24/17, and 24 <= 24 seats exactly at the cell's width.
   - the absent leg (:5849-5902): Execution now carries two facts and BOTH seat at 80 cells (`Depends on: none` is 16 in the 31-cell left cell, `status: not declared` is 20 in a 22-cell right cell), so the block draws ONE content line — assert that shape, and read the absence spellings off the drawn line. The absences the Status box carries (`wave: not declared`, `autonomy: not declared`) are longer than its 16-cell interior and wrap, so assert them from the block's own content with the wrap squeezed out (the pattern the 45-cell leg already uses: `strings.Join(strings.Fields(stripSGR(block.vp.GetContent())), " ")`). The no-defaults negatives (`wave: 0`, `autonomous: true/false`) stay, re-aimed to the spellings now reachable.
   - the hostile-frontmatter leg (:5904-5942): it reads `recapBlockExecution`'s content for the tab replacement — the second dependency now sits on the first line beside the label, so re-aim the fragment it looks for and keep the ESC/BEL negatives exactly as they are.
   - "the whole page is reachable in the pane" (:5611-5642): the focus walk and the `AtBottom` loop stay (each block is still its own viewport); the trailing frame wants cannot all hold at once in a 20-row band any more, so assert instead that the frame carries the last content line of the block the loop left focused, read from that block's viewport. Rewrite the leg's comment to say why.
(4) `internal/tui/mouse_test.go:237-256` — "the page's own bands move nothing" requires `len(m.recap.placement.cards) != 0` and clicks the card band, which the plan page no longer has. Re-aim it to the bands the page does own: the head band (unchanged) and, instead of the card band, a click on the 2-cell gap between the first row's two columns (x = the Execution box's width, the cells between the boxes) — a cell no block covers, which is what the leg is really asserting. Keep the focus/selection no-op assertion; rewrite the failure message.
(5) Golden: regenerate `golden-recap-plan-80x24` with `go test ./internal/tui/ -run 'TestRecapPlanPage' -update`, then audit `git diff --name-only -- internal/tui/testdata/`: exactly that one file. Re-record its digest in BOTH tables that carry it (`recap_test.go:1662` and `:3284`) with the new sha (`shasum -a 256 internal/tui/testdata/golden-recap-plan-80x24.golden`) and a one-line reason each (the page is two bands now — the Execution pair beside the merged Status box, the must-haves beside the summary), keeping the existing reasons as history. No other entry of the three tables changes; the log-side canaries especially.
  </action>
  <verify>
    <automated>go test ./internal/tui/ -count=1</automated>
    <automated>go test ./test/ -count=1</automated>
    <automated>_moved=$(git diff --name-only -- internal/tui/testdata/) && test "$_moved" = "internal/tui/testdata/golden-recap-plan-80x24.golden"</automated>
    <automated>test -z "$(git diff --name-only -- internal/render/)"</automated>
    <automated>! grep -q 'recapCardStatus\|recapCardWave\|recapCardAutonomy' internal/tui/recap.go</automated>
    <automated>grep -q 'recapPlanStatusBlock' internal/tui/recap.go && grep -q 'recapStatusHeading' internal/tui/recap.go && grep -q 'recapBlockStatus' internal/tui/recap_layout.go</automated>
    <automated>test -z "$(gofmt -l internal/tui/recap.go internal/tui/recap_layout.go internal/tui/recap_test.go internal/tui/mouse_test.go)"</automated>
  </verify>
  <done>The plan page is two bands: row one is the Execution box (3/4) beside one Status box (1/4) — the page's fourth block, carrying its own `recapBlockStatus` id, its own stored place and its name in the focus cycle — that carries status, wave and autonomy together as facts, the figures the removed cards published, and the string `autonomous` gone from the page; row two is Must haves and Summary at half each; the Execution box keeps exactly two facts and they seat on one drawn line at 80 cells and draw one per line at 61, where the left cell is 23 against the fact's 24; the absent spellings render (wrapped where the cells demand it) and no default is ever invented; the mouse test's chrome-band leg is re-aimed to the bands the page owns; the plan golden is regenerated (and nothing else in testdata moved) with its digest re-recorded in both tables; the package, the tree tests and gofmt are green.</done>
</task>

<task type="auto" tdd="false">
  <name>Task 3: The label, tone and glyph system — human labels, tone-coded values, a status glyph per plan row, and the boxes that no longer repeat their keys</name>
  <files>internal/tui/recap.go, internal/tui/recap_test.go, internal/tui/testdata/golden-recap-plan-80x24.golden, internal/tui/testdata/golden-recap-phase-80x24.golden, internal/tui/testdata/golden-recap-kpi-phase-45x24.golden</files>
  <action>
One system, four readings, applied to the two pages: NAMES read in `toneAccent`, LABELS in `toneDim`, VALUES in the reading's own tone (the shape `recapStatusRow`/`recapCoverageRow` already use at `recap.go:1362-1374` and `:1394-1399`), COUNTS in `toneDim`. Colour is a pure overlay: every model under test is monochrome and `TestGoldenColourOverlay` proves stripping SGR returns the golden, so byte-level text must not move except where this task says it does (the glyph and the labels).

(1) The Must haves box no longer repeats its own title (`recapMustHaves`, recap.go:1838-1845): the `must_haves:` line goes, and the four `recapEntries` labels become human: `Truths`, `Artifacts`, `Key links`, `Prohibitions`. The lists themselves, their order and their explicit-`none` spelling are untouched.
(2) `recapEntries` (recap.go:1950-1960) — the one labelled-list renderer — gains the profile and styles its label token (`indent + label + ":"`) in `toneDim`, the explicit `none` in `toneDim`, and changes nothing else: the empty branch STAYS (a list that declares nothing says so), and the entries are artifact text rendered verbatim, so they are not restyled. Its callers pass the human labels; the summary's own list labels (`coverage`, `key files created`, `key files modified`) are already words and keep their spelling, but read through the same renderer so they share the register.
(3) The Summary box (`recapSummaryBlock`, recap.go:1890-1909): the bare `summary:` container line goes the way of `must_haves:` — the box's title already says it — while `summary: none` STAYS for the absent case (explicit absence). The lines the container held lose one indent step (`recapIndent2` -> `render.RecapIndent`) now that their parent line is gone. The `coverage:` label reads dim and its value reads in the coverage map the phase's Coverage card reads: `1/1 plan` green, `0/1 plan` amber — add one selector beside the page's builders (`recapPlanCoverageTone(plan)`), read by `plan.SummaryCounted`, with a comment saying it is the same map `recapCoverageTone` states (green at the whole, amber below). The summary's own `status:` row takes the register its reading earns (the same treatment the Execution block's status fact gets below).
(4) The Execution box's two facts and the Status box's three facts read with dim labels and toned values: `status:` -> `recapPlanStatusTone(plan.Status)`, `wave:` -> `recapPlanWaveTone(plan.Wave)`, `autonomy:` -> `recapPlanAutonomyTone(plan.Autonomous)`, `Depends on:` -> the dependencies' own reading (the neutral register; an empty list is the explicit `none` and reads dim). The labels' bytes never change — the styling is around them — so the pair grid's cells and the degrade arithmetic from task 2 are untouched.
(5) `recapPlanIdentity` (recap.go:1753-1759): the `file:` label reads dim like every other label (the value stays as published).
(6) The wave header (`recapWaveHeader`, recap.go:1602-1612) — the phase page's "• Wave 1 • 3 plans" line: split `recapWaveLabel`'s one string into the name (`Wave 1` / `Wave not declared`) and the count clause (`· 3 plans`), render the name in `toneAccent` and the clause in `toneDim`, joined by the same single space, so the plain text stays byte-identical (`Wave 2 · 1 plan`) and only the colour is new. `recapWaveHeader` needs the profile; `recapWaveRows` is already a model method and passes it.
(7) The plan row carries its status graphically (`recapPlanRow`, recap.go:1677-1683; make it a model method so it has the profile): after the ID, a single-width status glyph, a space, then the status word in `recapPlanStatusTone`'s register. The glyph is derived from the SAME selector the tone is (`recapPlanStatusGlyph(status string) string`: complete -> `✓`, planned/in-progress -> `●`, anything else non-empty -> `✗`), so glyph and colour cannot disagree, and a plan with no status renders exactly as today (no glyph, no word). Single-width glyphs only — the vocabulary is `◆ ● ✓ ▸ •` and no emoji.
(8) `internal/tui/recap_test.go` — re-aim the legs this task moves, and add the two new pins:
   - the raw-key lists become the human labels, site by site: :5570-5576 and :5769-5776 (`must_haves:` gone; `truths:`/`artifacts:`/`key_links:`/`prohibitions:` -> `Truths:`/`Artifacts:`/`Key links:`/`Prohibitions:`); :5860-5863 (the absent lists, now `Truths: none` and its three siblings, with `summary: <none>` at :5859 left as it is — an explicit absence, not the container line); :5669 (the frozen 80x24 frame's `"must_haves:"` want becomes `"Truths:"`); :5761 and :5825 (both bare `"summary:"` container-line wants go, the box's title saying Summary, with :5761's `coverage: 1/1 plan` / `status: complete` / key-files wants and :5825's `status: blocked` left to carry their legs); and :6006 (`TestRecapPlanPageFallsBack`'s `strings.Contains(body, "must_haves:")` becomes the `Truths:` label, so its "the plan page stopped rendering the plan it is on" failure message keeps naming the thing it checks). The "whole page is reachable in the pane" leg needs no re-aim here: task 2 replaced its trailing frame wants with an assertion that reads the focused block's own last content line from that block's viewport, so it states the state it finds and this task's label moves cannot go stale inside it.
   - the D-06 cursor walk (`TestRecapCursorFollow`, :6804-6865) and the fixture it builds (`followFixture`, :6713-6748): at its ten-row tier the plan page is in single-block mode — the page's height is 8 and its head 2 rows, and with the card band task 2 deleted the block band is 6, so the bands' `recapAllocate([2,3], 6)` is [3,3] and band 0's two blocks against those three rows fire the per-band degrade — and the focused block is drawn over the whole six-row band, which is a four-row window. Deleting the `must_haves:` line here takes `followFixture`'s plan `09-06` (:6742, which declares no must-haves today) from five drawn lines to exactly four — the window — so the two space presses at :6854-6856 would move nothing, `plan.offset` would stay 0 and the guard at :6858 would fire at 80, 45 and 30 alike (the walk still passes at task 2's gate, where the block is five lines against the same window). Give `09-06` a must-haves list in the fixture — two short truths, `MustHaves: gsd.MustHaves{Truths: []string{"the page scrolls", "the walk stays put"}}`, each short enough to stay one line inside the narrowest tier's interior (at 30 cells the block's interior is 26 cells) — so the block's six drawn rows (the `Truths:` label, the two entries and the three explicit `none`s) overflow the four-row window at all three widths. Re-aim the walk's comment at :6847-6852 — its "five `none` rows" and its "four facts" both predate this task — to the two facts the Execution block carries and to the fixture's six must-have rows, and add the must-haves clause to `followFixture`'s doc comment. The walk's assertions, its three widths and its tier do not move.
   - the phase body's grouping leg keeps its byte assertions as they are (they pass because the profile is monochrome); add the tone pin: with an enabled profile the wave header carries the name's SGR before the count's, and the plain text under a disabled profile is unchanged.
   - add the glyph pin: a plan row's text carries the glyph for its status and no glyph when the status is empty (`✓` complete / `●` planned / `✗` anything else), read from the row the phase page builds rather than from a frame.
(9) Goldens: the new bytes are the wave header's (unchanged), the plan row's glyph and the humanized labels, so regenerate exactly the frames that carry them — `go test ./internal/tui/ -run 'TestRecapPlanPage|TestRecapPhaseBody|TestRecapKPIRules' -update` — then audit `git diff --name-only -- internal/tui/testdata/`: exactly `golden-recap-plan-80x24.golden`, `golden-recap-phase-80x24.golden` and `golden-recap-kpi-phase-45x24.golden` (the last carries the plan rows of the measured fixture at 45 cells). The root, empty, measured, buildoutput and log-side frames carry none of the moved bytes and must not appear. Re-record: `golden-recap-plan-80x24` in tables 1 and 3 (it moved again), `golden-recap-phase-80x24` in table 1, `golden-recap-kpi-phase-45x24` in both tables that carry it (1 and 2) — each with the new sha and a one-line reason (the must-have labels are human, the plan rows carry their status glyph), keeping the earlier reasons. No log-side entry and no unmoved frame's digest changes.
  </action>
  <verify>
    <automated>go test ./internal/tui/ -count=1</automated>
    <automated>go test ./test/ -count=1</automated>
    <automated>go test ./internal/tui/ -run TestGoldenColourOverlay -count=1</automated>
    <automated>go test ./internal/tui/ -run TestRecapCursorFollow -count=1</automated>
    <automated>_files=$(git diff --name-only -- internal/tui/testdata/) && _moved=$(printf '%s\n' "$_files" | grep . | sort | tr '\n' ' ') && test "$_moved" = "internal/tui/testdata/golden-recap-kpi-phase-45x24.golden internal/tui/testdata/golden-recap-phase-80x24.golden internal/tui/testdata/golden-recap-plan-80x24.golden "</automated>
    <automated>test -z "$(git diff --name-only -- internal/render/)"</automated>
    <automated>grep -q 'Truths' internal/tui/recap.go && grep -q 'Key links' internal/tui/recap.go && ! grep -q '"must_haves:"' internal/tui/recap.go</automated>
    <automated>grep -q 'recapPlanStatusGlyph' internal/tui/recap.go && grep -q 'recapPlanCoverageTone' internal/tui/recap.go</automated>
    <automated>test -z "$(gofmt -l internal/tui/recap.go internal/tui/recap_test.go)"</automated>
  </verify>
  <done>The Must haves and Summary boxes no longer repeat their own titles as raw keys, their lists read under human sub-headings (`Truths`, `Artifacts`, `Key links`, `Prohibitions`) with the explicit `none` intact and the summary's children at one indent; every label on both pages reads dim and every value in its own reading's tone (status green/amber/red, coverage green only at the whole, wave neutral, autonomy amber for a human checkpoint); the wave header colours its name and grays its count while its plain text is unchanged; plan rows carry a single-width status glyph derived from the same selector as the tone, and carry nothing when the status is absent; exactly the three goldens that carry the moved bytes are regenerated with their digests re-recorded in every table that holds them, the log-side canaries unmoved; the colour overlay property, both test packages and gofmt are green; and the D-06 cursor walk still leaves its plan level scrolled at the ten-row tier, the fixture's own must-haves list keeping that block overflowing the four-row window. The site-by-site re-aims are complete: no want this task's deletions invalidate is left standing (`must_haves:` and the bare `summary:` container line are named at every site that carried them, and the fallback leg asserts a label the page still draws).</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| pane geometry -> layout arithmetic | The pane's width and height are the only untrusted input this quick reads: every new ratio and band allocation is arithmetic on them and must never yield a negative, zero or over-wide cell. |
| .planning/ artifacts -> page text | Plan statuses, waves, dependencies and must-have entries are artifact text rendered into rows; the parse boundary is the sanitizer (T-04-06), and the new labels, tones and glyphs must not become a second formatting path for it. |
| TUI rows <-> internal/render mirror | The mirror's text-mode lines are a frozen output (`test/live_tree_test.go`); a spelling change made for the TUI must not reach the mirror. |
| golden fixtures <-> digest tables | A regeneration that re-freezes a frame it did not mean to move erases the pin; the three digest tables are the record. |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-260916oil-01 | Tampering | `columnWidthsRatio` and `recapPlacePage`'s band allocation (a pane narrower than the gap, a ratio at zero, a band too short to hold its blocks) | low | mitigate | The ratio helper returns ok=false on a degenerate gap or ratio and the placement falls back to the single-column layout; `recapAllocate` floors every block at `recapBlockMinRows` and the page degrades to single-block mode per band before any zero-height block can be placed; the tests drive 80-, 61- and 45-cell frames and `TestColumnWidths` pins the degenerate bodies and ratios. |
| T-260916oil-02 | Information disclosure | artifact text reaching the frame through the new labels, tones and glyphs | low | mitigate | No new formatting verb touches artifact text: the glyph is a fixed literal keyed off the model's own derived status, the labels are fixed words, the values are the figures the model publishes; the hostile-frontmatter leg still asserts no ESC or BEL byte reaches the frame. |
| T-260916oil-03 | Tampering | the composed frame's geometry (a band whose columns overflow the pane, or a run shorter than its band) | medium | mitigate | Each band's widths come from the one arithmetic that spends the body exactly (left + gap + right == width), the composer pads and cuts every run to its band's height, and `assertFrameFits`/`assertRecapFits` check the 80x24, 61-cell and 45-cell tiers after every task. |
| T-260916oil-04 | Tampering | golden fixtures and the three digest tables (a scoped `-update` re-freezing a frame outside the task's intent) | medium | mitigate | Each regeneration selects exactly the tests that write the moved frames, each task's gate names the exact files that may move (`test -z` for task 1 and an equality check naming one or three files for tasks 2 and 3), and the log-side canaries are never re-recorded — a moved canary is a leak to find, not a value to update. |
| T-260916oil-05 | Tampering | comment prose that still promises the removed shapes (the four-fact Execution box, the raw `must_haves:` key, the 3/5 wave split, the Autonomy card) | low | mitigate | Each task rewrites the doc comments of the builders it changes and this plan names the sites (`recapPlanExecution`, `recapPlanPage`, `recapColumns`, `columns.go`'s header, the removed card-label constants, `recapPlanStatusFigure`/`recapPlanAutonomyFigure`'s "card" wording, the block-id const block's "The plan page's three blocks" comment, and `recapFactGap`'s "interior is 42 cells" rationale); the summary records which comments were re-aimed. |
| T-260916oil-SC | Tampering | package installs | low | accept | No package-manager install in this quick: the work is arithmetic, string composition and styling inside the existing Charm v2 stack, and no dependency or `go.mod` line changes. |

No threat in this plan reaches the configured blocking threshold (`security_block_on=high`); none is rated high.
</threat_model>

<verification>
- `go build ./...`, `go test ./internal/tui/ -count=1` and `go test ./test/ -count=1` pass after every task; `go test ./... -count=1` is the plan's final gate.
- `git diff --name-only -- internal/render/` is empty after every task: the text mirror's bytes are not this round's to move.
- `git diff --name-only -- internal/tui/testdata/` after each task names exactly the files that task declares — none at task 1, `golden-recap-plan-80x24` alone at task 2, the three moved frames at task 3 — and never a log-side golden.
- The three digest tables (recap_test.go:1648-1680, :1764-1786, :3267-3285) are re-recorded by the task that moves a frame's bytes: plan-80 in tables 1 and 3 (tasks 2 and 3), phase-80 in table 1 (task 3), kpi-phase-45 in tables 1 and 2 (task 3) — each with a one-line reason, no entry left stale at a task's own gate, and no log-side entry ever moved.
- The colour overlay property is re-proved after task 3 (`TestGoldenColourOverlay`): stripping the SGR from a coloured frame returns the monochrome golden, so the goldens stay colour-free and the text assertions in monochrome models keep their force.
- The tiers all behave: 80x24 (the waves page at 39/39, the plan page's two bands, the seated pair and the page's three drawn column origins), 61 cells (the 3/4 band leaves the Execution facts a 23/16 grid that cannot seat the 24-cell dependency fact — one fact per line, the frame still fitting through `renderRecapFrame`'s own assertion) and 45 cells (every band folds to one full-width column, `placedColumnCount` 1, the wrap tails intact), plus the guard tier below 24x4 (no placement, no panic).
- The keyboard and the mouse are untouched: no binding changed, the plan page's chrome-band no-op leg is re-aimed to the bands the page owns, and the read-only promise holds — nothing on either page writes.
</verification>

<success_criteria>
- The waves page's two wave boxes split the pane evenly (39/39 at 80 cells), the root keeps its 3/5 budget and its pinned digests, and below the shared fold both pages still stack in one full-width column — the ratio is a band property read by the placement and never restated by the composer.
- The plan page's first row is [Execution 3/4 | Status 1/4]: Execution carries exactly two facts (`Depends on:` and `status:`) on one drawn line at 80 cells and degrades to one per line when the cells cannot seat the pair, and the Status box carries status, wave and autonomy together with the same figures the removed cards published — the string `autonomous` appears nowhere.
- The plan page's second row is [Must haves 1/2 | Summary 1/2]; the raw `must_haves:` line is gone, no bare `summary:` container line remains, an empty list still reads its explicit `none`, and the four lists render under human sub-headings.
- The colour and glyph system is consistent across the three recap surfaces: names accented, labels dim, values in their reading's tone (complete green, partial amber, blocked red, coverage green only at the whole), counts gray, single-width glyphs only, and every raw YAML key that surfaces rendered as a human label.
- The app stays read-only and no dependency changes; the goldens that moved are exactly the three this plan names, each re-recorded in every digest table that carries it, and the mirror's text output is byte-identical.
</success_criteria>

<output>
Create `.planning/quick/260916-oil-design-polish-on-the-phase-page-and-the-/260916-oil-SUMMARY.md` when done.
</output>
