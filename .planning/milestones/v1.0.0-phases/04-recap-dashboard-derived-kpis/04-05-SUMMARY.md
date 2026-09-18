---
phase: 04-recap-dashboard-derived-kpis
plan: 05
subsystem: ui
tags: [tui, recap, kpi, divergence, annotation, coverage, attention, golden, go]

# Dependency graph
requires:
  - phase: 04-recap-dashboard-derived-kpis
    provides: "04-01's root report and parse seam, 04-03's derived divergences, coverage and flags, 04-04's keep-last-good refresh, 04-06's real fixture and golden harness"
provides:
  - "recapProgressLine / recapFigureAnnotations / recapDivergenceAnnotation: the root position's derived progress and the inline dim annotation, rendered only while a divergence exists"
  - "recapCoverageLine and recapAttentionLine: the coverage line and the three KPI-03 roll-ups in their fixed order, at the project and phase levels, every zero printed"
  - "recapPlanCoverage: the plan page's summary-coverage statement in the page's own grammar"
  - "recapMeasuredPosition: D-13's reserved measured-KPI slot, empty and unlabeled this phase"
  - "golden-recap-kpi-clear-80x24.golden and golden-recap-kpi-phase-45x24.golden, plus the digest table pinning the frames this plan must not move"
affects: [05-tools]

actuals:
  tokens: 13540
  tasks: 3
  commits: 4
plan_head_before: 1ea80ce741d18eff0dafa5eb4325c11ebefb5dc4

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Figures read from published model fields; the view formats and never divides (D-12) — recapProgressLine reads Totals, recapCoverageLine takes a gsd.Coverage"
    - "Annotation visibility is structural: the divergence list is filtered by subject and an empty result produces no text, never a closeness test"
    - "One grammar, two surfaces held by drift guards: the recap bodies are byte-compared against render.RecapAttentionLines / render.RecapCoverageLine from the same real parse (D-10)"
    - "The reserved position is asserted as an empty helper, not merely as absent from a golden (D-13, T-04-22)"
    - "Frames that must not move are pinned by a digest table measured against the pre-plan ledger commit, rather than re-frozen and trusted"

key-files:
  created:
    - internal/tui/testdata/golden-recap-kpi-clear-80x24.golden
    - internal/tui/testdata/golden-recap-kpi-phase-45x24.golden
  modified:
    - internal/tui/recap.go
    - internal/tui/recap_test.go
    - internal/tui/testdata/golden-recap-root-80x24.golden
    - internal/tui/testdata/golden-recap-phase-80x24.golden
    - internal/tui/testdata/golden-recap-stale-80x24.golden
    - internal/tui/testdata/golden-recap-updating-80x24.golden

key-decisions:
  - "The annotation renders inline, immediately behind the figure it contradicts, in the frame's dim register — dim because the derived pair leads and the declared pair is the diagnostic, inline because the disagreement belongs to the number, not to a separate report."
  - "The agreeing frame is 04-06's model seam — a real fixture parse with both divergence lists emptied — never a second fixture tree and never a hand-built model: the two frames differ in exactly the annotation's cells and nowhere else, asserted by a cell-level diff rather than left to the goldens."
  - "The phase's figures render as its own lines beneath its identity row (coverage first, then the attention pair) and above the wave listing, so a phase in trouble reads without counting the project total."
  - "The plan page states its coverage contribution in the page's own grammar (`coverage: 1/1 plan` / `0/1 plan`) and carries no percentage: the model publishes no per-plan percentage and the view divides nothing (D-12)."
  - "The reserved measured position is a helper returning nil rows with the Phase 5 comment as its only content: the grammar owns the position, the frame carries nothing (D-13)."
  - "Frames of other levels (empty state, log view, plan page at 80x24) are pinned by a digest table instead of being regenerated; only a frame whose level gained a line was allowed to move."

requirements-completed: [KPI-01, KPI-03]

coverage:
  - id: K1
    description: "The root position shows the derived progress figures with the inline dim annotation naming both pairs, and the annotation exists exactly while the sources differ — asserted in both directions (D-09, KPI-01, T-04-21)"
    requirement: KPI-01
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapKPIAnnotation (cell-level diff: every differing cell inside the annotation's extent)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGoldenRecapKPIClear (the agreeing frame carries no annotation text)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGoldenRecapRoot (the diverging frame carries it)"
        status: pass
    human_judgment: false
  - id: K2
    description: "The three attention roll-ups render in their fixed order at the project and phase levels, every figure prints at zero, and the problems line prints its zero statement (KPI-03, D-11, T-04-24)"
    requirement: KPI-03
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapKPIRules (adjacency, empty frame, ordering-by-position subtests)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapKPILevels (phase 2's non-zero figures, phase 1's zeros, both from the real parse)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPhaseBody"
        status: pass
    human_judgment: false
  - id: K3
    description: "The coverage line leads with the derived figure and carries the exact fraction at the project and phase levels, and the plan page states its summary-coverage contribution without a percentage (D-11, D-12)"
    requirement: KPI-01
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapKPIRules (drift guard: recapCoverageLine == render.RecapCoverageLine on the same parse)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPlanPage (present/summary/absent legs)"
        status: pass
    human_judgment: false
  - id: K4
    description: "A phase's own figures are visible where the project total reads zero, and the phase-level annotation names the ROADMAP as the declaring source while an agreeing phase renders none"
    requirement: KPI-03
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapKPILevels (model seam with Totals.Flags zeroed; `(ROADMAP: 2/2)` on phase 1, none on phase 2)"
        status: pass
    human_judgment: false
  - id: K5
    description: "Every KPI frame fits its pane exactly at 80x24, 45x24 and 30x10, carries no ESC byte under the monochrome profile, and wraps rather than truncating a figure (T-04-23, T-04-25)"
    requirement: KPI-03
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapKPIRules (fits sweep via assertKPIFrameFits)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGoldenRecapKPIPhase (the narrow-tier frame)"
        status: pass
    human_judgment: false
  - id: K6
    description: "The frames this plan moved are exactly the ones whose levels gained a line; the empty-state frame, every log-view frame and the plan page at 80x24 are byte-identical to their pre-plan state (digest table over the ledger commit)"
    requirement: KPI-01
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapKPIRules (digest subtest, 10 frames compared against the pre-plan ledger)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPlanPage (frozen-head non-presence of the new line)"
        status: pass
    human_judgment: false
  - id: K7
    description: "The spec-less resolutions this plan committed to: the dim register and inline placement of the annotation, the two-line phase-figure shape, the plan page's `coverage: n/1 plan` grammar, and the KPI-03 adjacency reading (the three figures count different units and are never deduplicated). Also the reserved position's emptiness as a product choice."
    verification: []
    human_judgment: true
    rationale: "The plan's <assumptions> block records these as flagged and unverified — no UI-SPEC exists for Phase 4, so the KPI-03 probes ran unclassified. Tests hold the chosen behavior exactly, but whether the choices are the right product ones (in particular the annotation's dim register and inline position, and the plan page's coverage wording) is the phase UAT's call, not a test's."

# Metrics
duration: 18min
completed: 2026-09-14
status: complete
---

# Phase 04 Plan 05: The KPI Lines Summary

**Every figure 04-03 derived, finally read: the position's progress line with dim inline divergence annotations exactly while the sources disagree, the coverage line at project and phase, the three attention roll-ups with every zero printed, and a reserved measured position that promises nothing.**

## Performance

- **Duration:** ~18 min
- **Started:** 2026-09-14T17:42:00Z (the plan-base metadata commit `1ea80ce`)
- **Completed:** 2026-09-14T18:01:00Z
- **Tasks:** 3
- **Files modified:** 8 (2 created, 6 modified) plus the WINDOWS ledger entry

## Accomplishments

- The root report's position section now reads as the mirror's grammar made interactive: `phases 0/2 · plans 0/2` with the inline dim annotation `(state: 0/0)` / `(ROADMAP: 1/1)` behind the figure it contradicts — and only while the sources actually differ.
- The annotation's visibility is structural and proven in both directions: `golden-recap-kpi-clear-80x24.golden` is the same frame with no annotation, rendered from 04-06's model seam (a real fixture parse with both divergence lists emptied), and `TestRecapKPIAnnotation` diffs the two frames cell by cell requiring every differing cell to fall inside the annotation's extent.
- The coverage line renders figure-leading (`coverage 0% (0/2 plans)`) at the project level, on each phase's body, and the plan page states its contribution as `coverage: 0/1 plan` / `1/1 plan` in the page's own grammar.
- KPI-03's three roll-ups render in their fixed order at the project and phase levels — `- verification: 1 gaps, 1 human checkpoints`, `- blocked UAT: 1` — with every zero printed, and the problems line prints its zero statement rather than disappearing.
- A phase's own figures are visible exactly when the project total is zero (asserted through the model seam) and a phase divergence names the ROADMAP as the declaring source — `(ROADMAP: 2/2)` on the diverging fixture phase, nothing on the agreeing one.
- The narrow tier holds: `golden-recap-kpi-phase-45x24.golden` freezes the phase figures readable at 45 cells, every KPI frame fits exactly at 80x24, 45x24 and 30x10, and no KPI frame carries an ESC byte under the monochrome profile.
- The isolation is asserted rather than assumed: a 10-frame digest table measured against the pre-plan ledger commit proves the empty-state frame, every log-view frame and the plan page at 80x24 byte-identical, while exactly the root, phase, stale and updating goldens moved — each move read as the added figures alone.
- D-13's reserved measured position exists in the report's grammar as an empty helper, asserted empty by test and absent from the frame.

## Task Commits

Each task was committed atomically:

1. **Task 1: The root report's KPI lines, the divergence annotation, and the reserved position** - `3b92cd7` (feat)
2. **Task 2: The same figures at the phase level and on the plan page** - `3498372` (feat)
3. **Task 3: The KPI rules under test, and the frames that hold them** - `98261a0` (test)
4. **Task 3 follow-up: assert the reserved measured position renders no text** - `c3297a8` (test)

**Plan metadata:** this commit (docs: complete plan)

## Files Created/Modified

- `internal/tui/recap.go` - `recapProgressLine`, `recapFigureAnnotations`, `recapDivergenceAnnotation`/`recapDivergenceSource`, `recapAnnotations`, `recapCoverageLine`, `recapAttentionLine`, `recapPlanCoverage`, `recapMeasuredPosition`; `recapRootRows`, `recapPhaseBody` and `recapSummaryBlock` extended
- `internal/tui/recap_test.go` - `TestRecapKPIAnnotation`, `TestRecapKPILevels`, `TestRecapKPIRules` (8 subtests), the `assertKPIFrameFits` helper, the 10-frame digest table, and the level-test updates in `TestRecapPhaseBody`, `TestRecapPlanPage`, `TestRecapWrapFollow`
- `internal/tui/testdata/golden-recap-kpi-clear-80x24.golden` - new: the agreeing frame, annotation-free, from the model seam
- `internal/tui/testdata/golden-recap-kpi-phase-45x24.golden` - new: the phase level at the narrow tier with coverage and attention figures readable
- `internal/tui/testdata/golden-recap-root-80x24.golden` - regenerated: the progress line gained the annotation, one line moved
- `internal/tui/testdata/golden-recap-phase-80x24.golden` - regenerated: three figure lines added, three filler rows gone
- `internal/tui/testdata/golden-recap-stale-80x24.golden`, `internal/tui/testdata/golden-recap-updating-80x24.golden` - regenerated: the same single progress-line move as the root
- `.planning/WINDOWS.md` - the reserved-position stub (id 31), the Task 1 regen deviation (id 33), the plan-golden no-op deviation (id 34); the duplicate stub 32 waived

## Decisions Made

- **The annotation is inline and dim.** It renders immediately behind the figure it contradicts, in the frame's existing dim register: the derived pair leads and stays authoritative, the declared pair is the diagnostic that explains the disagreement — matching D-09's precedence rather than presenting two peers.
- **The agreeing frame comes from the model seam.** A real fixture parse with `Model.Divergences` and each `Phase.Divergences` emptied is the only mechanism under which the two frames differ in exactly the annotation's cells; a second tree would differ in the figures too, and a hand-built model would break the goldens' provenance rule. The property is asserted by a cell-level diff, not left to the goldens' contents.
- **Phase figures are their own lines.** The phase body carries `coverage n% (s/p plans)` directly beneath its identity row, then the attention pair, then the wave listing — so a phase in trouble reads on its own level without the reader counting the project total.
- **The plan page carries no percentage.** It states `coverage: 1/1 plan` or `0/1 plan` — the two states the coverage figure counts — because the model publishes no per-plan percentage and the view divides nothing (D-12).
- **The reserved position is an empty helper.** `recapMeasuredPosition` returns nil rows with the Phase 5 comment as its only content; the test asserts the helper's emptiness and the frame's silence, so a future filler cannot arrive as a placeholder that reads like a measurement.
- **Unmoved frames are pinned by digests.** The empty-state, log-view and plan-page frames are compared against hashes taken at the pre-plan ledger commit, so byte-identity is enforced rather than re-blessed; and the plan golden's planned regeneration was proven a legitimate no-op, not absorbed silently.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking issue] The stale and updating goldens were regenerated in Task 1 rather than Task 3**

- **Found during:** Task 1's verify run
- **Issue:** Task 1's verify regex `'TestGoldenRecap|TestRecapKPI'` also matches `TestGoldenRecapStale` and `TestGoldenRecapUpdating`, whose root-level bodies gained Task 1's progress line. Leaving them stale would have made Task 1's own verify command red; the plan assigned their regeneration to Task 3.
- **Fix:** Both goldens were regenerated inside Task 1 after reading their single-line diffs (the same progress-line move as the root, nothing else); Task 3 re-asserts their stability with the digest table.
- **Files modified:** the two goldens
- **Commit:** `3b92cd7` (recorded as WINDOWS id 33)

**2. [Rule 3 - Blocking issue] The plan page's planned regeneration was a no-op**

- **Found during:** Task 2
- **Issue:** Task 2's action said to regenerate `golden-recap-plan-80x24.golden` because "both levels gained a line". The plan page's added coverage line sits inside the summary block, below the 80x24 band, so the frozen frame is byte-identical — regeneration would silently change nothing, hiding whether the line landed at all.
- **Fix:** The regeneration was confirmed as an empty diff, and the new line is asserted instead: `TestRecapPlanPage` requires the frozen head NOT to contain it while the live page does, and `TestRecapKPIRules`' digest table pins the frozen bytes.
- **Files modified:** `internal/tui/recap_test.go`
- **Commit:** `98261a0` (recorded as WINDOWS id 34)

No other deviations. No auto-fix rule was triggered on product code: no bug, no missing critical functionality and no architectural change was found in this plan's own changes. The plan's flagged assumptions were implemented as recorded (KPI-03 adjacency as independent counts, zero always printed, fixed order), with the adjacency rule restated to the units the model actually counts — a plan cannot carry a verification failure because `flags.go` attaches it to the phase.

## Issues Encountered

- **Row-restoration comparison failed on pane padding.** Frames pad every row to the pane width, so removing the annotation bytes left the row short by exactly those cells of padding. Fixed by right-trimming trailing spaces on both sides before comparing, with a comment that padding is layout, not content.
- **The dim-register subtest double-styled the annotation.** `recapDivergenceAnnotation` already returns dim-styled text; the test wrapped it once more. Fixed by wrapping the monochrome model's plain form exactly once and asserting the single span, including that the leading space lives inside it.
- **`Phase.Flags` is parse-time state, not a `RecomputeTotals` product.** The hand-built `phaseLevelFixture` in `TestRecapPhaseBody` carries zero `Phase.Flags`, so its phase figures are zeros — the non-zero phase figures are asserted in `TestRecapKPILevels` against 04-06's real fixture parse, which is where the facts actually live.
- No out-of-scope failures were hit: `go test ./... -count=1` ran green including the two known load-flaky tests (`test/follow_integration_test.go`, `internal/watch`), so nothing further was appended to `deferred-items.md`. `GOPROXY=off go build ./...` and `go vet ./...` exit 0; no module was added or bumped.

## Known Stubs

- **`recapMeasuredPosition` returns no rows by design** (`internal/tui/recap.go`, D-13/T-04-22, WINDOWS id 31): the reserved measured-KPI slot exists in the report's grammar with no label, no placeholder and no zero — Phase 5 fills it, and the report's shape will not move when it lands. This is intentional and tracked; it does not prevent this plan's goal, which is to reserve the position without promising anything.

## Threat Flags

None — this plan renders figures the model already derived. No new network endpoint, auth path, file-access pattern or trust-boundary surface is introduced; T-04-23's sanitization boundary is unchanged (no ESC byte in any KPI frame, asserted), and no package was installed (T-04-SC unaffected; `go.mod`/`go.sum` untouched).

## Next Phase Readiness

- KPI-01 and KPI-03 are complete end to end; with 04-04's live refresh the figures arrive current, and with this plan's frames every level's shape is frozen. Every Phase 4 plan is now executed.
- The three surfaces a reviewer may want to look at by eye — the dim inline annotation, the phase figure pair, and the plan page's coverage wording — are listed as K7 in the coverage block for UAT rather than auto-passed, because no UI-SPEC exists for this phase.
- Phase 5 fills `recapMeasuredPosition` without moving the report's shape; the digest table gives that work a byte-level baseline for everything it must not disturb.

---
*Phase: 04-recap-dashboard-derived-kpis*
*Completed: 2026-09-14*

## Self-Check: PASSED

- Both files this plan created exist on disk (`internal/tui/testdata/golden-recap-kpi-clear-80x24.golden`, `internal/tui/testdata/golden-recap-kpi-phase-45x24.golden`) plus this SUMMARY.
- All four commits exist in the repository history: `3b92cd7`, `3498372`, `98261a0`, `c3297a8` — FOUND.
- `actuals.commits: 4` is the ledger measurement taken at SUMMARY-write time — `git rev-list --count 1ea80ce741d18eff0dafa5eb4325c11ebefb5dc4..HEAD` over the four task commits, before the plan-metadata commit that carries this file. The count at any later HEAD is larger by that commit and by every plan committed after it.
