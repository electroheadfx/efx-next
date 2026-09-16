---
phase: quick-260916-oil
plan: 01
subsystem: tui
tags: [recap-pages, band-layout, column-ratios, plan-page, human-labels, tone-registers, status-glyph, golden-fixtures]

requires:
  - phase: 04-recap-dashboard-derived-kpis
    provides: the sectioned root, the derived model and the recap's single publish path
  - phase: 05-measured-kpis-hardening
    provides: the measured KPI rows and the 45x24 stacked tier's fold contract
  - phase: quick-260916-bej
    provides: the block model — per-block viewports, the focus cycle, the placement — that every band is cut from
  - phase: quick-260916-il5
    provides: the paired facts grid (recapBlockSpec.pair, recapFactGap, recapDependencies' joined row) that the Execution box re-uses

provides:
  - "internal/tui/columns.go — columnWidthsRatio, the one ratio split every band's cells are cut with (the fold and the 3/5 default stay)"
  - "internal/tui/recap_layout.go — the band dimension: recapBandSpec, recapPage.bands, recapBlockSpec.band, recapPlacement.bands, recapBandLayouts/recapColumns, and the per-band degrade"
  - "recapBlockStatus — the plan page's fourth block id, its own stored place and its name in the focus cycle"
  - "internal/tui/recap.go — the phase page's 1/2 band, the plan page's two bands and four blocks, the two-fact Execution and three-fact Status builders, the human labels and the label/tone/glyph register system"

affects: [recap-ui, golden-fixtures]

actuals:
  tokens: 23943    # chars/4 over the realized diff (95,773 chars across the three commits' code and fixtures)
  tasks: 3
  commits: 3       # measured: git rev-list --count af9eaf15..HEAD
  plan_head_before: af9eaf15d8a6a05e77e90d5ef24a87aa926a0a88

tech-stack:
  added: []
  patterns:
    - "A band is a row of blocks with its own ratio: recapBandSpec{weight, num, den} declares how a page's leftover rows split and at what ratio each band's columns are cut, so a page may split at 3/4 on one row and 1/2 on the next — a page that declares no bands keeps the single 3/5 band and its bytes"
    - "The ratio lives in columns.go once: columnWidthsRatio guards every degenerate input before it divides, columnWidths is the fold plus the 3/5 call, columnWidthsSplit is the same arithmetic without the fold, and columnWidthsN routes its two-column arm through the ratio"
    - "The degrade is per band and content-driven: a band too short for every block at recapBlockMinRows falls back to one full-width block at that band's whole height, never a degenerate rectangle"
    - "One register system on both pages: names in toneAccent, labels in toneDim, values in the reading's own tone (status green/amber/red through recapPlanStatusTone, coverage green only at the whole through recapPlanCoverageTone, wave neutral, autonomy amber for a human checkpoint), counts dim — colour stays a pure overlay through render.Style"
    - "A mark is derived from the same partition as its colour: recapPlanStatusGlyph's ladder (complete ✓, planned ●, the loud rest ✗) mirrors recapPlanStatusTone's cases exactly, so a row's glyph and its tone cannot disagree, and an absent status has no mark at all"

key-files:
  created: []
  modified:
    - internal/tui/columns.go
    - internal/tui/columns_test.go
    - internal/tui/recap_layout.go
    - internal/tui/recap.go
    - internal/tui/recap_test.go
    - internal/tui/mouse_test.go
    - internal/tui/testdata/golden-recap-plan-80x24.golden
    - internal/tui/testdata/golden-recap-phase-80x24.golden
    - internal/tui/testdata/golden-recap-kpi-phase-45x24.golden

key-decisions:
  - "The ratio is a band property, never a page constant: the waves page declares 1/2 (its boxes split the pane evenly, 39/39 at 80 cells), the plan page's first row 3/4 and its second 1/2 — and the placement, the composer and the tests all read it off recapBandSpec rather than restating it, so a width cannot be pinned that the arithmetic does not produce"
  - "The Execution box keeps exactly two facts (`Depends on:` and `status:`) and the plan band's three figures become one Status box (status, wave, autonomy) — the string `autonomous` renders nowhere, the label is the human word `autonomy:`, and both boxes state the same figure through the same selector (recapPlanStatusFigure)"
  - "The degrade tier moved from 64 to 61 cells: 3/4 of the 62-cell body is 46, the interior 42, the split 24/17, and the 24-cell dependency fact seats exactly at its cell's width — the pair degrades one cell narrower, where the left cell is 23 against the fact's 24"
  - "The bare container lines (`must_haves:`, the summary's `summary:`) go because the box's own title already names the section; the explicit absences (`summary: none`, `Truths: none`) stay because a list that declares nothing must say so — the distinction the plan drew between a repeated key and an absence"
  - "recapEntries is the one labelled-list renderer and now takes the profile: its label token and its explicit `none` read dim, the entries stay verbatim artifact text, and the summary's lists (`coverage`, `key files created`, `key files modified`) share the same register by going through it"
  - "The wave header's name and count clause are styled separately and joined by the one space recapWaveLabel spells, so the coloured and plain headers are the same bytes — the same overlay contract TestGoldenColourOverlay proves for the frame"
  - "The plan row is a model method (it needs the profile): after the ID it carries the status's single-width glyph, a space, and the status word in recapPlanStatusTone's register; a plan with no status carries neither mark nor word"

requirements-completed: [RECAP-02]

duration: ~20m
completed: 2026-09-16
status: complete
---

# Quick 260916-oil: Design polish round 3 Summary

**A page is a band of blocks — each band with its own row share and its own column ratio — and both pages now read in one register system: human labels dim, values in the tone their reading earns, a wave header coloured by name, and a status glyph on every plan row.**

## Performance

- **Duration:** ~20m across the three task commits (plan handed off 19:12, last task commit 19:31, local 2026-09-16)
- **Started:** 2026-09-16 19:12 (the plan ledger's base `af9eaf1`)
- **Completed:** 2026-09-16 19:33
- **Tasks:** 3
- **Files changed:** 9 unique across the three commits (844 insertions, 387 deletions), three of them goldens

## Accomplishments

- **A page's block band is a list of bands, each with its own ratio (task 1).** `recapBandSpec{weight, num, den}` joins `recapBlockSpec.band` and `recapPlacement.bands`; `recapBandLayouts` groups the specs by band, `recapColumns` cuts each band's cells through the ratio, and the composer draws band by band with a running y. The per-band degrade replaced the old whole-page early return: a band that cannot hold its blocks at `recapBlockMinRows` draws one full-width block at that band's whole height. `columns.go` gained `columnWidthsRatio` — every degenerate input (a gap wider than the body, a zero or negative ratio, a cell that rounds to nothing) answered with `false` before the division — and `columnWidths`/`columnWidthsSplit`/`columnWidthsN` all read through it, so the 3/5 the root has always spent is now one call of the same arithmetic. The phase page declares the 1/2 band its two wave boxes needed: 39/39 at 80 cells.
- **The plan page is two rows of two boxes (task 2).** Row one is the Execution box (3/4) beside one new Status box (1/4, the page's fourth block with the `recapBlockStatus` id); row two is the must-haves beside the paired summary at half each. The three cards went: status, wave and autonomy are the Status box's facts, through `recapPlanStatusFigure`/`recapOptionalInt`/`recapPlanAutonomyFigure`, so the merge moved the readings rather than restating them. Execution keeps exactly two facts and its own grid seats them on one drawn line at 80 cells (interior 54, split 31/22, right fact at cell 32) and one per line at 61 (interior 40, split 23/16, against the dependency fact's 24). The plan golden regenerated alone; its digest re-recorded in both tables that carry it.
- **One label, tone and glyph system across both pages (task 3).** The Must haves box drops its raw `must_haves:` line and its four sub-headings become the human words `Truths`, `Artifacts`, `Key links`, `Prohibitions`; the Summary box drops its bare `summary:` container (while `summary: none` stays), its children sit one indent under the box's own lines, and its coverage and status read in the registers their readings earn through a new `recapPlanCoverageTone`. Every label on both pages reads dim and every value in its own tone — the Execution and Status facts, the identity's `file:`, the wave header's name in the accent beside its dim count clause. `recapPlanRow` became a model method and carries `recapPlanStatusGlyph`'s single-width mark (`✓` complete, `●` planned, `✗` the loud rest) through the same partition as `recapPlanStatusTone`, with nothing drawn for an absent status. The three frames that carry the moved bytes regenerated; the log-side canaries unmoved.

## Task Commits

1. **Task 1: Le ruban de blocs ratio-aware** — `cb0c06a` (feat; `columns.go`, `columns_test.go`, `recap_layout.go`'s band dimension, the phase page's 1/2 band, the re-aimed legs)
2. **Task 2: La page du plan en deux rangées** — `3fe47f0` (feat; the four blocks and the Status box, the two-fact Execution, the plan golden and both digest tables)
3. **Task 3: Le système de libellés, de tons et de glyphes** — `a7e4291` (feat; the human labels, the register system, `recapPlanStatusGlyph`, the three goldens and the five digest entries)

The plan file, `260916-oil-CONTEXT.md`, this SUMMARY and `STATE.md` stay uncommitted by design: the orchestrator's docs commit carries them.

## Files Created/Modified

- `internal/tui/columns.go` — `columnWidthsRatio` (guards before the division, floored left cell), `columnWidths` and `columnWidthsSplit` reduced to calls of it, `columnWidthsN`'s two-column arm routed through it, the header comment re-aimed to the one ratio.
- `internal/tui/columns_test.go` — the ratio legs (3/5, 1/2, 3/4 at 80, 60, 61, 100 and 45 cells), the n-column arm, and the degenerate ratios pinned as the stacked path.
- `internal/tui/recap_layout.go` — `recapBandSpec`, `recapPage.bands`, `recapBlockSpec.band`, `recapPlacement.bands`, `recapBandLayouts`/`recapColumns`, `recapBlockBand`/`recapBandBlocks`, the per-band degrade, `recapBlockStatus`, and the re-aimed `recapFactGap`/figure docs.
- `internal/tui/recap.go` — the phase page's 1/2 band; the plan page's two bands and four blocks; `recapPlanStatusBlock`; the human labels; the register system (`recapPlanCoverageTone`, `recapDependenciesTone`, `recapPlanStatusGlyph`, `recapEntries`' profile); `recapWaveName`/`recapWaveCount`; `recapPlanRow` as a model method.
- `internal/tui/recap_test.go`, `internal/tui/mouse_test.go` — the band legs, the re-aimed plan-page legs, the chrome-band click re-aimed to the head band and the inter-column gap, the tone and glyph pins, the D-06 walk's enriched fixture.
- `internal/tui/testdata/` — `golden-recap-plan-80x24` (task 2, again in task 3), `golden-recap-phase-80x24` and `golden-recap-kpi-phase-45x24` (task 3).

## Measured Evidence

| Quantity | Value | Source |
|---|---|---|
| Golden audit, task 1 | none moved | the Task 1 gate `test -z "$(git diff --name-only -- internal/tui/testdata/)"` |
| Golden audit, task 2 | `internal/tui/testdata/golden-recap-plan-80x24.golden` — nothing else | the Task 2 gate |
| Golden audit, task 3 | the three moved frames, sorted, and nothing else | the Task 3 gate `test "$_moved" = "…kpi-phase-45x24… phase-80x24… plan-80x24 "` |
| plan-80x24 digest (tables 1 and 3) | `9f3dda28c779dcf600379cd671fe51c1b10d257df3fbbe2c4cc699f7f665f85b` | `recap_test.go` tables 1 and 3 |
| phase-80x24 digest (table 1) | `f844eefdc6af0826d6700aae4d952e15f3e4d9e2bb9648b1a4eadffed0252305` | `recap_test.go` table 1 |
| kpi-phase-45x24 digest (tables 1 and 2) | `312351d9f9cb3d45059deff5dde0db85628f496568050667b388fdf48b681ef7` | `recap_test.go` tables 1 and 2 |
| Log-side canaries | unmoved (no log-side entry re-recorded in any of the three tasks) | the three tables' diff |
| Band arithmetic at 80 cells | free 78: 3/5 = 46/32, 1/2 = 39/39 (xs 0/41), 3/4 = 58/20 (xs 0/60) | `TestColumnWidths` and the phase-page leg |
| Plan band allocation | 20 leftover rows, `recapAllocate([2,3])` = 8/12 | the Task 2 placement (`placedColumnCount` 3) |
| Execution pair | interior 54 → 31/22, right fact at cell 32; at 61 cells 23/16, the 24-cell fact degraded | the two-across and degrade pins |
| `internal/render` | byte-identical, three tasks running | `test -z "$(git diff --name-only -- internal/render/)"` after each task |
| Colour is a pure overlay | `TestGoldenColourOverlay` green with the three moved frames | `go test ./internal/tui/ -run TestGoldenColourOverlay -count=1` |
| D-06 cursor walk | green at all three widths with the fixture's must-haves list | `go test ./internal/tui/ -run TestRecapCursorFollow -count=1` |
| `gofmt` / `go vet` | clean | `gofmt -l` empty, `go vet ./...` empty |
| Full suite | `ok` for all 8 packages plus `test` (71.838s) | `go test ./... -count=1` |

## Deviations from Plan

**1. [Rule 2 — Task 1] `recapSpansFullWidth`'s doc still described the page, not the band**

- **Found during:** Task 1, sweeping the comments that describe the placement.
- **Issue:** The plan named four doc sites to re-aim (`recapPlanStatusFigure`, `recapPlanAutonomyFigure`, the block-id const block, `recapFactGap`). `recapSpansFullWidth` was a fifth: its wording promised a *page* split while the predicate now answers per band.
- **Fix:** The doc re-aimed to the band — the predicate answers whether a block's band left it the full width — with the code untouched. A comment that still promises the removed shape is a low-severity defect the plan's own threat register (T-260916oil-05) asks to clear.
- **Files modified:** `internal/tui/recap_layout.go`.
- **Committed in:** `cb0c06a`

**2. [Rule 2 — Task 2] `recapOptionalBool` deleted, orphaned by the Execution merge**

- **Found during:** Task 2, after `recapPlanExecution` lost its autonomy fact.
- **Issue:** The plan enumerated the deletions (`recapCardStatus`/`recapCardWave`/`recapCardAutonomy`) but not `recapOptionalBool`, which no longer had a caller: `recapPlanAutonomyFigure` is the only autonomy spelling on the page.
- **Fix:** The helper deleted. An unreferenced formatting path on the page's own file is dead code, and keeping it would leave a second way to spell the fact the plan merged away.
- **Files modified:** `internal/tui/recap.go`.
- **Committed in:** `3fe47f0`

**3. [Rule 2 — Task 3] `recapIndent2` deleted, orphaned when the summary's children dropped an indent step**

- **Found during:** Task 3, moving `recapSummaryBlock`'s children from `recapIndent2` to `render.RecapIndent` as the plan directs.
- **Issue:** After that move the constant had no callers left: the deleted container line was what the second step held the children under, and no other builder used it.
- **Fix:** The constant and its doc comment deleted. The children's indent is `render.RecapIndent` now, which is also what the must-haves lists sit at, so the two boxes read at the same depth.
- **Files modified:** `internal/tui/recap.go`.
- **Committed in:** `a7e4291`

**4. [Plan-internal — Task 3] The plan golden's must-haves box draws one further wrapped line**

- **Found during:** Task 3, auditing the regenerated `golden-recap-plan-80x24.golden`.
- **Issue:** Beyond the label renames, the frame gained a content line: the key link's wrap continuation (`02-VERIFICATION.md ->`) now fits inside the box's unchanged window, because deleting the `must_haves:` container line freed one interior row.
- **Fix:** Recorded rather than reverted — the freed row is exactly what the deletion asks for, the box's height did not move, and the digest's reason names both the human labels and the further wrapped line. The plan's Task 3 named the plan golden as a mover for this reason.
- **Files modified:** `internal/tui/testdata/golden-recap-plan-80x24.golden` (bytes), `internal/tui/recap_test.go` (the digest reasons).
- **Committed in:** `a7e4291`

## Windows Ledger

No entry appended. None of the four deviations is a stub, a skipped test or an unrun `<verify>` — every task's `<automated>` block ran green, and the three deletions and one re-aim landed in their own commits with no defect left in the delivered artifact. Recording them as `open` defects would gate `/gsd-ship` on work that is done.

## Self-Check

- `internal/tui/columns.go` FOUND
- `internal/tui/columns_test.go` FOUND
- `internal/tui/recap_layout.go` FOUND
- `internal/tui/recap.go` FOUND
- `internal/tui/recap_test.go` FOUND
- `internal/tui/mouse_test.go` FOUND
- `internal/tui/testdata/golden-recap-plan-80x24.golden` FOUND
- `internal/tui/testdata/golden-recap-phase-80x24.golden` FOUND
- `internal/tui/testdata/golden-recap-kpi-phase-45x24.golden` FOUND
- `cb0c06a` FOUND
- `3fe47f0` FOUND
- `a7e4291` FOUND

## Self-Check: PASSED
