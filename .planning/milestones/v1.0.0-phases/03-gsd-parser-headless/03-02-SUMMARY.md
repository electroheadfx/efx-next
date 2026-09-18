---
phase: 03-gsd-parser-headless
plan: 03-02
subsystem: gsd-parser
tags: [go, parser, plan-scan, summary-decode, must-haves, ordering, yaml, read-only]

# Dependency graph
requires:
  - phase: 03-gsd-parser-headless
    plan: 03-01
    provides: "the tracer inventory (Model/Phase/Plan, the bounded scan.go walk, the frontmatter splitter and permissive decode, log.Sanitize at model entry, render.WriteRecapEnvelope)"
  - phase: 01-headless-foundation
    provides: "internal/log's bounded window and log.Sanitize — the single sanitize site every string this plan decodes passes through"
provides:
  - "internal/gsd/phase.go: the plan-scan.cjs predicates, canonical-stem pairing across both filename conventions, the superseded/blocked exclusions and the pre-exclusion completion gate"
  - "The full frontmatter decode: both must_haves shapes into one MustHaveItem union, five depends_on spellings, wave/autonomous present-when-absent as pointers, and the complete SUMMARY shape (status, coverage[].verification[], human_judgment, actuals, key-files, requirements-completed)"
  - "The recap envelope's plan and summary projection — 11 plan keys, the 4 mustHaves keys, 9 summary keys — with wave/autonomous/summary present-and-null and every empty list [] rather than null"
  - "sortPhases, the single []Phase sort call site, and the milestone-form compare branch of order.Compare"
  - "internal/gsd/testdata/nested-plans/: the nested-convention, decimal-neighbour and letter-suffix fixture set"
affects: [03-03, 03-04, 03-05]

# Actuals (#2632) — same estimateTokens scale as the plan's estimate (chars/4 over the realized diff).
actuals:
  tokens: 32866
  tasks: 3
  commits: 3
plan_head_before: 8ecb36f25a0f11469697ccf41cf18d624d1e1331

tech-stack:
  added: []
  patterns:
    - "Predicates are ports, not heuristics: every name match names the plan-scan.cjs rule it reproduces, and the phase-scoped match is the one authority for both root and plans/ entries"
    - "Permissive field-by-field decode: an unobserved shape yields a preserved Raw value or a low-severity vocabulary problem, never an error return and never a lost key"
    - "Per-file isolation: a malformed plan or summary keeps its identity and its pairing and gains exactly one high-severity malformed-frontmatter problem"
    - "Derivation lives once: plan status and phase completion are computed in phase.go and projected by internal/render, which derives nothing (D-01)"
    - "Empty collections are make()-built so every list marshals [] and every absent scalar marshals present-and-null"

key-files:
  created:
    - internal/gsd/phase.go
    - internal/gsd/phase_test.go
    - "internal/gsd/testdata/nested-plans/ (ROADMAP + 9 phase artifact files)"
    - "internal/gsd/testdata/current/phases/02-live-log-view/02-01-PLAN.md"
    - "internal/gsd/testdata/current/phases/02-live-log-view/02-01-SUMMARY.md"
  modified:
    - internal/gsd/model.go
    - internal/gsd/scan.go
    - internal/gsd/frontmatter_test.go
    - internal/gsd/order.go
    - internal/gsd/order_test.go
    - internal/gsd/gsd.go
    - internal/gsd/gsd_test.go
    - internal/gsd/roadmap.go
    - internal/render/recap.go
    - internal/render/recap_test.go
    - "internal/gsd/testdata/current/phases/01-headless-foundation/01-01-PLAN.md"

key-decisions:
  - "Completion is gated on the pre-exclusion plan count: a phase whose only plans are superseded is incomplete, not vacuously complete"
  - "ROADMAP-claimed status stays separate from artifact-derived status; a plan with no summary keeps Summary nil and lands in Unsummarized with no problem entry"
  - "wave and autonomous are pointers so an absent key is null in the envelope rather than a fabricated zero"
  - "The canonical ID (1, 2.1, 2A) is what the fixture pins; the source spelling (01, 02.1, 02A) is asserted beside it through Phase.Num — the plan's literal id sequence names the Num spellings, the 03-01 LOCK makes ID canonical"
  - "Compare keeps the ported zero for two spellings of one phase (02 == 2): the sort key is the canonical ID, which never carries padding, so no tie reaches the compare"
  - "sortPhases is the single []Phase sort call site (gsd.go), and it is stable so undistinguishable phases keep source order"
  - "Summary.StatusClass stays empty: classification is 03-03's job, not this plan's"

patterns-established:
  - "Pure-function predicates over entry names, with the caller owning which directory (root vs plans/) the name came from"
  - "One union type (MustHaveItem) for structurally different YAML shapes, distinguished only by which key names the caller reads"
  - "Fixture sets are shape pins: nested-plans carries 6 phases across 3 spellings so adjacency, not membership, is assertable"

requirements-completed: [RECAP-01, RECAP-04]

coverage:
  - id: D1
    description: "Plan and summary discovery through the ported plan-scan predicates: canonical-stem pairing across both filename conventions, superseded plans excluded from both counts, blocked summaries not countable, no plans means not complete"
    requirement: RECAP-04
    verification:
      - kind: unit
        ref: "internal/gsd/phase_test.go#TestPlanFilePredicates, TestPairingAcrossConventions, TestSupersededIsExcludedFromBothCounts, TestBlockedSummaryIsNotCountable, TestZeroPlansIsNotVacuouslyComplete, TestUnsummarizedAndOrphanAreStateNotDamage"
        status: pass
      - kind: unit
        ref: "internal/gsd/gsd_test.go#TestParseCurrentFixture (phase 2's committed pair recognised, PlanCount 1 / SummaryCount 1)"
        status: pass
      - kind: other
        ref: "go build ./... && go test ./internal/gsd/... ./internal/render/... -count=1 && go vet ./... => gate-ok"
        status: pass
    human_judgment: false
  - id: D2
    description: "The full V7/V8/V9 frontmatter decode — both must_haves shapes into one type, five depends_on spellings, the complete SUMMARY shape rather than its status alone — projected into the recap envelope with wave/autonomous/summary null-able and lists []-never-null"
    requirement: RECAP-01
    verification:
      - kind: unit
        ref: "internal/gsd/phase_test.go#TestPlanFrontmatterDecode, TestMustHavesBothShapes, TestSummaryFrontmatterDecode, TestMalformedPlanKeepsItsIdentity, TestMalformedSummaryKeepsItsPlace, TestDecodedStringsAreSanitized"
        status: pass
      - kind: unit
        ref: "internal/gsd/frontmatter_test.go#TestMustHaveItemUnion, TestNonMapMustHavesIsLowSeverity"
        status: pass
      - kind: unit
        ref: "internal/render/recap_test.go#TestRecapEnvelopeProjectsPlans"
        status: pass
      - kind: e2e
        ref: "go build -o /tmp/efx-recap ./cmd/efx-next && /tmp/efx-recap recap --json | python3  # plan-projection-ok 16 12"
        status: pass
    human_judgment: false
  - id: D3
    description: "Canonical ordering: the producer's exact compare branch order (incl. the milestone form), decimal neighbours around 02.1, the letter suffix between 02.2 and 03, and cross-convention pairing inside phase 01"
    requirement: RECAP-04
    verification:
      - kind: unit
        ref: "internal/gsd/order_test.go#TestCompareCorpusEdgeCases, TestSortPhasesCanonicalOrder"
        status: pass
      - kind: unit
        ref: "internal/gsd/gsd_test.go#TestNestedPlansFixtureOrder, TestNestedConventionPairing"
        status: pass
      - kind: e2e
        ref: "go build -o /tmp/efx-recap ./cmd/efx-next && /tmp/efx-recap recap --json | python3  # phase-ids-ordered-ok ['1','2','3','4','5']"
        status: pass
    human_judgment: false

duration: 18min
completed: 2026-09-14
status: complete
---

# Phase 3 Plan 2: Plan inventory — predicates, permissive decode and canonical ordering Summary

**Every phase directory's plans and summaries are discovered through the ported plan-scan predicates, paired by canonical stem across both filename conventions, decoded at the full V7/V8/V9 frontmatter shape into one envelope, and ordered so `02.1` sits between `02` and `02.2` and `02A` before `03`.**

## Performance

- **Duration:** 18 min (measured from the plan ledger's write to the last task commit)
- **Started:** 2026-09-14T12:24:08+02:00
- **Completed:** 2026-09-14T12:41:46+02:00
- **Tasks:** 3
- **Files modified:** 25 (14 created, 11 modified)

## Accomplishments

- `internal/gsd/phase.go` ports `plan-scan.cjs`'s plan and summary predicates — the three excluded derivative names (`-OUTLINE.md`, `.pre-bounce.md`, `-PLAN-REVIEW.md`) refused even when the delimited fallback would match them, the phase-scoped name match covering both root and `plans/` entries, and the loose summary match that can at worst mint an orphan, never a false completion.
- Pairing joins the two filename conventions by canonical stem alone, so a root-level plan pairs with a nested summary and vice versa — asserted on the nested fixture — while `superseded` plans leave both numerator and denominator and a `blocked` summary does not satisfy its plan (a `halted` one does).
- The completion gate counts plans before the exclusion filter: a phase whose only plan files are superseded reports incomplete rather than 0/0 complete.
- The frontmatter decode grew from the tracer's status read to the recorded shape: `must_haves` in both the string-list and map forms lands in one `MustHaveItem` union preserving every source string in `Raw`, `depends_on` decodes in all five observed spellings, and a summary is decoded at full V9 breadth — `status`, `coverage[].verification[].status`, `human_judgment`, the three `actuals` counters, `key-files` created/modified and `requirements-completed` — rather than sampled for its status.
- A malformed plan or summary keeps its identity and its pairing and gains exactly one high-severity `malformed-frontmatter` problem; the phase neither aborts nor silently drops the file.
- `recap --json` now carries the plan inventory: 16 plans across the repository's phases, each with the 11 plan keys, its `mustHaves` in four lists and its projected `summary` (12 of them paired), with `wave`/`autonomous`/`summary` present-and-null and every empty list `[]` rather than `null`.
- Ordering is published, not incidental: `sortPhases` is the single `[]Phase` sort call site, `Compare` follows the producer's branch order including the milestone form (`2-10 > 2-2`, `2-01 == 2-1`), and the real repository's phase ids come back as `['1','2','3','4','5']`.

## Task Commits

Each task was committed atomically:

1. **Task 1: Port the plan/summary predicates, pairing and completion rule** - `a802e7c` (feat)
2. **Task 2: Plan frontmatter decode, both `must_haves` shapes, per-file isolation, and the envelope projection** - `da64b1f` (feat)
3. **Task 3: Ordering integration, decimal neighbours, and the nested-convention fixture** - `b4f4109` (feat)

**Plan metadata:** (docs commit, after this SUMMARY)

_Measured from the plan ledger `$(git rev-parse --git-dir)/gsd-plan-head-before-03-02` = `8ecb36f25a0f11469697ccf41cf18d624d1e1331`: `git rev-list --count` = 3._

## Files Created/Modified

- `internal/gsd/phase.go` - The `plan-scan.cjs` port: exclusion names, the scoped name match, the summary matches, canonical stems, `entryBase`, pairing, the derived plan/phase statuses and the completion rule
- `internal/gsd/phase_test.go` - The predicate, pairing, exclusion, zero-plan, unpaired-state, frontmatter-decode, malformed-isolation and sanitize suites
- `internal/gsd/model.go` - `Plan` growth (wave/autonomous pointers, dependsOn, requirements, type, gapClosure, status, mustHaves, summary), `Summary` and its coverage/actuals/key-files family, `MustHaves`/`MustHaveItem`, `Totals` extension
- `internal/gsd/scan.go` - Per-phase discovery delegated to the ported predicates; the walk stops deciding what a plan is
- `internal/gsd/frontmatter_test.go` - `TestMustHaveItemUnion` (unknown key survives in `Raw`) and `TestNonMapMustHavesIsLowSeverity`
- `internal/gsd/order.go` - `milestoneTokenRe`, `stripTokenDecorations`, the shared `parseTail`/`compareTails`, the milestone branch of `Compare`; `SortPhases` removed (superseded by `sortPhases`)
- `internal/gsd/order_test.go` - `TestCompareCorpusEdgeCases` (the corpus traps) and the `sortPhases` call-site update
- `internal/gsd/gsd.go` - `sortPhases`: the single `[]Phase` sort call site, invoked once on the merged inventory in `parseTree`
- `internal/gsd/gsd_test.go` - `TestNestedPlansFixtureOrder` (adjacency of `02.1` and `02A`) and `TestNestedConventionPairing`
- `internal/gsd/roadmap.go` - The sort moved out of `mergeInventory` so ordering has exactly one owner
- `internal/gsd/testdata/current/phases/02-live-log-view/` - One paired plan/summary trimmed from this repository's real phase 2 (map-shaped `must_haves` in the plan, the full summary shape in the summary)
- `internal/gsd/testdata/current/phases/01-headless-foundation/01-01-PLAN.md` - Keeps the real string-shaped `artifacts` list
- `internal/gsd/testdata/nested-plans/` - Bullets-only ROADMAP plus six phase directories: `01` with one root plan + nested summary and one nested plan + root summary, `02`, `02.1`, `02.2`, `02A`, `03`
- `internal/render/recap.go` - The plan and summary projection: `recapPlans`, `recapMustHaveItems`, `recapSummary`, `recapSummaryVerifications` and the mirror types
- `internal/render/recap_test.go` - `TestRecapEnvelopeProjectsPlans`: the exact key sets, the null cases and the `[]`-never-`null` cases, decoded back from the emitted JSON

## Decisions Made

- **The completion gate runs on the pre-exclusion count.** `plan-scan.cjs` counts the phase's plan files first and only then drops superseded ones, so a phase whose every plan is superseded reports incomplete, not vacuously complete. `TestZeroPlansIsNotVacuouslyComplete` pins both readings.
- **`Blocked` summaries do not satisfy pairing but are not damage.** A blocked summary is dropped from countable pairing; a plan with no summary keeps `Summary` nil, lands in `Phase.Unsummarized`, and produces no problem entry — unpaired is state, not damage (`TestUnsummarizedAndOrphanAreStateNotDamage`).
- **`wave` and `autonomous` are pointers, not zero values**, so a plan that never wrote a wave publishes `wave: null` rather than a fabricated `0` — the envelope stays additive-honest and the absence is testable (`TestPlanFrontmatterDecode`).
- **Two `must_haves` shapes, one type, nothing lost.** A string item becomes `MustHaveItem{Raw: s, Path: s}`; a map item reads `path`/`provides` (artifacts) or `from`/`to`/`via` (key links), and an unknown key's value is folded into `Raw` as `key: value`. A `must_haves` that is present but not a map yields a zero `MustHaves` and one low-severity `vocabulary` problem — never a failed plan (T-03-08's mitigation).
- **The fixture pins the canonical ID and the source spelling.** The plan's acceptance text names the id sequence `01, 02, 02.1, 02.2, 02A, 03`; the 03-01 LOCK makes `Phase.ID` canonical (`1`, `2.1`, `2A`) with `Num` carrying the source spelling. `TestNestedPlansFixtureOrder` asserts both — the canonical sequence as identity and `01, 02, 02.1, 02.2, 02A, 03` as `Num` — so the plan's literal numbers are still proven without re-opening the LOCK.
- **`Compare("02", "2")` stays 0.** The plan's prose would read a raw-string tiebreak into the final branch, but the ported `comparePhaseNum` returns equality for two spellings of one phase and both the pre-existing and new table tests require it. The only sort key is the canonical ID, which never carries padding, so no tie ever reaches the compare; the raw-string compare survives where it is reachable — both-unparseable and the exactly-one-milestone fallback.
- **`sortPhases` is the single `[]Phase` sort call site**, called once in `parseTree` over the merged inventory. The previous `SortPhases(out)` inside `mergeInventory` was removed: a per-source sort would let one source's order leak into the published one, and the acceptance criterion names exactly one call site. Declaration order inside `Roadmap.PhaseIDs` is left alone — no test reads it and real ROADMAPs declare ascending.
- **`Summary.StatusClass` is deliberately empty.** Classification is 03-03's deliverable; filling it here would publish a field no rule owns (D-01's boundary).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] The single sort call site had to land in `gsd.go`, and the old call had to leave `roadmap.go`**

- **Found during:** Task 3 (ordering integration)
- **Issue:** The plan's `<files_modified>` list names `order.go` but neither `gsd.go` (which owns `parseTree`, the only place the merged inventory exists) nor `roadmap.go` (which still called `SortPhases(out)` inside `mergeInventory`). The acceptance criterion — `sortPhases` is the single `sort` call site over the inventory — cannot hold with the old call left in place, and the new call cannot exist outside `gsd.go`.
- **Fix:** `sortPhases` was added to `internal/gsd/gsd.go` and called once from `parseTree`; `SortPhases` was removed from `order.go` and its invocation from `mergeInventory` in `roadmap.go`, replaced by a comment naming the single owner. Two files outside the declared list, both required by the task's own acceptance criteria.
- **Files modified:** `internal/gsd/gsd.go`, `internal/gsd/roadmap.go`, `internal/gsd/order.go`, `internal/gsd/order_test.go`
- **Verification:** `TestSortPhasesCanonicalOrder`, `TestCompareCorpusEdgeCases` and the `phase-ids-ordered-ok` end-to-end gate all pass; `go vet ./...` clean.
- **Committed in:** `b4f4109`

**2. [Rule 1 - Bug] `undefined: SortPhases` after the move**

- **Found during:** Task 3, first test run after relocating the sort
- **Issue:** `order_test.go`'s `TestSortPhasesCanonicalOrder` still called the removed `SortPhases`.
- **Fix:** The test calls `sortPhases(phases)` — the same ordering contract, now asserted through the function that actually runs in production.
- **Files modified:** `internal/gsd/order_test.go`
- **Verification:** `go test ./internal/gsd/... -count=1` green before the task commit.
- **Committed in:** `b4f4109`

---

**Total deviations:** 2 auto-fixed (1 blocking, 1 bug)
**Impact on plan:** Both are the same mechanical consequence of the one-call-site criterion the plan itself set. No scope creep: no behaviour was added beyond the plan's acceptance criteria.

## Issues Encountered

- **Plan prose vs the 03-01 LOCK, twice, both resolved in favour of the LOCK and the ported reference:** the fixture's "id sequence" is asserted canonically with the literal spellings kept on `Num` (decision above), and the final raw-string tiebreak was not adopted because the ported `comparePhaseNum` and the existing tests both require `02 == 2`. Neither reading changes any published field.
- **The milestone form needed detecting before `ParsePhaseToken`.** A token like `2-1` prefix-matches `ParsePhaseToken` (Int=2), so `Compare` tests the milestone regex first; both forms then share `parseTail`/`compareTails`, so letter and decimal handling cannot drift between them.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- 03-03 gets the decode it needs: `Summary.StatusClass` is empty by design, the classification flags have their model fields ready, and no `internal/render` code derives a status (D-01 holds).
- 03-04 inherits an additive decode: an unobserved `must_haves` key is already preserved in `Raw` rather than rejected, which is the evidence an unknown-key report is built from.
- 03-05 can read the projected envelope without a second parser: the plan/summary projection is exercised end to end by `TestRecapEnvelopeProjectsPlans` and by the `plan-projection-ok 16 12` gate on the live repository.
- No blockers; `go.mod`/`go.sum` are unchanged by this plan (no dependency was added).

---
*Phase: 03-gsd-parser-headless*
*Completed: 2026-09-14*

## Self-Check: PASSED

- All created files present on disk (phase.go, phase_test.go, nested-plans fixtures, current-fixture phase 2 pair, this SUMMARY).
- All three task commits present in history: `a802e7c`, `da64b1f`, `b4f4109`.
