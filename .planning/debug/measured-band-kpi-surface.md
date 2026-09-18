---
status: diagnosed
trigger: "UAT Test 1, phase 05 (gap G-05-1): the recap root's Measured band is at the bottom of the view and reads as unstyled 'dead text'; the product owner wants it to be the recap's KPI surface instead."
created: 2026-09-15T19:00:00Z
updated: 2026-09-15T19:55:00Z
audit_acknowledged:
  milestone: v1.0.0
  at: 2026-09-18
  status: diagnosed
---

## Current Focus

hypothesis: CONFIRMED — design gap, not a defect. The root's section order is composed in recapRootRows (internal/tui/recap.go:1025-1049), where recapMeasuredPosition() is appended last (line 1046), after Attention — a deliberate Phase-4/5 decision (D-13 slot after Attention; 05-01 truth "the band participates as rows in the existing row grammar"). The measured rows are plain row-grammar lines with the product's SGR-constant styling only (no boxes, no backgrounds exist anywhere in the product). G-05-1 is a product reversal of that placement plus a styling/layout upgrade.
test: complete — pointers verified against the current tree (several prompt line numbers were stale; current numbers recorded below).
expecting: n/a — returning the constraint map to the planner (goal: find_root_cause_only).
next_action: none — diagnosis returned.

## Symptoms

expected: "The Measured band sits with Position at the top of the recap root, is visually designed (colour, borders, background) with large figures for its numbers, and lays out in two columns — the KPIs in the first column, Position on the second row of the other column, the remaining sections distributed across both columns."
actual: "Measured is on the last row at the bottom of the recap root. Visually it is unstyled: no colour, no border, no background — 'dead text'. The user wants it at top with Position, graphically designed with big numbers, in a two-column layout."
errors: "None. This is NOT a crash or a defect — a product/layout gap found by the human during UAT (G-05-1, severity major)."
reproduction: "Open the recap view in a herdr pane and read the section order and the Measured band's presentation."
started: "Discovered during the phase-05 UAT session on 2026-09-15."

## Eliminated

<!-- APPEND only - prevents re-investigating -->

- hypothesis: "A code defect (crash, data loss, wrong order at runtime) behind the UAT report."
  evidence: "The gap text is verbatim product feedback ('no color, no border, no background... it's dead text'); 05-UAT.md records 'Errors: none reported. This is NOT a crash or a defect — it is a product/layout gap found by the human during UAT.' The band renders exactly as designed: golden-recap-root-80x24.golden:18-23 and golden-recap-measured-80x24.golden:18-21 show the intended bytes."
  timestamp: 2026-09-15T19:10:00Z

## Evidence

<!-- APPEND only - facts discovered -->

- timestamp: 2026-09-15T19:10:00Z
  checked: "Required reading: .planning/phases/05-measured-kpis-hardening/05-UAT.md, .planning/STATE.md, 05-VERIFICATION.md (truths 6-8, 26-29, and the human-verification item 3)."
  found: "G-05-1 severity major, status failed, truth restated in the UAT's Gaps block. 05-VERIFICATION row 8: 'The section occupies the root's reserved position as rows in the existing row grammar' (recapRows/TestRecapMeasuredPosition). UAT Test 3 (the band's row order + one-band call, 05-01 K7 / A-05-02) PASSED — one band stays the accepted shape."
  implication: "The fix is a planned redesign of where and how the band renders, not a correction of broken behavior. One band (K7) is ratified by UAT; the position and styling are what the product call reverses."

- timestamp: 2026-09-15T19:20:00Z
  checked: "internal/tui/recap.go — section order composition and the measured row builders (prompt pointers verified against the current tree)."
  found: "recapRootRows (recap.go:1025-1049) composes the root: Position heading+lines+progress (:1030-1032), Phases (:1034-1041), blank, Attention (:1044-1045), then `rows = append(rows, m.recapMeasuredPosition()...)` at :1046, then a trailing blank (:1047). recapMeasuredPosition (:1606-1620) renders heading :1607 then loc row :1609, git row :1612, run rows :1614-1618. Row builders: measuredLocRow :1666-1693, measuredGitRow :1730-1766, measuredRunRow :1798-1820, measuredRunLine :1633-1643. Constants: recapMeasuredHeading :1515, measuredMarker='counted' :1531 (prompt said ~1494), measuredStaleAfter :1580 (prompt said ~1543), recapConfigError :73-74 (exact). recapBody :774-781 prepends the config statement above every state."
  implication: "The ordering gate the redesign must move is ONE line: recap.go:1046. The row builders are per-figure string composers (loc/git/run) plus the section composer; a KPI treatment replaces the section composer and probably the three row builders, keeping the stored-string discipline (rows composed on the update goroutine, renderer reads strings, see live.go:107-135)."

- timestamp: 2026-09-15T19:25:00Z
  checked: "internal/tui/live.go and model.go failure arms (prompt pointers)."
  found: "live.go:135 `measuredRowDue(measured, err) = measured || err != nil` — exact. refreshMeasuredAges (live.go:107-123) is the single writer of m.measured.gitRow/locRow/buildRow/testRow. model.go:779-781 (measuredGitMsg failure arm: set err, refreshMeasuredAges, syncBody) and :822-824 (measuredLocMsg failure arm) — exact matches. syncBody model.go:1088; syncRecap :1143-1152 (recapPublish on the recap view); paneBodyRows :1256 = paneRows(height, banner) (layout.go:32-41); recapBodyRows (recap.go:760) = paneBodyRows - 1 (breadcrumb)."
  implication: "The redesign sits inside the existing publish machinery: rows → recapPublish → recap.vp (soft wrap, one viewport). Body band at 80x24, no banner = 22 content rows (24 - footer - breadcrumb). Any KPI block must fit inside this band arithmetic at every tier."

- timestamp: 2026-09-15T19:30:00Z
  checked: "Styling vocabulary: internal/render/text.go, internal/render/recap_text.go, internal/tui/view.go, and a grep for lipgloss style calls."
  found: "The product's whole styling vocabulary is 7 SGR constants (internal/render/text.go:21-33: SGRReset/SGRBoldBlue/SGRBoldGreen/SGRWhite/SGRDimWhite/SGRBoldYellow/SGRBoldRed/SGRDim) applied via render.Style(s, sgr, enabled) (:80-85) gated on profile.Enabled. NO lipgloss.NewStyle / .Border / .Background anywhere in production code — lipgloss v2.0.5 (go.mod:10) is imported only for measurement (lipgloss.Width view.go/filter.go, lipglossWidth recap.go:997) and one layout call: lipgloss.JoinHorizontal(lipgloss.Top, left, helpColumnGap, right) in helpBody (view.go:393) — the product's ONLY existing two-column precedent, thresholded at helpTwoColumnWidth=60 (view.go:80), no background ('no floating box — a box would need a painted background', view.go:371-373). Section headings: recapSectionHeader (recap.go:1002-1004) = SGRBoldYellow; headings are the mirror's exported constants (render.RecapHeadingPosition/Phases/Attention, recap_text.go:28-32) EXCEPT 'Measured' which is deliberately a tui-only constant (recap.go:1511-1515, dashboard-only per D-13/K6). Accent roles: bold yellow = headings/cursor/loud states; bold red = conflicts/error counts/updating…; dim = chrome, ages, failure clauses."
  implication: "There is no border/background primitive in the product today; 'borders, background, big numbers' requires either new lipgloss styling (gated like render.Style, and monochrome-strip-safe) or character-based decoration. The help overlay's 2-column + width-threshold pattern is the in-house precedent to mirror."

- timestamp: 2026-09-15T19:35:00Z
  checked: "The goldens under internal/tui/testdata/ and which contain the Measured band."
  found: "Contain the band: golden-recap-measured-80x24.golden (heading :18, loc :19-20, git :21), golden-recap-measured-45x24.golden (scrolled frame; heading :17, loc :18-20, git :21-22), golden-recap-measured-build-80x24.golden (build row :22), golden-recap-root-80x24.golden (heading :18 over blanks), golden-recap-stale-80x24.golden (:18), golden-recap-updating-80x24.golden (:18), golden-recap-kpi-clear-80x24.golden (:18). NOT containing it: golden-recap-empty-80x24, golden-recap-phase-80x24, golden-recap-plan-80x24, golden-recap-kpi-phase-45x24, golden-buildoutput-80x24. The 'counted' marker appears exactly twice (2 figures) in each of the three measured goldens; zero ESC bytes in the monochrome frames."
  implication: "Seven recap goldens move with a KPI-first redesign (plus any file whose digest is pinned). The four recap goldens without the band are the blast-radius canaries: a root-only composition change must leave them byte-identical."

- timestamp: 2026-09-15T19:40:00Z
  checked: "Gates in internal/tui/recap_test.go and golden_test.go (real test names and what each freezes)."
  found: "TestGoldenRecapRoot :642 (root golden). TestGoldenRecapMeasured :692 — freezes measured 80x24 (no presses) and 45x24 (presses:12, the scrolled frame from qg1); asserts section rows len==3 (heading+loc+git), row order, marker prefix per figure row, no selectable row in the band, no ESC, assertKPIFrameFits. TestRecapRootReachability :826 (qg1/56ca59a): at 45x24 the movement key past the cursor path's end brings 'git: 3 modified' into the frame; four legs incl. offset storage and reversibility. TestGoldenRecapMeasuredBuild :956 (build golden :22). TestGoldenRecapStale :1096 / TestGoldenRecapUpdating :1115 / TestRecapKPIAnnotation :1558 (kpi-clear :1680). TestRecapKPILevels :1711 — freezes golden-recap-kpi-phase-45x24 :1919-1941 and the 'frames this plan did not move' sha256 digest table :1961-1989 (10 files incl. full-45x24.golden, golden-recap-empty, golden-recap-plan, compact-*, live-log-*). TestRecapMeasuredPosition :2010 — three subtests: unmeasured = heading alone (:2013-2037); measured = 3 rows, loc before git, marker prefix, all recapRowText/no id (:2039-2078); and :2119-2138 asserts the Measured heading sits BELOW the parse-problems row (bandAt > problemsAt — the direct contradiction with KPI-first). TestMeasuredLineShape :2217 — exact string equality for the build row (render.RecapIndent + 'build: 3 errors · generic · 2 minutes ago'). TestProvenanceMarkers :2773 — frame ContainsCount('counted') == 2 (one per measured figure), no marker above the heading, each figure row leads with indent+marker+' '. assertKPIFrameFits :2935 — every KPI frame at 80x24, 45x24 AND 30x10: exactly pane height rows, each row ≤ width (assertFrameFits golden_test.go:388-399), no ESC bytes. renderRecapFrame :584 asserts fit on every recap frame render. TestRecapNoPan :3911 — recap names no pan key and XOffset stays 0 at all tiers. TestRecapRenderIsClockFree :2672 (byte-identical renders). TestRecapWrapFollow :4087 / TestRecapCursorFollow :4328 — wrapped-line follow arithmetic. TestGoldenColourOverlay (golden_test.go:442) — SGR-stripped colour frame must equal the monochrome fixture. Commits: 56ca59a (fall-through fix), c3e1dc2 (frozen scrolled 45x24 frame; only golden-recap-measured-45x24 moved), d16bf37 (docs)."
  implication: "The redesign's gate list: (1) TestRecapMeasuredPosition's order assertion must be deliberately rewritten (band-after-Attention is the pinned decision being reversed); (2) its row-count==3 and the golden's len(rows)==3 pin the section's current shape; (3) TestProvenanceMarkers' count==2 pins 'one marker per figure' — a KPI card labelled 'counted' once for both breaks it; (4) all three KPIFrameFits tiers, especially 30x10 (8 body rows, 30 cells) where no two-column layout survives; (5) the digest table forbids incidental movement of the 10 pinned files; (6) monochrome 0-ESC + colour-strip parity binds any new styling to render.Style-style gating."

- timestamp: 2026-09-15T19:45:00Z
  checked: "The narrow-tier and one-viewport constraints: recap viewport configuration, wrap-not-pan rule, cursor marker mechanics, and the two-column precedent."
  found: "recapState.vp is created with SoftWrap=true (recap.go:261-269) for its whole life; D-04 wrap-not-pan and TestRecapNoPan enforce it; recapBodyWidth (recap.go:704-710) is the viewport's own width (no gutter on the recap vp); recapWrappedHeights (:688-697) derives wrapped-line heights from ansi.StringWidth/width ceiling; recapFollowCursor (:720-740) scrolls in wrapped-line units, aligning a too-tall row's TAIL to the band. The cursor marker (recapLines :665-676) replaces a row's leading render.RecapIndent ('  ') with '> ' — it assumes the row's text starts at the line's left edge. The only two-column layout in the product is the help overlay (view.go:377-395): threshold helpTwoColumnWidth=60, JoinHorizontal(Top, left, gap, right), its viewport CUTS (not wraps). The task's premise 'horizontal scroll instead of truncation at 45 columns' is the LOG's rule, not the recap's — the recap chose wrap (D-04)."
  implication: "A two-column root within the single soft-wrapping viewport is feasible ONLY if each column's lines are independently wrapped to the column width before joining (so no joined line ever exceeds the pane and the viewport's wrap never interleaves the columns), and the layout must stack to one column below a width where two columns fit. Selectable rows (phase rows, build rows) must keep their cell at the line's left edge or the marker mechanics change. 30x10 forecloses two columns outright."

- timestamp: 2026-09-15T19:50:00Z
  checked: "Phase decisions that a KPI-first redesign conflicts with: 05-CONTEXT, 05-01-PLAN, 05-01-SUMMARY K7, 05-UI-REVIEW, REQUIREMENTS."
  found: "05-CONTEXT:19: 'Phase 4 reserved the measured position after Attention (recapMeasuredPosition()) — Phase 5 fills it in the neighbours' section shape.' 05-01-PLAN truth: 'The Measured section occupies the recap root's reserved position as rows in the existing row grammar'; key link: 'recapMeasuredPosition → recapRows: the band participates in the existing row grammar rather than being appended to the rendered string.' A-05-02/K7 (UAT test 3, PASSED): one band; order inside the section is fixed (code order: loc, git, then build/test; TestRecapMeasuredPosition pins it). 05-UI-REVIEW (before qg1; its line numbers for recap.go are stale by ~+37): W-8 the cold-frame heading over five blanks; W-1 character-based wrap; no background/box anywhere ('a box would need a painted background'). REQUIREMENTS: KPI-02/04/05 SATISFIED, KPI-06 still 'Gaps Found' (band-level provenance accepted at UAT test 7; run-row marker divergence recorded as a decision)."
  implication: "Redesign conflicts, stated plainly: (a) position — 'after Attention' vs 'top with Position'; (b) section shape — 'the neighbours' section shape' (heading + one row per figure) vs KPI cards/big numbers; (c) the row grammar — one line per figure with the 'counted' mark leading vs a composed KPI block. What does NOT conflict: one band (K7 passed), the fixed internal row order (loc/git/build/test), dashboard-only (D-13/K6 — the mirror carries no measured value; recapMeasuredHeading is tui-only), no mouse, keyboard-only, zero-polling strings (rows composed on the update goroutine, renderer reads strings)."

## Resolution

root_cause: "Not a defect — a product/layout reversal of a deliberate decision. The recap root composes its sections in recapRootRows (internal/tui/recap.go:1025-1049) and appends the Measured band last, after Attention, via recapMeasuredPosition() at recap.go:1046 — the placement Phase 4 reserved (D-13) and Phase 5 filled 'in the neighbours' section shape' (05-CONTEXT:19; 05-01 truth/key-link). The band renders through the plain row grammar (heading + one line per figure, SGR-constant styling only), because the product has no border/background/box primitives at all (internal/render/text.go:21-33 SGR constants + render.Style; lipgloss used for measurement and one JoinHorizontal in the help overlay, view.go:393). G-05-1 asks for the band to move to the top with Position, be graphically designed (colour/borders/background, large figures), and be laid out in two columns — a product call delivered via UAT, to be planned as a redesign with the constraint map returned to the planner."
fix: [not applied — goal: find_root_cause_only]
verification: [not applicable — design gap, no defect to verify]
files_changed: []
