---
phase: 04-recap-dashboard-derived-kpis
plan: 04
subsystem: ui
tags: [tui, bubbletea, fsnotify, watcher, debounce, live-refresh, keep-last-good, golden-tests, go]

# Dependency graph
requires:
  - phase: 04-recap-dashboard-derived-kpis
    provides: "04-01's recap report and its parse seam, 04-02's drill-down levels and identity-carrying selection, 04-06's empty and zero-phase states"
provides:
  - "planningSource / planningWatcher: a coarse bounded `.planning/` watch set, a debounce timer created stopped, serialized parses on the source's own goroutine, an epoch stamp on every message, a typed registration failure and an idempotent Close"
  - "recapStale / recapUpdating: D-15's keep-last-good policy and D-16's two freshness literals in the footer's state zone"
  - "planningDegradedLabel / bothWatchersLabel: the banner band's planning clause and the composed floor that keeps both watchers' facts at every width"
  - "recapReanchor / vanishedLabel: D-17's identity-preserving refresh and its announced ascent"
  - "the PTY live-write leg: `.planning/` writes reach the recap with no key pressed"
affects: [04-05, 05-tools]

actuals:
  tokens: 28289
  tasks: 3
  commits: 4
plan_head_before: 3a1b603cea32f799444c773d113a1fbc2a1a0130

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Debounce armed only by an event: the timer is created stopped and the quiet-period test asserts silence rather than trusting the call sites"
    - "Parses serialized on the source's own goroutine: concurrency is impossible by construction, not by a lock"
    - "Epoch guard on every async message, so a torn-down source's output can never move another view's frame"
    - "Keep-last-good on a torn or failed parse, with the disclosure in the footer rather than in the body"
    - "Identity-anchored refresh (phase id, plan file) with an announced ascent when the anchor is gone"

key-files:
  created:
    - internal/tui/recapsource.go
    - internal/tui/recapsource_test.go
    - internal/tui/testdata/golden-recap-stale-80x24.golden
    - internal/tui/testdata/golden-recap-updating-80x24.golden
  modified:
    - internal/tui/model.go
    - internal/tui/live.go
    - internal/tui/recap.go
    - internal/tui/view.go
    - internal/tui/live_test.go
    - internal/tui/recap_test.go
    - test/recap_pty_test.go

key-decisions:
  - "The freshness pair outranks the copy confirmation and the search prompt in the state zone: the pair describes the whole frame's currentness, so a transient `copied` must not be able to hide that the picture is behind (D-16 leaves the position to discretion)."
  - "The planning banner is drawn only while the recap is the view being drawn, while the flag survives the view switch: outside the recap no planning source exists and `r` retries nothing, yet no key press may silently clear the verdict."
  - "The composed banner floors at `! watchers degraded - r` rather than dropping a clause: a frame showing one failure reads as healthy on the other (D-12, T-04-18), and the wording keeps a merely narrowed follower from being dressed as a death."
  - "`planningErr` is retired by a successful registration, never by a key press: the error describes the state at exit."
  - "The ascent announcement clears in `updateKey` rather than in recapKey, so Tab retires it too."
  - "A discarded parse (torn or failed over a good model) neither re-anchors nor announces: the frame never moved, so there is nothing to say."

requirements-completed: [RECAP-03]

coverage:
  - id: D1
    description: "A write anywhere under `.planning/` reaches the recap within about a second, with no polling and no key pressed"
    requirement: RECAP-03
    verification:
      - kind: unit
        ref: "internal/tui/recapsource_test.go#TestRecapSource"
        status: pass
      - kind: e2e
        ref: "test/recap_pty_test.go#TestRecapPTY (live-write leg: the ROADMAP is rewritten while the binary sits on the recap)"
        status: pass
    human_judgment: false
  - id: D2
    description: "A torn or failed parse keeps the last good model with the dim `stale` literal, a red `updating…` marks a write in flight, one literal at a time, neither cleared by time, and an unflagged frame is byte-identical to the frozen one"
    requirement: RECAP-03
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestTornKeepsLastGood"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapFreshness"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGoldenRecapStale"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGoldenRecapUpdating"
        status: pass
    human_judgment: false
  - id: D3
    description: "The planning source lives exactly as long as the recap view is visible, a retired epoch lands nowhere, and a registration that cannot cover the watch set is loud in the banner band until a registration actually succeeds"
    requirement: RECAP-03
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapLifetime"
        status: pass
      - kind: unit
        ref: "internal/tui/live_test.go#TestPlanningBanner"
        status: pass
    human_judgment: false
  - id: D4
    description: "A refresh preserves the level, the selected entity (by identity) and the scroll, and a vanished selection ascends to its nearest existing parent and announces it until the next key press"
    requirement: RECAP-03
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapReanchor"
        status: pass
    human_judgment: false
  - id: D5
    description: "The spec-less resolutions this plan committed to: one parse per burst with no concurrent parses, the torn first parse publishing with the badge rather than a blank body, a removed `.planning/` tree reported as a loud source failure, and registration failure mapping to the banner band rather than the footer. Also the visual register of the pair and the composed banner's floor wording."
    verification: []
    human_judgment: true
    rationale: "The plan's <assumptions> block records these as flagged and unverified — no UI-SPEC exists for Phase 4, so the RECAP-03 probe ran unclassified. Tests hold the chosen behavior, but whether the choices are the right product ones (in particular the red-for-both composed banner and the floor literal's wording) is the phase UAT's call, not a test's."

# Metrics
duration: 35min
completed: 2026-09-14
status: complete
---

# Phase 04 Plan 04: Live Recap Summary

**A debounced `.planning/` watcher whose lifetime is the recap view's own: torn writes keep the last good model behind a dim `stale` badge, `updating…` marks writes in flight, a failed registration is loud in the banner band, and a refresh keeps the user's place by identity or says that it moved.**

## Performance

- **Duration:** ~35 min
- **Started:** 2026-09-14T17:07:00Z
- **Completed:** 2026-09-14T17:42:00Z
- **Tasks:** 3
- **Files modified:** 11 (4 created, 7 modified)

## Accomplishments

- A write under `.planning/` reaches the screen with no key pressed — proven end-to-end under a real PTY by rewriting the repository's `ROADMAP.md` while the binary sits on the recap.
- Keep-last-good holds through a torn or failed parse: the body is never blanked, the figures never change, and the disclosure is the dim `stale` literal; the first-ever torn parse publishes with the badge instead of an empty body.
- The footer's state zone keeps D-16's pair one at a time (`updating…` bold red outranking `stale` dim), and neither literal is ever cleared by elapsed time — asserted across label ticks, not inspected.
- The source exists exactly while the recap is visible: the log view performs no planning parse and builds no source, a closed source's messages land nowhere on their retired epoch, and re-entry parses afresh.
- A registration that cannot cover the watch set is loud, the failure's text reaches stderr after exit and never a frame, a failed `r` keeps the banner up, and only a registration that actually succeeds clears it.
- D-17's refresh preserves level, identity and scroll — matched by phase id and plan file, never by index — and a vanished selection ascends to its nearest existing parent with `selection removed - moved up` in the state zone until the next key press.
- Every golden frozen before this plan is byte-identical after it, including the unflagged recap frames and every log-view frame.

## Task Commits

Each task was committed atomically:

1. **Task 1: A debounced `.planning/` source that never polls** - `40e8214` (feat)
2. **Task 2: Keep the last good model — the stale and updating literals** - `eb7dc6c` (feat)
3. **Task 3: Lifetime, the escape hatch, loud failure, and a refresh that keeps your place** - `83f6cc9` (feat)
4. **Task 3 follow-up: assert the recap's retry reaches the running source** - `ac13070` (test)

**Plan metadata:** this commit (docs: complete plan)

## Files Created/Modified

- `internal/tui/recapsource.go` - the planning source: coarse bounded watch set (root + `.planning` + real dirs to depth 8, never through a symlink), a debounce timer created stopped, serialized parses on its own goroutine, epoch-stamped messages, `planningWatchError`, `Force`, idempotent `Close`
- `internal/tui/recapsource_test.go` - `TestRecapSource`: one-write/one-parse after the debounce, burst coalescing, quiet-tree silence, one further parse for a write during a parse with no concurrency, `Close` idempotence, typed registration failure naming the path
- `internal/tui/testdata/golden-recap-stale-80x24.golden`, `internal/tui/testdata/golden-recap-updating-80x24.golden` - the two freshness frames
- `internal/tui/model.go` - `planningMsg` keep-last-good and freshness transitions, `planningBusyMsg`, `planningWatchErrMsg` and its epoch guard, `planningDegraded`/`planningErr`, source lifetime on view entry/exit, the stderr line after exit, the ascent announcement cleared in `updateKey`
- `internal/tui/live.go` - D-16's pair at the head of the recap's state zone, `planningDegradedLabel` and the `bothWatchersLabel` floor, banner composition (`followerPair`, `pickWidth`, `planningBanner`, `bothBanners`, `bannerVisible`)
- `internal/tui/recap.go` - `vanishedLabel`, `recapState.vanished`, `recapReanchor`, and `r` routing to `Force` or to a fresh source
- `internal/tui/view.go` - the freshness literal subject to the state zone's real budget and drop ladder
- `internal/tui/live_test.go` - `TestPlanningBanner`: width-keyed pair, the view gating, and the composition table down to the floor literal
- `internal/tui/recap_test.go` - `TestTornKeepsLastGood`, `TestRecapFreshness`, `TestRecapLifetime`, `TestRecapReanchor`, plus the parse-seam retarget in `TestViewSwitchState`
- `test/recap_pty_test.go` - the live-write leg appended to `TestRecapPTY`

## Decisions Made

- **The pair's precedence.** `updating…`/`stale` sit at the head of the recap's state zone, above the copy confirmation and the search prompt. This departs from RESEARCH A6's suggested position; D-16 leaves the position to discretion and fixes only the pair's internal order, and the frame's currentness is the one thing a transient view-local literal must not be able to hide.
- **A view-anchored banner.** The planning clause is drawn only while the recap is the drawn view (`planningBannerVisible`), because outside it there is no planning watcher to name and `r` retries nothing; the flag is kept across the switch so no key press ever silently clears the verdict, and re-entry publishes a fresh registration outcome either way.
- **Composition never drops a fact.** When both watchers are degraded the row carries both clauses, widest fit first, and falls back to one floor literal that names both and the one retry key. The composed row takes red, because a failed registration is an error while narrowed coverage is not.
- **`planningErr` retires on success**, not on a key press: it describes the state at exit, and the state is watching again.
- **A discarded parse neither re-anchors nor announces** — the frame did not move, so an ascent statement would be a lie about a screen that never changed.
- **`r` bypasses the debounce and nothing else**: it reaches the running source (no rebuild, no second source) or starts the one that failed to register.

## Deviations from Plan

### Placement and interpretation deviations

**1. `TestRecapLifetime` and `TestRecapReanchor` live in `internal/tui/recap_test.go`, not `recapsource_test.go`**
- **Found during:** Task 3
- **Issue:** The plan's `<files>` for Tasks 2 and 3 listed the new model-level tests in `recapsource_test.go`, whose charter is the real-filesystem source tests (`TestRecapSource` and its tree).
- **Fix:** The lifetime, torn-policy, freshness and re-anchor tests were appended to `recap_test.go`, beside the recap fixtures and the switch test they extend. No assertion changed; only the file holding them.
- **Verification:** `go test ./internal/tui/ -count=1` green; every named test the plan's verify patterns match exists exactly once.
- **Committed in:** `eb7dc6c`, `83f6cc9`

**2. The planning banner is view-anchored, and its flag survives the switch**
- **Found during:** Task 3
- **Issue:** D-14's banner could be read as "the frame's banner band, always". Drawing it on the log view would name a watcher that is not running and offer an `r` that cannot retry it.
- **Fix:** `planningBannerVisible()` gates the clause on `m.view == viewRecap` while `m.planningDegraded` is deliberately kept, and `bannerVisible()` accounts for the row only when the clause owns one.
- **Verification:** `TestPlanningBanner` (the log frame carries neither the literal nor the row) and `TestRecapLifetime` (the verdict survives the switch).
- **Committed in:** `83f6cc9`

**3. The composed banner floors at a single literal rather than dropping a clause**
- **Found during:** Task 3
- **Issue:** At the 24-cell floor no two-clause row fits (`both` clauses joined are 32 cells at their narrowest), and the plan forbids dropping either fact.
- **Fix:** `bothWatchersLabel = "! watchers degraded - r"` (23 cells) is tried after the four two-clause candidates. Its wording names both watchers and the single retry key without dressing a merely narrowed follower as a death.
- **Verification:** the composition table in `TestPlanningBanner` asserts the floor literal at `minWidth` for both the death and the coverage cases.
- **Committed in:** `83f6cc9`

**4. The ascent announcement clears in `updateKey`, not in `recapKey`**
- **Found during:** Task 3
- **Issue:** The plan said "clears on the next key press, following the existing state literals' clearing convention". `recapKey` never sees Tab, which the shared branch handles above the recap's table.
- **Fix:** `m.recap.vanished = false` sits beside `m.clearCopy()` in `updateKey`, so every key — including the view switch — retires it.
- **Verification:** `TestRecapReanchor` asserts both the clear-on-`j` and the survival across a label tick.
- **Committed in:** `83f6cc9`

**5. The `r`-forces-a-running-source assertion was added after Task 3's commit**
- **Found during:** Task 3's acceptance review
- **Issue:** The acceptance criterion "`r` in the recap re-parses immediately and rebuilds a source that failed to register" had its rebuild half proven and its immediate-re-parse half unasserted (the stub's `forces` counter was collected but never checked).
- **Fix:** `TestRecapLifetime`'s first leg now presses `r` on a running source and asserts the force count, the absent command and the unchanged source count.
- **Verification:** the leg passes on its own and in the full package run.
- **Committed in:** `ac13070` (a separate commit rather than an amend)

---

**Total deviations:** 5, all placement/interpretation fixes within the plan's stated discretion — no architectural change, no scope added.
**Impact on plan:** Every deviation preserves a plan invariant that a literal reading would have broken (no dropped fact, no falsely-drawn banner, no stale verdict cleared by a key press). No auto-fix rules were triggered: no bug, no missing critical functionality and no blocking issue was found in this plan's own changes.

## Issues Encountered

- **Two test failures during Task 3, both in the new tests rather than in the code.** The composition cases set only `m.degraded` and never `m.reducedCoverage`, so the follower's pair was absent and `banner()` returned the planning clause alone; fixed by driving both flags from the table. And `bothBanners` initially varied only the planning clause's form, so a wide follower form that fits alone could not fit beside any planning clause and the composition fell to the floor at 60 cells although a narrower pairing fits; fixed by generating all four form combinations and sorting them widest-first by measured width.
- **One frame-geometry failure while asserting banner frames.** Setting `m.width` and the flags then calling `m.render()` left the recap viewport at its pre-banner height, so the frame came out one row too tall; the assertions now go through `renderRecapFrame`, which sends the resize the way the program does.
- No out-of-scope failures were hit: `go test ./... -count=1` ran green including the two known load-flaky tests (`test/follow_integration_test.go`, `internal/watch`), so nothing was appended to `deferred-items.md`.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- RECAP-03 is complete end to end; the recap is now the live status board the phase goal describes, with 04-05 (verification failures and human checkpoints) the only plan left in this phase.
- The banner composition, the freshness pair and the ascent literal are the three new surfaces a reviewer may want to look at by eye — they are listed as D5 in the coverage block for UAT rather than auto-passed.
- No new dependency entered `go.mod`, and the read-only proofs (`TestReadOnly`, `TestRecapCurrentRepository`) still pass with a watcher running: the digest of `.planning/` is unchanged across a full recap session.

---
*Phase: 04-recap-dashboard-derived-kpis*
*Completed: 2026-09-14*

## Self-Check: PASSED

- All four files this plan created exist on disk (`internal/tui/recapsource.go`, `internal/tui/recapsource_test.go`, both freshness goldens) plus this SUMMARY.
- All four commits exist in the repository history: `40e8214`, `eb7dc6c`, `83f6cc9`, `ac13070` — FOUND.
- `actuals.commits: 4` is the ledger measurement taken at SUMMARY-write time — `git rev-list --count 3a1b603cea32f799444c773d113a1fbc2a1a0130..HEAD` over the four task commits, before the plan-metadata commit that carries this file. The count at any later HEAD is larger by that commit and by every plan committed after it.
