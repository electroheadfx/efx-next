---
phase: 05-measured-kpis-hardening
plan: 12
subsystem: ui
tags: [tui, bubbletea, lipgloss, x-ansi, recap, layout, columns, goldens, wave-wrap]

requires:
  - phase: 05-measured-kpis-hardening
    provides: "05-11's leading Measured block, the card grammar (render.Box / BoxRailPrefix / BoxDrawn) and the body-width arithmetic the fold reuses"
provides:
  - "internal/tui/columns.go — the wrap-then-join composer: columnWidths, columnRowLines, joinColumns, columnPad, recapRowAt"
  - "the recap root's two-column layout at 60 cells and above: the Measured block then Phases in column one, Position then Attention in column two"
  - "one shared threshold (twoColumnWidth = 60, columnGap) governing the help overlay and the recap root"
  - "the joined-frame integrity gates: pane width, band alignment, one-wrapped-row-per-joined-line, colour/monochrome parity with zero ESC, the marker's column, the run card's reach"
  - "the fold boundary gate at 60/59 with the stacked tiers' bytes pinned by digest"
affects: ["05 verification (gsd-verify-work)", "the UAT of G-05-1's layout clause", "any future recap layout work (the fold is the shipped ≥60-cell shape)"]

actuals:
  tokens: 27612
  tasks: 3
  commits: 3
  plan_head_before: 9ee3d73eb1b0af666a19d6bd4c1efca5d7a6cfef

tech-stack:
  added: []
  patterns:
    - "Wrap-then-join: each column's side is wrapped to its own width BEFORE the two sides are paired, so a joined line is exactly one wrapped row and the viewport's soft wrap can never interleave the columns"
    - "Logical-line resolution in gates: a wrapped column's or card's pieces are stitched with the single space the wrap dropped, so an assertion is about the sentence the model composed rather than about where a drawn width broke it"
    - "Canary-by-digest: frames a plan must not move are recorded as sha256 at the plan base and read back, so a regeneration cannot make a moved frame agree with a moved render"

key-files:
  created:
    - internal/tui/columns.go
    - internal/tui/columns_test.go
  modified:
    - internal/tui/recap.go
    - internal/tui/recap_test.go
    - internal/tui/view.go
    - internal/render/box.go
    - internal/tui/measuredstate_test.go
    - internal/tui/testdata/golden-recap-root-80x24.golden
    - internal/tui/testdata/golden-recap-measured-80x24.golden
    - internal/tui/testdata/golden-recap-measured-build-80x24.golden
    - internal/tui/testdata/golden-recap-stale-80x24.golden
    - internal/tui/testdata/golden-recap-updating-80x24.golden
    - internal/tui/testdata/golden-recap-kpi-clear-80x24.golden

key-decisions:
  - "Layout reading, recorded for the UAT: the top band pairs Measured (column one) with Position (column two), per G-05-1's 'it sits with Position at the top'. The clause 'Position on the second row of the other' is read as Position opening the second column. The alternative reading is that the fold is a stack of rows and Position is literally the second row of a single column; the frozen frames, the gates and the UAT all judge the first reading, and the UAT is the judge."
  - "Column budget at 80 cells: 46 left / 2 gap / 32 right, derived as three fifths of the body less the gap. The left column is set by what must be carried whole on a card line — the 39-cell loc line and the 42-cell git line — and the right column's longer lines wrap instead."
  - "The right column wraps the annotated progress line and the Attention bullets rather than widening the budget to keep them unwrapped: the arithmetic that would keep a 50-cell progress line whole inside a column that also holds the 42-cell git line is unsatisfiable at 80 cells, and widening was not authorised."
  - "Measured stays with Phases in column one, because the counted figures and the planning progress they qualify are the project's own state, while column two carries the reading of that state."
  - "One boundary, one constant: helpTwoColumnWidth/helpColumnGap became twoColumnWidth/columnGap, and both helpBody and recapRootRows read it, so the recap and the overlay cannot drift apart."
  - "Below the threshold nothing changed: recapRootRows returns the shipped single-column order (Measured, Position, Phases, Attention) and the 45x24/30x10 frames are byte-identical."

patterns-established:
  - "foldColumns (recap_test.go): read a joined frame's two columns back out of the body's own cells at logical-line resolution"
  - "measuredCardClause / measuredCardParts: read a card's figure and its clause joined, so a gate is about the card's grammar and not about the drawn width"
  - "cellOf: the frame row that carries a needle and the cell column it opens at, for column-alignment assertions"
  - "walkKeepsRowsInFrame: the reach walk run at a caller's pane, used at 45x24 and 80x24"

requirements-completed: [KPI-02, KPI-04, KPI-05, KPI-06]

coverage:
  - id: D1
    description: "At 60 cells and above the recap root lays out in two columns — the Measured block and Phases left, Position and Attention right — with each side wrapped to its own width before the join"
    requirement: "KPI-02"
    verification:
      - kind: unit
        ref: "internal/tui/columns_test.go#TestJoinColumns"
        status: pass
      - kind: unit
        ref: "internal/tui/columns_test.go#TestColumnWidths"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestJoinedFrameIntegrity"
        status: pass
    human_judgment: false
  - id: D2
    description: "Below the threshold the sections stack in the shipped order and the narrow tiers keep their bytes"
    requirement: "KPI-04"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapFoldBoundary"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGoldenRecapMeasured"
        status: pass
    human_judgment: false
  - id: D3
    description: "Keyboard reach, the rail-aware cursor marker and row selectability hold on the joined frame"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapRootReachability"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestJoinedFrameIntegrity"
        status: pass
    human_judgment: false
  - id: D4
    description: "Colour and monochrome parity on joined frames: stripping SGR returns the monochrome bytes exactly and monochrome frames carry zero ESC bytes"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestJoinedFrameIntegrity"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestProvenanceMarkers"
        status: pass
      - kind: unit
        ref: "internal/tui/golden_test.go#TestGoldenColourOverlay"
        status: pass
    human_judgment: false
  - id: D5
    description: "The folded root reads the way the UAT asked: the KPI block beside Position at the top, Phases under the block, Attention under Position, in a herdr pane"
    verification:
      - kind: unit
        ref: "internal/tui/testdata/golden-recap-measured-80x24.golden (frozen frame, reviewed)"
        status: pass
    human_judgment: true
    rationale: "The layout clause of G-05-1 is a reading of the user's own words, recorded above as an assumption with its alternative: only Laurent can confirm that 'the KPIs in the first column, Position on the second row of the other' means the top band pairs the two headings. The frozen frames are the artifact to judge."

duration: ~30min
completed: 2026-09-15
status: complete
---

# Phase 05 Plan 12: Two Columns at the Root Summary

**The recap root folds into two columns at 60 cells and above — the Measured block beside Position, Phases and Attention distributed, each column wrapped to its own width before the join — with the narrow tiers byte-identical and the reach, marker and parity guarantees re-proven on the joined frame.**

## Performance

- **Duration:** ~30 min (22:50 to 23:22 local; the window bounded by the plan base `9ee3d73` at 05-11's completion and the last task commit)
- **Started:** 2026-09-15T22:50:50+02:00
- **Completed:** 2026-09-15T23:22:00+02:00
- **Tasks:** 3 of 3
- **Files modified:** 13 (1458 insertions, 255 deletions; no deletions of tracked files)

## Accomplishments

- `internal/tui/columns.go`: the wrap-then-join composer. Each side is wrapped to its own width first (a railed row's continuations re-open with its rail, a row's identity rides its first line only), then the sides are paired line by line; a joined row inherits the left row's `kind`/`id`/`run`, so selectability and the cursor marker survive the join. Below the threshold the shipped stacked composition passes through untouched.
- The root's sections are distributed: Measured then Phases in column one, Position then Attention in column two, one blank line between sections and one at each column's end. `recapRootRows` reads `recapColumnGeometry()` once and either joins or returns the byte-identical stacked order.
- One threshold: `twoColumnWidth = 60` (formerly `helpTwoColumnWidth`) and `columnGap` now govern both the help overlay and the recap root — `grep` confirms no other reference to the old name.
- Six 80x24 band goldens were regenerated deliberately and read one by one: two visually distinct columns, the block opening the left column, Position opening the right, Phases under the block, Attention under Position, every row within 80 cells, footers intact. The 45x24 band frames, the four band-free recap goldens and the digest table were left unmoved and are asserted so by digest.
- The join-affected root gates were re-anchored at logical-line resolution rather than weakened: `foldColumns` reads the frame's own two columns back, stitching each wrapped piece with the single space the wrap dropped.
- New integrity gates in Task 2/3: `TestJoinedFrameIntegrity` (width, band alignment, one-wrapped-row-per-joined-line, parity, zero ESC, gap never spent or painted, the marker's column and id, the run card's reach at 80x24 and 45x24, the canary digests) and `TestRecapFoldBoundary` (the boundary at 60/59, the shipped order below it, the stacked tiers' bytes).

## Task Commits

Each task was committed atomically:

1. **Task 1: Two columns at 80x24 — the KPI block beside Position, the rest distributed** (tracer) - `c0e6a4e` (feat)
2. **Task 2: Column integrity — width, marker, selectability and parity gates on the joined frame** - `0744c2d` (test)
3. **Task 3: The boundary held — threshold edges, stacked tiers and the full sweep** - `265f70a` (test)

**Plan metadata:** `(this commit)` (docs: complete plan)

## Files Created/Modified

- `internal/tui/columns.go` — the composer: `columnGeometry`, `columnWidths` (three fifths left, the rest right, spent exactly), `columnRowLines`, `columnLines`, `joinColumns`, `columnPad`, `recapRowAt`
- `internal/tui/columns_test.go` — `TestJoinColumns` (six subtests: wrap-first pairing, no line over the pane, rails on continuations, identity on the first line, a side ending early, blanks) and `TestColumnWidths` (the arithmetic at every tier, the 46/32 split at 80, no split below 60)
- `internal/tui/recap.go` — `recapRootRows` folds when the geometry is available; new `recapRootSections`, `recapRootFold`, `recapColumnGeometry`, `recapPaneWidth`; `recapCardWidth` returns the left column when folded
- `internal/tui/recap_test.go` — the re-anchored root legs, `foldColumns`, `measuredCardClause`, `scrollRecapBand`, `walkKeepsRowsInFrame`, `cellOf`, `sgrPaintsBackground`, `headOrder`, `TestJoinedFrameIntegrity`, `TestRecapFoldBoundary`
- `internal/tui/view.go` — `helpTwoColumnWidth`/`helpColumnGap` renamed to `twoColumnWidth`/`columnGap`, both references in `helpBody` updated
- `internal/render/box.go` — `WrapLine` exported (see deviations)
- `internal/tui/measuredstate_test.go` — `measuredRowMatching` cuts the joined rows to the left column; `measuredCardParts` joins the card's lines (see deviations)
- `internal/tui/testdata/*.golden` — the six 80x24 band frames regenerated

## Decisions Made

- Layout reading recorded above as an assumption: the top band pairs Measured with Position; the alternative reading and the fact that the UAT judges are both in the frontmatter's `key-decisions`.
- Budget: 46/32 at 80 cells, set by the two whole card lines the surviving frame gates assert; the right column's long lines wrap (the route that keeps the annotated progress line unwrapped is unsatisfiable at this budget and was not authorised).
- The right column's styling risk was gated at the byte level: the gap cells must be blank and no SGR sequence across them may set a background attribute.
- Re-anchors were done by reading the frame's own bytes at logical-line resolution, never by relaxing an assertion.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] `render.WrapLine` added to `internal/render/box.go` (not in the plan's file list)**
- **Found during:** Task 1
- **Issue:** The composer must wrap a column's text exactly the way the block primitive wraps a card's interior, or the two would break at different cells and a card's clause and a column's text would disagree about where a break may fall. The block's ladder (`wrapCells`) was unexported.
- **Fix:** Exported `WrapLine(s string, width int) []string` as a one-line wrapper with a doc comment naming it the block primitive's own ladder.
- **Files modified:** `internal/render/box.go`
- **Commit:** `c0e6a4e`

**2. [Rule 2 - Missing critical] The measured-state gates had to read a card inside a column**
- **Found during:** Task 1 (`TestMeasuredLocDispatch` and the card clause gates failed once the fold landed)
- **Issue:** `measuredRowMatching` read joined frame rows, so a card's clause carried the right column's cells between its own words; `measuredCardParts` returned the drawn lines, so a clause that wraps read as two fragments.
- **Fix:** `measuredRowMatching` cuts frame rows to `geo.left` when the root folds; `measuredCardParts` joins the card's lines with the space the wrap dropped. Both are the same logical-line resolution the frame-level gates use.
- **Files modified:** `internal/tui/measuredstate_test.go`
- **Commit:** `c0e6a4e`

**3. [Rule 1 - Premise repair] Scroll-position legs re-anchored onto the documented fall-through**
- **Found during:** Task 1
- **Issue:** `TestViewSwitchState`, `TestRecapRoundTrip` and `TestRecapCursorFollow` assumed the level's cursor path stood below the band's top, so a non-zero offset came from walking down. The fold moves the phase rows into the joined band, so at 80x24 the offset was 0 and the premises failed.
- **Fix:** `scrollRecapBand` — the documented fall-through past the last selectable row (B-1, WINDOWS #36) — gives the band a scroll position that is non-zero at every tier and cannot pass vacuously. `TestRecapCursorFollow`'s walk now takes that scroll and then steps to the phase, so its snapshot is the state the descent actually leaves from.
- **Commit:** `c0e6a4e`

**4. [Rule 1] `TestRecapWrapFollow`'s 80-cell tall-row tier removed**
- **Found during:** Task 1
- **Issue:** Above the threshold the composer pre-wraps every row, so no joined row is taller than one line and the tall-row property is vacuous at 80.
- **Fix:** The loop now runs at 45 and 30 with the reason written in; the property itself is asserted in `columns_test.go`, where the composer is tested directly.
- **Commit:** `c0e6a4e`

### Prediction versus observation (no change made)

The plan named four re-anchors. Three were needed and are named below; **two of the planned ones were already satisfied as written and were deliberately left untouched**:

- `TestRecapKPIRules`' ordering root leg passes as written: the fold keeps each asserted phrase whole inside one wrapped line of the right column, so the index order survives.
- `TestRecapKPIAnnotation`'s dim-register subtest passes as written: each annotation stays inside a single wrapped line at the right column's width.

They are recorded here rather than "re-anchored" so the record matches what was observed.

## The re-anchor set (Task 1 step 5)

The whole set, as the plan requires it named:

- `TestRecapKPIAnnotation` — the diverging/agreeing containment and the one-row diff, now read through `foldColumns` at logical-line resolution (the diverging progress line occupies more frame rows than the agreeing one, so the comparison stitches the right column's rows rather than indexing flat frame rows); the kpi-clear subtest re-anchored to `clearModel`'s right column.
- `TestRecapKPILevels`' zeroed-total root leg — containment of `- verification: 0 gaps, 0 human checkpoints` on the joined right column.
- `TestRecapKPIRules`' ordering root leg — **satisfied as written** (see above).
- `TestTornKeepsLastGood`'s structural-problem subtest — the `parse problems: 1 (0 high, 0 medium, 1 low)` statement is asserted on the stitched right column, with the no-badge assertion (footer read, width-independent) kept as it was.
- Plus the two gates the sweep found on the same surface: `TestRecapMeasuredPosition`'s frame subtest and `TestGoldenRecapMeasured`'s 80x24 want fragments, re-anchored to the left column's whole card lines.

## The sweep, and what it found satisfied

The sweep was run as the plan states it: every `strings.Contains/Index/HasPrefix/HasSuffix/Count` hit across `recap_test.go`, `golden_test.go` and `measuredstate_test.go`, plus every golden want-fragment list and every rendered-string equality; each hit's frame width resolved from its model's own construction; only frames at or above the shared threshold kept (the fold boundary); each asserted section mapped to its column and its literal compared against that column's budget.

Satisfied and deliberately not re-anchored, as the plan lists them: `TestTornKeepsLastGood`'s other subtests (byte equality of a pair and footer reads); `TestViewSwitchState` (headings, the 23-cell derived progress line, phase-row glyphs, the 22-cell blocker bullet, the breadcrumb band); `TestRecapEmptyState` (state bodies and headings); `TestGoldenRecapRoot` (regenerated by design, its remaining fragments 20 cells and under); `TestGoldenRecapMeasured`'s 45x24 leg (below the threshold); `TestRecapMeasuredPosition`'s already-pinned order tail; `TestProvenanceMarkers` (left-column cards, frame-wide count unchanged); the phase-page and digest-table legs of `TestRecapKPILevels` and `TestRecapKPIRules`; `TestRecapRootReachability` (shape-independent, now re-run at 80x24 by Task 2); `TestMeasuredLineShape`; `TestGoldenRecapMeasuredBuild`; `TestBuildOutputPage` and `TestBuildPageNavigation`; `TestRecapPhaseBody`, `TestRecapPlanPage`, `TestRecapPlanPageFallsBack`; `TestRecapRoundTrip`; `TestRecapLifetime` and `TestRecapReanchor`; `TestRecapFreshness`; `TestRecapNoPan`, `TestRecapWrapFollow` and `TestRecapCursorFollow` (offset and cursor state, no rendered-frame substring); all of `golden_test.go` (log frames only); the measured-state literal set in `measuredstate_test.go` (7-38 cells, all landing in the left column); `keys_test.go` and `live_test.go`; and the integration literals in `test/readonly_test.go` and `test/orphan_test.go`.

## Plugins, canaries and the exact unmoved set

Task 1's regeneration touched exactly six files (`git diff --stat 9ee3d73..HEAD -- internal/tui/testdata/`): the six 80x24 band goldens. Everything else in `testdata/` is byte-identical, and Task 2/3 assert it by digest: the four band-free recap goldens (`golden-recap-empty-80x24`, `golden-recap-phase-80x24`, `golden-recap-plan-80x24`, `golden-buildoutput-80x24`), the two 45x24 band frames (`golden-recap-measured-45x24`, `golden-recap-kpi-phase-45x24`) and the log's `compact-30x10`. The `TestRecapKPIRules` digest table is unmoved and still passes; it is not duplicated in the new gates, so the two cannot disagree.

## Issues Encountered

- **The gap-background instrument needed a second reading.** `ansi.Cut` legitimately carries zero-width SGR pairs of the cells it borders, so comparing the cut to the gap's spaces byte-for-byte failed on frames that were correct. The gate now reads the coloured gap twice: the visible cells (SGR stripped) must be the gap, and no sequence across it may set a background attribute (`sgrPaintsBackground`). That is the actual prohibition — the design paints no background anywhere.
- **A stacked body row may be wider than the pane.** `TestRecapFoldBoundary`'s first draft asserted every body row fits at 59 cells and failed on the 102-cell blocker bullet: below the threshold the rows are logical lines and the viewport soft-wraps them (D-04), so the width contract there is the frame's. Above the threshold the composer's own wrap makes it the row's, which `TestJoinedFrameIntegrity` asserts. The asymmetry is written into both gates.
- **At 30x10 the band does not open on the block.** Ten rows cannot show the block and the cursor's phase row at once, so the follow scrolls the band to the row the cursor needs. The 30x10 leg therefore asserts the block's position on the body rather than on the frame — the shipped behaviour, not a fold artefact.
- **Task 2's `columns_test.go` needed no change.** The plan listed it in the task's files; `TestJoinColumns` and `TestColumnWidths` already gate the composer's properties at the unit level, so the joined-frame work went into `recap_test.go` alone. Recorded rather than padded with a duplicate gate.

## User Setup Required

None - no external service configuration required. No new dependency, no environment variable and no clock read at render time (the frozen ages are the shared fixed clock's).

## Threat Flags

| Flag | File | Description |
|------|------|-------------|
| threat_flag: none | — | No new network, auth, file-access or schema surface. The composer is pure and the gates are assertions; the fold adds cells to a frame, never a read or a write. |

## Next Phase Readiness

- The layout clause of G-05-1 is implemented and gated; the remaining judgment is the UAT's reading of "Position on the second row of the other" (D5 above, `human_judgment: true`).
- `go test ./... -count=1` is green (including `test` — the integration package, 72.9s) and `go vet ./...` is clean.
- The stacked path is the shipped fallback below 60 cells and is byte-frozen; a future change to the fold's budget must move the digest lists in `TestJoinedFrameIntegrity` and `TestRecapFoldBoundary` deliberately, which is the point of recording them.

## Known Stubs

None — no placeholder, no hardcoded empty value flowing to the UI, and no skipped test or unrun verify in this plan (all three tasks' automated verify sets were run green).

---
*Phase: 05-measured-kpis-hardening*
*Completed: 2026-09-15*

## Self-Check: PASSED

- FOUND: `.planning/phases/05-measured-kpis-hardening/05-12-SUMMARY.md`
- FOUND: `c0e6a4e` (Task 1 — two-column composer and the fold at the root)
- FOUND: `0744c2d` (Task 2 — joined-frame integrity gates)
- FOUND: `265f70a` (Task 3 — fold boundary and the unmoved canaries)
