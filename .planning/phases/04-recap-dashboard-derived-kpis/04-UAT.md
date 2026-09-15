---
status: testing
phase: 04-recap-dashboard-derived-kpis
source: [04-VERIFICATION.md]
started: 2026-09-15T05:25:38Z
updated: 2026-09-15T05:25:38Z
---

## Current Test

number: 1
name: The recap switch and the footer's state zone in a real herdr pane
expected: |
  The switch is legible at the pane's real width and the truncated state zone is still readable — footerZones' precedence keeps the switch-bearing rung and truncates only the tail.
awaiting: user response

## Tests

### 1. The recap switch and the footer's state zone in a real herdr pane
expected: In a real herdr pane, press Tab to the recap and read the footer: the `tab recap` switch rung and the tail-truncated state zone (`HEAD not loaded - r…`, `filter:path:interna…`). The switch is legible at the pane's real width and the truncated state zone is still readable — footerZones' precedence keeps the switch-bearing rung and truncates only the tail.
result: [pending]

### 2. Folded waves, the plan page and the breadcrumb at 80/45/30 columns
expected: In a real narrow pane, open the recap and walk the phase page: fold and unfold a wave group, descend to the plan page, and read the breadcrumb at 80, 45 and 30 columns. Level edges, no-wave plans ('Wave not declared'), the empty phase, wave ordering (ascending, absent last) and the expanded-fold default all read as intended at each width, with nothing cut.
result: [pending]

### 3. The two flagged KPI-01 rules as read on screen
expected: Read the two KPI-01 rules on screen: the percentage-led coverage line and the fraction-behind progress pair. `coverage 42% (5/12 plans)` and `phases 3/5 · plans 5/12` register correctly — the leading figure is the one the eye lands on, and the parenthesised fraction supports rather than competes.
result: [pending]

### 4. The degraded banner, the freshness pair and the ascent literal
expected: Compose the degraded state in a real pane: make a watched path unwatchable so the watcher fails to register, then read the footer banner, the freshness pair and the ascent literal. `! watchers degraded - r` composes correctly with the freshness pair, the red-for-both treatment reads as one signal and not two competing alarms, and an ascent back to a healthy watch clears the banner.
result: [pending]

### 5. The divergence presentation
expected: Read the divergence presentation: the dim inline annotation next to the phase figure pair and the plan page's coverage wording. The annotation sits inline and dim, names the disagreeing source, and does not read as a warning; the plan page's `0/1 plan` / `1/1 plan` wording reads as coverage rather than as a failure.
result: [pending]

### 6. Ratify the phase's prohibitions
expected: Ratify the phase's prohibitions against intent: read the 31 planner-authored must-NOT statements across 04-01..04-06 (no writes from any recap path, no timer/ticker refresh source, no mouse capture, no horizontal pan or truncation, presenters derive nothing, no glamour re-render, torn never displaces a good model, no freshness literal cleared by elapsed time, no golden hand-built, no silent golden regeneration). Each reads as the developer actually wants it; any that does not is corrected before the phase's UAT closes.
result: [pending]

## Summary

total: 6
passed: 0
issues: 0
pending: 6
skipped: 0
blocked: 0

## Gaps
