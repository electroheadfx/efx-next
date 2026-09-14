---
phase: 04-recap-dashboard-derived-kpis
reviewed: 2026-09-14T18:21:11Z
depth: standard
files_reviewed: 42
files_reviewed_list:
  - cmd/efx-next/main.go
  - internal/gsd/gsd.go
  - internal/gsd/metrics.go
  - internal/gsd/metrics_test.go
  - internal/gsd/model.go
  - internal/gsd/phase.go
  - internal/render/recap.go
  - internal/render/recap_test.go
  - internal/render/recap_text.go
  - internal/render/recap_text_test.go
  - internal/tui/golden_test.go
  - internal/tui/keys.go
  - internal/tui/live.go
  - internal/tui/live_test.go
  - internal/tui/model.go
  - internal/tui/model_test.go
  - internal/tui/recap.go
  - internal/tui/recap_test.go
  - internal/tui/recapsource.go
  - internal/tui/recapsource_test.go
  - internal/tui/view.go
  - internal/tui/view_test.go
  - internal/tui/testdata/golden-recap-empty-80x24.golden
  - internal/tui/testdata/golden-recap-kpi-clear-80x24.golden
  - internal/tui/testdata/golden-recap-kpi-phase-45x24.golden
  - internal/tui/testdata/golden-recap-phase-80x24.golden
  - internal/tui/testdata/golden-recap-plan-80x24.golden
  - internal/tui/testdata/golden-recap-root-80x24.golden
  - internal/tui/testdata/golden-recap-stale-80x24.golden
  - internal/tui/testdata/golden-recap-updating-80x24.golden
  - internal/tui/testdata/live-log-80x24.golden
  - internal/tui/testdata/search-zero-matches.golden
  - internal/tui/testdata/planning-fixture/ROADMAP.md
  - internal/tui/testdata/planning-fixture/STATE.md
  - internal/tui/testdata/planning-fixture/phases/01-fixture-diverging/01-01-PLAN.md
  - internal/tui/testdata/planning-fixture/phases/02-fixture-phase/02-01-PLAN.md
  - internal/tui/testdata/planning-fixture/phases/02-fixture-phase/02-UAT.md
  - internal/tui/testdata/planning-fixture/phases/02-fixture-phase/02-VERIFICATION.md
  - test/cli_contract_test.go
  - test/live_tree_test.go
  - test/recap_pty_test.go
  - test/tui_pty_test.go
findings:
  critical: 1
  warning: 1
  info: 3
  total: 5
status: issues_found
---

# Phase 4: Code Review Report

**Reviewed:** 2026-09-14T18:21:11Z
**Depth:** standard
**Files Reviewed:** 42
**Status:** issues_found

## Summary

Phase 4 was reviewed at standard depth: the derived-KPI model (`internal/gsd`), the two presenters (`internal/render` recap text and JSON envelope), the recap TUI (`internal/tui` recap view, planning source, view/footer composition), the CLI entry, the frozen goldens and the planning fixture, and the phase's test files. The architecture holds up under tracing: the coverage percentage is derived once in `coverageOf` and never re-divided by a presenter; the divergence rule reads only artifact-derived numbers and declared counters, never `Phase.Status`; the planning source is event-armed with no timer on a quiet tree; the viewport wrap arithmetic in `recapWrappedHeights`/`recapBodyWidth` was proven byte-identical to bubbles v2.2.1's own `calculateLine`/`maxWidth`; epoch guards retire every planning message from a superseded or left source before it can touch state; `recapPlanCoverage` is the one place the recap re-derives a fact the model already settled, and it gets it wrong (CR-01). One warning covers a failure state that leaves the body saying `loading...` forever (WR-01), and three info items cover a zero-plan figure contradiction (IN-01), a wall-clock test assertion (IN-02), and model state with no production consumer (IN-03). The goldens match their tests on disk; no read-only, zero-polling, or mouse-capture violation was found.

## Critical Issues

### CR-01: The plan page's coverage line counts a `blocked` summary as covered, contradicting the phase and project coverage figures

**File:** `internal/tui/recap.go:1142-1147` (call site `internal/tui/recap.go:1115`)
**Issue:** `recapPlanCoverage` returns `1/1 plan` whenever `plan.Summary != nil`, equating "has a summary file" with "counted in coverage". The model does not equate them. `internal/gsd/phase.go:402` pairs a summary unconditionally (`p.Plans[i].Summary = candidates[0]`) for any stem match, but `internal/gsd/phase.go:403-413` increments the matched count only when some candidate is countable, and `isCountableSummary` (`internal/gsd/phase.go:429-431`) defines countable as "not `blocked`". `p.SummaryCount = matched` (`internal/gsd/phase.go:421`) is what `RecomputeTotals` turns into the phase and project `Coverage` (`internal/gsd/model.go:438`, `internal/gsd/metrics.go:39-47`). The `Summary` field's own documentation states nil-ness means "no summary file of that stem exists anywhere in the phase" (`internal/gsd/model.go:236-238`) — existence, not countability. `derivePlanStatus` (`internal/gsd/phase.go:461-475`) independently returns `planned` for a plan whose summary is `blocked`.

Consequence, on a phase holding one plan whose paired summary carries `status: blocked`: the plan page renders `status: planned` (`internal/tui/recap.go:1030`) directly above `coverage: 1/1 plan` (`internal/tui/recap.go:1115`), while the phase page one level up renders `coverage 0% (0/1 plans)` (`internal/tui/recap.go:874` via `recapCoverageLine`, `internal/tui/recap.go:1306-1308`) and the root totals count the same plan as unsummarized. The plan is also absent from `Unsummarized` (`internal/gsd/phase.go:397-400` appends only when no candidate exists), so no surface names it as the uncounted plan. This is the one number the dashboard exists to report and it disagrees with itself between adjacent levels on a real artifact state (`blocked` summaries are a recognized producer state — the port at `internal/gsd/phase.go:437-439` exists specifically because the corpus contains them).

**Fix:** Publish the counted fact from `internal/gsd` at the same spot the count is made, and render it:

```go
// internal/gsd/phase.go, in pairSummaries, replacing the local-only bookkeeping:
p.Plans[i].Summary = candidates[0]
p.Plans[i].SummaryCounted = false
for _, c := range candidates {
    claimed[c] = true
    if isCountableSummary(c.Status) {
        p.Plans[i].SummaryCounted = true
    }
}
if p.Plans[i].SummaryCounted {
    matched++
}
```

```go
// internal/tui/recap.go
func recapPlanCoverage(plan gsd.Plan) string {
    if !plan.SummaryCounted {
        return "0/1 plan"
    }
    return "1/1 plan"
}
```

(An exported `gsd.IsCountableSummary` consulted by the view would also work but re-runs the blocked-status normalization rule in the view, which is the drift D-12 is meant to prevent; publishing the settled fact is the better shape.) Add a blocked-summary case to `TestRecapPlanPage` (`internal/tui/recap_test.go` around 2140-2300 currently pins only present/absent summary) asserting `coverage: 0/1 plan` together with `status: planned`. No file named `*-SUMMARY.md` carrying `status: blocked` exists anywhere under `internal/`, so no golden exercises this today — this defect is untested at every level.

## Warnings

### WR-01: A failed watcher registration leaves the recap body reading `loading...` indefinitely, with no parse in flight

**File:** `internal/tui/model.go:639-663` (producer: `internal/tui/model.go:1624-1631`; renderer: `internal/tui/recap.go:620-633`)
**Issue:** When `newPlanningSource` fails at view entry, the command returns `planningWatchErrMsg{gen, err}`; the handler sets only `m.planningErr`/`m.planningDegraded`. `m.recap.valid` and `m.recap.failed` are untouched, so `recapBody` takes the `!m.recap.valid` branch (`internal/tui/recap.go:624-625`) and shows `loading...` forever, although no source exists and no parse is running. The banner band does name the failure (`internal/tui/live.go:201-204`) and `r` recovers (`internal/tui/recap.go:255-266` restarts the source when none is running), but the body's own failure state — `recapLoadError`, `internal/tui/recap.go:49`, whose comment promises exactly this "no-model failure state" — is unreachable for this failure class. The parse-error path already gets this right (`internal/tui/model.go:602`: `m.recap.failed = !m.recap.valid`).
**Fix:** mirror the parse-error rule in the watch-error branch, and clear it on the successful registration:

```go
// internal/tui/model.go, planningWatchErrMsg
if msg.err != nil {
    m.planningErr = msg.err
    m.planningDegraded = true
    m.recap.failed = !m.recap.valid // D-15: the body names the failure, not a parse that is not running
} else {
    m.planningErr = nil
    m.planningDegraded = false
    if !m.recap.valid {
        m.recap.failed = false // the opening parse is now in flight; `loading...` is true again
    }
}
```

`TestPlanningBanner` (`internal/tui/live_test.go`) asserts the banner only; extend it to assert the body is not left at `loading...` after a registration failure.

## Info

### IN-01: A planless phase's page prints `coverage 100% (0/0 plans)` directly above `no plans in this phase`

**File:** `internal/tui/recap.go:874` (with `internal/tui/recap.go:876-877`, `internal/tui/recap.go:1306-1308`; source of the 100: `internal/gsd/metrics.go:41-43`)
**Issue:** `recapPhaseBody` appends the coverage line before its `len(phase.Plans) == 0` early return, so a phase with no plan files renders "coverage 100% (0/0 plans)" immediately above "no plans in this phase". The zero-plan 100 is deliberate and pinned (`internal/gsd/metrics_test.go:71`, `internal/render/recap_text_test.go:169-180`), and the phase row itself avoids the `0/0` fraction via `recapCount`'s bare "0 plans" — which makes the page's combined read the odd one out.
**Fix:** suppress the coverage line at the phase level when `len(phase.Plans) == 0` (keep the "no plans" line alone), or state the zero-plan figure in words there. Root-level treatment of a zero-plan project is the same product question; not changing `coverageOf` itself.

### IN-02: The debounce lower-bound assertion in the source test is wall-clock from the test goroutine

**File:** `internal/tui/recapsource_test.go:204-212`
**Issue:** The leg receives `planningBusyMsg`, then asserts nothing arrives within `planningDebounceWindow / 4` to prove the parse does not run before the window closes. If the test goroutine is descheduled for more than the 100ms window between the receive and the select, the parse result is already queued and the leg fails spuriously ("a parse ran before the debounce window closed") even though the source behaved correctly. The rest of the file's timing idioms are bounded deadline waits, which are fine; this one is the only lower bound.
**Fix:** record each parse's start time in `parseProbe.parse` (append `time.Now()` under `p.mu`), capture `writeAt := time.Now()` right after the write returns, and after `awaitParse` assert `starts[1].Sub(writeAt) >= planningDebounceWindow - tolerance` — a timestamp comparison the test's own scheduling cannot flip.

### IN-03: `Phase.Unsummarized` and `Phase.OrphanSummaries` are populated but no production surface consumes them

**File:** `internal/gsd/phase.go:399,418` (fields at `internal/gsd/model.go:102-107`)
**Issue:** Both slices are built by `pairSummaries` and asserted in `internal/gsd` tests, but no reader exists: neither the recap text presenter, the JSON envelope (`internal/render/recap.go`), the TUI, nor the CLI projects them. Combined with CR-01 this is why a plan whose summary was not counted is invisible on every surface. Either surface them (the envelope's `summaries`/`unsummarized` lists would make the blocked-summary case diagnosable) or mark them as intentionally reserved.
**Fix:** no code change required for v1; if kept, note the reservation in the field doc; if the intent was to expose pairing gaps, project them in the envelope next to `coverage`.

---

_Reviewed: 2026-09-14T18:21:11Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
