# Phase 5 — UI Review

**Audited:** 2026-09-15 (re-audit after the UAT gap-closure plans 05-11 and 05-12; supersedes the first review, which audited the ten-plan state)
**Baseline:** abstract 6-pillar standards — this phase has no UI-SPEC.md; the binding contract is `05-CONTEXT.md` (D-01…D-18) **as superseded on one point by UAT `G-05-1`** (the Measured block leads the root; the reserved after-Attention slot is a revert, not a requirement), the plans' own `must_haves`/prohibitions, and the phase-2 design system the recap inherits (palette, registers, glyphs, indentation)
**Screenshots:** not captured — no dev server on ports 3000 / 5173 / 8080 (all closed: 000 at each), and this medium has no browser surface. Visual evidence used instead: the 20 committed golden frames in `internal/tui/testdata/` (byte-exact rendered frames, all read and cell-measured), the emitting code (`internal/tui/recap.go`, `columns.go`, `view.go`, `keys.go`, `buildpage.go`, `internal/render/box.go`, `text.go`, `recap_text.go`), the byte/cell measurements of each fixture, and the gates in `recap_test.go` / `columns_test.go` / `box_test.go`.
**Medium:** terminal TUI (bubbletea v2 + lipgloss v2 + bubbles viewport). "Colour" is SGR registers, "typography" is weight/intensity roles and glyphs, "spacing" is cells. Every finding is stated in those terms.

---

## Pillar Scores

| Pillar | Score | Key Finding |
|--------|-------|-------------|
| 1. Copywriting | 3/4 | Cards give every figure a stable grammar and the marker/clauses are named constants — but the three figures still spell their labels two ways (`loc …` vs `git: …`/`build: …`) and the run card's provenance word is the bare classifier name `generic`. |
| 2. Visuals | 3/4 | The block leads with real structure (bordered cards, isolated figures, two columns with aligned headings) — but the fold's 3/5 budget degrades *both* columns between 60 and 78 cells, and the selected run card's `> ` marker eats the card's left rail. |
| 3. Color | 3/4 | No hardcoded colour, 0 ESC bytes in all 20 goldens, and the red count now survives onto the output page — but `updating…` still spends the error red on an in-flight run in the same band where a non-zero count is red (W-4), and the accent's meaning has widened to cover data as well as chrome. |
| 4. Typography | 3/4 | Cards and folded columns now wrap word-aware (`render.WrapLine`) — but the stacked tiers below 60 cells and the pre-model state rows still break mid-token (W-1 residual), and folded continuations lose their 2-cell indent (W-12). |
| 5. Spacing | 3/4 | The fold's arithmetic spends the body exactly (left+gap+right == body), every joined row is exactly one wrapped row, and every body row of every golden measures exactly the pane — but the vertical budget at 45×24 is now exactly consumed by Measured+Position+Phases, leaving Attention zero rows (W-11), and the 30-cell tier is still unfrozen (W-9). |
| 6. Experience Design | 3/4 | **B-1 is fixed and proven** (the movement keys fall through to the band when the cursor clamps; the reach walk runs at 45×24 and 80×24) — but the band now always overflows at the narrow tier with no scroll affordance, and the footer never names the reader levels' way out (W-5). |

**Overall: 18/24** (up from 17/24; the one-point move is pillar 6, where the phase's own BLOCKER is now closed by a tested fix)

**0 BLOCKERs, 11 WARNINGs** (W-1 residual, W-4, W-5, W-7, W-8, W-9, W-10, W-11, W-12, W-13, W-14), 4 INFOs.

---

## Top 3 Priority Fixes

1. **The fold's column budget is a ratio where it should be a floor — the layout gets worse exactly where it turns on** — `columnWidths` (`internal/tui/columns.go:61-72`) gives the left column `(body-gap)*3/5`, so at the 60-cell threshold the cards are drawn 34 cells wide (interior 30) and the prose column is 24 cells (22 usable): the 39-cell `loc` line and the 42-cell `git` line both wrap *inside their cards*, and the git figure fits whole again only from 79 cells up (`columnWidths(79,"  ")` = 46/31; interior 42). One cell below the threshold — 59 cells, stacked — the same figures sit whole on a 59-wide card and prose measures 59, not 22. At 80 the budget is exactly tight: the 42-cell git figure has **zero** slack in a 42-cell interior, so any two-digit count in any clause (`git: 12 modified · 5 untracked · 2 conflicts` = 44 cells) wraps the figure line. **Impact:** every herdr pane between 60 and 78 cells gets a cramped card column and a 22–30-cell prose ribbon — worse than the stacked frame it replaced. **Fix:** make the left column a floor and derive the fold from it — `left = max((body-gap)*3/5, 46)` and don't fold unless `body-gap-46 >= 24` (i.e. threshold ≈ 72, with the figures whole from 79); freeze a 60×24 and a 70×24 frame so the threshold shape has a visual record, since today only 80×24 is frozen.
2. **The character wrap still owns the narrow tier** — `render.Box`/`render.WrapLine` made cards and folded columns word-aware, but below 60 cells the body's rows are logical lines handed to the viewport's `SoftWrap`, which cuts at a cell (`bubbles/v2@v2.2.1/viewport/viewport.go:274`). Frozen: `golden-recap-measured-45x24.golden:18-19` breaks `(state:` / `2/4)`; `golden-recap-empty-80x24.golden:3-4` still breaks `creat` / `e them`. **Impact:** the tier this product exists to serve is the one tier whose prose still breaks mid-token. **Fix:** run the stacked body's rows through the ladder that already exists (`render.WrapLine`) at `recapBodyWidth` in `recapRootRows`' stacked branch (`recap.go:1050-1059`) and the state rows in `recapEmptyState`, regenerating the three affected goldens; D-04's wrap-not-pan decision is untouched.
3. **A band that always overflows at 45×24 with no affordance that it does** — at 45×24 the 21-row band is now exactly consumed by the Measured heading + two cards (11 rows), Position (5), a separator and Phases (3), so Attention — blockers, verification gaps, blocked UAT — is entirely below the fold on the reader's first screen. Nothing says so: the viewport has no scrollbar (no `Scrollbar` field in `bubbles/v2@v2.2.1/viewport`), the recap's footer passes an empty left zone (`view.go:197-206`), and the ladder never renders an offset (`keys.go:242-260`). The `j` that scrolls after the cursor clamps (`recap.go:349-365`) looks identical to the `j` that moved the cursor. **Impact:** the one section that names what is wrong can be missed at the tier with the least room to miss it. **Fix:** put the band's overflow in the footer's state zone (the recap's left zone is free — e.g. `3/21`) or a `⋮` rail marker, and consider ordering Attention above Phases in the stacked path, where the reader's whole screen is the report.

---

## Status of the Previous Review's Findings

| Prior | Finding | Status |
|-------|---------|--------|
| **B-1** | Measured rows unreachable by keyboard at 45×24 | **RESOLVED** — `recapKey` falls through to the viewport when `recapMove` cannot move (`recap.go:349-365`, with B-1/WINDOWS #36 named in the comment), `recapMove` reports "no move" rather than publishing (`recap.go:614-638`), `TestRecapRootReachability` runs the reach walk at 45×24 **and** 80×24 (`recap_test.go:945-967`), and the reorder puts the git card on the opening 45×24 screen (`golden-recap-measured-45x24.golden:8-12`). UAT test 5 passed in a real pane. |
| **W-1** | Character-based wrap breaks words mid-word | **PARTIALLY RESOLVED** — cards (`render.Box` → `wrapCells`) and folded columns (`render.WrapLine`) are word-aware with a character fallback and a count-gap break refusal (`box.go:160-230`); the stacked tiers and the pre-model state rows are unchanged (see priority fix 2). |
| **W-2** | Run row lacked the `counted` provenance marker | **CLOSED BY DECISION** — UAT test 7 accepted the divergence and 05-11's key-decisions record the reason (a run is a key the reader pressed, not a reading behind their back). The *documentation* is now the defect: W-14. |
| **W-3** | Three label spellings for three sibling rows | **PARTIALLY RESOLVED** — the clause lines now all lead their figure (marker + clauses + age), but the figure lines still disagree: `loc 1,240 code …` (no colon, `recap.go:1854`) vs `git: 3 modified …` (`recap.go:1933`) vs `build: 3 errors` (`recap.go:1989`), frozen at `golden-recap-measured-80x24.golden:4,9` and `golden-recap-measured-build-80x24.golden:13`. |
| **W-4** | Error red spent on an in-flight run | **OPEN** — `updatingMark()` is still `SGRBoldRed` (`recap.go:2084-2086`), rendered on the run row when nothing is held (`recap.go:1992`) and beside a retained result (`recap.go:2005`), in the band where a non-zero count is red (`recap.go:2015-2021`). |
| **W-5** | Footer never names the reader level's way out | **OPEN** — the recap ladder (`keys.go:243-260`) has no `esc back` rung; `golden-buildoutput-80x24.golden:24` still reads `j/k move  B run build  T run tests  tab log  ? help` on a page that Esc exits. |
| **W-6** | `3 errors` red on the report, dim on the page | **RESOLVED** — `buildPageOutcome` now composes the count through `m.measuredRunCount` (`buildpage.go:104-112`), the same helper the card uses, so the red survives onto the page (inside the page's dim span; see INFO-2 for the nesting artefact). |
| **W-7** | `▸` means two things | **OPEN** — `render.GlyphCurrent` (`recap_text.go:21`) and `recapFoldClosed` (`recap.go:113`) are still the same rune. |
| **W-8** | `Measured` heading over five blank lines in cold frames | **IMPROVED, RE-RAISED AS W-8** — the fold gives the empty block one blank row and Phases follows it in the same column (`golden-recap-root-80x24.golden:2-4`), but the block now **leads**, so a cold root opens on a heading with nothing under it. |
| **W-9** | The 30-cell tier is asserted but never frozen | **OPEN** — `TestRecapFoldBoundary` renders 30×10 and asserts properties; no 30-cell band golden exists, and 05-12's own issues section records that at 30×10 the band does not open on the block (`05-12-SUMMARY.md:241`), so the finest tier's shape is still unseen. |

---

## New Findings From the Gap Closure

- **W-10 (Visuals/Spacing, WARNING)** — the fold's budget, above (priority fix 1).
- **W-11 (Experience/Space, WARNING)** — the overflowing band with no affordance, above (priority fix 3).
- **W-12 (Spacing/Typography, WARNING) — folded continuations drop the row's own indent.** `columnRowLines` re-opens only a *rail* on continuation lines and passes a row's own leading whitespace through the wrap body (`internal/tui/columns.go:86-95`), so a bullet's wrapped text starts at the column's cell 0 while the bullet starts at cell 2: `golden-recap-measured-80x24.golden:10-13` reads `  - blocker: One recorded` (cell 50) then `blocker, so the Attention` / `section carries a bullet rather` (cell 48), and the progress line's continuation `plans 0/2 (state: 2/4)` sits 2 cells left of the line it belongs to. The code already argues the rule for rails ("a wrapped line without its rail would read as a line outside the card"); the same argument holds for an indent. **Fix:** capture the leading whitespace of `row.text` and re-open it as `head` on continuations (the rail branch is the template).
- **W-13 (Visuals, WARNING) — the cursor's marker eats the card's left rail.** `recapMarkerText` strips `render.BoxRailPrefix` — the card's `│ ` — and `recapLines` writes `> ` in its place (`recap.go:665-688`), so a selected run card renders `> build: 3 errors … │` between intact top and bottom rules: the box reads as open on the figure line. The cell contract is right (the figure keeps its column, `TestRecapMarkerKeepsColumn`, `recap_test.go:3585-3644`) and only held run cards can be selected, but no golden freezes the state — the frozen build frame has the cursor on a phase row — so the look of the product's one selected card is unverified, and a reader may read `>` as part of the border. **Fix:** freeze the selected-card frame and either accept it explicitly in a comment or mark the selection inside the card (accent the figure, or draw the marker in a two-cell gutter outside the box).
- **W-14 (Copywriting, WARNING-lite) — the run marker's documentation now contradicts the shipped decision.** `measuredMarker`'s doc still says "The mark sits on each measured line … must still meet the mark where the figure is" (`recap.go:1618-1632`) while no run card carries it, and `05-06-SUMMARY.md:253` still claims the run's figure carries the same marker. The behaviour is decided (UAT test 7, `05-11-SUMMARY.md:60`); the stale sentences will re-open the question for the next reader. **Fix:** amend the constant's doc to name the run's rule (a keyed result, not a traversal) and correct the summary.
- **INFO-1 (Color) — the accent's meaning has widened.** `SGRBoldYellow` now marks section headings (4 per root frame), the cursor (`recap.go:669`), and every figure line (`recap.go:1753`): 8-9 accent spans in one 80×24 frame, where phases 2-4 spent it on chrome and the current row only. Justified by `G-05-1` (the KPI surface had to be designed, and the accent is the product's only emphasis register), but the register no longer means one thing — and the card grammar gives no other emphasis to the figure in monochrome.
- **INFO-2 (Color) — nested registers terminate the outer one.** `render.Style` closes what it opens, so a styled span inside another ends the outer sequence at its own reset: the output page's `exit 1 · 3s · 3 errors · generic` (`buildpage.go:104-112`) leaves ` · generic` undimmed after the red count, and a run qualifier after a red count (` · exit 7`) loses the card's accent — the latter recorded and accepted in `05-11-SUMMARY.md:61`.
- **INFO-3 (contract) — `G-05-1` asked for "colour, borders, background"; the shipped cards paint none.** The border is printed runes in `SGRDim`, the figure line takes the accent, and no cell anywhere paints a background — a gate asserts it (`sgrPaintsBackground`, `05-12-SUMMARY.md:239`). The background is a deliberate refusal (it would break the no-painted-background precedent and monochrome parity), but the gap's own truth names it, so the UAT re-test should read that as an accepted deviation rather than an omission.
- **INFO-4 (Visuals) — the run row's in-flight and could-not-run states are frozen only as footer text.** No golden shows `build: updating…` on the card-less row (`golden-recap-updating-80x24.golden` carries the footer's `updating…` and no run row); the state is unit-asserted (`TestMeasuredLineShape`) but visually unrecorded, and it is the state a reader meets the instant they press `B`.

---

## Answers to This Audit's Questions

**1. Does anything read poorly in a narrow pane?** Three things, in order of severity. (a) At 45×24 the prose still breaks mid-token (`(state:` / `2/4)`, W-1 residual) and the continuation is unindented. (b) The Attention section is now entirely below the fold at 45×24 with no cue that the band continues (W-11) — the reader's whole screen is Measured + Position + Phases. (c) The cards are legible: at 45 cells the loc figure line is 40 cells inside a 41-cell interior, the clause wraps at a space, and the box rules measure exactly 45 in every golden — the card grammar is the part of the narrow tier that reads *well*.

**2. Did the fold introduce a hierarchy or alignment problem?** At 80×24 the fold is clean: both headings share row 2, the left cards open at row 3 beside Position's first line, the left column is paid out to exactly 46 cells before the 2-cell gap, and every joined row measures exactly 80. The problems are at the boundary and inside the wrapped line: at 60–78 cells the *left* column no longer holds the figures the 3/5 split was chosen to carry, and the *right* column wraps a short sentence across 4 rows at a 22-cell measure (W-10); and inside the right column, wrapped continuations are not indented to their own bullet (W-12), so the Attention list's left edge alternates between cell 50 and cell 48 while its top-level heading sits at 48. Relative order also changes between tiers (position of Position vs Phases), which is documented but means a reader who resizes across 60 cells sees the report reordered.

**3. Does the cards' emphasis carry in monochrome?** Partly, and by construction it carries as *structure*, not as weight. All 20 goldens contain zero ESC bytes, so the frozen frames *are* the monochrome reading: the figure line is distinguished from its clause lines by position (it is the first interior line, always, because the composer isolates it — `recap.go:1745-1760`) and by the enclosure, and the border runes are printable so the block survives. But in monochrome the figure and its own qualification are the same intensity — no bold, no dim difference — so a reader without colour gets the *order* of the facts and the *box*, not a visual "big number". That is exactly what `box.go:9-18` claims as its contract, and it is a weaker answer to `G-05-1`'s "big figures" than the colour frame gives: the isolation is the terminal's whole vocabulary for "large". The cheap lift, if the block ever moves again, is to alternate the clause line's register (dim) so the pair differs in intensity even with SGR stripped of hue — dim is intensity, not colour, and survives.

---

## Detailed Findings

### Pillar 1: Copywriting (3/4)

**Contract met.** Every phase-5 string is still a named constant; the card grammar added no ad-hoc prose: `recapMeasuredHeading = "Measured"` (`recap.go:1616`), `measuredMarker = "counted"` (`recap.go:1632`), `measuredRefreshFailed = "refresh failed"` (`recap.go:1664`), `recapConfigError` (`recap.go:73-74`), the two empty states (`buildpage.go:30-37`), `runTimedOut`/`runCouldNotRun` (`recap.go:1644-1650`), `errorNoun`/`lineNoun` singulars, and `render.AgeLabel` as the one age vocabulary. A grep for generic labels (`Submit|Click Here|OK|Cancel|Save`) and for pattern-built prose finds nothing. The shortfall clause still names the kind of omission rather than the paths (`recap.go:2119-2149`), and zeros are never printed in it.

**W-3 (residual, see the table).** Two spellings for three figure lines. **Fix:** `loc: 1,240 code …` or drop the colons on `git:`/`build:`; one form decided at the constants.

**W-14 (new).** The run marker's rule is decided but its doc and `05-06-SUMMARY.md:253` still assert the opposite.

**INFO.** `generic` (`recap.go:2003`, from `measured.MethodGeneric`) is the bare name of the classifier that accepted the count. It is honest provenance and it is config-derived, but nothing on the line says what kind of noun it is — the section's other provenance word is a verb (`counted`). A reader meeting `generic · 2 minutes ago` under `build: 3 errors` has to infer that the first token names the rule. Worth a decision note rather than a rewrite; `by generic` or `rule: generic` costs two cells at the narrowest tier where the line is already tight.

### Pillar 2: Visuals (3/4)

**Contract met.** The root now has a clear, structural focal point — the bordered KPI block at the top-left, figures isolated on the first interior line — and at 80×24 the two columns are genuinely engineered: headings flush at cells 0 and 48 (`foldRightColumn`-verified, `TestRecapFoldBoundary`, `recap_test.go:1404-1428`), each side pre-wrapped so no joined row can be re-wrapped by the viewport (`TestJoinedFrameIntegrity`, `recap_test.go:1137-1168`), and the gap cells provably blank and unpainted. The measured block renders nothing for a figure that has never been measured (no placeholder, `recap.go:1746-1748`), so the frame never shows a zero that would read as a measurement.

**W-10 (new, priority fix 1).** The fold's ratio. Numbers in the fix above; the frozen 80×24 frames are the fold's best case, not its typical one.

**W-13 (new).** The marker opens the box on the selected card; no frozen frame shows it.

**W-8 (re-raised).** The cold root now opens on `Measured` followed by one blank row and `Phases` (`golden-recap-root-80x24.golden:2-4`); the block leads, so its empty state is the report's first impression, and `A-05-11` forbids a *figure* placeholder, not a statement. **Fix (low):** a dim `not measured yet` row inside the block when neither figure has landed.

### Pillar 3: Color (3/4)

**Contract met.** No hardcoded colour exists: a grep for hex / `rgb(` / `Background(` / `lipgloss.Color` across non-test `internal/` returns only issue numbers in comments and `context.Background()`. All emission goes through `render.Style` with the seven SGR constants gated by `m.profile.Enabled`; the recap spends three of them (`SGRBoldYellow` 6 sites, `SGRDim` 7, `SGRBoldRed` 3) plus `render.Box`'s own dim border (`box.go:107-116`). Monochrome parity is proven, not asserted: **all 20 goldens carry zero ESC bytes** (byte-checked in this audit), and `TestGoldenColourOverlay` strips SGR from a colour frame and requires the monochrome fixture back. The 60/30 split holds: chrome dim, figures/accents the loud minority, red reserved for counts and loud states.

**W-4 (open).** `updating…` is still `SGRBoldRed` (`recap.go:2084-2086`) and appears on the run row (`recap.go:1992`, `2005`) in the same band where a non-zero count is `SGRBoldRed` (`recap.go:2015-2021`). **Fix:** give the in-flight mark the accent (as the other transient states take) or the dim register, and keep red for counts.

**RESOLVED: W-6.** The count keeps its register on the page now (`buildpage.go:104-112`).

**INFO-1 / INFO-2.** The accent's widened role and the nested-register termination, above.

### Pillar 4: Typography (3/4)

**Contract met.** Two weights (bold, normal) plus one intensity (dim) and plain — no more; the new card layer adds no register, it composes with the existing ones (`render.Style` sites: 16 in `recap.go`, 5 in `box.go`). The box runes are one cell each and printable (`box.go:32-46`), so the type's structure is monochrome-safe. Evidence is never dimmed; ages come from one vocabulary that emits no SGR (`render/text.go:113-122`), so a stored age cannot smuggle colour into a stored string.

**W-1 (residual, priority fix 2).** Word-aware inside cards and columns, character-based everywhere else. Frozen: `golden-recap-measured-45x24.golden:18-19`, `golden-recap-empty-80x24.golden:3-4`.

**W-12 (new).** The folded wrap drops the row's own indent on continuations (`columns.go:86-95`); frozen at `golden-recap-measured-80x24.golden:10-13`.

**W-7 (open).** `▸` still means "you are here" at the root and "this wave is folded" one level down (`recap_text.go:21`, `recap.go:113`).

### Pillar 5: Spacing (3/4)

**Contract met.** Geometry is exact and measured rather than asserted: `assertKPIFrameFits` renders every KPI frame at 80×24, 45×24 and 30×10 and requires the fit, and this audit re-measured every golden cell-by-cell — every body row of every band frame measures **exactly** its pane's width (80 in the 80-cell frames, 45 in the 45-cell frame), the banner and footer rows excepted exactly as the renderer composes them. The fold's arithmetic spends the body exactly (`left + gap + right == body`, `TestColumnWidths`, `columns_test.go:222-244`) and refuses to emit an over-wide row (`columnPad`, `columns.go:182-192`). The indentation ladder is one system: sections at 0, rows at 2, sub-rows at 4, page evidence at 2, and the card's rail + padding (2 cells) puts a figure's content in the same column a plain row's text occupies.

**W-11 (new).** At 45×24 the vertical budget is exactly consumed by Measured + Position + Phases, so Attention has zero rows and no cue exists that it is only a scroll away.

**W-12 (new).** The cell-level statement of the hanging indent.

**W-9 (open).** No 30-cell band golden; `TestRecapFoldBoundary` asserts at 30×10 but the shape is unrecorded, and 05-12 records that the band does not open on the block there.

### Pillar 6: Experience Design (3/4)

**Contract met, and the phase's own blocker is closed.** State coverage remains unusually complete and each state is stated rather than implied: loading (`updating…` on the row and the footer), empty (`buildPageNoRun`/`buildPageNoOutput`, the pre-model states), failure (`refresh failed`, `could not run`, `timed out`, `exit N`), refused configuration (`recapConfigError` above every state), disabled bindings (run keys exist only for configured commands; a run row is selectable only while a result is held — `recap.go:1798-1811`), staleness (one word, two causes), and keep-last-good with the age that belongs to the retained figure. The zero-cost discipline survives the card layer: rows are stored strings composed on the update goroutine, the renderer reads no clock, `render.Box` reads no clock and touches no model (`box.go:19-20`).

**RESOLVED: B-1.** The fall-through (`recap.go:349-365`) is the general rule the level needed — the cursor owns the press while it can move, and the band takes exactly the presses it cannot — and it is proven on three surfaces: the reach walk at 45×24 and 80×24 (`recap_test.go:945-967`), the one-owner gate that asserts a press moves the cursor *or* scrolls, never both (`recap_test.go:969+`), and the frozen 45×24 frame that now opens with the git card on screen. UAT test 5 passed in a real herdr pane. The phase's verification report entry (#36) is closed.

**W-5 (open).** The footer still never names `esc back` on the reader levels (`keys.go:243-260`; `golden-buildoutput-80x24.golden:24`).

**W-11 (new).** Reachability without a cue: the rows are reachable (B-1's fix) but nothing tells the reader there is more report below, and `j`'s second role is invisible.

**INFO-4.** The in-flight run row is unit-asserted but not frozen.

---

## Verification Performed During This Audit

- Screenshot storage: `.planning/ui-reviews/.gitignore` verified present (created by the first audit) and covering `*.png *.webp *.jpg *.jpeg *.gif *.bmp *.tiff` before any capture was considered; no binaries were produced.
- Dev-server detection: ports 3000, 5173 and 8080 all closed (000) — no browser surface exists for this medium, so the goldens are the visual record.
- All 20 `.golden` fixtures read; zero ESC bytes in every one (byte-checked), and every row measured in cells: no row exceeds its pane, every body row of a band frame measures exactly the pane.
- Fold arithmetic re-derived by hand at 60/70/78/79/80 cells and cross-checked against `TestColumnWidths` (46/32 at 80).
- Colour emission: 0 hardcoded colour sites in non-test `internal/` (matches were comment text and `context.Background()`); 16 + 8 + 1 + 5 `render.Style`/`Style` call sites across `recap.go`, `live.go`, `buildpage.go`, `box.go`, each a declared role.
- Registry audit: **skipped** — `components.json` absent (no shadcn) and no third-party registry is declared; the only supply chain is the Go module graph. No `## Registry Safety` section is required.
- Frame-fit contract read from the source of truth: `assertKPIFrameFits` (three tiers) and `TestJoinedFrameIntegrity` (width, one-wrapped-row-per-joined-line, gap never painted, marker column, reach at 80×24 and 45×24) — no golden was regenerated for this review.

---

## Files Audited

**Phase record and contract**
- `.planning/phases/05-measured-kpis-hardening/05-CONTEXT.md`, `05-UAT.md` (G-05-1, tests 1-8), `05-VERIFICATION.md`
- `05-11-PLAN.md`/`05-11-SUMMARY.md`, `05-12-PLAN.md`/`05-12-SUMMARY.md` (in full), `05-06-SUMMARY.md:253`
- The prior `05-UI-REVIEW.md` (this file's predecessor) and `.planning/phases/02-live-log-view/02-UI-REVIEW.md` (inherited design system)

**Frozen frames (primary visual evidence)**
- `internal/tui/testdata/*.golden` (all 20; `golden-recap-measured-80x24`, `-measured-45x24`, `-measured-build-80x24`, `-root-80x24`, `-kpi-clear-80x24`, `-stale-80x24`, `-updating-80x24`, `-kpi-phase-45x24`, `golden-buildoutput-80x24`, `golden-recap-empty-80x24` measured cell-by-cell)

**Rendering surface**
- `internal/tui/recap.go` (root rows/fold 1027-1119, card composers 1620-2010, marker 660-688, key table 290-368, cursor 530-638), `internal/tui/columns.go` (whole), `internal/tui/view.go` (footer 197-212, shared threshold 83-84), `internal/tui/buildpage.go` (whole), `internal/tui/keys.go` (ladders 180-269)
- `internal/render/box.go` (whole), `internal/render/text.go` (registers 21-33), `internal/render/recap_text.go` (glyphs, `RecapIndent` 35, position/attention lines 79-106)
- `internal/tui/recap_test.go` (`TestJoinedFrameIntegrity` 1123+, `TestRecapRootReachability` 945+, `TestRecapFoldBoundary` 1400+, `TestRecapMarkerKeepsColumn` 3571+), `internal/tui/columns_test.go`

**Dependency read from the module cache (wrap mechanism, scroll affordance)**
- `charm.land/bubbles/v2@v2.2.1/viewport/viewport.go` (soft wrap at 274; no scrollbar support)
