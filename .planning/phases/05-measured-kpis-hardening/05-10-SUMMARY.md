---
phase: 05-measured-kpis-hardening
plan: 10
subsystem: measured
tags: [go, measured-kpis, gap-closure, context-cause, timeout, recap, fallback, truncation, warnings, threat-mitigation]

requires:
  - phase: 05-measured-kpis-hardening
    provides: "Runner, Run, Result, NewRunner — argv-only execution in a fresh process group under D-04's bound, with the timed-out/abandoned contract this plan repairs, and Result.TruncatedLines counted at the parse boundary where the reader cuts a line (05-03)"
  - phase: 05-measured-kpis-hardening
    provides: "internal/tui/buildpage.go and the run's measured line — the page's rows helpers, the dim register, the omission notice this plan's truncation notice is ordered against, and the row's own budget of figure, shortfall and age (05-06)"
  - phase: 05-measured-kpis-hardening
    provides: "The recap harness (runFixtureModel, enterFixtureBuild and discardRefreshArtifact) and the measured rows' failure clauses — the state this plan's fallback case and its truncated-run fixture build on (05-08)"

provides:
  - "errRunTimeout — the runner's own bound as a comparable cause rather than as an error, handed to context.WithTimeoutCause so the deadline D-04 configured can be told apart from one the caller brought"
  - "The two-deadline outcome switch in Runner.Run, decided on context.Cause: only the sentinel arm sets TimedOut, and the abandoned arm returns the caller's own cause with the zero Result"
  - "assertAbandoned and runnerCallerBound — the shared assertion for a run that was abandoned rather than stopped, with a one-minute bound so the runner's own timer cannot be what ended either case"
  - "TestRunnerCallersDeadlineIsNotTheRunnersTimeout and TestRunnerCallersCancellationIsNotTheRunnersTimeout — the caller's deadline and the caller's cancellation, each ending a live process group that is then asserted gone"
  - "The plan level's single guarded resolution in recapRows: the phase index is resolved once into pi and that value — not a second call's answer — is what indexes the model"
  - "TestRecapPlanPageFallsBack and assertRootRows — the three-way fallback case (phase gone, plan gone, subject present), constructing the state the identity rule prevents a reader from reaching"
  - "buildPageTruncation and lineNoun — the page's shortened-lines notice, the first of its two closing notices, counted from the result itself and ordered above the omission"
  - "lineIndex — containsLine's positional sibling, for the assertion that is about the order two rows are met in rather than about their presence"

affects: [05-VERIFICATION, 05-REVIEW]

actuals:
  tokens: 5314
  tasks: 3
  commits: 3
plan_head_before: e4610851c47bed3e671ea23025c04659d5b0698c

tech-stack:
  added: []
  patterns:
    - "Two deadlines, one context: context.WithTimeoutCause names the tool's own timer as a sentinel cause, and the outcome switch reads context.Cause rather than the error — a derived context reads DeadlineExceeded whichever timer fired, so the cause is the only thing that can tell them apart"
    - "A flag that claims a cause is set only by the arm that observed that cause: TimedOut is a statement about D-04's bound, so the abandoned arm returns a cause and leaves the flag false rather than borrowing the timeout's vocabulary"
    - "An index used to index a slice is the value that was guarded: a second call next to a guarded first is a latent defect even when the two are adjacent and mutation-free today, and the repair removes the second call rather than trusting it"
    - "A notice's figure comes from the result the run produced, never from a comparison against what the page happens to hold — a page that derived its own count could state a total the capture never had"
    - "A repair's test constructs the state rather than reaching it, and says so in its comment: the fallback case plants a subject the model no longer has, because the guard that makes it unreachable in a live model is the very thing under test"

key-files:
  created: []
  modified:
    - internal/measured/runner.go
    - internal/measured/runner_test.go
    - internal/tui/recap.go
    - internal/tui/buildpage.go
    - internal/tui/recap_test.go

key-decisions:
  - "errRunTimeout is passed to context.WithTimeoutCause and the switch is decided on context.Cause(runCtx) — with WithTimeout the two deadlines are indistinguishable by error alone and the reader would be told the command was slow when the tool had simply abandoned it"
  - "Only the sentinel arm sets TimedOut; the abandoned arm returns the cause itself, so a caller's own deadline unwraps to context.DeadlineExceeded and its explicit cancellation to context.Canceled, with the zero Result — a partial count from a stream that was cut short is a figure that cannot say how much of its evidence is missing"
  - "The waitErr == nil arm stays first and the default (wait-delay) arm stays last: a command that finished under its own steam is a result whatever the context did afterwards, and neither deadline arm is the place a stubborn descendant's pipe belongs"
  - "The plan level resolves its phase once into pi and indexes Phases[pi], removing the second recapPhaseIndex() call rather than trusting it — the two calls are adjacent and mutation-free today, so the defect is latent, and the repair is one capture either way (T-05-51)"
  - "The truncation notice's count is the result's own TruncatedLines, passed in rather than recomputed: the fixture is three cut against two retained, so a page that recomputed the figure would state 2 and be caught"
  - "The notice is a sentence and not a bare count — a reader who counted the lines above it would otherwise be told nothing about their shape — and lineNoun gives it the singular at one"
  - "The notice lives on the output page and not on the measured row: the row is one line at the narrow tier's width and already carries the figure, the shortfall and the age, while a shortened line is a fact about the run's evidence — and the evidence is the page's. The row's equality across the two models is asserted, which pins the surface choice rather than describing it"
  - "The truncation notice is placed before the omission notice, and the argument is written down: what the reader is looking at comes before what they are not. The reverse order also reads plausibly, which is exactly why the argument belongs in the comment rather than in a future editor's reconstruction"

patterns-established:
  - "Cause-carrying bounds: a tool-set deadline is a named sentinel so context.Cause can distinguish it from a caller's, and the sentinel is never returned to a caller"
  - "Repairs of latent defects are documented as latent, with the reason the state is unreachable today beside the test that constructs it"
  - "A new sentence on a surface states whose count it spends and why the count could not have been derived locally"

requirements-completed: [KPI-05]

coverage:
  - id: D1
    description: "A run abandoned because the caller's own context ended is reported as abandoned: the error unwraps to the caller's own cause (context.DeadlineExceeded for a deadline it set, context.Canceled for an explicit cancellation), TimedOut is false, the Result is the zero value, and the process group the run started is gone"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/measured/runner_test.go#TestRunnerCallersDeadlineIsNotTheRunnersTimeout"
        status: pass
      - kind: unit
        ref: "internal/measured/runner_test.go#TestRunnerCallersCancellationIsNotTheRunnersTimeout"
        status: pass
    human_judgment: false
  - id: D2
    description: "A run the configured bound stopped is still reported as stopped by the bound, with whatever classification the command had produced by then and the group killed with it — the case 05-03 froze is untouched"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/measured/runner_test.go#TestRunnerTimeoutKillsGroup"
        status: pass
      - kind: other
        ref: "go test ./internal/measured/ -run TestRunner -count=1 -timeout 180s  # completes inside the bound"
        status: pass
    human_judgment: false
  - id: D3
    description: "The plan page resolves its subject once and falls back to the root when it has left: a gone phase, a gone plan and a present subject all render, with the index used to read the body being the value the guard produced"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPlanPageFallsBack"
        status: pass
      - kind: automated_ui
        ref: "grep -c 'Phases\\[m.recapPhaseIndex()\\]' internal/tui/recap.go  # prints 0"
        status: pass
    human_judgment: false
  - id: D4
    description: "A run whose reader had to cut a line says so on the page that holds its evidence, with the count the run itself reported, on the dim register, above the omission notice, singular at one — and a run that cut nothing renders no such notice, while the measured row is unchanged either way"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestBuildOutputPage (a run whose evidence was cut short says so with its own count)"
        status: pass
      - kind: automated_ui
        ref: "grep -n 'TruncatedLines' internal/tui/buildpage.go  # lines 77, 78, 136 — the field now has a production reader"
        status: pass
    human_judgment: false
  - id: D5
    description: "The two packages and their neighbours stay green: build, vet, both suites under -race, and the goldens unmoved, since the fixture's TruncatedLines is 0 and no golden carries a shortened-lines notice"
    verification:
      - kind: other
        ref: "go build ./... && go vet ./..."
        status: pass
      - kind: other
        ref: "go test ./internal/measured/ ./internal/tui/ -count=1 -race"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGoldenRecapMeasured"
        status: pass
    human_judgment: false

duration: 8min
completed: 2026-09-15
status: complete
---

# Phase 05 Plan 10: Two Deadlines, One Guarded Index, One Stated Notice Summary

**The runner says which deadline ended a run and marks only its own bound, the plan level indexes the phase it just resolved instead of asking twice, and the output page states the lines its reader had to shorten — the three remaining Warnings of `05-VERIFICATION.md`, each repaired on the surface that owned it and each with a test that constructs the state the defect lived in**

## Performance

- **Duration:** 8 min (measured from the plan ledger's base `e461085` to the third task commit)
- **Started:** 2026-09-15T16:01:45Z (ledger base `e461085`, 05-09's tracking commit)
- **Completed:** 2026-09-15T16:10:07Z
- **Tasks:** 3 of 3
- **Files modified:** 5 (all in the plan's `files_modified` set)

## Accomplishments

- **WR-02 — the caller's deadline is no longer the runner's timeout.** The two timers were indistinguishable because `runCtx.Err()` reads `context.DeadlineExceeded` whichever of them fired, and the old switch read exactly that. The repair names the tool's own timer (`errRunTimeout`, handed to `context.WithTimeoutCause`) and decides on `context.Cause(runCtx)`: only the sentinel arm sets `TimedOut`, and the abandoned arm returns the caller's own cause with the zero Result. A caller's deadline now unwraps to `context.DeadlineExceeded` and its explicit cancellation to `context.Canceled`, so a reader who sees a timeout can trust that raising the bound would have helped. The result is a claim about a cause, and only the arm that observed that cause may make it.
- **The bound's own case is untouched.** `TestRunnerTimeoutKillsGroup` still passes unchanged, the `waitErr == nil` arm is still first (a command that finished under its own steam is a result whatever the context did afterwards), and the wait-delay `default` arm is still last. What the command said before it was stopped is still shown with the flag that says why it stopped — T-05-18's sentence still travels whole in the Result.
- **WR-03 — the plan level resolves its phase once.** `recapRows`'s plan arm called `recapPhaseIndex()` a second time and used that value as the slice index; the arm now resolves the phase into `pi`, guards it, and indexes `Phases[pi]`, so the index used to read the body is the index that was guarded. The repair removes the second call rather than trusting it, and the grep gate prints 0 where the same command measures 1 against the tree before the change. The defect was latent — the two calls are adjacent and mutation-free today — and the comment says so, so the next reader can weigh the fix for what it is: a guard against a defect the code allowed rather than one it reached (T-05-51).
- **WR-04 — `Result.TruncatedLines` finally reaches a surface.** The field 05-03 added at the parse boundary was counted, carried and never read; the output page's first closing notice now states it, with the result's own figure and the bound it was cut to. The page states the fact it holds, the reader learns their evidence was shortened, and the notice sits above the omission notice because what they are looking at comes before what they are not. The count could not be derived locally and is not: a page that compared against its retained lines would state a figure the capture never had.
- **Every repair is tested by a state constructed on purpose, not by one that happened to occur.** The two runner cases give their runner a one-minute bound and end the context under it, so the runner's own timer cannot be what ended either run, and both assert the group is gone afterwards. The fallback case plants a phase the model no longer has — the state the row's identity rule prevents a reader from entering, which is exactly why it must be constructed. The truncation case plants three cut lines against two retained, so a page that recomputed the count would state 2 and be caught.
- **The three repairs share no code path.** The runner's causes are decided in `Run`'s outcome switch, the recap's index is resolved in `recapRows`'s plan arm, and the notice is composed in `buildPageRows`. No shared helper, no shared sentinel, no shared fixture — a regression in one cannot be masked by another.

## Task Commits

Each task was committed atomically:

1. **Task 1: Tell the two deadlines apart — a caller's cancellation is not the configured timeout** (tracer) — `84ad5df` (fix)
2. **Task 2: Resolve the plan level's phase once, and fall back when it has left** — `11a8fdf` (fix)
3. **Task 3: The run's output page states the lines the reader had to shorten** — `98cf61a` (fix)

**Plan metadata:** the SUMMARY commit follows this file.

## Files Created/Modified

- `internal/measured/runner.go` — the `errRunTimeout` sentinel beside `groupWaitDelay`, with its doc naming what it is for (distinguishing two timers the error cannot); `Run`'s doc rewritten so the three outcomes state which deadline produces which; `context.WithTimeoutCause` replacing `WithTimeout`; and the outcome switch deciding on `context.Cause(runCtx)`, with the abandoned arm returning the cause and the zero Result. `cmd.Cancel`, `cmd.WaitDelay` and the `waitErr == nil` / `default` arms are untouched.
- `internal/measured/runner_test.go` — `runnerCallerBound` (one minute), `assertAbandoned` (the shared assertion: no `TimedOut`, an error that unwraps to the wanted cause, the zero Result), `TestRunnerCallersDeadlineIsNotTheRunnersTimeout` (a helper process spawns a descendant and records it, the caller's own 500 ms deadline ends the run, the descendant is asserted gone) and `TestRunnerCallersCancellationIsNotTheRunnersTimeout` (a cancelled live run, the same assertions). `TestRunnerTimeoutKillsGroup` is untouched.
- `internal/tui/recap.go` — the plan arm of `recapRows`: `pi := m.recapPhaseIndex()` resolves the phase once, and `m.recapPlanIndex()`'s answer indexes `Phases[pi]`. The comment records that the defect was latent, that the second call is removed rather than trusted, and why the guard is the shape every other level in the file uses (T-05-51).
- `internal/tui/buildpage.go` — `buildPageRows` gains the truncation notice before the omission notice, with the ordering argument written down; `buildPageTruncation(truncated int)` composes `"%d %s shortened to %d bytes"` from the result's own count and `measured.MaxLineBytes`; `lineNoun(n int)` is the notice's noun, singular at one, declared beside the sentence that spends it rather than moved next to `errorNoun`. `buildPageOmission` is unchanged and still fires for dropped diagnostics.
- `internal/tui/recap_test.go` — `TestRecapPlanPageFallsBack` with `assertRootRows` and three subtests (missing phase, missing plan, subject present), its name sharing `TestRecapPlanPage`'s prefix so one `-run` filter selects both; the truncation subtest inside `TestBuildOutputPage` (notice present with the run's own count, the recomputed figure absent, the order met, the singular form, the measured row equal across models and free of "shortened", and a clean run rendering none of it); and `lineIndex`, the positional sibling of `containsLine`.

## Decisions Made

- `errRunTimeout` is passed to `context.WithTimeoutCause` and the switch is decided on `context.Cause(runCtx)`, because with `WithTimeout` the two deadlines are indistinguishable by error alone — and the reader would be told the command was slow when the tool had simply abandoned it.
- Only the sentinel arm sets `TimedOut`; the abandoned arm returns the cause itself (`context.DeadlineExceeded` or `context.Canceled`, whichever ended the caller's context) with the zero Result, keeping 05-03's contract that a partial count from a stream that was cut short is a figure that cannot say how much of its evidence is missing.
- The `waitErr == nil` arm stays first and the wait-delay `default` arm stays last: a command that finished under its own steam is a result whatever the context did afterwards, and neither deadline arm is the place a stubborn descendant's pipe belongs.
- The plan level resolves its phase once into `pi` and indexes `Phases[pi]`, removing the second `recapPhaseIndex()` call rather than trusting it. The two calls are adjacent and mutation-free today, so the defect is latent; the repair is one capture either way, and the comment names the shape as latent so nobody later weighs it as a crash that was reachable.
- The truncation notice's count is the result's own `TruncatedLines`, passed in rather than recomputed — the fixture is three cut against two retained, so a page that derived its own figure would state 2 and be caught by the test rather than by a reader.
- The notice is a sentence and not a bare count, because a reader who counted the lines above it would otherwise be told nothing about their shape; `lineNoun` gives it the singular at one, and it is declared beside the sentence that spends it.
- The notice lives on the output page and not on the measured row: the row is one line at the narrow tier's width and already carries the figure, the shortfall and the age, while a shortened line is a fact about the run's evidence — and the evidence is the page's. The row's equality across the two models is asserted, which pins the surface choice rather than describing it.
- The truncation notice is placed before the omission notice, and the argument is written into the code: what the reader is looking at comes before what they are not. The reverse order also reads plausibly, which is exactly why the argument belongs where the next editor will meet it.

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

- The tracer feedback gate ran after Task 1's commit as the plan's `type="tracer"` requires. No `gate="blocking-human"` on the task, auto mode not active, and the task's `<verify>` is entirely automated, so the interactive path under `human_verify_mode: end-of-phase` re-ran the verify end to end: `go build ./... && go vet ./...` clean, `go test ./internal/measured/ -run TestRunner -count=1 -timeout 180s` green, the new cases included. No checkpoint was synthesized, and the expansion tasks followed on a verified slice.
- The new runner case was proved non-vacuous by mutation: reverting the switch arm to `errors.Is(runCtx.Err(), context.DeadlineExceeded)` made `TestRunnerCallersDeadlineIsNotTheRunnersTimeout` fail with the diagnostic naming the flag as the defect, after which the sentinel form was restored and the full verification re-run green. The mutation existed only inside that check.
- The dispatch's git snapshot named HEAD as `3d8d19b`; the live HEAD at execution start was `e461085` (05-09's tracking commit, committed after the snapshot was taken). The plan ledger recorded `e461085`, and every count in this file — three task commits — is measured against it.
- `.planning/milestone.lock` is present and untracked in the working tree. It is pre-existing, was not created or touched by this plan, and was deliberately left neither staged nor removed.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- The three remaining Warnings are closed. With 05-08's Gap 1 (WR-01 folded into it) and 05-09's Gap 2, every gap and warning `05-VERIFICATION.md` and `05-REVIEW.md` raised against this phase now has a landing: the four Warnings were swept in the same round the plan asked for, each on the file that owned it.
- No in-tree caller passes a deadline to the runner today (`measuredCtx` is built with `WithCancel`), so the TUI's behaviour is unchanged by WR-02's repair; what changed is that a future caller's deadline is readable as one rather than misreported as the command being slow.
- `Result.TruncatedLines` now has a production reader, and the golden fixtures carry `TruncatedLines: 0`, so no golden moved and the page's shape at both tiers is unchanged for a run that cut nothing.
- The full suite is green: `go build ./... && go vet ./...` clean, `go test ./internal/measured/ ./internal/tui/ -count=1 -race` (about 19.4 s and 32.9 s), `go test ./internal/measured/ -run TestRunner -count=1 -timeout 180s` in about 11.3 s inside its 180 s bound, and the plan-level grep gate printing 0.

## Self-Check: PASSED

- `internal/measured/runner.go`, `internal/measured/runner_test.go`, `internal/tui/recap.go`, `internal/tui/buildpage.go` and `internal/tui/recap_test.go` all exist and are modified, as does this SUMMARY.
- Commits `84ad5df`, `11a8fdf` and `98cf61a` exist on `gsd/phase-05-measured-kpis-hardening` (measured against the plan ledger's base `e461085`).
- Working tree clean apart from the pre-existing untracked `.planning/milestone.lock`.
