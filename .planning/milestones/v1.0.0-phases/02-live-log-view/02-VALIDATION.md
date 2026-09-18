---
phase: "02"
slug: "live-log-view"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-09-13"
validated: "2026-09-14"
---

# Phase 02 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.
>
> Seeded by `plan-phase` from `02-RESEARCH.md` § Validation Architecture. The
> per-task map below is populated after execution by `/gsd-validate-phase 02`.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go stdlib `testing` (project convention; no third-party assertion lib) |
| **Config file** | none — `go.mod` / `go.sum` only; no CI, no Makefile |
| **Quick run command** | `go test ./internal/tui/... -count=1` |
| **Full suite command** | `go test ./... -count=1 && go vet ./...` |
| **Estimated runtime** | ~95 s full suite (measured 2026-09-14: internal ~25 s, `test/` ~67 s); `internal/tui` quick run ~2 s |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/tui/... -count=1`
- **After every plan wave:** Run `go test ./... -count=1 && go vet ./...`
- **Before `/gsd-verify-work`:** Full suite must be green, plus the manual UAT items below
- **Max feedback latency:** ~95 s

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 01-1 | 02-01 | 1 | CLI-01 | T-02-01,02,03,06 | Sanitized row assembly; alt-screen lifecycle; follower closed on every exit; non-TTY refusal before any git fork | unit + refusal contract | `go build ./... && go vet ./... && go test ./internal/tui/... ./internal/render/... -count=1` | ✅ | ✅ green |
| 01-2 | 02-01 | 1 | CLI-01 | T-02-04,05 | Byte-stable `render()`; guard precedes every branch; only fixed literals render | golden-frame | `go test ./internal/tui/ -run 'TestGolden\|TestGuard\|TestWindowMsg\|TestBanner' -count=1 -v` | ✅ | ✅ green |
| 01-3 | 02-01 | 1 | CLI-01, ROBUST-01 | T-02-02,04 | Terminal restored after SIGINT/panic; fixed banner literals only (no raw error text in the frame) | unit + PTY integration | `go test ./test/ -run 'TestTUINonTTYRefusal\|TestTerminalRestore' -count=1 -v` | ✅ | ✅ green |
| 02-1 | 02-02 | 1 | LOG-10 | T-02-07,08,11 | Query never reaches git argv as a flag; bounded extraction budget | unit | `go test ./internal/git/ -run 'TestSearchArgs\|TestSearch' -count=1 -v` | ✅ | ✅ green |
| 02-2 | 02-02 | 1 | LOG-10 | T-02-09,11 | Race-free query/budget mutation (race detector); bounded grow budget | unit (−race) | `go test ./internal/follow/ -run 'TestSetLimit\|TestForceRefresh\|TestQuerySelects\|TestEmptyFilter' -race -count=1 -v` | ✅ | ✅ green |
| 02-3 | 02-02 | 1 | LOG-10 | T-02-10,11 | Graph alphabet asserted at the parse boundary after the repair | unit | `go test ./internal/log/ -run 'TestGraphPrefix\|TestParseWindow\|TestSplitLine' -count=1 -v` | ✅ | ✅ green |
| 03-1 | 02-03 | 2 | LOG-04 | T-02-15 | Cursor indexes commits, not rows — raccord rows unreachable; rows only from the sanitized model | unit | `go test ./internal/tui/ -run 'TestBuildRows\|TestRowMapping\|TestMoveCursor\|TestPageSize\|TestRowSetEmpty' -count=1 -v` | ✅ | ✅ green |
| 03-2 | 02-03 | 2 | LOG-03 | T-02-12,14 | Bounded fill budget; degenerate sizes clamped by the floor | unit | `go test ./internal/tui/ -run 'TestPaneRows\|TestInitialBudget\|TestGrownBudget\|TestNeedsFilling\|TestPrepended\|TestReanchor' -count=1 -v` | ✅ | ✅ green |
| 03-3 | 02-03 | 2 | LOG-03, LOG-04 | T-02-13,14,16 | Refresh never issued inline in `Update`; no git error string in the frame | unit + golden | `go test ./internal/tui/ -run 'TestCursor\|TestPage\|TestAutoLoad\|TestLoadInFlight\|TestRootReached\|TestResizeRefill\|TestCursorAnchor\|TestHeadJump\|TestStatusRow\|TestSpinner' -count=1 -v` | ✅ | ✅ green |
| 04-1 | 02-04 | 3 | LOG-05, LOG-06 | T-02-17,18 | No escape byte in the pinned gutter; pad length proven by the pan-reachability proof | unit | `go test ./internal/tui/ -run 'TestGutter\|TestPadContent\|TestPanReachability\|TestTier' -count=1 -v` | ✅ | ✅ green |
| 04-2 | 02-04 | 3 | LOG-05, LOG-06 | T-02-18,21 | Truthful `[<]N/M[>]` counter; bounded work per keypress | unit + golden | `go test ./internal/tui/ -run 'TestPanKeys\|TestPanCounter\|TestGutterPinned\|TestFooterZones\|TestGolden' -count=1 -v` | ✅ | ✅ green |
| 04-3 | 02-04 | 3 | LOG-07 | T-02-19,20 | Footer never wraps the frame; tier collapse cannot silently lose a field | unit + golden | `go test ./internal/tui/ -run 'TestTier\|TestHintLadder\|TestFooterFits\|TestGolden' -count=1 -v` | ✅ | ✅ green |
| 05-1 | 02-05 | 4 | LOG-08 | T-02-22,24 | Frame-stable frozen band across a prepend; dead watcher signalled, never stale-silent | unit | `go test ./internal/tui/ -run 'TestFollowTop\|TestFrozen\|TestNewCount\|TestClearCounter\|TestJumpToNew' -count=1 -v` | ✅ | ✅ green |
| 05-2 | 02-05 | 4 | LOG-09 | T-02-22 | Label-only ticker keeps `View()` byte-stable between windows | unit | `go test ./internal/render/ -run 'TestAgeLabel\|TestRelativeAuthorDate' -count=1 -v && go test ./internal/tui/ -run 'TestLabelTick\|TestRefreshLabels' -count=1 -v` | ✅ | ✅ green |
| 05-3 | 02-05 | 4 | LOG-08 | T-02-23,25,26 | Fixed literals in banner; rebuild leaves no goroutine/fd leak; no rebuild inline in `Update` | unit + integration | `go test ./internal/tui/ -run 'TestBanner\|TestDegraded\|TestReducedCoverage\|TestRetryRebuild\|TestBannerWidth' -count=1 -v` | ✅ | ✅ green |
| 06-1 | 02-06 | 5 | LOG-10 | T-02-27,28 | Grammar rejects flag-shaped input; bounded match cost | unit | `go test ./internal/tui/ -run 'TestParseQuery\|TestFitMarker' -count=1 -v` | ✅ | ✅ green |
| 06-2 | 02-06 | 5 | LOG-10 | T-02-30,31 | Hostile query never renders escapes into the prompt line or footer marker; no traversal per keystroke | unit + golden | `go test ./internal/tui/ -run 'TestPrompt\|TestFilterMarker\|TestZeroMatch\|TestEscSemantics\|TestSearchInFlight\|TestGolden' -count=1 -v` | ✅ | ✅ green |
| 06-3 | 02-06 | 5 | LOG-11 | T-02-29 | OSC 52 emits only the selected hash, on explicit keypress; confirmation string fixed | unit | `go test ./internal/tui/ -run 'TestCopyHash\|TestCopyCleared' -count=1 -v` | ✅ | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky — every row audited 2026-09-14 against the green full suite; commands run from the repo root.*

---

## Wave 0 Requirements

- [x] `internal/tui/` package skeleton + `model_test.go` — exists; exit-mapping and byte-stability coverage present
- [x] A **golden-frame harness**: 8 committed fixtures (`live-log-80x24`, `live-log-24x4`, `compact-30x10`, `compact-44x20`, `full-45x24`, `guard-20x3`, `guard-10x2`, `search-zero-matches`), regenerated via the `-update` flag; guard and compact backstop rows asserted
- [x] A PTY helper in `test/` — `test/tui_pty_test.go` drives terminal restore via `/usr/bin/script`
- [x] Framework install: none needed — stdlib `testing` already in use
- [x] `go get` of the four modules — pinned in `go.mod` (`bubbletea v2.0.9`, `bubbles v2.2.1`, `lipgloss v2.0.5`, `x/ansi v0.11.7`); `GOPROXY=off` build passes

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions | Status |
|----------|-------------|------------|-------------------|--------|
| OSC 52 hash copy lands on the real clipboard | LOG-11 | Silent-failure modes are environment-specific and cannot be asserted in CI; the automated test asserts the escape sequence is emitted | In the user's real terminal (herdr pane): press `y` on a selected commit, paste into an editor, confirm the full hash + visible confirmation shown | ✅ Verified 2026-09-14 — 02-UAT test 1 passed (full 40-char HEAD hash pasted; `copied b37fc3c` in frame) |
| Real-pane layout at 45–80 and 24×4 columns | LOG-07 | Golden frames at synthetic sizes cover the arithmetic; readability in an actual herdr pane is an aesthetic judgment | Open `efx-next` in herdr panes at ~80, ~45, ~30, and 24×4 columns; confirm tiers, guard message below floor, no artefacts | ✅ Verified 2026-09-14 — 02-UAT test 2 passed |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency: full suite measured ~95 s on 2026-09-14 (per-task quick tier ~2 s remains the every-commit command)
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** validated (2026-09-14)

---

## Validation Audit 2026-09-14

| Metric | Count |
|--------|-------|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 0 |

Audit evidence: all 18 tasks' `<automated>` commands resolve to existing, behavior-targeting tests; `go test ./... -count=1` green (7 packages, ~92 s); `go test ./internal/tui/... -race` green; `go vet ./...` clean; 8 golden fixtures present with the guard/compact backstop greps matching; both Manual-Only items closed by the 02-UAT session of 2026-09-14.

---

## Validation Audit 2026-09-14 (re-audit)

| Metric | Count |
|--------|-------|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 0 |

Re-audit evidence (during the phase-2 post-execution pipeline refresh; docs-only diff since the first audit): no Go/module/fixture drift since the verified revision — `git diff 78afd5b..HEAD -- '*.go' 'go.mod' 'go.sum' 'internal/tui/testdata/*'` is empty; `go build ./...` and `go vet ./...` exit 0; `go test ./... -count=1` green across all 7 packages (follow 12.9 s, git 5.3 s, log 0.15 s, render 0.38 s, tui 0.63 s, watch 2.6 s, test 66.8 s); every test function named in the Per-Task Map confirmed present via `go test -list '.*'` in the six packages; 8 golden fixtures on disk; module pins unchanged (bubbletea v2.0.9, bubbles v2.2.1, lipgloss v2.0.5, x/ansi v0.11.7); the two Manual-Only rows remain closed by the 02-UAT session. No new gaps; no test files added by this audit.
