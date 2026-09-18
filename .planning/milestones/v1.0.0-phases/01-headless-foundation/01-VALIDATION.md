---
phase: "01"
slug: "headless-foundation"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-09-13"
---

# Phase 01 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.
>
> Reconstructed retrospectively by `/gsd-validate-phase 01` (State B) from the five
> PLAN/SUMMARY pairs, because Nyquist validation was disabled at plan time
> (`granularity: coarse`). Rows are keyed by plan and the SUMMARY `coverage:` block ID
> (`D-n`) — the phase's own unit of recorded verification. Every ref below was resolved
> against the repository and the full suite was run green on 2026-09-13.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go stdlib `testing` — module `github.com/lmarques/efx-next`, go 1.25.8, toolchain go1.27.1 |
| **Config file** | none — `go.mod` / `go.sum` only; no CI, no Makefile |
| **Quick run command** | `go test ./internal/... -count=1` |
| **Full suite command** | `go test ./... -count=1` |
| **Estimated runtime** | ~80 s (internal packages ~16 s; `test/` integration ~63 s) |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/... -count=1`
- **After every plan wave:** Run `go test ./... -count=1`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** ~80 s

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 01-01/D1 | 01-01 | 1 | CLI-02 | — | N/A | unit | `go test ./internal/git/ -run TestExtractIsBoundedByTheCommitBudget` | ✅ | ✅ green |
| 01-01/D2 | 01-01 | 1 | LOG-01 | — | N/A | unit | `go test ./internal/git/ -run 'TestLogArgs\|TestOverlappingPagesKeepGraphPrefixes'` + `go test ./internal/log/ -run TestSlice` | ✅ | ✅ green |
| 01-01/D3 | 01-01 | 1 | ROBUST-03 | — | Control runes stripped at the parse boundary; no `%C(` in our format strings | unit | `go test ./internal/render/ -run TestText` | ✅ | ✅ green |
| 01-01/D4 | 01-01 | 1 | ROBUST-04 | — | `GIT_OPTIONAL_LOCKS=0` etc. on the single exec site; no locks, no index writes | unit | `go test ./internal/git/ -run TestGitEnvAppendsReadOnlySuppressions` | ✅ | ✅ green |
| 01-01/D5 | 01-01 | 1 | CLI-02 | — | N/A | unit + e2e (pty) | `go test ./internal/render/ -run 'TestText\|TestRelativeAuthorDate\|TestProfileFrom'` | ✅ | ✅ green |
| 01-02/D1 | 01-02 | 2 | LOG-02 | — | N/A | unit + integration | `go test ./internal/watch/ -run 'TestBuildFreshRepository\|TestRegisterSkipsAbsentOptionalPaths\|TestWatchListContainsOnlyDirectories'` + `go test ./test/ -run TestFollowDegradedWatchSetIsVisible` | ✅ | ✅ green |
| 01-02/D2 | 01-02 | 2 | LOG-02 | — | N/A | unit + integration | `go test ./internal/follow/ -run 'TestDebounce\|TestGate\|TestNoEmitWhenUnchanged\|TestFingerprintGCIsInvariant'` + `go test ./test/ -run 'TestFollowEmitsExactlyOneLinePerCommit\|TestFollowWorkingTreeSaveEmitsNothing'` | ✅ | ✅ green |
| 01-02/D3 | 01-02 | 2 | LOG-02 | — | N/A | unit + integration | `go test ./internal/follow/ -run 'TestHealthOnRemove\|TestGateFingerprintError'` + `go test ./test/ -run TestFollowWatcherDeathIsLoud` | ✅ | ✅ green |
| 01-03/D1 | 01-03 | 3 | ROBUST-03 | T-03-01 | Hostile subject/branch names inert on every output path (json, never, always) | e2e + unit | `go test ./test/ -run TestHostileRepositoryContentStaysInert` + `go test ./internal/log/ -run TestSanitize` | ✅ | ✅ green |
| 01-03/D2 | 01-03 | 3 | CLI-02 | — | N/A | e2e | `go test ./test/ -run TestCLIContract` | ✅ | ✅ green |
| 01-03/D3 | 01-03 | 3 | CLI-02 | — | N/A | e2e | `go test ./test/ -run 'TestCLIContract/colour'` | ✅ | ✅ green |
| 01-03/D4 | 01-03 | 3 | ROBUST-04 | T-03-02 | No run leaves a lock, writes `.planning/`, or moves the index | e2e | `go test ./test/ -run TestReadOnly` + `go test ./internal/git/ -run TestGitEnvAppendsReadOnlySuppressions` | ✅ | ✅ green |
| 01-03/D5 | 01-03 | 3 | CLI-03 | — | N/A | smoke (built artifact) | `go test ./test/ -run TestStaticBinary` | ✅ | ✅ green |
| 01-04/D1 | 01-04 | 1 | LOG-02 | — | N/A | integration + unit | `go test ./test/ -run TestFollowNestedRefNamespacesRefresh` + `go test ./internal/watch/ -run 'TestNamespaceCoverageAtRegistration\|TestBuildRecordsNamespaceDirectories'` | ✅ | ✅ green |
| 01-04/D2 | 01-04 | 1 | LOG-02 | — | N/A | integration + unit | `go test ./test/ -run TestFollowNestedRefNamespacesRefresh/runtime-created-namespace` + `go test ./internal/follow/ -run TestCoverageExtendsOnCreateEvent` + `go test ./internal/watch/ -run TestWatchDirExtendsCoverage` | ✅ | ✅ green |
| 01-04/D3 | 01-04 | 1 | LOG-02 | — | N/A | integration + unit | `go test ./test/ -run TestFollowDegradedWatchSetIsVisible` + `go test ./internal/follow/ -run TestDiagnosticsAreExposed` | ✅ | ✅ green |
| 01-04/D4 | 01-04 | 1 | LOG-02 | — | N/A | unit | `go test ./internal/follow/ -run TestChmodBitsDoNotSwallowOtherOps` | ✅ | ✅ green |
| 01-04/D5 | 01-04 | 1 | LOG-02 | T-04-01 | `NamespaceDir` admits only real directories under `refs/`/`logs/`; symlinks, files, `..` refused | unit | `go test ./internal/watch/ -run 'TestNamespaceDirGuard\|TestWatchDirRefusesNonNamespacePaths\|TestWatchDirOnVanishedPathIsNotAnError\|TestWatchDirIsIdempotent'` | ✅ | ✅ green |
| 01-05/D1 | 01-05 | 2 | LOG-02 | — | N/A | e2e + unit | `go test ./test/ -run TestFollowLinkedWorktreeCoversCommonRefs` + `go test ./internal/follow/ -run TestFollowerOverWorktreeEmitsOnSharedRefChange` | ✅ | ✅ green |
| 01-05/D2 | 01-05 | 2 | LOG-02 | — | N/A | unit | `go test ./internal/git/ -run TestCommonDirAbsolutisesTheRelativeAnswer` + `go test ./internal/watch/ -run TestBuildRefusesNonDirectoryCommonDir` | ✅ | ✅ green |
| 01-05/D3 | 01-05 | 2 | LOG-02 | T-05-01 | Containment guard admitted for nested roots; forbidden dirs refused with exact reason | unit | `go test ./internal/watch/ -run 'TestUnsafeWatchPathRejectsForbiddenAndOutsidePathsUnderNestedRoots\|TestNamespaceDirGuardUnderTwoRoots'` | ✅ | ✅ green |
| 01-05/D4 | 01-05 | 2 | LOG-02 | — | N/A | unit | `go test ./internal/watch/ -run TestBuildRootsDedupeAfterSymlinkResolution` | ✅ | ✅ green |
| 01-05/D5 | 01-05 | 2 | LOG-02 | — | N/A | unit (+ manual_procedural, since superseded by committed follow tests) | `go test ./internal/watch/ -run TestBuildRootsFoldWhenCommonDirMatchesGitDir` | ✅ | ✅ green |
| 01-05/D6 | 01-05 | 2 | LOG-02 | — | N/A | e2e | `go test ./test/ -run TestFollowLinkedWorktreeCoversCommonRefs` + `go test ./test/ -run TestReadOnly` | ✅ | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `test/static_binary_test.go` — CLI-03 proof on the built artifact (added by this audit; the only missing reference)

*Existing infrastructure covers all other phase requirements — the phase was built TDD with committed tests per coverage item.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| The text mirror reads like `lg1` in a real (narrow) herdr pane (01-01/D6) | — | Aesthetic judgment; automation proves exact row structure and that the only escape bytes are SGR | UAT #1, passed 2026-09-13: run `efx-next log` in a herdr pane and compare with the `lg1` alias |
| TTY live repaint quality of `efx-next log --follow` (01-02/D4) | — | Flicker, cursor placement and visual stability are not observable through the NDJSON stream | UAT #2, passed 2026-09-13: run `efx-next log --follow` in herdr and commit/branch from another pane; one repaint per change, no artefacts |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 80s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** approved 2026-09-13

---

## Validation Audit 2026-09-13

| Metric | Count |
|--------|-------|
| Gaps found | 1 |
| Resolved | 1 |
| Escalated | 0 |

- Gap: `01-03/D5` CLI-03 had no committed test (only a one-off `kind: other` build command). Resolved by `test/static_binary_test.go` (`TestStaticBinary`), independently re-run green.
- Full suite on 2026-09-13: `go test ./... -count=1` — all packages ok; `go vet ./...` silent.
- Ref hygiene notes (documentation only, no coverage impact): 01-05/D6 cited `test/follow_integration_test.go#TestReadOnly` (the test lives in `test/readonly_test.go`); 01-01/D3 cited the subtest with underscores (actual name: "hostile fields render inert").
