---
phase: quick-260916-il5
plan: 01
subsystem: tui
tags: [mouse, pointer, double-click, wheel, kpi-groups, plan-page, fact-grid, column-split, golden-fixtures]

requires:
  - phase: 04-recap-dashboard-derived-kpis
    provides: the sectioned root, the derived model and the recap's single publish path
  - phase: 05-measured-kpis-hardening
    provides: the measured KPI rows and the 45x24 stacked tier's fold contract
  - phase: quick-260916-bej
    provides: the block model — per-block viewports, the focus cycle, the placement and its starts table — that the pointer is hit-tested against

provides:
  - "internal/tui/mouse.go — the one owner of pointer behavior: the hit test over the standing placement's rects, the log's line-to-commit mapping, the synthesized double click and the wheel routing"
  - "MouseModeCellMotion wired through View(): presses, releases and the wheel, with hover traffic refused by the mode itself"
  - "recapKPIGroups — the KPI figure-group boundary as a model fact, with recapKPIRows as its flattening and the blank separator row gone"
  - "recapBlockSpec.pair + recapBlockContent's per-pair, content-driven degrade; columnWidthsSplit in columns.go; recapDependencies' joined fact row"

affects: [recap-ui, mouse-input, golden-fixtures]

actuals:
  tokens: 24698    # chars/4 over the realized diff (98,792 chars across the three commits' code and fixtures)
  tasks: 3
  commits: 3       # measured: git rev-list --count 6af8bb2..HEAD
  plan_head_before: 6af8bb2a4ebd1b9a7ba1d2ecffd7f8cc46052d32

tech-stack:
  added: []
  patterns:
    - "One pointer path: mouse.go hit-tests the STANDING placement (the frame on screen), maps a log body row through rowSet.commitAtRow, and routes the wheel to the block under the pointer — no handler mutates anything but focus, cursor, selection and a block's own viewport"
    - "The double click is synthesized, not read: bubbletea v2 reports no click count, so a named window over the model's existing clock seam (m.now) pairs two presses on the same cell and resets on use, which is what lets tests plant the clock instead of sleeping"
    - "A grid cell is a block's own shape (recapBlockSpec.pair): the decision to seat a pair on one line is made in recapBlockContent — the one place the interior is known — and degrades per pair and content-driven, never as a mode the block drops into"
    - "The starts table keeps one entry per row whatever form a pair took, so the follow (forwards) and the hit test (backwards, recapRowAtLine) keep one line-to-row mapping"

key-files:
  created:
    - internal/tui/mouse.go
    - internal/tui/mouse_test.go
  modified:
    - .claude/CLAUDE.md
    - internal/tui/view.go
    - internal/tui/model.go
    - internal/tui/recap.go
    - internal/tui/recap_layout.go
    - internal/tui/columns.go
    - internal/tui/recap_test.go
    - internal/tui/measuredstate_test.go
    - internal/tui/testdata/golden-recap-measured-80x24.golden
    - internal/tui/testdata/golden-recap-measured-build-80x24.golden
    - internal/tui/testdata/golden-recap-plan-80x24.golden

key-decisions:
  - "A click inside a block but on a row of its chrome (a rule, a filler, a line past the content) is a hit for the block and selects nothing: the plan's rule is that such a row is a no-op BEYOND the focus move, so the rect hit focuses and only a click outside every rect is a miss"
  - "recapHit distinguishes 'no block at all' from 'block hit on chrome' by returning (block, zero row, true) for the latter — the head band and the card band stay full misses because they hold no block's rect, which is what 'focuses the block under the pointer' requires"
  - "The KPI figure-group boundary is recapKPIGroups (a model fact), not the blank line the rows used to carry; recapKPIRows is its flattening, so every test that read the separator now reads the grouping"
  - "The grid's gap is ONE cell (recapFactGap), documented as not the page's columnGap: a paired facts row is a table's two cells, not the page's two columns, and at 80 the fixture's joined dependencies (24) plus the autonomy fact (17) spend the interior's 42 exactly"
  - "columnWidthsSplit is the 3/5 arithmetic without the page's fold, and columnWidths is now the fold check plus a call to it, so the split exists once — columns.go's header refuses a second computation, and a copy under the block composer is exactly the drift it names"
  - "The absent facts are the long ones (`wave: not declared` cannot seat in the split's 17-cell right cell), so a plan with no wave/autonomy draws four facts one per line — the block's own content-driven degrade, asserted as a shape rather than assumed"

requirements-completed: [RECAP-02, KPI-01, KPI-06]

coverage:
  - id: D1
    description: "Every screen answers the mouse: a click on the log moves the cursor to the clicked line, a click on a recap level focuses the block under the pointer and selects the row where recapSelectable allows, a second click inside the window is the view's Enter, and the wheel scrolls what is under the pointer — while a pane with no mouse and every key binding lose nothing"
    requirement: "RECAP-02"
    verification:
      - kind: unit
        ref: "internal/tui/mouse_test.go#TestMouseReportsCellMotion, #TestMouseLogClick, #TestMouseRecapClick, #TestMouseRecapDoubleClick, #TestMouseWheel, #TestMouseStackedTier, #TestMouseGuards, #TestMouseLeavesTheTreeAlone"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapKeys*, the log and recap key suites, unmodified"
        status: pass
    human_judgment: false
  - id: D2
    description: "The KPI block's figure groups abut with no blank separator row, and the group boundary survives as the model fact recapKPIGroups that recapKPIRows flattens"
    requirement: "KPI-01"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapKPIRules, #TestGoldenRecapMeasured, #TestRecapMeasuredPosition"
        status: pass
      - kind: unit
        ref: "internal/tui/measuredstate_test.go via the measuredCardContent boundary"
        status: pass
    human_judgment: false
  - id: D3
    description: "The plan page's Execution block lays its four facts two across when the box admits the pair and one per line when it does not, never truncating; the join is one fact row and the old bullets and indent are gone"
    requirement: "KPI-06"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPlanPage (the two-across pin, the 64-cell degrade pin, the absent-value legs), #TestGoldenRecapPlan"
        status: pass
    human_judgment: false
  - id: D4
    description: "How the mouse reads in a real herdr pane — the click, the double click and the wheel on the three recap surfaces and the log"
    requirement: "RECAP-02"
    verification: []
    human_judgment: true
    rationale: "The Update-level tests prove the state transitions; whether the pointer feels right in the pane it serves is Laurent's read"

duration: ~20m
completed: 2026-09-16
status: complete
---

# Quick 260916-il5: Design polish round 2 Summary

**The app answers the mouse on every screen through one pointer path, the KPI block's figure groups abut with the grouping kept as a model fact, and the plan page's Execution box lays its four facts two across — with three goldens regenerated and every log-side digest unmoved.**

## Performance

- **Duration:** ~20m across the three task commits (plan handed off 13:34, last task commit 13:54, local 2026-09-16)
- **Started:** 2026-09-16 13:34 (the planner's commit of `260916-il5-PLAN.md`)
- **Completed:** 2026-09-16 13:55
- **Tasks:** 3
- **Files changed:** 13 unique across the three commits (1,432 insertions, 131 deletions), three of them goldens

## Accomplishments

- **The mouse works end to end through one owner (task 1).** `internal/tui/mouse.go` holds every pointer path: `recapHit` walks the standing placement's rects and turns the cell into a block and a `recapRow` through `recapBlockContentLine` + `recapRowAtLine`; `recapClick` moves the focus and, where `recapSelectable` allows, the selection; the log's click goes through `rowSet.commitAtRow` into the existing `m.land`; the wheel scrolls the block under the pointer (or the log viewport) through the block's own viewport, and the double click is synthesized from a named window over `m.now` and replays the view's Enter. `View()` sets `tea.MouseModeCellMotion`, so presses, releases and the wheel are reported and hover traffic is refused by the mode itself. Two `.claude/CLAUDE.md` sites are re-aimed: the Interaction constraint loses its old mouse clause, and the "What NOT to Use" row survives aimed at all-motion reporting instead.
- **The KPI block's figure groups abut (task 2).** `recapKPIRows` no longer interleaves a blank separator; `recapKPIGroups` is the boundary's owner and `recapKPIRows` is its flattening. The helpers that read the blank line as a card boundary (`measuredCardContent`, `measuredRowMatching`, `measuredCardClause`/`measuredCardLines`) now take the model and read the grouping, so no card can absorb its neighbour — and the adjacency pins assert the boundary structurally (the row above the git figure is non-blank; the block's rows are exactly its groups concatenated).
- **The Execution block uses its box (task 3).** `columnWidthsSplit` states the 3/5 split once in `columns.go` (with `columnWidths` reduced to the fold check plus a call to it); `recapBlockSpec.pair` declares a block's rows a grid; `recapBlockContent` makes the seating decision where the interior is known and degrades per pair; `recapPlanExecution` composes four unindented facts with the dependency list joined on its one row (`recapDependencies`, `none` when empty). At 80x24 the fixture draws two lines with the right fact at the same cell on both; at 64x24 the dependency fact no longer seats and the pair degrades while status/wave still share a line.

## Task Commits

1. **Task 1: Faire marcher la souris** — `14d59b8` (feat; `mouse.go`, `mouse_test.go`, the `View()` mode, `recapBlockContentLine`/`recapRowAtLine`, the two CLAUDE.md sites)
2. **Task 2: Le bloc KPI sans séparateur** — `5282665` (refactor; `recapKPIGroups`, the helper re-aims, the two measured goldens)
3. **Task 3: La grille de faits du plan** — `2a592a9` (feat; `columnWidthsSplit`, the pairing flag, `recapPlanExecution`, the plan golden and both digest tables)

The plan file, this SUMMARY and `STATE.md` stay uncommitted by design: the orchestrator's docs commit carries them.

## Files Created/Modified

- `internal/tui/mouse.go` — **created** (318 lines): `updateMouseClick`/`updateMouseWheel`/`updateMouseMotion`, `recapHit`, `recapClick`, `logClick`, the double-click tracker and the wheel routing.
- `internal/tui/mouse_test.go` — **created** (579 lines, 17 subtests): the Update-level proofs, with `mouseRowCell` deriving a row's cell from the placement's own geometry rather than a restated count.
- `internal/tui/recap_layout.go` — `recapBlockContentLine` and `recapRowAtLine` (task 1), the `pair` flag, `recapFactGap` and the pairing walk (task 3).
- `internal/tui/view.go`, `model.go` — `tea.MouseModeCellMotion` in `View()`, the mouse messages routed in `Update` before the mode ladder, `bodyTop()` as the band predicate the hit test reads.
- `internal/tui/recap.go` — `recapKPIGroups`/`recapKPIRows` (task 2); `recapPlanExecution` as four facts, `recapDependencies`, `pair: true` on the Execution spec (task 3).
- `internal/tui/columns.go` — `columnWidthsSplit`, with `columnWidths` reduced to the fold plus a call.
- `internal/tui/recap_test.go`, `measuredstate_test.go` — the boundary helper re-aims, the adjacency pins, the two new two-up pins, `drawnBlockLines`/`drawnCellColumn`, the digest tables.
- `internal/tui/testdata/` — `golden-recap-measured-80x24`, `golden-recap-measured-build-80x24` (task 2), `golden-recap-plan-80x24` (task 3).
- `.claude/CLAUDE.md` — the Interaction constraint and the mouse row re-aimed.

## Measured Evidence

| Quantity | Value | Source |
|---|---|---|
| Golden audit, task 1 | none moved | the Task 1 verify block |
| Golden audit, task 2 | the two measured frames — nothing else | `git diff --name-only -- internal/tui/testdata/` at task 2 |
| Golden audit, task 3 | `internal/tui/testdata/golden-recap-plan-80x24.golden` — nothing else | the Task 3 gate `test "$_moved" = "internal/tui/testdata/golden-recap-plan-80x24.golden"` |
| Plan digest (both tables) | `d7fec9058907e5c2d742823441bdf8343db51b25a748989f2a4080161a1a1adb` | `recap_test.go:1662`, `:3284` |
| 45x24 measured digest (unchanged) | `9868fe0806dcc301b880180dacbd4a088f10dddd061f13270f43da23cd4499b2` | `recap_test.go:1674`, `:1779` |
| Log canary (untouched) | `compact-30x10.golden` `4cdc4161…`, `compact-44x20.golden` `ed53473c…` | `recap_test.go:1785`, `:3268`–`:3269` |
| Two-across arithmetic | interior 42, cells 24 and 17, gap 1; `depends_on` (24) + `autonomous` (17) spend it exactly | the Task 3 pin `drawnCellColumn(lines[1], "autonomous: false") == 25` |
| Mouse subtests | 17 passed | `go test ./internal/tui/ -run TestMouse -count=1 -v` |
| Colour is a pure overlay | `TestGoldenColourOverlay` green with the two moved frames | `go test ./internal/tui/ -run TestGoldenColourOverlay -count=1` |
| CLAUDE.md gate | `MouseModeCellMotion` present and the old mouse clause gone from the file (0 matches, case-insensitive) | the Task 1 gate, run over `.claude/CLAUDE.md` |
| `gofmt` | clean over the four task-3 files | `gofmt -l` empty |
| Full suite | `ok` for all 8 packages + `test` 71.850s | `go test ./... -count=1` |

## Deviations from Plan

**1. [Plan-internal — Task 2] Two of the three goldens the plan named moved; the 45x24 measured frame did not**

- **Found during:** Task 2, auditing `git diff --name-only -- internal/tui/testdata/` after the scoped regeneration.
- **Issue:** The plan's Task 2 expected three goldens to move and both 45x24 digest entries to be re-recorded. Only `golden-recap-measured-80x24` and `golden-recap-measured-build-80x24` moved: at 45x24 the KPI block's interior window is the block's first two drawn lines (`h=4`, `contentWindow=2`), and the separator the task removed was the fourth line the block drew — so the frozen bytes never contained it. A throwaway probe confirmed the geometry (`group 0` 2 rows, `group 1` 2 rows, `starts` `0,1,3,5`); the probe was deleted.
- **Fix:** No digest was re-recorded, because re-recording an unchanged hash is a fabricated audit trail. Both 45x24 entries carry an explicit "Round 2's reason (kept, not moved)" comment naming the geometry, and `TestGoldenRecapMeasured`'s doc comment records that the 45x24 bytes are the same frame with and without the separator. The unmoved digest is evidence the change stayed inside the frames it meant to move.
- **Files modified:** `internal/tui/recap_test.go` (the two digest tables and the test's doc comment); the golden itself untouched.
- **Committed in:** `5282665`

**2. [Rule 1 - Bug — Task 1] A click on a block's chrome was a full miss**

- **Found during:** Task 1, driving `TestMouseRecapClick`'s chrome-row leg.
- **Issue:** `recapHit` returned `false` for any local row that was not inside the block's content window, so a click on a block's rule, its filler or a line past its content moved nothing — while the plan's rule is that such a row is a no-op *beyond the focus move*, and the `<done>` criterion says the click "focuses the block under the pointer". A rect hit is a rect hit whatever row of the rect it landed on.
- **Fix:** `recapHit` returns `(block, recapRow{}, true)` for a rect hit on a chrome row and `false` only when no block's rect contains the cell (which is what keeps the head band and the card band, which hold no rect, inert). `recapClick` already handled the empty row id, so only the hit test and three doc comments changed.
- **Files modified:** `internal/tui/mouse.go` (`recapHit`, `updateMouseClick` and `recapClick` doc comments).
- **Committed in:** `14d59b8`

**3. [Rule 3 - Blocking — Task 3] `TestRecapCursorFollow`'s walk scrolled a block whose content now fits**

- **Found during:** the full package run after task 3.
- **Issue:** The walk left the plan page scrolled by pressing the scroll key twice on the block the page opens on — the Execution block. The two-across grid takes that block's four facts from four lines to two, which at the 80x10 tier is exactly its window (`h=4`, `vpH=2`), so the offset stayed 0 and the test's own "the plan page sits at offset 0, so its restore assertion would be vacuous" guard fired at all three widths.
- **Fix:** The walk moves the focus, through the Tab cycle (`focusBlock`, key-driven), onto the must-haves block first — its five `none` rows overflow the window at 80, 45 and 30 alike, so the level is still left scrolled and the restore assertion keeps its subject. The intent (a level left at a state its own default is not) is unchanged; only the block that carries the scroll moved.
- **Files modified:** `internal/tui/recap_test.go` (`TestRecapCursorFollow`'s walk).
- **Committed in:** `2a592a9`

## Windows Ledger

No entry appended. The three deviations above are none of the ledger's four recording triggers — no stub, no skipped test, no unrun `<verify>` — and none of them leaves a defect in the delivered artifact: 1 is a plan prediction that reality corrected in the safe direction, 2 and 3 are fixes landed in their own commits. Recording them as `open` defects would gate `/gsd-ship` on work that is done.

## Self-Check

- `internal/tui/mouse.go` FOUND
- `internal/tui/mouse_test.go` FOUND
- `internal/tui/testdata/golden-recap-plan-80x24.golden` FOUND
- `14d59b8` FOUND
- `5282665` FOUND
- `2a592a9` FOUND

## Self-Check: PASSED
