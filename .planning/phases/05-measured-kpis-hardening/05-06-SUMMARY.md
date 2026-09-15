---
phase: 05-measured-kpis-hardening
plan: 06
subsystem: tui
tags: [go, bubbletea, configured-commands, key-map, disclosure, staleness, output-page, golden-frames, d-03, d-05, d-07, d-08, d-09]

requires:
  - phase: 05-measured-kpis-hardening
    provides: "measured.Config, Load with its three sentinels, Runner and Classification — the configuration the map is derived from, the process discipline a press inherits, and the method value the measured line renders (05-03)"
  - phase: 05-measured-kpis-hardening
    provides: "The Measured section's rows, measuredMarker, measuredStaleAfter and the label-refresh age machinery the run's line joins rather than duplicates (05-05)"
  - phase: 05-measured-kpis-hardening
    provides: "The HEAD the model is showing and the arrival site whose fingerprint gate admits it — the identity the run is stamped at and the event that marks that stamp stale (05-01)"
provides:
  - "keyMapFor(cfg) — a KeyMap derived from the configuration, so a binding that would run nothing does not exist and no handler carries a guard (D-03)"
  - "One key per configured command — B for build, T for tests — each dispatching exactly the configured argv through a single call site, into a process group, cancellable when the model closes"
  - "The run's measured line — count, classification method and age on one stored string, with the run's own qualifiers for a bound, a failure to start and a silent non-zero exit"
  - "The held result stamped with the HEAD it was dispatched at, marked stale by a moved HEAD through the same label refresh the ages ride, and never re-run by it (D-08)"
  - "internal/tui/buildpage.go — the run's output as a full-screen recap level reached by Enter: the outcome line, the retained diagnostics and the count that did not fit (D-07)"
  - "helpConfigLine in the recap overlay and README.md — D-05's disclosure, in the product and available before it"
affects: [05-07]

actuals:
  tokens: 29810
  tasks: 3
  commits: 3
plan_head_before: 6e3527521310cbb281ac7a16f5f905a9ae728d6c

tech-stack:
  added: []
  patterns:
    - "Derive the map, guard nothing: the key ladder and the overlay are pure functions of a KeyMap value, so building that value from the configuration makes the absence of a command and the absence of its binding the same fact rather than two that must agree"
    - "One dispatch site: every press reaches startMeasuredRun through one branch, which is what makes the prohibition (no run except on a key press) a property of the code's shape rather than of the author's care — asserted by reading the package's own source"
    - "The invalidation travels with the value: the HEAD a run was taken at is stored beside the result, so current and stale are one string comparison and no scheduler, watcher or timer is needed to notice a commit"
    - "A level, not a view: the output page is recapLevelBuild rather than a fourth viewKind, which is what lets it reuse the whole recap grammar — rows, cursor, paths, wraparound — instead of reimplementing a screen"
    - "A second epoch for a second lifetime: the run has runGen beside the refresh's gen, because a refresh landing while a command runs must not make the command's answer inert"
    - "Disclosure asserted as a substring and a width, never a golden: the sentence is prose that will be edited, while the fact that has to hold — it is present at 45 cells in the panning overlay — is not something a frozen frame would prove better"

key-files:
  created:
    - internal/tui/buildpage.go
    - internal/tui/keys_test.go
    - internal/tui/testdata/golden-recap-measured-build-80x24.golden
    - internal/tui/testdata/golden-buildoutput-80x24.golden
    - README.md
  modified:
    - internal/tui/keys.go
    - internal/tui/model.go
    - internal/tui/measuredstate.go
    - internal/tui/recap.go
    - internal/tui/live.go
    - internal/tui/view.go
    - internal/tui/measuredstate_test.go
    - internal/tui/recap_test.go

key-decisions:
  - "The configuration is read once, in the constructor, and its absence is a state rather than a failure: no file means the default map and no trace of the feature on any surface, while a file that exists and cannot be understood is retained as a problem for the recap to state. The two are kept apart because a binding is a promise to run something, and a file nobody could read promises nothing."
  - "Running the configured command is the one measured figure that must never be refreshed automatically. The invalidation is therefore a marker and never a re-run: a commit that moves HEAD marks the held result and starts nothing, because the only path to the runner is a key press (T-05-30 and T-05-36 are the same rule from two sides)."
  - "The stamp is the HEAD resolved at dispatch, not at acceptance. A result stamped after the commit moved would claim a commit it never ran against, and the whole point of the stamp is what a reader is misled by; an unborn repository's absent HEAD is a value like any other, so the first commit correctly marks a run taken before it."
  - "The run keeps its own epoch. `runGen` is bumped only by startMeasuredRun, so a git-state or lines-of-code refresh landing while a command runs cannot make the command's answer inert — the two kinds of measured message have two lifetimes and one guard would conflate them."
  - "The output page is a recap level and not a fourth view. D-07 describes descending and coming back, which is the level model the recap already had (root, phase, plan), so the page inherits the cursor, the path and the wraparound by existing rather than by reimplementing them."
  - "The run's line is composed where the value is accepted and stored as a string. The renderer reads what the handler wrote, so two renders of an unchanged model stay byte-identical and the age never comes from a clock read in View — the same rule 05-05 established for the other two figures, applied to the third."
  - "The disclosure is one sentence in the footnote the reader already reaches with the help key, present exactly when a configuration declares commands, plus a README for the reader who has not run the tool yet. It is asserted as a substring and as a width rather than as a golden, because the fact under test is its presence at the narrow tier in an overlay that pans rather than wraps."
  - "The absence D-03 requires is asserted on three surfaces separately — the ladder from hintLadder, the overlay from fullHelp, and the section from the rendered rows and the ids its cursor can reach. One assertion over a frame cannot tell a genuinely absent binding from a binding that fell off a width budget, and those are different facts about the program."

requirements-completed: [KPI-05, KPI-06]

coverage:
  - id: D1
    description: "A project with no configuration shows no run binding on any of the three surfaces and pressing the keys runs nothing; a configuration that exists and cannot be read is stated rather than treated as absent; a project that declares commands shows them on all three surfaces"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/tui/keys_test.go#TestNoConfigNoFeature"
        status: pass
      - kind: unit
        ref: "internal/tui/keys.go#keyMapFor — the derivation from measured.Config, with defaultKeyMap as the no-config value"
        status: pass
    human_judgment: false
  - id: D2
    description: "Pressing a run key dispatches exactly the configured argv as a real subprocess and nothing else, the guard admits no second run while one is in flight, and the press survives the run being cancelled"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/tui/keys_test.go#TestBuildKey"
        status: pass
      - kind: unit
        ref: "internal/tui/measuredstate_test.go#TestMeasuredRunCancelledOnClose"
        status: pass
    human_judgment: false
  - id: D3
    description: "No run can start from anything but an explicit press: exactly one call site reaches the runner, it is called from recap.go's key branch and nowhere else, and a resize, an arrival, a label tick, a refresh and the presses j, k, ?, esc and r leave the run epoch untouched"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/tui/measuredstate_test.go#TestMeasuredRunSingleEntry"
        status: pass
    human_judgment: false
  - id: D4
    description: "The measured line states the count, how it was counted and how long ago, all three on the one line, and says what happened instead of a count when the run was stopped by its bound or could not start"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestMeasuredLineShape"
        status: pass
      - kind: e2e
        ref: "internal/tui/recap_test.go#TestGoldenRecapMeasuredBuild"
        status: pass
    human_judgment: false
  - id: D5
    description: "The retained diagnostics are readable on the output page, the number that did not fit is stated with them, a timed-out run says so instead of its exit status, and a page with no run or no output says which condition holds rather than rendering empty"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestBuildOutputPage"
        status: pass
      - kind: e2e
        ref: "internal/tui/recap_test.go#TestGoldenRecapMeasuredBuild — golden-buildoutput-80x24.golden"
        status: pass
    human_judgment: false
  - id: D6
    description: "A result taken at a commit the repository has since left is marked no longer current through the same staleness marker the ages use; a result at the HEAD on screen keeps no marker; and the arriving commit starts no second run"
    requirement: "KPI-06"
    verification:
      - kind: unit
        ref: "internal/tui/measuredstate_test.go#TestRunResultStaleOnHeadChange"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestMeasuredLineShape — the stale and updating marks on the run row"
        status: pass
    human_judgment: false
  - id: D7
    description: "A reader who wants to know what code the tool will execute finds it in the overlay, present exactly when a configuration declares commands and absent when none does, and the sentence is whole at the narrow tier"
    requirement: "KPI-06"
    verification:
      - kind: unit
        ref: "internal/tui/keys_test.go#TestConfigDisclosure"
        status: pass
      - kind: docs
        ref: "README.md — the .efx-next.yaml section and What the tool executes"
        status: pass
    human_judgment: false
  - id: D8
    description: "The run row's register at the narrow tier, and whether the output page's wording reads well in a herdr pane, are product calls the plan routes to the phase's UAT rather than freezing by assertion (A-05-12, A-05-14)"
    verification: []
    human_judgment: true
    rationale: "The goldens prove the row is present, qualified and fitted at 80x24 and the frame gate proves it fits at 45 cells; they cannot say whether a person reads it well there. 05-VALIDATION.md lists the wording calls on its manual-only table, which is where they belong."

duration: 34min
completed: 2026-09-15
status: complete
---

# Phase 5 Plan 06: Run Keys, the Measured Line and the Output Page Summary

**The configured commands get keys that exist only when the commands do, one press runs the user's argv and nothing else, the measured line states its count, its method and its age, and Enter opens the output while a moved HEAD marks the held result instead of re-running it**

## Performance

- **Duration:** 34min (measured from the plan's base commit to the summary)
- **Started:** 2026-09-15T13:13:55Z
- **Completed:** 2026-09-15T13:48:34Z
- **Tasks:** 3
- **Files modified:** 13
- **Estimate vs actual:** 74000 estimated tokens, 29810 realized (chars/4 over the plan's diff). The estimate was 2.5x over. The miss is one-directional and has a name: the plan priced discretion it did not have to spend. The key letters, the page's row grammar, the wording of the outcome line and the shape of the disclosure were all settled by the decision record before the plan was written, and the decisions this plan did face (the second epoch, the level-versus-view call, the stamp's instant) were settled by reading 05-05's own patterns rather than by exploring.

## Accomplishments

- D-03 landed as a derivation rather than a guard. `keyMapFor(cfg)` returns the default map when neither command is declared and adds each binding exactly when its command is; because `hintLadder` and `fullHelp` are pure functions of a `KeyMap` value, no handler anywhere consults the configuration and a binding that would run nothing cannot be built. A project with no file is byte-identical to the program before this plan.
- One key per command, one dispatch site. Both keys reach `startMeasuredRun` through the same branch of the key handler, which derives the run's context from the model's lifetime context and bumps `runGen`. `TestMeasuredRunSingleEntry` asserts that shape by reading the package's own non-test sources — the runner is named in measuredstate.go alone and the dispatch helper is called from recap.go alone — and then asserts it behaviourally: a resize, an arrival, a label tick, a refresh and the presses `j`, `k`, `?`, esc and `r` all leave the epoch at zero, and the next real press moves it.
- The measured line carries D-09's three facts in one stored string: the count, the classification's own method value read from the classification, and the age taken from the label refresh. A run stopped by its bound reads `timed out`, a run that could not start reads `could not run`, and a silent non-zero exit reads its status — each instead of, never beside, a count that would be a lie.
- D-08's git-event half landed beside 05-05's age half. The held result carries the HEAD resolved at dispatch, and `measuredRunCurrent` is the single string comparison both enforcement sites read: acceptance, so a run that outlived its commit is stale the moment it lands; and the arrival branch, so a commit after a run marks the figure. Nothing re-runs — the test asserts the marker and the epoch together, because the temptation the prohibition names is exactly to refresh the figure.
- D-07's page is a level, not a view. `recapEnterRun` adopts `recapLevelBuild`, so Enter descends and Esc ascends through the machinery the recap already had, and the page renders the outcome line, the retained diagnostics indented under it, and the count that did not fit. A page with no run behind it and a run with nothing to show each say which condition holds; a blank full-screen page would be indistinguishable from a rendering failure.
- D-05's disclosure is in the product and beside it. `helpConfigLine` joins the recap overlay's footnote exactly when a configuration declares commands, and `README.md` — the project's first — states what the tool is, how to run it, the keyboard, and the `.efx-next.yaml` contract, including that the file is outside `.planning/` and why. The sentence is 45 cells wide, which the plan made a gate rather than a hope.
- Two goldens freeze the new surfaces as a diff a reader can check: `golden-recap-measured-build-80x24.golden` against the warmed section it extends, and `golden-buildoutput-80x24.golden` as the page itself, both reviewed byte by byte. Every pre-existing golden and every frozen digest is unchanged.

## Task Commits

Each task was committed atomically:

1. **Task 1: Keys that exist only when the commands do** - `5dca078` (feat)
2. **Task 2: The measured line and the page behind it — a new level, reached by Enter** - `0cfe70d` (feat)
3. **Task 3: Say what it will execute — the trust statement, the tests, the goldens** - `7550dfc` (feat)

No deviation commits were needed between the tasks; both auto-fixes below landed inside the task that found them.

**Plan metadata:** (this commit) (docs: complete plan)

## Files Created/Modified

- `internal/tui/keys.go` - `KeyMap.Build` and `KeyMap.Test`, and `keyMapFor(cfg)` deriving the map from the configuration with the default as the no-config value
- `internal/tui/model.go` - the configuration read in the constructor with its three outcomes, the `measuredRunMsg` branch and its epoch guard, and the key branch that dispatches a run
- `internal/tui/measuredstate.go` - the run's state and result types, `measuredRunMsg`, `runGen`, `startMeasuredRun` and `acceptMeasuredRun`, the stamp and the one currentness rule both sites read, and the run rows
- `internal/tui/recap.go` - `recapRowBuild` and `recapLevelBuild`, `recapEnterRun` and the Enter/Esc arms, `measuredRunLine`, `measuredRunRow` with its count, method, qualifiers and age, and the register the row takes when its count is non-zero
- `internal/tui/buildpage.go` - the page as rows: the heading, the outcome line, the retained diagnostics, the omission notice, and the no-run and no-output sentences
- `internal/tui/live.go` - `refreshMeasuredAges` extended to the two run rows, so one pass is the only writer of all four lines
- `internal/tui/view.go` - `helpConfigLine` and `helpFootnote`'s recap arm, with the reason for the placement recorded at the constant
- `internal/tui/keys_test.go` - created: `runConfig`, the configured fixtures over the production constructor, the three-surface assertions, `TestBuildKey`, `TestNoConfigNoFeature` and `TestConfigDisclosure`
- `internal/tui/measuredstate_test.go` - the stale-on-head-change test rewritten around real presses and real arrivals, `TestMeasuredRunSingleEntry` and `TestMeasuredRunCancelledOnClose`
- `internal/tui/recap_test.go` - `parseRecapFixture`, `configuredModelOver`'s fixture path, the run line's shape and wording subtests, `TestBuildOutputPage` and `TestGoldenRecapMeasuredBuild`
- `internal/tui/testdata/golden-recap-measured-build-80x24.golden`, `golden-buildoutput-80x24.golden` - the warmed report with the run's line, and the page the run opens
- `README.md` - created: what the tool is, how to run it, the keyboard, the `.efx-next.yaml` contract and what the tool will execute

## Decisions Made

- **The map is derived, the handlers are not guarded.** Stated in `keyMapFor`'s doc comment: D-03 is cheaper as a derivation than as a guard because the ladder and the overlay are already pure functions of a `KeyMap` value, so the absence of a command and the absence of its binding are one fact instead of two that must not drift.
- **The invalidation is a marker, never a re-run.** Written at the currentness helper and asserted in the stale test's body, which reads the marker and the epoch together: the alternative — recompute the figure at the new commit — is what T-05-30 forbids, so the assertion that would catch it is the same one that proves the marker.
- **The stamp is taken at dispatch.** The doc comment gives the reason the plan asked for: a result stamped after the commit moved claims a commit it never ran against.
- **The run has its own epoch.** `runGen` sits beside `gen` rather than extending it; the branch's comment records the failure the separation prevents — a background refresh landing while a command runs must not make the command's answer inert.
- **The output page is a level.** Recorded at `recapLevelBuild`: D-07 describes descending and returning, which the level model already provides, so the page inherits the grammar rather than reimplementing a screen.
- **The disclosure is placed where keys are already learned.** `helpConfigLine` joins the footnote the help key already shows, conditioned on the configuration that makes it true, and the README covers the reader who has not run the tool. The width was made a gate because the overlay pans rather than wraps, so a longer sentence would be met mid-word at the tier this product exists to serve.
- **The three surfaces are asserted separately and named in the failure.** `assertNoRunBindings` and `assertRunBindings` take the surface's name and read it from a different function each time — `hintLadder`, `fullHelp`, and the rendered rows plus the ids the cursor can reach — because a frame alone cannot distinguish an absent binding from a narrow terminal.
- **The run row is a stored string like its neighbours.** Composed in `measuredRunRow` and written by `refreshMeasuredAges`; the renderer reads it. This is 05-05's rule extended to the third figure rather than a new one, and it is why the stale marker can change the frame without a second writer.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] A run that could not start left no line at all**
- **Found during:** Task 3 (Say what it will execute), while writing the unclassifiable-run subtest
- **Issue:** `measuredRunRow` returned an empty string whenever the run was neither held nor in flight. The effect was that a dispatch failing outright — no previous result, the command unable to start — produced a press that appeared to do nothing. That is precisely the disagreement T-05-31 rates high from the other direction: the binding exists and promises a run, and the surface says nothing about the run that did not happen.
- **Fix:** the not-held branch now distinguishes its three cases: in flight renders the updating mark, an error renders `could not run`, and only the never-asked case renders nothing. The doc comment records the T-05-31 reason.
- **Files modified:** `internal/tui/recap.go`
- **Verification:** the new `TestMeasuredLineShape` subtest drives a `measuredRunMsg` carrying only an error and asserts the row reads `could not run` and that the line carries no page id — a result nobody can open must not advertise one. The full package passes under `-race`.
- **Committed in:** `7550dfc` (Task 3 commit; `recap.go` is in the plan's `files_modified` set but not in Task 3's own `<files>` list, which is why this is recorded here)

### Reported, not fixed (gate premise false — pre-existing, outside this task's changes)

**Task 2's sanitize gate counts a line this plan did not write.** The gate expects `grep -v '^[[:space:]]*//' internal/tui/buildpage.go internal/tui/recap.go | grep -c 'Sanitize('` to be 0 and it returns 1. The single match is `log.Sanitize(filepath.Base(root))` in `recapBreadcrumb` — Phase 4's T-04-01 mitigation for a filesystem path, written before this plan and correct where it stands. `internal/tui/buildpage.go` alone is 0, which is the fact the gate exists to establish: the page renders bytes the runner already sanitized at the parse boundary and never sanitizes again (T-05-35, accepted). Removing the Phase-4 call to make a grep green would delete a mitigation to satisfy a counting rule, so it was left alone and the premise is recorded here.

### Observations (no change; recorded because the plan predicted otherwise)

**`golden-recap-root-80x24.golden` did not move.** The plan's `<done>` expected the root golden to move again while the log, empty and plan goldens held. Nothing in this plan changes the cold root frame: the run's row exists only when a runner and a result do, and the disclosure is not rendered in a recap frame at all. The file is untouched, the frozen digest map is untouched, and `go test -run TestGolden` is green — the expectation was wrong about the frame, not the frame about the feature.

---

**Total deviations:** 1 auto-fixed (bug), 1 recorded false gate premise, 1 recorded observation
**Impact on plan:** No scope creep. Every file touched is in the plan's `files_modified` list. The auto-fix was required for the plan's own acceptance criterion — a run that produces no line at all is the failure the criterion was written to prevent — and it was committed inside the task that found it.

## Issues Encountered

- **Escape is not the key the binding matches.** `TestMeasuredRunSingleEntry`'s behavioural leg failed with "the run key dispatched nothing, so the epoch above proves nothing" because the help mode it opened with `?` was never left: `tea.KeyEscape` yields `"\x1b"` from `msg.String()` and the binding is `"esc"`, so `key.Matches` said no. The diagnosis was made with a throwaway debug test that logged the mode and epoch after each press, then deleted; the production tests send `tea.KeyPressMsg{Code: tea.KeyEsc}`, which is what the existing key tests already used. Recorded because the trap is silent: a test that presses Escape the obvious way asserts nothing and exits green.
- **The first generated build golden omitted the code and git rows.** The configured fixture was the cold one, so the frozen frame showed the run's line above an empty section — a delta against nothing. Wrapping it with the warmed builders produced the frame the golden now holds, which reads as a diff against `golden-recap-measured-80x24.golden` and is the only shape in which "where in the section the line lands" is checkable.
- **The plan was executed across two sessions.** The predecessor stopped on a context budget limit after Task 1 and Task 2 were committed. The working tree was read before anything was staged, the ledger confirmed the base and the three commits, and no completed task was redone.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- KPI-05 is complete and closed: the command is per-project and argv-shaped (05-03), reached only by an explicit press through a single call site (this plan), with the count, its method and its age on the line and the bounded output readable on the page.
- KPI-06 is complete and closed, claimed here jointly with 05-05: this plan is where the staleness vocabulary established there receives its second cause, the commit, and where the run's own figure carries the same provenance marker.
- The three assumptions this plan carried are resolved. A-05-13 (nothing replaces the absent bindings) is asserted in all three surfaces; A-05-14 (elapsed time on the page rather than the line) is visible in the outcome line and frozen in the page golden; A-05-15 (no-run and no-output pages say which condition holds) is two titled subtests of `TestBuildOutputPage`.
- 05-07 inherits a run path worth soaking: a press spawns a real process group, the model cancels it on close, and `TestMeasuredRunCancelledOnClose` proves the cancel with a command that would otherwise sleep for a minute. The soak should also measure the second epoch's behaviour under a burst of arrivals while a command runs.
- Phase 5 UAT should exercise the two calls this plan deliberately left to it: whether the run's line and the output page read well at 45 cells, and whether the register the line takes on a non-zero count is the one the reader wants.

---

*Phase: 05-measured-kpis-hardening*
*Completed: 2026-09-15*

---

## Self-Check: PASSED

- `internal/tui/buildpage.go` — FOUND
- `internal/tui/keys_test.go` — FOUND
- `internal/tui/testdata/golden-recap-measured-build-80x24.golden` — FOUND
- `internal/tui/testdata/golden-buildoutput-80x24.golden` — FOUND
- `README.md` — FOUND
- `.planning/phases/05-measured-kpis-hardening/05-06-SUMMARY.md` — FOUND
- Commits `5dca078`, `0cfe70d`, `7550dfc` — all reachable
- Ledger: base `6e3527521310cbb281ac7a16f5f905a9ae728d6c`, `plan_head_before`..HEAD = 3 commits, matching `actuals.commits: 3`
