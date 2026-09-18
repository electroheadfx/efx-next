---
phase: "3"
slug: "gsd-parser-headless"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-09-14"
validated: "2026-09-14"
---

# Phase 03 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.
>
> Seeded by `plan-phase` from `03-RESEARCH.md` § Validation Architecture. The
> per-task map was audited and populated by `/gsd-validate-phase 03` on 2026-09-14.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go stdlib `testing` (project convention; no third-party assertion lib). Integration harness `test/` builds the binary once in `TestMain` [VERIFIED: test/harness_test.go:24-42] |
| **Config file** | none — `go.mod` / `go.sum` only; no CI, no Makefile |
| **Quick run command** | `go test ./internal/gsd/... ./internal/render/... -count=1` |
| **Full suite command** | `go test ./... -count=1 && go vet ./...` |
| **Offline gate** | `GOPROXY=off go build ./... && GOPROXY=off go mod tidy && git diff --exit-code go.mod go.sum` |
| **Estimated runtime** | ~150 s full suite (measured at wave 5, 2026-09-14: `internal/*` ~25 s, `internal/gsd` ~0.6 s, `test/` ~69 s) |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/gsd/... ./internal/render/... -count=1`
- **After every plan wave:** Run `go test ./... -count=1 && go vet ./...`
- **Before `/gsd-verify-work`:** Full suite must be green, plus the live-tree inventory run, plus the `GOPROXY=off` build/tidy gate
- **Max feedback latency:** ~150 s

---

## Per-Task Verification Map

Populated from the executed plans and summaries by the 2026-09-14 audit. Every
row's named tests exist and run green in the full suite.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 03-01-T2 | 03-01 | 1 | RECAP-01 | — | Whole model built from the sanitized parse; no raw input reaches the presenter | unit | `go test ./internal/gsd/... -run 'TestParseCurrentFixture\|TestDecodedStringsAreSanitized' -count=1` | ✅ | ✅ green |
| 03-01-T3 | 03-01 | 1 | RECAP-01 | — | Milestone-grouped layout parsed without a layout constant; unknown shapes degrade, never abort | unit | `go test ./internal/gsd/... -run 'TestParseMilestoneGroupedFixture\|TestRoadmapLayoutDetection' -count=1` | ✅ | ✅ green |
| 03-01-T2 | 03-01 | 1 | RECAP-01 | — | Exactly one JSON object; `SetEscapeHTML(false)`; one trailing newline | CLI contract + unit | `go test ./test/ -run TestCLIContract -count=1` and `go test ./internal/render/... -run TestWriteRecapEnvelopeEmptyModel -count=1` | ✅ | ✅ green |
| 03-05-T2 | 03-05 | 5 | RECAP-01 | T-03-no-net | No network surface enters the binary's dependency graph | static check | `go test ./test/ -run TestBinaryHasNoNetworkDeps -count=1` | ✅ | ✅ green |
| 03-01-T2 | 03-01 | 1 | RECAP-04 | — | Torn read yields a partial model + `problems[]` entry, never a blank and never a non-zero exit | unit | `go test ./internal/gsd/... -run 'TestTornTreeIsPublishedWithAProblem\|TestTornDegradedTreeStillPublishesBothProblems' -count=1` | ✅ | ✅ green |
| 03-04-T1..3 | 03-04 | 4 | RECAP-04 | — | Malformed YAML / missing artifacts / empty `.planning/` all exit 0 (D-05) | unit | `go test ./internal/gsd/... -run 'TestToleranceOverDamageClasses\|TestEmptyPlanningTreeShapes\|TestAliasExpansionIsNonFatal' -count=1` | ✅ | ✅ green |
| 03-02-T3 | 03-02 | 2 | RECAP-04 | — | Decimal ordering `2 < 2.1 < 2.1.1 < 2.2 < 3`, letter suffix absent-first | unit | `go test ./internal/gsd/... -run 'TestComparePhaseOrder\|TestCompareCorpusEdgeCases\|TestNestedPlansFixtureOrder' -count=1` | ✅ | ✅ green |
| 03-02-T1..2 | 03-02 | 2 | RECAP-04 | — | Both filename conventions (flat + nested `plans/`) and both `must_haves` shapes decode without failing the plan | unit | `go test ./internal/gsd/... -run 'TestPairingAcrossConventions\|TestNestedConventionPairing\|TestMustHavesBothShapes\|TestMustHaveItemUnion\|TestNonMapMustHavesIsLowSeverity' -count=1` | ✅ | ✅ green |
| 03-03-T3 | 03-03 | 3 | RECAP-04 | — | Unknown vocabulary preserved raw + low severity; structural damage stays higher severity (D-06) | unit | `go test ./internal/gsd/... -run 'TestVocabularyDriftIsLowSeverityAndNonFatal\|TestKnownSetsClassify\|TestSeverityLadder' -count=1` | ✅ | ✅ green |
| 03-04-T3 | 03-04 | 4 | ROBUST-03 | T-03-inject | Hostile `.planning/` content (ESC/OSC/C1/DEL/TAB in titles/statuses) is inert on stdout in both `recap` and `recap --json` | integration | `go test ./test/ -run TestHostilePlanningContentStaysInert -count=1` | ✅ | ✅ green |
| 03-05-T2 | 03-05 | 5 | ROBUST-04 | T-03-write | `recap` and `recap --json` leave the recursive `.planning/` digest byte-identical | integration | `go test ./test/ -run TestReadOnly -count=1` (subtests `recap`, `recap json`) | ✅ | ✅ green |
| 03-05-T1..2 | 03-05 | 5 | CLI-02 (text half) | — | Bare `recap` prints the sectioned text mirror; `--color=never\|always` logical-equivalence | CLI contract + unit | `go test ./test/ -run TestCLIContract -count=1` and `go test ./internal/render/... -run 'TestRecapTextSectionsAndOrder\|TestRecapTextColourEquivalence' -count=1` | ✅ | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `internal/gsd/testdata/` — trimmed snapshot of this repo's phase 01/02 artifact set + the milestone-grouped, nested-plans and decimal/letter-suffix fixtures, plus the damage corpus (torn frontmatter, malformed YAML, over-cap frontmatter, alias bomb, hostile content, unreadable root, empty tree)
- [x] `internal/gsd/*_test.go` — the unit suites above (68 test functions)
- [x] `test/` extensions — CLI-contract recap subtests, readonly recap rounds, hostile recap fixture, live-tree inventory
- [x] `go.mod` / `go.sum` — `go.yaml.in/yaml/v3 v3.0.4`, offline (`GOPROXY=off`)
- [x] Trim rule (D-12 discretion): snapshots keep artifact files only (one `CONTEXT.md` kept deliberately to pin ignore-behavior); no file over 64 KB

*Existing infrastructure covers: subprocess harness, digest-based read-only proof, hostile-content matrix, colour-equivalence assertions, golden-file pattern from `internal/tui/testdata/`.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Full phase/plan inventory against the real live trees (this repo + the efx-mux predecessor) | RECAP-01 (criterion 4) | The efx-mux tree lives outside this repository, so CI cannot own the path; the committed fixture encodes the shape, the live run proves the shape still holds | `EFX_RECAP_LIVE_TREE=/Users/lmarques/Dev/efx-mux go test ./test/ -run TestRecapLiveTree -count=1`, then eyeball the inventory counts against `ls /Users/lmarques/Dev/efx-mux/.planning/` |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 150s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** validated (2026-09-14, `/gsd-validate-phase 03`)

---

## Validation Audit 2026-09-14

| Metric | Count |
|--------|-------|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 0 |

Audit method: every seeded row was matched against the executive test surface
(`internal/gsd/*_test.go`, `internal/render/recap*_test.go`, `test/*_test.go`);
the full suite (`go test ./... -count=1`) was green at wave 5 close. No auditor
run was required — no row was PARTIAL or MISSING. The one manual-only row (live
efx-mux tree) stays manual by design (path outside the repository).
