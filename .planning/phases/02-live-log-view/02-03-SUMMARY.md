---
phase: 02-live-log-view
plan: 03
subsystem: ui
tags: [bubbletea, viewport, spinner, cursor, paging, incremental-load, golden-frames, tdd]

# Dependency graph
requires:
  - phase: 02-live-log-view (plan 01)
    provides: the Log view scaffold, the golden-frame harness with -update, the guard branch, and the help overlay
  - phase: 02-live-log-view (plan 02)
    provides: follow.SetLimit / ForceRefresh, the argv-only search seam, and the repaired graph alphabet the raccord rows are drawn from
  - phase: 01-core-pipeline
    provides: the bounded window pipeline (git.Extract, log.ParseWindow), the sanitized log.Commit/Window model, and the follower's generation-guarded emissions
provides:
  - "the commit-indexed row model (`rowSet`, `buildRows`, `commitAtRow`, `moveCursor`, `pageSize`, `clampCommit`) — the cursor never indexes a row"
  - "the sizing/fill arithmetic (`paneRows`, `initialBudget`, `grownBudget`, `needsFillRequest`, `needsFilling`, `prepended`, `grownForPrepends`, `reanchor`)"
  - "the viewport-backed body, cursor-following vertical motion, and the one-in-flight load lifecycle in `internal/tui`"
  - "the trailing status row (`loading...` + spinner, `end of history`) and the `HEAD not loaded - r refreshes` footer state"
affects: [02-04, 02-05, 02-06, internal/tui, internal/follow]

# Actuals (#2632) — pairs with the plan's `estimate` (52000 tokens / 3 tasks) to calibrate future estimates.
actuals:
  tokens: 24142
  tasks: 3
  commits: 5

plan_head_before: 411684f60b934f5b810b483b358d716699c508f8

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Commit-indexed cursor: raccord rows exist only in the row set's row↔commit translation; no navigation target or action is computed from a row index"
    - "Estimate-then-grow extraction: the budget starts at half again the pane band and doubles on underfill, is monotonically non-decreasing, and grows by the prepend count so no refresh can discard a loaded commit"
    - "The load request is a tea.Cmd only in name: requestLoad returns the spinner's Tick while launching ForceRefresh on a fresh goroutine, because the emit closure sends on an unbuffered channel"
    - "Data-diff gate on arrival: rows and labels are rebuilt only when sameWindowData sees a change, so an unchanged window leaves the frame byte-identical (Pitfall 4)"
    - "Spinner armed once per loading transition: spinner.TickMsg returns nil and never re-arms when loading is false, so an idle view produces no wake-ups"

key-files:
  created:
    - internal/tui/row.go
    - internal/tui/row_test.go
    - internal/tui/layout.go
    - internal/tui/layout_test.go
  modified:
    - internal/tui/model.go
    - internal/tui/view.go
    - internal/tui/model_test.go
    - internal/tui/golden_test.go
    - internal/tui/testdata/live-log-80x24.golden
    - internal/tui/testdata/live-log-24x4.golden

key-decisions:
  - "`needsFillRequest` (history continues, no load in flight, cap has room) is the shared gate; `needsFilling` adds the underfill question on top. The plan's literal `G` composition `!rootReached && needsFilling` can never fire when the pane is full, so the cursor-at-the-bottom auto-load consults the gate directly and the two paths cannot disagree about the cap or liveness"
  - "`rootReached = len(win.Commits) < m.budget` is computed BEFORE the prepend growth, so a full window that gains leading commits is not mistaken for the root of history"
  - "The extraction budget that actually ran is what a window's length is compared against: `ensureBudget` floors the model's budget at the follower's own `opts.Limit`, and `m.limit` (mu-guarded, like the follower's group) carries the grown budget into `startFollower` so an `r` refresh cannot shrink the region (D-09)"
  - "`requestLoad` returns `m.spin.Tick` and is the only place the tick chain starts; the `spinner.TickMsg` arm returns nil and does not re-arm when `!m.loading`, so `end of history` and an idle view cost zero wake-ups"
  - "The trailing status row is one more content line, not a reserved band: when it appears it shifts the last commit row up by one, and the viewport's height is `H − 1 − (banner ? 1 : 0)` clamped to 1"
  - "`followCursor` is the only writer of `YOffset` on motion: movement keys go through `updateKey`'s one-owner switch and never reach `viewport.Update`, so raccord rows never become selectable and the cursor cannot desync from the scroll position (Pitfall 8)"
  - "The 80x24 frame cuts tail-of-row content at the pane edge, so the golden test asserts the short hashes on the frame and the author label on the assembled row — the row is whole, the cut is the viewport's"

patterns-established:
  - "Pure-arithmetic seams: layout.go has no tea type, clock, goroutine or I/O — every growth and gate decision is unit-testable from plain ints and log.Commit values"
  - "Animation never owns time: the spinner frame is baked into the status line by `syncBody` at transition time, so `render()` stays a pure function of the model"

requirements-completed: [LOG-03, LOG-04]

# Coverage metadata (#1602) — one entry per shipped deliverable.
coverage:
  - id: D1
    description: "The commit-indexed row model: raccord rows render dimmed, are never selectable, and every navigation target resolves through a commit index"
    requirement: "LOG-04"
    verification:
      - kind: unit
        ref: "internal/tui/row_test.go#TestBuildRows"
        status: pass
      - kind: unit
        ref: "internal/tui/row_test.go#TestRowMapping"
        status: pass
      - kind: unit
        ref: "internal/tui/row_test.go#TestMoveCursor"
        status: pass
      - kind: unit
        ref: "internal/tui/row_test.go#TestRowModelImports"
        status: pass
    human_judgment: false
  - id: D2
    description: "The sizing/fill/region arithmetic: pane-derived bands, estimate-then-grow budgets, monotonic growth on prepends, and identity re-anchoring"
    requirement: "LOG-03"
    verification:
      - kind: unit
        ref: "internal/tui/layout_test.go#TestPaneRows"
        status: pass
      - kind: unit
        ref: "internal/tui/layout_test.go#TestInitialBudget"
        status: pass
      - kind: unit
        ref: "internal/tui/layout_test.go#TestGrownBudget"
        status: pass
      - kind: unit
        ref: "internal/tui/layout_test.go#TestNeedsFilling"
        status: pass
      - kind: unit
        ref: "internal/tui/layout_test.go#TestPrepended"
        status: pass
      - kind: unit
        ref: "internal/tui/layout_test.go#TestGrownForPrepends"
        status: pass
      - kind: unit
        ref: "internal/tui/layout_test.go#TestReanchor"
        status: pass
    human_judgment: false
  - id: D3
    description: "The cursor over a viewport: j/k step commits (hopping raccords), page/half-page move by visible commit count, g/G/H land correctly, and YOffset follows the cursor only"
    requirement: "LOG-04"
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestCursorSteps"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestPageMovesByCommitCount"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestHeadJump"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestMode"
        status: pass
      - kind: integration
        ref: "internal/tui/golden_test.go#TestGoldenFrames (the cursor's row is inside the visible band; movement keys never reach vp.Update, asserted in TestCursorSteps)"
        status: pass
    human_judgment: false
  - id: D4
    description: "The load lifecycle: one in-flight request, end of history at the root, a taller pane refills with no key press, prepends grow the region without dropping the bottom commit"
    requirement: "LOG-03"
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestAutoLoadAtBottom"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestLoadInFlight"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestRootReached"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestResizeRefill"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestCursorAnchor"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestPrependGrowth"
        status: pass
    human_judgment: false
  - id: D5
    description: "The trailing status row and its spinner: loading shows `loading...` + frame while in flight, `end of history` when the root is reached, and the tick chain stops when idle"
    requirement: "LOG-03"
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestStatusRow"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestSpinner"
        status: pass
      - kind: unit
        ref: "internal/tui/testdata/live-log-80x24.golden (contains the `end of history` row)"
        status: pass
    human_judgment: false
  - id: D6
    description: "The viewport-backed frame: the two live-log goldens were regenerated, the guard fixtures are byte-identical, and render() stays byte-stable"
    requirement: "ROBUST-01"
    verification:
      - kind: unit
        ref: "internal/tui/golden_test.go#TestGoldenFrames"
        status: pass
      - kind: unit
        ref: "internal/tui/golden_test.go#TestGuardView"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestTUIByteStableRender"
        status: pass
      - kind: other
        ref: "git status --porcelain -- '*.golden' lists exactly live-log-24x4.golden and live-log-80x24.golden (pre-commit check)"
        status: pass
    human_judgment: false

# Metrics
duration: 12min
completed: 2026-09-13
status: complete
---

# Phase 2 Plan 03: Commit-Indexed Cursor, Sizing Arithmetic, and the Load Lifecycle Summary

**A commit-indexed cursor over a viewport-backed body, the estimate-then-grow sizing arithmetic the pane derives its extraction size from, and the one-in-flight load lifecycle that pages beyond the first window to `end of history`**

## Performance

- **Duration:** 12 min (measured from the first task commit to the last)
- **Started:** 2026-09-13T19:38:31+02:00
- **Completed:** 2026-09-13T19:50:45+02:00
- **Tasks:** 3 (all TDD: RED then GREEN)
- **Files modified:** 10 (4 created, 6 modified)

## Accomplishments

- `internal/tui/row.go` — the cursor model. `buildRows(win, profile, labels)` walks the window and emits one dim raccord `row` per `Commit.Raccord` line, one commit row per commit with its graph prefix, short hash, relative label, subject and author; `rowOfCommit`/`commitAtRow` translate between commit indices (the cursor's only coordinate) and row indices (the viewport's only coordinate). `moveCursor` hops a commit in one step whatever raccords lie between; `pageSize(cur, top, bottom)` counts the commit rows inside the visible band, so a page advances by commits, not rows.
- `internal/tui/layout.go` — the sizing and growth arithmetic, pure over ints and `log.Commit` values: `paneRows(H, banner)`, `initialBudget` = half again the band, `grownBudget` doubling, the shared `needsFillRequest` gate plus `needsFilling`'s underfill conjunct, `prepended` (leading-sequence comparison by hash), `grownForPrepends`, and `reanchor` (the D-10 identity anchor).
- `internal/tui/model.go` — the viewport-backed body and the load lifecycle. `setWindow` evaluates `rootReached` before growing the budget by the prepend count, rebuilds rows only when `sameWindowData` sees a change, re-anchors the cursor by hash, resets the fill-attempt counter on a commit-count change and clears the loading state; `requestLoad` guards on `loading`, raises the budget and the follower's limit under the mutex, and launches `ForceRefresh` on a fresh goroutine (the emit closure sends on an unbuffered channel, so a synchronous refresh would deadlock); `syncBody` rebuilds the content lines (window rows, then the status row); `followCursor` is the only motion-path writer of `YOffset`; the key switch gives every key one owner and forwards no movement key to `vp.Update`.
- `internal/tui/view.go` — the body band renders `m.vp.View()`; the footer's state zone carries `HEAD not loaded - r refreshes`; the flat line-buffer helpers (`commitRow`, `dateLabel`, `raccordRow`) are gone, their logic now in `row.go`.
- The two live-log goldens were regenerated (the only permitted regeneration) because the body is viewport-backed and the `end of history` row now appears for a window shorter than the budget; the guard fixtures are byte-identical.
- Zero new dependencies: the diff is stdlib plus the existing Charm v2 stack (`viewport`, `spinner`) only.

## Task Commits

Each task was committed atomically (TDD tasks have a RED then a GREEN commit):

1. **Task 1: the commit-indexed row model** — `50538fb` (test), `2f3d721` (feat)
2. **Task 2: sizing, fill and region arithmetic** — `74331b0` (test), `76e7ab4` (feat)
3. **Task 3: the viewport-backed body, cursor motion, and the load lifecycle** — `734ed99` (feat)

**Plan metadata:** the docs commit that carries this SUMMARY.

## Files Created/Modified

- `internal/tui/row.go` (created, 198 lines) — `rowKind` (commit/raccord), `row`, `rowSet`, `buildRows`, `labelAt`, `commitText`, `rowForCommit`, `commitAtRow`, `moveCursor`, `pageSize`, `clampCommit`.
- `internal/tui/row_test.go` (created, 427 lines) — row building (raccords dimmed, commit text assembled whole, labels), the row↔commit mapping, cursor stepping over raccords, commit-aware page size, and the import-boundary guard.
- `internal/tui/layout.go` (created, 137 lines) — the arithmetic above plus the `maxFillAttempts` cap.
- `internal/tui/layout_test.go` (created, 277 lines) — the bands, budgets, gates, prepend growth and re-anchor matrix.
- `internal/tui/model.go` (+442/-52) — the `vp`/`rows`/`cursor`/`anchor`/`budget`/`loading`/`rootReached`/`fillAttempts`/`limit`/`state`/`spin` fields, `setWindow`, `ensureBudget`, `fillBudget`, `maybeLoad`, `requestLoad`, `launchFollowLoad`, `syncBody`, `statusRow`, `bodyRows`, `paneBodyRows`, `followCursor`, `updateKey`, `moveBy`/`moveTo`/`land`/`jumpToHead`/`pageDelta`, `cursorAtLast`/`hashAt`, `sameWindowData`/`sameCommitData`.
- `internal/tui/view.go` (+14/-63) — viewport body, `headNotLoaded` copy, `stateZone`; the three per-row builders removed.
- `internal/tui/model_test.go` (+609/-21) — `loadSpy`, `newTestModelLimit`, `keyMsg`, `seqWindow`/`prependWindow`/`headWindow`, and the motion/load/status/spinner tests listed in Coverage.
- `internal/tui/golden_test.go` (+28/-3) — the long-row cut assertion, the raccord row, and the 02-01 commit text on both regenerated fixtures.
- `internal/tui/testdata/live-log-80x24.golden` (+23/-3) — 24 rows now: 22 blank-padded body rows, the `end of history` status row, and the footer.
- `internal/tui/testdata/live-log-24x4.golden` (+3/-3) — still exactly 4 rows (3 body rows at the hard floor, then the footer).

## Decisions Made

- The plan's literal `G` action ("to the last commit, then request the next load when `!rootReached && needsFilling`") cannot fire on a full pane, because `needsFilling` includes `loadedRows < paneRows` and a full pane is exactly the case that reaches the bottom. The composition was split: `needsFillRequest` is the shared gate both paths consult, and `needsFilling` stays the resize/arrival refill decision. No behavior outside the plan's intent changed; see Deviations.
- `rootReached` is evaluated on the arriving window before the budget grows. If the growth ran first, a window that just gained prepends would look short and every arrival would report the root.
- The budget is floored at the follower's configured limit (`ensureBudget`) and the model's `limit` is carried into `startFollower` under the same mutex as the follower's own options. The comparison "fewer commits than requested" must be against the extraction that actually ran, and the `r` refresh must not shrink a region that already grew.
- `requestLoad` is the single place the spinner tick chain starts (it returns `m.spin.Tick`); `spinner.TickMsg` is dropped without re-arming when `!m.loading`. This is what keeps an idle view wake-up free.
- The golden regeneration asserts against the working tree per the acceptance criterion: exactly the two live-log fixtures are modified and the guard fixtures hash-identical.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing critical functionality] Added the shared `needsFillRequest` gate to layout.go**

- **Found during:** Task 3 (key routing)
- **Issue:** The plan composes `G`'s auto-load as `!rootReached && needsFilling`, but `needsFilling = needsFillRequest && loadedRows < paneRows`; the cursor can only reach the last loaded commit when the pane is full, so the underfill conjunct makes the load unreachable from the bottom-of-region path.
- **Fix:** Split the gate out as `needsFillRequest(rootReached, loading, attempts)` and used it for the cursor-at-the-bottom path, keeping `needsFilling` for resize/arrival refills. Both paths now share the liveness and attempt-cap checks, so they cannot disagree.
- **Files modified:** internal/tui/layout.go, internal/tui/model.go
- **Commit:** 734ed99

**2. [Rule 3 - Blocking issue] `m.limit` mu-guarded field**

- **Found during:** Task 3 (startFollower)
- **Issue:** `startFollower` builds a fresh `follow.Options` for the `r` refresh; reading the model's budget directly from that path would race the update loop (caught by `-race`) and, worse, would let `r` shrink the extraction limit back to the original budget, abandoning D-09's keep-everything region.
- **Fix:** The requested budget is stored in `m.limit` under the existing follower mutex and copied into `opts.Limit` when it exceeds the options' own limit.
- **Files modified:** internal/tui/model.go
- **Commit:** 734ed99

**3. [Rule 3 - Blocking issue] gofmt on view.go and model_test.go**

- **Found during:** Task 3 (pre-commit)
- **Issue:** Both files carried gofmt violations from Task 1's hand-edited scaffolding, which blocked the task's format gate.
- **Fix:** `gofmt -w internal/tui/view.go internal/tui/model_test.go`; `gofmt -l internal/tui/` is now empty.
- **Files modified:** internal/tui/view.go, internal/tui/model_test.go
- **Commit:** 734ed99

**4. [Rule 1 - Bug] The 80x24 golden assertion demanded tail content the pane cuts**

- **Found during:** Task 3 (golden regeneration)
- **Issue:** The first version of the acceptance assertion required `Laurent Marques` to appear in the 80-cell frame, but the author label sits at the row's tail and the viewport legitimately cuts the row at the pane edge (that cut is the long-line contract the fixture exists to pin).
- **Fix:** Assert the short hashes on the frame and the author label on the assembled row (`m.rows.rows[0].text`), matching how the long subject is already asserted.
- **Files modified:** internal/tui/golden_test.go
- **Commit:** 734ed99

The plan's declared file set (`keys.go` included) was honored: `keys.go` needed no change because Task 3's routing lives in `model.go`'s key switch and `keys.go`'s bindings were already the D-11 letters.

## Issues Encountered

- One test-expectation error during Task 3: `TestPageMovesByCommitCount` expected a page to advance by one commit on a two-commit region, but with a 23-row band both commits are visible, so `pageSize` correctly counts 2 and the "page larger than the region" case clamps to the last commit. The expectation was corrected to assert the clamp, not the count; the implementation was right.
- The pre-existing `TestFollowWatcherDeathIsLoud` flake recorded in `deferred-items.md` did not recur in this plan's runs: `go test ./... -count=1`, `-race`, vet and build are all green.
- No other failures. No stubs, placeholders, skipped tests or unrun verifies were left behind, so nothing was appended to `.planning/WINDOWS.md` beyond deviation 1 above.

## TDD Gate Compliance

Tasks 1 and 2 carry `tdd="true"` and each ran RED then GREEN:

- RED commits `50538fb` (row model) and `74331b0` (sizing arithmetic) add the failing tests; GREEN commits `2f3d721` and `76e7ab4` make them pass with no assertion weakened between phases.
- Task 3 is not marked `tdd="true"` in the plan, so it landed as one `feat` commit (`734ed99`) whose message and diff carry its tests.
- `workflow.tdd_mode` is not enabled in `.planning/config.json`, so no formal RED-evidence artifact is required; the RED states are evidenced by the commit sequence above.
- The plan's full verify block was run after the final edit: the targeted motion/load test set, `TestGolden`, `-race` + `go vet` + `go build`, and `go test ./... -count=1` all exit 0.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- The surface 02-04 (gutter and horizontal pan) modifies is now `m.vp` and `m.rows`: `SetHorizontalStep(4)` is already set, `SoftWrap` is false, and the viewport's width is re-applied by `syncBody` on every arrival and resize.
- 02-05 (copy) and 02-06 (search prompt and footer marker) compose with `m.state` and the status row; the state zone is deliberately empty in this plan for D-14's quiet default.
- The follower's budget is now driven by the pane (`SetLimit` via `requestLoad` and `launchFollowLoad`), so the region grows with the window and never shrinks on `r`.

---

*Phase: 02-live-log-view*
*Completed: 2026-09-13*

## Self-Check: PASSED

- All 10 plan files exist on disk (row.go, row_test.go, layout.go, layout_test.go, model.go, view.go, model_test.go, golden_test.go, and both live-log fixtures).
- All 5 plan commits exist: 50538fb, 2f3d721, 74331b0, 76e7ab4, 734ed99.
- Plan diff measured from the ledger base `411684f60b934f5b810b483b358d716699c508f8`: 5 commits, 10 files, 2158 insertions / 145 deletions (96569 diff characters ≈ 24142 estimateTokens).
- `go test ./internal/tui/ -run '<Task-3 set>' -count=1`, `-run TestGolden`, `./internal/tui/... -race`, `go vet ./...`, `go build ./...` and `go test ./... -count=1` all exit 0; the guard fixtures are byte-identical.
