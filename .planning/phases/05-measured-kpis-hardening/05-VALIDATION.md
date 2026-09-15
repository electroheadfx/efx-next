---
phase: "5"
slug: "measured-kpis-hardening"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-09-15"
---

# Phase 5 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.
>
> Seeded by `plan-phase` from `05-RESEARCH.md` § Validation Architecture.
> Task-level IDs are populated by `/gsd-validate-phase 05` after execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go stdlib `testing` (no third-party test deps); subprocess harness in `test/` (`test/harness_test.go:TestMain` builds the binary); PTY paths via `/usr/bin/script` |
| **Config file** | none needed — `go test` defaults; new fixtures under `internal/git`, `internal/measured`, `internal/tui` testdata |
| **Quick run command** | `go test ./internal/git/... ./internal/measured/... ./internal/tui/... -count=1` |
| **Full suite command** | `go test ./... -count=1` |
| **Estimated runtime** | ~150 s full suite (Phase 4 measured ~110 s; the soak run adds its own `-timeout 120s` bound). Measured 2026-09-15: 82 s / 84 s across the two gap-closure waves |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/git/... ./internal/measured/... ./internal/tui/... -count=1` (no binary build, no PTY)
- **After every plan wave:** Run `go test ./... -count=1` (pulls in `test/`, the PTY paths and the read-only round)
- **Before `/gsd-verify-work`:** Full suite must be green, plus the soak run explicitly (`go test ./internal/tui/ -run TestSoakLeakFree -count=1`) so a cached PASS cannot stand in for a real one
- **Max feedback latency:** ~150 s

---

## Per-Task Verification Map

Filled by the post-execution validation audit (2026-09-15) against the shipped test suite.
Waves `W1`–`W7` are the original execution waves; `G1`/`G2` are the gap-closure waves that
landed after `05-VERIFICATION.md` returned `gaps_found`.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 05-01-T1 | 05-01 | W1 | KPI-04 | — | git state reaches the measured line end to end: one `git status` traversal, one value, one band | unit + golden | `go test ./internal/tui/ -run 'TestMeasuredLineShape\|TestGoldenRecapRoot' -count=1` | ✅ | ✅ green |
| 05-01-T2 | 05-01 | W1 | KPI-04 | — | D-11 dedup by path, directory counted once, rename counted once | unit | `go test ./internal/git/ -run TestStatusCounts -count=1` (temp repo: staged/unstaged/rename/untracked-dir/conflict fixtures) | ✅ | ✅ green |
| 05-01-T3 | 05-01 | W1 | KPI-04 | — | Refresh on the HEAD-fingerprint gate, on recap entry and on `r` — never on a timer (D-10) | unit | `go test ./internal/tui/ -run TestGitStateRefreshTriggers -count=1` | ✅ | ✅ green |
| 05-02-T1 | 05-02 | W2 | KPI-02 | — | The build survives with downloads off (`GOPROXY=off`) after the one-time gocloc fetch | integration | `go test ./test/ -run 'TestBinaryHasNoNetworkDeps' -count=1` + offline build check | ✅ | ✅ green |
| 05-02-T2 | 05-02 | W2 | KPI-02 | — | `HeadTree` walks the commit's files; mode 100644/100755 only — a symlink and a gitlink are not countable blobs | unit | `go test ./internal/git/ -run 'TestHeadTree\|TestHeadTreeCoherence' -count=1` | ✅ | ✅ green |
| 05-02-T3 | 05-02 | W2 | KPI-02 | — | `cat-file --batch` framing pinned: a miss consumes nothing, a framing error retires the batch | unit | `go test ./internal/git/ -run TestBlobBatch -count=1` | ✅ | ✅ green |
| 05-03-T1 | 05-03 | W3 | KPI-05 | — | Absent/refused configuration is a distinct state; the loader executes nothing | unit | `go test ./internal/measured/ -run TestConfigLoad -count=1` | ✅ | ✅ green |
| 05-03-T2 | 05-03 | W3 | KPI-05 | — | Per-run classifier; a user pattern is validated before any command exists; over-long lines cut and counted | unit | `go test ./internal/measured/ -run 'TestClassifyRules\|TestRunnerRefusesAnUnusablePattern' -count=1` | ✅ | ✅ green |
| 05-03-T3 | 05-03 | W3 | KPI-05 | Unbounded memory from runaway build | Non-blocking, bounded output, process-group kill | unit + integration | `go test ./internal/measured/ -run 'TestRunnerTimeoutKillsGroup\|TestRunnerSanitizesOutput\|TestRunnerRetainsAtMostTheBound' -count=1` | ✅ | ✅ green |
| 05-04-T1 | 05-04 | W4 | KPI-02 | — | Exclusion chain: four rules in a fixed order, each attributable; prefix test forbidden (segment match required) | unit | `go test ./internal/measured/ -run 'TestExcludeChain\|TestExcludeRulesAreStated' -count=1` | ✅ | ✅ green |
| 05-04-T2 | 05-04 | W4 | KPI-02 | — | Language resolved then blob counted; every shortfall recorded, never silently absorbed | unit | `go test ./internal/measured/ -run 'TestLanguageFor\|TestLocFailures' -count=1` | ✅ | ✅ green |
| 05-04-T3 | 05-04 | W4 | KPI-02 | — | LOC counts HEAD blobs and excludes vendor/generated/minified | unit + integration | `go test ./internal/measured/ -run 'TestLocExclusions\|TestLocDeterminism' -count=1` (temp-repo fixture, HEAD-blob walk) | ✅ | ✅ green |
| 05-05-T1 | 05-05 | W5 | KPI-02 | — | LOC runs off the UI thread and never blocks a frame | unit | `go test ./internal/tui/ -run TestMeasuredNeverBlocksUpdate -count=1` (asserts `Update` performs no I/O via the runner/cache seams) | ✅ | ✅ green |
| 05-05-T2 | 05-05 | W5 | KPI-06 | — | Derived vs measured are distinguishable; measured values carry an age and the `counted` marker | unit | `go test ./internal/tui/ -run TestProvenanceMarkers -count=1` | ✅ | ✅ green |
| 05-05-T3 | 05-05 | W5 | KPI-06 | — | An age label never makes two consecutive renders of an unchanged model differ; measured values stay out of `recap --json` | unit + golden | `go test ./internal/tui/ -run 'TestRecapRenderIsClockFree\|TestGoldenRecap' -count=1` + `go test ./test/ -run TestRecapJSONDivergence -count=1` | ✅ | ✅ green |
| 05-06-T1 | 05-06 | W6 | KPI-05 | — | Absent config ⇒ bindings absent from the ladder, the overlay and the section (D-03); stated on three surfaces separately | unit | `go test ./internal/tui/ -run TestNoConfigNoFeature -count=1` | ✅ | ✅ green |
| 05-06-T2 | 05-06 | W6 | KPI-05 | — | The output page is a recap level, reached by Enter; bounded head, navigation, wraparound | unit + golden | `go test ./internal/tui/ -run 'TestBuildOutputPage\|TestBuildPageNavigation\|TestGoldenRecapMeasuredBuild' -count=1` | ✅ | ✅ green |
| 05-06-T3 | 05-06 | W6 | KPI-05, KPI-06 | OSC/escape injection from output | Last-run time and classification method render on the measured line; the disclosure is one sentence present exactly when commands are declared | unit + golden | `go test ./internal/tui/ -run 'TestMeasuredLineShape\|TestConfigDisclosure\|TestBuildKey' -count=1` | ✅ | ✅ green |
| 05-07-T1 | 05-07 | W7 | ROBUST-02 | — | Goroutines and fds return to baseline across commits, view switches and command runs; watcher still firing | soak (in-process) | `go test ./internal/tui/ -run TestSoakLeakFree -timeout 120s -count=1` | ✅ | ✅ green |
| 05-07-T2 | 05-07 | W7 | ROBUST-02 | — | Repeated runs leave nothing; no orphan after quit (`Setpgid` + group SIGKILL bounded by `WaitDelay`) | integration | `go test ./internal/measured/ -run 'TestRunnerNoOrphanOnClose\|TestRunnerRepeatedRunsLeaveNothing' -count=1` | ✅ | ✅ green |
| 05-07-T3 | 05-07 | W7 | ROBUST-02, D-13 | `git status` mutating the repo | The HEAD-blob walk, the new `git status` and a configured command run are read-only (index untouched, no locks) | integration | `go test ./test/ -run TestReadOnly -count=1` (rounds widened to `recap measured` and `configured command run`) | ✅ | ✅ green |
| 05-08-T1 | 05-08 | G1 | KPI-04, KPI-05 | — | A `.efx-next.yaml` the loader refused is stated on the recap in one fixed line naming the file, above the report, with no raw loader text | unit | `go test ./internal/tui/ -run TestNoConfigNoFeature -count=1` | ✅ | ✅ green |
| 05-08-T2 | 05-08 | G1 | KPI-04 | — | A failed git-state refresh is stated on the git row, keeping the figure it already measured and its age; a superseded refresh stays silent | unit + golden | `go test ./internal/tui/ -run 'TestMeasuredEpochGuard\|TestRecapRenderIsClockFree\|TestGoldenRecap' -count=1` | ✅ | ✅ green |
| 05-08-T3 | 05-08 | G1 | KPI-04, KPI-05 | — | A failed walk is stated on the loc row on the same terms; a first refresh that fails still renders a row carrying no figure and no age | unit | `go test ./internal/tui/ -run 'TestMeasuredLocDispatch\|TestRecapMeasuredPosition' -count=1` | ✅ | ✅ green |
| 05-09-T1 | 05-09 | G1 | KPI-02 | — | A file-shaped configured entry excludes files end to end through the walk; an entry naming nothing (including a bare `*`) stays a no-op | unit + integration | `go test ./internal/measured/ -run TestLocExclusions -count=1` | ✅ | ✅ green |
| 05-09-T2 | 05-09 | G1 | KPI-02 | — | Exact-basename and path-qualified readings with their bounds; the directory reading keeps precedence so no existing path changes its reported rule | unit | `go test ./internal/measured/ -run 'TestExcludeChain\|TestExcludeRulesAreStated' -count=1` | ✅ | ✅ green |
| 05-09-T3 | 05-09 | G1 | KPI-02 | — | The README's own `exclude: ["vendor/", "*.pb.go"]` example is the tested example, loaded from a real file | integration | `go test ./internal/measured/ -run TestLocREADMEExample -count=1` | ✅ | ✅ green |
| 05-10-T1 | 05-10 | G2 | KPI-05 | — | A caller's cancellation/deadline is not reported as the configured timeout; `context.Cause` decides, and an abandoned run offers no partial count | unit | `go test ./internal/measured/ -run 'TestRunnerCallersCancellationIsNotTheRunnersTimeout\|TestRunnerCallersDeadlineIsNotTheRunnersTimeout\|TestRunnerTimeoutKillsGroup' -count=1` | ✅ | ✅ green |
| 05-10-T2 | 05-10 | G2 | KPI-05 | — | The plan level resolves its phase once and falls back to the root when its subject has left — no unguarded slice index | unit | `go test ./internal/tui/ -run 'TestRecapPlanPage\|TestRecapPlanPageFallsBack' -count=1` | ✅ | ✅ green |
| 05-10-T3 | 05-10 | G2 | KPI-05 | — | A run whose reader had to cut a line says so on the page holding the evidence, with the run's own count; the measured row is unchanged | unit + golden | `go test ./internal/tui/ -run 'TestBuildOutputPage\|TestRunnerCapsAnOverLongLine\|TestMeasuredLineShape' -count=1` | ✅ | ✅ green |
| 05-01-T2 | 05-01 | W1 | Guard T-04-22 | — | Reserved measured-KPI position renders nothing until wired | unit | `go test ./internal/tui/ -run TestRecapMeasuredPosition -count=1` | ✅ | ✅ green |
| 05-04-T3 | 05-04 | W4 | D-13/KPI-02 | `git status` mutating the repo | The HEAD-blob walk and `git status` are read-only (index untouched, no locks); recap output is byte-identical across a dirty tree and a moved HEAD | integration | `go test ./test/ -run 'TestReadOnly\|TestRecapJSONDivergence' -count=1` | ✅ | ✅ green |
| 05-11-T1 | 05-11 | G3 | KPI-02, KPI-04, KPI-05, KPI-06 | ANSI leaking into monochrome output | The recap root leads with the Measured block above Position; each figure is a bordered card, colour-gated, monochrome-visible; the marker replaces the rail so a selected row keeps its text column | unit + golden | `go test ./internal/render/ -count=1` + `go test ./internal/tui/ -run 'TestRecapMeasuredPosition\|TestProvenanceMarkers\|TestRecapRenderIsClockFree\|TestGoldenRecapMeasured$' -count=1` | ✅ | ✅ green |
| 05-11-T2 | 05-11 | G3 | KPI-02, KPI-04, KPI-05 | — | The run figures join the card grammar with their method, age and failure clauses; run selectability and the accepted marker-less provenance survive | unit + golden + integration | `go test ./internal/tui/ -count=1` + `go test ./test/... -count=1 -timeout 600s` | ✅ | ✅ green |
| 05-11-T3 | 05-11 | G3 | KPI-02, KPI-06 | Oversized figures/clauses overflowing a frame at the narrow tier | Every KPI frame at 80x24/45x24/30x10 is exactly pane height with no row over its width and zero ESC under monochrome; no horizontal pan; card tail aligns on follow | unit + golden | `go test ./internal/tui/ -run 'TestRecapRootReachability\|TestRecapNoPan\|TestRecapWrapFollow\|TestRecapCursorFollow\|TestRecapKPIRules\|TestRecapKPILevels\|TestGoldenRecap' -count=1` | ✅ | ✅ green |
| 05-12-T1 | 05-12 | G4 | KPI-02, KPI-04, KPI-05, KPI-06 | A bad join truncating or hiding right-column content | At ≥60 cells the root folds into two columns (KPI block then Phases left; Position then Attention right) with wrap-before-join; the six 80x24 band goldens regenerate, the band-free canaries stay byte-identical | unit + golden | `go test ./internal/tui/ -run 'TestJoinColumns' -count=1` + `go test ./internal/tui/ -run 'TestGoldenRecapRoot\|TestGoldenRecapMeasured$\|TestRecapKPIAnnotation\|TestRecapKPIRules\|TestRecapKPILevels\|TestTornKeepsLastGood' -count=1` | ✅ | ✅ green |
| 05-12-T2 | 05-12 | G4 | KPI-04, KPI-06 | SGR bytes miscounted as cells misaligning columns under colour | Joined rows measure one wrapped row each; every row within the pane; strip parity holds at 80x24; the marker preserves a selected row's column and id | unit + golden | `go test ./internal/tui/ -run 'TestGoldenColourOverlay\|TestRecapMeasuredPosition\|TestRecapRootReachability\|TestProvenanceMarkers' -count=1` | ✅ | ✅ green |
| 05-12-T3 | 05-12 | G4 | KPI-02, KPI-06 | A degenerate narrow pane triggering a two-column layout that cannot fit | The threshold is one clean boundary — two columns at it, the stacked order below — and the 45x24/30x10 frames stay byte-identical to 05-11 | unit + golden + integration | `go test ./internal/tui/ -run 'TestGoldenRecapMeasured$\|TestRecapRootReachability\|TestRecapNoPan' -count=1` + `go test ./test/... -count=1 -timeout 600s` | ✅ | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `internal/measured/` — the value types, config loader, exclusion chain, language resolver, LOC walk, classifier and runner all land fresh
- [x] `internal/git/head_tree.go`, `internal/git/blobs.go`, `internal/git/status.go` — the three traversals and their fixtures
- [x] `internal/tui/measuredstate.go` — measured state, epochs and `tea.Msg` plumbing
- [x] `internal/tui/soak_test.go` — the ROBUST-02 instrumented soak (`runtime.NumGoroutine` + `os.ReadDir("/dev/fd")`)
- [x] A test-repo fixture builder richer than `test/harness_test.go`'s `newTempRepo`: staged/unstaged/rename/untracked-directory/conflict states and a `vendor/` + `*.min.js` + generated-marker tree
- [x] `go.mod`/`go.sum` — the one-time gocloc fetch, followed by a `GOPROXY=off` build check
- [x] Config fixtures for all three D-03 shapes: no file, a file with only `build`, a file with both

*No test framework install needed — stdlib `testing` throughout.*

---

## Manual-Only Verifications

No UI-SPEC exists for Phase 5; legibility/product calls (the measured line's register in a narrow pane, the build-output page composition, the trust statement's placement) are routed to the phase UAT. The geometry, copy and arithmetic beneath each are pinned by the automated rows above.

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| The measured line (values, provenance marker, staleness age) reads well at 45/30 columns in a real herdr pane | KPI-06 | Product/legibility call that bytes cannot settle | Run the TUI in a narrow pane with a warm measured cache and inspect the footer/status line |
| The build-output page — bounded head, truncation notice, classification wording | KPI-05 | Product judgement on wording and register | Press the build key, let the command run, open the page, confirm the truncation is self-describing |
| The failure statements a refused configuration and a failed refresh raise read as consequences, not as raw errors | KPI-04, KPI-05 | Product/wording judgement added by gap closure (A-05-18/A-05-19) | With a malformed `.efx-next.yaml` in place, open the recap and confirm the fixed line names the file and the remedy, and that the report still renders beneath it |

---

## Validation Audit 2026-09-15

| Metric | Count |
|--------|-------|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 3 (manual-only, above) |
| Vacuous seeded commands corrected | 0 (all 14 seeded `-run` filters confirmed to match a real test) |
| Requirements audited | 5 (KPI-02, KPI-04, KPI-05, KPI-06, ROBUST-02) |
| Automated rows verified green | 32 |
| Gap-closure tasks re-verified | 9 (05-08 ×3, 05-09 ×3, 05-10 ×3) |

**Method.** All 14 seeded commands from the pre-execution map were re-run against the shipped
suite and confirmed green; each named test was then confirmed to exist on disk, because a
`-run` filter that matches zero tests exits 0 and would have proved nothing. The two seeded
rows marked `partial — extend` were checked for their extensions by reading the test bodies:
`TestRecapJSONDivergence` carries the byte-identity assertions across a dirty tree and a moved
HEAD (D-13), and `TestReadOnly` carries the `recap measured` and `configured command run`
rounds. The full suite (`go test ./... -count=1`) ran green after each gap-closure wave.

## Validation Audit 2026-09-15 (gap closure G-05-1)

| Metric | Count |
|--------|-------|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 0 |
| Requirements audited | 5 (KPI-02, KPI-04, KPI-05, KPI-06, ROBUST-02) |
| Gap-closure tasks re-verified | 6 (05-11 ×3, 05-12 ×3) |

**Method.** The two UAT gap-closure plans (05-11, 05-12) landed presentation and layout
changes with no new requirement: every behavior they touch was already claimed by
KPI-02/04/05/06. Their six `<automated>` verify commands were re-run against the shipped
suite and came back green, and each named test was confirmed to exist on disk via
`go test -list` — a `-run` filter matching zero tests also exits 0, so existence is
checked rather than inferred from the exit code. `TestJoinColumns`, `TestBox` and
`TestPadCells` are the new named tests; the remaining filters resolve to gates the
phase already carried, re-anchored to the card and joined-frame shapes. The full suite
(`go test ./... -count=1`) plus the integration package (`./test/...`) ran green after
both waves.

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 150s (measured 82 s / 84 s)
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** validated 2026-09-15
