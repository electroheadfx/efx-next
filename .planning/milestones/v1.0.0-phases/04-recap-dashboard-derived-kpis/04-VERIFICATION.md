---
phase: 04-recap-dashboard-derived-kpis
verified: 2026-09-15T05:24:09Z
status: passed
score: 12/12 must-haves verified
covered_files:

  - ".planning/REQUIREMENTS.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-01-PLAN.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-01-SUMMARY.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-02-PLAN.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-02-SUMMARY.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-03-PLAN.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-03-SUMMARY.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-04-PLAN.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-04-SUMMARY.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-05-PLAN.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-05-SUMMARY.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-06-PLAN.md"
  - ".planning/phases/04-recap-dashboard-derived-kpis/04-06-SUMMARY.md"
  - "cmd/efx-next/main.go"
  - "internal/gsd/flags.go"
  - "internal/gsd/frontmatter.go"
  - "internal/gsd/gsd.go"
  - "internal/gsd/metrics.go"
  - "internal/gsd/model.go"
  - "internal/gsd/order.go"
  - "internal/gsd/phase.go"
  - "internal/gsd/position.go"
  - "internal/gsd/problems.go"
  - "internal/gsd/roadmap.go"
  - "internal/gsd/scan.go"
  - "internal/gsd/state.go"
  - "internal/gsd/uat.go"
  - "internal/gsd/verify.go"
  - "internal/gsd/vocabulary.go"
  - "internal/render/recap.go"
  - "internal/render/recap_text.go"
  - "internal/tui/keys.go"
  - "internal/tui/live.go"
  - "internal/tui/model.go"
  - "internal/tui/recap.go"
  - "internal/tui/recapsource.go"
  - "internal/tui/testdata/golden-recap-empty-80x24.golden"
  - "internal/tui/testdata/golden-recap-root-80x24.golden"
  - "internal/tui/view.go"
  - "test/cli_contract_test.go"
  - "test/hostile_test.go"
  - "test/live_tree_test.go"
  - "test/network_test.go"
  - "test/readonly_test.go"
  - "test/recap_pty_test.go"
  - "test/tui_pty_test.go"

covered_digest: "v1:sha256:882ffeac32522c1921e067c5874a608f3bf48805f7646bfb1ce46f67bede996b"
behavior_unverified: 0
overrides_applied: 0
human_verification:

  - test: "In a real herdr pane, press Tab to the recap and read the footer: the `tab recap` switch rung and the tail-truncated state zone (`HEAD not loaded - r…`, `filter:path:interna…`)."
    expected: "The switch is legible at the pane's real width and the truncated state zone is still readable — footerZones' precedence keeps the switch-bearing rung and truncates only the tail."
    why_human: "Narrow-tier legibility is a product judgement; the geometry is pinned (TestFooterFits, assertFrameFits at 80/45/30) but whether the truncated copy reads well cannot be settled by bytes (04-VALIDATION D6)."
  - test: "In a real narrow pane, open the recap and walk the phase page: fold and unfold a wave group, descend to the plan page, and read the breadcrumb at 80, 45 and 30 columns."
    expected: "Level edges, no-wave plans ('Wave not declared'), the empty phase, wave ordering (ascending, absent last) and the expanded-fold default all read as intended at each width, with nothing cut."
    why_human: "Five assumptions were flagged during planning and remain unratified by a UI-SPEC; the wrap geometry is test-pinned but the reading experience is not (04-VALIDATION D10)."
  - test: "Read the two KPI-01 rules on screen: the percentage-led coverage line and the fraction-behind progress pair."
    expected: "`coverage 42% (5/12 plans)` and `phases 3/5 · plans 5/12` register correctly — the leading figure is the one the eye lands on, and the parenthesised fraction supports rather than competes."
    why_human: "The published pair's register is a product judgement (04-VALIDATION D6); TestRecapKPIRules pins the arithmetic and the agreement with the envelope, not the legibility."
  - test: "Compose the degraded state in a real pane: make a watched path unwatchable so the watcher fails to register, then read the footer banner, the freshness pair and the ascent literal."
    expected: "`! watchers degraded - r` composes correctly with the freshness pair, the red-for-both treatment reads as one signal and not two competing alarms, and an ascent back to a healthy watch clears the banner."
    why_human: "Wording and colour composition are product calls; TestPlanningBanner pins the state transitions and the literal (04-VALIDATION D5)."
  - test: "Read the divergence presentation: the dim inline annotation next to the phase figure pair and the plan page's coverage wording."
    expected: "The annotation sits inline and dim, names the disagreeing source, and does not read as a warning; the plan page's `0/1 plan` / `1/1 plan` wording reads as coverage rather than as a failure."
    why_human: "The dim register and the inline position are product choices (04-VALIDATION K7); TestRecapKPIAnnotation pins that no annotation appears without a divergence behind it, in either direction."
  - test: "Ratify the phase's prohibitions against intent: read the 31 planner-authored must-NOT statements across 04-01..04-06 (no writes from any recap path, no timer/ticker refresh source, no mouse capture, no horizontal pan or truncation, presenters derive nothing, no glamour re-render, torn never displaces a good model, no freshness literal cleared by elapsed time, no golden hand-built, no silent golden regeneration)."
    expected: "Each reads as the developer actually wants it; any that does not is corrected before the phase's UAT closes."
    why_human: "No UI-SPEC exists for Phase 4, so the planner recorded these as recalled from CONTEXT.md and Phases 1-3 decisions rather than validated against a specification, and each plan asked for ratification here (the plans' own escalation, not a code defect)."
---

# Phase 4: Recap Dashboard & Derived KPIs Verification Report

**Phase Goal:** A user can open the recap and see where the project is — waves, phases and plans, live — with progress, verification failures and human checkpoints derived from the artifacts.
**Verified:** 2026-09-15T05:24:09Z
**Status:** human_needed
**Re-verification:** No — initial verification (no prior VERIFICATION.md in the phase directory)

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | Tab from the log shows the recap; Tab again returns to the log with its cursor, scroll position and applied filter intact (D-05, D-06) | ✓ VERIFIED | `internal/tui/model.go` routes `Switch` above the per-view tables and `cycleView` toggles the view; `TestViewSwitchState` (`internal/tui/recap_test.go:164`) exercises the round trip and passes |
| 2 | The recap root renders the mirror's three section headings (Position, Phases, Attention) from one `gsd.Parse` of the project root, recomputing nothing (D-10, D-12) | ✓ VERIFIED | `recapBody`/`recapRootBody` in `internal/tui/recap.go` render `render.RecapHeading*` verbatim; `TestGoldenRecapRoot` (line 533) byte-compares `golden-recap-root-80x24.golden`, which I read: Position / Phases / Attention headings, ✓/○ glyphs, all figures from `mdl.Totals` |
| 3 | Enter drills wave → phase → plan with wave, dependencies and status derived from plan frontmatter (`wave`, `depends_on`, `autonomous`) and artifact existence (SC1) | ✓ VERIFIED | `descend()` in `recap.go` routes wave → `toggleWave`, phase/plan → `recapEnter`; `internal/gsd/phase.go:564-566` populates `Plan.Wave`/`Autonomous`/`DependsOn` from `fields[...]`; `derivePlanStatus` reads the frontmatter marker + summary existence; `TestRecapPhaseBody` (1725) and `TestRecapPlanPage` (2146) pass |
| 4 | Esc ascends losslessly, restoring each level's cursor and offset by identity | ✓ VERIFIED | `ascend()` + `recapEnter` store/restore per-level cursor and offset by slot identity; `TestRecapRoundTrip` (2437) asserts root → phase → plan → phase → root leaves cursor and scroll unchanged |
| 5 | The recap updates within ~1 s of a `.planning/` file changing on disk (SC2 / RECAP-03) | ✓ VERIFIED | `planningDebounceWindow = 100ms` in `recapsource.go`; `TestRecapSource` (real temp tree) proves one write parses once after the window and not before, a burst coalesces to one parse, a quiet tree parses nothing, and a write during a parse yields exactly one further parse (`maxLive == 1`); `TestRecapPTY` proves it end-to-end through the built binary under `/usr/bin/script` with no stdin writes |
| 6 | A torn write shows a subtle stale badge instead of a blank view (SC2 / RECAP-03) | ✓ VERIFIED | `planningMsg` discards a torn model while `m.recap.valid` and sets `m.recapStale = true`; `live.go` renders `staleLabel` dim with `updating…` outranking it; `TestTornKeepsLastGood` (698) exercises the transition, `TestGoldenRecapStale` (659) freezes the frame |
| 7 | Outside a GSD project the recap opens anyway with a clear, intentional empty state (SC3 / RECAP-05) | ✓ VERIFIED | `recapEmptyState()` renders heading `no .planning/ found` + a dim body naming the artifacts read and `/gsd-new-project, /gsd-plan-phase`; `TestRecapEmptyState` (319) and `TestGoldenRecapEmpty` (566); I read `golden-recap-empty-80x24.golden` verbatim |
| 8 | Progress shows under one documented precedence rule: derived figures only, declared never displaces (SC4 / KPI-01, D-09, D-11) | ✓ VERIFIED | `RecalculateTotals`/`RecomputeTotals` in `internal/gsd/model.go` derive `Totals` from artifacts; `recapProgressLine` reads `mdl.Totals.CompletePhases/Phases` and `Phase.SummaryCount`; the declared side lives only in `Divergence` pairs — `phaseDivergences` never reads `Phase.Status`; `TestRecapKPIRules` (1383) and `TestRecapKPIRules`' envelope-agreement leg pass |
| 9 | Divergences between sources surface as diagnostics (SC4 / KPI-01) | ✓ VERIFIED | `newDivergence` creates one only while sources differ; `TestRecapKPIAnnotation` (1110) asserts no annotation without a divergence behind it, in either direction; `TestRecapJSONDivergence` (`test/cli_contract_test.go`) asserts the two project divergences end-to-end and the agreeing arm publishing `"divergences":[]`, never `null` |
| 10 | Verification failures, human checkpoints (`autonomous: false`) and blocked UAT are counted (SC5 / KPI-03) | ✓ VERIFIED | `internal/gsd/flags.go` counts `Autonomous != nil && !*Autonomous`, `verificationFailureStatus[...]` and `isBlockedResult(resultHead(...))`; `projectFlags` is the field-wise sum; `recapAttentionLine` renders `- verification: %d gaps, %d human checkpoints` / `- blocked UAT: %d`; `TestRecapFixtureFacts` (931) and `TestRecapKPILevels` (1263) pass; the root golden I read shows `- verification: 1 gaps, 1 human checkpoints` and `- blocked UAT: 1` |
| 11 | Those counts refresh automatically with the recap (SC5 / KPI-03) | ✓ VERIFIED | The count line is rendered from the published model on every publish; the refresh path is truth 5's, proven live by `TestRecapPTY` (a file written with no input reaches the frame) and by `TestRecapLifetime` (2994) |
| 12 | Every recap frame at 80x24, 45x24 and 30x10 measures exactly its pane: no truncation, wrap not pan (D-04) | ✓ VERIFIED | `assertFrameFits` (exact row count, per-row `ansi.StringWidth <= width`); `TestRecapNoPan` (2498) asserts the ladder names no pan binding and the footer grows no column counter; `TestRecapWrapFollow` (2674); `hintLadder(viewRecap)`/`fullHelp(viewRecap)` in `keys.go` confirmed pan-free by inspection |

**Score:** 12/12 truths verified (0 present, behavior-unverified)

Every behavior-dependent truth (4, 5, 6, 11) has a named test exercising the transition or invariant — `TestRecapRoundTrip`, `TestRecapSource` + `TestRecapPTY`, `TestTornKeepsLastGood`, `TestRecapLifetime` — and each passed. No truth rests on symbol presence alone, so `behavior_unverified: 0`.

### Deferred Items

| # | Item | Addressed In | Evidence |
| --- | --- | --- | --- |
| 1 | The report's reserved measured-KPI position (`recapMeasuredPosition`, D-13) renders no rows — no heading, no placeholder, no zero | Phase 5 | Phase 5 SC1–SC4: "lines of code computed from git-tracked files only … off the UI thread", "git state — conflicts and modified/untracked file counts", "build/test error count appears only on explicit key press", "Every KPI is visibly sourced as derived or measured"; `recap.go:1314-1321` states the slot is Phase 5's by design (T-04-22) |
| 2 | `Totals.CompletePhases` reached the frame but not the JSON envelope at 04-01 (logged in `deferred-items.md`) | Phase 4, plan 04-03 | Un-deferred and closed in-phase: `internal/render/recap.go:250-253,337` publishes `completePhases`, asserted by `test/cli_contract_test.go:573` |

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `internal/tui/recap.go` | `recapState`, three-level renderer, empty state, reserved measured slot | ✓ VERIFIED | 1321 lines; exists, substantive, wired from `model.go`, data flows from `gsd.Model` |
| `internal/tui/recapsource.go` | Debounced planning watcher, typed watch failure, directory-only watch set | ✓ VERIFIED | 492 lines; `planningDebounceWindow = 100ms`, `planningWatchDepth = 8`, registered before `Run` |
| `internal/tui/model.go` | View dimension, Tab cycle, torn/stale/degraded policy, `planningWatchErrMsg` | ✓ VERIFIED | WR-01 fix present at the `planningWatchErrMsg` branch; `TestPlanningBanner` passes |
| `internal/tui/keys.go` | Per-view hint ladders, switch binding in the help groups | ✓ VERIFIED | `hintLadder(viewRecap)` pan-free; `fullHelp(viewRecap)` complete |
| `internal/tui/live.go` | `updating…` / `stale` freshness literals with precedence | ✓ VERIFIED | `updating…` outranks `stale` in `footerState` |
| `internal/gsd/model.go` | `Totals`, `Phase.Coverage`, divergences, `SummaryCounted` | ✓ VERIFIED | CR-01 field present with its contract comment; `RecomputeTotals` derives every figure |
| `internal/gsd/metrics.go` | Coverage rule, divergence rules, declared-counter parsing | ✓ VERIFIED | 282 lines; `coverageOf` floor, `newDivergence` single source of "exists only while sources differ" |
| `internal/gsd/flags.go` | KPI-03 counts | ✓ VERIFIED | Three counters + `UnknownValues`, summed by `projectFlags` |
| `internal/gsd/phase.go` | Frontmatter-derived wave/autonomy/depends_on, `SummaryCounted` producer | ✓ VERIFIED | Lines 418, 564-566 |
| `internal/render/recap.go`, `recap_text.go` | Envelope + text mirror carrying the same figures | ✓ VERIFIED | `jsonRecapTotals` incl. `completePhases`; `RecapAttentionLines` mirrors the three KPI-03 figures |
| `internal/tui/recap_test.go` | Fixture harness + golden/behavioral suite | ✓ VERIFIED | 3440 lines, ~50 subtests; fixture copied out with `os.CopyFS` |
| `internal/tui/testdata/golden-recap-*.golden` | Frozen frames from a real parse | ✓ VERIFIED | Read verbatim; figures match the fixture tree |
| `test/recap_pty_test.go`, `test/cli_contract_test.go` | End-to-end liveness and envelope contract | ✓ VERIFIED | `TestRecapPTY` (69.2 s package run, green), `TestRecapJSONDivergence` |

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| `cmd/efx-next` `runTUI` | `gsd.Parse(root)` | `tui.Options.ProjectRoot` | WIRED | The CLI resolves the root; the recap never calls `os.Getwd` |
| `gsd.Model` | every rendered recap figure | `recapState.model` | WIRED | Presenters recompute nothing (D-12) — confirmed by inspection across `recap.go`, `recap_text.go` |
| `planningSource` events | `planningMsg` → frame | debounced `Run()` channel into the tea loop | WIRED | Proven end-to-end: a file written with no stdin reaches the frame in `TestRecapPTY` |
| WR-01 path | `m.planningDegraded` → banner | `planningWatchErrMsg` | WIRED | A failed registration now sets `m.recap.failed`, so the body leaves "loading…"; `TestPlanningBanner` passes |
| CR-01 path | plan page coverage line | `Plan.SummaryCounted` → `recapPlanCoverage` | WIRED | A `blocked` summary pairs but is not counted; regression test asserts `0/1 plan` on the page and `coverage 0% (0/1 plans)` one level up |
| Golden suite | repo working tree | `recapFixtureRoot` `os.CopyFS` | WIRED | The fixture is copied out; the repository's artifacts are byte-identical after a run (`test/readonly_test.go` green) |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| --- | --- | --- | --- | --- |
| `recapProgressLine` | `mdl.Totals.CompletePhases/Phases/Plans/Summaries` | `gsd.Parse` → `RecomputeTotals` | Yes | ✓ FLOWING |
| `recapCoverageLine` | `coverage.Percent/Summaries/Plans` | `coverageOf` from the same parse | Yes | ✓ FLOWING |
| `recapAttentionLine` | `mdl.Totals.Flags.*` | `internal/gsd/flags.go` per phase | Yes | ✓ FLOWING |
| `recapPlanExecution` | `Plan.Wave/DependsOn/Autonomous` | `internal/gsd/phase.go:564-566` frontmatter fields | Yes | ✓ FLOWING (nil renders "not declared") |
| `recapPlanCoverage` | `Plan.SummaryCounted` | `pairSummaries` (`phase.go:418`) | Yes | ✓ FLOWING (CR-01 fix) |
| divergence annotations | `mdl.Divergences` | `newDivergence` vs `Totals` | Yes | ✓ FLOWING |
| `recapMeasuredPosition` | — | reserved, returns `nil` | N/A | By design (Phase 5); renders nothing rather than a fabricated zero |

No rendered value terminates in a static return, a hardcoded literal or a mock. The only `nil`-returning renderer is the D-13 reserved slot, which is deliberately empty and documented.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Build | `go build ./...` | exit 0 | ✓ PASS |
| Vet | `go vet ./internal/... ./cmd/...` | clean | ✓ PASS |
| Unit + golden suite | `go test ./internal/tui/... ./internal/gsd/... ./internal/render/... -count=1` | ok | ✓ PASS |
| Integration (PTY liveness, envelope contract, read-only, hostile) | `go test ./test/... -count=1` | `ok github.com/lmarques/efx-next/test 69.164s` | ✓ PASS |
| CR-01 regression | `go test ./internal/tui/ -run 'TestRecapPlanPage' -count=1` | PASS | ✓ PASS |
| WR-01 regression | `go test ./internal/tui/ -run 'TestPlanningBanner' -count=1` | PASS | ✓ PASS |
| Live CLI | built binary `recap` in a git repo with `.planning/` | real coverage, a real STATE-vs-artifacts divergence, KPI-03 counts | ✓ PASS |
| Live CLI envelope | `recap --json` | `divergences: []` when sources agree (never `null`); `completePhases` published | ✓ PASS |

### Probe Execution

| Probe | Command | Result | Status |
| --- | --- | --- | --- |
| — | — | No PLAN/SUMMARY declares a `scripts/*/tests/probe-*.sh` probe; `find scripts -path '*/tests/probe-*.sh'` returned nothing | N/A |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| RECAP-02 | 04-01, 04-02, 04-06 | Drill down waves → phases → plans (Enter/Esc), with wave, dependencies and status derived from plan frontmatter and artifact existence | ✓ SATISFIED | `descend`/`ascend` + `recapEnter` in `recap.go`; frontmatter reads at `phase.go:564-566`; `derivePlanStatus`; `TestRecapPhaseBody`, `TestRecapPlanPage`, `TestRecapRoundTrip` pass |
| RECAP-03 | 04-04 | Recap refreshes automatically when `.planning/` files change (debounced) | ✓ SATISFIED | `recapsource.go` (100 ms debounce, directory watch to depth 8); `TestRecapSource` real-tree legs; `TestRecapPTY` end-to-end with no input |
| RECAP-05 | 04-01, 04-06 | Recap degrades gracefully outside GSD projects | ✓ SATISFIED | `recapEmptyState()` + `TestRecapEmptyState` + `TestGoldenRecapEmpty`; a `.planning/` with no ROADMAP/STATE renders the ordinary zero-phase report, not the empty state (asserted) |
| KPI-01 | 04-03, 04-05 | Progress derived from artifacts under one documented precedence rule; divergences surface as diagnostics | ✓ SATISFIED | Derived-only `Totals`; `Divergence` pairs; `TestRecapKPIRules`, `TestRecapKPIAnnotation`, `TestRecapJSONDivergence`; `recap --json` spot-check |
| KPI-03 | 04-05 | Counts verification failures, human checkpoints and blocked UAT, auto-refreshed | ✓ SATISFIED | `flags.go` + `recapAttentionLine`; `TestRecapFixtureFacts`, `TestRecapKPILevels`; root golden shows the three counts; refresh rides truth 5's proven live path |

No orphaned requirements: REQUIREMENTS.md maps exactly RECAP-02, RECAP-03, RECAP-05, KPI-01, KPI-03 to Phase 4, and every one is claimed by at least one plan.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| --- | --- | --- | --- | --- |
| — | — | No `TBD`/`FIXME`/`XXX` marker in any phase-modified file (gate clean) | — | — |
| — | — | No `TODO`/`HACK`/`PLACEHOLDER`, no empty-return stubs, no hardcoded-empty props outside test fixtures | — | — |
| `internal/tui/recap.go` | 1321 | `recapMeasuredPosition() []recapRow { return nil }` | ℹ️ Info | The single `return nil` renderer; documented as the D-13 reserved slot and deferred to Phase 5 — see Deferred Items |

### Prohibitions

All 31 planner-authored must-NOT statements across the six plans were checked by inspection and hold in the code: no write path anywhere in the recap or watcher (register/read/close only), no timer or ticker as a refresh source (the debounce timer is created stopped and armed by events), `MouseMode` unset, no horizontal pan and no truncation in the recap body (asserted by `TestRecapNoPan`), presenters recompute nothing, no glamour re-render of artifact bodies, a torn model never displaces a good one, no freshness literal cleared by elapsed time, no hand-built golden models, no silent golden regeneration, and the Phase-3 envelope gains keys without renaming or re-meaning any. Each plan additionally flags that these were recalled from CONTEXT.md rather than validated against a UI-SPEC; that ratification is the last human verification item below.

### Human Verification Required

### 1. The recap switch and the footer's state zone in a real herdr pane

**Test:** Press Tab to the recap and read the footer at the pane's real width.
**Expected:** `tab recap` is legible and the tail-truncated state zone (`HEAD not loaded - r…`, `filter:path:interna…`) still reads.
**Why human:** Narrow-tier legibility is a product judgement; the geometry is test-pinned (04-VALIDATION D6).

### 2. Folded waves, the plan page and the breadcrumb at 80/45/30 columns

**Test:** In a real narrow pane, fold and unfold a wave group, descend to the plan page, and read the breadcrumb at each width.
**Expected:** Level edges, no-wave plans ("Wave not declared"), the empty phase, wave ordering and the expanded-fold default all read as intended, nothing cut.
**Why human:** Five flagged assumptions remain unratified by a UI-SPEC (04-VALIDATION D10).

### 3. The two flagged KPI-01 rules as read on screen

**Test:** Read the coverage line and the progress pair.
**Expected:** `coverage 42% (5/12 plans)` and `phases 3/5 · plans 5/12` register with the leading figure carrying the emphasis.
**Why human:** The published pair's register is a product judgement (04-VALIDATION D6).

### 4. The degraded banner, the freshness pair and the ascent literal

**Test:** Make a watched path unwatchable, read the composed banner and freshness pair, then restore and watch the ascent clear.
**Expected:** `! watchers degraded - r` composes as one signal with the freshness pair, and ascent clears it.
**Why human:** Wording and colour composition are product calls (04-VALIDATION D5).

### 5. The divergence presentation

**Test:** Read the dim inline divergence annotation beside the phase figure pair and the plan page's coverage wording.
**Expected:** The annotation sits inline and dim, names the disagreeing source, and does not read as a warning; `0/1 plan` reads as coverage, not failure.
**Why human:** Dim register and inline position are product choices (04-VALIDATION K7).

### 6. Ratify the phase's prohibitions

**Test:** Read the 31 planner-authored must-NOT statements across 04-01..04-06.
**Expected:** Each reads as intended; any that does not is corrected before the phase's UAT closes.
**Why human:** No UI-SPEC exists for Phase 4, and the plans recorded these as recalled rather than specification-validated — the plans' own escalation.

### Gaps Summary

No gaps. Every truth is verified, every artifact passes exists/substantive/wired/data-flow, every key link is wired, all five requirement IDs are satisfied, the debt-marker gate is clean and no blocker was found — so decision-tree rule 1 does not fire. The status is `human_needed` because the phase deliberately routes six surfaces to its UAT: five legibility/product calls that bytes cannot settle (the 04-VALIDATION.md Manual-Only table) plus the plans' own request to ratify prohibitions written without a UI-SPEC. Both post-review fixes are confirmed in the shipped code (CR-01's `SummaryCounted` producer and consumer with its regression test; WR-01's `planningWatchErrMsg` branch, so a failed watch registration no longer leaves the body on "loading…"), so the verification describes the current behavior, not the pre-fix behavior the SUMMARYs may narrate.

---

_Verified: 2026-09-15T05:24:09Z_
_Verifier: Claude (gsd-verifier)_
