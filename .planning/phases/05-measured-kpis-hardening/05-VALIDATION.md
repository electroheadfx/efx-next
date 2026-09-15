---
phase: "5"
slug: "measured-kpis-hardening"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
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
| **Estimated runtime** | ~150 s full suite (Phase 4 measured ~110 s; the soak run adds its own `-timeout 120s` bound) |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/git/... ./internal/measured/... ./internal/tui/... -count=1` (no binary build, no PTY)
- **After every plan wave:** Run `go test ./... -count=1` (pulls in `test/`, the PTY paths and the read-only round)
- **Before `/gsd-verify-work`:** Full suite must be green, plus the soak run explicitly (`go test ./internal/tui/ -run TestSoakLeakFree -count=1`) so a cached PASS cannot stand in for a real one
- **Max feedback latency:** ~150 s

---

## Per-Task Verification Map

Seeded at requirement level from `05-RESEARCH.md` § Phase Requirements → Test Map.
Exact Task IDs / Plan / Wave are filled by the post-execution validation audit.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| seed | — | W0 | KPI-02 | — | LOC counts HEAD blobs, excludes vendor/generated/minified, cached by HEAD sha | unit + integration | `go test ./internal/measured/ -run TestLocExclusions -count=1` (temp-repo fixture, HEAD-blob walk) | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | KPI-02 | — | LOC runs off the UI thread and never blocks a frame | unit | `go test ./internal/tui/ -run TestMeasuredNeverBlocksUpdate -count=1` (assert `Update` performs no I/O via the runner/cache seams) | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | KPI-04 | — | modified/untracked/conflicts follow D-11 exactly (dedup by path; a directory counts once; renames count once) | unit | `go test ./internal/git/ -run TestStatusCounts -count=1` against a temp repo with staged/unstaged/rename/untracked-dir/conflict fixtures | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | KPI-04 | — | Refresh on the HEAD fingerprint gate, on recap entry and on `r` — never on a timer | unit | `go test ./internal/tui/ -run TestGitStateRefreshTriggers -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | KPI-05 | — | Absent config ⇒ bindings absent from the ladder, the overlay and the section (D-03) | unit | `go test ./internal/tui/ -run TestNoConfigNoFeature -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | KPI-05 | Unbounded memory from runaway build | Non-blocking, timeout, bounded output, process-group kill on quit | unit + integration | `go test ./internal/measured/ -run TestRunnerTimeoutKillsGroup -count=1` (spawns a shell that spawns a child; asserts `kill(-pgid,0)==ESRCH` after the run) | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | KPI-05 | OSC/escape injection from output | Last-run time and classification method render on the measured line (D-09); captured output sanitized at the parse boundary | unit + golden | `go test ./internal/tui/ -run TestMeasuredLineShape -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | KPI-06 | — | Derived vs measured are distinguishable; measured values carry an age | unit | `go test ./internal/tui/ -run TestProvenanceMarkers -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | KPI-06 | — | An age label never makes two consecutive renders of an unchanged model differ | unit | `go test ./internal/tui/ -run TestRecapRenderIsClockFree -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | — | KPI-06 (D-13) | — | Measured values stay out of `recap --json` and the text mirror | contract | `go test ./test/ -run TestRecapJSONDivergence -count=1` (existing) + a new byte-stability assertion | partial — extend | ⬜ pending |
| seed | — | W0 | ROBUST-02 | Orphaned build process after quit | Goroutines and fds return to baseline across commits, view switches and command runs, watcher still firing | soak (in-process) | `go test ./internal/tui/ -run TestSoakLeakFree -timeout 120s -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | W0 | ROBUST-02 | — | No orphan after quit (`Setpgid` + group SIGKILL bounded by `WaitDelay`) | integration | `go test ./internal/measured/ -run TestRunnerNoOrphanOnClose -count=1` | ❌ Wave 0 | ⬜ pending |
| seed | — | — | D-13/KPI-02 | `git status` mutating the repo | The HEAD-blob walk and the new `git status` are read-only (index untouched, no locks) | integration | `go test ./test/ -run TestReadOnly -count=1` (existing round) — extend with a build/test run and a measured refresh | partial — extend | ⬜ pending |
| seed | — | — | Guard T-04-22 | — | Reserved measured-KPI position renders nothing until wired | unit | `go test ./internal/tui/ -run TestRecapMeasuredPosition -count=1` | ✅ exists — **must be rewritten, not deleted** (CONTEXT code_context) | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/measured/` — the value types, config loader, exclusion chain, language resolver, LOC walk, classifier and runner all land fresh
- [ ] `internal/git/head_tree.go`, `internal/git/blobs.go`, `internal/git/status.go` — the three traversals and their fixtures
- [ ] `internal/tui/measuredstate.go` — measured state, epochs and `tea.Msg` plumbing
- [ ] `internal/tui/soak_test.go` — the ROBUST-02 instrumented soak (`runtime.NumGoroutine` + `os.ReadDir("/dev/fd")`)
- [ ] A test-repo fixture builder richer than `test/harness_test.go`'s `newTempRepo`: staged/unstaged/rename/untracked-directory/conflict states and a `vendor/` + `*.min.js` + generated-marker tree
- [ ] `go.mod`/`go.sum` — the one-time gocloc fetch, followed by a `GOPROXY=off` build check
- [ ] Config fixtures for all three D-03 shapes: no file, a file with only `build`, a file with both

*No test framework install needed — stdlib `testing` throughout.*

---

## Manual-Only Verifications

No UI-SPEC exists for Phase 5; legibility/product calls (the measured line's register in a narrow pane, the build-output page composition, the trust statement's placement) are routed to the phase UAT. The geometry, copy and arithmetic beneath each are pinned by the automated rows above.

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| The measured line (values, provenance marker, staleness age) reads well at 45/30 columns in a real herdr pane | KPI-06 | Product/legibility call that bytes cannot settle | Run the TUI in a narrow pane with a warm measured cache and inspect the footer/status line |
| The build-output page — bounded head, truncation notice, classification wording | KPI-05 | Product judgement on wording and register | Press the build key, let the command run, open the page, confirm the truncation is self-describing |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 150s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
