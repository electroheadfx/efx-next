---
phase: 04-recap-dashboard-derived-kpis
plan: 04-03
subsystem: gsd
tags: [go, recap, derived-kpis, coverage, divergences, declared-vs-derived, json-envelope, additive-growth, text-mirror, read-only]

# Dependency graph
requires:
  - phase: 03-gsd-parser-headless
    plan: 03-05
    provides: "the published gsd.Model (Phase.DeclaredPlans/DeclaredComplete, State.RawProgress, Totals) and the recap --json envelope whose key sets this plan grows additively"
  - phase: 04-recap-dashboard-derived-kpis
    plan: 04-01
    provides: "Totals.CompletePhases on the model with no envelope consumer — the item 04-01's deferred-items.md carried into this plan — plus the exported mirror grammar the text growth extends"
provides:
  - "internal/gsd/metrics.go: Coverage + coverageOf (the floor and the zero-plan boundary), Divergence + DivergenceCounts/DivergenceCompletion + the two source constants, DeclaredCounter/DeclaredProgress + parseDeclaredCounter/parseDeclaredProgress, declaredRatio, newDivergence, projectDivergences, phaseDivergences"
  - "internal/gsd/model.go: Totals.Coverage, Phase.Coverage, Model.Divergences, Phase.Divergences, State.DeclaredProgress, and RecomputeTotals' index loop settling coverage, both divergence lists and the complete-phase count in place"
  - "internal/gsd/gsd.go: parseDeclaredProgress's once-only call site in parseTree, between m.State and RecomputeTotals"
  - "internal/render/recap.go: jsonRecapCoverage/jsonRecapDivergence; the totals' completePhases and coverage keys, each phase's coverage and divergences keys, and the top-level divergences key"
  - "internal/render/recap_text.go: RecapCoverageLine and the blocked-UAT line inside RecapAttentionLines"
  - "test/cli_contract_test.go: TestRecapJSONDivergence — the end-to-end leg over a diverging fixture through the built binary"
affects: [04-05, 04-06]

# Actuals (#2632) — same estimateTokens scale as the plan's estimate (chars/4 over the realized diff).
actuals:
  tokens: 15137
  tasks: 3
  commits: 3
plan_head_before: 13446aa053becde8467c6ab4b822d12811f19cb8

tech-stack:
  added: []
  patterns:
    - "Derive once, publish whole: coverage and both divergence lists settle inside RecomputeTotals' single index walk (the loop became `for i := range m.Phases` precisely so per-phase fields can be written), and no presenter divides, compares or re-walks (D-12)"
    - "A declared value never displaces a derived one: the derived side of every divergence is the artifact-derived figure and the declared side is published beside it, never over it (D-09)"
    - "Zero-is-absence: DeclaredPlans <= 0 means the ROADMAP declared nothing, so the phase is unclassified — no divergence, no problem, and never a fabricated zero-versus-zero pair (the same spelling mergeInventory's fillIdentity uses)"
    - "Three-valued declared counters: absent is silent, present-but-unreadable (including overflow) is exactly one low-severity problem and no divergence, readable is compared — a declared counter is never defaulted to zero (T-04-10, T-04-11)"
    - "The parse that can raise a problem lives once, in parseTree; pure comparisons live in RecomputeTotals, which the torn path runs twice — AddProblem does not deduplicate, so placement is the count's guarantee"
    - "Additive surfaces: every new collection marshals as [] never null through explicit field-by-field projections, and the exact key inventories in internal/render are extended in the same change that publishes the key"
    - "The mirror grows by insertion only: the new lines are added, no pre-existing byte moves, and a mechanical test proves the old output is a subsequence of the new (T-04-13)"

key-files:
  created:
    - internal/gsd/metrics.go
    - internal/gsd/metrics_test.go
  modified:
    - internal/gsd/model.go
    - internal/gsd/gsd.go
    - internal/render/recap.go
    - internal/render/recap_test.go
    - internal/render/recap_text.go
    - internal/render/recap_text_test.go
    - test/cli_contract_test.go

key-decisions:
  - "The divergence rules never read Phase.Status: mergeInventory lets a display field sourced from the ROADMAP outrank the artifact-derived one (RESEARCH Pitfall 5), so Status is not a derivation of disk state — a rule built on it would report a disagreement between two declared values dressed as declared-versus-derived. The declared completion claim is counts-based: DeclaredComplete == DeclaredPlans"
  - "DeclaredPlans <= 0 is the zero-is-absence convention: the ROADMAP declared nothing, so the phase is unclassified — no divergence and no problem, never a comparison against zero"
  - "Divergence is one shape for both kinds: the completion claim publishes both sides as X/1 counts (derived 1/1 against declared 0/1 reads 'the artifacts say complete, the claim does not'), so no second struct and no presenter-side comparison enters the code"
  - "parseDeclaredProgress runs exactly once from parseTree, between m.State and RecomputeTotals — AddProblem does not deduplicate and the torn path runs RecomputeTotals twice, so a parse placed there would attach the same problem twice and the ladder would count it as two"
  - "The mirror grows by insertion only: the coverage line is third in Position, the blocked-UAT figure is its own line between verification and parse problems (T-04-13 forbids changing any existing line's bytes), and the mirror carries no divergence annotation — that is the dashboard's surface"
  - "The zero-plan coverage figure is published (100% over 0/0 plans), never divided — one settled value on Totals/Phase.Coverage that presenter, envelope and mirror all read (D-12)"

requirements-completed: [KPI-01]

coverage:
  - id: D1
    description: "Coverage is derived once inside internal/gsd and published as numbers at the project and the phase level, floored so it can never claim more coverage than the artifacts support (15 of 16 renders 93, never 94), with the zero-plan case settled by construction — 100 over (0/0 plans) with no division on any code path"
    requirement: KPI-01
    verification:
      - kind: unit
        ref: "internal/gsd/metrics_test.go#TestCoverageRule (the floor table, 15-of-16 → 93, the empty model's 100 over 0/0 plans, and RecomputeTotals settling the project and per-phase figures)"
        status: pass
      - kind: unit
        ref: "internal/render/recap_test.go#TestRecapEnvelopeProjectsFlags (the coverage objects on totals and on each phase)"
        status: pass
    human_judgment: false
  - id: D2
    description: "The project-level divergence compares STATE.md's declared counter ratios against the derived roll-up with the artifact-derived side always the published figure; an absent counter is silent, a present-but-unreadable or overflowing one yields exactly one low-severity problem and no divergence, and the parse runs exactly once per parse — the torn tree included"
    requirement: KPI-01
    verification:
      - kind: unit
        ref: "internal/gsd/metrics_test.go#TestProjectDivergences (agreement → empty non-nil list; both ratios disagreeing; the derived pair is the artifact-derived one)"
        status: pass
      - kind: unit
        ref: "internal/gsd/metrics_test.go#TestDeclaredCounter (absent silent; unparseable and overflowing → exactly one low problem each, no divergence; 'the parse runs once per parse, torn tree included')"
        status: pass
    human_judgment: false
  - id: D3
    description: "Per-phase divergences compare the ROADMAP's declared counts with the derived counts and its completion claim with the derived Complete fact, never with Phase.Status; a phase the ROADMAP declares nothing about publishes an empty list and no problem"
    requirement: KPI-01
    verification:
      - kind: unit
        ref: "internal/gsd/metrics_test.go#TestPhaseDivergences (agreement, counts, claimed-complete-with-no-summaries, undeclared, 'Phase.Status never enters the rule', and the Parse-level settlement subtest)"
        status: pass
      - kind: unit
        ref: "internal/render/recap_test.go#TestRecapEnvelopeProjectsFlags (a phase's list marshals as the model's one entry; a nil slice projects as [])"
        status: pass
    human_judgment: false
  - id: D4
    description: "The recap --json envelope grew additively — totals.completePhases (04-01's carried item), totals.coverage, each phase's coverage and divergences, and the top-level divergences — with the Phase-3 contract test passing unmodified, and the real binary's headless recap reporting the divergence with both pairs over a diverging fixture"
    requirement: KPI-01
    verification:
      - kind: e2e
        ref: "test/cli_contract_test.go#TestRecapJSONDivergence (the built binary over a diverging .planning/ fixture)"
        status: pass
      - kind: unit
        ref: "test/cli_contract_test.go#TestCLIContract (unmodified — the additive-growth proof) and internal/render/recap_test.go#TestRecapEnvelopeProjectsFlags (the extended exact key inventories)"
        status: pass
    human_judgment: false
  - id: D5
    description: "The text mirror grows without changing any pre-existing line's bytes: the coverage line lands third in Position, the blocked-UAT figure lands between the verification line and the parse-problems line, the problems line keeps its `none` at zero, and a project whose sources agree renders byte-identically to one whose sources diverge (no annotation in the mirror)"
    requirement: KPI-01
    verification:
      - kind: unit
        ref: "internal/render/recap_text_test.go#TestRecapTextGrowsByInsertionOnly (the frozen pre-task 18-line sequence survives with exactly two lines added), #TestRecapTextSectionsAndOrder, #TestRecapTextCoverageLine, #TestRecapTextBlockedUATLine"
        status: pass
    human_judgment: false
  - id: D6
    description: "KPI-01's flagged boundary and precision rules read as intended once a human sees them on screen: a zero-plan project shows `coverage 100% (0/0 plans)`, and a 15-of-16 project shows 93 with the exact fraction beside it"
    verification: []
    human_judgment: true
    rationale: "No UI-SPEC exists for Phase 4, so the plan's two probes are resolved to deterministic rules and pinned by tests but stand recorded as unverified until the phase's UAT ratifies them. Whether the published pair (percentage leading, fraction behind) reads right in a herdr pane is 04-05's surface and the phase UAT's call, not a bytes-provable claim."

# Metrics
duration: 14min
completed: 2026-09-14
status: complete
---

# Phase 4 Plan 3: Coverage, the divergence rules and the mirror's two new lines Summary

**Coverage is derived once in `internal/gsd` — floored, zero-plan-safe, settled in `RecomputeTotals`'s single walk — and every disagreement between a declared claim and an artifact-derived figure is published as data with both pairs: on the model, additively in `recap --json` (which also gains 04-01's carried `completePhases`), and in the text mirror as two inserted lines that move no pre-existing byte.**

## Performance

- **Duration:** ~14 min (plan start stamp 2026-09-14T16:10:36Z to the last task commit 16:24:51Z; the SUMMARY-write tail is not counted — the same band as the STATE.md metric row)
- **Started:** 2026-09-14T16:10:36Z
- **Completed:** 2026-09-14T16:24:51Z
- **Tasks:** 3
- **Files modified:** 9 (2 created, 7 modified)

## Accomplishments

- The metrics tier is one new pure file, `internal/gsd/metrics.go`: `Coverage`/`coverageOf` with the flagged boundary and precision rules, the `Divergence` value type and its two kinds, the three-valued declared-counter parse, and the two comparison rules (`projectDivergences`, `phaseDivergences`). Nothing in `internal/render` or `internal/tui` divides, ratios or compares — every figure reaches a surface as a published field (D-12).
- Coverage floors (15 of 16 renders 93, never 94) and the zero-plan answer is part of the derivation, not a guard: `coverageOf` publishes 100 over `(0/0 plans)` by construction, so division by zero is impossible on every path rather than defended at each call site.
- The declared-counter parse is three-valued and total: absent is silent, present-but-unreadable (including an overflow past the platform integer) yields exactly one low-severity vocabulary problem naming the counter and the file it came from, and a declared counter is never defaulted to zero — which is what stops the screen asserting a disagreement the artifacts do not contain (T-04-10, T-04-11).
- The parse's placement is the count's guarantee: `parseDeclaredProgress` is called exactly once, from `parseTree` in `gsd.go`, between `m.State` and `m.RecomputeTotals()` — `AddProblem` does not deduplicate and the torn path runs `RecomputeTotals` twice, so a parse sitting there would have attached the same problem twice. A dedicated subtest asserts the problem count is exactly one on a torn tree as well as a clean one.
- The project-level rule compares STATE.md's two counter ratios against the derived roll-up (`CompletePhases`/`Phases`, `Summaries`/`Plans`), the derived side always the artifact-derived figure (D-09); `newDivergence` is the single place "a divergence exists only while the sources differ" is implemented, so an agreeing pair is structurally absent from the slice rather than filtered later.
- The per-phase rule compares the ROADMAP's declared counts against the derived counts and its completion claim against the derived `Complete` fact — both encoded as X/1 counts so one `Divergence` shape carries both kinds. `Phase.Status` is deliberately never read (the merge lets the ROADMAP outrank artifact-derived display fields, RESEARCH Pitfall 5), proven by a subtest that varies `Status` across all three spellings and gets the identical counts-based entry every time. A phase with `DeclaredPlans <= 0` is unclassified: empty list, no problem, never a fabricated zero-versus-zero.
- The envelope grew additively: `totals.completePhases` (the field 04-01's `deferred-items.md` carried into this plan, so `recap --json` now has parity with the screen's `phases N/M`), `totals.coverage`, each phase's `coverage` and `divergences`, and a top-level `divergences` — every collection `[]` never `null`, every projection explicit. `TestCLIContract` passes unmodified: that is the additive-growth proof, not the intent. `TestRecapJSONDivergence` is the end-to-end leg: a diverging fixture through the built binary's headless recap, asserting the divergence's derived pair is the artifact-derived one.
- The mirror grew by insertion only. The coverage line (`  coverage 93% (15/16 plans)` shape: figure leading, fraction behind, D-11) is third in Position; the blocked-UAT figure (`  - blocked UAT: N`) is its own line between the verification line and the parse-problems line, all three KPI-03 figures printing at zero in their fixed order; `recapProblemsLine` keeps its `none` at zero. `TestRecapTextGrowsByInsertionOnly` proves the property mechanically: after removing the two added lines, the output must equal the frozen pre-04-03 18-line sequence byte for byte.
- The mirror carries no divergence annotation: a diverging model renders byte-identically to an agreeing one, asserted directly, with explicit absence checks for `"(state: "`/`"(ROADMAP"`. D-09's annotation is the dashboard's surface (04-05) — this plan only guarantees the data is there to annotate and never leaks into the headless bytes.
- Full suite green at plan end: `GOPROXY=off go build ./...` and `GOPROXY=off go vet ./...` exit 0; `go test ./internal/gsd/ ./internal/render/ ./internal/tui/ -count=1` green; `go test ./test/ -count=1` green (66s, no flakes this run). `go.mod`/`go.sum` untouched (T-04-SC).

## Task Commits

Each task was committed atomically:

1. **Task 1 (tracer): Coverage and the project-level progress divergence, end to end** - `71711c0` (feat, 7 files)
2. **Task 2: Per-phase divergences that never read Phase.Status** - `bbdaf73` (feat, 5 files)
3. **Task 3: The mirror grows the coverage line and the blocked-UAT figure** - `b8fa1d5` (feat, 2 files)

**Plan metadata:** the `docs(04-03)` commit that carries this file, immediately after it was written (STATE.md, ROADMAP.md, REQUIREMENTS.md, WINDOWS.md).

## Files Created/Modified

- `internal/gsd/metrics.go` (new, 282 lines) - the phase's metrics tier: `Coverage`, `coverageOf`, `Divergence` + `DivergenceCounts`/`DivergenceCompletion` + the two source constants, `DeclaredCounter`/`DeclaredProgress` + `parseDeclaredCounter`/`parseDeclaredProgress`, `declaredRatio`, `newDivergence`, `projectDivergences`, `phaseDivergences`
- `internal/gsd/metrics_test.go` (new, 504 lines) - `TestCoverageRule`, `TestProjectDivergences`, `TestPhaseDivergences` (including the status-independence and Parse-level settlement subtests), `TestDeclaredCounter` (including the torn-tree once-only subtest)
- `internal/gsd/model.go` - `Totals.Coverage`, `Phase.Coverage`, `Model.Divergences`, `Phase.Divergences`, `State.DeclaredProgress`, and `RecomputeTotals` rewritten as an index loop that settles them in place
- `internal/gsd/gsd.go` - `parseDeclaredProgress` called once in `parseTree`, its problems attached through `m.AddProblem`
- `internal/render/recap.go` - `jsonRecapCoverage`, `jsonRecapDivergence`, `recapCoverage`, `recapDivergences`; `jsonRecapTotals.CompletePhases`/`Coverage`; `jsonRecapPhase.Coverage`/`Divergences`; the envelope's `Divergences` key
- `internal/render/recap.go` / `recap_test.go` - the two exact key inventories extended (`coverage`, `divergences`, `completePhases`) in the same changes that published the keys
- `internal/render/recap_text.go` - `RecapCoverageLine`; `RecapPositionLines` gained it third; `RecapAttentionLines` gained the blocked-UAT line; both capacity hints grown (`+9`→`+13`, `+2`→`+3`)
- `internal/render/recap_text_test.go` - `TestRecapTextGrowsByInsertionOnly` (the frozen pre-task sequence), `TestRecapTextCoverageLine` (zero-plan, diverging, and the no-annotation byte-equality), `TestRecapTextBlockedUATLine`, and the two added lines in `TestRecapTextSectionsAndOrder`'s `want`
- `test/cli_contract_test.go` - `TestRecapJSONDivergence` and the diverging fixture helpers

## Decisions Made

- **The divergence rules never read `Phase.Status`.** `mergeInventory` runs the ROADMAP sources last and `fillDisplay` overwrites `Status` from the later source, so `Status` is a declared value wearing a display field's name — a comparison built on it would report a disagreement between two claims as if it were declared-versus-derived. The declared completion claim is therefore counts-based (`DeclaredComplete == DeclaredPlans`), and the Status-independence subtest pins the rule rather than leaving it a comment.
- **`DeclaredPlans <= 0` is the zero-is-absence convention**, reused from `mergeInventory`'s `fillIdentity`: the ROADMAP declared nothing about the phase, so there is no declared side, hence no divergence and no problem — never a comparison against a defaulted zero.
- **The completion divergence publishes both sides as X/1 counts.** A ratio-shaped `Divergence` carries a boolean cleanly when each side is "the one answer that exists": derived 1/1 against declared 0/1 reads "the artifacts say complete, the claim does not". One struct, both kinds, no presenter-side branching.
- **`parseDeclaredProgress` runs exactly once, from `parseTree`.** `RecomputeTotals` is called twice on the torn path and `AddProblem` does not deduplicate; a parse placed in the derivation tier would have attached the same vocabulary problem twice and the severity ladder would have counted it as two. The placement is the count's guarantee, asserted as "exactly one" rather than "non-zero".
- **The mirror's growth is insertion-only.** The coverage line goes third in Position; the blocked-UAT figure gets its own line between verification and parse problems, because extending the verification line in place would have changed its bytes and T-04-13 admits only additions. `TestRecapTextGrowsByInsertionOnly` enforces the property mechanically against a frozen pre-task sequence.
- **The mirror carries no annotation.** D-09's "annotate only while the sources differ" lands on the dashboard in 04-05; the mirror's guarantee is the weaker, provable one — a diverging model's output is byte-identical to an agreeing model's, so the data is published without leaking into headless bytes.
- **The zero-plan coverage figure is published, not divided.** `coverageOf` answers 100 over `(0/0 plans)` for zero plans by construction; the flagged boundary rule is therefore safe by shape on every path, and the exact fraction is always printed beside the percentage so a floored figure is never the only number a reader sees.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] The plan's own T-04-13 bar was unsatisfiable for `TestRecapTextSectionsAndOrder` as written**
- **Found during:** Task 3 (the mirror growth)
- **Issue:** Task 3 requires "every existing assertion in `recap_text_test.go` must pass unmodified" while also requiring two added lines, but `TestRecapTextSectionsAndOrder` compares the whole report byte for byte — adding the coverage line and the blocked-UAT line necessarily fails it. The two instructions could not both hold; the plan-internal contradiction is the blocking issue.
- **Fix:** the single whole-report expectation was extended by exactly the two added lines — every pre-existing line's bytes are unchanged, and no assertion was loosened. To keep the additive property provable rather than asserted, `TestRecapTextGrowsByInsertionOnly` was added: it holds the frozen pre-04-03 18-line sequence, requires each added line to appear exactly once in the new output, removes them, and requires the remainder to equal the frozen sequence byte for byte.
- **Files modified:** `internal/render/recap_text_test.go`
- **Verification:** `go test ./internal/render/ -count=1`, plus `go test ./internal/tui/ -count=1` (the recap root renders the same Position/Attention bodies, so the TUI suite re-proves the insertion).
- **Committed in:** `b8fa1d5`
- **Recorded:** `.planning/WINDOWS.md` entry id 27 (deviation, phase 04).

*Note, not a deviation:* Task 3's declared file `internal/render/recap_test.go` needed no Task-3 edit — Tasks 1 and 2 extended its two exact key inventories in the same changes that published the keys, which Task 1's acceptance criteria explicitly required ("the phase and totals objects each gain `coverage` — so `go test ./internal/render/ -count=1` is green at this task's end rather than at Task 2's"). Task 3's verify passed against the file unmodified.

---

**Total deviations:** 1 auto-fixed (1 blocking).
**Impact on plan:** No scope creep. The deviation is the plan's own bar versus its own instruction; the resolution keeps the bar's substance (no pre-existing byte moves) and adds a mechanical proof rather than weakening the check. The additive property is now guarded by a test that would fail on any future non-additive edit to the mirror.

## Issues Encountered

- None in scope. The two pre-existing load-flaky tests (`test/follow_integration_test.go`'s `TestFollowWatcherDeathIsLoud`, `internal/watch`'s `TestWatchDirReCoversRemovedNamespaceDirectory`) were left untouched and did not flake in this plan's runs; they remain recorded in the phase's `deferred-items.md` (scope boundary).
- The live repository's `STATE.md` counters (`total_phases: 5`, `completed_phases: 3`, `total_plans: 22`, `completed_plans: 17`) parse as integers, so the new declared-counter rule adds no problem on the real tree.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- 04-05 reads `Model.Divergences` / `Phase.Divergences` (and `Totals.Coverage` / `Phase.Coverage`) to render D-09's inline annotation on the dashboard — the annotation is deliberately absent from the mirror, proven byte-identical, so the dashboard is where it lands.
- The envelope now publishes `totals.completePhases`, so the screen's `phases N/M` figure and the wire agree; 04-05 can render either without recounting.
- 04-06 can hammer the diverging model for its fixture and byte goldens; the mirror's new lines already have unit coverage, and the frozen-sequence test gives the goldens a mechanical baseline.
- The full suite is green: `GOPROXY=off go build ./...` and `GOPROXY=off go vet ./...` exit 0; `go test ./internal/gsd/ ./internal/render/ ./internal/tui/ -count=1` green; `go test ./test/ -count=1` green (66s).
- One human look is owed and routed through the coverage block (D6): the two flagged KPI-01 rules as read on screen, pending the phase's UAT.

## Self-Check

- Created files verified on disk: `internal/gsd/metrics.go`, `internal/gsd/metrics_test.go` — FOUND.
- Task commits verified in `git log`: `71711c0`, `bbdaf73`, `b8fa1d5` — FOUND.
- `actuals.commits: 3` is the ledger measurement taken at SUMMARY-write time — `git rev-list --count 13446aa053becde8467c6ab4b822d12811f19cb8..HEAD` over the three task commits, before the plan-metadata commit that carries this file.

## Self-Check: PASSED

---
*Phase: 04-recap-dashboard-derived-kpis*
*Completed: 2026-09-14*
