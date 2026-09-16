# Quick task 260916-oil: phase page + plan page design polish — Research

**Researched:** 2026-09-16
**Domain:** efx-next TUI recap layout (`internal/tui`), colour/tone system (`internal/render`)
**Confidence:** HIGH — every claim below is read off the working tree this session; no external dependencies.

## Summary

The two requested geometry changes are **not the same size of change**.

- The **waves page** 3/5→1/2 is a ratio change in one function. Today the split comes from `columnWidthsSplit` (`internal/tui/columns.go:56`, hardcoded `* 3 / 5`), reached via `columnWidthsN` n==2 and `recapColumns` (`recap_layout.go:399`). One caveat: the **root page shares the same 3/5 path and must keep it** — its 46/32 split at 80 cells is pinned by a test (`columns_test.go:29`) and by the measured card lines the left column must carry whole. So the ratio must become a **per-page (per-band) parameter**, not a global edit.
- The **plan page** row 1 `[Execution 3/4 | merged card 1/4]` + row 2 `[Must haves 1/2 | Summary 1/2]` requires **two different splits on one page**, which the current architecture cannot express at all: `recapColumns` groups blocks by a `column` key and computes ONE split for the whole band; the composer joins each column into a vertical run shared by every band row (`recapBlockBand`, `recap_layout.go:731-750`). Supporting the locked geometry needs a **band/row dimension** in `recapBlockSpec` + placement + composer (root, waves, build pages keep the single-band path unchanged).
- The **merged status/wave/autonomy card** is best expressed as a *block* (bordered, titled, drawn in the band row): the card band (`recapCardSpec`) is a full-width row above the band and cannot share a row with a block, and a `recapCardSpec` carries exactly one figure in one tone. Blocks already compose per-row styled text through `render.Style`, and all the needed tone selectors exist.
- **Colour is free of the goldens**: goldens are monochrome (`goldenBytes` refuses ESC bytes, `golden_test.go:161-163`), so styling alone never moves a golden — only word/glyph changes do. The frames that DO change must be re-recorded in the sha256 digest table in `TestJoinedFrameIntegrity` (`recap_test.go` ≈1631-1690) with a reason comment, per project convention.

**Primary recommendation:** implement in three slices: (1) ratio-aware column arithmetic + waves page 1/2; (2) band-aware placement/composer + the plan page's two bands and the merged card as a block; (3) label/tone polish (must-haves sub-headings, wave header, status words) — with the golden/digest updates in the same slice as the text they freeze.

**No new dependencies.** `go.mod` is untouched; nothing in the Package Legitimacy Audit applies (no installs).

## User Constraints (from CONTEXT.md)

### Locked Decisions

- **Must haves box**: Drop the raw `must_haves:` line — it duplicates the box title. `truths` / `artifacts` / `key_links` / `prohibitions` become styled, colored sub-headings rendered as human labels, not raw YAML keys. An empty list still renders the explicit `none` (project's explicit-absence rule stands: a reader can tell "declares nothing" from "not rendered").
- **Plan page first row — Execution's new home**: Row 1 is [Execution 3/4 | status/wave/auto 1/4]: the Execution box moves up beside a single card that now carries status, wave and autonomy together. The Execution box drops `wave:` and `autonomous:` — the card owns them now. The Execution box keeps exactly two facts: `status` and `depends_on`, with `depends_on` relabeled **`Depends on:`** (human label, not the raw key). The page must never show both "Autonomy" and "autonomous" as separate words — the user flagged the pair as suspect/redundant; one term only. The word "autonomous" disappears from the plan page. With two facts left, the Execution box's content fits on one line. Row 2 is [Must haves 1/2 | Summary 1/2].
- **Waves page**: The two wave section boxes (e.g. Waves 1–4 / Waves 5–7) split 1/2–1/2, not the current 3/5–2/5.
- **Color & glyph system (all recap surfaces)**: Single-width unicode glyphs only (◆ ● ✓ ▸ • …); emoji are excluded (double-width breaks the narrow-pane grid). Titles colorized: e.g. "• Wave 1 • 3 plans" — "Wave 1" carries the color, "3 plans" (counts) render gray. Status words tone-coded: complete → green, in-progress/partial → amber, blocked/error → red — matching the existing coverage tone map (green at 100%, amber below). Labels such as `coverage:`, `status:`, `Depends on:` colorized consistently across the recap root, the phase page and the plan page. Raw YAML keys rendered as human labels everywhere they surface.

### Claude's Discretion

- Exact glyph per state; the merged card's exact title and internal composition (three labelled rows vs compact figures); tone shades; narrow-pane stacking thresholds; which existing tone helpers to reuse vs add.

### Deferred Ideas (OUT OF SCOPE)

None declared in CONTEXT.md.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Column/band split arithmetic | `internal/tui/columns.go` | — | The file's header refuses a second computation of the split; every width comes from here |
| Page → placement (columns, rows, band heights) | `internal/tui/recap_layout.go` (`recapPlacePage`/`recapColumns`/`recapAllocate`) | — | Placement is a pure function of page+pane; the composer joins what it placed |
| Page composition (which blocks/cards a level declares) | `internal/tui/recap.go` (`recapPhaseBody`, `recapPlanPage`) | — | The level owns its rows; blocks re-group them, never re-derive |
| Styling (tones, SGR, boxes) | `internal/render` (`render.Style`, `SGR*`, `BoxTitled`) | `internal/tui/recap_layout.go` (tone constants) | One gate for colour; stripping SGR returns the monochrome bytes |

## 1. Block/column layout mechanics (what produces the 3/5–2/5, and the minimal path to 1/2–1/2)

`recapBlockSpec` — `internal/tui/recap_layout.go:240-250` — fields `id`, `title`, `rows`, `weight`, `column`, `stack`, `span`, `primary`, `pair`.

- `weight` is a **vertical** share only: `recapAllocate` divides a band's rows between the blocks of one column (`recap_layout.go:418-459`). There is **no weight→width mechanism**.
- `column` groups specs: `recapColumns` (`recap_layout.go:373-408`) collects blocks by `spec.column`, sorts the keys, then:
  - `width < twoColumnWidth || recapSpansFullWidth(specs)` → one full-width column ([VERIFIED: internal/tui/recap_layout.go:378] `	if width < twoColumnWidth || recapSpansFullWidth(specs) {`);
  - a single populated column → that column takes the whole width;
  - otherwise `[VERIFIED: internal/tui/recap_layout.go:399]` `	widths, ok := columnWidthsN(width, columnGap, len(columns))`.
- `columnWidthsN` (`columns.go:75-107`): n==1 whole body; **n==2 delegates to `columnWidths`** ([VERIFIED: internal/tui/columns.go:86] `		left, right, ok := columnWidths(body, gap)`), which is the fold-gated wrapper over `columnWidthsSplit`; n>=3 equal parts. `columnWidthsSplit` contains the only ratio in the system ([VERIFIED: internal/tui/columns.go:56] `	left = (body - gapCells) * 3 / 5`).
- The fold lives in `columnWidths` ([VERIFIED: internal/tui/columns.go:30] `	if body < twoColumnWidth {` … `return 0, 0, false`) and again in `recapColumns`; the shared constants are [VERIFIED: internal/tui/view.go:83-84] `	twoColumnWidth = 60` / `	columnGap      = "  "` (the UI-SPEC two-column rule comment at `view.go:78-82`). Below the threshold every page stacks its blocks in `stack` order.
- Who reads the split today: **root page** (4 blocks, 2 columns — 46/32 at 80, pinned), **phase page** (2 wave blocks when ≥2 groups), **plan page** (Execution+MustHaves left, Summary right — 46/32), **build page** (1 block). The help overlay shares only the *threshold*, not the arithmetic (`view.go:417-439` uses `lipgloss.JoinHorizontal` at intrinsic widths).

**What this means for the change**

The root page **must keep 3/5**: the left column carries the measured card lines whole (42-cell git line) — recorded decision 05-12, state at `STATE.md` line 269 — and pinned three ways:
- [VERIFIED: internal/tui/columns_test.go:29-31] `	if left, right, ok := columnWidths(80, columnGap); !ok || left != 46 || right != 32 {` with the comment "46 cells of left column is what carries the measured cards' 42-cell figures whole";
- [VERIFIED: internal/tui/recap_test.go:1890-1897] the root's `kpi.w`/`position.w` must equal `columnWidths(...)`;
- the frozen digests for `golden-recap-measured-*` and `golden-recap-kpi-phase-45x24`.

So the minimal shape is a **per-page split ratio** threaded into `recapColumns` — e.g. a `split` value on `recapPage`/band feeding a new `columnWidthsRatio(body, gap, num, den)` beside `columnWidthsSplit` (the arithmetic must stay in `columns.go`; the file header forbids a second computation). Ratios needed: root 3/5 (unchanged), waves 1/2 ([VERIFIED: internal/tui/recap.go:1501-1502] `	half := (len(groups) + 1) / 2` / `	left, right := groups[:half], groups[half:]` declares the two blocks at `column: 0` / `column: 1`), plan row 1 **3/4**, plan row 2 **1/2**.

**The plan page's two different splits need a band/row dimension.** Today one page = one band, one split, columns joined across the whole band height:
- placement: `recapPlacePage` spends head+cards, then allocates the band per column (`recap_layout.go:485-533`);
- composer: `recapBlockBand` builds one run per column for `band` lines and joins runs line-by-line with the gap (`recap_layout.go:731-750`); `recapPlacedColumns` groups drawn blocks by their `x` (`recap_layout.go:757-772`).

Nothing in that path can give row 1 a 58/20 split and row 2 a 39/39 split. Minimal generalisation (recommended):
- add `band int` to `recapBlockSpec` (0 on every existing page — additive, root/waves/build untouched);
- `recapPlacePage`: group by band, allocate band rows by weight (`recapAllocate` over bands), then run today's column logic inside each band using the band's ratio;
- composer: `recapBlockBand` iterates bands top-to-bottom, each band's per-column runs joined exactly as today; keep `y` cumulative inside the band so `bandRow` (`recap_test.go:1178`) and the mouse arithmetic (`mouse.go:234`, `bandTop := len(band.head) + len(band.cards)`) keep reading correctly (cards become zero on the plan page — fine either way);
- focus order: bands → columns → stack (the flattening `pl.order` walks; `recapFocus` at `recap.go:905-931` reads it unchanged).

Arithmetic check at 80 cells (free = 80 − 2 = 78), 3/4 split (integer, `78*3/4`):
- Execution width 58 → interior 54 (`BoxInset = 4`, [VERIFIED: internal/render/box.go:50] `const BoxInset = 4`); pair cells via `columnWidthsSplit(54, " ")` = **31 / 22**.
- Merged card width 20 → interior 16: "status: planned" (15), "wave: 2" (7), "autonomy: human" (15) each fit one per line; the box still draws at width ≥ `boxMinWidth` = 6.
- Row 2 at 1/2: 39/39.

**Execution pair ordering matters (verified arithmetic).** The pair grid seats rows[i] in the **3/5 (wider) left cell** and rows[i+1] in the 2/5 right cell (`recapBlockContent`, `recap_layout.go:581-611`). With `Depends on: 01-01, 01-02` = 25 cells and `status: planned` = 15:
- order `[status, depends]` → the 25-cell fact must seat in the 22-cell right cell → **the pair degrades to two lines** at 80 cells;
- order `[depends, status]` → 25 ≤ 31 left, 15 ≤ 22 right → **one line**, matching the locked "fits on one line".
Additionally `recapFactGap = " "` (one cell, [VERIFIED: internal/tui/recap_layout.go:110] `	recapFactGap = " "`) and its comment explains why it must not be "fixed" to `columnGap`. Alternative: drop `pair` for a single `status: planned · Depends on: …` line (39 cells ≤ 54) — also one line, no grid arithmetic.

## 2. Band cards, and where the merged status/wave/autonomy card fits

- `recapCardSpec` — `recap_layout.go:255-259` — `title`, `figure`, `tone` (ONE figure, ONE tone).
- `recapCardLines` (`recap_layout.go:646-689`): across when `width >= recapCardBandWidth` and ≥2 cards, `cardWidth = (width - (n-1)*recapCardGap)/n`, stacking one per line below `recapCardMinCells = 20` per card. Constants: [VERIFIED: internal/tui/recap_layout.go:96-101] `	recapCardBandWidth = 64` / `	recapCardGap = 2` / `	recapCardMinCells = 20`. Each card is a `render.BoxTitled` whose whole figure is styled with the card's single tone (`:669`).
- Placement: cards are **full-width rows above the band** (`recap_layout.go:485-490`); the band is `height - len(head) - len(cards)`. **A block and a card cannot share a row today** — and this cannot be papered over: `bandRow` and the mouse hit test both compute the band's top as `len(head)+len(cards)`.
- Current plan page band: cards `Status` / `Wave` / `Autonomy` (`recap.go:1702-1718`), then blocks Execution / MustHaves / Summary (`recap.go:1719-1746`). Phase page band: `Coverage` / `Verification` / `Blocked UAT` (`recap.go:1458-1474`) — **untouched by this task**.

**Recommendation:** express the merged card as a **block** (title e.g. `Status`, rows like `status: planned`, `wave: 2`, `autonomy: human` — three labelled rows, discretion item), sharing row 1 with Execution. A block already gives the border+title chrome the card has (`BoxTitled`), carries per-row styled text, is reachable by Tab, and needs no new card mechanics. Consequences: plan page `cards` becomes empty; the `pageCard` test helper (`recap_test.go:4838-4852`) loses its plan-page callers; the `recapCardStatus`/`recapCardWave`/`recapCardAutonomy` label constants (`recap.go:1537-1541`) move to the block's rows/title. The phase page's real band (3 cards) is unaffected.

## 3. Tone/colour system (reuse, do not reinvent)

The vocabulary is already stated once, in `recap_layout.go:72-85` [VERIFIED]:

```
	toneNeutral = render.SGRWhite        // plain foreground: values with no reading
	toneAccent  = render.SGRBoldMagenta  // block chrome: titles and the focused frame
	toneOK      = render.SGRBoldGreen    // complete, zero, 100%
	toneWarn    = render.SGRBoldYellow   // in progress, below the bound
	toneBad     = render.SGRBoldRed      // blocked, conflicting, non-zero errors
	toneDim     = render.SGRDim          // labels and secondary text
```

Backing SGR constants: `internal/render/text.go:22-38` (`SGRReset`, `SGRBoldBlue`, `SGRBoldGreen`, `SGRWhite`, `SGRDimWhite`, `SGRBoldYellow`, `SGRBoldRed`, `SGRBoldMagenta`, `SGRDim`); the one gate is `render.Style(s, sgr, enabled)` (`text.go:86`).

Existing selectors (all in `recap_layout.go`):
| Selector | Rule | Used by |
|---|---|---|
| `recapCoverageTone` (:119-124) | ≥100% green, else amber | Position coverage row, phase Coverage card |
| `recapCompleteTone` (:130-135) | done ≥ total green, else amber | progress pairs |
| `recapVerificationTone` (:141-146) | no flags green, else amber (never red) | phase Verification card |
| `recapBlockedUATTone` (:151-156) | 0 green, else red | phase Blocked UAT card |
| `recapPlanStatusTone` (:174-184) | `""`→dim, `"complete"`→OK, `"planned"`→WARN, else→BAD | plan Status card |
| `recapPlanWaveTone` (:190-195) | nil→dim, else neutral | plan Wave card |
| `recapPlanAutonomyTone` (:215-223) | nil→dim, auto→OK, human→WARN | plan Autonomy card |

**Unstyled surfaces to attach tones to** (the actual gaps):
- `recapPlanRow` (`recap.go:1677-1683`): `text := render.RecapIndent + render.RecapIndent + plan.ID` then `text += "  " + plan.Status` — raw status word, no tone. `recapPlanStatusTone(plan.Status)` is the ready selector.
- `recapWaveHeader` (`recap.go:1602-1612`) + `recapWaveLabel` (`recap.go:1663-1672`): [VERIFIED: internal/tui/recap.go:1671] `	return fmt.Sprintf("Wave %d · %d %s", *group.wave, len(group.plans), count)` — plain text; the header row composes `render.RecapIndent + fold + " " + recapWaveLabel(group)`. The locked example ("Wave 1" colored, count gray, `•`-style glyph) is a composition change here: `render.Style("Wave 1", toneAccent, …) + " " + render.Style("· 3 plans", toneDim, …)`. Fold glyphs today: [VERIFIED: internal/tui/recap.go:119-120] `	recapFoldOpen   = "▾"` / `	recapFoldClosed = "▸"`.
- Root phase rows come from the shared mirror `render.RecapPhaseLine` (`recap_text.go:253-273`); its glyph IS toned (`recapGlyph`, `:274-286`, green/yellow/dim) but the rest of the row is plain. Colourising further means editing the shared mirror (also used by `efx-next recap` text output) and its byte-pinned tests in `internal/render` — flag as scope decision (open question 4).
- Labels: the dim-label convention already exists (`recapStatusRow` `recap.go:1362-1374`, `recapCoverageRow` `:1394-1399`, `recapProgressRow` `:1413-1424` — label `toneDim`, value in the reading's tone). The must-haves/summary labels (`recapEntries`) are the only plain ones; making them toneDim/accent there gives the "consistent label colorization" the CONTEXT asks for.
- Block titles are already coloured: `BoxTitled` draws the title in `toneAccent` regardless of focus, focus ring on the rules, `◆` focus marker ([VERIFIED: internal/render/box.go:126] `const BoxFocusMarker = "◆"`). Section heads via `recapSectionHeader` are `SGRBoldYellow` (`recap.go:1229-1231`).

## 4. Headings and sub-headings (must-haves minimal change)

- Rows are plain strings with style baked in at build time (`recapTextRows`, `recap.go:185-191`); tests strip SGR when comparing bytes (`strippedRowTexts`, `recap_test.go:4826`). Colour must therefore be applied inside the row builders.
- `render.RecapIndent = "  "` ([VERIFIED: internal/render/recap_text.go:39] `const RecapIndent = "  "`), second step `recapIndent2` (`recap.go:126`).
- `recapMustHaves` (`recap.go:1838-1845`) emits [VERIFIED]:
  `	lines := []string{render.RecapIndent + "must_haves:"}` then four `recapEntries(render.RecapIndent, "truths"|"artifacts"|"key_links"|"prohibitions", …)` calls.
- `recapEntries` (`recap.go:1950-1960`) is the explicit-absence carrier: [VERIFIED: internal/tui/recap.go:1951-1952] `	if len(entries) == 0 {` … `		return []string{indent + label + ": " + recapNone}` — keep this branch verbatim; empty lists keep the explicit `none`.
- **Minimal change:** delete the `must_haves:` line; humanize the four labels at the call sites (`Truths`, `Artifacts`, `Key links`, `Prohibitions`); style the label token inside `recapEntries` (it is shared with the Summary block's `coverage` / `key files created` / `key files modified`, which is desired consistency, not collateral). `recapMustHaves` is TUI-only — the text mirror never renders it.

## 5. Tests and fixtures that pin geometry (the update list)

| File / test | Line | What it pins | Action under this task |
|---|---|---|---|
| `internal/tui/columns_test.go` `TestColumnWidths` | 13-38 | 3/5 arithmetic; 80→46/32; left>right; folded below 60 | Keep the 3/5 case for the root; add cases for the new ratio(s) |
| `internal/tui/recap_test.go` `TestRecapFoldBoundary` | 1706-1760 | Root folds at exactly `twoColumnWidth`; stacked order below | Unchanged if root keeps its path; extend if a new threshold is added (don't) |
| `internal/tui/recap_test.go` `TestRecapRootBlocks` | 1845-1994 | Root 80x24 allocations (2/3 weights → 8/14 rows), root column widths = `columnWidths`, stacked heights 4/4/6/8 at 45, single-block at 30x10 | Must stay green — the guard that the band change is additive |
| `internal/tui/recap_test.go` `TestJoinedFrameIntegrity` (~1631-1690, digest subtest) | 1648-1690 | sha256 of moved goldens: empty, phase-80, plan-80, buildoutput, measured-45, kpi-phase-45 | Re-record moved frames' digests **with the reason comment** (project convention) |
| same file, marker-in-right-column subtest | ~1516-1575 | Right wave block x ≠ 0 at 80 (works at 1/2 too) | Survives 1/2; still the gate that markers follow into the right column |
| `internal/tui/recap_test.go` `TestRecapPhaseBody` | 5048-5177 | Two wave block ids/titles (`Waves 1–2`, `Waves 3–?`), header texts (`Wave 1 · 2 plans`), band cards | Header text/format assertions update if separator/glyph changes; titles stay |
| `internal/tui/recap_test.go` `TestRecapPlanPage` "every block … on the page" | 5556-5608 | `wave: 2`, `depends_on: 01-01, 01-02`, `autonomous: false`, `must_haves:`, `truths:`, cards by title | Rewrite: removed words, new labels, merged card as block rows |
| … "the plan frame is frozen at 80x24" | 5644-5685 | `golden-recap-plan-80x24.golden` + `placedColumnCount == 2` | Regenerate golden (`-update`); column count still 2 |
| … "the execution facts lay two across the box" | 5687-5722 | Interior 42 at 80, split 24/17, right fact at cell 25, 2 drawn lines | Rewrite for the 2-fact box: interior 54, split 31/22, cell 32 (46→58-wide column) |
| … "a pair the cells cannot seat" | 5724-5753 | Degrade at 64 cells (19/13) | Rewrite for new widths/facts |
| … "an absent wave and autonomy …" | 5849-5902 | 4 Execution lines; `wave: not declared` etc. | Rewrite: those facts left the box; absences now in the card block |
| … "a summary's status, coverage and key files" | 5755-5782 | `truths:`/`artifacts:`/`key_links:`/`prohibitions:` labels | Update to humanized labels (add SGR-stripped comparison stays valid) |
| `internal/tui/recap_test.go` `TestRecapRoundTrip` 45-cell leg | ~6102-6160 | Plan page stacks at 45; wrap-not-cut; pan ceiling 0 | Block ids referenced must exist; assertions survive |
| `internal/tui/recap_test.go` `TestRecapBlockPan` / `TestRecapWrapFollow` / `TestRecapCursorFollow` / `TestRecapLifetime` | 6202 / 6480 / 6804 / 6941 | Per-block pan/offset/focus restore by block id | Survive if block ids are preserved (keep `waves-left/right`, `execution`, `must-haves`, `summary`) |
| `internal/tui/mouse_test.go` (recap legs) | 189-430 | Click/hit-test via `placedBlock` coordinates | Geometry-agnostic; survives band-aware placement |
| `internal/tui/testdata/*.golden` | — | Frozen frames; `-update` regenerates (`golden_test.go:26`, `:143-164`) | Phase-80, plan-80, kpi-phase-45 move (text/glyph); root/measured only if root text changes |
| `test/live_tree_test.go` `TestRecapCurrentRepository` | 107-235 | The REAL `.planning/`: parser counts (5 phases), the one recorded problem, `efx-next recap` text headings Position/Phases/Warming and phase names | Untouched by TUI-only changes; protects the `internal/render` mirror bytes — keep non-TUI mirror output byte-stable |
| `internal/render/*_test.go` | recap_test.go / recap_text_test.go / box_test.go | Mirror line bytes with/without SGR; box contracts | Only touched if colour is added inside `internal/render` builders |

Golden regeneration command (pattern used by the repo): `go test ./internal/tui -run <TestName> -update`, then re-record the digests in the frozen table.

## 6. Narrow-pane rules

- One boundary, one constant: `twoColumnWidth = 60` (`view.go:83`), shared by the help overlay, the recap root and every block page; below it `recapColumns` returns a single full-width column and `recapPlacePage` stacks blocks in `stack` order (`recap_layout.go:378-380`, allocation at `:521-532`).
- The 1/2 and 3/4 splits **must keep honoring the fold**: same branch, no new threshold (discretion note: "narrow-pane stacking thresholds" is listed as discretion, but a second threshold would break the "one boundary" claim in `columns.go:25-28` and the digest-pinned 45x24 and 30x10 frames). Band-aware pages should fold to one column ordered band → column → stack.
- Narrow goldens already cover the stacked tiers: `golden-recap-kpi-phase-45x24.golden` (stacked card band, single wave block), `compact-30x10.golden`, and the 45x24 legs in `TestJoinedFrameIntegrity`/`TestRecapRoundTrip` (`assertFrameFits`, `recap_test.go:346-355`).
- The Execution pair's two-across is **not** fold-gated: `recapBlockContent` calls `columnWidthsSplit` directly (`recap_layout.go:592`) so the pair seats whenever the cells allow, independent of 60 — keep that behaviour; the degrade stays per-pair and content-driven.

## Don't Hand-Roll

| Problem | Don't build | Use |
|---|---|---|
| A second width computation | Arithmetic under the composer/placement | Extend `columns.go` (its header forbids a second computation) |
| A parallel tone map for statuses | New colour switch | `recapPlanStatusTone` / `recapCoverageTone` / `recapCompleteTone` etc. in `recap_layout.go` |
| A second box/card chrome for the merged card | New card composer | A `recapBlockSpec` over `render.BoxTitled` (gives title, focus ring, marker, viewport) |
| Re-deriving block geometry in tests | New helpers | `placedBlock`, `drawnBlockLines`, `drawnCellColumn`, `bandRow` |

## Common Pitfalls

1. **Global 3/5 edit.** Changing `columnWidthsSplit` in place flips the root to 39/39 at 80 and breaks the 42-cell measured line + `TestColumnWidths`/`TestRecapRootBlocks`/frozen digests. The ratio must be per-page (per-band).
2. **Goldens are monochrome, digests are not forgiving.** Colour alone never moves a golden; a separator glyph or a word does — and then `TestJoinedFrameIntegrity`'s frozen sha256 table fails until re-recorded with a reason comment. Regenerate only the moved goldens, deliberately (`-update` rewrites everything the run touches).
3. **Execution pair order.** `[status, depends]` cannot seat at 80 (25 > 22 right cell) — the locked "fits on one line" needs the wider fact in the left cell (`[depends, status]`) or a single joined line.
4. **`pair` vs two facts.** `recapBlockContent` pairs adjacent rows; with exactly 2 facts it makes one paired line or two lines — never leave an odd row expecting a partner.
5. **Mouse/`bandRow` arithmetic.** Both compute the band top as `len(head)+len(cards)`; keep it true (it is automatically when the merged card becomes a block and `cards` is empty).
6. **Empty lists keep `none`.** Do not "tidy" `recapEntries`'s den-empty branch into omission — the explicit-absence rule is project doctrine (CONTEXT + T-04-07).
7. **Styling must go through `render.Style`** (pure overlay; stripping SGR returns the content bytes — D-08). Never inline ESC in row builders; `goldenBytes` fails a monochrome fixture carrying ESC.
8. **The word "autonomous" disappears from the plan page** — including the absent spelling (`autonomous: not declared` today). Use "autonomy" once (card/block title or label).

## Validation Architecture

Test framework: Go stdlib `go test` (no new install). The worked surface is `internal/tui` + goldens.

| Check | Command |
|---|---|
| Focused: layout + pages | `go test ./internal/tui -run 'TestColumnWidths|TestRecapFoldBoundary|TestRecapRootBlocks|TestRecapPhaseBody|TestRecapPlanPage|TestJoinedFrameIntegrity' -count=1` |
| Goldens regenerate (deliberate) | `go test ./internal/tui -run 'TestGoldenRecapPlan|TestGoldenRecapPhase|…' -update` then re-record digests |
| Full package | `go test ./internal/tui ./internal/render -count=1` |
| Contract / live tree (must stay green) | `go test ./test -count=1` (repo root; `TestRecapCurrentRepository`) |
| Whole suite | `go test ./... -count=1` |

Wave 0 gaps: none — the harness, helpers and goldens all exist; only new assertions (ratio cases, band placement) are added.

## Security Domain

`security_enforcement` is enabled. This task is render-only: no new inputs, no parsing, no writes. The sanitisation boundary (`gsd` parse → model → rows) and the `render.Style`-only colour gate are unchanged; the hostile-frontmatter test (`TestRecapPlanPage` "hostile frontmatter reaches the page sanitized", `recap_test.go:5904-5942`) and the read-only contract tests (`test/readonly_test.go`) are the guards. No ASVS category is newly touched.

## Open Questions (RESOLVED)

1. **Wave-page ratio vs root.** Confirm the root keeps 3/5 (pinned) while the waves page becomes 1/2 — i.e. the ratio is page-scoped. Recommendation: yes, implement per-page ratio.
2. **3/4 exact rounding.** 78 free cells at 80: 58/20 (`78*3/4`) vs any other rounding. Recommendation: integer floor on the left cell, remainder right (the existing 3/5 style).
3. **Execution two facts presentation.** Grid pair `[Depends on, status]` vs one joined line. Both seat at 80; the grid preserves the "table" look the current box has and the `pair` mechanism already exists. Recommendation: keep `pair`, order the wide fact left.
4. **Root phase rows colourisation** is a change to the shared `internal/render` mirror (TUI + text output + its byte tests + `text/live_tree_test.go` reading text headings). Recommendation: leave the mirror alone in this quick; the root rows already carry toned glyphs.
5. **`summary:` raw key** — the CONTEXT says raw keys become human labels "everywhere they surface"; the Summary box currently prints `summary: none` / `summary:` under a box already titled `Summary`. Recommendation: fold into the same treatment (drop or relabel) only if the golden churn is accepted; otherwise defer.

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| — | none — all claims read from the working tree this session | | |

## Metadata

**Confidence:** Standard stack (n/a — no deps): —; Architecture: HIGH (read at file:line); Pitfalls: HIGH (pinned by existing tests); Colour system: HIGH.
**Research date:** 2026-09-16
**Valid until:** codebase changes — re-read any cited line before planning.
