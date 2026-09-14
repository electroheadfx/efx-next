---
phase: "3"
slug: "gsd-parser-headless"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-09-14"
---

# Phase 03 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.
>
> Seeded by `plan-phase` from `03-RESEARCH.md` § Validation Architecture. The
> per-task map below is populated after execution by `/gsd-validate-phase 03`.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go stdlib `testing` (project convention; no third-party assertion lib). Integration harness `test/` builds the binary once in `TestMain` [VERIFIED: test/harness_test.go:24-42] |
| **Config file** | none — `go.mod` / `go.sum` only; no CI, no Makefile |
| **Quick run command** | `go test ./internal/gsd/... ./internal/render/... -count=1` |
| **Full suite command** | `go test ./... -count=1 && go vet ./...` |
| **Offline gate** | `GOPROXY=off go build ./... && GOPROXY=off go mod tidy && git diff --exit-code go.mod go.sum` |
| **Estimated runtime** | ~110 s full suite (phase 2 measured ~95 s on 2026-09-14: `internal/*` ~25 s, `test/` ~67 s; phase 3 adds the `internal/gsd` unit suite) |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/gsd/... ./internal/render/... -count=1`
- **After every plan wave:** Run `go test ./... -count=1 && go vet ./...`
- **Before `/gsd-verify-work`:** Full suite must be green, plus the live-tree inventory run, plus the `GOPROXY=off` build/tidy gate
- **Max feedback latency:** ~110 s

---

## Per-Task Verification Map

Requirement-level seed from `03-RESEARCH.md` § Validation Architecture. Task IDs,
plans and waves are populated after execution by `/gsd-validate-phase 03`.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| *pending* | *pending* | *pending* | RECAP-01 | — | Whole model built from the sanitized parse; no raw input reaches the presenter | unit + golden | `go test ./internal/gsd/... -run TestFixtureCurrentVintage -count=1` | ❌ W0 | ⬜ pending |
| *pending* | *pending* | *pending* | RECAP-01 | — | Milestone-grouped layout parsed without a layout constant; unknown shapes degrade, never abort | unit | `go test ./internal/gsd/... -run TestFixtureMilestoneGrouped -count=1` | ❌ W0 | ⬜ pending |
| *pending* | *pending* | *pending* | RECAP-01 | — | Exactly one JSON object; `SetEscapeHTML(false)`; one trailing newline | CLI contract | `go test ./test/ -run 'TestCLIContract/recap' -count=1` | ❌ W0 | ⬜ pending |
| *pending* | *pending* | *pending* | RECAP-01 | T-03-no-net | No network surface enters the binary's dependency graph | static check | `go test ./test/ -run TestBinaryHasNoNetworkDeps -count=1` | ❌ W0 | ⬜ pending |
| *pending* | *pending* | *pending* | RECAP-04 | — | Torn read yields a partial model + `problems[]` entry, never a blank and never a non-zero exit | unit | `go test ./internal/gsd/... -run TestTornFrontmatter -count=1` | ❌ W0 | ⬜ pending |
| *pending* | *pending* | *pending* | RECAP-04 | — | Malformed YAML / missing artifacts / empty `.planning/` all exit 0 (D-05) | unit | `go test ./internal/gsd/... -run TestTolerance -count=1` | ❌ W0 | ⬜ pending |
| *pending* | *pending* | *pending* | RECAP-04 | — | Decimal ordering `2 < 2.1 < 2.1.1 < 2.2 < 3`, letter suffix absent-first | unit | `go test ./internal/gsd/... -run TestPhaseOrder -count=1` | ❌ W0 | ⬜ pending |
| *pending* | *pending* | *pending* | RECAP-04 | — | Both filename conventions (flat + nested `plans/`) and both `must_haves` shapes decode without failing the plan | unit | `go test ./internal/gsd/... -run 'TestPlans|TestMustHaves' -count=1` | ❌ W0 | ⬜ pending |
| *pending* | *pending* | *pending* | RECAP-04 | — | Unknown vocabulary preserved raw + low severity; structural damage stays higher severity (D-06) | unit | `go test ./internal/gsd/... -run TestVocabularyDrift -count=1` | ❌ W0 | ⬜ pending |
| *pending* | *pending* | *pending* | ROBUST-03 | T-03-inject | Hostile `.planning/` content (ESC/OSC/C1/DEL/TAB in titles/statuses) is inert on stdout in both `recap` and `recap --json` | integration | extend `test/hostile_test.go` with a planningFixture variant | ❌ W0 | ⬜ pending |
| *pending* | *pending* | *pending* | ROBUST-04 | T-03-write | `recap` and `recap --json` leave the recursive `.planning/` digest byte-identical | integration | extend `test/readonly_test.go` (digestTree / assertOneShotUntouched exist) | ❌ W0 | ⬜ pending |
| *pending* | *pending* | *pending* | CLI-02 (text half) | — | Bare `recap` prints the sectioned text mirror; `--color=never\|always` logical-equivalence | CLI contract | same `TestCLIContract` extension | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/gsd/testdata/` — trimmed snapshot of this repo's phases 01/02 artifact set (PLAN/SUMMARY/VERIFICATION/UAT/VALIDATION/CONTEXT) + trimmed efx-mux milestone-grouped snapshot (one milestone's phases, incl. a nested-`plans/` case if present) — plus synthesized fixtures: torn frontmatter, malformed YAML, decimal-phase dir, both `must_haves` shapes, hostile content, empty tree
- [ ] `internal/gsd/*_test.go` — the unit suites above
- [ ] `test/` extensions — CLI-contract recap subtests, readonly recap rounds, hostile recap fixture
- [ ] `go.mod` / `go.sum` — add `go.yaml.in/yaml/v3 v3.0.4` offline (`GOPROXY=off go get`)
- [ ] Trim rule (D-12 discretion): snapshots keep artifact files only (drop CONTEXT/RESEARCH/REVIEW except one CONTEXT.md kept deliberately to pin ignore-behavior); cap any file > 64 KB

*Existing infrastructure covers: subprocess harness, digest-based read-only proof, hostile-content matrix, colour-equivalence assertions, golden-file pattern from `internal/tui/testdata/`.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Full phase/plan inventory against the real live trees (this repo + the efx-mux predecessor) | RECAP-01 (criterion 4) | The efx-mux tree lives outside this repository, so CI cannot own the path; the committed fixture encodes the shape, the live run proves the shape still holds | `EFX_RECAP_LIVE_TREE=/Users/lmarques/Dev/efx-mux go test ./test/ -run TestRecapLiveTree -count=1`, then eyeball the inventory counts against `ls /Users/lmarques/Dev/efx-mux/.planning/` |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 110s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
