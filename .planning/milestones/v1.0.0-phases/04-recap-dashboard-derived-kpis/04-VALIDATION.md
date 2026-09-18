---
phase: "4"
slug: "recap-dashboard-derived-kpis"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-09-14"
---

# Phase 4 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.
>
> Seeded by `plan-phase` from `04-RESEARCH.md` § Validation Architecture.
> Task-level IDs populated by `/gsd-validate-phase 04` on 2026-09-14.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go stdlib `testing` (no third-party test deps); golden-frame harness in `internal/tui`; PTY tests via `/usr/bin/script` |
| **Config file** | none needed — `go test` defaults; fixtures under `internal/tui/testdata` (incl. `planning-fixture/`) and `internal/gsd/testdata` |
| **Quick run command** | `go test ./internal/tui/ ./internal/gsd/ -count=1` |
| **Full suite command** | `go test ./... -count=1` |
| **Estimated runtime** | ~110 s full suite (measured 2026-09-14 post-phase: `./test/` ~67 s, `internal/*` remainder ~45 s) |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/tui/ ./internal/gsd/ -count=1`
- **After every plan wave:** Run `go test ./... -count=1`
- **Before `/gsd-verify-work`:** Full suite must be green (the Wave 0 live-tree literal repair landed in 04-01; Pitfall 7 discharged)
- **Max feedback latency:** ~110 s

---

## Per-Task Verification Map

Filled by the post-execution validation audit (2026-09-14) against the shipped test suite.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 04-01-T1 | 04-01 | W1 | RECAP-02 | — | Tab reaches the recap root rendered from one `gsd.Parse`; view dimension carries per-view state | unit + golden | `go test ./internal/tui/ -run 'TestViewSwitchState\|TestRecapRoundTrip' -count=1` | ✅ | ✅ green |
| 04-01-T2 | 04-01 | W1 | RECAP-02 | — | Live tree inventories re-measured against the tree as it stands (Pitfall 7 / Wave 0) | integration | `go test ./test/ -run 'TestRecapCurrentRepository' -count=1` | ✅ | ✅ green |
| 04-01-T3 | 04-01 | W1 | RECAP-05 | — | Empty state outside a GSD project; per-view hint ladders; frames fit every declared pane | unit + golden | `go test ./internal/tui/ -run 'TestRecapEmptyState\|TestGoldenRecapEmpty\|TestHintLadder' -count=1` | ✅ | ✅ green |
| 04-02-T1 | 04-02 | W4 | RECAP-02 | — | Level transitions root→phase→plan and back; wave grouping; collapsed headers keep counts | unit + golden | `go test ./internal/tui/ -run 'TestRecapPhaseBody\|TestRecapRoundTrip' -count=1` | ✅ | ✅ green |
| 04-02-T2 | 04-02 | W4 | RECAP-02 | — | `Plan.Wave`/`DependsOn`/`Autonomous` decoded from real fixtures; nil distinct from `0`/`false` | unit | `go test ./internal/gsd/ -run 'TestPlanFrontmatterDecode\|TestNestedPlansFixtureOrder' -count=1` | ✅ | ✅ green |
| 04-02-T3 | 04-02 | W4 | RECAP-02 | — | Wrap instead of pan; cursor-follow in wrapped-line units at 80/45/30 cells | unit | `go test ./internal/tui/ -run 'TestRecapWrapFollow\|TestRecapNoPan\|TestRecapCursorFollow' -count=1` | ✅ | ✅ green |
| 04-03-T1 | 04-03 | W2 | KPI-01 | — | Coverage figure derived once; project progress divergence rule | unit | `go test ./internal/gsd/ -run 'TestCoverageRule\|TestDeclaredCounter\|TestProjectDivergences' -count=1` | ✅ | ✅ green |
| 04-03-T2 | 04-03 | W2 | KPI-01 | — | Per-phase divergences computed without reading `Phase.Status` | unit | `go test ./internal/gsd/ -run 'TestPhaseDivergences' -count=1` | ✅ | ✅ green |
| 04-03-T3 | 04-03 | W2 | KPI-01 | — | JSON envelope grows additively (`completePhases`, `coverage`, `divergences`); mirror grows by insertion only | unit | `go test ./internal/render/ -run 'TestRecapTextGrowsByInsertionOnly\|TestRecapTextCoverageLine\|TestRecapTextBlockedUATLine' -count=1` | ✅ | ✅ green |
| 04-04-T1 | 04-04 | W5 | RECAP-03 | — | Debounced refresh on `.planning/` write; watcher lifetime == view visibility | unit (fake source) + integration | `go test ./internal/tui/ -run 'TestRecapSource\|TestPlanningBanner' -count=1` | ✅ | ✅ green |
| 04-04-T2 | 04-04 | W5 | RECAP-03 | TOCTOU | Torn write keeps last good + `stale`; clean parse clears it | unit | `go test ./internal/tui/ -run 'TestTornKeepsLastGood\|TestRecapFreshness' -count=1` | ✅ | ✅ green |
| 04-04-T3 | 04-04 | W5 | RECAP-03 | — | `r` rebuilds on a running source; live refresh in a real PTY with nothing on stdin | unit + PTY | `go test ./internal/tui/ -run 'TestRecapLifetime\|TestRetryRebuild' -count=1` + `go test ./test/ -run 'TestRecapPTY' -count=1` | ✅ | ✅ green |
| 04-05-T1 | 04-05 | W6 | KPI-01, KPI-03 | — | Divergence annotation rendered only when sources differ; every zero printed | unit + golden | `go test ./internal/tui/ -run 'TestRecapKPIAnnotation\|TestRecapKPIRules' -count=1` | ✅ | ✅ green |
| 04-05-T2 | 04-05 | W6 | KPI-03 | — | Flags counted per phase/project; figures rendered at every level from published fields only | unit + golden | `go test ./internal/gsd/ -run 'TestPhaseFlags\|TestProjectFlagTotals\|TestFailureAndBlockedSets' -count=1` + `go test ./internal/tui/ -run 'TestRecapKPILevels' -count=1` | ✅ | ✅ green |
| 04-05-T3 | 04-05 | W6 | KPI-01, KPI-03 | — | Nine recap goldens frozen; reserved measured-KPI position renders no text | golden | `go test ./internal/tui/ -run 'TestGoldenRecap\|TestRecapKPIRules' -count=1` | ✅ | ✅ green |
| 04-06-T1 | 04-06 | W3 | RECAP-02 | — | Real `.planning/` fixture parsed by the real parser; root frame frozen | unit + golden | `go test ./internal/tui/ -run 'TestRecapFixtureParses\|TestGoldenRecapRoot' -count=1` | ✅ | ✅ green |
| 04-06-T2 | 04-06 | W3 | RECAP-02 | — | Agreeing phase publishes `[]` divergences; fixture facts asserted | unit | `go test ./internal/tui/ -run 'TestRecapFixtureFacts' -count=1` | ✅ | ✅ green |
| 04-06-T3 | 04-06 | W3 | RECAP-05 | — | Outside-a-project frame frozen through the harness | golden | `go test ./internal/tui/ -run 'TestGoldenRecapEmpty' -count=1` | ✅ | ✅ green |
| 04-01-T1 | 04-01 | W1 | RECAP-04 (continuity) | — | Live tree inventory still publishes the recorded problem and counts | integration | `go test ./test/ -run 'TestRecapLiveTree\|TestRecapCurrentRepository' -count=1` | ✅ | ✅ green |
| 04-04-T3 | 04-04 | W5 | Terminal restore | — | Ctrl-C / SIGINT restores the terminal; PTY exit mapping | PTY | `go test ./test/ -run 'TestTerminalRestore\|TestTUIExitMapping' -count=1` | ✅ | ✅ green |
| 04-01-T1 | 04-01 | W1 | Read-only invariant | — | No `.git` mutation, unchanged `.planning/` digest after recap runs | integration | `go test ./test/ -run 'TestReadOnly' -count=1` | ✅ | ✅ green |
| 04-01-T1 | 04-01 | W1 | Static binary | — | No cgo, no network deps, static single binary | integration | `go test ./test/ -run 'TestStaticBinary\|TestBinaryHasNoNetworkDeps' -count=1` | ✅ | ✅ green |
| 04-01-T1 | 04-01 | W1 | CLI contract | — | Two-valued exit contract; rejected invocations spawn no git | integration | `go test ./test/ -run 'TestCLIContract' -count=1` | ✅ | ✅ green |
| 04-03-T1 | 04-03 | W2 | Hostile input | — | Hostile planning/repository content stays inert | integration | `go test ./test/ -run 'TestHostilePlanningContentStaysInert\|TestHostileRepositoryContentStaysInert' -count=1` | ✅ | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

**Audit note — one seeded command was vacuous and is corrected here.** The seeded KPI-03 row's command (`go test ./internal/gsd/ -run 'TestFlags' -count=1`) matches **no test** in the repository: `go test` exits 0 with `[no tests to run]`, so that row would have reported green forever without exercising anything. The underlying requirement IS covered — by `TestPhaseFlags`, `TestProjectFlagTotals`, `TestFailureAndBlockedSets` (`internal/gsd`), `TestRecapEnvelopeProjectsFlags` (`internal/render`) and `TestRecapKPILevels` / `TestRecapTextAttentionLines`. The corrected command is in the map above. No coverage gap was found; the defect was in the verification command, not the suite.

---

## Wave 0 Requirements

All discharged:

- [x] `test/live_tree_test.go` — literals re-measured against the tree as it stands (04-01, commit `17131a9`); the suite no longer starts red
- [x] `internal/tui/recap_test.go` — recap view state, level transitions, cursor-follow math, collapse state (04-01/04-02)
- [x] `internal/tui/recapsource_test.go` — planning source with a fake watcher + the torn keep-last-good policy (04-04)
- [x] `internal/tui/testdata/golden-recap-*` — nine frames: root, empty, phase, plan, stale, updating, kpi-clear, kpi-phase (45x24), root at 80x24 (04-01/02/04/05/06)
- [x] `internal/gsd/*_test.go` — `Totals.CompletePhases`, coverage figure, divergence flags (04-03)
- [x] `internal/render/recap_test.go` — new additive JSON keys asserted, never renamed (04-03)

*Existing infrastructure covers: subprocess harness, PTY restore test, golden-file pattern from `internal/tui/testdata/`, Phase 3 damage corpus.*

---

## Manual-Only Verifications

No UI-SPEC exists for Phase 4, so five surfaces are recorded as deliberately unratified by tests and routed to the phase UAT. Each is a legibility/product call that bytes cannot settle; the geometry, copy and arithmetic beneath each ARE pinned by the automated rows above.

| # | Source | Surface | Why manual |
|---|--------|---------|------------|
| D6 | 04-01 | The `tab recap` switch and the footer's tail-truncated state zone (`HEAD not loaded - r...`, `filter:path:interna...`) in a real herdr pane | Whether the truncation reads well, once `footerZones`' precedence keeps the switch-bearing rung |
| D10 | 04-02 | Folded wave groups, the plan page and the breadcrumb at 80/45/30 columns in a real narrow pane | Five flagged assumptions stay unratified: level edges, no-wave plans, the empty phase, wave ordering, expanded-fold default |
| D6 | 04-03 | The two flagged KPI-01 rules as read on screen (percentage leading, fraction behind) | The published pair's register is a product judgement |
| D5 | 04-04 | The composed degraded banner, the freshness pair and the ascent literal | Wording of the floor literal (`! watchers degraded - r`) and red-for-both composition |
| K7 | 04-05 | The dim inline divergence annotation, the phase figure pair, the plan page's coverage wording | The annotation's dim register and inline position are product choices |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 150s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** validated 2026-09-14

---

## Validation Audit 2026-09-14

| Metric | Count |
|--------|-------|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 5 (manual-only, above) |
| Vacuous seeded commands corrected | 1 (KPI-03 `TestFlags`) |
| Requirements audited | 5 (RECAP-02, RECAP-03, RECAP-05, KPI-01, KPI-03) |
| Automated rows verified green | 23 |
