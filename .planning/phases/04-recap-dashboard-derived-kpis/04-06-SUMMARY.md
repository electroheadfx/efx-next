---
phase: 04-recap-dashboard-derived-kpis
plan: 06
subsystem: test infrastructure — the real `.planning/` fixture tree and the recap golden harness
tags: [fixture, golden, recap, testing, tracer]
requires:
  - 04-01 — the recap root renderer the frozen frames are drawn by
  - 04-03 — the per-phase divergence lists and the coverage/attention figures the fixture's facts are asserted against
provides:
  - a real, copyable `.planning/` fixture with a diverging phase, an agreeing phase, and one phase carrying all three attention facts
  - the harness helpers `recapFixtureRoot`, `recapFixtureModel`, `recapOutsideRoot`, `renderRecapFrame`
  - byte-stable goldens for the populated root frame and the outside-a-project frame at 80x24
affects:
  - 04-02, 04-04, 04-05 — every later recap golden in this phase is rendered through this harness
tech-stack:
  added: []
  patterns:
    - fixture copied with `os.CopyFS` into a `t.TempDir()` fixed-name subdirectory before parse, so no test ever writes the repository's own tree and the breadcrumb stays stable
    - a parse-guard helper that fails the test if the fixture raises any `gsd.Problem`, making the fixture the thing that changes
    - a provenance subtest that re-parses independently and byte-compares against the frozen golden, proving the frozen frame traces back to a real parse
key-files:
  created:
    - internal/tui/testdata/planning-fixture/ROADMAP.md
    - internal/tui/testdata/planning-fixture/STATE.md
    - internal/tui/testdata/planning-fixture/phases/01-fixture-diverging/01-01-PLAN.md
    - internal/tui/testdata/planning-fixture/phases/02-fixture-phase/02-01-PLAN.md
    - internal/tui/testdata/planning-fixture/phases/02-fixture-phase/02-VERIFICATION.md
    - internal/tui/testdata/planning-fixture/phases/02-fixture-phase/02-UAT.md
    - internal/tui/testdata/golden-recap-root-80x24.golden
    - internal/tui/testdata/golden-recap-empty-80x24.golden
  modified:
    - internal/tui/recap_test.go
decisions:
  - "Phase 2's Progress row declares 0/1, not the plan's literal 1/0: `phaseDivergences` returns early when `DeclaredPlans <= 0`, so 1/0 would leave the phase unclassified rather than agreeing."
  - "The fixture and the outside-a-project root both live in a fixed-name `efx-next` subdirectory of `t.TempDir()`, because `recapBreadcrumb()` renders `filepath.Base(Project.Root)`."
  - "`TestGoldenRecapRoot` asserts headings, phase names, the breadcrumb and the parse-problem count but no figures, so Task 2 could extend the fixture without touching this test."
metrics:
  duration: ~8min
  completed: 2026-09-14
actuals:
  tokens: 5912
  tasks: 3
  commits: 3
plan_head_before: 822be2a1f2eed189c72d86d154f089704583cb69
requirements-completed: [RECAP-02, RECAP-05]
coverage:
  - id: T1
    description: "A real `.planning/` fixture tree is copied to a temp root, parsed by the real `gsd.Parse`, and frozen as one root frame"
    status: verified
    evidence: "TestRecapFixtureParses + TestGoldenRecapRoot; internal/tui/testdata/golden-recap-root-80x24.golden"
  - id: T2
    description: "The fixture grows the agreeing phase and the three attention facts on one entity; the root golden is re-frozen deliberately"
    status: verified
    evidence: "TestGoldenRecapRoot re-run without -update to observe the stale mismatch, then with -update, diff read (5 lines), then re-run without -update"
  - id: T3
    description: "The outside-a-project frame is frozen over an empty root and the fixture's facts are asserted against the model's divergence and flag values"
    status: verified
    evidence: "TestGoldenRecapEmpty + TestRecapFixtureFacts; internal/tui/testdata/golden-recap-empty-80x24.golden"
status: complete
---

# Phase 4 Plan 6: The test substrate Summary

A real `.planning/` fixture — one diverging phase, one agreeing phase, one phase carrying all three attention facts — copied, parsed by the real `gsd.Parse`, and frozen as byte-stable root and outside-a-project recap frames.

## Performance

- **Duration:** ~8 min
- **Tasks:** 3/3 complete
- **Commits:** 3 (measured `git rev-list --count 822be2a..HEAD`)
- **Diff:** 9 files changed, 593 insertions, 0 deletions

## Accomplishments

- Built `internal/tui/testdata/planning-fixture/`, the smallest real GSD tree that carries every case this phase's rules decide on: a phase whose ROADMAP-declared counts (2/2) disagree with its artifacts (1 plan, 0 summaries), a phase whose declared counts agree with its artifacts, and one phase carrying a failed verification, a non-autonomous plan and a blocked UAT item simultaneously.
- Added the harness every later recap golden in this phase renders through: `recapFixtureRoot` (copies the fixture into a temp `.planning/` via `os.CopyFS`), `recapFixtureModel` (parses it for real and fails the test if the fixture raises any `gsd.Problem`), `recapOutsideRoot`, and `renderRecapFrame`.
- Froze two frames at 80x24 — the populated root (`golden-recap-root-80x24.golden`) and the outside-a-project empty state (`golden-recap-empty-80x24.golden`) — and asserted both fit their pane at 80x24, 45x24 and 30x10 under the monochrome profile.
- Asserted the fixture's facts against the real model: phase 2's `HumanCheckpoints`, `VerificationFailures` and `BlockedUAT` each read 1 and `UnknownValues` reads 0; the project roll-up equals the phase-wise sum; phase 1's divergence names `.planning/ROADMAP.md` with subject `"1"`; phase 2 publishes no divergence; the project-level divergences name `.planning/STATE.md` for both `phases` and `plans`; `Totals.Problems` is 0.
- Proved provenance: a subtest re-parses the fixture independently and byte-compares its frame against the frozen golden, so the golden cannot drift from a real parse.

## Task Commits

| Task | Name | Commit |
| ---- | ---- | ------ |
| 1 | Freeze the root recap frame over a real fixture tree | `ec4f708` |
| 2 | Add the fixture's agreeing phase and re-freeze the root frame | `edcbb06` |
| 3 | Freeze the outside-a-project frame and assert the fixture's facts | `449ac32` |

## Files Created/Modified

- `internal/tui/testdata/planning-fixture/ROADMAP.md` — two phase bullets, two detail headings, and the `## Progress` rows (`2/2` diverging, `0/1` agreeing)
- `internal/tui/testdata/planning-fixture/STATE.md` — declared progress counters that disagree with the roll-up
- `internal/tui/testdata/planning-fixture/phases/01-fixture-diverging/01-01-PLAN.md` — the diverging phase's single artifact
- `internal/tui/testdata/planning-fixture/phases/02-fixture-phase/02-01-PLAN.md` — `autonomous: false`, the non-autonomous plan behind the human-checkpoint figure
- `internal/tui/testdata/planning-fixture/phases/02-fixture-phase/02-VERIFICATION.md` — `status: gaps_found`, the failed verification
- `internal/tui/testdata/planning-fixture/phases/02-fixture-phase/02-UAT.md` — `status: partial` with a blocked result head
- `internal/tui/testdata/golden-recap-root-80x24.golden` — the populated root frame
- `internal/tui/testdata/golden-recap-empty-80x24.golden` — the outside-a-project frame
- `internal/tui/recap_test.go` — the harness helpers and the three tests (329 lines added)

## Decisions Made

1. **Phase 2's Progress row declares `0/1`, not `1/0`.** `phaseDivergences` returns `[]` early when `DeclaredPlans <= 0`, so the plan's literal `1/0` would have left phase 2 *unclassified* — the rule never runs — rather than *agreeing*. Task 2's own action text ("declared complete 0"), must_haves truth 3 and T-04-26 all require a genuinely agreeing phase, so the row was written to make the rule actually run and find agreement.
2. **Temp roots use a fixed-name `efx-next` subdirectory.** `recapBreadcrumb()` renders `filepath.Base(Project.Root)`, so a bare `t.TempDir()` would embed a random name in the golden.
3. **`TestGoldenRecapRoot` asserts no figures.** Task 2 extended the fixture without touching `recap_test.go`; keeping the frozen test figure-free meant the golden was the only thing that moved.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Phase 2's declared Progress row written `0/1` instead of the plan's literal `1/0`**

- **Found during:** Task 1 (fixture authoring), carried into Task 2's acceptance criteria
- **Issue:** Task 1's action and the plan's `<assumptions>` state phase 2's Progress row declares `1/0`, but `phaseDivergences` early-returns `[]` when `DeclaredPlans <= 0`. With `1/0` the agreement rule never runs, so phase 2 would be *unclassified*, not *agreeing* — contradicting Task 2's action text ("declared complete 0"), every Task 2 acceptance criterion, must_haves truth 3, and threat T-04-26, all of which require a genuinely agreeing phase.
- **Fix:** Wrote the row as `| 2. Fixture Phase | 0/1 |` — declared complete 0, declared plans 1. The rule runs, compares `(0,1)` against the derived `(0,1)`, finds agreement, and publishes `[]`. `TestRecapFixtureFacts` asserts `len(p2.Divergences) == 0` on the real parse.
- **Files modified:** `internal/tui/testdata/planning-fixture/ROADMAP.md`
- **Commit:** `ec4f708`

No other deviations. `internal/gsd` was not modified; no golden was regenerated silently (the `-update` diff was read, exactly 5 lines, then the suite re-run without it); the fixture is copied before parse, so no test writes the repository's tree.

## Known Stubs

None.

## Threat Flags

None — this plan adds an internal test fixture and harness helpers. No new network endpoint, auth path, file-access pattern or trust-boundary surface is introduced; the fixture is read-only test data copied into a temporary directory (`T-04-26`/`T-04-27` mitigations hold as planned).

## Self-Check: PASSED

- All 8 created files present on disk (6 fixture files, 2 goldens) and `internal/tui/recap_test.go` modified.
- All 3 task commits present in history: `ec4f708`, `edcbb06`, `449ac32`.
- `GOPROXY=off go build ./...`, `go vet ./...` and `GOPROXY=off go test ./... -count=1` all green; goldens byte-identical across consecutive runs with zero ESC bytes.
