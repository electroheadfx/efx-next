---
phase: "4"
slug: "recap-dashboard-derived-kpis"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-09-14"
---

# Phase 4 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.
>
> Seeded by `plan-phase` from `04-RESEARCH.md` § Validation Architecture.
> Task-level IDs are populated by `/gsd-validate-phase 04` after execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go stdlib `testing` (no third-party test deps); golden-frame harness in `internal/tui`; PTY tests via `/usr/bin/script` |
| **Config file** | none needed — `go test` defaults; fixtures under `internal/tui/testdata` and `internal/gsd/testdata` |
| **Quick run command** | `go test ./internal/tui/ ./internal/gsd/ -count=1` |
| **Full suite command** | `go test ./... -count=1` |
| **Estimated runtime** | ~150 s full suite (measured 2026-09-14: `./test/` ~69 s, `internal/*` remainder ~80 s) |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/tui/ ./internal/gsd/ -count=1`
- **After every plan wave:** Run `go test ./... -count=1`
- **Before `/gsd-verify-work`:** Full suite must be green (including the repaired live-tree test, Pitfall 7)
- **Max feedback latency:** ~150 s

---

## Per-Task Verification Map

Seeded at requirement level from `04-RESEARCH.md` § Phase Requirements → Test Map.
Exact Task IDs / Plan / Wave are filled by the post-execution validation audit.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| seed | — | W0 | RECAP-02 | — | Level transitions root→phase→plan and back; wave grouping; collapsed headers keep counts | unit + golden | `go test ./internal/tui/ -run 'TestRecap' -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | — | RECAP-02 | — | `Plan.Wave`/`DependsOn`/`Autonomous` decoded from real fixtures | unit | `go test ./internal/gsd/ -run 'TestPlan' -count=1` | ✅ | ⬜ pending |
| seed | — | W0 | RECAP-03 | — | Debounced refresh on `.planning/` write; watcher visible-only; `r` rebuilds | unit (fake source) + integration (temp tree + fsnotify) | `go test ./internal/tui/ -run 'TestPlanning' -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | RECAP-03 | TOCTOU | Torn write keeps last good + `stale`; clean parse clears it | unit (model-level, `Torn` flag driven) | `go test ./internal/tui/ -run 'TestTorn' -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | RECAP-05 | — | Empty state outside a GSD project | golden | `go test ./internal/tui/ -run 'TestRecapEmpty' -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | KPI-01 | — | Complete-phase count + coverage figure published; divergence flags computed once | unit | `go test ./internal/gsd/ -run 'TestTotals\|TestCoverage\|TestDiverge' -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | KPI-01 | — | Divergence annotation rendered only when sources differ | golden | `go test ./internal/tui/ -run 'TestGoldenRecap' -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | — | KPI-03 | — | Flags counted per phase/project; dashboard renders stored numbers | unit + golden | `go test ./internal/gsd/ -run TestFlags -count=1` | ✅ | ⬜ pending |
| seed | — | W0 | RECAP-04 (continuity) | — | Live tree inventory still publishes the recorded problem and counts | integration | `go test ./test/ -run TestRecapCurrentRepository -count=1` | ⚠️ RED — Wave 0 literal repair | ⬜ pending |
| seed | — | — | Terminal restore | — | Ctrl-C / SIGINT restores the terminal | PTY | `go test ./test/ -run TestTUI -count=1` | ✅ | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `test/live_tree_test.go` — re-measure and update the two literals (3→4 phase directories, 2→1 phases without a directory) — **the suite is red today because of this** (Pitfall 7)
- [ ] `internal/tui/recap_test.go` (or similar) — recap view state, level transitions, cursor-follow math, collapse state
- [ ] `internal/tui/recapsource_test.go` — planning source with a fake watcher + the torn keep-last-good policy
- [ ] `internal/tui/testdata/golden-recap-*` — root (with KPI + divergence), phase (waves collapsed/expanded), plan page, empty state, updating/stale variants
- [ ] `internal/gsd/*_test.go` additions — `Totals.CompletePhases`, coverage figure, divergence flags
- [ ] `internal/render/recap_test.go` additions — new additive JSON keys asserted (never renamed)

*Existing infrastructure covers: subprocess harness, PTY restore test, golden-file pattern from `internal/tui/testdata/`, Phase 3 damage corpus.*

---

## Manual-Only Verifications

All phase behaviors have automated verification. (The narrow-pane rendering contract is exercised by golden frames; the live-tree run stays automated via `./test/`.)

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 150s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
