---
phase: 01-headless-foundation
plan: 02
subsystem: liveness
tags: [watch, fsnotify, debounce, fingerprint, follow, ndjson, kqueue]
requires:
  - 01-01 # git.Extract, git.ReadHead, git.RefsList, log.GuardedExtract, log.Fingerprint, log.Slice, render.WriteEnvelope, render.WriteText
provides:
  - bounded directory-only watch set with health tracking (internal/watch)
  - debounce plus gc-invariant fingerprint refresh gate (internal/follow)
  - "--follow NDJSON stream, TTY full repaint, and the watcher-death contract"
  - "git.HeadSHAIn(ctx, dir) — HEAD resolved in an explicit git directory"
affects:
  - cmd/efx-next # --follow surface added to the log command
  - internal/git # HeadSHA now delegates to HeadSHAIn
tech-stack:
  added:
    - "github.com/fsnotify/fsnotify v1.10.1 (direct dependency; kqueue backend on macOS)"
  patterns:
    - one fsnotify watcher per follower, directory watches only, bounded path set
    - stop-then-drain-then-Reset timer reuse for the debounce window
    - sha256(HEAD contents + 0x00 + for-each-ref) as a gc-invariant refresh gate
    - typed Op/Path/Err error wrapping with errors.Join for watcher death
    - emit callback injection so the model consumer decides the output surface
key-files:
  created:
    - internal/watch/watchset.go
    - internal/watch/watch.go
    - internal/watch/watch_test.go
    - internal/follow/follow.go
    - internal/follow/follow_test.go
    - test/harness_test.go
    - test/follow_integration_test.go
  modified:
    - cmd/efx-next/main.go
    - internal/git/discover.go
    - go.mod
    - go.sum
key-decisions:
  - "Debounce window is a 100 ms unexported constant (debounceWindow), deliberately not a flag and not an environment override"
  - "The watch set keeps its full bounded directory list and fails loudly rather than degrading silently under fd pressure"
  - "isRegistered consults the bounded set's expected paths, never the live kernel watch list, because fsnotify drops a registration before dispatching the Remove/Rename that named it"
  - "The --follow text guard keys on Profile.Terminal and never on Profile.Enabled: colour and terminal-ness are independent decisions"
  - "Windowing happens on parsed commits after the replay-from-root extraction, so raccord rows are never counted"
patterns-established:
  - "TDD RED/GREEN per task: a failing-assertion test commit, then an implementation commit that leaves the tests unchanged"
  - "Integration tests drive the built binary as a subprocess against real temporary repositories; nothing mocks git or kqueue"
  - "Quiet-period assertions measure absence over 1500 ms against a 3 s refresh budget, so a false negative can never pass"
requirements-completed: [LOG-02, ROBUST-04]
coverage:
  - id: D1
    description: "Bounded directory-only watch set (.git, refs, refs/heads required; refs/tags, refs/remotes, logs optional)"
    requirement: "LOG-02"
    verification:
      - kind: unit
        ref: "internal/watch/watch_test.go#TestBuildFreshRepository"
        status: pass
      - kind: unit
        ref: "internal/watch/watch_test.go#TestRegisterSkipsAbsentOptionalPaths"
        status: pass
      - kind: unit
        ref: "internal/watch/watch_test.go#TestWatchListContainsOnlyDirectories"
        status: pass
      - kind: integration
        ref: "test/follow_integration_test.go#TestFollowDegradedWatchSetIsVisible"
        status: pass
    human_judgment: false
  - id: D2
    description: "Debounce plus gc-invariant fingerprint gate: exactly one refresh per observable change"
    requirement: "LOG-02"
    verification:
      - kind: unit
        ref: "internal/follow/follow_test.go#TestDebounceCoalescesABurstIntoExactlyOneFire"
        status: pass
      - kind: unit
        ref: "internal/follow/follow_test.go#TestGateEmitsOnceOnFingerprintChange"
        status: pass
      - kind: unit
        ref: "internal/follow/follow_test.go#TestNoEmitWhenUnchanged"
        status: pass
      - kind: unit
        ref: "internal/follow/follow_test.go#TestFingerprintGCIsInvariant"
        status: pass
      - kind: integration
        ref: "test/follow_integration_test.go#TestFollowEmitsExactlyOneLinePerCommit"
        status: pass
      - kind: integration
        ref: "test/follow_integration_test.go#TestFollowWorkingTreeSaveEmitsNothing"
        status: pass
    human_judgment: false
  - id: D3
    description: "Watcher-death contract: a dead follower is loud (stderr, non-zero exit, final NDJSON error object)"
    requirement: "LOG-02"
    verification:
      - kind: unit
        ref: "internal/follow/follow_test.go#TestHealthOnRemoveUnrestorableDirectoryIsWatcherDeath"
        status: pass
      - kind: unit
        ref: "internal/follow/follow_test.go#TestGateFingerprintErrorTerminatesTheFollower"
        status: pass
      - kind: integration
        ref: "test/follow_integration_test.go#TestFollowWatcherDeathIsLoud"
        status: pass
    human_judgment: false
  - id: D4
    description: "GitHub-style live pane look and feel of the TTY repaint"
    verification: []
    human_judgment: true
    rationale: "Flicker, cursor placement and visual stability cannot be observed through the NDJSON stream — the pty probe confirms ordering and repaint count only (clear-screen at byte 0, diagnostic at byte 123, exactly one repaint in 2.5 s idle). Whether the live repaint reads as a smooth GitHub-style pane in a real herdr pane is an aesthetic judgment."
actuals:
  tokens: 19781
  tasks: 3
  commits: 6
plan_head_before: 9f7c24174ca126c98a68118523220a3dc43c84a3
duration: 14min
completed: 2026-09-12
status: complete
---

# Phase 1 Plan 2: Liveness — watch set, debounce gate, `--follow` Summary

**A bounded directory-only fsnotify watch set plus a debounce-and-fingerprint gate turn filesystem events into exactly one refresh per observable change, surfaced as an NDJSON stream, a TTY repaint, or a loud watcher-death error.**

## Performance

- **Duration:** 14 min (2026-09-12T19:07:46+02:00 → 19:21:47+02:00)
- **Tasks:** 3 (all `tdd="true"`: 3 RED commits, 3 GREEN commits)
- **Commits:** 6
- **Files changed:** 11 (7 created, 4 modified), +2213/-9 lines
- **Verification:** `go build ./...` OK; `go vet ./...` OK; `go test ./... -timeout 180s` — all six packages pass (`internal/follow` 4.3 s, `test` 21.2 s)

## Accomplishments

- **Task 1 — bounded directory-only watch set** (`internal/watch`): `Set()` declares the required (`.git`, `.git/refs`, `.git/refs/heads`) and optional (`.git/refs/tags`, `.git/refs/remotes`, `.git/logs`) directories; `Register()` adds what exists and records what was absent, so an unborn repository starts cleanly. `Health()` reports a lost registration, `ReAdd(path)` restores it, and `IsOverflow(err)` distinguishes a dropped-event signal (refresh now) from a failure. No file is ever watched — kqueue drops a file watch on rename with no error.
- **Task 2 — debounce plus fingerprint gate** (`internal/follow`): one `time.Timer`, armed only by a filesystem event, collapses a burst into a single tick; `onTick` recomputes `sha256(HEAD contents + 0x00 + for-each-ref)` and emits only when it moved. Chmod (macOS `NOTE_ATTRIB`, which Spotlight and backup storms fire constantly) is filtered before arming, and a Remove/Rename naming a registered directory runs the health path instead of a blind refresh. Extraction runs behind `log.GuardedExtract(4, …)` so a repository that moves mid-extraction is retried, never rendered. 12 in-package tests.
- **Task 3 — `--follow` surfaces** (`cmd/efx-next`): `--json` produces one NDJSON envelope per refresh (initially one opening snapshot, then one line per observable change); a TTY gets a full clear-and-redraw repaint; text without a terminal is an explicit error naming `--json`, keyed on `Profile.Terminal`. Watcher death writes a final `{"error": …}` object, a stderr line, and exits non-zero. 7 end-to-end tests drive the built binary against real repositories, including a git-shim trigger for the death path.

## Task Commits

Each task was committed atomically (RED then GREEN):

| Task | Phase | Commit | Message |
|------|-------|--------|---------|
| 1 | RED | `926ddb4` | test(01-02): add failing tests for the bounded directory-only watch set |
| 1 | GREEN | `f5d524a` | feat(01-02): bounded directory-only watch set with health tracking |
| 2 | RED | `1936114` | test(01-02): add failing tests for the debounce and fingerprint gate |
| 2 | GREEN | `a60bf19` | feat(01-02): debounce plus gc-invariant fingerprint gate |
| 3 | RED | `5f25f72` | test(01-02): add failing --follow integration tests |
| 3 | GREEN | `25618c2` | feat(01-02): wire --follow NDJSON, TTY repaint and the death contract |

Measured against `plan_head_before: 9f7c24174ca126c98a68118523220a3dc43c84a3` (`git rev-list --count` = 6).

## Files Created/Modified

**Created**
- `internal/watch/watchset.go` — the bounded path set, classification and expected-path lookup
- `internal/watch/watch.go` — the fsnotify wrapper: registration, health, re-add, overflow classification
- `internal/watch/watch_test.go` — 10 tests incl. unborn repo, optional-path absence, overflow, re-add
- `internal/follow/follow.go` — Follower: debounce timer, fingerprint gate, double-read extraction, emit
- `internal/follow/follow_test.go` — 12 tests incl. burst coalescing, Chmod filtering, gc invariance, health
- `test/harness_test.go` — subprocess harness: built binary, temp repos, line/poll helpers, PATH-shim support
- `test/follow_integration_test.go` — 7 end-to-end `--follow` tests

**Modified**
- `cmd/efx-next/main.go` — `--follow` flag, `runFollow`, `repaint`, `writeStreamError`
- `internal/git/discover.go` — `HeadSHAIn(ctx, dir)` added; `HeadSHA` delegates with `""`
- `go.mod` / `go.sum` — fsnotify v1.10.1 becomes a direct dependency

## Decisions Made

- **Debounce is a 100 ms unexported constant.** Not a flag, not an environment override: a tuning knob invites misconfiguring a value whose margin is already wide (observed bursts complete in ~30 ms against a 1 s budget).
- **The watch set fails loudly rather than degrading.** Under fd pressure the follower keeps its full bounded list; a dropped path is a health event, never a silent narrowing.
- **`isRegistered` reads the declared set, not the kernel list.** fsnotify removes the registration before it dispatches the Remove/Rename event, so the live list can never answer "was this path ours".
- **The text guard keys on `Profile.Terminal`.** Keying on `Profile.Enabled` would refuse to repaint a `--color=never` TTY and would happily repaint a pipe under `--color=always`.
- **One timer, no tickers, no sleeps in a loop.** A debounce timer is armed only by an event and cannot fire on its own, so the zero-idle-CPU invariant holds.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing functionality] Added `git.HeadSHAIn(ctx, dir)` so the follower resolves HEAD in the git directory it was handed**
- **Found during:** Task 2
- **Issue:** Phase 1's `git.HeadSHA(ctx)` resolves HEAD in the process working directory. The follower receives an explicit git directory; in the in-package temp-repo tests it would have labelled every window with the efx-next repository's own HEAD instead of the fixture's.
- **Fix:** Added `HeadSHAIn(ctx, dir)` (via `runGitIn`), with `HeadSHA` delegating with `""` so the one-shot path is byte-for-byte unchanged. Verified empirically that `git rev-parse -q --verify HEAD` behaves identically with the cwd inside a git directory (silent exit 1 when unborn, the SHA when born).
- **Files modified:** `internal/git/discover.go`, `internal/follow/follow.go`
- **Commit:** `a60bf19`

**2. [Rule 1 - Bug] `isRegistered` consulted the live kernel watch list and could never match**
- **Found during:** Task 2 GREEN (two health tests failing)
- **Issue:** fsnotify deregisters a watched directory while it is still dispatching the Remove/Rename event naming it, so by delivery time the live watch list no longer contains the path and the health path was unreachable.
- **Fix:** Consult the bounded set's declared `Required`/`Optional` paths instead, with a comment recording why the obvious implementation is wrong.
- **Files modified:** `internal/follow/follow.go`
- **Commit:** `a60bf19`

**3. [Rule 3 - Blocking issue] Test-harness refinements while writing the `--follow` integration tests**
- **Found during:** Task 3
- **Issue:** Two harness gaps: no way to run the child with a modified PATH (needed for the git-shim death trigger), and `noLineWithin` passed vacuously against an already-exited child because a closed channel makes the receive case immediately ready.
- **Fix:** Extended `startChildEnv` to append environment entries, and made `noLineWithin` fail on a closed stream plus re-check child liveness after the quiet period. Both are test-support only; no production code changed.
- **Files modified:** `test/harness_test.go`
- **Commit:** `5f25f72`

### Scope additions

- The plan's "manual smoke in a real pane" was automated instead: the TTY repaint was exercised through an allocated pty (`script -q /dev/null sh -c …`) and produced exactly two clear-screen sequences — the opening frame plus exactly one repaint after a commit.
- The read-only invariant was proven end-to-end rather than asserted: a full follow session against a clean repository left `.git/index` mtime byte-identical and created zero `*.lock` files.

## Issues Encountered

- **Unborn repositories have no `.git/logs` or `.git/refs/remotes`.** Confirmed empirically before writing the optional-path test, which turns the "skip the absent optional path" branch into a genuine assertion rather than a formality.
- **Vacuous RED passes were pre-empted by design.** Every zero-count assertion is preceded by a positive assertion (a real change must produce exactly one line) and the debounce Chmod test carries a positive Write control, so the stub cannot satisfy any test by doing nothing.

## User Setup Required

None — no external service, credential or manual step.

## Next Phase Readiness

Phase 1's headless foundation is complete: the bounded read path, windowing, presenters (plan 01) and the liveness tier (plan 02) all pass `go test ./...` with no skips. The TUI (bubbletea/lipgloss/bubbles/glamour) has not been started, and no Phase 2+ module was added — `go.mod`'s direct-dependency set is exactly fsnotify v1.10.1 plus the Phase 1 entries. The refresh budget's look and feel in a real herdr pane is the one item left to human judgment.

## Self-Check: PASSED

- All 11 plan files exist at their recorded paths (7 created, 4 modified).
- All 6 task commits exist in history: `926ddb4`, `f5d524a`, `1936114`, `a60bf19`, `5f25f72`, `25618c2`.
- `actuals.commits` measured from the ledger, not narrated: `git rev-list --count 9f7c24174ca126c98a68118523220a3dc43c84a3..HEAD` = 6 at SUMMARY write time, over the six task commits only. The plan's metadata commit (`docs(01-02): complete…`) is deliberately excluded by that measurement window, so a later re-measurement over the same base returns 7, not 6 — the one extra commit is the metadata commit itself.
