---
phase: quick-260916-bej
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/render/text.go
  - internal/render/box.go
  - internal/render/recap_text.go
  - internal/tui/recap_layout.go
  - internal/tui/recap.go
  - internal/tui/columns.go
  - internal/tui/keys.go
  - internal/tui/view.go
  - internal/tui/model.go
  - internal/tui/recap_test.go
  - internal/tui/keys_test.go
  - internal/tui/model_test.go
  - internal/tui/view_test.go
  - internal/tui/testdata/golden-recap-root-80x24.golden
  - internal/tui/testdata/golden-recap-empty-80x24.golden
  - internal/tui/testdata/golden-recap-kpi-clear-80x24.golden
  - internal/tui/testdata/golden-recap-stale-80x24.golden
  - internal/tui/testdata/golden-recap-updating-80x24.golden
  - internal/tui/testdata/golden-recap-measured-80x24.golden
  - internal/tui/testdata/golden-recap-measured-45x24.golden
  - internal/tui/testdata/golden-recap-measured-build-80x24.golden
  - internal/tui/testdata/golden-recap-phase-80x24.golden
  - internal/tui/testdata/golden-recap-kpi-phase-45x24.golden
  - internal/tui/testdata/golden-recap-plan-80x24.golden
  - internal/tui/testdata/golden-buildoutput-80x24.golden
  - test/cli_contract_test.go
  - test/live_tree_test.go
autonomous: true
requirements: [RECAP-02, KPI-01, KPI-03]
estimate:
  tokens: 55000
  raw_tokens: 55000
  tasks: 3
  confidence: low
must_haves:
  truths:
    - "The three recap surfaces are designed, not textish: every block of every level is drawn as a bordered block whose title is embedded in its top rule, and the blocks fit the pane exactly — there is never a page-level scroll, only per-block scroll."
    - "Tab cycles the focus between the drawn blocks (Shift+Tab backwards) and the focused block is marked by a monochrome signal (◆ before its title) as well as by the accent frame, so focus survives a NO_COLOR pane."
    - "j/k move the selection inside the focused block and only that block scrolls; at the end of the selection path the press scrolls the focused block; page/half-page keys step by the focused block's height; h/l pan the focused block and 0 resets its pan; g/G jump inside it."
    - "The primary block is focused on entry — the recap root opens on Phases, the phase page on its waves, the plan page on the plan's execution — and every level still restores the place it was left at, focus included."
    - "Esc at the recap root returns to the log through the same teardown Tab used (the planning source is stopped); at deeper levels Esc still ascends one level; Tab from the log still opens the recap."
    - "The measured block is titled KPI and the attention block is titled Warming (the string 'Warming' is intentional, not a typo); the Warming body marks each entry with • and separates consecutive entries with exactly one blank line, identically on the TUI and on the `efx-next text` mirror."
    - "The phase page carries a three-card KPI band (Coverage, Verification, Blocked UAT) with per-figure semantic colour, and its waves are split across two independently scrolling blocks; the plan page carries its own three-card band (Status, Wave, Autonomy) over two independently scrolling columns."
    - "Colour is a pure overlay with semantic meaning — accent chrome on titles and borders, green for ok/complete/zero, amber for in-progress/warn, red for blocked/conflicts/non-zero, dim for labels and secondary text; stripping the SGR from any coloured frame returns the monochrome golden byte for byte, and a monochrome pane loses no information."
    - "Narrow panes degrade without ever producing a page scroll: below the shared 60-cell threshold the two-column pages stack, below 64 cells the KPI cards render one line each, and a pane too short for every block draws the focused block alone."
    - "The pre-page states — loading, load error, the outside-GSD copy and the refused-configuration statement — render through the same frame path as the pages (rule 11): each is exactly the pane at every tier, none is left without a drawing path when the legacy viewport is deleted, and the statement still rides above the report rather than replacing it."
  artifacts:
    - "internal/render/box.go — the titled block primitive (BoxTitled/BoxTitle), the focus marker constant, the accent-vs-dim frame rule at one gate"
    - "internal/render/text.go — SGRBoldMagenta, the accent of the block chrome"
    - "internal/render/recap_text.go — RecapHeadingWarming, RecapWarmingLines with the • marker and the blank-line spacing, and the shared figure helpers the KPI cards read"
    - "internal/tui/recap_layout.go — the page/block specs, the vertical allocation and the focus order, the per-block viewport composition, the frame cache"
    - "internal/tui/recap.go — the three levels as block pages, the per-block places, the focus cycle, the KPI rename, the single-block degrade"
    - "internal/tui/keys.go — FocusPrev (shift+tab), focusHint, the recap overlay groups and the footer ladder rewritten around focus"
    - "internal/tui/model.go — Tab routed to the focus cycle while the recap is drawn, Shift+Tab bound, Esc's leave path, the per-block sync"
    - "internal/tui/view.go — body() returns the composed recap frame"
    - "internal/tui/columns.go — the n-column width arithmetic the block widths are read from"
    - "internal/tui/testdata/ — the 12 recap-family goldens re-frozen as the designed frames"
  key_links:
    - "recapPublish -> the layout -> each block's own viewport -> the composed frame -> body(): the recap's single write path, so no draw path composes anything and View() stays a slice (the zero-idle-CPU promise)."
    - "updateKey's Switch branch -> the recap's focus cycle while the recap is drawn (not cycleView), with Esc taking over the leave job through cycleView's own teardown (stopPlanningSource + setView(viewLog)): a planning watch must not outlive the recap."
    - "BoxTitled's rail -> render.BoxRailPrefix -> recapMarkerText: the cursor marker replaces exactly the block's two rail cells, so a selected row keeps the column it had."
    - "render.RecapWarmingLines -> the Warming block's rows: one body, two surfaces (D-10), asserted on the block's rows rather than on the frame."
    - "The block page -> the allocation ladder: weights, the last block's remainder, the minRows repair, the single-block fallback — the one place a pane's height is divided, so the frame is exactly the pane at every tier."
---

<objective>
Give the three recap surfaces — the root, the phase page and the plan page — a real design: two-column block layouts, KPI-styled figures with semantic colour, block titles embedded in the top borders, per-block internal scrolling under a Tab-cycled focus model, and a narrow-pane degrade that never produces a page-level scroll. The redesign is one vertical slice: a new block primitive, a block layout engine, per-block viewports, a focus cycle, and the three levels rebuilt on top of it — with every level's figures unchanged (D-12: nothing is recomputed, only re-presented).

The current look is one soft-wrapped viewport per level: the whole page scrolls as a unit (the rejected screenshot is the one where scrolling the Phases block out of view left the Warming prose running), headings are bare text lines, and the recap's own pan is forbidden (D-04). The redesign supersedes that presentation deliberately: each block gets its own viewport (SoftWrap off, so h/l pan inside the focused block), its own stored place, and its own title.

Purpose: make the dashboard answer "where is this project" at a glance in the narrow pane it exists to serve — colouring the figures that carry meaning and boxing the blocks that carry them, without ever taking the reader's eyes off a block they did not move to.
Output: the titled block primitive and its accent; the layout engine; the three surfaces rebuilt; the focus/pan key model; the 12 recap-family goldens re-frozen; the mirror's Warming rename propagated to the e2e literals.

<design>
The frozen decisions. These are numbers and bytes, not preferences: the goldens freeze them and the tests assert them. Anything not listed here is the executor's choice.

1. Vertical allocation (a column of n blocks in a band of B rows): minRows = 3. B is the level's band: `recapBodyRows()` at the root (the pane less the footer row and the recap's breadcrumb row — 22 at a 24-row pane, 8 at a 10-row one; the banner is not width-driven and no fixture carries one), less the page's `head` rows and card band on the pages that carry them — the refused-configuration statement is head rows on every page, so its wrapped lines come out of B before any block is placed. Each block's height = max(minRows, B*weight/totalWeight), except the LAST block, which takes the remainder B - sum(previous). A repair pass then raises any block still under minRows by moving one row at a time from the currently largest block (ties: the earliest), so every block is at least 3 rows whenever B >= n*minRows. When B < n*minRows the page degrades to single-block mode: only the focused block is drawn, filling the band; Tab still cycles (each cycle re-publishes). A block whose height is under 3 rows (reachable only in the degenerate panes below single-block mode) renders unboxed: its title as a plain accent line, its content beneath it.
   Worked numbers to assert: root at 80x24 (B=22) -> left column [KPI 8, Phases 14], right column [Position 8, Warming 14] (weights 2:3 per column, computed independently; 8+14 is the whole 22-row band). Root at 45x24 (B=22, stacked, one column) -> KPI 4, Position 4, Phases 6, Warming 8 (weights 2:2:3:3, the last taking 8). Root at 30x10 (B=8, stacked, 8 < 4*3) -> single-block mode: the focused block (Phases) alone fills the band.
2. Warming spacing (byte-exact): each entry of the Warming body is followed by exactly one empty line when another entry follows it, and the body ends with no trailing blank. Entries: every blocker in model order, then the verification roll-up, then the blocked-UAT roll-up, then the parse-problems statement. Each entry is marked with • in place of the old hyphen: `  • verification: 4 gaps, 2 human checkpoints`.
3. Monochrome focus signal: the focused block's title carries a leading `◆ ` (U+25C6, one cell) inside the top rule — `┌─ ◆ Warming ─────┐` against `┌─ Warming ───────┐` — and the focused block's frame is drawn in the accent while every unfocused frame stays dim. The marker is a logical rune, so it survives strip-SGR: colour is never the only signal.
4. Title-in-border: the rule is `┌─` + " " + title + " " + filler dashes + `┐`, the title drawn after the top-left corner and one dash, delimited by one space each side. The title is not truncated: when it does not fit (fewer than 2 corner cells + 4 title cells available) the rule is drawn untitled.
5. Colour map: accent chrome (titles and focused frames) = SGRBoldMagenta; SGRDim for unfocused frames, labels and secondary text; SGRBoldGreen for ok/complete/zero/100%; SGRBoldYellow for in-progress/warn/failed-but-running; SGRBoldRed for blocked/conflicts/non-zero/error; SGRWhite and SGRBoldBlue for neutral emphasis, reusing the shipping palette only.
6. Thresholds: the two-column pages fold at the existing shared `twoColumnWidth` (60 cells) — unchanged, so 45-cell herdr panes stack. The three-card KPI band stays three-across at 64 cells and wider (3 cards, a 20-cell floor each, 2-cell gaps: 3*20 + 2*2 = 64) and stacks one card per line below it.
7. Block pages: the root's blocks are KPI (left, weight 2), Phases (left, weight 3, primary), Position (right, weight 2), Warming (right, weight 3); stacked order KPI, Position, Phases, Warming (the shipped single-column order, kept). The phase page is one chrome row (its identity row, unboxed) + a three-card band (Coverage, Verification, Blocked UAT) + two wave blocks (waves split ceil(g/2) | rest; one block spanning the full width when g <= 1, titled `Waves`), primary = the left wave block. The plan page is its two identity rows (unboxed) + a three-card band (Status, Wave, Autonomy) + the left column [Execution weight 2, Must haves weight 3] and the right column [Summary], primary = Execution. The build page is one block titled `Build` or `Tests` (the run kind), no band.
8. Block titles carry no decoration of their own: the root's are the shared heading constants (KPI is the TUI-local `recapMeasuredHeading`, renamed to "KPI"), the phase's wave blocks are titled from their own wave numbers (`Waves 1–2`, `Wave 5`, `Waves 3–?` for the undeclared group), and the plan page's are `Execution`, `Must haves`, `Summary`.
9. Focus order is the layout's reading order: columns left to right, blocks top to bottom inside a column; the stacked layout uses the stack order. The KPI band cards are chrome, never focusable and never scrolled — a focus ring with nothing behind it would be a signal without a behaviour.
10. Position's figure form (CONTEXT: "Position gets the same KPI-style presentation as the figure blocks"): the block is the section's own rows — `render.RecapPositionLines` (the mirror's three lines, text unchanged) then the TUI's progress line — presented as figures rather than as prose: each row's label tokens (`Phase`, `status:`, `stopped at:`, `coverage`, `phases`, `plans`) and every sub-run that is already dim stay dim, and the values a row introduces take the colour map's tone for their reading — green for a complete / all-complete / 100% reading, amber otherwise (the in-progress register), through the one tone selector the phase band's Coverage card reads too, so the same reading cannot be spelled in two tones on two surfaces. The rows are the model's own strings, so stripping the SGR returns the mirror's lines byte for byte.
11. Pre-page states (the recap before a page). The three states `recapStateRows` branches on — load error, loading, outside a GSD project — compose as a page with a `head` and nothing else: `head` = the state's own rows in the styling they already carry (`recapLoadError`, `loadingLabel`, `recapEmptyState`'s heading-plus-body pair, all literals unchanged), `cards` empty and `blocks` empty. The composer draws a block-less page by wrapping its head rows at the pane's width with the same ladder (no box is drawn, so no inset is spent), top-aligning them, and padding to exactly the band — a head taller than the band is clipped at the band, never grown past it. So a state frame is exactly the pane at every tier, carries no border, title, focus marker or stored offset, and has nothing to focus, select, pan, scroll or pan-reset: the movement, page, jump and focus keys are inert there (Tab/Shift+Tab included — with no block there is no focus to move), while Esc still leaves for the log through the root's own teardown, `r` still retries and `?`/`q` keep their jobs. The refused-configuration statement is the page's `head` too, prepended above state and level pages alike exactly where `recapBody` prepends it today (full width, dim, wrapped and clipped the same way, riding above the report rather than replacing it — keys_test's coexistence contract), and its rows subtract from the band per rule 1: the worked numbers above are the statement-free case, and with the statement present every block loses rows rather than the statement losing its place. A level page always carries at least one block, so rule 9's focus order and rule 1's allocation are untouched by this arm.
</design>
</objective>

<execution_context>
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/workflows/execute-plan.md
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/quick/260916-bej-design-ui-enhancement-the-3-screens-reca/260916-bej-CONTEXT.md
@.planning/STATE.md
@internal/tui/recap.go
@internal/tui/recap_test.go
@internal/render/box.go
@internal/render/recap_text.go

Read these regions rather than whole files; the anchors below were measured against the live tree at HEAD ce8271b.

Block chrome and colour:
- `internal/render/box.go:30-60` — the border runes, `BoxRail` (the two cells `│ `), `BoxInset = 4`, `BoxRailPrefix(p)`; `BoxDrawn(width) = width >= boxMinWidth` where `boxMinWidth = BoxInset + 2 = 6`.
- `internal/render/box.go:89-118` — `Box`: the top rule `┌─…─┐`, the interior `rail + padCells(line, interior) + " " + │`, the bottom rule; every line measures exactly width cells (the contract the pane's fit rests on). `wrapCells` (160-220) is the product's one wrap ladder, `countGap` (227-230) its break heuristic.
- `internal/render/text.go:21-33` — the SGR palette: `SGRReset`, `SGRBoldBlue`, `SGRBoldGreen`, `SGRWhite`, `SGRDimWhite`, `SGRBoldYellow`, `SGRBoldRed`, `SGRDim`; `Style(s, sgr, enabled)` (80-85) is the one gate.
- `internal/render/recap_text.go:28-32` — the shared heading constants; `:96-106` — `RecapAttentionLines` (blockers with `"- blocker: "`, then `"- verification: %d gaps, %d human checkpoints"`, `"- blocked UAT: %d"`, `"- parse problems: "`); `:169-172` — `RecapCoverageLine`.

The recap's structure today:
- `internal/tui/recap.go:202-258` — `recapState`, one `vp viewport.Model` (219) for the whole level; `:261-269` — `newRecapState` with `vp.SoftWrap = true` (263).
- `:290-368` — `recapKey`: Esc -> `ascend()` (296-300, a no-op at the root), the movement branch (335-366) with the `recapScrollsViewport` half and the cursor-fall-through half shipped by 260915-qg1, and no horizontal keys at all.
- `:384-386` — `recapScrollsViewport` (plan + build only); `:392-418` — `recapMoveDelta`/`recapPageDelta` (the page step is `max(1, vp.Height())`, the BAND's height).
- `:446-455` — `ascend`; `:478-486` — `adoptLevel` (stores the slot, moves, restores the stored cursor, publishes); `:500-513` — `recapSlot`; `:516-525` — `recapStore`/`recapStored` (`recapOffset{cursor, offset}`).
- `:538-558` — `recapSelectable(kind)` (root: phase + build rows; phase: wave + plan rows) and `recapSelectableIDs`; `:566-588` — `recapResolved` (the stored selection while it names a row, else the current phase at the root, else the first id).
- `:614-638` — `recapMove(delta) bool`: the 260915-qg1 contract (true only when the selection changed; the caller owns the fall-through).
- `:650-658` — `recapPublish`: `SetContentLines` -> `SetYOffset(recapStored())` -> `recapFollowCursor` -> `recapStore`.
- `:665-688` — `recapLines` (the marker replaces the row's leading two cells) and `recapMarkerText` (strips `BoxRailPrefix`, else the indent).
- `:690-752` — `recapWrappedHeights` (YOffset is a WRAPPED-line unit under soft wrap), `recapBodyWidth`, `recapFollowCursor`.
- `:768-793` — `recapBodyRows` (`paneBodyRows() - 1`, the breadcrumb band), `recapBody` (prepends the refused-configuration statement); `:799-812` — `recapStateRows` (load error / loading / empty state); `:817+` — `recapRows` (the level switch).
- The pre-page states (design rule 11): `recap.go:786-812` routes all four of them — `recapLoadError` (`:47-51`), `loadingLabel` (`view.go:35`), `recapEmptyState` (`:923-932`) and the prepended `recapConfigError` statement (`:53-74`) — through the one body. The sites that pin them and are re-run rather than rewritten: `recap_test.go:356-415` (`TestRecapEmptyState`), `:1562-1593` (`TestGoldenRecapEmpty`, the `golden-recap-empty-80x24` fixture), `live_test.go:647-678` (the load-error and loading legs, read off `m.recapBody()`), `keys_test.go:243/275-283` (the statement must ride above the report). `recapStateRows()`/`recapBody()` keep their outputs in this plan: they are the row sources the page builder consumes, so every test that reads the model's rows keeps its contract.
- `:1014-1016` — `recapSectionHeader`; `:1027-1060` — `recapRootRows` (fold or stacked); `:1062-1093` — `recapRootSections`; `:1095-1119` — `recapRootFold` (KPI + Phases left, Position + Attention right); `:1121-1136` — `recapColumnGeometry`; `:1144-1150` — `recapPaneWidth`.
- `:1152-1189` — `recapPhaseBody` (identity row, coverage line, the two roll-up lines, then the wave groups); `:1191-1204` — `recapWaveHeader`; `:1218-1240` — `recapWaves`; `:1244-1264` — `recapWaveKey`/`recapWaveLabel`.
- `:1277-1291` — `recapPlanBody` (identity, execution, must_haves, summary, blank-line separated); `:1296-1332` — the identity and execution blocks.
- `:1562-1585` — `recapAttentionBody` (the TUI's own spelling, asserted equal to the mirror's) and `recapAttentionLine` (the two roll-ups, also used by the phase page); `:1587-1597` — `recapProblemsLine`; `:1599-1610` — `recapCoverageLine` (the phase's spelling of the root's mirrored line).
- `:1612-1616` — `recapMeasuredHeading = "Measured"` (TUI-local by D-13's reason); `:1683-1725` — `recapMeasuredPosition`; `:1745-1800` — `measuredFigureRows` + `recapCardWidth` (the per-figure box the measured section draws today, and the width it is drawn at).

The mechanism around it:
- `internal/tui/columns.go:35-72` — `columnGeometry`, `span()`, `columnWidths(body, gap)` (3/5 split, false below `twoColumnWidth`); `:86-166` — `columnRowLines` (wraps one row to a side, keeping the row's identity on its first line and re-opening the rail), `columnLines`, `joinColumns` (LEFT side carries identity by construction).
- `internal/tui/keys.go:27-74` — the KeyMap (including `Top`/`Bottom` at 90-92 and `Left`/`Right`/`Zero` at 94-96, all currently log-only); `:106` — `Switch` = `tab`; `:175-199` — `switchHint`/`enterHint`/`escHint` (the per-view wording convention); `:207-231` — `fullHelp` (the recap's groups, with the `switchHint("log")` group); `:242-269` — `hintLadder` (the recap's three rungs and the run bindings riding the two widest).
- `internal/tui/view.go:177-181` — `body()`'s recap branch, the single line where the level's viewport becomes the frame; `:197-205` — `footer()`'s recap branch; `:380-403` — `helpBody` (the two-column split of the overlay's groups).
- `internal/tui/model.go:1143-1152` — `syncRecap` (sizes the viewport, publishes while the recap is drawn); `:1190-1221` — `setView`/`cycleView` (the leave branch: `stopPlanningSource()` then `setView(viewLog)`); `:1342-1344` — the `Switch` branch, above the per-view tables.
- `internal/tui/gutter.go:30-34` — `panStep = 4` and the convention that the viewport's own keymap is handed the same step; `model.go:479` — `m.vp.SetHorizontalStep(panStep)`.
- bubbles v2.2.1 viewport: `SetWidth`/`SetHeight`/`SetContentLines`/`SetYOffset`/`SetXOffset`/`GotoTop`/`GotoBottom`/`XOffset`/`YOffset` all take a POINTER receiver (so per-block viewports are addressed through pointers, never copied); `XOffset`/`YOffset` are pointer-receiver getters; `SetXOffset` is a no-op while `SoftWrap` is true, and `maxXOffset = longestLineWidth - Width()`; with `SoftWrap` false the YOffset is a plain line index; `View()` pads its output to exactly Width x Height; the default keymap binds `h`/`left`, `l`/`right`, `g`-less page keys (keymap.go).
- bubbletea v2.0.9 / ultraviolet: a keystroke is `modifier+` prefixes in ctrl, alt, shift order plus the key name, so Shift+Tab is the literal `"shift+tab"` (key.go's `keyTypeString` maps the tab code to `"tab"`).

The tests that assert the OLD contract and must be updated in this plan:
- `internal/tui/recap_test.go:486/534/555/572/588` — the harness (`recapFixtureModel`, `renderRecapModelProfile`, `measuredFixtureModel`, `configuredFixtureModel`, `renderRecapFrame`); `:3884` — `stepTo`; `model_test.go:111` — `keyMsg(r rune)` (a rune constructor: the keys this plan adds — Shift+Tab, the pan and jump keys — have no rune form, so their tests press them through a string-shaped constructor added beside it, which is why `model_test.go` is a modified file).
- `internal/tui/recap_test.go:198-264` (`TestViewSwitchState`): the frame's heading list (`:206`, the `RecapHeadingAttention` literal), the blocker literal (`:225`, the old marker) and the overlay's `tab log` literal (`:254`) all move with this plan. `internal/tui/view_test.go:121-203` (`TestHintLadder`): D-08's contrast is asserted at `:164-186` ("each ladder names its own switch", the recap's leg requiring `tab log`) and `:198-199` (the recap's 24-cell footer carrying `tab log`) — both are re-aimed when the recap's own tab becomes the focus cycle and Esc the way out.
- `internal/tui/recap_test.go:1123-1350` (`TestJoinedFrameIntegrity`): asserts its joined-row properties through `m.recapBody()`, `recapBodyWidth(m.recap.vp)` and `recapWrappedHeights` — the three the block path replaces — so it is re-aimed at the composer in task 1.
- `internal/tui/recap_test.go:1352-1383` — the first digest canary table (`frozen`, 6 recap frames asserted by sha256 as unmoved by the previous plan), a subtest of `TestJoinedFrameIntegrity`. Per-task ownership of its entries: `golden-recap-empty-80x24` and `golden-recap-measured-45x24` in task 1; `golden-recap-phase-80x24` and `golden-recap-kpi-phase-45x24` in task 2; `golden-recap-plan-80x24` and `golden-buildoutput-80x24` in task 3. The second table (`recap_test.go:2556-2567`, inside `TestRecapKPIRules`) carries the eight log frames — which never move — beside `golden-recap-empty-80x24` (task 1) and `golden-recap-plan-80x24` (task 3).
- `internal/tui/recap_test.go:1399+` — `TestRecapFoldBoundary` (the 60/59 boundary, the stacked order "Measured, Position, Phases, Attention", the 30x10 block-leading assertion).
- `internal/tui/recap_test.go:2419-2578` — `TestRecapKPIRules`, including `:2443-2462` ("empty: every figure prints its zero", asserting the phase body's literal `- verification: 0 gaps, 0 human checkpoints` — a PHASE-page literal, so the leg's re-aim belongs with the phase page's migration in task 2), `:2494-2505` ("one grammar, two surfaces": `recapAttentionBody` == `render.RecapAttentionLines` and `recapCoverageLine` == `render.RecapCoverageLine`), `:2549-2577` (the second digest table: the log frames' digests, which must NOT move, beside two recap entries).
- `internal/tui/recap_test.go:2598-2800` — `TestRecapMeasuredPosition` (the `const band = "Measured"` at `:2599` belongs to it, not to TestRecapKPIRules), which asserts the per-figure cards task 1 removes: `rows[1]` as a card's top rule (`:2647`), `measuredCardClause`/`measuredCardAt` (`:2655-2665`, `:2755`), the run row's rail prefix (`:2712-2721`) and the heading ordering (`:2774-2795`).
- `internal/tui/recap_test.go:3765-3794` — `assertKPIFrameFits`; `:5103-5167` — `TestRecapWrapFollow`'s first leg (the wrapped-line follow; `:3927` is `scrollRecapBand`, the "one press past the cursor" helper the D-06 gates use); `:4899-4923` — the plan page's 45-cell pan assertion (`m.recap.vp.XOffset()`); `:4926-4977` — `TestRecapNoPan` (the ladder/overlay audit for h/l/0 and the "no recap frame carries a horizontal offset" walk).
- `internal/tui/keys_test.go:227/263/312` — the recap overlay's group assertions (`assertNoRunBindings`/`assertRunBindings` over `fullHelp(viewRecap)`).
- `test/cli_contract_test.go:414/507` and `test/live_tree_test.go:222` — the mirror's heading literals (`{"Position", "Phases", "Attention"}`).
- The 12 goldens under `internal/tui/testdata/`: the eight root-family frames (`golden-recap-root-80x24`, `-empty-80x24`, `-kpi-clear-80x24`, `-stale-80x24`, `-updating-80x24`, `-measured-80x24`, `-measured-45x24`, `-measured-build-80x24`), the phase frames (`golden-recap-phase-80x24`, `golden-recap-kpi-phase-45x24`), the plan frame (`golden-recap-plan-80x24`) and `golden-buildoutput-80x24`. The log-side goldens (`full-45x24`, `compact-*`, `guard-*`, `live-log-*`) must not move.

Not to be re-derived: the anchors and the numbers above are measured, and the design block's decisions are locked. The executor re-measures through the tests rather than taking them on faith.
</context>

<tasks>

<task type="tracer">
  <name>Task 1: The recap root as focused, titled blocks — the band's slice through every layer</name>
  <files>internal/render/text.go, internal/render/box.go, internal/render/recap_text.go, internal/tui/recap_layout.go, internal/tui/recap.go, internal/tui/columns.go, internal/tui/keys.go, internal/tui/model.go, internal/tui/view.go, internal/tui/recap_test.go, internal/tui/keys_test.go, internal/tui/model_test.go, internal/tui/view_test.go, test/cli_contract_test.go, test/live_tree_test.go, internal/tui/testdata/golden-recap-root-80x24.golden, internal/tui/testdata/golden-recap-empty-80x24.golden, internal/tui/testdata/golden-recap-kpi-clear-80x24.golden, internal/tui/testdata/golden-recap-stale-80x24.golden, internal/tui/testdata/golden-recap-updating-80x24.golden, internal/tui/testdata/golden-recap-measured-80x24.golden, internal/tui/testdata/golden-recap-measured-45x24.golden, internal/tui/testdata/golden-recap-measured-build-80x24.golden, internal/tui/testdata/golden-recap-phase-80x24.golden, internal/tui/testdata/golden-recap-kpi-phase-45x24.golden, internal/tui/testdata/golden-recap-plan-80x24.golden, internal/tui/testdata/golden-buildoutput-80x24.golden</files>
  <action>
This task is the vertical slice: one path — the recap root — wired end to end through the palette, the block primitive, the layout engine, the per-block viewports, the key router and the frame composer. The phase, plan and build levels keep the shipping single-viewport path untouched in this task (their bodys are byte-identical apart from the footer row); they migrate in tasks 2 and 3, which then delete that path. Build the general mechanism, exercise it on the root and on the pre-page states (rule 11): a state has no level, so the state arm lands once for all four levels, and from this task on the state frames ride the frame path — that is what lets task 3 delete the legacy viewport without leaving any state undrawn.

(1) `internal/render/text.go` — add `SGRBoldMagenta = "\x1b[1;35m"` to the palette with a one-line comment naming it the block chrome's accent (titles) and the focused frame's hue; it is a member of the same exported family and goes through the same `Style` gate. Change nothing else in the palette.

(2) `internal/render/box.go` — the titled block primitive. Add:

```go
// BoxFocusMarker is the focused block's monochrome signal: one printable cell
// written before the title inside the top rule, so focus survives a terminal
// with no colour to spend (the rule Box itself is written under).
const BoxFocusMarker = "◆"

// BoxTitle is a block's title band: its text, and whether the block is the
// focused one.
type BoxTitle struct {
    Text    string
    Focused bool
}

// BoxTitled draws a bordered block whose title is embedded in its top rule.
func BoxTitled(content []string, width int, title BoxTitle, p Profile) []string
```

`BoxTitled` obeys every contract `Box` already obeys: it returns nil for width <= 0, degrades to the content's own wrapped lines when `!BoxDrawn(width)` (the title then leads as its own plain line, styled by the caller), and every returned line measures exactly width cells. The top rule is composed as `┌─` + `" "` + title + `" "` + filler dashes + `┐`, with the title drawn whole or not at all (draw the rule untitled when the delimited title plus the two corners do not fit). Focused titles are prefixed with `BoxFocusMarker + " "`. Styling at the one gate: the focused block's corners, rules and rails take `SGRBoldMagenta`, the unfocused block's take `SGRDim`, and the title text takes `SGRBoldMagenta` in both cases (the chrome accent); the marker rune is NOT styled differently from the title it leads, so strip-SGR yields one logical string per block either way. Do not add a second width arithmetic: reuse `padCells`/`wrapCells` and keep `BoxRailPrefix` the exact prefix of every interior line (the marker's contract depends on it). Read `internal/render/box.go:1-120` before editing; the file's own doc comment states the two contracts you must not break.

(3) `internal/render/recap_text.go` — the Warming rename and the body spacing, in the mirror so both surfaces move together (<!-- planner-discipline-allow: RecapHeadingAttention --> the identifier below is the literal being renamed, named here so the rename is unambiguous):
   - `RecapHeadingAttention` becomes `RecapHeadingWarming` with the value `"Warming"` (the string is intentional and confirmed by the user; do not "correct" it to Warning). Its doc comment and the file's section-order comments follow.
   - `RecapAttentionLines` becomes `RecapWarmingLines`, and its body changes per the design's rule 2: each entry preceded by `RecapIndent + "• "` in place of `RecapIndent + "- "` (the blocker entries and the three roll-ups alike), with exactly one empty line between consecutive entries and no trailing empty line. The roll-up labels keep their exact wording (`blocker: `, `verification: %d gaps, %d human checkpoints`, `blocked UAT: %d`, `parse problems: `).
   - `WriteRecapText` (:53-72) calls the renamed function; its comment's section list follows.
   <!-- planner-discipline-allow: recapAttentionLine -->
   The phase-local `recapAttentionLine` in `internal/tui/recap.go` keeps its own name and body in this task (task 2 deletes it with the phase page's old body); do not bulk-rename symbols this plan does not otherwise touch. The root's own body DOES follow the mirror here: `recapAttentionBody` becomes `recapWarmingBody`, delegating to `render.RecapWarmingLines`, so the root's Warming block and the mirror carry one body (the one-grammar leg asserts it) and `recapAttentionLine` is then read by the phase page alone until task 2 deletes it.

(4) `internal/tui/recap_layout.go` (new file) — the page/block specs, the placement, and the composer. This is the layer the other two tasks extend:
   - `recapBlockSpec{id, title string; rows []recapRow; weight, column, stack int; primary bool}` — one block of a level's page before placement. `id` is stable across publishes (it keys the block's stored place); `rows` are the level's own `recapRow`s, in order, heading rows excluded (the title lives in the border now).
   - `recapCardSpec{title, figure, tone string}` — one band card; `tone` selects the value's SGR from the colour map (neutral/ok/warn/bad). The tone selector the cards read gets its first consumer in this task: the coverage reading (ok at 100%, warn below) is a small `recapCoverageTone`-shaped selector beside the spec, because the Position block's coverage row (rule 10) and task 2's Coverage card must read the one rule, not two.
   - `recapPage{head []recapRow; cards []recapCardSpec; blocks []recapBlockSpec}` — a level's whole body. `head` is fixed full-width chrome above the band (the plan page's identity rows; empty at the root).
   - `recapPlacement{blocks []recapPlacedBlock}` where `recapPlacedBlock{spec recapBlockSpec; x, y, w, h int; vp *viewport.Model}`, `recapPlacedBlock` carrying the block's own viewport.
   - `recapPlacePage(page recapPage, width, height int, profile render.Profile, focused string) recapPlacement` — the pure function implementing the design's rule 1 and rule 6/7: choose the wide layout (columns by `column`, in `column` order, at or above `twoColumnWidth`) or the stacked one (one column, `stack` order); allocate heights by weight with the last block taking the remainder and the minRows=3 repair; fall back to single-block mode (only `focused`) when the band cannot hold every block at 3 rows; size each block's viewport (`SetWidth` = block width − `BoxInset`, `SetHeight` = block height − 2, `SoftWrap = false`, `SetHorizontalStep(panStep)`) through a pointer. Compute the band's height as 2 + the tallest card's wrapped line count at three-across, or one line per card when stacked — the page's `cards` decide it, `head` rows are subtracted before the blocks are placed.
   - `recapCompose(placement, profile, marked)` — draws each block with `render.BoxTitled` over its already-wrapped content, applies the cursor marker to the marked line by replacing the leading `render.BoxRailPrefix(p)` cells with the marker + one space (`recapMarkerText`'s existing rule, unchanged), then lays the blocks of one row side by side (the wide path reuses the existing join arithmetic in `columns.go`) and stacks the rows, padding the result to exactly the band's height with blank lines and to exactly the width with spaces. A page with no blocks (rule 11) is drawn by the same function, one branch: its head rows are wrapped at the pane's width (the same ladder, no inset spent), top-aligned, clipped to the band and padded — no box, no marker, no viewport. The function returns the frame as `[]recapRow` (identity-free) so `body()` keeps returning lines.
   - The composer is the only place a block's content is wrapped: wrap each row to the block's interior width with the existing `columnRowLines`-shaped ladder first, so the follow table below is exact and `Box`'s own wrap finds nothing left to break. Record, per block, the line index of each of its rows (the composer returns it beside the frame) — with `SoftWrap` off, the viewport's YOffset is a plain line index, so the follow uses this table and needs no cell measurement at all.

(5) `internal/tui/recap.go` — the root on the mechanism, plus the state that keys it:
   - `recapState`: replace the single `vp viewport.Model` (219) and the flat `recapOffset{cursor, offset}` with per-block state: `blocks map[string]*viewport.Model` (pointers: every mutating method takes a pointer receiver and a map value is not addressable), `focus string`, and `cursors map[string]recapOffset` where `recapOffset{focus string; places map[string]recapBlockPlace}` and `recapBlockPlace{cursor string; offset, pan int}`. `newRecapState` stops setting `SoftWrap` on a shared viewport; block viewports are constructed by the placement.
   - `m.recapPage()` — the level's page. Its state arm comes first, before any level arm, and is the whole of rule 11: the three pre-page states return a page whose `head` is `recapStateRows()`'s rows and whose `cards` and `blocks` are empty, with the refused-configuration statement — when `m.measured.configErr != nil` — prepended to that head exactly as `recapBody` prepends it today (so it rides above a state page and a level page alike; the phase/plan/build levels get the same state arm because the state precedes the level). `recapStateRows()`/`recapBody()` keep their outputs unchanged: the page builder consumes them, and every test that reads the model's rows (live_test's state legs included) keeps its contract. The root arm returns the four blocks from `recapRootSections` with the ids `kpi`, `phases` (primary), `position`, `warming`, the column/weight/stack numbers from the design's rule 7, and the titles from the shared heading constants (`recapMeasuredHeading` renamed to the value `"KPI"` — the constant stays TUI-local by D-13's reason, and its comment follows). The phase, plan and build arms keep returning today's flat body via a one-block degenerate page for now: give them a page whose single block has no title and the whole band, so the legacy viewport path stays in charge of their drawing until tasks 2 and 3 migrate them (the branch is explicit and its removal is task 3's).
   - `recapPublish` becomes: build the page once, resolve the selection against the FOCUSED block's rows, place the page, publish each block's content (`SetContentLines` of the marked, pre-wrapped rows; `SetYOffset` of that block's stored offset, clamped by the component; `SetXOffset` of its stored pan; the follow for the focused block only), compose the frame into a new `m.recap.frame []string` field, and store every block's place. `body()` (`view.go:177-181`) returns `m.recap.frame` (copy) for the block levels and for the state pages, and today's `m.recap.vp.View()` for the three legacy level pages — one branch, named, with a comment saying which task deletes it; a legacy level page keeps publishing through `m.recap.vp` exactly as today (its page's degenerate block is not what the frame path draws for it yet).
   - The follow: the focused block's selected row must be inside its band, in LINE indices (`top = the row's first line index; bottom = its last`); move the offset only when the row is outside, as today. `recapWrappedHeights`/`recapBodyWidth` stay only for the legacy levels in this task.
   - `recapMove` and `recapResolved` operate on the focused block's rows (`recapSelectableIDs` unchanged; the root's current-phase default applies while the focused block is `phases`, and every block otherwise defaults to its first selectable id). The 260915-qg1 one-owner rule is preserved exactly: a movement key moves the selection inside the focused block or, at the end of that block's path, scrolls that block.
   - Focus: `recapFocus(delta int)` saves the focused block's place, moves the focus through the placement's order (wrapping), loads the new block's place (cursor resolved against that block's rows, offsets re-applied), and publishes. A page with no blocks (rule 11) has no order to walk and no place to store, so the call is a no-op there — and so is every key that acts on the focused block. `adoptLevel` restores the slot's focus when it has one and otherwise focuses the page's `primary` block — that is what makes "the primary block starts focused on entry" true without losing D-06's restore.
   - Esc at the root leaves the recap through `cycleView`'s own leaving teardown (`stopPlanningSource()` then `setView(viewLog)`), never a bare `setView`; the deeper levels keep ascending as today (`ascend`).
   - Movement keys: the page step is the focused block's height (`recapPageDelta`); add `Top`/`Bottom` (cursor to the focused block's first/last selectable id; when that block has none, the block's own `GotoTop`/`GotoBottom`), `Left`/`Right` (the focused block's viewport `Update`, so the component's own step applies) and `Zero` (the focused block's `SetXOffset(0)`), each followed by the store, exactly as the existing fall-through does.
   - The measured section's per-figure boxes (`measuredFigureRows`'s `render.Box` calls, `recapCardWidth`) go away in this task: inside a titled KPI block one border is the design's rule, so the loc and git groups render as their figure lines plus their `counted · …` provenance lines, blank-line separated, at the block's interior width. Keep every value, the `counted` marker, the "left out:" disclosure and the staleness rendering byte-identical; only the inner border and the card-width helper go. Delete `recapCardWidth` and re-aim `assertKPIFrameFits` at the block's frame.
   - The Position block (rule 10): its rows are the section's own — `render.RecapPositionLines(mdl)` (the mirror's lines, text unchanged, so the one-grammar equality holds) followed by `recapProgressLine(mdl)` — presented in the figure form: each row's label tokens and its existing dim sub-runs stay dim, the values the rows introduce take the colour map's tone through the one coverage/complete selector (green for a complete / all-complete / 100% reading, amber otherwise, the coverage row through `recapCoverageTone`). The section's heading row goes like the others': it is the block's title now, drawn in the top rule, and nothing in the rows' text changes.

(6) `internal/tui/keys.go` — the focus model's bindings and copy:
   - `KeyMap` gains `FocusPrev key.Binding`, declared in `defaultKeyMap` as `key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "prev block"))` (the keystroke string is bubbletea v2's own grammar: modifier prefixes in ctrl/alt/shift order plus the key name, so Shift+Tab is literally `shift+tab`).
   - `focusHint()` beside `switchHint`/`enterHint`/`escHint`: the `Switch` binding reworded for the recap (`tab`, `next block`).
   - `fullHelp(viewRecap)`: the groups become `{Up, Down}`, `{PageDown, PageUp, HalfDown, HalfUp}`, `{Top, Bottom}`, `{Left, Right, Zero}`, `{enterHint(), escHint()}`, the run group when declared, `{focusHint(), FocusPrev}`, `{Help, Quit, Interrupt}`. The pan bindings are no longer excluded: they mean something in this view now.
   - `hintLadder(viewRecap)`: rungs `{Down, focusHint(), escHint(), Help}` -> `{focusHint(), escHint(), Help}` -> `{Help}`, with the run bindings riding the two widest rungs exactly as today. The `switchHint("log")` entries go: Tab no longer leaves the recap, and Esc — already worded `back` for this view — is what does.

(7) `internal/tui/model.go` — the routing: the `Switch` branch at 1342-1344 dispatches on the active view (recap -> `recapFocus(+1)`, log -> `cycleView` unchanged), a `FocusPrev` branch sits beside it (recap only), and `syncRecap` re-places and re-publishes while the recap is drawn (the block viewports take their geometry from the placement, so the sizing moves out of `syncRecap` into the publish). Nothing else in the model's key table changes.

(8) Tests — update the old contract deliberately and add the new one:
   - `TestRecapNoPan` (`recap_test.go:4926-4977`) is superseded by the pan rule: rewrite it as `TestRecapBlockPan` asserting (a) the recap's ladder and overlay DO name `h`/`left`, `l`/`right` and `0` while the log's still do (the contrast survives, inverted), (b) a pan key moves ONLY the focused block's `XOffset` and no other block's, with `0` returning the focused block to 0, (c) the pan survives a re-publish (a same-size window message through `syncBody`), and (d) at 80x24 the pan is clamped to the block's own content. The plan page's 45-cell no-pan assertion (`:4899-4923`) is rewritten in task 3; do not leave a false claim behind there — amend its comment in this task to say the pan it asserts is the block's, and that a panned block is exactly what the redesign allows.
   - `TestViewSwitchState` (`recap_test.go:198-264`) and `TestHintLadder` (`view_test.go:121-203`) — the rename's and the ladder's own sites: the heading list (`:206`) reads `render.RecapHeadingWarming` (and asserts it off the frame's block titles, not a bare line), the blocker literal (`:225`) takes the • form, and the overlay literal (`:254`) names the recap's own switch and its way out (`tab next block`, `esc back`) instead of `tab log`. `TestHintLadder`'s "each ladder names its own switch" leg (`:164-186`) and its 24-cell footer leg (`:198-199`) are re-aimed the same way — the log's legs (`tab recap`) stay untouched, and the recap's footer assertion becomes "the focus switch and the way out survive at 24 cells" (`tab next block` is the widest rung's meaning; `? help` still ends every rung).
   - `TestJoinedFrameIntegrity` (`recap_test.go:1123-1350`): re-express its properties through the composer rather than through `m.recapBody()` + `recapBodyWidth(m.recap.vp)` + `recapWrappedHeights` — every composed block line measures exactly its block's width (each row is pre-wrapped to the block's interior before the box draws it, so no row can re-wrap into two screen rows), and the two column headings are read off the frame's block titles. Its digest subtest below keeps owning the canary table.
   - `TestRecapFoldBoundary` (`:1399+`): keep the shared 60/59 boundary exactly as it is, replace the stacked order's names (KPI, Position, Phases, Warming), keep the fits, and replace the 30x10 assertions with the design's single-block law (the focused block alone fills the band; Tab cycles; the frame still fits).
   - `TestRecapKPIRules` (`:2419-2578`): the one-grammar leg (`:2494-2505`) now asserts that `recapWarmingBody` delegates to `render.RecapWarmingLines` and that the root's Warming block rows carry those lines, and that `render.RecapCoverageLine` still agrees with the root's spelling of the same figure. Its two phase legs — adjacency (`:2420-2441`) and "empty: every figure prints its zero" (`:2443-2462`) — assert the PHASE body's `- `-prefixed literals, and this task keeps that body byte-identical: leave both legs alone here; task 2 re-aims them at the band's cards.
   - `TestRecapMeasuredPosition` (`:2598-2800`; the `const band = "Measured"` at `:2599` is its own): the per-figure card structure it asserts is exactly what (5) removes — `rows[1]` as a card's top rule (`:2647`), `measuredCardClause`/`measuredCardAt` over "loc 1,240 code" and "git: 3 modified" (`:2655-2665`), the run row's rail prefix (`:2712-2721`), the "left out:" clause on the card (`:2755`) and the heading ordering (`:2774-2795`). Rewrite it against the new shape: the unmeasured model asserts the KPI block carries its title in the top rule with no figure rows inside it (the heading-alone guarantee becomes the empty block's); the measured model asserts the figure lines and their `counted · …` clauses in the block's rows in the fixed order loc, git, build, test; the ordering guards read the block titles off the frame; the const becomes `"KPI"`. The two helpers (`measuredCardClause` `:3867`, `measuredCardAt` `:4015`) follow the shape — they locate a figure's rows and split its figure line from its qualification lines, with no border to find.
   - `TestRecapWrapFollow`'s root legs (`:5103-5167`, the first leg): the root's rows are now wrapped by the composer at the block's interior width and followed in line indices, so the leg asserts the same property (the selected row stays visible after every movement press) through the new path, against the focused block's viewport rather than `m.recap.vp`; the phase legs are task 3's.
   - The pre-page states (rule 11), now on the frame path: `TestRecapEmptyState` (`:356-415`) and `TestGoldenRecapEmpty` (`:1562-1593`) pin the outside-a-project state — the heading stays the frame's first row, the four fragments stay present (the composer wraps the body at the pane's width, and each fragment fits inside a wrapped line at 80 cells), the section names stay absent (a state page draws no block titles), and the frame still fits 80x24/45x24/30x10. Its last leg changes with the routing: Tab no longer leaves the recap (a state page has no block to focus, so the key is inert) — assert `m.view == viewRecap` after Tab, and drive Esc for the leave (view `viewLog`, planning source stopped). `TestGoldenRecapEmpty` freezes the new state frame and its `golden-recap-empty-80x24` digest is re-recorded in here. The load-error and loading legs (`live_test.go:647-678`) and the statement legs (`keys_test.go:243/275-283`) keep their contracts unchanged — the state rows and the statement keep their composition — and are re-run rather than rewritten.
   - The two digest tables: the LOG-side digests must not move — if any does, stop and find the leak. The recap-side entries are re-recorded in the task that moves their frame, each with a one-line comment naming what moved it (the window/border redesign, the footer's new ladder, the KPI/Warming rename): here `golden-recap-empty-80x24` and `golden-recap-measured-45x24` in the first table (the empty frame is the state page's; the 45x24 frame is the root's stacked design) and `golden-recap-empty-80x24` in the second; task 2 re-records the phase pair in the first table; task 3 the plan/buildoutput pair in the first table and `golden-recap-plan-80x24` in the second. A digest the executor cannot explain is a bug, not a regeneration.
   - Add the root's block test: at 80x24 the four blocks are boxed with their titles in the top rule, the focused block carries `◆` before its title, Tab moves it, Shift+Tab moves it back, Esc leaves to the log (assert `m.view == viewLog` and that the planning source stopped), the frames at 80x24/45x24/30x10 all fit their panes exactly (`assertFrameFits`), and at 45x24 all four blocks are stacked (no two blocks share a row) while at 30x10 only the focused one is drawn. Assert the allocation numbers from the design (KPI 8 / Phases 14 and Position 8 / Warming 14 at 80x24 in the wide layout — 8+14 is the 22-row band a 24-row pane leaves below the footer and the recap's breadcrumb row; KPI 4 / Position 4 / Phases 6 / Warming 8 at 45x24) on the placement, not on a frame.
   - Add the Position block's assertion beside it (rule 10, the locked CONTEXT decision): its rows, SGR-stripped, are `render.RecapPositionLines` followed by the progress line, in order (the one-body-two-surfaces equality extended to the block), and with the profile enabled every row carries its label dim and its value in the rule's tone — the fixture's `coverage 0% (0/2 plans)` amber (below 100%), the all-complete reading green — read through the one selector the phase band's Coverage card reads.
   - `keys_test.go:227/263/312` (`TestNoConfigNoFeature`, `TestConfigDisclosure`) — the recap overlay's group assertions still hold (they test the run bindings' presence, not the group count); re-run them and adjust only if a group index moved.
   - `test/cli_contract_test.go:414/507` and `test/live_tree_test.go:222`: the heading literal `"Attention"` becomes `"Warming"` — those sites assert heading presence only (`"\n"+heading+"\n"`), so the rename is the whole edit, and the new blank-line separators must leave the heading its own line (they do: the first entry still follows the heading directly). They assert no body line or line count, and this task adds none: the body literal the rename could have hidden is asserted in-process, at `recap_test.go:225` (the blocker marker becomes the • form).
   - Goldens: regenerate with a recap-scoped `-update` run and then AUDIT: the eight root-family frames move to the new design — `golden-recap-empty-80x24` among them, freezing the state page of rule 11 (the heading and its wrapped body, no border, no title rule), while the other seven freeze the block pages; the phase, kpi-phase, plan and build frames must change ONLY in their footer row (their bodies are byte-identical in this task). Check that with `diff <(git show HEAD:<file> | sed '$d') <(sed '$d' <file>)` per non-root golden — an empty diff is the proof, and any other movement means the block path leaked into a legacy level. The log-side goldens must show no diff at all.
  </action>
  <verify>
    <automated>go test ./internal/render/ -count=1</automated>
    <automated>go test ./internal/tui/ -run 'TestRecap|TestGoldenRecap|TestGoldenColourOverlay|TestViewSwitchState|TestHintLadder|TestJoinedFrameIntegrity|TestNoConfigNoFeature|TestBuildKey|TestConfigDisclosure' -count=1</automated>
    <automated>go test ./test/ -count=1</automated>
    <automated>_moved=$(git diff --name-only -- internal/tui/testdata/) && test -z "$(printf '%s' "$_moved" | grep -Ev 'golden-recap|golden-buildoutput')"</automated>
    <automated>grep -q 'BoxFocusMarker' internal/render/box.go && grep -q 'BoxTitled' internal/render/box.go</automated>
    <automated>grep -q 'RecapHeadingWarming = "Warming"' internal/render/recap_text.go</automated>
    <automated>! grep -q 'RecapHeadingAttention' internal/render/recap_text.go internal/tui/recap.go</automated>
    <automated>grep -q '◆' internal/tui/testdata/golden-recap-root-80x24.golden && grep -q 'KPI' internal/tui/testdata/golden-recap-root-80x24.golden && grep -q 'Warming' internal/tui/testdata/golden-recap-root-80x24.golden</automated>
    <automated>grep -q 'tab next block' internal/tui/testdata/golden-recap-root-80x24.golden</automated>
    <automated>grep -q 'no .planning/ found' internal/tui/testdata/golden-recap-empty-80x24.golden && ! grep -q '┌' internal/tui/testdata/golden-recap-empty-80x24.golden</automated>
    <automated>go test ./internal/tui/ -run 'TestGoldenColourOverlay' -count=1</automated>
    <automated>test -z "$(gofmt -l internal/render/box.go internal/render/text.go internal/render/recap_text.go internal/tui/recap.go internal/tui/recap_layout.go internal/tui/keys.go internal/tui/model.go internal/tui/view.go internal/tui/recap_test.go internal/tui/keys_test.go internal/tui/model_test.go internal/tui/view_test.go)"</automated>
  </verify>
  <done>At 80x24 the recap root is four titled blocks — KPI (with the loc and git groups borderless inside it) and Position in the same figure form, Phases, Warming — with the focused block marked by ◆ and the accent frame and focused on Phases on entry; Tab and Shift+Tab cycle the focus and only the focused block scrolls; j/k move the selection inside it and, at its path's end, scroll it; h/l pan it, 0 resets it, g/G jump inside it; Esc returns to the log through the same teardown Tab used; the Warming body carries • entries separated by one blank line and the mirror renders the same body under the heading Warming; colour is a pure overlay (the overlay test's strip-SGR equality holds) and the log's goldens are untouched; the 8 root-family goldens are re-frozen, the 4 other recap goldens differ from their previous bytes in the footer row alone, and both digest tables record the movement with a named reason while the log-side digests stay put. The pre-page states ride the same frame path (rule 11): the empty frame is the heading plus its pane-wrapped body with no border and no block title, the loading and load-error lines keep their literals, and the refused-configuration statement rides above the report as a head row — all of them exactly the pane at every tier.</done>
</task>

<task type="auto" tdd="false">
  <name>Task 2: The phase page — KPI band + two wave columns, with the shared figure helpers</name>
  <files>internal/render/recap_text.go, internal/tui/recap.go, internal/tui/recap_test.go, internal/tui/testdata/golden-recap-phase-80x24.golden, internal/tui/testdata/golden-recap-kpi-phase-45x24.golden</files>
  <action>
Migrate the phase level onto the mechanism and give it its band.

(1) `internal/render/recap_text.go` — the figure helpers the cards read, so a card's value and the mirror's line cannot drift:
```go
func RecapCoverageFigure(c gsd.Coverage) string      // "0% (0/1 plans)"
func RecapVerificationFigure(f gsd.Flags) string     // "0 gaps · 0 human checkpoints"
func RecapBlockedUATFigure(f gsd.Flags) string       // "0"
```
and rewire the lines to compose from them: `RecapCoverageLine(m)` = `"coverage " + RecapCoverageFigure(m.Totals.Coverage)`; `RecapWarmingLines` uses `"  • verification: " + RecapVerificationFigure(f)` and `"  • blocked UAT: " + RecapBlockedUATFigure(f)`. The label spellings therefore live in exactly one place, and each card is `title = label, figure = the helper`.

(2) `internal/tui/recap.go` — `recapPhaseBody` returns a `recapPage`:
   - `head`: the phase's own identity row (`recapPhaseRow` + its inline divergence annotations) — the mirror's row, unboxed chrome above the band, exactly as today.
   - `cards`: `Coverage` / `Verification` / `Blocked UAT`, with the figures from the helpers and the tones of the colour map — coverage green at 100% and amber below it (read through the `recapCoverageTone` selector task 1 introduced, which the Position row reads too — one rule, two surfaces), verification green at zero gaps and zero checkpoints and amber above (gaps are the warn tier; a phase with failures is in progress, not blocked), blocked UAT green at zero and red above. The old indented coverage and roll-up lines are exactly what these three cards replace: delete `recapAttentionLine` (now dead) and the phase-local coverage spelling, and re-aim the one-grammar assertion at `render.RecapCoverageFigure` (the mirror's line ends with the card's figure) and `render.RecapVerificationFigure`/`render.RecapBlockedUATFigure` (same rule).
   - `blocks`: the wave groups split `ceil(g/2)` into the left block and the rest into the right, each block titled from its own groups (`Waves 1–2`, `Wave 5`, `Waves 3–?` when the undeclared group is in it), left = column 0, right = column 1, weights 1:1, stacks 0:1, primary = the left block. A phase with no plans gets ONE block spanning the full width, titled `Waves`, carrying the dim no-plans line. The wave headers stay selectable rows carrying the phase-scoped wave key, the plan rows keep their ids, the fold state (`collapsed`) is untouched, and each block's rows are built exactly as today's single body built them — this is a re-grouping, not a re-derivation.
   - The level's cursor path spans both blocks: the focused block's ids are its own, and Tab between the two wave blocks is what lets the reader walk a long phase without a page scroll.

(3) `internal/tui/recap_test.go` and the two phase goldens:
   - `TestRecapKPIRules`'s phase legs — adjacency (`:2420-2441`), "empty: every figure prints its zero" (`:2443-2462`) and the 45-cell subtest's literal list (`:2517-2520`) — assert the phase body's `- `-prefixed literals, which this task deletes with `recapAttentionLine` (task 1 deliberately left them alone). Re-aim them at the three cards: each card's title and figure read off the frame, the zero-prints guarantee kept (a phase with no facts still renders `0% (0/1 plans)`, `0 gaps · 0 human checkpoints`, `0`), and the fixed order (coverage, then verification, then blocked UAT) held at both 80x24 and 45x24.
   - `TestRecapKPILevels`'s phase assertions and `TestRecapFoldBoundary`'s phase leg follow the new layout (the identity row above the band; the two wave blocks side by side at 80x24, stacked below 60).
   - The phase's 45x24 golden freezes the narrow rendering: three one-line cards (the band is 3 rows) over the two stacked wave blocks; the 80x24 golden freezes the three-across cards over the two wave columns.
   - Regenerate with `go test ./internal/tui/ -run 'TestGoldenRecap|TestRecap' -update`, then audit that only the two phase goldens moved in this task (plus any frame the phase tests render inline, which are assertions rather than fixtures). If the plan or build goldens move here, the phase page's page-builder leaked into them — fix it rather than re-freezing.
   - Re-record the first digest table's two phase entries (`golden-recap-phase-80x24`, `golden-recap-kpi-phase-45x24`) with their one-line reasons; every other entry of both tables stays untouched in this task.
  </action>
  <verify>
    <automated>go test ./internal/render/ -count=1</automated>
    <automated>go test ./internal/tui/ -run 'TestRecapKPI|TestRecapFoldBoundary|TestGoldenRecap|TestRecapPhase' -count=1</automated>
    <automated>test "$(git diff --name-only -- internal/tui/testdata/)" = "internal/tui/testdata/golden-recap-kpi-phase-45x24.golden
internal/tui/testdata/golden-recap-phase-80x24.golden"</automated>
    <automated>grep -q 'Coverage' internal/tui/testdata/golden-recap-phase-80x24.golden && grep -q 'Verification' internal/tui/testdata/golden-recap-phase-80x24.golden && grep -q 'Blocked UAT' internal/tui/testdata/golden-recap-phase-80x24.golden</automated>
    <automated>grep -q 'RecapCoverageFigure' internal/render/recap_text.go && grep -q 'RecapVerificationFigure' internal/render/recap_text.go && grep -q 'RecapBlockedUATFigure' internal/render/recap_text.go</automated>
    <automated>! grep -rn "recapAttentionLine\|recapCoverageLine" internal/tui/recap.go</automated>
    <automated>test -z "$(gofmt -l internal/render/recap_text.go internal/tui/recap.go internal/tui/recap_test.go)"</automated>
  </verify>
  <done>The phase page is its identity row, a three-card KPI band in the colour map's tones, and its waves split across two independently scrolling titled blocks (one block spanning the width when there are fewer than two wave groups); the cards' figures are the mirror's own figures, composed from three shared helpers so a card and a line cannot spell the same number twice; the phase's goldens freeze the wide (three-across over two columns) and narrow (one-line cards over stacked blocks) renderings, and no other golden moved.</done>
</task>

<task type="auto" tdd="false">
  <name>Task 3: The plan page and the build page, the legacy path deleted, and the whole-surface audit</name>
  <files>internal/tui/recap.go, internal/tui/recap_layout.go, internal/tui/columns.go, internal/tui/view.go, internal/tui/recap_test.go, internal/tui/testdata/golden-recap-plan-80x24.golden, internal/tui/testdata/golden-buildoutput-80x24.golden</files>
  <action>
Finish the migration and delete what it replaces, so the recap has one drawing path and the plan asks no question about which one is live.

(1) `internal/tui/recap.go` — the plan level's page: `head` = its two identity rows (`Plan <id>`, `file: <file>` — today's identity block, unboxed) ; `cards` = `Status` / `Wave` / `Autonomy` with the figures the model publishes (`plan.Status` or the absent literal, the wave or `not declared`, `auto`/`human` from the autonomy pointer — an absent autonomy keeps its absent spelling, never a default that reads as a claim) and the tones of the colour map (complete green, in progress amber, blocked or any other non-empty red, an absent value dim; `human` amber — a human checkpoint is the warn tier, not a failure); `blocks` = `Execution` (column 0, weight 2, stack 0, primary — status, wave, the depends_on entries and the autonomy, exactly today's lines), `Must haves` (column 0, weight 3, stack 1 — today's must_haves lines), `Summary` (column 1, weight 1, stack 2 — today's summary block). The blocks' rows are today's lines regrouped; no figure is recomputed, and a plan with no summary still renders its absence rather than nothing.

(2) The build page's page: one block titled `Build` or `Tests` (the run kind; a small switch, no new vocabulary), no cards, no head beyond today's identity line if one exists. Its body is today's content, unchanged.

   <!-- planner-discipline-allow: m.recap.vp -->
   <!-- planner-discipline-allow: recapScrollsViewport -->
   <!-- planner-discipline-allow: recapWrappedHeights -->
   <!-- planner-discipline-allow: recapBodyWidth -->
(3) Delete the legacy path now that every level is a page and every state is a page of its own: the `m.recap.vp` field and every read of it, the `body()` branch that returned `vp.View()` (view.go's recap arm becomes a single `return m.recap.frame`), `recapScrollsViewport`, `recapWrappedHeights`, `recapBodyWidth`, `recapCardWidth` if it survived task 1, and the flat-body arms of `recapPage`'s switch. The pre-page states are already on the frame path (task 1's state arm, rule 11): after the deletion their composition is the only path they have, and nothing else may grow a second one — there is no viewport left for a state to be published through, and no state has an offset to restore. `recapPaneWidth` becomes a function of the placement's width. `columns.go` keeps `columnWidths`/`columnPad` and gains the n-column width helper the placement needs (2 columns keep the 3/5 split exactly as today; 3 columns split in equal thirds with the remainder to the last); `joinColumns`' identity rule is preserved — identity rides the LEFT block of a row — and a block in the right column carries no marker (its rows are plain), which the composer enforces rather than assumes.
   The one-owner rule survives the deletion intact: no key both moves the selection and scrolls a block, and a block's viewport is written only by the publish or by the key that the cursor could not consume.

(4) `internal/tui/recap_test.go` — the plan and build legs, and the final audit:
   - `TestRecapPlanPage`-shaped assertions (or the existing plan-page legs) move to the new frame: the band's three cards, the two columns, per-block scroll (a movement key scrolls the focused block only), and the 45-cell guarantee that survives the redesign: at 45 cells the blocks stack and every published line is still reachable inside its own block by the keyboard alone (the old test asserted this by the viewport's wrap; assert it now by driving the focused block and reading the frame).
   - The plan page's no-pan assertion (`:4899-4923`) becomes the plan page's pan assertion: at 45 cells a block's own content pans inside the block when `l` is pressed, the cursor does not move, and the frame still fits.
   - `TestRecapWrapFollow`'s phase/plan legs are re-expressed through the composer (the selected row stays visible after every movement press, at every tier).
   - The digest tables' recap entries are re-recorded a second time with their reasons; the log entries still must not move.
   - Regenerate the two remaining recap-family goldens (`golden-recap-plan-80x24`, `golden-buildoutput-80x24`) with the recap-scoped `-update` run and audit the diff scope against `git diff --name-only internal/tui/testdata/`: the two files, nothing else. Re-record their entries with their reasons — the first digest table's `golden-recap-plan-80x24` and `golden-buildoutput-80x24` and the second table's `golden-recap-plan-80x24` — and confirm the eight log entries in the second table are still the pre-plan digests. The state pages need no test change beyond re-running: rule 11's composition is asserted by the task-1 tests, and no assertion anywhere holds a state page's offset. The 10 already-redesigned recap goldens must NOT move again in this task — if one does, the migration changed a frame it was not supposed to reach (a placement default, a title, a shared draw path) and it is a bug to find, not to re-freeze.
   - Full gate: `go test ./... -count=1` green, `gofmt` clean, and the reference check that no `Attention`-named symbol or literal survives anywhere in the shipped tree (`grep -rn` over `internal/` and `test/`, the summary-level `précédent` names included — the phase-local helper this plan deletes and the function this plan renames are the two that used to carry it). <!-- planner-discipline-allow: Attention --> The literal above is the old section name this task removes, named here so the audit has a subject.
  </action>
  <verify>
    <automated>go test ./... -count=1</automated>
    <automated>test "$(git diff --name-only -- internal/tui/testdata/)" = "internal/tui/testdata/golden-buildoutput-80x24.golden
internal/tui/testdata/golden-recap-plan-80x24.golden"</automated>
    <automated>! grep -q "m.recap.vp\b" internal/tui/recap.go internal/tui/view.go internal/tui/model.go</automated>
    <automated>! grep -rn "recapScrollsViewport\|recapWrappedHeights\|recapBodyWidth" internal/tui/recap.go</automated>
    <automated>grep -q 'Execution' internal/tui/testdata/golden-recap-plan-80x24.golden && grep -q 'Status' internal/tui/testdata/golden-recap-plan-80x24.golden</automated>
    <automated>grep -rc '◆' internal/tui/testdata/golden-recap-plan-80x24.golden</automated>
    <automated>test -z "$(gofmt -l internal/tui/ internal/render/)"</automated>
  </verify>
  <done>The plan page is its identity rows, a three-card band (Status, Wave, Autonomy) and two independently scrolling columns (Execution + Must haves | Summary), the build page is a single titled block, and the recap draws every level through the one block path: no per-level viewport, no wrap-height table, no reader-level scroll switch survives; every recap-family golden is re-frozen as a designed frame while the log's are untouched; the full suite is green and the old section vocabulary is gone from the shipped tree.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| keyboard -> the recap's key router | The untrusted input is a keypress, matched against the bound set before any behaviour. This plan adds no input, no parsing and no new source of bytes: the new bindings (shift+tab, h/l/0, g/G) are matched through the same `keyMatches` gate as the shipping ones. |
| `.planning/` bytes -> the rendered frame | Unchanged: every figure still arrives on the parsed model and nothing is recomputed (D-12). The redesign changes presentation only, so a hostile or malformed artifact reaches exactly the surfaces it reached before. |
| none (no new external surface) | No filesystem write, no process, no network, no clipboard path is added, and the read-only invariant is untouched. No package is installed and `go.mod` does not change. |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-260916bej-01 | Tampering | Golden fixtures under `internal/tui/testdata/` | medium | mitigate | Regeneration is scoped (`-run 'TestGoldenRecap\|TestRecap' -update`) and each task's gate names exactly which fixtures may move; the non-root frames are additionally proven to have changed only in their footer row by a `git show` + `sed '$d'` diff, and the log-side fixtures must show no diff at all. The two digest tables re-freeze the recap entries with a named reason and keep the log entries frozen, so a leak into the log fails loudly. |
| T-260916bej-02 | Repudiation | The superseded no-pan contract (D-04) | medium | mitigate | The rule change is explicit rather than silent: `TestRecapNoPan` is replaced by `TestRecapBlockPan` (inverted, not deleted), the plan page's pan assertion is rewritten in the same plan, and the recap's ladder/overlay now advertise the pan keys, so the frame's behaviour and the documented keys cannot disagree. |
| T-260916bej-03 | Denial of Service | Frame composition on the write path | low | mitigate | Composition happens only in `recapPublish` (a keypress, a resize, a refresh — all events, never a timer) and its result is cached in `m.recap.frame`; `View()` slices the cache, so the redraw count is O(height) and the near-zero idle CPU promise holds. Per-block viewports are sized from the placement, so a resize re-places once rather than per block per frame. |
| T-260916bej-04 | Information disclosure | Colour as the only signal | low | mitigate | Every meaning that colour carries has a printable counterpart (the ◆ focus marker, the glyphs, the `counted` provenance word), asserted by the monochrome goldens and the overlay's strip-SGR equality; a NO_COLOR pane loses no information. |
| T-260916bej-SC | Tampering | Package-manager installs (npm/pip/cargo) | low | accept | No package installation and no dependency change: the plan uses the standard library and the modules already pinned in the tree (bubbletea v2, bubbles v2, lipgloss v2.0.5, x/ansi). |

No threat in this plan reaches the configured blocking threshold (`security_block_on=high`); none is rated high.
</threat_model>

<verification>
- `go test ./internal/render/ -count=1` and `go test ./internal/tui/ -count=1` pass after every task (the package is green at each commit).
- `go test ./test/ -count=1` passes at task 1 with the mirror's renamed section heading (the e2e sites assert heading presence, never body counts); `go test ./... -count=1` is the plan's final gate at task 3.
- The pre-page states are drawn on the frame path at every tier (rule 11): the empty golden carries the heading and its pane-wrapped body with no block chrome, the load-error and loading literals keep their frames, and the refused-configuration statement still rides above the report — the check task 3's deletion rests on.
- `git diff --name-only -- internal/tui/testdata/` after each task lists exactly the fixtures that task names, and never a log-side golden.
- `go test ./internal/tui/ -run TestGoldenColourOverlay -count=1` proves colour is a pure overlay: stripping the SGR from every coloured frame returns the monochrome golden byte for byte.
- `assertFrameFits` passes at 80x24, 45x24 and 30x10 for every level: the frames are exactly their pane's height and never wider than their pane's width.
- The design block's numbers are asserted on the placement, not on a frame: the root at 80x24 allocates 8/14 per column (the whole 22-row band a 24-row pane leaves below the footer and the recap's breadcrumb row), at 45x24 allocates 4/4/6/8, and at 30x10 draws the focused block alone.
- No `Attention`-named symbol or literal survives in the shipped tree; the log-side canary digests are unchanged.
</verification>

<success_criteria>
- The three surfaces are designed: the root's four blocks, the phase page's band + two wave columns, the plan page's band + two columns, every block bordered with its title in the top rule, every frame exactly its pane.
- Focus is real and monochrome-safe: Tab/Shift+Tab cycle the drawn blocks, the focused block carries ◆ and the accent frame, the primary block is focused on entry at every level, and each level restores the place it was left at (cursor, scroll and pan per block).
- Scrolling is per block and never page-level: j/k move the selection inside the focused block (falling through to its scroll at the path's end), page/half-page keys step by its height, h/l pan it, 0 resets it, g/G jump inside it.
- Esc leaves the recap at the root through the same teardown as Tab (no planning source outlives the view) and ascends a level below it; Tab from the log still opens the recap.
- KPI and Warming are the new section names on both surfaces, the Warming body carries • entries one blank line apart, and the mirror's e2e heading literals follow the rename while the body change is asserted in-process at the bullet literal's own site.
- Every state the view can be in is drawn: the pre-page states (loading, load error, outside-GSD, refused configuration) compose through the same frame path as the pages, each exactly the pane, with the statement riding above the report rather than replacing it.
- Colour is semantic and never load-bearing: accent chrome, green ok/complete/zero, amber in progress, red blocked, dim labels; the strip-SGR equality holds at every tier.
- Narrow panes degrade by the design's ladder (stack below 60, one-line cards below 64, single-block mode when the band cannot hold every block) with no page scroll anywhere.
- The whole tree is green, one drawing path survives, the 12 recap-family goldens are re-frozen deliberately, and the log's goldens and digests never moved.
</success_criteria>

<output>
Create `.planning/quick/260916-bej-design-ui-enhancement-the-3-screens-reca/260916-bej-SUMMARY.md` when done.
</output>
