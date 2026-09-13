---
phase: 01-headless-foundation
plan: 05
subsystem: liveness
tags: [worktree, git-common-dir, two-roots, fsnotify, kqueue, containment, gap-closure, LOG-02]
requires:
  - 01-02 # bounded watch set, Register/Health/ReAdd, Follower.onEvent/arm, runFollow surfaces
  - 01-03 # read-only invariant proof, re-run here against the second root
  - 01-04 # namespace discovery + NamespaceDir guard, extended here to two roots
provides:
  - "git.CommonDir(ctx) — the second root, from `git rev-parse --git-common-dir`, absolutised"
  - "watch.Roots{GitDir, CommonDir} and Roots.dirs() — canonicalised, symlink-resolved, deduped, sorted"
  - "watch.Build(roots) / watch.New(roots) — every root validated; an unusable root is a typed *watch.Error naming it"
  - "discoverNamespaces over every root; refs/heads required only under the common root, optional under a distinct worktree root"
  - "unsafeWatchPath(roots, p) / Set.NamespaceDir(p) evaluated against every root, with nested roots admitted and forbidden directories still refused"
  - "runFollow resolves the common dir once, after the terminal guard, and passes both roots to follow.New"
affects:
  - internal/git # CommonDir added beside Discover; Discover/HeadSHA unchanged
  - internal/watch # Build/New signatures reshaped; no behaviour removed for a single-root caller
  - internal/follow # follow.New takes watch.Roots; every git op still names roots.GitDir
  - cmd/efx-next # runFollow is the only production call site of git.CommonDir
tech-stack:
  added: [] # T-05-SC: no dependency change; go.mod/go.sum untouched
  patterns:
    - a second filesystem root enters the watch set only through `git rev-parse`, and every path derived from it is re-validated against every root before it can reach watcher.Add
    - the shared root holds the refs and its ref trees are required; a distinct per-worktree root holds no refs by construction, so its ref trees are optional and silent — the asymmetry is deliberate
    - an unusable root is always a loud typed error naming it; there is no code path that narrows the watch set to the root that happens to work (D-12)
    - "falsifiability by mutation: each new guard is shown to fail when its check is deleted, and the observed failure is recorded"
key-files:
  created:
    - internal/git/discover_test.go
  modified:
    - internal/git/discover.go
    - internal/watch/watchset.go
    - internal/watch/watch.go
    - internal/watch/watch_test.go
    - internal/follow/follow.go
    - internal/follow/follow_test.go
    - cmd/efx-next/main.go
    - test/follow_integration_test.go
key-decisions:
  - "The common dir is resolved by `git rev-parse --git-common-dir` and absolutised with filepath.Abs; --path-format=absolute is deliberately not used, to avoid adding a git >= 2.31 precondition"
  - "GitDir is never canonicalised in internal/git: it keeps the spelling git answered with, and symlink identity is internal/watch's policy, because only the watch tier must decide whether two spellings name one directory"
  - "Canonicalisation is Abs -> Clean -> EvalSymlinks and is load-bearing on macOS: --absolute-git-dir answers /private/var/... while filepath.Abs of --git-common-dir answers /var/..., so without it one directory would be watched twice and every event would fire twice"
  - "Only the two declared roots are exempt from the forbidden-directory rule; a path under <common>/worktrees/ is admitted only when the per-worktree root contains it, so a sibling worktree stays unwatched"
  - "CommonDir is resolved inside runFollow only, after the terminal guard: a one-shot log pays no second fork and a rejected --follow invocation spends no fork either"
  - "An empty CommonDir is the documented single-root spelling and folds onto GitDir; a non-empty CommonDir that fails os.Stat or is not a directory is a loud typed error, never a fold"
  - "The worktree's absent refs/heads is a normal layout, not an exotic ref backend: it is dropped silently from Optional rather than announced, so a legitimate worktree run produces zero diagnostics (T-05-04)"
patterns-established:
  - "Two-root containment tests: nested roots admitted for the paths they legitimately contain, forbidden directories refused relative to each root, both mutation-checked"
  - "Root equality is filesystem identity after EvalSymlinks, so a folded pair of roots costs exactly one registration and no derived list carries a second spelling"
requirements-completed: [LOG-02]
coverage:
  - id: D1
    description: "A follower started inside a linked worktree refreshes on refs written to the shared common dir: a new shared branch, a new branch inside a pre-existing shared namespace, and a commit made in the worktree each produce exactly one envelope"
    requirement: LOG-02
    verification:
      - kind: e2e
        ref: "test/follow_integration_test.go#TestFollowLinkedWorktreeCoversCommonRefs"
        status: pass
      - kind: unit
        ref: "internal/follow/follow_test.go#TestFollowerOverWorktreeEmitsOnSharedRefChange"
        status: pass
    human_judgment: false
  - id: D2
    description: "The common dir is resolved exactly once per process, from runFollow, and an unresolvable or non-directory root is a loud stderr line plus exit 1 — never a silent single-root fallback"
    requirement: LOG-02
    verification:
      - kind: unit
        ref: "internal/git/discover_test.go#TestCommonDirAbsolutisesTheRelativeAnswer"
        status: pass
      - kind: unit
        ref: "internal/watch/watch_test.go#TestBuildRefusesNonDirectoryCommonDir"
        status: pass
      - kind: other
        ref: "grep -rn 'git.CommonDir' cmd/ internal/ -> one production call site, cmd/efx-next/main.go:202 inside runFollow"
        status: pass
    human_judgment: false
  - id: D3
    description: "The containment guard is strictly stronger, not looser: nested roots are admitted for the paths they contain, while <common>/objects, <common>/hooks, <common>/info, <common>/worktrees, a sibling worktree and `..` escape spellings are refused with the exact expected reason"
    verification:
      - kind: unit
        ref: "internal/watch/watch_test.go#TestUnsafeWatchPathRejectsForbiddenAndOutsidePathsUnderNestedRoots"
        status: pass
      - kind: unit
        ref: "internal/watch/watch_test.go#TestNamespaceDirGuardUnderTwoRoots"
        status: pass
    human_judgment: false
  - id: D4
    description: "One directory reached by a symlinked spelling and by its realpath registers once: Required/Optional/Namespaces contain no duplicate entry and no pre-canonicalisation spelling"
    verification:
      - kind: unit
        ref: "internal/watch/watch_test.go#TestBuildRootsDedupeAfterSymlinkResolution"
        status: pass
    human_judgment: false
  - id: D5
    description: "Ordinary checkouts are unchanged: the one- and two-spelling forms produce identical Required, Optional, Namespaces and ProjectedDescriptors, and a live ordinary checkout refreshes on a nested-namespace branch with empty stderr"
    verification:
      - kind: unit
        ref: "internal/watch/watch_test.go#TestBuildRootsFoldWhenCommonDirMatchesGitDir"
        status: pass
      - kind: manual_procedural
        ref: "built binary in a fresh repo: `efx-next log --follow --json` -> 2 lines, `git branch feature/one` visible in refs, stderr empty"
        status: pass
    human_judgment: false
  - id: D6
    description: "A legitimate linked-worktree layout produces no diagnostic and the end-to-end stream carries no `watch diagnostic:` line, while the read-only invariant still holds across a follow session"
    verification:
      - kind: e2e
        ref: "test/follow_integration_test.go#TestFollowLinkedWorktreeCoversCommonRefs (stderr assertion)"
        status: pass
      - kind: e2e
        ref: "test/follow_integration_test.go#TestReadOnly/follow_session"
        status: pass
    human_judgment: false
actuals:
  tokens: 15824
  tasks: 2
  commits: 3
plan_head_before: 9efd632a6531f12d29a5bca449118b78b2b6480d
duration: 22min
completed: 2026-09-13
status: complete
---

# Phase 1 Plan 5: Linked Worktrees — the shared common dir as a second watch root Summary

**A follower started inside a linked worktree now watches both the per-worktree git dir and the shared common dir, so a branch created there, a branch created inside a pre-existing shared namespace, and a commit made in the worktree each produce exactly one refresh — while an unusable root fails loudly and an ordinary checkout keeps the identical watch list it had before.**

## Performance

- **Duration:** 22 min active (2026-09-13T06:56:48Z → 07:18:30Z); the RED commit was authored in the earlier session at 2026-09-12T21:05:50+02:00 and this run resumed from it
- **Tasks:** 2 (both `tdd="true"`; Task 1 was `type="tracer"`)
- **Commits:** 3 in the plan range (1 RED, 1 GREEN, 1 test) — measured with `git rev-list --count 9efd632..HEAD`
- **Files changed:** 9 (1 created, 8 modified), +981/−127 lines
- **Verification:** `go build ./...` OK; `go vet ./...` OK; `go test ./... -count=1 -timeout 300s` — all six packages pass (`internal/watch` 2.0 s, `internal/follow` 7.0 s, `test` 43.9 s); `TestFollowLinkedWorktreeCoversCommonRefs` PASS 6.19 s; `TestReadOnly` PASS (including `follow_session`); no-polling scan prints `0`; `git diff --exit-code go.mod go.sum` empty; no new direct `exec.Command` outside `runGitIn`; live worktree probe: 3 lines, `shared/topic` present, 0 bytes on stderr; live ordinary-checkout probe: 2 lines, `feature/one` present, 0 bytes on stderr

## Accomplishments

- **Task 1 (tracer) — the second root end to end.** `internal/git.CommonDir` resolves `git rev-parse --git-common-dir` and absolutises it with `filepath.Abs` (deliberately not `--path-format=absolute`, which would add a git ≥ 2.31 precondition); it does not canonicalise, because symlink identity is `internal/watch`'s policy. `internal/watch.Roots{GitDir, CommonDir}` plus `Roots.dirs()` canonicalise (`Abs → Clean → EvalSymlinks`), dedupe and sort the roots, and `Build` validates **every** root before deriving anything from it. The ref trees are asymmetric on purpose: `<common>/refs` and `<common>/refs/heads` are required, a distinct per-worktree root's ref trees are optional and silent, because git writes the worktree's refs into the common dir and `<wt>/refs/heads` never exists. `follow.New` takes `watch.Roots` while every git operation and typed error keeps naming `roots.GitDir`. `runFollow` resolves the common dir once, after the terminal guard, and an unresolvable one is stderr plus exit 1 — never a narrower watch set (D-12, T-05-03). The end-to-end test drives a real `git worktree add` and observes three distinct refresh triggers over NDJSON.
- **Task 2 — the negative proofs and mutation checks.** `TestCommonDirAbsolutisesTheRelativeAnswer` covers the relative answer at the repository root and two levels down, the linked-worktree answer naming the main `.git` while `Discover` names `<common>/worktrees/<name>`, and `ErrNotARepo` outside any repository. `TestBuildRefusesNonDirectoryCommonDir` requires a typed `*watch.Error` whose `Path` equals the offending root for both a regular file and an absent path. `TestBuildRootsDedupeAfterSymlinkResolution` pins that one directory reached by a symlinked and a real spelling registers once, with no second spelling anywhere. The two guard tables are extended to nested roots with exact refusal strings — including `<common>/worktrees` itself and a sibling worktree, so "the root is exempt, the forbidden directory is not" is machine-checked. `newWorktreeFollower` plus `TestFollowerOverWorktreeEmitsOnSharedRefChange` require exactly one refresh on `git branch shared/x`, require that refresh to carry the ref, and require zero diagnostics for the worktree layout.
- **Mutation checks, both executed and both observed failing.** (a) Inserting a silent single-root fallback (`if the common dir does not validate { commonDir = gitDir; dirs = []string{gitDir} }`) makes `TestBuildRefusesNonDirectoryCommonDir` fail with `Build(CommonDir=…/not-a-directory) returned a set with Required=[…/.git …/.git/refs …/.git/refs/heads], want a typed error`. (b) Deleting the forbidden-directory loop from `unsafeWatchPath` makes `TestUnsafeWatchPathRejectsForbiddenAndOutsidePathsUnderNestedRoots` fail on six rows (`/repo/.git/objects/ab`, `<wt>/objects/ab`, `/repo/.git/hooks`, `/repo/.git/info`, `/repo/.git/worktrees`, `<common>/worktrees/other/refs`), each reporting `= ""` where the exact refusal string was required. Both mutations were reverted; `sha256` of `internal/watch/watchset.go` is identical before and after (`4f243ae7…`), and `go build ./... && go vet ./...` is clean afterwards.

## Task Commits

Each task was committed atomically (RED then GREEN for Task 1; test-only for Task 2):

| Task | Phase | Commit | Message |
|------|-------|--------|---------|
| 1 | RED | `3b4f04c` | test(01-05): add failing linked-worktree common-dir coverage tests |
| 1 | GREEN | `b8ebca9` | feat(01-05): resolve the git common dir and watch both roots |
| 2 | test | `8c0df07` | test(01-05): pin the two-root guard, the loud failure and worktree coverage |

Measured against `plan_head_before: 9efd632a6531f12d29a5bca449118b78b2b6480d` (`git rev-list --count` = 3).

## Files Created/Modified

**Created**
- `internal/git/discover_test.go` — `TestCommonDirAbsolutisesTheRelativeAnswer` and the `canonicalTestPath` helper for comparing two answers that may differ only in symlink resolution

**Modified**
- `internal/git/discover.go` — `CommonDir`, with the absolutisation policy, the `--path-format=absolute` rejection and the "canonicalisation belongs to internal/watch" boundary documented in place
- `internal/watch/watchset.go` — `Roots`, `Roots.dirs()`, `canonicalRoot`, the rewritten `Build` (validate every root, fold an empty `CommonDir`, dedupe the union, asymmetric required/optional ref trees), `rootLiterals`, `discoverNamespaces` over every root
- `internal/watch/watch.go` — `New(roots Roots)`; `Register`/`Health`/`ReAdd` unchanged in behaviour
- `internal/watch/watch_test.go` — `canonicalPath`, `gitCmd`, `gitOutput`, `initWorktreeRepo` (two linked worktrees), 6 new tests: fold equivalence, both roots recorded, non-directory refusal, symlink dedupe, nested-root guard table, two-root `NamespaceDir` guard
- `internal/follow/follow.go` — `New(roots watch.Roots, …)`; `gitDir` still the name in every typed error
- `internal/follow/follow_test.go` — `newWorktreeFollower` beside `newFollower`, `TestFollowerOverWorktreeEmitsOnSharedRefChange`, `windowCarriesRef`
- `cmd/efx-next/main.go` — the single `git.CommonDir(ctx)` call inside `runFollow`, placed after the terminal guard and before `follow.New`; `runLog` untouched
- `test/follow_integration_test.go` — `TestFollowLinkedWorktreeCoversCommonRefs` with `createBranch`/`refsContain`/`countOf`/`noRefreshWithin` helpers

## Decisions Made

- **`--path-format=absolute` is not used.** `filepath.Abs` is correct and sufficient for both spellings git produces (`.git` / `../../.git` in an ordinary checkout, an absolute path in a worktree), and using the flag would add a git ≥ 2.31 precondition for no benefit.
- **Canonicalisation is the watch tier's job, not the git tier's.** `CommonDir` keeps the spelling it was given; `Roots.dirs()` resolves symlinks. This is what makes the macOS `/private/var`-vs-`/var` pair fold into one root instead of two watched directories whose events would all fire twice.
- **The ref trees are asymmetric between the roots.** `<common>/refs/heads` is required — it is the entry that makes a worktree branch observable at all — while a distinct per-worktree root's ref trees are optional and skipped without a diagnostic, because git never writes the worktree's refs there.
- **No degraded mode, and the fold is the only narrowing.** An empty `CommonDir` is the documented single-root spelling and folds onto `GitDir`; a non-empty `CommonDir` that fails `os.Stat` or is not a directory is a typed `*watch.Error` naming it. There is no path from a failed validation to a smaller watch set.
- **Only the declared roots are exempt from the forbidden-directory rule.** `<common>/worktrees/wt` is watched because it is a root, not because it is under `worktrees/`; a sibling worktree is not a root and stays unwatched.
- **The common dir is resolved exactly once, in `runFollow`, after the terminal guard.** A one-shot `log` invocation pays no second git fork, and a `--follow` rejected for lacking a terminal spends no fork either.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] The integration suite must run with `-count=1`**
- **Found during:** Task 1's mutation check
- **Issue:** `go test ./test/` returned a cached PASS while the mutation was live. The package does not import any `internal/*` package at the Go build-graph level — its `TestMain` shells out to `go build` at run time — so edits under `internal/` are not inputs to its cache key and the cached verdict is stale.
- **Fix:** every integration invocation in this plan passes `-count=1`; the plan's verify commands omit it, so the flag is the deviation, not the assertion. Already documented by 01-04 for the same reason.
- **Files modified:** none (invocation only)

**2. [Rule 1 - Bug] A `..`-laden guard row was built with `filepath.Join` in the existing table**
- **Found during:** Task 2 (writing the nested-roots guard test)
- **Issue:** the pre-existing `TestNamespaceDirGuard` spells its escape row as `filepath.Join(gitDir, "refs", "..", "objects", "ab")`, and `filepath.Join` cleans its result, so the row tested the cleaned path and not the escape spelling at all.
- **Fix:** the new `TestNamespaceDirGuardUnderTwoRoots` builds its escape spelling by concatenation (`wtGitDir + "/refs/../objects/ab"`) and asserts with a fixture check that the spelling reaches a real directory, so the refusal is provably the `..` rule and not a failed `Lstat`. The pre-existing row was left untouched (out of scope).
- **Files modified:** `internal/watch/watch_test.go`

---

**Total deviations:** 2 auto-fixed (1 blocking, 1 bug)
**Impact on plan:** Both are test-infrastructure corrections; no production behaviour changed in Task 2, as the plan required. No scope creep.

## Issues Encountered

- **`TestFollowWatcherDeathIsLoud` is intermittently flaky under full-package load, and it is not attributable to this plan.** Its readiness `nextEnvelope` (`test/follow_integration_test.go:425`) failed in 2 of 6 full `./test/` runs during Task 1, always with `no output line within 3s` — the child took longer than `refreshBudget = 3 * time.Second` to emit its opening envelope. Measurements: 3/3 PASS in isolation (0.50–0.64 s); 3/3 PASS in the 9-test subset **without** this plan's extra `git.CommonDir` fork (31.1/32.4/32.1 s); 3/3 PASS in the 9-test subset **with** the fork (32.7/32.7/32.6 s); both verbose full-package runs PASS with the test at 0.52 s / 0.58 s. The extra fork therefore makes no measurable difference; the flake is a pre-existing timing margin in the test harness under concurrent load. The final `go test ./... -count=1` run passed it cleanly (43.9 s). Left unfixed (out of scope per the scope boundary) and recorded here so a later phase can widen `refreshBudget` or make readiness load-independent.
- **The plan was resumed mid-TDD-cycle.** `3b4f04c` (the RED commit) already existed with a clean working tree when this run started, so this execution verified that the RED evidence was real and faithful to the plan and then performed the GREEN phase. The RED evidence matched the plan's prediction exactly: `no output line within 3s` at the `shared` step for `TestFollowLinkedWorktreeCoversCommonRefs`, and `Required is missing <common>` / `<common>/refs/heads` for `TestBuildRecordsBothRoots`.

## User Setup Required

None - no external service configuration required.

## Known Stubs

None. Every path this plan added is wired: `CommonDir` is called from `runFollow` and nowhere else, both roots reach `watch.New`, and no test or production path carries a placeholder, an empty literal that flows to output, or an unwired data source.

## Next Phase Readiness

- **LOG-02's linked-worktree gap is closed by handling, not by surfacing.** Inside a linked worktree, a branch created in the shared ref namespace, a branch created inside a pre-existing shared namespace, and a commit made in the worktree each produce exactly one refresh within budget, with no restart and no diagnostic on stderr.
- **The two-root guard is mutation-checked in both directions** (silent single-root fallback; forbidden-directory-blind guard), so a later refactor that loosens either one fails the suite rather than passing silently.
- **Still untested and therefore still assumed** (carried verbatim from the plan's flagged assumptions): bare repositories where `--absolute-git-dir` and `--git-common-dir` coincide and no working tree exists, submodule git dirs, and the reftable ref backend. None of these is reachable through the paths this plan changed without also changing `Build`'s validation, which now fails loudly rather than narrowing.
- **Carry-forward for a later phase:** the intermittent `TestFollowWatcherDeathIsLoud` readiness timeout described under Issues Encountered, and the `-count=1` requirement for `./test/` invocations.

---
*Phase: 01-headless-foundation*
*Completed: 2026-09-13*

## Self-Check: PASSED

- All 9 changed files present on disk; all 3 task commits (`3b4f04c`, `b8ebca9`, `8c0df07`) and the SUMMARY commit (`ae72125`) found in `git log --all`.
- Symbol anchors re-verified by grep: `TestCommonDirAbsolutisesTheRelativeAnswer` (1), the four Task 2 watch tests (4), `newWorktreeFollower` + `TestFollowerOverWorktreeEmitsOnSharedRefChange` (2).
