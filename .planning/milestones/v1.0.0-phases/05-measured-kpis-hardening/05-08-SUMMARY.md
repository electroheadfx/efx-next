---
phase: 05-measured-kpis-hardening
plan: 08
subsystem: tui
tags: [go, bubbletea, tui, recap, measured-kpis, failure-statement, fixed-literals, threat-mitigation, kpi-04, kpi-05]

requires:
  - phase: 05-measured-kpis-hardening
    provides: "The Measured section: its two rows, their ages, the single composer in refreshMeasuredAges and the byte-stability rule that the renderer reads strings and never a clock (05-05)"
  - phase: 05-measured-kpis-hardening
    provides: "The run rows and the output page, whose `could not run` literal is the precedent the failure statement follows (05-06)"
  - phase: 05-measured-kpis-hardening
    provides: "measured.Load's refusal path, configureMeasured's runner construction and the configErr field the recap now states (05-03, 05-04)"

provides:
  - "recapConfigError — the refused configuration stated on the recap in one fixed dim line above every body state, naming the file and the remedy the tool actually implements"
  - "measuredRefreshFailed — the fixed `refresh failed` clause the two measured rows carry when their traversal did not run, stated once by measuredFailureClause"
  - "measuredRowDue — the row condition ('a figure was measured, or the traversal failed') written once for both figures"
  - "The recompose-and-rebuild change in both failure arms of the measured message handling, so a retained failure is published where the state changed"
  - "discardRefreshArtifact — the recap harness drops the failure its own entry refresh leaves on every fixture model, so the goldens keep freezing the state the fixture built"

affects: [05-09, 05-10]

actuals:
  tokens: 9158
  tasks: 3
  commits: 3
plan_head_before: 3d8d19bad665327a912f0b8f5f84c1abae5d6c90

tech-stack:
  added: []
  patterns:
    - "A retained failure is stated, never merely kept: every field the model holds as a failure (configErr, err, locErr) has a rendered statement whose wording is a fixed literal — the error value is read for whether it is set and never for what it says"
    - "A statement is a clause appended after the figure and its age, or a row of its own when there is no figure — never a substitution, because D-17's keep-last-good is why the reader keeps a figure a later traversal could not renew"
    - "A row that carries no measurement carries no `counted` marker and no age: an age is a claim about a measurement, and a failure earns a row precisely so the absence cannot read as a clean result"
    - "A shared rule is expressed once for both figures — the epoch guard, the age composer, the failure clause and the row condition — so the rule belongs to the model rather than to either traversal"

key-files:
  created: []
  modified:
    - internal/tui/recap.go
    - internal/tui/live.go
    - internal/tui/model.go
    - internal/tui/measuredstate.go
    - internal/tui/keys_test.go
    - internal/tui/measuredstate_test.go
    - internal/tui/recap_test.go

key-decisions:
  - "The configuration statement rides above every body state, `!valid` included (A-05-18): a refused configuration is a fact about the project, not about the page, and it disables the feature rather than the dashboard — the report still renders beneath it"
  - "The statement names only a remedy the tool implements: the configuration is read once at construction and no key re-reads it, so the sentence says to fix the file and restart rather than promising a retry key that does not exist (A-05-21)"
  - "A failure with no figure behind it still earns a row (A-05-19): the alternative is a band that is absent, which the reader cannot tell apart from a band that has not loaded yet — and one of those two states is a problem the reader can fix"
  - "The failure clause is additive and never replaces the age or the stale mark (A-05-20): the age is a fact about when the figure was measured, and a failed refresh changes nothing about that instant"
  - "Both figures state the failure in one literal and one register, composed by measuredFailureClause; the git row's conflicts keep the error colour, so the dim register stays the frame's 'this is a fact', not an alarm"
  - "The harness's fixture models drop the failure their own entry refresh leaves (their root is not a repository), because that artifact would put `git: refresh failed` into every golden; the failure rendering is asserted by tests that plant the error on the model instead"

requirements-completed: [KPI-04, KPI-05]

coverage:
  - id: D1
    description: "A `.efx-next.yaml` the loader refused is stated on the recap in one fixed dim line naming the file and the consequence, with the report still rendering beneath it — and no such line in the clear states"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/tui/keys_test.go#TestNoConfigNoFeature"
        status: pass
    human_judgment: false
  - id: D2
    description: "A git-state refresh that failed is stated on the git row, with a retained figure and without one; a later success clears the statement"
    requirement: "KPI-04"
    verification:
      - kind: unit
        ref: "internal/tui/measuredstate_test.go#TestMeasuredEpochGuard"
        status: pass
    human_judgment: false
  - id: D3
    description: "A walk that failed is stated on the loc row on the same terms, and a shortfall clause and a failure clause are distinguishable on one row"
    requirement: "KPI-04"
    verification:
      - kind: unit
        ref: "internal/tui/measuredstate_test.go#TestMeasuredLocDispatch"
        status: pass
    human_judgment: false
  - id: D4
    description: "Neither the loader's diagnostic nor a traversal's error text reaches the frame: each statement is a fixed literal and each message is read for presence only"
    verification:
      - kind: unit
        ref: "internal/tui/keys_test.go#TestNoConfigNoFeature (the planted-sentinel subtest)"
        status: pass
      - kind: unit
        ref: "internal/tui/measuredstate_test.go#TestMeasuredEpochGuard (the traversal-message absence assertion)"
        status: pass
      - kind: automated_ui
        ref: "grep -v '^//' internal/tui/recap.go | grep -c '\\.Error()'  # prints 0"
        status: pass
    human_judgment: false
  - id: D5
    description: "The frame stays clock-free and the measured goldens stay green: the clause is composed on the update goroutine and a row that read a clock at render time would break byte-identity"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapRenderIsClockFree"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGoldenRecapMeasured"
        status: pass
      - kind: unit
        ref: "go test ./internal/tui/ -count=1 -race"
        status: pass
    human_judgment: false

duration: 16min
completed: 2026-09-15
status: complete
---

# Phase 05 Plan 08: Every Retained Failure Is Stated Summary

**Three failures the model kept and stated nowhere — a refused configuration, a failed git refresh and a failed walk — now render on the surface the reader is already reading, in fixed literals that keep the loader's and the traversals' own text out of the frame**

## Performance

- **Duration:** 16 min (measured from the plan ledger's base `3d8d19b` to the third task commit; the session was compacted mid-plan, so this is elapsed execution time)
- **Started:** 2026-09-15T15:32:37Z (ledger base `3d8d19b`)
- **Completed:** 2026-09-15T15:48:52Z
- **Tasks:** 3 of 3
- **Files modified:** 7 (6 in the plan's set, plus the recap harness file the deviation below records)

## Accomplishments

- Gap 1 of `05-VERIFICATION.md` is closed: the three fields the model retains as failures are stated on the frame. A refused `.efx-next.yaml` puts one dim line above whatever the recap body is showing — the loading label included — naming the file and the remedy the tool actually implements; a failed git refresh and a failed walk each put one dim `refresh failed` clause on their own row.
- The systematic case the 05-REVIEW pass named as the unwritten second defect is covered rather than assumed away: when nothing has ever been measured, `haveGit`/`haveLoc` are false and the row still appears, carrying no count, no `counted` marker and no age — because a band that is simply absent is indistinguishable from one that has not loaded, and only one of those two states is a problem the reader can fix.
- Both failure arms of the measured message handling now recompose the rows and rebuild the body, exactly as their success arms do. The epoch guard stays the branch's first line, so a superseded failure raises nothing about the current refresh; the walk's commit-identity check stays where it was, and a stale result's drop states nothing.
- The keep-last-good discipline is preserved and asserted: a retained figure keeps its counts, its shortfall and the age of the traversal that produced it, with the failure appended after them — and `haveGit`/`haveLoc` go on meaning "a figure was measured", so the statement and the figure stay distinguishable at every site that asks about either (A-05-20).
- The threat disposition holds as a test rather than a comment: the loader's sentinel never reaches the frame, no traversal's message reaches a row, and the `.Error()` grep gate over `recap.go` prints 0.

## Task Commits

Each task was committed atomically:

1. **Task 1: A refused configuration is stated on the recap** — `ae71547` (feat)
2. **Task 2: A failed git refresh is stated on the git row** — `5f12c93` (feat)
3. **Task 3: A failed walk is stated on the loc row** — `75e479e` (feat)

**Plan metadata:** the SUMMARY commit follows this file.

## Files Created/Modified

- `internal/tui/recap.go` — `recapConfigError` beside `recapLoadError`, the prepend in `recapBody` (split from the new `recapStateRows` so the statement sits above every state), `measuredRefreshFailed` beside `runTimedOut`/`runCouldNotRun`, `measuredFailureClause`, and the failure branches plus appended clauses in `measuredGitRow` and `measuredLocRow`.
- `internal/tui/live.go` — `measuredRowDue` states the row condition once for both figures, and `refreshMeasuredAges` composes a row when a traversal failed even though no figure was measured.
- `internal/tui/model.go` — both failure arms (`measuredGitMsg`, `measuredLocMsg`) recompose the rows through `refreshMeasuredAges(m.now())` and rebuild the body through `syncBody()`, with the epoch guard still first and the commit-identity check untouched.
- `internal/tui/measuredstate.go` — the `configErr`, `err` and `locErr` comments now say where each failure is stated, replacing the promise that a later plan would do it.
- `internal/tui/keys_test.go` — `TestNoConfigNoFeature` asserts the statement on the frame, the report still rendering beneath it, the planted sentinel's absence, and no line in the usable-configuration and absent-file states.
- `internal/tui/measuredstate_test.go` — the retention subtests gain their frame legs (retained plus statement, first-failure with no figure, cleared by a success, a superseded failure that raises nothing, a stale drop that raises nothing, and the shortfall-versus-failure pair on one row) through the new `epochModel` and `measuredRowMatching` helpers.
- `internal/tui/recap_test.go` — `discardRefreshArtifact`, called from `enterRecapView` before the parse lands (the deviation below).

## Decisions Made

- The configuration statement is prepended in `recapBody` rather than inside a branch: it rides above every state including `!valid`, because a reader whose configuration was refused before any model landed is exactly the reader who needs it (A-05-18).
- The literal names the remedy the tool implements — fix the file and restart — because the configuration is read once at construction and no key re-reads it (A-05-21). A sentence promising a retry key would be the same class of lie as the silence being repaired.
- The failure clause is one literal for both figures, composed once by `measuredFailureClause`: a failure is the section's fact and not either traversal's, and two spellings would be two grammars for one state. The row condition follows the same argument through `measuredRowDue`.
- The clause is dim, `staleMark`'s register and for its reason: the error register is spent on the conflict and error counts, and a refresh that could not run is a fact about the frame rather than an alarm inside it.
- The clause is appended after the age (git) and after the shortfall and age (loc), so a row reads count, then what is missing from it, then how old it is, then whether it is still being renewed.
- The harness drops the failure its own entry refresh leaves rather than regenerating the goldens: the fixture's root is not a repository, so the failure is an artifact of the fixture, and a golden that froze it would assert the harness instead of the rule.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] The recap harness's fixture models carried a spurious retained failure**
- **Found during:** Task 2 (the git row's frame legs), when the whole `internal/tui` suite was first run after the row condition changed.
- **Issue:** `enterRecapView` drives the entry's real measured refresh, and every fixture model's root is either `testProjectRoot` (a path that does not exist) or a copied `.planning/` tree with no repository around it — so both traversals fail by construction and `measured.err`/`measured.locErr` were set on every fixture. Invisible while nothing rendered a failure, the artifact now put `git: refresh failed` into seven frozen frames (`golden-recap-root`, `-measured`, `-measured-build`, `-stale`, `-updating`, the KPI pair and the phase/plan frames), which the plan's own gate requires to stay green: "a clause that leaked into the measured goldens would mean it renders without a failure".
- **Fix:** `discardRefreshArtifact` (in `recap_test.go`) clears the two errors and recomposes the rows, called at the end of `enterRecapView` *before* `landRecapParse` — so the parse's single publish composes the fixture's real body. It deliberately does not call `syncBody`: a republish after the cursor is placed re-follows a row taller than the band back to its head (`recapFollowCursor`'s two rules are mutually unsatisfiable for such a row, so the publish is not idempotent there), and `TestRecapWrapFollow` caught exactly that when the helper ran after the parse.
- **Files modified:** `internal/tui/recap_test.go` — outside the plan's `files_modified` set, which lists only `measuredstate_test.go` among the test files.
- **Verification:** the full `internal/tui` suite is green including the eight golden tests and `TestRecapWrapFollow`; the failure rendering stays asserted, non-vacuously, by the legs that plant the error on the model (a mutation check reverting the row condition makes `TestMeasuredEpochGuard` fail and restoring it makes it pass).
- **Committed in:** `5f12c93` (part of Task 2's commit).

---

**Total deviations:** 1 auto-fixed (Rule 3)
**Impact on plan:** The fix is confined to the test harness and changes no production path; without it the plan's own verification gate cannot pass. The plan's row changes, statements and literals are exactly as written.

## Issues Encountered

- Task 2's commit contains the loc row's composer rewrite as well as the git row's, because the two composers were rewritten together (the plan's Task 3 generalises the same two edits). Task 3's commit then carries the loc arm's recompose, `measuredRowDue` and the walk's frame legs. The split is a commit-boundary artifact, not a scope change: every file both tasks list is in the plan's `files_modified` set.
- The plan's verification block spells its whole-suite command as `go test ./internal/ -count=1`; there is no Go package at `internal/`'s root, so it was run as `go test ./internal/... -count=1` — all eight packages green.
- `.planning/milestone.lock` is present and untracked in the working tree. It is pre-existing, was not created or touched by this plan, and was deliberately left neither staged nor removed.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- Gap 1 of `05-VERIFICATION.md` is closed: every retained failure the model holds has a rendered statement, each with a first-failure form that carries no figure, and no statement renders when the corresponding success is current.
- 05-10 changes `recapRows` in `recap.go`; this plan changes `recapBody` above it and the two measured row composers, so the serialisation the plan's artifacts note is unchanged — 05-10 rebases onto a body whose statement rows are already prepended.
- The full suite is green: `go test ./internal/... -count=1` in about 55 s and `go test ./internal/tui/ -count=1 -race` in about 33 s, both inside the budget the phase's gates allow.

## Self-Check: PASSED

- `internal/tui/recap.go`, `internal/tui/live.go`, `internal/tui/model.go`, `internal/tui/measuredstate.go`, `internal/tui/keys_test.go`, `internal/tui/measuredstate_test.go` and `internal/tui/recap_test.go` all exist and are modified.
- Commits `ae71547`, `5f12c93` and `75e479e` exist on `gsd/phase-05-measured-kpis-hardening` (measured against the plan ledger's base `3d8d19b`).
