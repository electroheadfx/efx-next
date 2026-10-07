---
phase: quick-261007-kqy
plan: 01
subsystem: watch
tags: [fsnotify, kqueue, file-descriptors, git, lock-files, lsof, denial-of-service]

# Dependency graph
requires:
  - phase: v1.0.0 (phases 01-05)
    provides: "the watch tier (internal/watch), the follow loop (internal/follow), and the end-to-end test harness this fix hardens"
provides:
  - "The lock-path hard rule enforced at three layers: registration-time sweep, Create fast path, per-tick re-release"
  - "An lsof-backed end-to-end proof that a follower never holds a descriptor on .git/index.lock (startup-present and runtime-created)"
  - "The reported-symptom investigation: holder evidence, parent-escape verdict, lock-creator verdict, full fsnotify Add-site map"
affects: [watch, follow, any plan touching internal/watch/watch.go Drop semantics]

# Actuals (#2632) — pairs with the plan's `estimate` to calibrate future estimates.
actuals:
  tokens: 5740
  tasks: 2
  commits: 2

# Tech tracking
tech-stack:
  added: []
  patterns: ["lock-path predicate + release trio (sweep/fast-path/tick-re-release) for transient git lock files"]

key-files:
  created: [test/lockfile_fd_test.go]
  modified: [internal/watch/watch.go, internal/watch/watch_test.go, internal/follow/follow.go, internal/follow/follow_test.go]

key-decisions:
  - "The leak is fd retention on lock files, not an escaped watch root: every watch root derives from git rev-parse, so the fix is the three-layer lock rule, not a root change"
  - "Drop's exists-refusal is carved out ONLY for LockPath: an existing lock releases (returning false so the reaper ring keeps re-releasing each tick); content files keep the refusal byte-for-byte"
  - "The registration sweep is mandatory because a pre-existing lock never produces a Create event — the startup path has no other catcher"
  - "Git's ref grammar (a ref may not end in .lock) makes the .lock suffix predicate unmatchable by real ref content, which is what makes releasing every match safe for refresh coverage"

patterns-established:
  - "Hard rule stated where enforced: LockPath's doc names the kqueue enumeration and the cross-repo blocking symptom; each layer's doc names the fsnotify mechanic it defeats"

requirements-completed: [ROBUST-02, ROBUST-04]

# Coverage metadata (#1602)
coverage:
  - id: D1
    description: "Lock files are never retained by the watch set — swept at registration, released on Create, re-released per tick — with unit and lsof-backed integration proofs"
    requirement: ROBUST-02
    verification:
      - kind: integration
        ref: "test/lockfile_fd_test.go#TestFollowerHoldsNoDescriptorOnGitLockFile (both subtests + commit-after-drop, green)"
        status: pass
      - kind: unit
        ref: "internal/watch/watch_test.go#TestLockPathPredicate, TestRegisterSweepsPreExistingLockFiles, TestDropReleasesLockPathsButRefusesContentFiles; internal/follow/follow_test.go#TestLockCreateFastPathReleasesRegistration"
        status: pass
    human_judgment: false
  - id: D2
    description: "After the operator relaunches the two live efx-next instances from the rebuilt binary, lsof over the foreign lock path and over every efx-next PID shows no efx-next .lock holder (human-check proofs 1 and 2)"
    requirement: ROBUST-04
    verification: []
    human_judgment: true
    rationale: "The two live instances run in the operator's herdr panes and cannot be restarted by the executor; the automated fresh-process proof passed, but the reporter's acceptance is the post-relaunch state of the operator's own instances"
  - id: D3
    description: "Watch-root investigation: no watch root is a parent of or points into a foreign repository (parent-escape answered from live lsof/ps evidence)"
    requirement: ROBUST-04
    verification:
      - kind: other
        ref: "live lsof/ps evidence in the Investigation Verdicts section below (commands reproduced there); grep of all fsnotify Add sites"
        status: pass
    human_judgment: false

# Metrics
duration: 18min
completed: 2026-10-07
status: complete
---

# Phase quick-261007-kqy Plan 01: Cross-Repo Watcher Lock-Fd Leak Fix Summary

**Three-layer lock-path rule (sweep at Register, release on Create, re-release per tick) closes the kqueue fd retention that let an efx-next follower hold a read-mode descriptor on a foreign repo's `.git/index.lock`; proven red-then-green by an lsof-backed integration test and a live before/after lsof capture on efx-motion-editor.**

## Performance

- **Duration:** 18 min
- **Started:** 2026-10-07T14:06:35Z
- **Completed:** 2026-10-07T14:22:09Z
- **Tasks:** 2
- **Files modified:** 5 (1 created, 4 modified)

## Accomplishments

- Reproduced the reported symptom live: with a lock created in efx-motion-editor, the old running instance (PID 85698, pre-fix binary) held `fd 195r` on `/Users/lmarques/Dev/efx-motion-editor/.git/index.lock`; a fresh process from the rebuilt binary held zero `.lock` descriptors under the same conditions.
- Wrote the failing lsof proof first (task 1, RED on both subtests), then implemented the rule at all three layers (task 2, GREEN with zero assertion changes) — full `go test ./... -count=1` green including the untouched follow-integration and read-only suites.
- Answered the reporter's root question with evidence: no watch root escapes its target repo — every root derives from `git rev-parse` — so the ignore-rule change (not a root change) is the fix.
- Rebuilt the installed binary at `/Users/lmarques/.config/efx/scripts/efx-next` from the fixed tree (Mach-O arm64, 2026-10-07 16:19).

## The Reporter's Deliverable

### (a) The exact watch-root / ignore-rule change (file + line)

No watch root changed — the investigation showed roots were never the leak. The new hard rule ("a path whose name ends in `.lock` is never retained by the watch set") lives at:

| Layer | File:line | What |
|---|---|---|
| Predicate | `internal/watch/watch.go:91` | `LockPath(path)` — `strings.HasSuffix(filepath.Base(path), ".lock")`; doc states git's ref grammar makes it unmatchable by real refs |
| Release primitive | `internal/watch/watch.go:114` | `Release(path)` — unconditional `raw.Remove`, no Lstat gate |
| Registration sweep | `internal/watch/watch.go:130` (`sweepLockChildren`), called at `:166` (Required), `:178` (Optional), `:200` (Namespaces) | after each successful `raw.Add`, every `*.lock` child of the just-registered directory is released — fsnotify's kqueue enumeration already opened those fds inside `Add` |
| Drop exception | `internal/watch/watch.go:350-357` | an existing lock is released anyway and `Drop` returns false so the reaper ring keeps re-releasing each tick; content files' exists-refusal unchanged |
| Create fast path | `internal/follow/follow.go:402-408` | `onEvent` releases a lock registration immediately after the Chmod strip, before the 100 ms debounce; the ring entry + tick re-release close fsnotify's announce-before-open window |
| Ring doc | `internal/follow/follow.go:463-468` | `reapCreated` keeps a lock's entry while the file exists precisely so each tick re-releases it |

Tests pinning the rule: `test/lockfile_fd_test.go:93` (`TestFollowerHoldsNoDescriptorOnGitLockFile`, lsof end-to-end), `internal/watch/watch_test.go:1227` (predicate table), `:1261` (in-process lsof at Register), `:1288` (Drop lock-vs-content), `internal/follow/follow_test.go:1030` (Create fast path + ring retention).

### (b) Before / after lsof evidence

**Before (live, 2026-10-07):** holder identified from `pgrep -x efx-next` + `lsof -a -d cwd -p <pid>` + `lsof -p <pid> | grep efx-motion-editor`:

- PID 85698 — cwd `/Users/lmarques/Dev/efx-motion-editor`, binary `/Users/lmarques/.config/efx/scripts/efx-next`, started `Mer 7 oct 00:50:30 2026`; holds read-mode fds on that repo's `.git` and its direct children (the kqueue enumeration).
- PID 15140 — cwd `/Users/lmarques/Dev/efx-next`, same binary, started `Ven 18 sep 11:42:14 2026`; fds only under efx-next/.git, **zero** under motion-editor.

Live repro (lock touched in motion-editor while both instances ran):

```
=== BEFORE: OLD running instance (PID 85698, pre-fix binary) ===
efx-next 85698 lmarques  195r     REG  1,17  0  404555296 /Users/lmarques/Dev/efx-motion-editor/.git/index.lock
```

**After (fresh process from the rebuilt binary, same lock present):**

```
=== AFTER: fresh PID 31360 from the rebuilt binary ===
NEW: zero .lock descriptors held
NEW: nothing on /Users/lmarques/Dev/efx-motion-editor/.git/index.lock
```

(The test lock was removed immediately after: `lock removed: absent`. The old instance also released once the file was gone — its ring reaped the entry — but it re-acquires on the next lock, which is why the operator relaunch below is required.)

### (c) Investigation verdicts

**Parent-escape: NO.** Command: `lsof -p <pid>` held-path listings for both efx-next PIDs, filtered for `/Users/lmarques/Dev` as a whole path — neither process holds the parent directory itself; the holding instance's cwd *is* motion-editor (its own target, launched there), and `ls -d /Users/lmarques/Dev/.git` → absent, so no parent-of-target git dir exists to watch. Root construction: `grep -rn "\.Add(" internal/ --include="*.go" | grep -v _test` → five sites, all in `internal/watch/watch.go` (Register ×3, addNamespaceDir, ReAdd) plus `internal/tui/recapsource.go:277` (planning watcher: project root + `.planning/` subtree only — it enumerates the root's children but never descends into `.git`'s children, so it cannot hold an index.lock fd). All watch-tier roots come from `internal/git/discover.go:26` (`git rev-parse --absolute-git-dir`) and `:59` (`--git-common-dir`) — structurally no parent-of-foreign-repo root.

**Lock creator: neither efx-next instance nor any external git process at observation time.** Commands: `ps -p <pid>` for git children (none), and `internal/measured/config.go` read: `Load(root)` resolves `.efx-next.yaml` at exactly one place (`configPath`, no parent-directory walk) — motion-editor has no config, so the measured runner executes nothing there. efx-next's own git calls carry `GIT_OPTIONAL_LOCKS=0` (`internal/git/log.go:25-31`) and never create locks. A 0-byte `index.lock` in a foreign repo is an external crash artifact or in-flight state — but an efx-next fd held on it is ours to fix, and was: the retention mechanism (fsnotify enumeration opens the fd; `Drop`'s exists-refusal kept it; announce-before-open raced the fast path) is exactly what the three layers close.

**Reporter's JS framing:** does not apply — this repo is a Go binary; watchers are fsnotify/kqueue (verified: no chokidar/Next.js tooling anywhere in the tree).

## Task Commits

Each task was committed atomically (code only; docs committed by the orchestrator):

1. **Task 1: Pin the leak live and write the failing lsof proof** - `9df4d58` (test)
2. **Task 2: Enforce the hard rule — lock files are never retained by the watch set** - `4c91e4b` (fix)

Plan head before: `4dae348`, head after: `4c91e4b` (2 commits measured via `git rev-list --count`).

## Files Created/Modified

- `test/lockfile_fd_test.go` (created) — lsof-backed end-to-end proof, two subtests (lock at startup / lock created while running), each ending with commit-after-drop emission
- `internal/watch/watch.go` — `LockPath`, `Release`, `sweepLockChildren` + three call sites, `Drop` lock exception with rewritten doc
- `internal/watch/watch_test.go` — predicate table, in-process lsof at Register, Drop lock-vs-content semantics
- `internal/follow/follow.go` — Create fast path in `onEvent`, `reapCreated` doc correction
- `internal/follow/follow_test.go` — fast-path unit leg: fd released, ring retains entry, reap keeps it while the file exists
- `/Users/lmarques/.config/efx/scripts/efx-next` (outside repo) — installed binary rebuilt from the fixed tree

## Test Results

- Task 1 RED gate: `go test ./test/ -run TestFollowerHoldsNoDescriptorOnGitLockFile -count=1` → **FAIL on both subtests** with the holder lines (`fd 25r ... index.lock`) — the red proof.
- Task 2 GREEN: same command → **PASS** (2.17s) with no assertion relaxed.
- New unit tests: all pass (`TestLockPathPredicate`, `TestRegisterSweepsPreExistingLockFiles`, `TestDropReleasesLockPathsButRefusesContentFiles`, `TestLockCreateFastPathReleasesRegistration`).
- Full suite: `go test ./... -count=1` → **all packages ok** (./test 79.5s) — follow integration (exactly-one-line-per-commit, branch/tag, gc, namespace churn, watcher death) and readonly suites green **unedited**.
- `go vet ./...` clean; `gofmt -l internal/watch internal/follow test` empty; `go build ./...` OK.

## Human-Check: Post-Relaunch lsof Proofs (PENDING — harvested end-of-phase)

Claude cannot restart the two efx-next instances you own in herdr panes. The installed binary is already rebuilt. Relaunch both (the one in efx-motion-editor and the one in efx-next) from `/Users/lmarques/.config/efx/scripts/efx-next`, then run:

```bash
# 1. no efx-next holder on the foreign lock path (exit 0 = pass)
lsof /Users/lmarques/Dev/efx-motion-editor/.git/index.lock 2>/dev/null | awk '/efx-next/{exit 1}'

# 2. no efx-next process holds any .lock in the foreign repo (exit 0 = pass)
pgrep -x efx-next | while read p; do lsof -p "$p"; done | awk '/efx-motion-editor/ && /\.lock/{found=1} END{exit found?1:0}'
```

If no `index.lock` exists to prove against: `touch /Users/lmarques/Dev/efx-motion-editor/.git/index.lock`, run proof 1, then `rm` it immediately (it blocks that repo's commits while present). Resume signal: "restarted, proofs pasted" or a description of what failed.

## Decisions Made

- Fix the retention (three-layer rule), not the roots: the parent-escape hypothesis was falsified by live evidence, so no root-construction change was needed — the plan's hypothesis was confirmed.
- `Drop` returns `false` for an existing lock (not `true`) deliberately: `false` keeps the reaper ring entry, which is what makes every subsequent tick re-release after a kqueue `dirChange` re-enumeration.

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

- `gsd_run` CLI is not on this shell's PATH; the best-effort `.planning/WINDOWS.md` append (unrun-verify entry for the pending human-check proofs) could not run. Per spec this ledger is best-effort and never blocks execution — the pending proofs are recorded in this SUMMARY's human-check section instead.

## User Setup Required

None - no external service configuration required. (The human-check relaunch above is the only operator action.)

## Next Phase Readiness

- The reporter's acceptance is one relaunch away: both proofs are scripted in the human-check above.
- The lsof test (`test/lockfile_fd_test.go`) guards the invariant permanently on macOS CI/dev machines.

---
*Phase: quick-261007-kqy*
*Completed: 2026-10-07*

## Self-Check: PASSED

- FOUND: test/lockfile_fd_test.go, internal/watch/watch.go, internal/watch/watch_test.go, internal/follow/follow.go, internal/follow/follow_test.go, this SUMMARY
- FOUND: commits 9df4d58 (task 1), 4c91e4b (task 2) are ancestors of HEAD
- Measured: 2 commits from ledger base 4dae348; frontmatter `status: complete` present
