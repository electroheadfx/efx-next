---
phase: 01-headless-foundation
plan: 04
subsystem: liveness
tags: [watch, fsnotify, kqueue, namespaces, refs, follow, diagnostics, gap-closure, LOG-02]
requires:
  - 01-02 # bounded watch set, Register/Health/ReAdd, Follower.onEvent/arm, runFollow surfaces
  - 01-03 # read-only invariant proof, re-run here against the new descent
provides:
  - "namespace-directory discovery at registration (Set.Namespaces, discoverNamespaces)"
  - "Set.NamespaceDir(p) — the single structural guard for repository-derived watch paths"
  - "Watcher.WatchDir(path) — runtime coverage extension for a namespace created after registration"
  - "follow.onEvent Create branch plus Chmod bit-stripping"
  - "Follower.Diagnostics() -> runFollow stderr announcement before the opening envelope"
affects:
  - internal/watch # Build/Register extended; no existing behaviour removed
  - internal/follow # onEvent interpretation extended; diagnostics accessor added
  - cmd/efx-next # runFollow announces watch diagnostics on stderr
tech-stack:
  added: [] # T-04-SC: no dependency change; go.mod/go.sum untouched
  patterns:
    - kqueue never enumerates a directory it discovers inside another watch, so coverage requires an explicit Add on every ref namespace directory
    - every repository-derived path is structurally validated (absolute, real directory, under refs/ or logs/, no `..`) before it can reach watcher.Add
    - registration-time degradation is recorded as a diagnostic and announced on stderr before the stream's first stdout byte
key-files:
  created: []
  modified:
    - internal/watch/watchset.go
    - internal/watch/watch.go
    - internal/watch/watch_test.go
    - internal/follow/follow.go
    - internal/follow/follow_test.go
    - cmd/efx-next/main.go
    - test/follow_integration_test.go
key-decisions:
  - "Namespace coverage is repository-derived: refs/ and logs/ are landed by ReadDir, bounded at maxNamespaceDepth = 8, symlinks never followed"
  - "NamespaceDir is the single structural guard and deliberately does not consult Set.Namespaces — its purpose is to admit a directory Build never saw"
  - "A namespace directory that vanishes before Add is skipped, not fatal; a descriptor-exhaustion failure (EMFILE/ENOSPC) stays fatal"
  - "A failed runtime coverage extension is watcher death (errors.Join(ErrWatcherDeath, err)), never a silently narrowed watch set"
  - "Chmod is stripped from the event's bit set rather than dropping the whole event, so Chmod|Write no longer swallows a real change (WR-04)"
  - "Diagnostics go to stderr only and are written before f.Run, so the stdout NDJSON contract stays pure while degradation is announced first"
patterns-established:
  - "Namespace-scoped integration tests: pre-existing namespace, runtime-created namespace, and degraded-watch-set visibility, each driven against the built binary"
  - "Falsifiability by deletion: each new assertion is shown to fail when its fix is removed, and the mutation result is recorded"
requirements-completed: [LOG-02]
coverage:
  - id: D1
    description: "Ref namespaces that exist before the follower starts are watched: `git branch feature/two` and `git tag rel/v2` each produce exactly one envelope carrying the new ref"
    requirement: LOG-02
    verification:
      - kind: integration
        ref: "test/follow_integration_test.go#TestFollowNestedRefNamespacesRefresh/pre-existing-branch-namespace"
        status: pass
      - kind: integration
        ref: "test/follow_integration_test.go#TestFollowNestedRefNamespacesRefresh/pre-existing-tag-namespace"
        status: pass
      - kind: unit
        ref: "internal/watch/watch_test.go#TestNamespaceCoverageAtRegistration"
        status: pass
      - kind: unit
        ref: "internal/watch/watch_test.go#TestBuildRecordsNamespaceDirectories"
        status: pass
    human_judgment: false
  - id: D2
    description: "A namespace created while the follower runs is covered from the next write onward, with no restart: `git branch hot/new` then `git branch hot/again` each produce exactly one envelope"
    requirement: LOG-02
    verification:
      - kind: integration
        ref: "test/follow_integration_test.go#TestFollowNestedRefNamespacesRefresh/runtime-created-namespace"
        status: pass
      - kind: unit
        ref: "internal/follow/follow_test.go#TestCoverageExtendsOnCreateEvent"
        status: pass
      - kind: unit
        ref: "internal/watch/watch_test.go#TestWatchDirExtendsCoverage"
        status: pass
    human_judgment: false
  - id: D3
    description: "A degraded watch set is visible: with refs/heads absent and refs packed, the stream still opens and stderr carries a `watch diagnostic:` line naming refs/heads"
    verification:
      - kind: integration
        ref: "test/follow_integration_test.go#TestFollowDegradedWatchSetIsVisible"
        status: pass
      - kind: unit
        ref: "internal/follow/follow_test.go#TestDiagnosticsAreExposed"
        status: pass
    human_judgment: false
  - id: D4
    description: "A Chmod-co-flagged event keeps its other bits: Chmod alone is ignored, Chmod|Write arms the debounce timer (WR-04)"
    verification:
      - kind: unit
        ref: "internal/follow/follow_test.go#TestChmodBitsDoNotSwallowOtherOps"
        status: pass
    human_judgment: false
  - id: D5
    description: "The structural guard admits only real directories beneath refs/ or logs/ (T-04-01): symlinks, files, `..` spellings and outside-gitDir paths are refused with a typed error"
    verification:
      - kind: unit
        ref: "internal/watch/watch_test.go#TestNamespaceDirGuard"
        status: pass
      - kind: unit
        ref: "internal/watch/watch_test.go#TestWatchDirRefusesNonNamespacePaths"
        status: pass
      - kind: unit
        ref: "internal/watch/watch_test.go#TestWatchDirOnVanishedPathIsNotAnError"
        status: pass
      - kind: unit
        ref: "internal/watch/watch_test.go#TestWatchDirIsIdempotent"
        status: pass
    human_judgment: false
actuals:
  tokens: 8150
  tasks: 3
  commits: 6
plan_head_before: d0494e85dd9df5571c9647a95fa625d9fb013a2b
duration: 9min
completed: 2026-09-12
status: complete
---

# Phase 1 Plan 4: Namespace Coverage — refs under pre-existing and runtime-created namespaces Summary

**Ref namespaces are now discovered and watched at registration and extended on `Create`, so a branch or tag named `feature/two` or `rel/v2` produces exactly one refresh whether or not its namespace directory already existed — and a watch set that could not be established in full announces itself on stderr before the stream opens.**

## Performance

- **Duration:** 9 min (2026-09-12T20:42:33+02:00 → 20:51:51+02:00)
- **Tasks:** 3 (all `tdd="true"`: 3 RED commits, 3 GREEN commits; Task 1 was `type="tracer"`)
- **Commits:** 6
- **Files changed:** 7 (all modified), +793/−11 lines
- **Verification:** `go build ./...` OK; `go vet ./...` OK; `go test ./... -count=1 -timeout 300s` — all six packages pass (`internal/watch` 4.2 s, `internal/follow` 9.2 s, `test` 38.8 s); `TestReadOnly` PASS; live probe: 1 opening line + exactly 1 line per ref write, 4 lines total, 0 bytes on stderr; `git diff --exit-code go.mod go.sum` empty; no `*.lock` under `.git`

## Accomplishments

- **Task 1 — namespace coverage at registration** (`internal/watch`): `Set.Namespaces` is the declared coverage list, populated by `discoverNamespaces` walking `refs/` and `logs/` with `os.ReadDir`, never following symlinks, bounded at `maxNamespaceDepth = 8`, sorted, with one diagnostic per truncated subtree. `Register` adds it after `Required` and `Optional`; descriptor exhaustion (EMFILE/ENOSPC) on a namespace stays fatal, any other failure is a diagnostic. `setPaths` now feeds the namespace list through the T-02-01 containment assertion, so the invariant covers repository-derived paths and not only the fixed literals. The defect's root cause is documented in-code: fsnotify's kqueue backend registers a directory it discovers inside another watch with `NOTE_DELETE|NOTE_RENAME` only and never enumerates it. 5 new watch tests.
- **Task 2 — runtime extension behind one guard** (`internal/watch`): `Set.NamespaceDir(p)` is the single structural guard for paths that arrive from the filesystem rather than from this file's literals — absolute, no raw `..` component, `Lstat`-confirmed real directory (symlinks and files rejected), inside `gitDir` under `refs/` or `logs/`, `unsafeWatchPath` clean; it deliberately does not consult `Set.Namespaces`. `Watcher.WatchDir(path)` re-runs that guard, is idempotent per directory, returns nil for a path that has already vanished, and returns a typed `*watch.Error` for any other refusal. 4 new watch tests.
- **Task 3 — `Create` branch and diagnostics** (`internal/follow`, `cmd/efx-next`): `onEvent` strips the `Chmod` bit instead of dropping the whole event, then a `Create` naming a namespace directory calls `WatchDir` (a failed extension is watcher death) and falls through to `arm()` so the fingerprint gate decides whether it emits. `Follower.Diagnostics()` exposes the watch set's observations, and `runFollow` writes each to stderr as `efx-next: watch diagnostic: …` before `f.Run` — stdout untouched. 3 new follow tests (15 total) and 2 new integration tests.

## Task Commits

Each task was committed atomically (RED then GREEN):

| Task | Phase | Commit | Message |
|------|-------|--------|---------|
| 1 | RED | `687164e` | test(01-04): add failing namespace-coverage tests for ref namespaces |
| 1 | GREEN | `5c5e5d4` | feat(01-04): cover ref namespaces discovered at registration |
| 2 | RED | `16e952c` | test(01-04): add failing tests for runtime namespace coverage extension |
| 2 | GREEN | `d5d6e1d` | feat(01-04): NamespaceDir guard and runtime WatchDir coverage extension |
| 3 | RED | `68ae82e` | test(01-04): add failing tests for Create-driven coverage and diagnostics |
| 3 | GREEN | `d1ba94c` | feat(01-04): extend watch coverage on Create and announce degradation |

Measured against `plan_head_before: d0494e85dd9df5571c9647a95fa625d9fb013a2b` (`git rev-list --count` = 6).

## Files Created/Modified

**Modified**
- `internal/watch/watchset.go` — `namespaceRoots`, `maxNamespaceDepth`, `Set.Namespaces`, `discoverNamespaces`/`walkNamespaces`, `Set.NamespaceDir`, `setPaths` extended, `refs/remotes` doc corrected (CR-01)
- `internal/watch/watch.go` — `Watcher.namespaces`, the `Register` namespace loop, `WatchDir`, the `expected` doc scoped to Required+Optional
- `internal/watch/watch_test.go` — 9 new tests (19 total): registration coverage with a positive and a negative control, depth bound, guard, extension, refusal, vanished path, idempotence
- `internal/follow/follow.go` — Chmod bit-stripping, the `Create` coverage branch, `Diagnostics()`
- `internal/follow/follow_test.go` — `TestChmodBitsDoNotSwallowOtherOps`, `TestCoverageExtendsOnCreateEvent`, `TestDiagnosticsAreExposed` (15 total)
- `cmd/efx-next/main.go` — the stderr diagnostic write in `runFollow`
- `test/follow_integration_test.go` — `refsContain`, `TestFollowNestedRefNamespacesRefresh` (3 subtests), `TestFollowDegradedWatchSetIsVisible`

## Decisions Made

- **Namespace coverage is repository-derived and bounded.** `refs/` and `logs/` are landed by `ReadDir` under a depth bound of 8 rather than by a fixed literal list, because the number of namespace directories is repository-derived; the bound (T-04-02) plus fatal EMFILE/ENOSPC classification keeps the descriptor cost from becoming an fd bomb.
- **`NamespaceDir` is the only guard for filesystem-proposed paths** and must not consult `Set.Namespaces`, since its whole purpose is to admit a directory that did not exist when `Build` ran (T-04-01).
- **A vanished namespace directory is benign; a failed `Add` is not.** The Create event can race the directory's own removal, so a missing path returns nil; anything else returns a typed error, and a coverage failure in `onEvent` is watcher death (T-04-03).
- **Chmod is a bit, not a whole-event filter.** `ev.Op &^= fsnotify.Chmod` then `if ev.Op == 0 { return nil }` keeps the WR-04 fix while preserving the original rationale (macOS `NOTE_ATTRIB` storms).
- **Diagnostics are announced before the opening envelope**, so a consumer that treats the first stdout line as readiness has already been told the watch set is degraded; stderr only (T-04-04).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] The integration suite must run with `-count=1`**
- **Found during:** Task 1's mutation check
- **Issue:** `go test ./test/` returned a cached PASS while the mutation was live. The package does not depend on `cmd/efx-next` at the Go build-graph level — `TestMain` builds the binary as a subprocess at run time — so the test cache never invalidates when the binary's source changes.
- **Fix:** every integration invocation in this plan passes `-count=1`; the plan's verify commands omit it, so the flag is the deviation, not the assertion.
- **Files modified:** none (invocation only)

**2. [Rule 3 - Blocking] `WatchDir`'s vanished-path branch reconciled inside the refusal branch**
- **Found during:** Task 2 implementation
- **Issue:** the plan's action step 1 required a typed error for any path that is not a namespace directory, while step 3 and the behaviour block required nil for a path that has already vanished. `NamespaceDir` requires a successful `Lstat`, so a vanished path *is* "not a namespace directory" and would have been refused loudly.
- **Fix:** the refusal branch checks `errors.Is(err, os.ErrNotExist)` first and returns nil for a path that no longer exists; anything else that exists and is not a namespace directory stays a typed `*watch.Error`. `TestWatchDirRefusesNonNamespacePaths` creates the refused trees on disk so existence distinguishes a structural refusal from a benign race.
- **Files modified:** `internal/watch/watch.go`, `internal/watch/watch_test.go`

**3. [Rule 2 - Silent degradation] The coverage error is joined with `ErrWatcherDeath`**
- **Found during:** Task 3 implementation
- **Issue:** the plan wrote `&Error{Op: "coverage", Path: ev.Name, Err: err}`; that value is not classifiable as watcher death by `errors.Is`, although T-04-03 states a failed coverage extension *is* watcher death.
- **Fix:** `errors.Join(ErrWatcherDeath, err)` in the same `Op`/`Path` wrapper, matching the existing `checkHealth` pattern.
- **Files modified:** `internal/follow/follow.go`

**4. [Rule 3 - Blocking] `discoverNamespaces` takes the registered path lists**
- **Found during:** Task 1 implementation
- **Issue:** the plan's artifacts list names `discoverNamespaces(gitDir string)`. The walk must skip re-registering the fixed literals (`refs/heads`, `refs/tags`, `refs/remotes`, `logs`) while still descending *through* them — a namespace such as `refs/heads/feature` lives inside one — so it needs those lists.
- **Fix:** signature is `discoverNamespaces(gitDir string, registered ...[]string)`; deriving the skip list inside the function would duplicate the literals in two places.
- **Files modified:** `internal/watch/watchset.go`

### Test-fidelity corrections

**5. `TestCoverageExtendsOnCreateEvent` measures the *second* write in the namespace.**
The first version asserted that `git branch hot/first` produces a refresh. That assertion passed against the unfixed code: creating `hot/first` also creates `logs/refs/heads/hot`, a new entry in the already-watched `logs/refs/heads` directory, whose Create event arms the debounce and the fingerprint change then emits. The first write therefore cannot distinguish fixed from unfixed. The assertion (rewritten inside the RED commit) measures `git branch hot/again` → the third window, which only arrives if the Create event bought coverage for the new directory.

**6. `TestDiagnosticsAreExposed` landed in the GREEN commit, not RED.**
It calls the new `Follower.Diagnostics()` accessor, so it cannot compile before the implementation exists; adding it to RED would have broken the package compile and hidden the other two failing assertions. The RED evidence for the diagnostics path is carried by the integration test `TestFollowDegradedWatchSetIsVisible`, which failed on the unfixed tree with `stderr still does not contain a watch diagnostic naming refs/heads after 2s: ""`.

## Falsifiability Evidence (mutation checks)

Registration-time coverage (Task 1/2): against the unfixed tree, `pre-existing-branch-namespace` and `pre-existing-tag-namespace` failed at `nextEnvelope`'s 3 s deadline with `no output line within` — the defect probe itself, recorded in the Task 1 RED run.

Task 3's two mandated mutation checks were executed and both restored afterwards:

| Mutation | Expected failure | Observed |
|----------|------------------|----------|
| `Create` branch disabled (`if false && …`) | `runtime-created-namespace` fails at the envelope deadline | `follow_integration_test.go:153: no output line within 3s` — FAIL |
| stderr diagnostic write replaced by a no-op | `TestFollowDegradedWatchSetIsVisible` fails on its poll deadline | `follow_integration_test.go:189: stderr still does not contain a watch diagnostic naming refs/heads after 2s: ""` — FAIL |

## Issues Encountered

- The first live-probe attempt ran the built binary from the project working directory (the CLI resolves the repository from the cwd; there is no `--repo` flag), so it followed efx-next itself and produced no refreshes for the scratch repository's writes. Re-run with the scratch repository as cwd: 1 opening line, then exactly one line for `feature/two`, `rel/v1` and `rel/v2`, with the last envelope carrying `["HEAD -> main","tag: rel/v2","tag: rel/v1","feature/two","feature/one"]`, 4 lines total and empty stderr.
- Task 1's tracer feedback gate resolved to the interactive row (automated-only `<verify>`): re-run green, continue without a checkpoint.

## User Setup Required

None.

## Next Phase Readiness

- LOG-02's watch-coverage gap is closed for `refs/` and `logs/` under the git directory. Plan 01-05 remains on the roadmap: a linked worktree's refs live in the *common* directory, which this plan explicitly does not cover.
- Carried flagged assumptions (from the plan, unchanged): a ref type outside these namespaces (reftable backend, `refs/notes/*` written by tooling) remains untested; an empty namespace is assumed to cost exactly one descriptor and an empty `Set.Namespaces` is assumed to be a silent no-op; `NamespaceDir` compares filesystem byte strings, so a Unicode-normalization-only difference in a namespace name is assumed not to occur on supported platforms.
- No new dependencies; `go.mod`/`go.sum` are byte-identical.

## Known Stubs

None — no hardcoded empties, no placeholder text, no unwired data sources. Every symbol added here has a production caller: `Set.Namespaces`/`discoverNamespaces` and `NamespaceDir`/`WatchDir` are reached from `Build`, `Register` and `onEvent`; `Follower.Diagnostics()` is called by `runFollow`.

## Self-Check

- Files: all 7 modified files exist and are tracked; `01-04-SUMMARY.md` written.
- Commits: `687164e`, `5c5e5d4`, `16e952c`, `d5d6e1d`, `68ae82e`, `d1ba94c` all present in `git log`.
- `git diff --exit-code go.mod go.sum` — empty.
- `## Self-Check: PASSED`
