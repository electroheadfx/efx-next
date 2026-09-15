---
phase: 05-measured-kpis-hardening
plan: 07
subsystem: testing
tags: [go, soak, leak-detection, goroutines, file-descriptors, fsnotify, kqueue, process-groups, orphan, read-only, e2e, robust-02]

requires:
  - phase: 05-measured-kpis-hardening
    provides: "The follower, its watcher and the HEAD-fingerprint refresh the soak drives in-process through the model's own Update (05-01, 05-03)"
  - phase: 05-measured-kpis-hardening
    provides: "measured.Load, the Runner's process-group kill and the Classification the run rows render — the lifetime the runner and orphan rounds hold to account (05-03)"
  - phase: 05-measured-kpis-hardening
    provides: "The measured band, the run keys and the output page whose surfaces the read-only round now covers (05-04, 05-05, 05-06)"
provides:
  - "internal/tui/soak_test.go — an in-process soak over four sequential stressors with a named-descriptor instrument, a bounded settle and a closing liveness probe"
  - "watch.Watcher.Drop and the follower's bounded Create-event reaper, closing the descriptor leak the soak found: fsnotify announces a file before it registers it, so an unlink inside that window holds the descriptor for the process's life"
  - "Runner repetition and concurrency coverage — sequential and concurrent runs through one runner, and a child that ignores SIGTERM, all leaving nothing alive"
  - "test/orphan_test.go — quit-mid-run and quit-after-accumulation proved end to end by process-group probe"
  - "The read-only round extended to the recap's measured side and a configured command run"
affects: []

actuals:
  tokens: 13524
  tasks: 3
  commits: 4
plan_head_before: 9290a7c249bd2562cd420e419c0dba4f8c48ef05

tech-stack:
  added: []
  patterns:
    - "A leak is proven by return-to-baseline: sample the counts, apply the stressors in sequence, settle with a bounded backoff, compare counts to counts — never to an absolute number, which would encode one machine's runtime configuration"
    - "The soak ends by proving the system still works: a quiet process with a dead watcher passes every count assertion, so the final step requires a further change to reach the model"
    - "Test-originated evidence over rendered output: fixtures write their own pids and completions into files the test owns, because the renderer skips a frame byte-identical to its predecessor and identical repeated runs can leave a single repaint"
    - "Processes are identified by group: the fixture command records its pid — its group's id, because every run is made its own group leader — and the assertion is a signal-0 probe of that group, never a name match or a tree walk rooted at the shared group"

key-files:
  created:
    - internal/tui/soak_test.go
    - test/orphan_test.go
  modified:
    - internal/measured/runner_test.go
    - test/readonly_test.go
    - test/harness_test.go
    - internal/watch/watch.go
    - internal/follow/follow.go

key-decisions:
  - "The soak's stressors run in sequence, not concurrently (A-05-16): a concurrent soak's failure is ambiguous between a leak and a race, while the leaks this phase can cause are lifecycle leaks, which sequencing reproduces"
  - "The descriptor instrument names what is open rather than counting alone, through the platform reporter, because five more descriptors says nothing about which lifecycle leaked them — and Darwin's fdescfs refuses readlink on /dev/fd/N, so the reporter is the portable spelling"
  - "The soak's descriptor helpers live behind a named baseline and a bounded settle (40 attempts, 250 ms backoff): exceeding the bound is a failure that prints the counts, never a silent pass, and no fixed sleep stands in for synchronization"
  - "fsnotify's internal child registrations are invisible to WatchList, so the follower keeps a bounded recency list of the paths a Create event announced and reaps a path that no longer exists on the next tick — the Create event is the only handle that registration ever gets"
  - "The accumulation case judges a run by the command's own appends rather than by the rendered line: identical repeated runs can repaint nothing, so a text wait cannot count them, and a press is retried because the model ignores one while a run is in flight (single flight, one runner)"
  - "The read-only round's new operations are driven as PTY sessions, because the measured refresh starts on entering the recap and the run keys are bound only on its root frame"
  - "The fixture configuration for the run round is written into the repository's working tree before the baseline and stays untracked: measured.Load reads the project root's ConfigFileName and no flag or environment variable points elsewhere, while the command's own working state lives in test-owned temp directories"

requirements-completed: [ROBUST-02]

coverage:
  - id: D1
    description: "The instrumented soak drives commits, checkouts, view switches and command runs in sequence, asserts goroutine and descriptor counts return to baseline, and ends by requiring a further change to reach the model"
    requirement: "ROBUST-02"
    verification:
      - kind: integration
        ref: "internal/tui/soak_test.go#TestSoakLeakFree"
        status: pass
    human_judgment: false
  - id: D2
    description: "The runner leaves nothing alive under sequential and concurrent repetition, including a child that ignores SIGTERM"
    requirement: "ROBUST-02"
    verification:
      - kind: unit
        ref: "internal/measured/runner_test.go#TestRunnerRepeatedRunsLeaveNothing"
        status: pass
      - kind: unit
        ref: "internal/measured/runner_test.go#TestRunnerStubbornChildKilled"
        status: pass
    human_judgment: false
  - id: D3
    description: "Quitting the tool while a configured command runs, and after repeated completed runs, leaves no process group behind"
    requirement: "ROBUST-02"
    verification:
      - kind: e2e
        ref: "test/orphan_test.go#TestNoOrphanOnQuitMidRun"
        status: pass
      - kind: e2e
        ref: "test/orphan_test.go#TestNoOrphanAfterRepeatedRuns"
        status: pass
    human_judgment: false
  - id: D4
    description: "The state-based read-only round covers the recap's measured side and a configured command run"
    verification:
      - kind: e2e
        ref: "test/readonly_test.go#TestReadOnly"
        status: pass
    human_judgment: false
  - id: D5
    description: "Watch registrations that outlive their files are reaped, restoring the descriptor count after ref churn"
    requirement: "ROBUST-02"
    verification:
      - kind: integration
        ref: "go test ./internal/follow/ ./internal/watch/ -count=1"
        status: pass
      - kind: integration
        ref: "internal/tui/soak_test.go#TestSoakLeakFree"
        status: pass
    human_judgment: false

duration: 39min
completed: 2026-09-15
status: complete
---

# Phase 05 Plan 07: Leak-Free Soak, Runner Lifecycle and Orphan Proof Summary

**An in-process soak over four sequential stressors that found and closed a real descriptor leak, plus runner repetition/concurrency coverage and end-to-end proof that quitting leaves no process group and running continues to write nothing**

## Performance

- **Duration:** 39 min (measured from the plan ledger's base to the final task commit; the session was compacted mid-plan, so this is elapsed execution time rather than one continuous sitting)
- **Started:** 2026-09-15T13:50:51Z (ledger base 9290a7c)
- **Completed:** 2026-09-15T14:26:42Z
- **Tasks:** 3 of 3
- **Files modified:** 7 (5 created/modified by the tasks, 2 production files by the deviation fix recorded below)

## Accomplishments

- The soak proves the four lifetimes this phase added end: repeated commits, checkouts, view switches and command runs leave goroutine and descriptor counts at their settled baseline, and the run ends only after proving the watcher still fires — because a quiet process with a dead watcher passes every count assertion.
- The soak found a real leak on its first honest run: `.git/packed-refs.lock`, held for the life of the process after ref churn. fsnotify announces a Create before it opens the registration, so a file unlinked inside that window is never deregistered; the fix (`watch.Watcher.Drop` plus a bounded Create-event reaper in the follower) is committed separately as a deviation fix.
- The runner's lifecycle is asserted under repetition: eight sequential runs and eight concurrent runs through one runner leave every group gone and the goroutine count settled, and eight runs of a child that ignores SIGTERM all end within the bound rather than at the group-kill delay.
- The orphan promise (ROBUST-02) is proved end to end against the built binary: quitting mid-run leaves neither the group leader nor its child, and quitting after five completed runs leaves no residue — both identified by the process-group id the fixture records, with every failure naming the survivor.
- The read-only promise is re-proved over the two new operations: the recap's measured side and a configured command run both leave the index mtime, `git status`, HEAD, the lock-file walk and the recursive `.planning/` digest untouched.

## Task Commits

Each task was committed atomically:

1. **Task 1: The leak-free soak** — `b17dbaf` (test)
2. **Task 2: The runner under repetition and concurrency** — `bb7c727` (test)
3. **Task 3: Read-only extension and the orphan proof** — `7227a13` (test)

**Deviation fix (Rule 1):** `af096cf` (fix: reap watch registrations that outlive their files)

**Plan metadata:** the SUMMARY commit follows this file.

## Files Created/Modified

- `internal/tui/soak_test.go` — the in-process soak: baseline, four stressors in sequence, bounded settle, named-descriptor attribution on failure, and the closing liveness probe. It drives the real model, follower, watcher and planning source; a soak over a double would prove the double is clean.
- `internal/measured/runner_test.go` — `TestRunnerRepeatedRunsLeaveNothing` (sequential runs with per-run pidfiles, and concurrent runs whose outcomes are collected and asserted on the test goroutine) and `TestRunnerStubbornChildKilled` (a helper child that ignores SIGTERM).
- `test/orphan_test.go` — `TestNoOrphanOnQuitMidRun` and `TestNoOrphanAfterRepeatedRuns`, plus their fixture helpers: the config writer, the PTY drive to the recap root, and the group probe.
- `test/readonly_test.go` — two new rounds inside `TestReadOnly`: `recap measured` and `configured command run`, each re-running the existing untouched-state assertions rather than adding a second kind of check.
- `test/harness_test.go` — the `ptySession.pid` accessor, so a failure that names a survivor can name the binary it belonged to.
- `internal/watch/watch.go` — `Watcher.Drop`: closes the registration fsnotify still holds for a path that no longer exists, and leaves a live path strictly alone.
- `internal/follow/follow.go` — the bounded Create-event recency list (`createdCap`) and its reaper, run at the top of the tick before the fingerprint gate can return early.
- `internal/tui/model_test.go` — unchanged; the soak used the existing fixtures, exactly as planned.

## Decisions Made

- The soak is sequenced, not concurrent (A-05-16): a concurrent soak's failure is ambiguous between a leak and a race, and the leaks this phase can cause are lifecycle leaks.
- Counts are compared to a baseline sampled in the same process, never to absolute numbers; the named-descriptor sample is taken at the baseline and on the failure path only, so the settle loop stays cheap and a failure still says which path grew.
- The leak fix reaps by path from the Create events the follower already receives, because fsnotify's internal child registrations cannot be enumerated — `WatchList` returns only what a caller explicitly added — and `Remove` resolves a path internally, so a path known to be gone is enough.
- The accumulation case judges runs by the command's own appends; a rendered line can no longer count them because the renderer skips a frame byte-identical to its predecessor.
- The orphan tests identify processes by recorded group id — no name matching, no tree walk rooted at this test's own group, which would traverse the test runner and the developer's shell.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Reaped watch registrations that outlive their files**
- **Found during:** Task 1 (the soak) — the descriptor count did not return to baseline after ref churn, in 6 of 6 pre-fix runs, and the named sample attributed the survivor to `.git/packed-refs.lock`.
- **Issue:** fsnotify sends the Create event before its internal registration opens a descriptor on the new file; a lock file unlinked inside that window keeps a registration whose delete event never arrives, so the descriptor is held for the process's life. `WatchList` cannot find it (only explicit Adds are listed) and the public API offered no way to release a known-gone path.
- **Fix:** `watch.Watcher.Drop(path)` — Lstat-guarded, so a live path's coverage is never ended — called from the follower's tick over a bounded recency list of Create-announced paths. The reaper runs before the fingerprint gate's early return, because returning a churned repository to its baseline is not conditional on the repository having changed.
- **Files modified:** `internal/watch/watch.go`, `internal/follow/follow.go` — both outside the plan's `files_modified` set, which the plan sanctions: "this plan changes no production code unless the soak finds a defect; if it does, the fix is a separate, small change recorded in the summary rather than a quiet edit inside this plan's tasks" (`<prior_plan_dependency>`).
- **Verification:** the soak (previously failing on descriptors at every stage after ref churn) passes on three consecutive runs; `internal/follow` and `internal/watch` package tests green; the full suite green.
- **Committed in:** `af096cf`, separate from every task commit.

---

**Total deviations:** 1 auto-fixed (Rule 1)
**Impact on plan:** The fix is the plan working as designed — the instrument found a defect the phase had shipped, and closing it is what lets the soak's descriptor assertion mean anything. No scope creep: the change is 93 added lines in two files, both behind the plan's own sanction.

## Issues Encountered

- The soak's view-switch stressor first failed at settle with the planning source still alive; the cause was the stressor ending inside the recap view, so the source it had built was legitimately still running. Fixed by pressing in and back out in pairs, which is what the record asks the model to do anyway.
- The soak's final liveness check fataled on the first stale window still in the buffered inbox; it now drains non-matching windows and fails only when the wanted HEAD never arrives, naming the head that last did. A check that cannot tell "arrived too late" from "never arrived" costs the next reader a debugging session.
- `TestNoOrphanAfterRepeatedRuns` first failed waiting on the rendered `build: 0 errors` line. Two compounding causes: the renderer dedupes byte-identical frames, so identical repeated runs can produce a single repaint; and a first-occurrence text wait can never be satisfied once an earlier identical row sits before the mark. The accumulation case now counts the fixture's own appends and retries the key, and the shared wait helper was replaced with last-occurrence semantics where a mark is involved.
- `.planning/milestone.lock` is present and untracked in the working tree. It is pre-existing, was not created or touched by this plan, and was deliberately left neither staged nor removed.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- This plan closes phase 05: with its suite green, KPI-02, KPI-04, KPI-05, KPI-06 and ROBUST-02 all have an automated assertion, and `/gsd-validate-phase 05` can populate 05-VALIDATION.md's task-level rows against them.
- ROBUST-02 is marked complete on the strength of this plan's three gates (soak, runner, orphan); the phase's remaining requirement rows are closed by their owning plans, not this one.
- The full suite (`go test ./... -count=1`) is green in about 2 minutes, inside the 600 s budget the post-merge run allows.

## Self-Check: PASSED

- `internal/tui/soak_test.go` exists; `internal/measured/runner_test.go`, `test/readonly_test.go`, `test/harness_test.go` exist and are modified; `test/orphan_test.go` exists.
- Commits verified: `af096cf`, `b17dbaf`, `bb7c727`, `7227a13` all present in `git log`.
- Plan-level verification run verbatim from the plan: SOAK-STABLE printed after three consecutive green soak runs; `go test ./internal/measured/ -run TestRunner -count=1 -race -timeout 120s` green; `go test ./test/ -run 'TestReadOnly|TestNoOrphan' -count=1` green; `go test ./... -count=1` green.
- No stubs: every file is test code or a production helper; no placeholder, TODO or hardcoded empty value flows to a rendering path.

---
*Phase: 05-measured-kpis-hardening*
*Completed: 2026-09-15*
