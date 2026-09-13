---
phase: 02-live-log-view
plan: 05
subsystem: ui
tags: [bubbletea, tdd, tui, liveness, follow-at-top, freeze, counter, label-ticker, relative-labels, degraded-banner, watch-coverage, follower-rebuild]

# Dependency graph
requires:
  - phase: 01-core-pipeline
    provides: the sanitized log.Commit/Window model, the render palette with its profile-gated Style mirror (so a monochrome frame carries no ESC byte), and Phase 1's stderr diagnostics discipline and two-valued exit contract
  - phase: 02-live-log-view (plan 01)
    provides: the Log view scaffold with its guard branch and alternate screen, the golden-frame harness with the `-update` regen flag, and `Run` as the only tea.Program constructor
  - phase: 02-live-log-view (plan 02)
    provides: the follower's liveness seams — `ForceRefresh`, `SetLimit`, `Diagnostics`, `SetQuery`, the watcher-death contract, and the live-lens options snapshot a refresh re-runs
  - phase: 02-live-log-view (plan 03)
    provides: the commit-indexed row model (`rowSet`, `buildRows`, `rowForCommit`, `clampCommit`), the sizing arithmetic (`paneRows`, `initialBudget`, `grownBudget`), the trailing status row and the identity anchor (`reanchor`, `hashAt`)
  - phase: 02-live-log-view (plan 04)
    provides: the pinned gutter, the pan keys with the per-frame re-clamp, and the truthful `[<]N/M[>]` counter zone the state zone sits beside
provides:
  - "`internal/tui/live.go` — the view's liveness state machine as pure functions: `atTop`, `observeArrival`, `clearNew`, `newCountLabel`, `footerState`, `banner`/`bannerVisible`, `refreshLabels`, and the label-only `labelTick`/`labelTickMsg` pair"
  - "D-02's follow-at-top / freeze rule, with the freeze state left as the offset itself (no second flag), and LOG-08's counter clearing enforced in `followCursor` so `+N new` implies a non-zero offset for every key sequence"
  - "LOG-09's 60 s label-only ticker and `render.AgeLabel` — the single age rule shared by the TUI rows, the ticker and the text mirror, with the absolute `(YYYY-MM-DD)` form at and beyond 30 days"
  - "D-12's two degradation banners (death in bold red, reduced coverage dim) and the `follower` interface plus `newFollower` seam that makes D-13's rebuild path testable without forking git"
  - "`r`'s two branches: a forced re-extract on the live follower when healthy, and close-then-rebuild with diagnostics re-capture when degraded"
affects: [02-06, internal/tui, cmd/efx-next]

# Actuals (#2632) — same estimateTokens scale (chars/4 over the realized diff) as the plan's estimate (48000 / 3 tasks).
actuals:
  tokens: 16472
  tasks: 3
  commits: 5
plan_head_before: 0594507ab8349c3967d1cdb87c27aa5d6e623bda

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Freeze state is the offset: `atTop(m.vp.YOffset())` is the only freeze test, so a counter saying 'there is new history above' and an offset saying 'the user is at the top' cannot disagree (D-02 decision lock)"
    - "Mutate-only-on-change tick: the label ticker recomputes labels from already-loaded data, writes the model only when a visible label actually changed, and always re-arms — the phase's one unconditional wake-up, and the reason an idle view still writes zero frames (Pitfall 4, T-02-22)"
    - "Age labels stamped on arrival, refreshed only by the ticker: `render()` reads no clock, so two consecutive renders of an unmodified model are byte-identical and the renderer's frame-skip holds"
    - "Follower as an interface behind a constructor seam (`follower` + `newFollower`), mirroring `loadSpy`/`launchLoad`: the model's one lifecycle operation — close and re-create — is assertable without a watcher, a descriptor or a git fork"
    - "Command-goroutine branching: `refreshCmd` decides healthy-vs-degraded on the update goroutine and spawns the work, because the follower's emit closure sends on an unbuffered channel and a synchronous refresh from `Update` would deadlock against its own event loop (T-02-26)"
    - "Clear only on evidence of success: `degraded` clears on a window arriving from a (rebuilt) follower and never on the retry key; `reducedCoverage` clears only when a re-captured `Diagnostics()` is empty — no generation counter is needed on either banner"
    - "Error values never enter the frame: the banner renders fixed literals selected by width, the error is stored, and `tui.Run` writes it to stderr after `p.Run()` restores the terminal (T-02-23, Phase 1's diagnostics discipline)"

key-files:
  created:
    - internal/tui/live.go
    - internal/tui/live_test.go
  modified:
    - internal/tui/model.go
    - internal/tui/model_test.go
    - internal/tui/view.go
    - internal/render/text.go
    - internal/render/text_test.go
    - cmd/efx-next/main.go

key-decisions:
  - "The counter is cleared in `followCursor` (every route back to offset 0) and additionally in `jumpToTop` explicitly, so LOG-08's invariant holds for every key sequence, not only for `g`; `TestClearCounter` sweeps {'k','k','k','g','j','G','0'} and asserts no sequence leaves a non-zero counter at offset 0"
  - "`AgeLabel` lives in `internal/render` beside `RelativeLabel`, and the TUI's setWindow call site switched to it, so the ticker, the rows and the headless text mirror share one age rule; `RelativeLabel` itself is unchanged (the headless one-shot output must not move)"
  - "The two golden fixtures (`live-log-80x24`, `full-45x24`) needed no regeneration: their commit dates are -2 h and -26 h, under the 30-day threshold, so every label is byte-identical. They are nevertheless in the plan's Task 2 file list because the task could have changed them; the byte-identity is the evidence the threshold did not leak into the relative ladder"
  - "`refreshCmd` reads `m.degraded` on the update goroutine and returns a command that spawns the work; reading it inside the command would race the update goroutine (`degraded` is written by the `windowMsg`/`followErrMsg` arms), which is exactly what the `-race` verify run would catch"
  - "`rebuildFollower` retires the old epoch before closing the old follower, so the shutdown's non-nil `Run` return cannot raise a false banner; `startFollower`'s existing superseded-epoch guard then drops any late window from the retired follower"
  - "The rebuild re-captures `Diagnostics()` and posts it as `diagnosticsMsg`, so a watcher that comes back with a narrowed watch set is surfaced rather than silently repaired"
  - "TDD shape: Tasks 1 and 2 each committed a RED commit whose tests fail to compile on undefined target symbols (Go's only 'red' for a typed language) and a GREEN commit; the plan's frontmatter is `type: execute` with `tdd_mode: false`, so the plan-level RED-evidence gate does not apply and no `## TDD Gate Compliance` section is emitted"

patterns-established:
  - "Seam-per-lifecycle-operation: `newFollower` joins `launchLoad` and `now` as the model's third injectable boundary, keeping every model test terminal-free, clock-free and fork-free"
  - "Width-keyed copy beside its styling: `banner()` returns (text, red) from one function, so a form's length and its styling family can never be selected by two different comparisons"
  - "State that clears on evidence, never on intent: both banners require an observable success (an arrival, an empty re-capture), which is what lets the retry key be safe to press repeatedly"

requirements-completed: [LOG-08, LOG-09]

# Coverage metadata (#1602) — one entry per shipped deliverable.
coverage:
  - id: D1
    description: "D-02's follow-at-top / freeze rule: at offset 0 an arrival rides the view (offset stays 0, the cursor keeps its commit, no counter); scrolled away, an arrival moves nothing and the offset and anchor are frozen"
    requirement: "LOG-08"
    verification:
      - kind: unit
        ref: "internal/tui/live_test.go#TestFollowTop"
        status: pass
      - kind: unit
        ref: "internal/tui/live_test.go#TestFrozen"
        status: pass
    human_judgment: false
  - id: D2
    description: "LOG-08's `+N new` counter and the `g` jump: plural-neutral label for every N >= 1, absent at zero, cumulative across successive arrivals (never double-counted), present in the footer's state zone, and cleared by `g` and by any route back to the top"
    requirement: "LOG-08"
    verification:
      - kind: unit
        ref: "internal/tui/live_test.go#TestNewCount"
        status: pass
      - kind: unit
        ref: "internal/tui/live_test.go#TestClearCounter"
        status: pass
      - kind: unit
        ref: "internal/tui/live_test.go#TestJumpToNew"
        status: pass
    human_judgment: false
  - id: D3
    description: "LOG-09's freshness: a 60 s label-only ticker recomputes ages from loaded data, mutates the model and the frame only when a visible label changed, never forks git and never gates a refresh; `AgeLabel` switches to the absolute `(YYYY-MM-DD)` form at exactly 30 days, returns `?` for empty or unparseable dates, and `RelativeLabel`/the headless output are unchanged"
    requirement: "LOG-09"
    verification:
      - kind: unit
        ref: "internal/render/text_test.go#TestAgeLabel"
        status: pass
      - kind: unit
        ref: "internal/tui/live_test.go#TestLabelTick"
        status: pass
      - kind: unit
        ref: "internal/tui/live_test.go#TestRefreshLabels"
        status: pass
      - kind: unit
        ref: "internal/tui/golden_test.go#TestGoldenFrames"
        status: pass
      - kind: integration
        ref: "cd /Users/lmarques/Dev/efx-next && go test ./test/ -count=1"
        status: pass
    human_judgment: false
  - id: D4
    description: "D-12's watcher-death banner: `! live updates stopped - r to retry` at W >= 35 and `! stopped - r to retry` at 24 <= W < 35, bold red, with the loaded history and the footer still rendering, the hostile-shaped error text never in the frame, and the state clearing only on an arrival"
    verification:
      - kind: unit
        ref: "internal/tui/live_test.go#TestDegraded"
        status: pass
      - kind: unit
        ref: "internal/tui/live_test.go#TestBannerWidth"
        status: pass
    human_judgment: false
  - id: D5
    description: "The reduced-coverage banner: `! watcher coverage reduced - r to rebuild` at W >= 41 and `! coverage reduced - r` at 24 <= W < 41, dim rather than red, raised by a non-empty `Diagnostics()`, cleared by an empty re-capture, and outranked by death"
    verification:
      - kind: unit
        ref: "internal/tui/live_test.go#TestReducedCoverage"
        status: pass
    human_judgment: false
  - id: D6
    description: "D-13's `r` escape hatch: healthy, one forced re-extract on the follower that is already live and no construction; degraded, the dead follower is closed before a replacement is built, the replacement's diagnostics are re-captured under its own epoch, and the banner stays up until a window arrives"
    verification:
      - kind: unit
        ref: "internal/tui/live_test.go#TestRetryRebuild"
        status: pass
      - kind: unit
        ref: "cd /Users/lmarques/Dev/efx-next && go test ./internal/tui/... -count=1 -race"
        status: pass
    human_judgment: false
  - id: D7
    description: "A live pane stays fresh and quiet: relative labels visibly advance after a minute with no git event, the `+N new` counter is legible while scrolled away, and an idle pane writes no frames"
    verification:
      - kind: manual_procedural
        ref: "run efx-next in a herdr pane, scroll away with j, make a commit in another pane and confirm `+N new` appears and g returns; wait one minute and confirm the visible labels advance with no repaint churn; kill the watcher (or run with a degraded watch set) and confirm the banner and r"
        status: unknown
    human_judgment: true
    rationale: "The tests drive synthetic `labelTickMsg` values and never evaluate `labelTick()`'s command (tea.Tick sleeps for the interval), so the real 60 s chain, the absence of frame churn over a real terminal, and the legibility of the counter and banners in a narrow pane are precisely what automation cannot assert here."

# Metrics
duration: 18min
completed: 2026-09-13
status: complete
---

# Phase 2 Plan 05: Follow-At-Top, the `+N new` Counter, the Label Ticker, and the Degraded Banners Summary

**A frozen view that announces what it missed (`+N new` with `g` as the one way back), relative ages that stay fresh through a clock-free frame with a 30-day absolute floor, and liveness failures made visible — two width-keyed banners, history still navigable, `r` as the one key that repairs both a stale view and a dead watcher**

## Performance

- **Duration:** 18 min (measured from the plan's base commit to the last task commit)
- **Started:** 2026-09-13T20:14:11+02:00
- **Completed:** 2026-09-13T20:32:15+02:00
- **Tasks:** 3 (Tasks 1-2 TDD: RED then GREEN; Task 3 with tests in the task commit)
- **Files modified:** 8 (2 created, 6 modified)

## Accomplishments

- `internal/tui/live.go` (created) — the liveness state machine, written as pure functions of the model so none of it needs a `tea.Program`: `atTop`, `observeArrival` (folds one arriving window into the freeze decision using 02-03's `prepended`, never a second comparison), `clearNew`, `newCountLabel`, `footerState` (the footer's single precedence list: copy confirmation, `searching...`, `filter:`, `HEAD not loaded`, then `+N new`), `banner`/`bannerVisible` (the two width-keyed literals per degradation kind with the red flag), and `refreshLabels`. The ticker's whole contract is one function: recompute every loaded row's age from the loaded data, return false unless a visible label changed, and never fork git.
- `internal/tui/model.go` (modified) — D-02's freeze rule is now enforced where the offset is: `followCursor` clears the counter whenever the body lands at offset 0, so LOG-08's invariant ("a non-zero counter implies a non-zero offset") holds for every key sequence; `jumpToTop` clears it explicitly as well, so `g`'s contract does not depend on the landing path. `Init` batches the label ticker; the `labelTickMsg` arm refreshes labels, re-syncs the body only on a real change, and always re-arms.
- `internal/render/text.go` (modified) — `AgeLabel(iso, now)`: the relative ladder below 30 days, the absolute `2006-01-02` form at and beyond it, and `?` for empty or unparseable input. It sits beside `RelativeLabel` and reuses it, so the TUI, the ticker and the text mirror cannot drift; `RelativeLabel` itself is untouched, which is why the headless `efx-next log` output did not move.
- `internal/tui/model.go` (modified) — D-12/D-13. `followErrMsg` sets `degraded` and stores the error; `diagnosticsMsg` sets `reducedCoverage` from the list's emptiness only. `refreshCmd` branches on the update goroutine: healthy, `refreshNow` forces one re-extract on the live follower; degraded, `rebuildFollower` retires the epoch, closes the old follower, builds a replacement from the model's own `watch.Roots` with the current budget, re-captures its `Diagnostics()`, and runs it. Rows keep rendering under a banner because `paneBodyRows` subtracts the banner row.
- `internal/tui/model.go` (modified) — the model now holds the two-root watch set (`watch.Roots`) instead of a bare git dir plus common dir, so a rebuild uses exactly the roots `runFollow` constructed (D-13). The `follower` interface plus the `newFollower` seam make that lifecycle the third injectable boundary, alongside `launchLoad` and `now`.
- `cmd/efx-next/main.go` (modified, 1 statement) — `runTUI` passes `watch.Roots{GitDir, CommonDir}` to `tui.Run`. `runLog` and `runFollow` are byte-identical to their pre-plan state, and the headless suites confirm it.
- `internal/tui/live_test.go` (created, 868 lines) — the plan's evidence: `TestFollowTop`, `TestFrozen` (3 subtests), `TestNewCount`, `TestClearCounter`, `TestLabelTick`, `TestRefreshLabels`, `TestJumpToNew`, plus Task 3's `TestBannerWidth`, `TestDegraded`, `TestReducedCoverage` and `TestRetryRebuild` with a `fakeFollower`/`followerFactory` double (a parked `Run`, a `Close` that releases it, and a signalled `ForceRefresh` — no polling, no sleep, no git).
- The two golden fixtures in this plan's file list (`live-log-80x24`, `full-45x24`) stayed byte-identical: their dates (-2 h, -26 h) sit below the 30-day threshold, so the new age rule changed no label. The full frame suite ran without `-update`.

## Task Commits

Each task was committed atomically (TDD tasks have a RED then a GREEN commit):

1. **Task 1: follow-at-top, the frozen `+N new` counter, and the `g` jump** — `414fb51` (test), `e8f4dcf` (feat)
2. **Task 2: the label-only ticker and the 30-day absolute threshold** — `7da8543` (test), `c88417c` (feat)
3. **Task 3: the degraded and reduced-coverage banners, and `r` as the rebuild escape hatch** — `326e371` (feat)

**Plan metadata:** the docs commit that carries this SUMMARY.

## Files Created/Modified

- `internal/tui/live.go` (created, 147 lines) — `labelTickInterval`, `labelTickMsg`, `labelTick`, `refreshLabels`, `atTop`, `observeArrival`, `clearNew`, `newCountLabel`, `footerState`, `banner`, `bannerVisible`.
- `internal/tui/live_test.go` (created, 868 lines) — the liveness suite: freeze/accumulation, the counter's label and frame effects, the ticker's no-change byte-stability, the banner width table, the death and coverage state machines, and the two `r` branches through the follower double.
- `internal/tui/model.go` (+/-) — `newCount`, `observeArrival` in `setWindow`, the label-stamping call site, the `labelTickMsg` arm, `jumpToTop` and the `followCursor` clearing rule; `watch.Roots` in the model and the constructor, `degraded`/`reducedCoverage`/`followErr`, `diagnosticsMsg`, the `follower` interface, `defaultNewFollower`, `refreshCmd`/`refreshNow`/`rebuildFollower`, the diagnostics capture in `startFollower`, and the stderr write in `Run`.
- `internal/tui/model_test.go` — `TestClearCounter` (three subtests sweeping key sequences) and the `newTestModelLimit` call site moved to the `watch.Roots` signature.
- `internal/tui/view.go` — the coverage literals, `bannerRow` (bold red for death, dim for coverage), the banner gate in `render`, and `stateZone` delegated to `footerState`.
- `internal/render/text.go` — `absAgeThreshold`, `dateLayout`, `AgeLabel`.
- `internal/render/text_test.go` — `TestAgeLabel` (five ladder/threshold cases plus `?` and future) and a subtest pinning `RelativeLabel`'s 31-day output.
- `cmd/efx-next/main.go` — one statement: `tui.Run(ctx, watch.Roots{...}, ...)`.

## Decisions Made

- The counter is cleared in `followCursor`, not only in `g`. The plan requires "a non-zero counter implies a non-zero offset"; clearing on every route to the top is what makes that true for `k`/`K`/`0`/`G`/`H` as well as for the jump.
- `AgeLabel` was placed in `internal/render` rather than in the TUI: the ticker, the row builder and the headless mirror must render one ladder, and the plan's prohibition on changing the headless output is enforced by leaving `RelativeLabel` and `writeRow` untouched.
- `refreshCmd` takes the healthy/degraded branch on the update goroutine. A command that read `m.degraded` inside its own goroutine would race the arms that write it; the `-race` verify run is the evidence, and `TestRetryRebuild` proves the branch by asserting zero refreshes before the command is evaluated.
- The rebuild does not reuse the old `Limit` from the follower but from the model's `m.limit` under the mutex, so a follower restarted by `r` extracts exactly the region the user is reading, never a smaller one (D-09).
- The diagnostics are re-captured after a rebuild and posted as a message, so a repair that comes back narrowed does not look healthy.
- No generation counter on either banner: `degraded` clears only on an arrival and `reducedCoverage` only on an empty re-capture, which is the decision lock's rule and the reason `r` cannot make the banner blink out while the watcher is still dead.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Task 1 also touched `internal/tui/view.go`, which its `<files>` did not name**

- **Found during:** Task 1 (the counter's frame effect)
- **Issue:** Task 1's acceptance requires the counter to reach the frame, and `view.go`'s `stateZone` was still the empty-string stub from 02-01, so the counter could not render. Task 3 owns the file for the banner half.
- **Fix:** The minimal one-line change — `stateZone` delegated to `m.footerState()` — landed with Task 1's GREEN commit; Task 3 then added the coverage literals, `bannerRow` and the `render` gate.
- **Files modified:** internal/tui/view.go
- **Verification:** `TestNewCount`'s frame subtest ("the counter reaches the frame and leaves it when cleared") fails without the delegation and passes with it.
- **Committed in:** e8f4dcf (Task 1 GREEN)

**2. [Rule 3 - Blocking] Task 3 also touched `internal/tui/model_test.go`, which its `<files>` did not name**

- **Found during:** Task 3 (the `newModel` signature change)
- **Issue:** `newModel` gained the `watch.Roots` parameter the rebuild needs, so `newTestModelLimit`'s call site no longer compiled — and Task 3's first `<verify>` cannot run on a package that does not build.
- **Fix:** the call site moved to the new signature and the `watch` import was added; no test semantics changed.
- **Files modified:** internal/tui/model_test.go
- **Verification:** `go test ./internal/tui/... -count=1 -race` compiles and passes; `go vet ./...` is clean.
- **Committed in:** 326e371 (Task 3)

**3. [Rule 3 - Blocking] Task 2's `<verify>` names a test that does not exist**

- **Found during:** Task 2 (the headless regression check)
- **Issue:** the plan's second verify line runs `go test ./test/ -run 'TestLog'`, and `./test/` holds `TestCLIContract`, `TestHostileRepositoryContentStaysInert` and the follow/PTY/readonly tests — no `TestLog`. The command exits 0 with "no tests to run", which the plan's own `<fails_when>` would not catch as a failure, so the check was silently vacuous as written.
- **Fix:** the regex was kept (it satisfies the plan's stated command and exit contract) and the full `go test ./test/ -count=1` run — 67 s, green — was taken as the real headless regression evidence, both at Task 2 and at Task 3.
- **Files modified:** none
- **Verification:** `go test ./test/ -count=1` passes in full; recorded in `.planning/WINDOWS.md` as an `unrun-verify` entry so the gap is visible at ship time.
- **Committed in:** n/a (process deviation)

**4. [Rule 1 - Bug] The plan's Task 3 prose contradicts its own acceptance criteria on the death-banner width**

- **Found during:** Task 3 (the banner width table)
- **Issue:** the prose says "at `W = 40` the short death form renders and at `W = 35` the long one", which is backwards against both the acceptance criteria ("the death banner renders `! live updates stopped - r to retry` at 35 and above and `! stopped - r to retry` between 24 and 34") and the UI-SPEC's E5 row.
- **Fix:** implemented the acceptance criteria and the UI-SPEC — long at W >= 35, short at 24 <= W < 35 — and pinned every boundary (24, 34, 35, 40, 41, 80) in `TestBannerWidth`, with the 35/41 constants derived from the literals' measured widths rather than restated.
- **Files modified:** internal/tui/live.go, internal/tui/live_test.go
- **Verification:** `go test ./internal/tui/ -run 'TestBanner|TestDegraded|TestReducedCoverage|TestRetryRebuild|TestBannerWidth' -count=1 -v` passes on every case.
- **Committed in:** 326e371 (Task 3)

---

**Total deviations:** 4 (3 blocking, 1 plan-text bug resolved against the locked spec)
**Impact on plan:** No scope creep and no deliverable dropped. Item 1 and 2 are compile/contract-forced single edits in files the plan already lists at the plan level; item 3 is a vacuous verify command whose intent was satisfied by the superset run; item 4 resolves a contradiction in favour of the acceptance criteria and the UI-SPEC, both of which agree. No prohibition was violated: no timer or ticker other than the 60 s label chain, no clock read during frame assembly, no synchronous follower work in `Update`, no watcher-death exit, and `runLog`/`runFollow` untouched.

## Issues Encountered

- **The plan's counter invariant needed a wider enforcement point than the plan described.** `g`-only clearing leaves `k`-back-to-the-top with a stale count, so the clearing moved into `followCursor` (the single landing path every movement goes through); `TestClearCounter` sweeps `{'k','k','k','g','j','G','0'}` and asserts the invariant after each.
- **The freeze fixture's arithmetic.** With a 5-row band in a 6-row pane, an arrival of two prepends re-anchors the cursor two rows further down without moving the offset — the test asserts offset 3, anchor `h0003` and counter 2 after the arrival, which is exactly the "view moves nothing" contract at a non-zero offset.
- **The tests never evaluate `labelTick()`'s command.** `tea.Tick` sleeps for its interval, so `TestLabelTick` asserts only that the command is non-nil and drives synthetic `labelTickMsg` values through `Update`; the real chain is pinned by inspection and by the human check in coverage item D7.
- **The two golden fixtures did not move.** Both are under the 30-day threshold, so the regenerated bytes equal the committed ones; `TestGoldenFrames` ran without `-update` and `TestGoldenColourOverlay` confirms the profile-gated styling is still the only difference in the coloured frame. This is a non-change worth stating because the plan listed both fixtures as movable.

## User Setup Required

None - no external service configuration required.

## Known Stubs

None. No placeholder literal, hardcoded empty value or unwired data source was introduced: the counter, the banners and the age labels all read live model state, and the one seam that is a no-op in tests (`m.send`) is assigned `Program.Send` in `Run` before the program starts.

## Threat Flags

None beyond the plan's threat model. The only new surface is the model's follower lifecycle (T-02-25/T-02-26), mitigated as the register requires: `Close()` runs before the replacement is built, the rebuild is reachable only through `r`, the work is a command on its own goroutine, and the `-race` run covers the concurrent access to the handle. No new dependency, endpoint, file-access pattern or schema change entered the diff.

## Next Phase Readiness

- LOG-08 and LOG-09 are implemented and proven, and the phase's three success criteria are now all reachable: the view never moves on its own (02-03/02-05), ages stay true without a git event (02-05), and liveness failures are visible with `r` as the repair (02-05).
- `internal/tui/live.go` is the one file 02-06 extends: its `footerState` precedence list already reserves the first three slots for the copy confirmation, `searching...` and the `filter:` marker, and `banner()`/`bannerVisible()` are the only readers of `degraded`/`reducedCoverage`.
- The `follower` interface is the seam a future plan can extend without touching `follow`; `SetQuery` is deliberately not on it yet because this plan's `r` never changes scope.
- One item remains genuinely human: watching a live pane for a minute to see the labels advance and the counter/banner read well (coverage item D7). Everything else is asserted by test.
- No blockers.

---

*Phase: 02-live-log-view*
*Completed: 2026-09-13*

## Self-Check: PASSED

- Both files created by this plan exist on disk: `internal/tui/live.go`, `internal/tui/live_test.go`.
- All five task commits exist: `414fb51`, `e8f4dcf`, `7da8543`, `c88417c`, `326e371`.
- `commits: 5` is measured from the ledger base `0594507ab8349c3967d1cdb87c27aa5d6e623bda` (`git rev-list --count` at SUMMARY write; the docs commit that carries this file is the sixth commit after the base and is not counted here, matching the 02-03/02-04 convention).
- `actuals.tokens: 16472` is chars/4 over the realized diff (65,890 chars across the plan's 8 files), the same measure that reproduces 02-04's recorded 23,475.
