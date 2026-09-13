---
phase: "02"
slug: "live-log-view"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-09-13"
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
| **Estimated runtime** | ~80 s full suite (Phase 1 baseline: internal ~16 s, `test/` ~63 s); `internal/tui` quick run a few seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/tui/... -count=1`
- **After every plan wave:** Run `go test ./... -count=1 && go vet ./...`
- **Before `/gsd-verify-work`:** Full suite must be green, plus the manual UAT items below
- **Max feedback latency:** ~80 s

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| *(populated post-execution by `/gsd-validate-phase`)* | | | | | | | | | |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/tui/` package skeleton + `model_test.go` — the package does not exist yet
- [ ] A **golden-frame harness**: render `View()` at synthetic sizes and diff against committed
      fixtures. Primary verification tool for LOG-05/06/07 and the UI-SPEC's flagged
      `🧪 backstop` rows (guard view at 20×3 and 10×2; compact tier at 24×4, 30×10, 44×20).
      **The backstop rows require these tests to exist or verify-time returns
      `insufficient_spec` / `human_needed` — build the harness in Wave 0, not later.**
- [ ] A PTY helper in `test/` for the two tests that genuinely need a terminal (non-TTY refusal is
      the *pipe* case and needs none; terminal restore after SIGINT/panic does). Prefer
      `/usr/bin/script`; `creack/pty` is the gated alternative.
- [ ] Framework install: none — stdlib `testing` is already in use across the repo.
- [ ] `go get` of the four modules (Wave 0, offline-safe; see RESEARCH.md Environment Availability)

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| OSC 52 hash copy lands on the real clipboard | LOG-11 | Silent-failure modes are environment-specific and cannot be asserted in CI; the automated test asserts the escape sequence is emitted | In the user's real terminal (herdr pane): press `y` on a selected commit, paste into an editor, confirm the full hash + visible confirmation shown |
| Real-pane layout at 45–80 and 24×4 columns | LOG-07 | Golden frames at synthetic sizes cover the arithmetic; readability in an actual herdr pane is an aesthetic judgment | Open `efx-next` in herdr panes at ~80, ~45, ~30, and 24×4 columns; confirm tiers, guard message below floor, no artefacts |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 80s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
