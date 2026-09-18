---
phase: 05-measured-kpis-hardening
plan: 01
subsystem: tui — the recap's measured git-state band, its epoch guard, and the refresh triggers that feed it
tags: [git-status, worktree, epoch-guard, tracer, bubbletea, golden]
requires:
  - 04-05 — the recap root's reserved measured position, the existing row grammar, and the frozen digest table this plan re-examines
  - 04-06 — the planted fixture tree and the harness helpers (`recapFixtureModel`, `renderRecapModel`, `renderRecapFrame`, `assertKPIFrameFits`)
provides:
  - "`internal/git.Status` / `StatusCounts` / `WorktreeRoot` — a read-only traversal with no direct `exec.Command` and no index-reading subcommand"
  - "`internal/measured` — `Measurement` and `GitState`, a value package that performs no I/O and imports neither `internal/tui` nor `internal/git`"
  - the generation-guarded `measuredGitMsg` and the model's measured state, with a failed refresh preserving the last accepted counts
  - the recap root's Measured band, the git-state row dated per D-17
  - D-10's three refresh triggers (recap entry, `r`, a moved HEAD) and the worktree-root routing in both CLI entry points
affects:
  - 05-02 .. 05-07 — every later measured page rides the band position, the epoch guard and the trigger set this plan lands; 05-07 soaks the context cancellation this plan wires
tech-stack:
  added: []
  patterns:
    - "one traversal per fact, added beside `refs.go`: `internal/git/status.go` shells out only through the package's existing seam and reads the working tree through the porcelain stream"
    - "an epoch-guarded message: every `measuredGitMsg` carries `gen`, the receiving branch's first statement is the guard, and `startMeasuredGitRefresh` is the only increment site"
    - the band participates in the existing row grammar as rows, never as text appended to the rendered string
    - "the golden harness grows with the band rather than around it: the measured state is planted inside `renderRecapModel`, so every pair of frames a test compares carries it symmetrically"
key-files:
  created:
    - internal/git/status.go
    - internal/git/status_test.go
    - internal/measured/model.go
    - internal/tui/measuredstate.go
    - internal/tui/measuredstate_test.go
    - test/worktree_root_test.go
  modified:
    - internal/tui/model.go
    - internal/tui/model_test.go
    - internal/tui/recap.go
    - internal/tui/recap_test.go
    - internal/tui/live_test.go
    - cmd/efx-next/main.go
    - internal/tui/testdata/golden-recap-root-80x24.golden
    - internal/tui/testdata/golden-recap-kpi-clear-80x24.golden
    - internal/tui/testdata/golden-recap-stale-80x24.golden
    - internal/tui/testdata/golden-recap-updating-80x24.golden

key-decisions:
  - "The measured refresh hangs off the fingerprint comparison the follower already performs: a git event whose HEAD did not move dispatches nothing, so a working-tree-only edit costs no `git status` fork."
  - "The measured command's context is derived from the model's lifetime and cancelled in `Close()`, never from the triggering message, so a refresh in flight at quit cannot outlive the program (ROBUST-02's concern, soaked by 05-07)."
  - "The band's render call site is `recapRootRows()`, so the blast radius is exactly the root-level frames: the empty-state frame and the plan page at 80x24 stay byte-identical."
  - "`filepath.Dir(gitDir)` survives only as the error fallback of `git.WorktreeRoot`: a repository whose top level cannot be resolved must still render a log rather than exit."
  - "No view gating on the HEAD trigger: D-10 names the three events, not the view, so a commit observed while the log view is showing still refreshes the state the recap will render."
  - "Dispatch is counted with two instruments — the `m.measured.gen` delta and the `[]measuredGitMsg` returned by the batch-aware runner — and the label tick's returned command is deliberately not evaluated, since a 60-second `tea.Tick` would park the test."
  - "The test model's `ProjectRoot` is a nonexistent path, so the measured command fails on the chdir without forking git inside the developer's own checkout."
  - "The three forbidden substrings kept from T-04-22's old guard test still forbid promising a LOC figure this plan does not compute; `Measured` alone came off the list and became the section heading."

requirements-completed: [KPI-04]

coverage:
  - id: K1
    description: "The recap root renders a Measured band whose git-state row carries the repository's modified, untracked and conflict counts, computed from the working tree and HEAD (KPI-04, D-11)"
    requirement: KPI-04
    verification:
      - kind: unit
        ref: "internal/git/status_test.go#TestStatusCounts (clean; staged+unstaged+rename+untracked-directory+conflict as one struct comparison; rename counts once; linked worktree; not-a-repository)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapMeasuredPosition (the populated band's rows, order and figures)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGoldenRecapRoot (the frozen frame carries the band)"
        status: pass
    human_judgment: false
  - id: K2
    description: "The measured figures are never presented as sampled live at render time: the band sits behind the update pipeline, each figure carries its own age composed on the update goroutine, and a model that has measured nothing renders no rows at all (D-17, D-13)"
    requirement: KPI-04
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapMeasuredPosition (a model with no measured state renders no rows and the frame contains no `Measured`)"
        status: pass
    human_judgment: false
  - id: K3
    description: "A stale delivery is dropped by the epoch guard before it can overwrite a newer state, and a refresh that fails leaves the previously accepted counts intact (A-05-01)"
    verification:
      - kind: unit
        ref: "internal/tui/measuredstate_test.go#TestMeasuredEpochGuard (generation N then N-1; an error-carrying message keeps the accepted value)"
        status: pass
    human_judgment: false
  - id: K4
    description: "The git-state counts are re-derived exactly on recap entry, on `r`, and on a git event that moved HEAD — never on a timer, never on a working-tree watcher, never from an unchanged fingerprint (D-10)"
    requirement: KPI-04
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGitStateRefreshTriggers (five subtests: entry, `r`, moved HEAD, unchanged HEAD, label tick)"
        status: pass
      - kind: other
        ref: "`grep -v '^//' internal/tui/measuredstate.go internal/tui/model.go | grep -c 'time\\.Tick\\|time\\.NewTicker\\|time\\.AfterFunc'` prints 0"
        status: pass
    human_judgment: false
  - id: K5
    description: "The project root is the work tree's top level as `git.WorktreeRoot` resolves it, at both CLI entry points and through `tui.Options.ProjectRoot`, so a linked worktree measures and parses its own tree (KPI-04)"
    requirement: KPI-04
    verification:
      - kind: integration
        ref: "test/worktree_root_test.go#TestWorktreeRoot (recap --json run from a linked worktree: exit 0, empty stderr, the worktree's own root, hasPlanning, the planted phase count; the deleted derivation asserted absent)"
        status: pass
      - kind: unit
        ref: "internal/git/status_test.go#TestWorktreeRoot (the function's own linked-worktree case)"
        status: pass
      - kind: other
        ref: "`grep -v '^[[:space:]]*//' cmd/efx-next/main.go | grep -c 'git\\.WorktreeRoot'` prints 2"
        status: pass
    human_judgment: false
  - id: K6
    description: "No measured field enters `recap --json` or the text mirror: the measured side stays dashboard-only (D-13)"
    requirement: KPI-04
    verification:
      - kind: integration
        ref: "test/#TestRecapJSONDivergence"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapMeasuredPosition (the ten-entry digest table: `golden-recap-empty-80x24.golden` and `golden-recap-plan-80x24.golden` unmoved)"
        status: pass
    human_judgment: false
  - id: K7
    description: "The spec-less resolutions this plan committed to: the band's fixed row order inside the Measured section, the band's placeholder-free zero state, and the age marker's placement on the git-state row. Also the epoch guard's supersession model as the answer to the unresolved concurrency probe."
    verification: []
    human_judgment: true
    rationale: "The plan's `<assumptions>` block records A-05-01 (whether two refreshes can be in flight) and A-05-02 (whether the row order is contractual) as flagged and unverified — no UI-SPEC exists for Phase 5, so the probes ran unclassified. Tests hold the chosen behavior exactly, but whether the section reads right in a narrow pane, and whether one band is enough for this state, is the phase UAT's call rather than a test's."

# Metrics
duration: ~21min
completed: 2026-09-15
status: complete
actuals:
  tokens: 19831
  tasks: 3
  commits: 3
plan_head_before: 94edd98437f8f6f0689f99a6e1137a587bf6d0b4
---

# Phase 05 Plan 01: Git State on the Measured Line Summary

**A dated Measured band at the recap root showing the repository's modified, untracked and conflict counts — from a read-only `git status` traversal, generation-guarded onto the model, refreshed only on recap entry, `r` and a moved HEAD, with both CLI entry points re-routed through `git.WorktreeRoot` so a linked worktree measures its own tree.**

## Performance

- **Duration:** ~21 min
- **Started:** 2026-09-15T10:34:53Z
- **Completed:** 2026-09-15T10:57Z
- **Tasks:** 3
- **Files modified:** 16 (6 created, 10 modified)

## Accomplishments

- `internal/git/status.go` adds the third traversal beside `refs.go`: `Status`, `StatusCounts` and `WorktreeRoot`. It shells out only through the package's existing seam (both Task 1 grep gates print 0 for `exec.Command` and for `ls-files`) and consumes NUL fields, so a rename counts once rather than twice.
- `internal/measured` holds `Measurement` and `GitState` as pure values, and `internal/tui/measuredstate.go` carries them across the wire as a generation-stamped `measuredGitMsg` whose receiving branch's first statement drops a superseded generation — and whose failure path keeps the last accepted counts rather than blanking the display.
- The recap root's reserved measured position is populated: the band renders inside the existing row grammar (`recapMeasuredPosition` returns rows, `recapRootRows()` splices them) with the git-state figures and their D-17 age, and renders nothing at all on a model that has measured nothing.
- D-10's triggers land as one helper with three call sites: `startMeasuredGitRefresh` is the only increment site for `m.measured.gen`, so a stale generation can only arise from a genuine supersession. The label ticker stays label-only — the timer gate prints 0.
- The linked-worktree defect is closed at the CLI: both `runTUI` and `runRecap` resolve `Options.ProjectRoot` through `git.WorktreeRoot`, with `filepath.Dir(gitDir)` demoted to the error fallback, and `test/worktree_root_test.go` proves the routing from the binary's own `recap --json` output.

## Task Commits

Each task was committed atomically:

1. **Task 1 (tracer): End-to-end "git state on the measured line"** - `4178fc3` (feat)
2. **Task 2: The fixtures that pin D-11, and the T-04-22 guard rewritten rather than deleted** - `664d44e` (test)
3. **Task 3: The refresh triggers (D-10) and the worktree-root routing** - `114a89a` (feat)

**Plan metadata:** committed after this SUMMARY (docs: complete plan)

**Tracer gate:** Task 1 is `type="tracer"`. No checkpoint gate was present (`grep -c 'type="checkpoint'` = 0) and auto mode is off (`_auto_chain_active` and `auto_advance` both false, `human_verify_mode` = end-of-phase), so the interactive end-of-phase branch applied: Task 1's automated `<verify>` chain was re-run end-to-end before any expansion task and again at plan close — `go build ./...`, `go vet ./...` and `gofmt -l` over the five touched files are clean, and both grep gates print 0. The tracer held; no halt.

## Files Created/Modified

- `internal/git/status.go` — `WorktreeRoot`, `Status`, `StatusCounts`, `ErrNotAWorkTree`, and the NUL-field porcelain parser
- `internal/git/status_test.go` — `TestWorktreeRoot` and `TestStatusCounts` (the five-state fixture, the rename case, the linked worktree, the non-repository error)
- `internal/measured/model.go` — `Measurement` and `GitState`, a package with no I/O
- `internal/tui/measuredstate.go` — the measured state, `measuredGitCmd`, the epoch guard, and the single refresh-dispatch site
- `internal/tui/measuredstate_test.go` — `TestMeasuredEpochGuard`
- `internal/tui/model.go` — the measured context and cancel, the `windowMsg` trigger, `cycleView`'s entry trigger, `Close()`, and the rewritten `Options.ProjectRoot` doc comment
- `internal/tui/recap.go` — `recapMeasuredPosition`, `recapGitStateLine`, `recapMeasuredHeading`, and the `r` trigger
- `internal/tui/recap_test.go` — the planted band in `renderRecapModel`, `TestRecapMeasuredPosition`, `TestGitStateRefreshTriggers`, and the re-examined digest table
- `internal/tui/model_test.go` — `runCmdTree` (the batch-aware command runner) and the `testProjectRoot` const
- `internal/tui/live_test.go` — call sites converted to `runCmdTree`
- `cmd/efx-next/main.go` — both root derivations routed through `git.WorktreeRoot`
- `test/worktree_root_test.go` — `TestWorktreeRoot`, the CLI-level routing assertion
- `internal/tui/testdata/golden-recap-{root,kpi-clear,stale,updating}-80x24.golden` — regenerated with `-update`; each diff verified as the band's rows alone

## Decisions Made

- The HEAD trigger compares the fingerprint the follower already computes (`log.Window.Head`), so an unchanged HEAD costs nothing: an unchanged fingerprint dispatches no command at all.
- The measured context is the model's, cancelled in `Close()`, so an in-flight refresh cannot outlive the program.
- The band's call site is `recapRootRows()`, which is why the root-level goldens move and the empty/plan goldens do not.
- `filepath.Dir(gitDir)` is kept strictly as the error fallback, deleting the linked-worktree defect without turning an unresolvable root into an exit.
- `Options.ProjectRoot`'s doc comment now describes what the field holds (`git.WorktreeRoot`'s answer) because a comment still describing the removed derivation is what makes the next reader re-introduce it.
- The test model's root is a nonexistent path, so the measured command fails on the chdir instead of forking git inside the developer's checkout.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Three further root-level goldens regenerated, not just the recap root**

- **Found during:** Task 2 (the fixtures that pin D-11)
- **Issue:** The plan's acceptance criterion says "the only regenerated golden is the recap root's". The band's render call site is `recapRootRows()`, so every frame that renders the root level carries it: `golden-recap-kpi-clear`, `golden-recap-stale` and `golden-recap-updating` moved too. They are not in the frozen digest table, and `golden-recap-empty-80x24.golden` / `golden-recap-plan-80x24.golden` (which are) were confirmed unmoved.
- **Fix:** Regenerated exactly the four root-level goldens with `-update` and verified each diff by hand as the two band rows added plus two filler rows removed — the fixture's frame height is fixed, so the band displaces the last two body rows rather than extending the frame. 04-05's own rule already states the intent: "every recap golden that renders the root, phase or plan level is regenerated deliberately, while the empty-state frame and every log-view frame stay byte-identical."
- **Files modified:** `internal/tui/testdata/golden-recap-{root,kpi-clear,stale,updating}-80x24.golden`
- **Verification:** `go test ./internal/tui/ -run TestGolden -count=1` green; the digest subtest's two recap entries unmoved; `assertKPIFrameFits` holds the populated band to the three-tier fit-and-no-ESC contract.
- **Committed in:** `664d44e` (Task 2)

**2. [Rule 3 - Blocking] The TUI test harness gained a batch-aware command runner**

- **Found during:** Task 3 (the refresh triggers)
- **Issue:** `tea.Batch` is `compactCmds[BatchMsg]`: it drops nil commands, returns the single non-nil command directly, and otherwise returns a command producing a `BatchMsg`. Five tests called `cmd()` once and passed the result to `Update`, which silently ignores a `BatchMsg`, so the assertions stopped firing rather than failing loudly.
- **Fix:** Added `runCmdTree(t, m, cmd) []measuredGitMsg` to `model_test.go` — it expands batches the way the event loop does, updating the model with each message and collecting the measured ones, which doubles as the dispatch-counting instrument Task 3 needs — and converted eight call sites in `recap_test.go` and `live_test.go`.
- **Files modified:** `internal/tui/model_test.go`, `internal/tui/recap_test.go`, `internal/tui/live_test.go` (`live_test.go` is outside the plan's declared `files_modified`; the conversion is a call-site change only)
- **Verification:** `go test ./internal/tui/ -count=1` green; the five previously-broken tests pass.
- **Committed in:** `114a89a` (Task 3)

**3. [Rule 3 - Blocking] `TestRecapLifetime`'s "`r` returns no command" assertion rewritten**

- **Found during:** Task 3
- **Issue:** The old assertion failed the test when the `r` key returned a non-nil command. After this plan `r` legitimately returns the measured refresh riding the same press, so the assertion encoded the pre-plan behavior; deleting it would have dropped the test's real proof that no second planning source is built.
- **Fix:** Replaced the `cmd != nil` failure with `pressKey(m, keyMsg('r'))`, keeping the `built != 1` and `forces != 1` counters that prove the press rebuilds no source, and documenting in the test that the returned command is D-10's measured refresh and nothing else.
- **Files modified:** `internal/tui/recap_test.go`
- **Verification:** `go test ./internal/tui/ -run TestRecapLifetime -count=1` green.
- **Committed in:** `114a89a` (Task 3)

**4. [Rule 3 - Blocking] `TestRecapFixtureFacts`'s hand-built model wired like the harness**

- **Found during:** Task 2
- **Issue:** The test builds a second model by hand and byte-compares its frame against the harness's. With `renderRecapModel` planting the measured state and resolving a test project root, the hand-built model's production planning source failed to register ("not watched") and the two frames were no longer comparable.
- **Fix:** Gave the second model `installStubSource` and `withMeasuredGit`, so the parse is the only difference the test measures.
- **Files modified:** `internal/tui/recap_test.go`
- **Verification:** `go test ./internal/tui/ -run TestRecapFixtureFacts -count=1` green.
- **Committed in:** `664d44e` (Task 2)

---

**Total deviations:** 4 auto-fixed (4 blocking)
**Impact on plan:** All four are the plan's own design landing — the band is root-level, `tea.Batch` is the one-command-or-many contract, and `r` now dispatches two independent refreshes. No scope creep and no architectural change; nothing outside the plan's `files_modified` set changed except call sites in `internal/tui/live_test.go`.

## Issues Encountered

- **Proving `TestWorktreeRoot` actually catches the defect:** the test was run once against a temporary patch reverting both `main.go` sites to `filepath.Dir(gitDir)`, and produced exactly the four predicted symptoms (wrong root, `hasPlanning` false, wrong phase count, the naive derivation matching the reported root). `main.go` was restored and re-verified (`grep -c 'git\.WorktreeRoot'` = 2, build clean).
- **One full-module-run flake:** `TestFollowWatcherDeathIsLoud` failed once inside `go test ./...` under load (3s output budget), passed in isolation (0.74s) and on the `./test/` re-run (69.456s). Pre-existing `--follow` timing, no file this plan touched. Logged to the phase's `deferred-items.md`; not fixed (scope boundary).
- **Untracked `.planning/milestone.lock`:** an orchestrator runtime artifact (session id + pid), the same class as `.planning/state.json`. Left alone and not committed.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- The band, the epoch guard and the three triggers are in place for 05-02 onward; later measured pages add rows to `recapMeasuredPosition` and inherit the D-10 trigger set unchanged.
- `startMeasuredGitRefresh` is the single dispatch site, and `m.measuredCtx` is cancelled in `Close()` — 05-07's soak has the handle it needs.
- The measured side stays dashboard-only (D-13): `recap --json`'s divergence test is green and no measured field entered the envelope or the text mirror.
- A-05-01 and A-05-02 remain flagged-unverified product calls (see coverage K7): the epoch guard's supersession model and the band's row order are held by tests but not ratified by a spec.

---
*Phase: 05-measured-kpis-hardening*
*Completed: 2026-09-15*

## Self-Check: PASSED

- Files: all 6 created source/test files and this SUMMARY verified present on disk.
- Commits: `4178fc3`, `664d44e`, `114a89a` all verified present in `git log --all`.
- Ledger: `git rev-list --count 94edd98..HEAD` = 3, matching the three task commits recorded above.
- Verification: build, vet, `gofmt -l`, the four named-test gates, the golden suite, the D-13 integration test and the internal-package suites (including `go test ./test/ -count=1`) all green.
