---
phase: 04-recap-dashboard-derived-kpis
fixed_at: 2026-09-14T18:29:00Z
review_path: /Users/lmarques/Dev/efx-next/.planning/phases/04-recap-dashboard-derived-kpis/04-REVIEW.md
iteration: 1
findings_in_scope: 2
fixed: 2
skipped: 0
status: all_fixed
---

# Phase 4: Code Review Fix Report

**Fixed at:** 2026-09-14T18:29:00Z
**Source review:** /Users/lmarques/Dev/efx-next/.planning/phases/04-recap-dashboard-derived-kpis/04-REVIEW.md
**Iteration:** 1

**Summary:**
- Findings in scope: 2 (CR-01, WR-01 — the user restricted this run to the critical and warning findings)
- Fixed: 2
- Skipped: 0
- Intentionally out of scope: IN-01, IN-02, IN-03 (Info findings left open by explicit user decision, not outstanding work for this run)

## Fixed Issues

### CR-01: The plan page's coverage line counts a `blocked` summary as covered, contradicting the phase and project coverage figures

**Files modified:** `internal/gsd/model.go`, `internal/gsd/phase.go`, `internal/gsd/phase_test.go`, `internal/tui/recap.go`, `internal/tui/recap_test.go`
**Commit:** 0814351
**Commit status:** fixed: requires human verification (the fix changes a counting condition — Tier 1/2 verification cannot prove the semantic intent; the regression test below is the evidence that the new condition is the intended one)
**Applied fix:** The counted verdict is now a published model fact instead of a re-derivation in the view:

- `gsd.Plan` gains `SummaryCounted bool` (documented: it is deliberately not `Summary != nil`; a plan whose only paired summary is `blocked` still pairs while counting as unsummarized).
- `pairSummaries` (`internal/gsd/phase.go`) sets `p.Plans[i].SummaryCounted = countable` at the same spot it increments `matched`/`SummaryCount`, so the per-plan verdict and the count can never come from two derivations; its doc comment states the publication.
- `recapPlanCoverage` (`internal/tui/recap.go`) now reads `!plan.SummaryCounted` instead of `plan.Summary == nil`, so a blocked summary renders `coverage: 0/1 plan` in agreement with the phase line (`coverage 0% (0/1 plans)`) and the project totals.

**Regression tests added (both fail against the pre-fix code, verified by temporary revert):**
- `internal/gsd/phase_test.go`, `TestBlockedSummaryIsNotCountable`: asserts `SummaryCounted == false` for the blocked plan and `true` for the halted one — the published fact at the spot the count is made.
- `internal/tui/recap_test.go`, new `TestRecapPlanPage` leg "a blocked summary pairs but is not counted": copies the existing fixture (`recapFixtureRoot`), writes one `02-01-SUMMARY.md` with `status: blocked` into the copy, parses it with the real `gsd.Parse`, drives the model through the existing harness (`renderRecapModel` + `enterFixturePlan`), and asserts the plan page shows `status: planned` together with `coverage: 0/1 plan` and the paired summary block (`status: blocked`), never `1/1`; then ascends with Esc and asserts the phase page says `coverage 0% (0/1 plans)` — the adjacent-level agreement the defect broke. The shared fixture on disk is untouched, so no golden changed.
- `planPageFixture` in `internal/tui/recap_test.go` was updated to set `SummaryCounted: true` on its hand-built complete summary, since a hand-built pair must carry the same published fact a parse sets.

### WR-01: A failed watcher registration leaves the recap body reading `loading...` indefinitely, with no parse in flight

**Files modified:** `internal/tui/model.go`, `internal/tui/live_test.go`
**Commit:** 6786761
**Commit status:** fixed: requires human verification (state-handling change; the regression test below is the evidence the states are now the intended ones)
**Applied fix:** The `planningWatchErrMsg` handler in `internal/tui/model.go` now mirrors the parse-error rule (D-15) on both sides of the registration verdict:

- non-nil error: `m.recap.failed = !m.recap.valid` — the body names the failure instead of claiming `loading...`; a model already on screen keeps its band (the failed line is only consulted without one).
- nil error (a registration that covered the set): `m.planningErr`/`m.planningDegraded` clear as before, and `m.recap.failed = false` when there is still no model — the opening parse is now genuinely in flight, so `loading...` is true again. `recapLoadError` is no longer unreachable for this failure class.

**Regression test added (fails against the pre-fix code, verified by temporary revert):** `internal/tui/live_test.go`, new `TestPlanningBanner` leg "a registration failure is named in the body, not a parse that is not running": a constructor stub that refuses registration is driven through the real entry path (`Tab` → the returned source command → its message through `Update`); asserts the body (and the rendered frame) carries `recapLoadError` and not `loadingLabel`; then `r` rebuilds the source through the success path and asserts the banner clears, the body returns to `loading...`, and landing the opening parse publishes the model.

## Skipped Issues

None.

## Intentionally Out of Scope (Info findings, left open by user decision)

### IN-01: A planless phase's page prints `coverage 100% (0/0 plans)` directly above `no plans in this phase`

Not fixed in this run. The zero-plan 100 is deliberate and pinned; the product question of suppressing the line at the phase level is left to the maintainer.

### IN-02: The debounce lower-bound assertion in the source test is wall-clock from the test goroutine

Not fixed in this run. No test was weakened; the timing assertion remains as reviewed.

### IN-03: `Phase.Unsummarized` and `Phase.OrphanSummaries` are populated but no production surface consumes them

Not fixed in this run. No code change is required for v1 per the review's own Fix note; the reservation/exposure decision is left to the maintainer.

---

## Verification

**Where verification ran:** the fixes were applied and committed inside an isolated git worktree (`/Users/lmarques/Dev/efx-next/.claude/worktrees/rf-04-9043-1789410142`, branch `gsd-reviewfix/04-9043`), off the phase branch `gsd/phase-03-gsd-parser-headless` at `c45bc9a`. Gates were re-run in the main checkout after the fast-forward, since the worktree is not the normal execution environment.

- `GOPROXY=off go build ./...` — pass (worktree and main checkout).
- `GOPROXY=off go vet ./internal/gsd/... ./internal/tui/...` — pass; `gofmt -l internal/` — clean.
- `GOPROXY=off go test ./internal/gsd/... ./internal/tui/... ./internal/render/... -count=1` — pass.
- `GOPROXY=off go test ./... -count=1` — pass except `TestRecapCurrentRepository` (`test/live_tree_test.go`), which fails **only inside the linked worktree**: the CLI resolves the project root to `<main-repo>/.git/worktrees`, so `hasPlanning` is false there. The same test passes on the pristine main checkout at the same commit, and this fix touches neither the CLI nor root resolution — worktree-environment artifact, not a regression. Re-confirmed green in the main checkout after the fast-forward (see below).
- Each new regression test was run against a temporary revert of its fix and failed on the intended assertions (`coverage: 1/1 plan` / the body left at `loading...`), then passed with the fix restored. No `TEMP-REVERT` marker remains.
- No goldens were regenerated: the CR-01 fixture change is written into a per-test copy of the fixture, and the WR-01 change only affects the failure state, whose frame is built in-process.

---

_Fixed: 2026-09-14T18:29:00Z_
_Fixer: Claude (gsd-code-fixer)_
_Iteration: 1_
