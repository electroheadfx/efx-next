# Quick Task 260916-bej: Design UI enhancement — recap / phase / plan screens - Research

**Researched:** 2026-09-16
**Domain:** TUI design pass — bubbletea v2.0.9 / lipgloss v2.0.5 / bubbles v2.2.1 + the in-repo `internal/render` primitives
**Confidence:** HIGH (every integration point read first-hand; no new dependencies; module cache used as the API source of truth per constraint)

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions (verbatim)

#### Section naming & wording
- "Measured" block header → "KPI" (`recapMeasuredHeading` in internal/tui/recap.go).
- "Attention" block header → "Warming" — the user was asked explicitly and confirmed the exact string "Warming" is INTENTIONAL (not a typo for "Warning").
- Warming block body: one blank line between each section (each blocker entry); replace the "-" marker with "•".
- The heading constants are shared between the TUI and the `efx-next text` mirror — renames follow the one-grammar discipline and stay in sync across both surfaces.

#### Recap root — block layout & fit
- Keep the current block set and 2-column split: left column = KPI (loc figures), git stats, Phases; right column = Position, Warming.
- "Position" gets the same KPI-style presentation as the figure blocks (it is a stats block, not prose).
- The blocks must FIT the viewport: no page-level scroll. Each block has its own internal scroll.
- Block titles are embedded in the top border (`─── KPI ───`) to save vertical space.

#### Focus & scroll model
- Primary block starts focused on entry: recap root → Phases; phase/plan detail → the waves/plans block.
- Inside the recap family, Tab / Shift+Tab cycle focus between blocks.
- Esc escapes the recap family back to the log view (from the recap root; at deeper levels Esc keeps stepping up a level as today).
- From the log view, Tab still opens the recap (unchanged).
- j/k move the selection within the focused block and only that block scrolls (selection-follows-scroll); page keys (space/b, d/u) and g/G also act inside the focused block. No global scroll exists anywhere.

#### Phase & plan screens — layout
- KPI band across the top: coverage, verification (gaps / human checkpoints), blocked UAT — as colored KPI cards.
- Waves split into TWO independently scrolling columns below the band (waves 1–2 | waves 3–4 …).
- Plan detail screen: same treatment (KPI band + 2-column body, own scroll per block).

#### Color system
- Accent chrome + semantic values: block titles/borders carry a signature accent (violet/pink family, lipgloss-example vibe); KPI values carry meaning colors — green ok/complete, amber in-progress/warn, red blocked; dim for labels and secondary text.
- Titles inside the border (see above).
- Must degrade cleanly under NO_COLOR / non-TTY — the existing `render.Profile` gate is the one color switch.

#### Narrow panes
- Below a width threshold (~64 cols, exact value Claude's discretion) the 2-column screens stack their blocks into one vertical column; every block still scrolls internally, Tab still cycles, h/l still pan inside the focused block. Never a global scroll.

### Claude's Discretion (verbatim)
- Exact accent hue, exact stack threshold, KPI card internals (single- vs two-line), focus-highlight treatment, Tab cycle order, plan-detail column contents, and how the existing tests/golden files are updated.

### Deferred Ideas (OUT OF SCOPE)
- None stated in CONTEXT.md.
</user_constraints>

## Summary

The redesign is a **restructuring of the recap family's render/post-scroll pipeline**, not a new-library task: no new dependencies are needed, and lipgloss's own border machinery should NOT be used — the project styles with its own raw-SGR palette + one `render.Style` gate (`internal/render/text.go:80-85`) and one profile switch (`render.Profile`, `internal/render/color.go:13-20`). lipgloss in this codebase is used only for width measurement and one `JoinHorizontal` call.

The hard constraints, all verified first-hand:

1. **lipgloss v2.0.5 has no title-in-border API.** The titled rule (`─── KPI ───`) must be composed manually — best inside the existing `render.Box` primitive (`internal/render/box.go:89`), which already guarantees "every emitted line measures exactly the requested width in cells" and draws borders "in printable runes rather than in colour" (box.go:11-15).
2. **bubbles viewport has no focus concept and `SoftWrap=true` makes `SetXOffset` a no-op** (`viewport.go:552-553`). The locked "h/l pan inside the focused block" therefore requires `SoftWrap=false` on the new per-block viewports, which changes the follow math from wrapped-line units (`recapWrappedHeights`, recap.go:700-709) to line indices, and invalidates `TestRecapNoPan` (recap_test.go:4931-4977) as written.
3. **The "one body, two surfaces" equality contracts** (Warming body: recap.go:1560 + recap_text.go:96-106; coverage line: recap.go:1605-1607) mean the Warming rename/bullets must land on both the TUI and the mirror in one change; "Position as KPI" must remain an overlay on the same logical lines or that equality must be deliberately rewritten.
4. **The vertical allocation of the fixed pane height across N blocks is not fixed by CONTEXT** — it is the main unresolved design decision (see Open Questions).

**Primary recommendation:** Extend `render.Box` with a titled variant (title embedded in the top rule, printable runes, exact-width contract preserved); give `recapState` a per-block viewport map with `SoftWrap=false`; make focus a model field cycled by a new recap-scoped Tab/Shift+Tab route placed below the existing log-side Switch route; compose each block once per publish/size event (never per frame) to keep the renderer's frame-skip; regenerate all goldens with `go test ./internal/tui/ -run TestGolden -update` and update the two sha256 digest canary tables deliberately.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Titled block chrome (border + title + accent) | `internal/render` primitives | — | The one place borders and the SGR gate live; keeps strip-SGR == monochrome invariant testable |
| Per-block viewports, focus model, scroll | `internal/tui` (recap.go/columns.go/view.go/model.go) | — | Viewport ownership and key routing are model concerns (Pitfall 8: one owner per viewport) |
| Colour semantics (green/amber/red/accent) | `internal/render` SGR constants + `render.Style` gate | `internal/tui` call sites | Single gate: colour is a pure overlay on logical content |
| Text mirror parity (`efx-next text`) | `internal/render/recap_text.go` | `internal/tui/recap.go` bodies | D-10 one-grammar: both surfaces render the same composed bodies |
| Size/width arithmetic | `internal/tui` (`columnWidths`, `recapPaneWidth`) | — | One width computation per surface, read by join, card width and gates |

## Findings

### Q1 — lipgloss v2.0.5 API (module cache: `~/go/pkg/mod/charm.land/lipgloss/v2@v2.0.5`)

**(a) Bordered box with a title in the top border — NO such API in v2.0.5.** The only border setters are per-side toggles:
- `func (s Style) Border(b Border, sides ...bool) Style` [VERIFIED: set.go:490]
- `func (s Style) BorderTop(v bool) Style` [VERIFIED: set.go:529]

There is no title/TopTitle concept. The official layout example also does not embed titles in borders (it joins bordered panels with the label as interior content) [CITED: raw.githubusercontent.com/charmbracelet/lipgloss/master/examples/layout/main.go]. The standard technique is: render content with `Border(...)` + `BorderTop(false)`, hand-compose the top rule (corner + dashes + `" title "` + dashes + corner), and `JoinVertical`. **Recommended route in this repo:** extend `render.Box` (box.go:89) with a `Title` parameter instead — the primitive's contracts already are exactly the ones this design needs: every line measures exactly the requested width (box.go:11-13), border drawn in printable runes not colour (box.go:14-17), ANSI-aware wrap that survives strip-SGR (box.go:83-88). The rename-relevant constants for the rule are exported: `BoxTopLeft = "┌"`, `BoxTopRight = "┐"`, `BoxHorizontal = "─"` [VERIFIED: box.go:32-38], `BoxInset = 4` [VERIFIED: box.go:50], `boxMinWidth = BoxInset + 2` [VERIFIED: box.go:67].

**(b) N panels side by side / width distribution:**
- `func JoinHorizontal(pos Position, strs ...string) string` [VERIFIED: join.go:28]; `func JoinVertical(pos Position, strs ...string) string` [VERIFIED: join.go:116]. No grid primitive — the caller budgets the widths.
- In-repo precedent already does both halves: `columnWidths` splits a body width 3/5 with an exact remainder [VERIFIED: columns.go:61-72]; the one existing join call is `lipgloss.JoinHorizontal(lipgloss.Top, left, columnGap, right)` at [VERIFIED: internal/tui/view.go:396].
- The current fold doctrine ("wraps each side to its own width FIRST and pairs the wrapped lines afterwards", because one soft-wrapping viewport would interleave columns) lives in `joinColumns` [VERIFIED: columns.go:8-19, 143-166] and `columnPad` refuses to emit an over-wide line [VERIFIED: columns.go:182-192]. With per-block viewports each block pre-composes inside its own width, so the join becomes a straight pairing of same-width block lines — the interleave hazard disappears, but the exact-width guarantee must stay (the frame tests assert it).
- lipgloss `Style.Width/Height/Size` exist on the pure-value Style, but note the project's `Style.Render` is NOT profile-aware; downsampling only happens via `lipgloss.Writer`, which is bypassed when strings are handed to bubbletea. Project rule stands: `render.Style(s, sgr, enabled)` is the one gate; never lipgloss colours.

**(c) Focused vs unfocused panel styling:** no component focus exists; it is two pure Style/SGR variants chosen by model state. In-repo precedent: `recapSectionHeader` styles a heading through the gate — `render.Style(title, render.SGRBoldYellow, m.profile.Enabled)` [VERIFIED: recap.go:1014-1016]. Constraint to carry into the plan: the strip-SGR overlay invariant (`TestGoldenColourOverlay`) means the focused/unfocused distinction must ALSO be legible without colour (bold/weight, marker, or rule variant), per the box.go doctrine "the border is drawn in printable runes rather than in colour … Colour is never the only signal" [VERIFIED: box.go:14-17].

**(d) Semantic colours / adaptive light-dark:** lipgloss v2 offers `type LightDarkFunc func(light, dark color.Color) color.Color` [VERIFIED: color.go:174], `func LightDark(isDark bool) LightDarkFunc` [VERIFIED: color.go:205], `func HasDarkBackground(in term.File, out term.File) bool` [VERIFIED: query.go:86]. **Recommendation: do not adopt any of it.** The project has exactly one colour switch (`render.Profile`, color.go:9-20) and an ANSI-16 SGR palette (text.go:21-33). Violet/pink is not an ANSI-16 hue; the nearest expressible family is magenta (SGR 35 / bright SGR 95). Staying ANSI-16 avoids introducing a downsampling question the current palette never had to answer (256-colour SGR `38;5;n` assumes a terminal tier beyond "colour is on"). Exact hue is Claude's discretion — recommend the magenta family through new SGR constants + the existing gate. [ASSUMED: no colour-degradation tests exist beyond the Enabled on/off gate today; see Assumptions.]

### Q2 — bubbles viewport v2.2.1 (module cache: `~/go/pkg/mod/charm.land/bubbles/v2@v2.2.1`)

- **Multiple viewports in one model: yes, and already the norm here.** `viewport.Model` is a plain value — `func New(opts ...Option) (m Model)` [VERIFIED: viewport.go:43]; `func (m Model) Update(msg tea.Msg) (Model, tea.Cmd)` is a value receiver [VERIFIED: viewport.go:656], so every block's update must reassign its own copy. One-owner-per-viewport is an existing product pitfall (Pitfall 8, cited at recap.go:199-201).
- **No focus concept in the package.** `Update` routes keys via its DefaultKeyMap unconditionally; routing is the caller's job. The recap already does cursor-first gating in `recapKey` [VERIFIED: recap.go:290] and the help viewport routes only when `m.mode == modeHelp` [VERIFIED: model.go:1331-1337]. Focus gating = dispatch to exactly one block's `Update`.
- **`SoftWrap` is the load-bearing flag:** `SoftWrap bool` [VERIFIED: viewport.go:59]; `SetXOffset` returns immediately when it is true [VERIFIED: viewport.go:552-553]. The current recap viewport sets `vp.SoftWrap = true` for its whole life [VERIFIED: recap.go:263 with doctrine at 214-218: "Soft wrap is on for the viewport's whole life: under it a long line wraps instead of being cut and SetXOffset is a no-op, which is the whole of D-04's wrap-not-pan rule"].
- **Consequence for the locked design:** "h/l still pan inside the focused block" (CONTEXT) requires `SoftWrap=false` on block viewports. That flips:
  - follow math from wrapped-line units (`recapWrappedHeights`, recap.go:700-709; `recapFollowCursor`, recap.go:732-752) to line indices (the log-style follow);
  - long lines from wrap to cut inside a block (viewport.go:274 branch);
  - the `TestRecapNoPan` contract (recap_test.go:4931-4977) — it asserts the recap ladder/help name no pan keys AND that no recap frame at 80x24/45x24/30x10 carries `XOffset != 0`; it must be rewritten to the new contract (pan exists in the focused block; no frame has a *global* horizontal offset; the log's pan untouched). The no-pan doctrine comments (recap.go:214-218, recap.go:283-284) must be updated with it.
  - Alternative (keep SoftWrap=true): h/l is vacuously a no-op — contradicts the locked decision; not recommended.
- **Sizing:** each block viewport must be sized per block; today `syncRecap` sizes the ONE viewport to pane width × body rows [VERIFIED: model.go:1143-1152]. `Body()` today returns `strings.Split(m.recap.vp.View(), "\n")` [VERIFIED: view.go:177-181] — this is the single line where N block views replace one.

### Q3 — Integration points (all read this session; anchors verified)

**internal/tui/recap.go (2171 lines — the core):**
- `recapState` struct 202-258; the single field to be replaced by a per-block store is at 219 (`vp viewport.Model`), doctrine 214-218 [VERIFIED].
- `newRecapState()` 261-269 (`vp.SoftWrap = true` at 263) [VERIFIED].
- `recapKey` 290; Esc branch ~296-300 calls `m.ascend()`; `ascend()` at 446 is a no-op at root today — the new "Esc at root exits to log" must reuse `cycleView`'s lifecycle (see model.go) rather than inventing a second exit path, or the planning source leaks.
- `recapPublish` 650-658 — the single write path (`SetContentLines` → `SetYOffset` → follow → store) [VERIFIED]; becomes the per-block publish loop.
- `recapLines` 665-676, `recapMarkerText` 683-688, `recapWrappedHeights` 700-709, `recapBodyWidth` 716-722, `recapFollowCursor` 732-752, `recapBodyRows` ~768 [VERIFIED].
- `recapBody` 786 (config statement prepend), `recapBodyRows`/bands at ~768-793.
- `recapSectionHeader` 1014-1016 — the current title styling site [VERIFIED].
- `recapRootRows` 1043, `recapRootSections` 1068, `recapRootFold` 1106-1119 [VERIFIED] — the fold (left: Measured+gits+Phases, right: Position+Attention) and its blank-row separators.
- `recapColumnGeometry` 1125-1136, `recapPaneWidth` 1144-1150 [VERIFIED] — reuse the same width arithmetic for the blocks.
- `recapPhaseBody` ~1169, `recapPlanBody` ~1281 — the two detail bodies that gain the KPI band + 2 scrolling wave/plan columns.
- `recapAttentionBody` 1562-1570 and `recapAttentionLine` 1579-1585 [VERIFIED: quoted above in the invariant list] — the Warming body; `RecapAttentionLines` in recap_text.go:96-106 renders the mirror twin with the same `RecapIndent+"- blocker: "` marker [VERIFIED: recap_text.go:99].
- `const recapMeasuredHeading = "Measured"` at 1616 [VERIFIED] — TUI-only constant ("the headless mirror carries no measured value", 1612-1615); the KPI rename touches the TUI and its tests only, NOT the mirror.
- `measuredFigureRows` ~1745-1760 (uses `render.Box` for cards), `recapCardWidth` 1772 [VERIFIED anchors].

**internal/tui/columns.go** — `columnGeometry` 35-43, `columnWidths` 61-72, `columnRowLines` 86-111, `columnLines` 117-123, `joinColumns` 143-166, `columnPad` 182-192 [VERIFIED].

**internal/tui/view.go** — `twoColumnWidth = 60`, `columnGap = "  "` [VERIFIED: 82-85]; `render()` 114-135; `body()` recap branch 177-181 [VERIFIED]; `footer()` recap branch 197-205 (passes `""` as counter, `hintLadder(viewRecap)`); `helpBody` join at 396 [VERIFIED].

**internal/tui/keys.go** — `Switch: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "recap"))` [VERIFIED: 106]; `switchHint` 175-179 [VERIFIED]; `fullHelp` recap branch 207-221; `hintLadder` recap branch ~242-260. The recap ladder/help is what documents `tab` today and must document the new focus cycle inside the recap.

**internal/tui/model.go** — `Options{Profile}` 90 / `profile` 162; `syncRecap` 1143-1152 [VERIFIED]; `cycleView` 1202-1221 — Tab from the log enters the recap (`setView`, arms loc walk, batches `enterRecap()` + `startMeasuredRefresh()`), Tab from the recap stops the planning source and returns to the log [VERIFIED]; Switch routing at 1339-1344 sits ABOVE the per-view tables [VERIFIED: "The view cycle sits above the per-view tables and below the mode ladder" 1339-1341]. New routing shape: log → Tab enters recap (unchanged); inside recap → Tab/Shift+Tab cycle focus; Esc at root reuses the `cycleView`-exit lifecycle.

**internal/render/** — `box.go` (all quoted above), `color.go` Profile 13-20 + ProfileFrom 32-38, `text.go` SGR palette 21-33 + `Style` 80-85, `recap_text.go` headings 28-32 + `RecapIndent = "  "` 35 + attention body 96-106.

**Rename propagation (must-fix list):**
- "Attention" → "Warming": `render.RecapHeadingAttention` (recap_text.go:31), TUI use site recap.go:1090 (via `recapSectionHeader`), e2e literals at test/cli_contract_test.go:414, test/cli_contract_test.go:507, test/live_tree_test.go:222 (`[]string{"Position", "Phases", "Attention"}`), and the recap goldens.
- "Measured" → "KPI": recap.go:1616 only (TUI + its tests; recap_test.go references the constant at many sites — 656, 711-773, 1093, 1185-1196, 1410-1482, 1519, 2599 (`const band = "Measured"` literal), 3467-3531).
- Warming body: bullet + blank lines change BOTH recap.go:1564-1566 and recap_text.go:99 in the same commit (equality contract at recap.go:1560).

### Q4 — Colour profile plumbing (TUI side)

- `render.Profile{Enabled, Terminal}` [VERIFIED: color.go:13-20]; `ProfileFrom(mode, stdout)` is "the only place in the binary that probes the terminal or reads the colour-off environment variable" [VERIFIED: color.go:22-38]; invoked once at startup: `render.ProfileFrom(*colorMode, os.Stdout)` in `runTUI` [VERIFIED via prior read: cmd/efx-next/main.go:80, passed through tui.Options].
- TUI side: `m.profile` (model.go:162) gates every styled span through `render.Style(s, sgr, m.profile.Enabled)` — existing sites include recap.go:669, view.go:145-146/161. **That is the one TUI-side equivalent of render.Profile — there is no second colour system and the new KPI colours must use it.**
- Enforced by test: `stripSGR` [VERIFIED: golden_test.go:31-34] + `TestGoldenColourOverlay` (golden_test.go:442-451): a colour-enabled frame reduced by `stripSGR` must equal the monochrome golden. Every new KPI/accent colour must therefore be a pure overlay (Style-gated), never structural.

### Q5 — Test surface

- **Framework:** stdlib `go test`; no third-party golden helper ("x/exp/golden … would put a module the plan forbids into go.mod") [VERIFIED: golden_test.go:23-26].
- **Golden regeneration:** `var update = flag.Bool("update", false, "rewrite the golden fixtures instead of comparing them")` [VERIFIED: golden_test.go:26]; command `go test ./internal/tui/ -run TestGolden -update` [VERIFIED: golden_test.go:19-21 comment]. Harness: `recapFixtureModel` (recap_test.go:486), `renderRecapFrame` (588-594) which runs `tea.WindowSizeMsg` + `assertFrameFits`; `assertFrameFits` (golden_test.go:388-399) asserts frame height == pane height exactly and rows ≤ pane width.
- **Goldens that will move:** 12 recap-family files in `internal/tui/testdata/` — `golden-recap-root-80x24`, `-measured-80x24`, `-measured-45x24`, `-measured-build-80x24`, `-phase-80x24`, `-plan-80x24`, `-empty-80x24`, `-stale-80x24`, `-updating-80x24`, `-kpi-clear-80x24`, `-kpi-phase-45x24`, `golden-buildoutput-80x24` (verified present on disk; log goldens `compact-*`, `full-*`, `guard-*`, `live-log-*`, `search-zero-matches` should NOT move).
- **Digest canary tables (update deliberately, same commit):** `frozen` sha256 map at recap_test.go:1366-1373 [VERIFIED: quoted, 6 entries incl. `golden-recap-empty-80x24.golden` etc.] and the second table inside `TestRecapKPIRules` (~2556-2567, "the frames this plan did not move are byte-identical" subtest). These fail loudly when a golden changes without a deliberate digest edit.
- **Tests that assert the OLD contract and must be rewritten:**
  - `TestRecapNoPan` (recap_test.go:4931-4977) [VERIFIED: quoted]: names no pan keys in recap ladder/help; asserts log keeps pan; asserts `m.recap.vp.XOffset() == 0` after h/l/0 at three sizes. New contract: pan lives in the focused block only; no *global* offset; log unchanged.
  - "one grammar, two surfaces" subtest (recap_test.go:2494-2505) and all `recapMeasuredHeading`/`RecapHeadingAttention` assertions (lists above).
  - Tab hint assertions: `recap_test.go:254` (`"tab log"`), `view_test.go:41-45, 136-139, 164, 186, 199` (`"tab recap"` / `"tab log"` ladder strings) [VERIFIED].
  - `assertKPIFrameFits` (recap_test.go:3765-3794) and per-size frame fits for the new block layout at 80x24 / 45x24 / 30x10 tiers.
- **Frame-level checks every new golden must still pass:** exact pane height, every row ≤ pane width, `TestJoinedFrameIntegrity` (recap_test.go:1123), `TestRecapFoldBoundary` (1399), `TestRecapMarkerKeepsColumn` (3585).

### Q6 — Pitfalls

**(a) Narrow-pane width math.** Every emitted line must measure exactly its block's width; `columnPad` refuses over-wide lines (columns.go:182-192) and `assertFrameFits` fails on any row > pane. Two blocks + gap must spend the pane exactly (the `columnWidths` remainder discipline). Each block spends `BoxInset = 4` interior cells; `BoxDrawn` degrades below `boxMinWidth = 6` (box.go:63-77) — decide the stacked-mode floor (~64 per CONTEXT, exact value discretion; `twoColumnWidth = 60` is the existing shared constant to either reuse or cite as the reason for a different one). `recapCardWidth`/`recapPaneWidth` (recap.go:1144-1150, 1772) are the existing single sources for card width — blocks must read them, not re-derive.

**(b) Tab routing/doc sites.** Behavior change touches: keys.go:106 (binding), keys.go:175-179 `switchHint`, keys.go:207-221 fullHelp recap branch, hintLadder recap branch (~242-260), model.go:1339-1344 (routing order — the recap-scoped focus cycle must sit where the per-view table dispatch happens, not above it), model.go:1202-1221 (`cycleView` stays the log↔recap transition and the source-lifecycle owner), view.go:197-205 (footer ladder), plus the tests in (Q5). Footer/help strings appear inside golden frames, so ladder wording changes ripple into goldens too. A Shift+Tab binding is new (no binding exists today; `key.WithKeys("shift+tab")`).

**(c) Re-render caching / idle CPU.** `render()` "reads no clock — every relative label was stamped into a row string when the window arrived — so two consecutive calls on an unmodified model return identical bytes and the renderer's frame-skip holds" [VERIFIED: view.go:108-113]. With N blocks: compose block content and push it into block viewports once per publish/size event (`recapPublish`/`syncRecap`), never inside `View()`. `View()` may only slice the N pre-set `vp.View()`s and join. Otherwise every frame re-runs `joinColumns`-class work and the frame-skip/zero-idle-CPU promise degrades.

**(d) The equality contracts (D-10).** Warming body must change identically in recap.go:1562-1570 and recap_text.go:96-106 (asserted line-for-line at recap.go:1560). The coverage-line pairing (recap.go:1605-1607 vs `render.RecapCoverageLine`) likewise. "Position as KPI" must keep the same three logical lines (`RecapPositionLines`, recap_text.go:79-85) and colour them, or the plan must deliberately rewrite the equality test — KPI re-layout that changes line structure will fail `TestRecapKPIRules` by design.

**(e) Esc lifecycle.** Esc at the recap root must go through the same source-teardown path as Tab-from-recap (`cycleView`, model.go:1202-1206: `stopPlanningSource()` + `setView(viewLog)`); a bare `setView` would leak the planning watcher.

**(f) Vertical allocation.** The body band is a fixed height (`recapBodyRows` = band − breadcrumb) and the redesign forbids global scroll; N bordered blocks each need ≥3 rows (top rule + ≥1 content + bottom rule). The allocation policy across KPI/gits/Phases/Position/Warming (root) and KPI band + 2 wave columns (detail) is unspecified — see Open Questions.

## Standard Stack

**No new dependencies.** Everything below is already pinned in `go.mod`; do not bump anything (project lock: lipgloss stays v2.0.5 — memory pin `project_charm_pins`, the local module cache holds only v2.0.5).

| Library | Version (pinned) | Role in this task |
|---------|------------------|-------------------|
| `charm.land/lipgloss/v2` | v2.0.5 | `JoinHorizontal`/`JoinVertical` + width measurement only (never colors) |
| `charm.land/bubbles/v2` | v2.2.1 | N `viewport.Model`s, `SoftWrap=false` for block panning |
| `charm.land/bubbletea/v2` | v2.0.9 | Unchanged (key routing lives in the model) |
| `github.com/charmbracelet/x/ansi` | v0.11.7 | ANSI-aware width/cut for the title rule and block arithmetic |
| in-repo `internal/render` | — | Box primitive extension, SGR constants, `render.Style` gate, mirror bodies |

Installation: none.

## Package Legitimacy Audit

Not applicable — this task installs **no** external packages. All work happens against pinned modules already in `go.mod` with a verified offline build (`GOPROXY=off go build ./...` clean).

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Accent "violet/pink family" is best expressed inside the existing ANSI-16 palette (magenta SGR 35/95); no 256-colour/truecolour constants are added | Q1d | If the user expects a specific pink hue, colour constants change (mechanical); if 256-colour SGR is used instead, the "colour on = no downsampling assumption" property is lost and degradation behaviour in colour-capable-but-16-colour terminals is untested |
| A2 | `SoftWrap=false` on block viewports is the way to honour the locked h/l-pan decision | Q2 | If the intent was only "pan when content is wider", soft-wrap could stay for the fold tiers; the follow math and TestRecapNoPan rewrite differ either way — cheap to flip once decided |
| A3 | The stack threshold default is 64 cols (CONTEXT's own example), while `twoColumnWidth = 60` remains the help/root rule unless the plan unifies them | Q6a | Two thresholds in one pane width range would make the help and recap disagree at 60-63 cols (visible inconsistency, no technical breakage) |
| A4 | Vertical allocation: fixed fractions per block with a min-height floor, primary block taking the remainder | Q6f / Open Q1 | Wrong policy = rework of layout arithmetic, not of the architecture |
| A5 | "One blank line between each section (each blocker entry)" means blank lines separate consecutive Warming entries (and the roll-up group), pinned byte-exactly by a golden | Q3 rename list | Wrong reading changes both surfaces' bytes; caught immediately by the equality test + goldens |
| A6 | KPI band figures on the phase/plan screens can drop the figures out of the prose bodies without breaking a mirror equality (the mirror renders the root's Position/Attention sections, not the phase page) | Q6d | If a phase-level equality exists that this research missed, one test needs a deliberate rewrite |

## Open Questions (RESOLVED)

1. **(RESOLVED) Vertical allocation of the fixed body band across N blocks (the main gap).**
   - What we know: pane height is fixed; no global scroll; bordered blocks need ≥3 rows; breadcrumb (1) + footer (1) + optional banner are outside the band; `recapBodyRows` is the band today.
   - Unclear: how many rows each block gets at 24-row and taller panes, and the degradation ladder below that.
   - Recommendation: fixed fractions (e.g., left column KPI/gits/Phases split 2:1:3, right Position/Warming 2:5) with a 3-row per-block floor; blocks that cannot meet the floor collapse to title-only or are dropped at tiny heights; primary block (Phases) is never dropped. Pin exact numbers in the plan and in goldens at 80x24 + 45x24 + a short-height fixture.
   - **Resolution:** PLAN.md's design rule 1 fixes the weights (2:3 per root column), the last-block-takes-the-remainder rule, the minRows=3 repair, the single-block degrade, and the worked numbers (80x24 -> KPI 8 / Phases 14 and Position 8 / Warming 14; 45x24 -> 4/4/6/8; 30x10 -> the focused block alone), asserted on the placement and frozen in the goldens.

2. **(RESOLVED) Exact Warming body spacing.** Blank line between blocker entries only, or between every entry including the three roll-ups? Recommendation: render each entry as its own paragraph (blank line between consecutive entries) and keep the goldens as the byte spec. [ASSUMED: reading of "one blank line between each section (each blocker entry)".]
   - **Resolution:** PLAN.md's design rule 2 settles it byte-exactly — one blank line between consecutive entries, the three roll-ups included (they are entries), and no trailing blank; the goldens are the byte spec.

3. **(RESOLVED) Focus highlight in monochrome.** Which non-colour signal marks the focused block (bold title, marker cell in the title, or rule variant) so NO_COLOR panes still show focus? Recommendation: bold/bright title text + the cursor marker discipline; never colour-only.
   - **Resolution:** PLAN.md's design rule 3 takes the marker-cell variant — a `◆ ` before the focused block's title inside the top rule, with the accent frame alongside it — because the marker is a logical rune and therefore survives strip-SGR; colour stays a pure overlay (TestGoldenColourOverlay).

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | build/test | ✓ | 1.27.1 | — |
| Module cache (all pinned deps) | offline build/test | ✓ | verified `GOPROXY=off go build ./...` clean | — |
| `git` binary | e2e fixtures | ✓ | system git | — |

No missing dependencies.

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | stdlib `go test` (no golden helper library — deliberate, golden_test.go:23-26) |
| Config file | none — plain package tests |
| Quick run command | `go test ./internal/tui/ -run 'TestRecap|TestGolden' -count=1` (~sub-second targeted; full tui package a few seconds) |
| Full suite command | `go test ./internal/... -count=1` (~20s) plus `go test ./test/ -count=1` for e2e |

### Phase Requirements → Test Map
| Req (CONTEXT decision) | Behavior | Test Type | Automated Command | File Exists? |
|------------------------|----------|-----------|-------------------|--------------|
| Renames KPI/Warming + bullet body | Both surfaces' bytes change together | unit | `go test ./internal/tui/ -run TestRecapKPIRules -count=1` | ✅ (assertions update) |
| Titled-border blocks / 2-col fit | Frames exactly fill pane; blocks precise width | golden | `go test ./internal/tui/ -run TestGolden -update` then re-run without `-update` | ✅ |
| Per-block scroll, no global scroll | Offset moves only in focused block | unit | `go test ./internal/tui/ -run TestRecapNoPan -count=1` (rewritten) | ❌ rewrite (Wave 0) |
| Tab/Shift+Tab focus cycle; Esc-to-log | Focus changes frame; Esc tears down source | unit | `go test ./internal/tui/ -run TestRecapKeys -count=1` + view_test ladder | ❌ new cases (Wave 0) |
| Mirror parity (efx-next text) | Heading/body renames in e2e | e2e | `go test ./test/ -run 'Contract|LiveTree' -count=1` | ✅ (literals update) |

### Sampling Rate
- **Per task commit:** quick run command above.
- **Per wave merge:** `go test ./internal/... -count=1`.
- **Phase gate:** full suite + e2e green before UAT; goldens regenerated once, digests updated deliberately.

### Wave 0 Gaps
- [ ] Rewrite `TestRecapNoPan` (recap_test.go:4931) to the focused-block-pan contract.
- [ ] New focus-cycle key tests (Tab/Shift+Tab dispatch, Esc-to-log teardown) in recap_test.go.
- [ ] Per-block frame-fit assertions at 80x24 / 45x24 / 30x10 and a short-height tier (reuse `assertFrameFits` + `assertKPIFrameFits`).
- [ ] Golden regen + both digest canary tables (recap_test.go:1366-1373 and the TestRecapKPIRules table ~2556) updated in the same commit.

## Security Domain

`security_enforcement: true`, ASVS level 1. This task adds no input surface, no network, no persistence.

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | — |
| V3 Session Management | no | — |
| V4 Access Control | no | — |
| V5 Input Validation | yes (unchanged) | Planning content is already sanitized before rendering; the redesign must keep routing displayed text through the existing sanitize path and emit SGR only via `render.Style` |
| V6 Cryptography | no | — |

Known threat patterns for this stack: ANSI/escape injection via displayed planning text (mitigated by the existing sanitize + the "SGR only through Style" invariant — new title/block composition must not concatenate raw file content into styled spans). No new STRIDE surface.

## Sources

### Primary (HIGH confidence)
- Module cache read at pinned versions: `~/go/pkg/mod/charm.land/lipgloss/v2@v2.0.5` (join.go:28/116, set.go:490/529, color.go:174/205, query.go:86); `~/go/pkg/mod/charm.land/bubbles/v2@v2.2.1/viewport/viewport.go` (43, 59, 274, 552-553, 656, 728).
- In-repo sources read first-hand: internal/render/{box.go, color.go, recap_text.go}, internal/tui/{recap.go, columns.go, view.go, keys.go, model.go, golden_test.go, recap_test.go (targeted ranges), testdata/ listing}, and grep-verified rename sites in test/ and *_test.go files.

### Secondary (MEDIUM confidence)
- [CITED: raw.githubusercontent.com/charmbracelet/lipgloss/master/examples/layout/main.go] — the official layout example does not embed titles in borders (negative finding confirming manual composition).

### Tertiary (LOW confidence)
- None — web use was limited to the single citation above; the module cache was authoritative per task constraint.

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — no new deps; pinned versions verified in module cache and go.mod.
- Architecture/integration: HIGH — every cited file read this session with line ranges; contracts (strip-SGR, exact-width, equality) quoted verbatim.
- Pitfalls: HIGH for Tab/test/SoftWrap consequences (direct read evidence); MEDIUM for vertical allocation policy (deliberately left as Open Q1).

**Research date:** 2026-09-16
**Valid until:** ~2026-10-16 (stable; re-check only if a Charm v2 minor lands or the pinned set changes).
