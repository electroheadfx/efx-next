---
phase: quick-260916-oil
reviewed: 2026-09-16T17:39:30Z
depth: quick
files_reviewed: 9
files_reviewed_list:
  - internal/tui/columns.go
  - internal/tui/recap.go
  - internal/tui/recap_layout.go
  - internal/tui/columns_test.go
  - internal/tui/recap_test.go
  - internal/tui/mouse_test.go
  - internal/tui/testdata/golden-recap-phase-80x24.golden
  - internal/tui/testdata/golden-recap-plan-80x24.golden
  - internal/tui/testdata/golden-recap-kpi-phase-45x24.golden
findings:
  critical: 0
  warning: 1
  info: 2
  total: 3
status: issues_found
---

# Quick Task 260916-oil: Code Review Report

**Reviewed:** 2026-09-16T17:39:30Z
**Depth:** quick (pattern scan + targeted reads of the band/ratio arithmetic, the clamp path, the glyph/tone ladders and the regenerated frames)
**Files Reviewed:** 9
**Status:** issues_found

## Summary

The task added the per-band ratio mechanism (`columnWidthsRatio` reached through `columnWidthsN`; `recapBandSpec` / `recapBlockSpec.band` / `recapPlacement.bands`), re-cut the plan page into two bands (Execution 3/4 beside the merged Status box 1/4 on the first, Must haves | Summary at 1/2 on the second), renamed the must-haves sub-headings to human words, and put a status glyph and a tone on the plan rows and wave headers.

The pattern scan came back clean: no hardcoded secrets, no `eval`/`exec`/`innerHTML` class of call, no `console.log`/`debugger;`/TODO/FIXME/XXX/HACK, no commented-out code, no empty catch. The arithmetic was traced rather than eyeballed and holds at every tier: `columnWidthsRatio` checks `gapCells <= 0`, `body <= gapCells`, `num <= 0` and `den <= 0` **before** the division, floors the left cell and gives the right the rest, so `left + gap + right == body` and neither cell can be zero or negative; `columnWidthsN`'s n >= 3 arm keeps its own threshold and puts the remainder on the last column; `recapAllocate` floors every share at `recapBlockMinRows`, hands the last block the remainder and then repairs any deficit one row at a time off the currently largest — with the caller's guard (`pl.bands[i] >= len(layout.specs)*recapBlockMinRows`, `recap_layout.go:588`) a negative last share is always repaired, so no block is ever handed a negative height. The 80-cell numbers stated in `recapFactGap`'s comment were re-derived and are exact: body 80 → band 0 splits 58/20 at 3/4, the Execution interior is 54, and the fact grid splits 31/22 with the status fact starting at cell 32 — which is what the regenerated `golden-recap-plan-80x24.golden` draws and what `recap_test.go:5726-5757` asserts.

The fixtures are sound. All three pinned digests in `recap_test.go` (`:1667`, `:1693`, `:1799`, `:3307`) match the bytes on disk (`sha256` verified); every golden is 24 lines with no tabs and no truncated final line; and diffing the old against the new phase and 45x24 KPI frames shows exactly one changed row in each — the plan row, which gained the `●` glyph — which is the reason recorded beside each digest. The three pages' band declarations are internally consistent today (plan page: bands 0,0,1,1 against two declared bands; phase page: columns 0,1 with no `band` field, so the single default band), and the mouse test's new gap click is a real click: `block.x + block.w` = 58 is inside the 2-cell gap that `xs[1] = 0 + 58 + 2 = 60` opens, on a row that draws the band's own content, so the leg would fail if the two boxes ever touched.

One latent defect is reported below: the out-of-range band clamp advertises a fallback it does not implement. Three things that look like defects but are not, recorded so a later reader does not re-open them: the status fact is knowingly drawn twice on the plan page (the Execution row and the Status row), which `recapPlanStatusFigure`'s comment states explicitly; the per-block `weight` fields on the plan page are inert because each column of each band holds exactly one block, so the weights only reach `recapAllocate` as a one-element list; and the wrapped list continuations that lose their indent in the Must haves box are unchanged from the pre-task frame (`git show cb0c06a:…golden-recap-plan-80x24.golden` draws the same shape), so they are not a regression of this task.

## Warnings

### WR-01: The band clamp never reaches the spec, so a block naming an out-of-range band is placed but never drawn

**File:** `internal/tui/recap_layout.go:409-418` (the clamp), consequence at `internal/tui/recap_layout.go:622` and `internal/tui/recap_layout.go:861-869`

**Issue:** `recapBandLayouts` clamps the band index into a local and appends the **unmodified** spec:

```go
for _, spec := range specs {
    at := spec.band
    if at < 0 {
        at = 0
    }
    if at >= len(bands) {
        at = len(bands) - 1
    }
    grouped[at] = append(grouped[at], spec) // spec.band is still out of range
}
```

The clamp therefore only decides which rows the block is *laid out in*; it never decides which rows the block is *drawn in*, because the composer selects blocks by the spec's own field (`recapBandBlocks`, `recap_layout.go:864`: `block.spec.band == band`). For a spec with `band` >= `len(bands)` (or < 0) the block is placed at the clamped band's `x`/`y`/`width`/`height` and then matched by no band at all, so `recapBlockBand` composes that band without it: its rows are spent and drawn blank, it is skipped by every `recapColumnRun`, and it still holds a slot in `pl.order` (`:571-578`) — so Tab walks onto a block that is not on screen and the movement keys scroll an invisible viewport. The doc comment two lines above claims the opposite ("clamped to the last one rather than dropped: … a block the arithmetic cannot seat is a page that shows less than it built"), and the mis-clamped block also inflates the guard at `:588` (`len(layout.specs)`), so it can push a band into single-block mode on behalf of a block that can never be drawn.

The state is unreachable with today's pages (the plan page declares two bands and names 0 and 1; no other page sets `band`), which is why the suite passes — but the fallback is the only thing standing between a future page's typo and silently missing content, and the same file rewrites exactly this field for exactly this reason in the single-block path (`spec.band = 0`, `:606`).

**Fix:** write the clamp back to the spec before appending, so the layout and the composer agree:

```go
for _, spec := range specs {
    at := spec.band
    if at < 0 {
        at = 0
    }
    if at >= len(bands) {
        at = len(bands) - 1
    }
    spec.band = at
    grouped[at] = append(grouped[at], spec)
}
```

A direct unit test over `recapPlacePage` with a page whose spec names band 3 over two bands — asserting the block is both placed and drawn — would pin the contract, since no page-level fixture can reach it.

## Info

### IN-01: `recapWaveLabel` is dead code, and the header's comment still cites it as the join's single source

**File:** `internal/tui/recap.go:1676-1681` (definition), `internal/tui/recap.go:1592-1596` (comment)

**Issue:** After `recapWaveHeader` was rewritten to style its two runs separately (`:1603-1608`), nothing calls `recapWaveLabel` — not the product, not the tests (a repo-wide grep finds only its definition, its own doc, and the header's comment referencing it). Its doc still says it is "the header's own text in plain form … what keeps the coloured header … the same bytes as this one", and the header's doc repeats the claim, but no code path goes through it, so the function is a claim nothing enforces. The invariant itself is still gated (the strip-SGR comparison at `recap_test.go:5197` covers it), so this is dead weight rather than a bug.

**Fix:** either delete the function and rewrite the two comments to say the space is stated in the header itself, or keep it and pin it with an assertion that the plain label is what the coloured header strips to (`stripSGR(m.recapWaveHeader(...).text) == recapWaveLabel(group)`), which is the honest way to keep a "these two must agree" comment.

### IN-02: Two different readings are spelled `coverage:` at the same indent inside the Summary box

**File:** `internal/tui/recap.go:1965-1967` and `internal/tui/recap.go:1983`

**Issue:** The box draws the page's own coverage figure at `render.RecapIndent` and then the summary's coverage entry list through `recapEntries(m.profile, render.RecapIndent, "coverage", …)` — the same label at the same indent, from two different sources. With a paired summary the box reads

```
  coverage: 1/1 plan        <- the plan's own contribution (Plan.SummaryCounted)
  status: complete
  coverage:                 <- the summary's coverage entries (Summary.Coverage)
    - ...
```

Before this task the dropped `summary:` container line separated the first line from the children, so the two were distinguishable; the doc comment justifies dropping the container ("the box's own title names the section") but not the collision it leaves behind. A reader cannot tell which `coverage:` the figure belongs to, and `recapEntries` renders `coverage: none` for an empty list, so the two readings can even look like a contradiction on one screen.

**Fix:** give the summary's own list a distinct label at the call site — `recapEntries(m.profile, render.RecapIndent, "covered", recapCoverageEntries(summary.Coverage))` — or keep the container's role for the children by indenting them one step further than the plan's own figure, which is what the pre-task layout did.

---

_Reviewed: 2026-09-16T17:39:30Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: quick_
