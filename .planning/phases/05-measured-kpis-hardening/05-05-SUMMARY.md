---
phase: 05-measured-kpis-hardening
plan: 05
subsystem: tui
tags: [go, bubbletea, lines-of-code, provenance, staleness, golden-frames, d-13, d-15, d-17]

requires:
  - phase: 05-measured-kpis-hardening
    provides: "measured.GitState, the epoch guard, the dispatch seam and the reserved recap position (05-01)"
  - phase: 05-measured-kpis-hardening
    provides: "measured.LOCResult — the three figures, their four omission lists and the commit they describe (05-04)"
  - phase: 05-measured-kpis-hardening
    provides: "Config.Exclude and the two-stage exclusion chain the walk counts through (05-03)"
provides:
  - "The measured cache: the code figure is keyed by the commit it was computed at and recomputed exactly when that commit changes"
  - "A single measuredCurrent epoch guard serving both figures rather than one guard each"
  - "The Measured section's rows — the heading, the code figure with its D-15 split and omissions, the git state with its D-11 counts — in a fixed asserted order"
  - "measuredMarker — a provenance word that survives monochrome rendering, on the measured line itself"
  - "Measured ages routed through the existing label refresh, so the renderer never reads a clock"
  - "golden-recap-measured-80x24.golden and golden-recap-measured-45x24.golden — the section's shape at two tiers"
affects: [05-06, 05-07]

actuals:
  tokens: 24394
  tasks: 3
  commits: 5
plan_head_before: 6abb28129a7c97cf93e226d1110683af83cafb98

tech-stack:
  added: []
  patterns:
    - "Cache-by-identity: a derived figure travels with the identity it was derived from, so the reuse rule is a string comparison and the cache is correct because the value is a function of that identity"
    - "One guard, two figures: the epoch rule belongs to the model rather than to each measurement, so a second figure is a second message and not a second guard"
    - "Ages as stored strings: the renderer reads what a handler composed, which is what makes two renders of an unchanged model byte-identical"
    - "Provenance as a word rather than a colour: the marker has to survive the monochrome profile, so it is asserted under both profiles rather than described"
    - "A pair of goldens as a diff: the cold and warmed frames are frozen side by side, so the whole of what a measurement adds is readable at byte resolution"

key-files:
  created:
    - internal/tui/testdata/golden-recap-measured-80x24.golden
    - internal/tui/testdata/golden-recap-measured-45x24.golden
  modified:
    - internal/tui/measuredstate.go
    - internal/tui/model.go
    - internal/tui/recap.go
    - internal/tui/live.go
    - internal/tui/measuredstate_test.go
    - internal/tui/recap_test.go
    - internal/tui/testdata/golden-recap-root-80x24.golden
    - internal/tui/testdata/golden-recap-stale-80x24.golden
    - internal/tui/testdata/golden-recap-updating-80x24.golden
    - internal/tui/testdata/golden-recap-kpi-clear-80x24.golden
    - internal/measured/model.go
    - test/cli_contract_test.go

key-decisions:
  - "The code figure is cached against the commit, not against content or a dirty-tree flag: 05-04 made LOCResult a pure function of the commit, so a string comparison against LOCResult.Commit is the whole cache and an uncommitted edit correctly dispatches nothing."
  - "One epoch guard serves both figures. Two figures with two guards is two places for the rule to drift, so the rule is stated once on the model and the second figure arrives as a second message rather than a second guard."
  - "The lines-of-code walk is dispatched on recap entry and on a commit change, and never at startup: computing a figure nobody can see spends the user's CPU on their behalf without their asking, and the product rests on an idle cost near zero."
  - "The provenance marker is the word `counted`, not a glyph or a colour. The monochrome golden path must still distinguish a measured figure from a derived one, which rules out anything that survives only as an escape sequence."
  - "The section's heading is derived text and renders before any measurement lands (A-05-11). A section that appeared and vanished as measurements landed would make the frame's layout depend on timing; its figures do not follow it there, so a zero never stands where a measurement should be."
  - "The code figure's age does not expire and the git state's does. The figure is a pure function of the commit it names, so an old one is still that commit's answer and marking it stale would raise an alarm the reader cannot clear; the git state describes a working tree that moves whether or not the tool is watching."
  - "The un-warmed shared harness is the design, not a workaround: the models every recap golden is rendered through carry no measured state, so the cold and measured frames can be read as a pair and the difference between them is the whole of what a measurement adds."

requirements-completed: [KPI-02]

coverage:
  - id: D1
    description: "The lines-of-code figure is cached against the commit it was computed at: dispatched on recap entry and on a commit change, and by nothing else; a result from a superseded commit or generation is dropped; a failed walk leaves the previous figure in place"
    requirement: "KPI-02"
    verification:
      - kind: unit
        ref: "internal/tui/measuredstate_test.go#TestMeasuredLocDispatch"
        status: pass
      - kind: unit
        ref: "internal/tui/measuredstate.go — no timer, ticker or sleep, gated by grep"
        status: pass
    human_judgment: false
  - id: D2
    description: "The measurement is dispatched rather than performed: Update returns the command before the seam is called, and the seam is called only when the returned command executes — for both figures"
    requirement: "KPI-02"
    verification:
      - kind: unit
        ref: "internal/tui/measuredstate_test.go#TestMeasuredNeverBlocksUpdate"
        status: pass
    human_judgment: false
  - id: D3
    description: "The Measured section renders the heading, the code figure as three D-15 numbers with its omissions clause, and the git state's three D-11 counts, in a fixed asserted order, each measured line leading with a provenance marker that survives monochrome rendering"
    requirement: "KPI-06"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestProvenanceMarkers"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapMeasuredPosition"
        status: pass
      - kind: e2e
        ref: "internal/tui/recap_test.go#TestGoldenRecapMeasured"
        status: pass
    human_judgment: false
  - id: D4
    description: "The render path reads no clock: two renders of an unchanged warmed model are byte-identical, a label tick at the measured instant writes nothing, and a tick crossing the validity boundary moves only the age clauses"
    requirement: "KPI-06"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapRenderIsClockFree"
        status: pass
      - kind: unit
        ref: "internal/tui/recap.go — no time.Now or time.Since, gated by grep"
        status: pass
    human_judgment: false
  - id: D5
    description: "D-13's boundary held behaviourally: the recap --json envelope and the text mirror are byte-identical with a warmed measured state across a dirty working tree and a moved HEAD"
    requirement: "KPI-06"
    verification:
      - kind: e2e
        ref: "test/cli_contract_test.go#TestRecapJSONDivergence"
        status: pass
    human_judgment: false
  - id: D6
    description: "The Measured section's legibility at the narrow tier — whether the wrapped figure, its marker and its omissions clause read well in a 45-cell pane — is a product call the plan routes to the phase's UAT rather than freezing by assertion (A-05-12)"
    verification: []
    human_judgment: true
    rationale: "The frozen bytes prove the section is present, marked and wrapped rather than truncated; they cannot say whether the result is readable by a person in a herdr pane. 05-VALIDATION.md lists this call on its manual-only table, which is where it belongs."

duration: 28min
completed: 2026-09-15
status: complete
---

# Phase 5 Plan 05: Measured Section, Provenance and the Commit-Keyed Cache Summary

**The Measured section renders the code figure and the git state as counted values, each marked `counted` on its own line and dated from the label tick, with the code figure cached against the commit so an edit dispatches no walk**

## Performance

- **Duration:** 28min (measured from the plan's base commit to the summary)
- **Started:** 2026-09-15T12:44:13Z
- **Completed:** 2026-09-15T13:15:00Z
- **Tasks:** 3
- **Files modified:** 14

## Accomplishments

- The lines-of-code figure is cached against the commit. `LOCResult.Commit` is the cache key and the check is a string comparison, which is correct because 05-04 made the result a pure function of the commit: an uncommitted edit to a tracked file dispatches nothing, and a commit change dispatches exactly one walk.
- One `measuredCurrent` epoch guard serves both measured figures. The second figure arrives as a second message (`measuredLocMsg`, carrying its own commit field) rather than as a second guard, so the epoch rule is stated once on the model.
- The Measured section's rows join the existing recap grammar as ordinary `recapRow` values: the heading (present with or without a measurement, A-05-11), the code figure with its D-15 split and its omissions clause, then the git state with its D-11 counts. The order is fixed and asserted (A-05-10).
- `measuredMarker` — the word `counted` — leads each measured line, and `TestProvenanceMarkers` asserts it is present on every measured row and absent from every derived one, under the monochrome profile as well as the coloured one, so the distinction does not depend on colour reaching a narrow pane.
- Every age is a stored string composed in `refreshMeasuredAges` and read by the renderer, so `View` stays a pure function: two renders of an unchanged warmed model are byte-identical, and a label tick that moves no age writes nothing.
- D-13's boundary is now tested behaviourally: the `recap --json` envelope and the text mirror stay byte-identical with a warmed measured state across a dirty working tree and across a real commit.

## Task Commits

Each task was committed atomically:

1. **Task 1: The measured cache and its second figure** - `2286e89` (feat)
2. **Task 2: The Measured section — three numbers, two provenances, every age** - `2ef9842` (feat)
3. **Task 3: Freeze the shape — goldens, clock-freedom, and the D-13 boundary** - `4085925` (test)

Two deviations were committed between the tasks and are documented below:

- `0b2fe20` (fix) — carry the refresh rename into the recap key
- `554625e` (docs) — correct the measured package doc's stale I/O claim

**Plan metadata:** (this commit) (docs: complete plan)

## Files Created/Modified

- `internal/tui/measuredstate.go` - the second figure on the state, `measuredLocMsg` with its generation and commit fields, the generalized `startMeasuredRefresh`, and the eager-versus-lazy resolution recorded at the dispatch helper
- `internal/tui/model.go` - the `measuredLocMsg` branch, the commit-change dispatch, and the recap-entry site
- `internal/tui/recap.go` - `recapMeasuredPosition` built from the measured state, `measuredLocRow`, `measuredGitRow`, `measuredAge` and `recapLocShortfall`, `measuredMarker` and `measuredStaleAfter`
- `internal/tui/live.go` - `refreshMeasuredAges` as the single writer of the section's row pair, called from `refreshLabels`
- `internal/tui/measuredstate_test.go` - the planted fixtures and `TestMeasuredLocDispatch`
- `internal/tui/recap_test.go` - `measuredFixtureModel`, `TestGoldenRecapMeasured`, `TestRecapRenderIsClockFree`, and the measured-position subtests switched onto the warmed fixture
- `internal/tui/testdata/golden-recap-measured-80x24.golden`, `-45x24.golden` - the section's frozen shape at two tiers
- `internal/tui/testdata/golden-recap-root-80x24.golden`, `-stale-`, `-updating-`, `-kpi-clear-` - regenerated as the shared harness was un-warmed (see Deviations)
- `internal/measured/model.go` - the doc comment corrected (see Deviations)
- `test/cli_contract_test.go` - the D-13 arm added to `TestRecapJSONDivergence`

## Decisions Made

- **The cache is the commit.** The plan asked for a commit-keyed cache; the implementation makes the key `LOCResult.Commit` and the check a string comparison, with the correctness argument written at the helper. No secondary watermark, no dirty-tree flag: 05-04's purity is what makes the comparison sufficient.
- **One guard, not two.** `measuredCurrent` is shared by both message branches. The alternative — a guard per figure — is the drift the plan's own acceptance criterion forbids, and the grep gate pins the count at one.
- **Eager-versus-lazy resolved as recap entry and commit change.** Recorded in the dispatch helper's doc comment: startup is excluded because a figure nobody can see costs the user CPU without their asking.
- **The provenance marker is a word.** `counted` was chosen over a glyph or a colour because the monochrome golden path has to distinguish the two kinds of figure and the narrow-pane case must not depend on an escape sequence.
- **The code figure's age does not expire; the git state's does.** Stated per call at `measuredAge` so the reason travels with the line. The figure is a pure function of the commit it names, so `stale` on it would raise an alarm `r` cannot clear — an old figure is still the right answer for the commit it names.
- **"A tick crossing a validity boundary changes the marker and nothing else" is asserted at row resolution, not at frame resolution.** The criterion cannot be literally true while both rows carry a relative age: at a `fixedNow+3m` tick the git row goes `stale`, but the code figure's age necessarily advances too. `TestRecapRenderIsClockFree` therefore asserts the same row count, every row's pre-age-clause prefix byte-identical, exactly two rows moved, the git row's clause exactly the staleness literal, and the code row's still an age — with the reason written at the assertion. The alternative reading of D-17 (render the LOC clause as the commit instant rather than an age) would satisfy the criterion literally but requires editing `recap.go`, which is not in Task 3's file list, and A-05-12 routes exact rendering to the phase's UAT rather than to this plan.
- **The shared harness is un-warmed deliberately.** `renderRecapModelProfile` returns the cold model and `measuredFixtureModel` is the same fixture with `withMeasuredLoc(withMeasuredGit(...))` applied. Warming the shared harness would have made `golden-recap-measured-80x24.golden` byte-identical to `golden-recap-root-80x24.golden`, which is exactly the diff the pair of goldens exists to make readable. This is sound because `recapMeasuredPosition()` is called only at the root body (`internal/tui/recap.go`), so the plan-page and phase-page goldens cannot see warm or cold.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] The shared harness planted measured state into every recap frame**
- **Found during:** Task 3 (Freeze the shape)
- **Issue:** `renderRecapModelProfile` ended with `withMeasuredLoc(withMeasuredGit(m))`, so every model the harness produced — including the one `TestGoldenRecapRoot` freezes — carried the planted figures. The two measured goldens would then have been byte-identical to the root golden, and the whole point of freezing the pair (the diff being what a measurement adds) would have been lost. `TestRecapFixtureFacts`' provenance subtest was also comparing two frames whose only difference was a planted figure, which proves nothing about the parse.
- **Fix:** `renderRecapModelProfile` now returns the cold model; `measuredFixtureModel` is the same fixture with the measured state attached at one place. The un-warming is safe because `recapMeasuredPosition()` is reached only from the root body, so the phase-page and plan-page goldens are unaffected.
- **Files modified:** `internal/tui/recap_test.go`
- **Verification:** the four affected goldens were regenerated and every diff reviewed — each is exactly the removal of the two measured rows plus body padding, with no other byte moved.
- **Committed in:** `4085925` (Task 3 commit; the harness edit itself was carried in the working tree from the predecessor session and first committed here)

**2. [Rule 3 - Blocking] Four goldens beyond the plan's list move with the un-warming; two subtests had to change fixture**
- **Found during:** Task 3 (Freeze the shape)
- **Issue:** the plan's `files_modified` names only `golden-recap-root-80x24.golden` and the two new measured goldens. Un-warming the harness also moves `golden-recap-stale-80x24.golden`, `golden-recap-updating-80x24.golden` and `golden-recap-kpi-clear-80x24.golden` (all rendered through the same harness), and makes `TestRecapMeasuredPosition`'s second, third and fourth subtests render an empty section because they asked the cold fixture for a warmed frame.
- **Fix:** the three further goldens were regenerated in the same commit and reviewed; the three subtests were switched to `measuredFixtureModel(t, render.Profile{})`. The fourth subtest ("the populated section fits every pane") was switched too — left on the cold fixture its name would have been false.
- **Files modified:** `internal/tui/recap_test.go`, the four regenerated goldens
- **Verification:** the frozen digest map (`golden-recap-empty-80x24.golden`, `golden-recap-plan-80x24.golden` and the eight log-view frames) is unchanged and still asserts its pre-plan digests; `go test ./internal/tui/ -run TestGolden` is green.
- **Committed in:** `4085925` (Task 3 commit)

**3. [Rule 2 - Missing critical functionality] `test/cli_contract_test.go` and `internal/measured/model.go` are outside the plan's declared file list**
- **Found during:** Tasks 1–3
- **Issue:** the plan's frontmatter `files_modified` lists neither `test/cli_contract_test.go` nor `internal/measured/model.go`, but Task 3's action explicitly requires extending the `recap --json` coverage, and its `read_first` names that file. The package doc correction in `internal/measured/model.go` documents the I/O the 05-04 walk actually performs.
- **Fix:** both were made and committed. The D-13 arm is the assertion that would catch a future change quietly threading a measured value into the derived model (T-05-28).
- **Files modified:** `test/cli_contract_test.go`, `internal/measured/model.go`
- **Verification:** `TestRecapJSONDivergence` passes with the new arm; the full suite is green.
- **Committed in:** `554625e` (docs, Task 1's session) and `4085925` (Task 3 commit)

### Reported, not fixed (Rule 4 — outside this task's file list)

**The git row is unreachable at 45x24.** The report at 45 cells wraps past the body band, and the measured rows are not selectable, so no key the root level honours scrolls them into view. Verified by driving the cursor to the last row and pressing page-down: the viewport offset stays at 0 and the git row never enters the frame. `TestGoldenRecapMeasured` freezes the 45x24 frame as it actually renders rather than scrolling it into a shape a reader cannot reach; the frozen head shows the heading, the marker, the three D-15 figures and the omissions clause whole, wrapped rather than truncated. Changing this is a layout decision (an independently scrollable root body) that Task 3's file list does not carry — recorded here for the phase's UAT.

---

**Total deviations:** 3 auto-fixed (1 bug, 1 blocking, 1 missing critical), plus one reported finding
**Impact on plan:** All three auto-fixes were necessary for the plan's own gates to mean anything: without the un-warming the two measured goldens would have been duplicates of the root golden, and without the fixture switch the measured-position test would have asserted an empty section. No scope creep — every file touched is either in the plan's list or named by the plan's own task text.

## Issues Encountered

- **Frame-level substrings are the wrong instrument for a soft-wrapping report.** The omissions clause (`left out: 1 excluded, 1 unresolved`) is longer than both frozen panes are wide, so a `strings.Contains` on the frame tests where the wrap happened to fall rather than whether the clause survived. The assertions were moved onto the rows, which are unwrapped. The same trap is already documented in `TestRecapMeasuredPosition`'s third subtest.
- **The plan's Task 3 was executed across two sessions.** The predecessor session stopped on a context budget limit after implementing the harness change and the D-13 arm but before the new tests and the goldens existed. Both were finished here; the working tree was verified before anything was staged, and Tasks 1 and 2 were not redone.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- KPI-02 is complete and closed: the figure is computed from git-tracked files only (05-04), through the exclusion chain (05-03), cached by HEAD (this plan) and computed off the UI thread (this plan).
- KPI-06 stays open for 05-06, which claims it too — the provenance and staleness vocabulary this plan established is what 05-06 reuses rather than reinvents.
- Phase 5 UAT should exercise two calls this plan deliberately left to it: whether the Measured section reads well at 45 cells (A-05-12), and whether the git row's unreachability at that tier is acceptable or wants an independently scrollable root body.

---

*Phase: 05-measured-kpis-hardening*
*Completed: 2026-09-15*

## Self-Check: PASSED

- All three deliverables exist on disk: the two measured goldens and this summary.
- All six commits are reachable: 2286e89, 0b2fe20, 554625e, 2ef9842, 4085925, 1a6ad79.
- `go build ./...`, `go vet ./...`, `go test ./... -count=1` and `go test ./internal/tui/ -count=1 -race` are green.
