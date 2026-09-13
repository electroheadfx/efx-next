---
phase: 02-live-log-view
fixed_at: 2026-09-13T19:23:19Z
review_path: .planning/phases/02-live-log-view/02-REVIEW.md
iteration: 1
findings_in_scope: 3
fixed: 3
skipped: 0
status: all_fixed
---

# Phase 02: Code Review Fix Report

**Fixed at:** 2026-09-13T19:23:19Z
**Source review:** .planning/phases/02-live-log-view/02-REVIEW.md
**Iteration:** 1

**Summary:**
- Findings in scope: 3 (CR-01, CR-02, WR-01 — `critical_warning` scope; IN-01..IN-05 were out of scope)
- Fixed: 3
- Skipped: 0

All three findings are state-handling/behavior fixes (logic level), so each entry below is
marked `fixed: requires human verification`: the regression nets assert the intended behavior
(and WR-01's two tests were proven falsifiable against the pre-fix code), but the chosen fix
strategy should be confirmed by the developer or the phase verifier before the phase proceeds.

**Verification context:** every gate ran inside the isolated worktree
`/Users/lmarques/Dev/efx-next/.claude/worktrees/rf-02-6954-1789326709` on branch
`gsd-reviewfix/02-6954` (the fix commits below), not in the main checkout. `go build ./...`,
`go vet ./...`, `go test ./... -count=1` and `go test -race ./internal/follow/ -count=1` are
green there, except the pre-existing `TestFollowWatcherDeathIsLoud` flake documented in
`deferred-items.md`: it failed once under the full run with its 3 s deadline, then passed in
isolation (0.72 s) and on a full re-run of `./test/` (66.4 s), matching its recorded history.
No new source files were created; only existing source and test files were modified.

## Fixed Issues

### CR-01: The selection marker never moves on plain cursor movement

**Files modified:** `internal/tui/gutter.go`, `internal/tui/model.go`, `internal/tui/gutter_test.go`, `internal/tui/model_test.go`
**Commit:** `cffd098`
**Status:** fixed: requires human verification
**Applied fix:** Took the review's "structurally better fix": `makeGutter` now takes `cursorRow func() int` instead of a captured row index, and `syncBody` passes the new `(*model).cursorRow` method (`m.rows.rowForCommit(m.cursor)`). The viewport invokes `LeftGutterFunc` once per visible line at `View()` time, so the marker resolves against the live cursor while `land()` mutates it — no content rebuild per keypress, and every movement path (`land`, `jumpToHead`'s fallback) is covered at once.
**Verification:** New `TestMarkerFollowsCursor` asserts exactly one row starts with `>` and that it equals `rows.rowForCommit(cursor)` before `j`, after `j`, and after `g`, with a `loading` guard so an accidental `syncBody` cannot make the assertion pass. `go build`, `go vet` and `go test ./internal/tui/` green in the worktree.

### CR-02: The help overlay is not viewport-backed; at the 24x4 floor the renderer drops its top groups

**Files modified:** `internal/tui/model.go`, `internal/tui/view.go`, `internal/tui/model_test.go`, `internal/tui/golden_test.go`
**Commit:** `ecc43fb`
**Status:** fixed: requires human verification
**Applied fix:** Added a dedicated `helpVp viewport.Model` field. `syncHelp()` sizes it to the pane's body band (`paneBodyRows()`) and renders `helpBody()` into it while in help mode; it is called from `syncBody()` so banner and resize changes keep the band exact. `body()` returns `m.helpVp.View()` in help mode, so the overlay is cut and padded to the pane by a viewport exactly like the log (no more taller-than-the-pane frame for the renderer to trim from the top). `openHelp()` enters the mode and resets the offset; the `modeHelp` branch of `updateKey` forwards the spec'd scroll/pan keys (`j`/`k`, page/half-page, `h`/`l`) to `helpVp`, and every other movement key stays inert.
**Deviation from the review's fix suggestion:** the review suggested new golden fixtures for `?` at 24x4 (and 24x8). Instead the same contract is asserted in code through a new shared `assertFrameFits(t, frame, width, height)` helper: the frame is exactly H rows, every row measures at most W cells, the first body row is the overlay's top group, and page-down reaches the grammar tail. Rationale: a byte fixture would pin the third-party bubbles help component's formatting rather than this package's frame arithmetic. One behavior found while testing: `helpGrammarLine` measures 81 cells, so at W=80 the help viewport cuts it by one cell and the tail stays reachable via the `l` pan key; the two pre-existing assertions that pinned the old unbounded behavior were rewritten to the contract above.
**Verification:** `TestHelpMode`'s open-at-80x24 subtest now asserts the frame fits; the 24x4 subtest builds the model at the floor before opening help (the old test resized after opening, which left the overlay at its stale geometry) and asserts the frame fits 24x4 exactly plus page-down scrolling. A new `TestMode` subtest pins that the help scroll keys move `helpVp` and not the log cursor. Full `./internal/tui/` suite green.

### WR-01: A filter applied during an in-flight refresh can leave the `filter:` marker over an unfiltered body

**Files modified:** `internal/follow/follow.go`, `internal/follow/follow_test.go`
**Commit:** `e1fc8e6`
**Status:** fixed: requires human verification
**Applied fix:** Implemented the review's "simplest alternative": a sticky options flag. `SetQuery` sets `stale`; `extractWindow` clears it in the same critical section as the options snapshot it protects; `refresh` re-extracts instead of finishing when the options moved during extraction or during the emit (so the last emitted window always matches the live lens); and `onTick`'s gate became `fp == lastFP && !staleOptions()`, so a lens change re-extracts even when the repository has not changed. The correction lives in the follower, where the racing state actually lives, and the fingerprint gate can no longer block recovery.
**Deviation from the review's fix suggestion:** did not add `ErrRefreshBusy`. `ForceRefresh` returning an error is treated as a failure by the model (`m.fail()`), which would raise a false "live updates stopped" banner for a perfectly healthy give-way. `SetLimit` deliberately does not set `stale`: a limit race self-heals through the model's underfill `maybeLoad` path.
**Verification:** Two new tests, both proven falsifiable against the pre-fix `follow.go` (the fix was stashed; both failed exactly as predicted; restored, both pass):
- `TestQueryAppliedMidRefreshIsNotLost` parks a refresh inside a blocking emit callback (modelling the unbuffered `Program.Send`), applies `SetQuery` mid-flight, shows the concurrent `ForceRefresh` gives way returning nil, then asserts the refresh re-extracts and the last emitted window is the filtered one.
- `TestStaleQueryRefreshesOnTheNextTick` asserts an unchanged-fingerprint tick re-extracts after a query change, and that the gate closes again on the next unchanged tick.
`go test ./internal/follow/ -count=1` and `go test -race ./internal/follow/ -count=1` green.

---

_Fixed: 2026-09-13T19:23:19Z_
_Fixer: Claude (gsd-code-fixer)_
_Iteration: 1_
