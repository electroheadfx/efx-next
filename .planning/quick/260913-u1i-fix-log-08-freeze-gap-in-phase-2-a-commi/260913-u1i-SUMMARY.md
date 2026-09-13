---
phase: quick-260913-u1i
plan: 01
subsystem: ui
tags: [bubbletea, viewport, scroll, live-log, regression-test]

# Dependency graph
requires:
  - phase: 02-live-log-view
    provides: setWindow's arrival reconciliation, the freeze discipline (D-02), the prepended/rowForCommit helpers and the frozenModel fixture
provides:
  - setWindow compensates a frozen arrival by the rows the prepended commits added
  - TestFrozen asserts the rendered band byte-identical across a frozen arrival, not the offset/anchor proxies
affects: [02-live-log-view verification, LOG-08, future live-view work]

actuals:
  tokens: 1758    # chars/4 over the realized diff (7033 chars, ec4cecde..1785547) — plan estimate was 45000 at low confidence
  tasks: 2
  commits: 2
  plan_head_before: ec4cecdebaf0706b597d26159de21e07dee828e0

tech-stack:
  added: []
  patterns:
    - "Freeze compensation by row delta: the frozen offset advances by rowForCommit(arrived), never by the commit count"

key-files:
  created: []
  modified:
    - internal/tui/model.go
    - internal/tui/live_test.go

key-decisions:
  - "RED evidence before the fix: TestFrozen/a frozen arrival leaves the band byte-identical reported `the compensated offset = 3, want 5 (3 + the two prepended rows)`; successive arrivals reported `the offset = 3, want 6 (5 + 1)`; the raccord subtest reported `the offset = 3, want 6 (3 + the merge commit's row + its raccord row + the second commit)`. The offset stayed numerically 3 while two rows were prepended, so the band's top row had moved from h0003 to h0001 by construction."
  - "Compensation arithmetic: shift = m.rows.rowForCommit(arrived) — the new row index of the first previously-loaded commit (the old head) — applied as m.vp.SetYOffset(prevOffset + shift) when arrived > 0 and !atTop(prevOffset). Rows, not commits, so a prepended merge commit's raccord lines are counted; a non-positive shift (no head in the region, empty region) is a no-op."
  - "prevOffset is captured beside prev := m.win.Commits, before the window is adopted, so it is the same value observeArrival tests the freeze against and no SetYOffset can have moved it."
  - "The offset stays the whole freeze state (D-02): no second flag, and newCount is not cleared by the compensation."

patterns-established:
  - "Frozen-arrival regression net: capture m.body() before the arrival and require slices.Equal after it, with the offset asserted only as arithmetic (3 -> 5, or 3 -> 6 with a raccord)."

requirements-completed: [LOG-08]

coverage:
  - id: D1
    description: "A commit arriving while the reader sits at a non-zero offset leaves the rendered body band byte-identical (offset 3 -> 5, top row h0003, anchor h0003, +2 new)"
    requirement: LOG-08
    verification:
      - kind: unit
        ref: "internal/tui/live_test.go#TestFrozen/a frozen arrival leaves the band byte-identical"
        status: pass
    human_judgment: false
  - id: D2
    description: "A prepend carrying a graph continuation row is compensated by rows, not commits (offset 3 -> 6)"
    requirement: LOG-08
    verification:
      - kind: unit
        ref: "internal/tui/live_test.go#TestFrozen/a prepend carrying a raccord row is compensated by rows"
        status: pass
    human_judgment: false
  - id: D3
    description: "At offset 0 an arrival still rides the view: offset stays 0, the marker drifts to the new head row, no counter appears"
    requirement: LOG-08
    verification:
      - kind: unit
        ref: "internal/tui/live_test.go#TestFollowTop/an arrival at the top rides the view"
        status: pass
    human_judgment: false

duration: 2min
completed: 2026-09-13
status: complete
---

# Quick 260913-u1i: Fix LOG-08's freeze gap Summary

**A frozen arrival now advances the viewport offset by the prepended rows (`rowForCommit(arrived)`), keeping the reader's band byte-identical; TestFrozen proves it with `slices.Equal(m.body())` instead of the offset/anchor proxies that stayed true while the band slid.**

## Performance

- **Duration:** 2 min
- **Started:** 2026-09-13T19:43:07Z
- **Completed:** 2026-09-13T19:45:21Z
- **Tasks:** 2/2
- **Files modified:** 2

## Accomplishments

- Closed the one failing Phase-2 must-have: the verifier's overlay probe at 80x6 (frozen offset 3, cursor `h0003`, two commits prepended) now leaves the top row on `h0003` — offset 5, anchor `h0003`, `+2 new` — instead of sliding to `h0001`.
- Replaced TestFrozen's offset/anchor proxies with rendered-band byte-identity (`before := m.body()` → arrival → `slices.Equal(before, m.body())`), the assertion class that can actually see this defect; shown failing (RED) before the fix.
- Pinned the row-vs-commit distinction: a prepended commit carrying one `|\` raccord row shifts the band by 3, not 2, so a compensation counting commits would leave the reader one row off.
- Kept follow-at-top (D-02) and the counter arithmetic untouched: at offset 0 nothing is compensated, and the ref-only arrival moves neither counter nor offset.

## Task Commits

Each task was committed atomically:

1. **Task 1 (RED): rewrite TestFrozen to assert the rendered band** - `3397aa0` (test)
2. **Task 2 (GREEN): compensate the frozen offset by the prepended rows in setWindow** - `1785547` (fix)

_Plan metadata commit is handled by the orchestrator — docs artifacts are not committed here._

## Files Created/Modified

- `internal/tui/model.go` - `setWindow` now captures `prevOffset := m.vp.YOffset()` beside `prev`, and after `syncBody` (before `followCursor`) applies `m.vp.SetYOffset(prevOffset + m.rows.rowForCommit(arrived))` when `arrived > 0 && !atTop(prevOffset)` with a positive shift; the doc comment names the compensation.
- `internal/tui/live_test.go` - TestFrozen's first subtest renamed and rewritten around band byte-identity; successive-arrival arithmetics corrected (offset 6); ref-change subtest gained an offset assertion; new raccord subtest added.

## Decisions Made

- **RED evidence (before the fix, `go test ./internal/tui/ -run TestFrozen -count=1 -v`):**
  ```
  === RUN   TestFrozen/a_frozen_arrival_leaves_the_band_byte-identical
      live_test.go:155: the compensated offset = 3, want 5 (3 + the two prepended rows)
  === RUN   TestFrozen/successive_arrivals_accumulate
      live_test.go:180: after a second prepended commit the offset = 3, want 6 (5 + 1)
  === RUN   TestFrozen/a_pure_ref_change_adds_nothing
  === RUN   TestFrozen/a_prepend_carrying_a_raccord_row_is_compensated_by_rows
      live_test.go:218: the offset = 3, want 6 (3 + the merge commit's row + its raccord row + the second commit)
  --- FAIL: TestFrozen (0.00s)
  ```
  The offset stayed numerically 3 (`SetContentLines` preserves and clamps it) while two rows were prepended, so the band's top row had moved from `h0003` to `h0001` by construction. GREEN after the fix: all four subtests pass.
- **Compensation arithmetic:** shift = `m.rows.rowForCommit(arrived)` — the new row index of the first previously-loaded commit (the old head) — applied as `m.vp.SetYOffset(prevOffset + shift)`. It is the row form, not the commit count `arrived`, so a prepended merge commit's `|\` lines are counted. A non-positive shift (no head in the region, an empty region) is a no-op, keeping the arithmetic total (T-Q01).
- **Read the offset once, before the window is adopted:** `prevOffset` is captured beside `prev := m.win.Commits`, the same value `observeArrival` tests the freeze against, so the compensation cannot read a number a `SetYOffset` has already moved.
- **No second freeze flag, no new counter write:** the offset remains the whole freeze state (D-02); the compensation runs before `followCursor`, which then finds the cursor's row inside the band and does nothing.

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None.

## Known Stubs

None.

## Threat Flags

None - the change moves the viewport's scroll number only; no new input, string, error value or git byte can enter the frame. T-Q01 and T-Q03's mitigations are the rendered-band byte-identity assertions (frozen and raccord cases) plus the full suite under `-race`.

## Verification

- `go test ./internal/tui/ -run 'TestFrozen|TestFollowTop|TestClearCounter|TestNewCount|TestJumpToNew|TestCursorAnchor|TestPrependGrowth|TestGolden' -count=1 -v` — pass, no `--- FAIL`.
- `go test ./internal/tui/ -count=1 -race` — pass, no `DATA RACE`.
- `go test ./... -count=1` — all packages pass (incl. `test`, `follow`, `watch`).
- `git status --porcelain -- internal/tui/testdata/` — empty: no golden fixture regenerated, `-update` never run.
- `go vet ./...` — clean.
- `git log --oneline -2` — `3397aa0` (test, RED) then `1785547` (fix, GREEN), the regression net shown failing before it was made to pass.

## Next Phase Readiness

- LOG-08's freeze clause is closed; the phase's per-plan tests and the whole repository suite are green.
- Phase 02's re-verification can rely on `TestFrozen` as the freeze regression net.

---
*Quick task: 260913-u1i*
*Completed: 2026-09-13*

## Self-Check: PASSED

- FOUND: .planning/quick/260913-u1i-fix-log-08-freeze-gap-in-phase-2-a-commi/260913-u1i-SUMMARY.md
- FOUND: 3397aa0 (Task 1, test RED)
- FOUND: 1785547 (Task 2, fix GREEN)
- `git status --porcelain -- internal/tui/` empty: both task commits are complete, working tree clean for the changed package.
