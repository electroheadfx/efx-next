# Phase 5 — UI Review

**Audited:** 2026-09-15
**Baseline:** abstract 6-pillar standards — this phase has no UI-SPEC.md; the binding contract is `05-CONTEXT.md` (D-01…D-18), the plans' own `must_haves`/prohibitions, and the phase-2 design system the recap inherits (palette, registers, glyphs, indentation)
**Screenshots:** not captured — no dev server on ports 3000 / 5173 / 8080 (all closed), and this medium has no browser surface. Visual evidence used instead: the 20 committed golden frames in `internal/tui/testdata/` (byte-exact rendered frames, all read), the emitting code (`internal/tui/recap.go`, `buildpage.go`, `live.go`, `view.go`, `keys.go`, `model.go`, `measuredstate.go`, `internal/render/*`), and the byte/cell measurements of each fixture.
**Medium:** terminal TUI (bubbletea v2 + lipgloss v2 + bubbles viewport). "Colour" is SGR registers, "typography" is weight/intensity roles and glyphs, "spacing" is cells. Every finding is stated in those terms.

---

## Pillar Scores

| Pillar | Score | Key Finding |
|--------|-------|-------------|
| 1. Copywriting | 3/4 | Fixed literals, no error text in the frame, honest empty/error states — but the run row is the only measured row without the `counted` provenance marker, and the band's three rows spell their labels three ways. |
| 2. Visuals | 3/4 | Clear hierarchy (accent headings, `>` cursor, dim tail) — but the "Measured" heading renders over five blank lines in cold frames, and the run row's visual grammar differs from its two siblings. |
| 3. Color | 3/4 | No hardcoded colour, monochrome parity proven (0 ESC bytes in all 20 goldens) — but `updating…` spends the error red on an in-flight run inside the same band where a non-zero count is error red, and the page re-renders that same red count dim. |
| 4. Typography | 3/4 | Two weights + dim + plain, exactly; but the body's soft wrap is character-based, so words break mid-word at every narrow width (`Att`/`ention`, `unr`/`esolved`), and `▸` carries two meanings. |
| 5. Spacing | 3/4 | Geometry is exact at all three tiers (80×24, 45×24, 30×10 asserted); indentation ladder 0/2/4 is consistent — but the band's label separators are inconsistent, and at 45×24 the section's tail has no layout path into the band. |
| 6. Experience Design | 2/4 | Exceptional state coverage (loading, empty, failure statements, disabled bindings) undermined by one dead end: at 45×24 the measured rows cannot be reached by any bound key, which the phase's own verification report has open. |

**Overall: 17/24**

**1 BLOCKER (B-1, priority fix 1), 7 WARNINGs** (W-1 and W-2 are priority fixes 2 and 3; the other five are tabulated in the detailed findings).

---

## Top 3 Priority Fixes

1. **The measured band's tail is unreachable at the 45-cell tier** — `internal/tui/recap.go:514-522` makes only phase and build rows selectable at the root, `internal/tui/recap.go:360-362` scrolls the viewport at the plan/build levels only, and `internal/tui/model.go:1348-1350` returns before the log's `g`/`G`/`H` arms (`model.go:1383-1388`), so no bound key can bring the git-state row into the band — proven by `golden-recap-measured-45x24.golden` (the row is absent) and recorded in `05-05-SUMMARY.md:220`. **Impact:** in the default project (no `.efx-next.yaml`, so no build row below it to follow the cursor onto) the git figure — KPI-04's entire output — cannot be read at 45×24, the narrow tier this product exists to serve. **Fix:** let the movement keys fall through to the viewport when `recapMove` cannot move the cursor (the same rule `recapScrollsViewport` already encodes for reader levels), and regenerate `golden-recap-measured-45x24.golden` with the git row in the band.
2. **The recap body hard-wraps mid-word at narrow widths** — the viewport's `SoftWrap` computes line height from cell width (`bubbles/v2@v2.2.1/viewport/viewport.go:274`) and cuts at that column, so the frozen frames contain `Att`/`ention` and `state:`/`2/4` (`golden-recap-measured-45x24.golden:14-16, 21-23`), `unr`/`esolved` at 80 (`golden-recap-measured-80x24.golden:19-20`), and `creat`/`e them` (`golden-recap-empty-80x24.golden:3-4`). **Impact:** every wrapped prose line — including the shortfall clauses and the failure statements phase 5 added — is read mid-word exactly where the pane is narrowest. **Fix:** word-wrap the published lines with `x/ansi`'s `Wordwrap` at the band width before `recapPublish` hands them to the viewport (re-applied on `WindowSizeMsg`), and regenerate the affected goldens; the recap's decision to wrap rather than pan (D-04) is preserved.
3. **The run row lacks the `counted` provenance marker its siblings carry** — `internal/tui/recap.go:1764` composes the prefix as `"  " + kind.label() + ": "` while the loc and git rows lead with `measuredMarker` (`recap.go:1643-1644`, `recap.go:1719-1720`), frozen in `golden-recap-measured-build-80x24.golden:22` as `build: 3 errors · generic · 2 minutes ago`. **Impact:** D-17/KPI-06's provenance rule (the marker exists precisely so a reader whose pane cannot show the heading still meets it — `recap.go:1480-1494`) is unmet on the third measured row, and `05-06-SUMMARY.md:253` claims the opposite ("the run's own figure carries the same provenance marker"). **Fix:** compose the run prefix as `counted  build: …` (or record a decision that the method value supersedes the marker), and regenerate `golden-recap-measured-build-80x24.golden`.

---

## Answers to the Phase's Audit Questions

**1. Can a reader with no colour distinguish measured from derived figures?** Yes for two of the three rows, no for the third. `counted` is a word, not a hue (`recap.go:1480-1494`), it leads each of the two figures' lines (`golden-recap-measured-80x24.golden:19, 21`), and the derived figures above carry none of it — legible in monochrome by construction. The run row carries no marker (W-2), so the answer there is no. The conflict clause stays red only when non-zero (`recap.go:1716-1718`), which is a colour that means something, not a provenance signal.

**2. Narrow-pane behaviour at 45 cells: does anything truncate, and is load-bearing content kept?** Nothing is truncated — the recap wraps rather than pans (D-04, `recap.go:360-362`), and `assertKPIFrameFits` (`recap_test.go:2765-2774`) proves every KPI frame fits its pane exactly at 80×24, 45×24 and 30×10 with no ESC byte. But the wrap is character-based (W-1), and the band's tail has no path into view (B-1): in `golden-recap-measured-45x24.golden` the loc row's `counted` marker survives on the first wrapped line and its age on the last, while the git row is entirely outside the band. A `refresh failed` clause (appended after the age) would land past the last visible line at this tier. The ages and the marker survive; the second figure does not.

**3. Are failure statements consequences rather than raw errors?** Yes, and the placement logic is sound. The refused configuration is one dim literal naming the file and the remedy the tool actually implements — `recapConfigError` = `".efx-next.yaml refused - no commands bound; fix it and restart"` (`recap.go:73-74`) — prepended above every body state including `!valid` (`recap.go:737-744`), so it rides whichever page the reader is on. A failed traversal is one literal, `refresh failed` (`recap.go:1526`), composed once (`recap.go:1670-1675`), appended after the figure and its age rather than substituting for them (`recap.go:1721-1728`), with a row of its own when nothing was ever measured (`recap.go:1697-1709`). No loader message or traversal error text can reach the frame (grep-gated, `05-08-SUMMARY.md` D4). The one gap is wording, not placement: `refresh failed` names the mechanism but neither the consequence (the figure is the last good one) nor the remedy (`r`), where its siblings name both.

**4. Do the new rows read as the same document as the phase 3–4 grammar?** Mostly. Same indentation ladder (0 section headings / 2 rows / 4 sub-rows), same ` · ` clause separator, same age vocabulary (`render.AgeLabel`), same section heading helper, same `stale` word as the footer. The deviations are enumerated: the three label spellings (W-3), the missing marker (W-2), the page's column-0 dim outcome against the plan page's indented `file:`/`status:` fields (W-6), and the shared `▸` (W-7).

---

## Detailed Findings

### Pillar 1: Copywriting (3/4)

**Contract met.** Every phase-5 string is a named constant: `buildPageNoRun`/`buildPageNoOutput` (`buildpage.go:30-37`), `buildPageOmission`/`buildPageTruncation` (`buildpage.go:123-146`), `runTimedOut`/`runCouldNotRun`/`measuredRefreshFailed` (`recap.go:1504-1527`), `recapConfigError` (`recap.go:73-74`), the two empty states (`recap.go:80-83`), the `counted` marker (`recap.go:1494`), `lineNoun`/`errorNoun` singulars at one. The empty states are different sentences because they are different facts ("no run yet" vs "the run counted no diagnostics"), and the omission/truncation notices are sentences rather than bare counts so a reader who counts the lines is told what they are. A grep for generic labels (`Submit|Click Here|OK|Cancel|Save`) and for pattern-built prose finds nothing in the phase's files.

**W-2 (priority fix 3) — the run row carries no provenance marker.** `recap.go:1764` vs `recap.go:1643-1644` and `recap.go:1719-1720`; frozen in `golden-recap-measured-build-80x24.golden:22`. The marker's own comment states it must sit on each measured line because "a reader who has scrolled past the heading — or whose pane cannot afford it — must still meet the mark where the figure is" (`recap.go:1484-1487`); the run rows are the case that comment describes and the only case that fails it.

**W-3 — three label spellings for three sibling rows.** `counted  loc 1,240 code …` (no colon; `recap.go:1643-1646`), `counted  git: 3 modified …` (colon; `recap.go:1719-1720`), `  build: 3 errors …` (colon, no marker; `recap.go:1764`). All three are frozen in `golden-recap-measured-build-80x24.golden:19-22`. A reader who has learned the band's column grammar meets three variants of it in one section; `counted  loc: …` would make the three rows align. **Fix:** one spelling for the three labels, decided at the constants.

**INFO — `refresh failed` is thinner than its siblings.** It states the mechanism and keeps figure and age (`recap.go:1658-1675`), but where `recapConfigError` names the consequence and the implemented remedy, this clause names neither — the remedy is `r`, which every other measured-surface comment already mentions (`recap.go:1539-1542`). Not charged as a WARNING: the row is one line at the narrow tier and already carries figure, shortfall and age.

### Pillar 2: Visuals (3/4)

**Contract met.** One focal point, structural: the `>` cursor marker in column 1 plus accent section headings (`recapSectionHeader`, `recap.go:965`), and the root report reads top-to-bottom in a fixed section order asserted by `recapMeasuredPosition` (`recap.go:1569-1583`: heading, loc, git, then configured commands build-before-test). The measured band's dim tail marks state without competing: `stale`/`refresh failed` dim (`recap.go:1852-1854`, `1670-1675`), non-zero counts red (`recap.go:1716-1718`, `1790-1796`). No icon-only controls exist; nothing is decorated inline.

**W-8 — the `Measured` heading renders over five blank lines in cold frames.** `golden-recap-root-80x24.golden:18-23`: heading, then nothing until the footer. It is deliberate (A-05-11: the heading is derived text so layout does not depend on timing) and transient in a live program (the git row lands on recap entry), so it is not scored as a defect — but 05-08's own argument for stating a first failure ("a band that is simply absent is indistinguishable from one that has not loaded", `05-08-SUMMARY.md`) applies to this frame too: the reader of a cold root cannot tell "not measured yet" from "measured nothing". A dim statement row would not violate A-05-11's rationale, which forbids a *figure* placeholder, not a statement. **Fix (low priority):** consider a dim `not measured yet` row, or accept and record.

**W-5 (instance) — the run row's visual grammar differs from its siblings.** `  build: 3 errors · generic · 2 minutes ago` (`golden-recap-measured-build-80x24.golden:22`) against `  counted  loc …` / `  counted  git: …` above it: same indent, different leading token, different spacing. Covered as W-2/W-3.

### Pillar 3: Color (3/4)

**Contract met.** No hardcoded colour exists anywhere: a grep for hex/rgb/`Background(`/`.Color(` across `internal/tui` and `internal/render` (non-test) returns nothing, and all emission goes through `render.Style` with the seven SGR constants gated by `m.profile.Enabled`. Monochrome parity is proven, not asserted: all 20 goldens carry zero ESC bytes (verified byte-wise in this audit) and `TestGoldenColourOverlay` (`golden_test.go:442`) strips SGR from a colour frame and requires the monochrome fixture back. The measured band adds no new colour: figures plain, clauses red only when non-zero, stale/failure dim. The 60/30 split is respected — chrome and non-evidence dim, figures dominant, accent spent on headings and the loud states.

**W-4 — the error red is spent on an in-flight run.** `updatingMark()` is `SGRBoldRed` (`recap.go:1856-1861`, reusing `updatingLabel` from `live.go:227-228`) and is rendered on the run row both while a fresh run is in flight (`recap.go:1767`) and beside a retained result being replaced (`recap.go:1779-1781`), in the same band where a non-zero error count is `SGRBoldRed` (`recap.go:1792-1794`). A reader watching their build run and a reader looking at a broken build see the same colour in the same section. D-16 locked the footer's pair as the loud register, but the run row's use is new here. **Fix:** give the row's in-flight mark the accent (`SGRBoldYellow`, as the other transient states take) or the dim register, and keep red for counts.

**W-6 — the same figure in two registers across two surfaces.** `3 errors` is bold red on the report row (`recap.go:1792-1794`) and dim on the page it opens (`buildPageOutcome` via `buildPageDim`, `buildpage.go:104-112`, `recap.go:58`-style composition at `buildpage.go:58`): `golden-buildoutput-80x24.golden:3` reads `exit 1 · 3s · 3 errors · generic`, while `golden-recap-measured-build-80x24.golden:22` reads the same count red. A reader who follows a red count and finds it grey has been told two things. **Fix:** keep the count clause in its register on the page (the page's dim register is right for the outcome's *other* facts), or record the choice at `buildPageDim`.

### Pillar 4: Typography (3/4)

**Contract met.** Two weights (bold, normal) plus one intensity (dim) and plain — no more; the phase's files use `render.Style` at 19 sites (`recap.go` 15, `live.go` 3, `buildpage.go` 1), every one of them a declared role. Registers are used consistently: evidence is never dimmed (`buildpage.go:88-89`: "the diagnostics themselves are never dimmed — they are the page"), chrome and non-evidence are, counts that need action are red. The singular machinery is right (`errorNoun`, `lineNoun`), ages are one vocabulary (`render.AgeLabel`, `render/text.go:113-122`, which emits no SGR so a stored age cannot smuggle colour into a stored string), and the page's notices are sentences.

**W-1 (priority fix 2) — the wrap is character-based, so words break mid-word at every narrow width.** Frozen evidence: `golden-recap-measured-45x24.golden:6-7` (`state:` / `2/4`), `:14-16` (`Att` / `ention`, `o` / `nly figures.`), `:21-23` (`unr` / `esolved`); the same `unr`/`esolved` break already occurs at 80 (`golden-recap-measured-80x24.golden:19-20`); `golden-recap-empty-80x24.golden:3-4` breaks `creat`/`e them`. The mechanism is the viewport's soft wrap, which derives line height from `ansi.StringWidth` and cuts at that column (`bubbles/v2@v2.2.1/viewport/viewport.go:274`). **Fix:** word-wrap published lines at the band width (`x/ansi` `Wordwrap`) before `recapPublish`; D-04's wrap-not-pan decision is untouched.

**W-7 — `▸` means two things.** `render.GlyphCurrent = "▸"` (`internal/render/recap_text.go:21`) marks the current phase in the root's list (`golden-recap-root-80x24.golden:9`, `> ▸ 01 Fixture Diverging`), and `recapFoldClosed = "▸"` (`recap.go:112-113`, used at `recap.go:1057-1059`) marks a folded wave in a phase page — the open form is `▾` (`golden-recap-phase-80x24.golden:7`). A reader who learned `▸` = "you are here" from the root meets it as "this is folded" one level down. **Fix:** keep `▾`/`▸` for folds and give the current phase a different mark; note the glyph is shared with the text mirror (D-10), so the change lands in both.

### Pillar 5: Spacing (3/4)

**Contract met.** Geometry is exact and measured rather than asserted: `assertKPIFrameFits` (`recap_test.go:2765-2774`) renders each KPI frame at 80×24, 45×24 and 30×10 and requires it to fit the pane exactly with no ESC byte, and the shell is exact for all 20 fixtures (every golden ends with its footer at the last row and no row exceeds the width — `golden-recap-measured-45x24.golden:24`, `golden-buildoutput-80x24.golden:24`). The indentation ladder is one system: sections at column 0, rows at 2 (`render.RecapIndent`), sub-rows at 4 (`golden-recap-phase-80x24.golden:8` `    02-01  planned`), page evidence at 2 (`golden-buildoutput-80x24.golden:4-5`) with page metadata at 0. Separators are consistently the ` · ` clause join and the two-cell label gap. No arbitrary values exist; the medium has no CSS equivalents and none were introduced.

**W-3 (spacing instance) — the band's label separators disagree.** `counted  loc …` (marker + two spaces, then a bare label), `counted  git: …` (label + colon), `  build: …` (no marker, label + colon, one space): three column grammars in one section (`golden-recap-measured-build-80x24.golden:19-22`). The eye aligns these rows by their left edge, and the second token's shape changes row to row. **Fix:** one form for all three.

**W-9 (layout instance) — at 45×24 the section's tail has no layout path into the band.** Covered as B-1; as a spacing matter it is the one place where the vertical budget (23 body rows) is smaller than the content and no offset mechanic exists at that level. Everything at 80×24 fits; the 30×10 tier is asserted to fit but is only tested, not frozen — no 30-cell measured golden exists, so the narrowest tier's shape is unverified visually.

### Pillar 6: Experience Design (2/4)

**Contract met, and the hard part is.** State coverage is unusually complete and each state is *stated* rather than implied: loading (`updating…`, footer `live.go:226-228`, run row `recap.go:1766-1768`), empty (`buildPageNoRun`/`buildPageNoOutput`, `buildpage.go:30-37`), error (the three failure statements of 05-08, none of them the raw error text), disabled bindings (D-03: a key that would run nothing does not exist, asserted on three surfaces separately), staleness (one vocabulary, `stale`, at two causes — age and moved HEAD, `recap.go:1840-1845`), and the keep-last-good discipline with the age that belongs to the retained figure. Destructive confirmations are correctly absent (read-only v1). The zero-cost liveness discipline survives: all four measured rows are stored strings composed on the update goroutine (`live.go:107-123` single writer), the renderer reads no clock, and a tick that changes nothing writes nothing.

**B-1 (priority fix 1) — the measured rows are unreachable at 45×24.** `recapSelectable` admits only `recapRowPhase` and `recapRowBuild` at the root (`recap.go:503-522`), `recapScrollsViewport` returns true only at the plan and build levels (`recap.go:351-362`), and the recap's key branch returns before the log's `Top`/`Bottom`/`Head` arms (`model.go:1348-1350` vs `model.go:1383-1388`), so at the root the only movement is the cursor and the only rows it can land on are phases and configured-command rows. With no `.efx-next.yaml` there is no build row below the measured ones, so nothing can scroll them into view; the golden freezes the absence (`golden-recap-measured-45x24.golden`, no git row) and 05-05 verified it by driving the cursor to the last row and pressing page-down (`05-05-SUMMARY.md:220`). The phase's own verification report carries it open (`05-VERIFICATION.md:357-359`, restating WINDOWS.md entry #36). **Impact:** at the tier the product exists to serve, in the default project, a whole figure the phase added is invisible, and the footer's `j/k move` implies a reachability that does not exist. **Fix:** fall through to the viewport when `recapMove` cannot move (mirroring `recapScrollsViewport`'s rule at the reader levels), then freeze the corrected 45×24 frame.

**W-5 — the footer never names the reader level's way out.** The recap ladder is level-independent (`keys.go:242-260`), so the output page's footer (`golden-buildoutput-80x24.golden:24`) reads `j/k move  B run build  T run tests  tab log  ? help` — no `esc back`, no `enter open`, and with a project configured, the run keys are the most prominent thing advertised on a page where pressing them runs a command and leaves the page. `?` documents `enter open` / `esc back` (`keys.go:209-213`, `191-199`), but the footer — the surface a reader meets without asking — does not. **Fix:** append a level-aware rung (`esc back`) when the level is a reader level; the ladder's drop order is untouched since it only ever grows the widest rung.

**INFO — a run in flight cannot be stopped.** The single-flight guard ignores a second press and the runner is cancelled only on close (`measuredstate.go`, `TestMeasuredRunCancelledOnClose`). The in-flight state is shown on the row, so the reader is not deceived; the bound is the only way out. Not charged; worth a UAT note if commands run long.

---

## Verification Performed During This Audit

- Screenshot storage: `.planning/ui-reviews/.gitignore` verified present and covering `*.png *.webp *.jpg *.jpeg *.gif *.bmp *.tiff` before any capture was attempted; no binaries were produced.
- Dev-server detection: ports 3000, 5173 and 8080 all closed — the medium has no browser surface, so screenshots are inapplicable; the goldens are the visual record.
- All 20 `.golden` fixtures read and measured; zero ESC bytes in every one (byte-checked, not eyeballed).
- Colour emission: 0 hardcoded colour sites in non-test `internal/tui` and `internal/render`; 19 `render.Style` call sites in the phase's three emitting files, each mapping to a declared role.
- Registry audit: **skipped** — `components.json` absent (no shadcn) and no third-party registry is declared; the only supply chain is the Go module graph. No `## Registry Safety` section is required.
- Frame-fit contract read from the source of truth: `assertKPIFrameFits` (`recap_test.go:2765-2774`, three tiers) — no golden was regenerated for this review.

---

## Files Audited

**Phase record and contract**
- `.planning/phases/05-measured-kpis-hardening/05-CONTEXT.md`, `05-VERIFICATION.md`
- `05-01-PLAN.md` … `05-10-PLAN.md` (05-05 and 05-10 in full; frontmatter, truths and objectives of the rest)
- `05-01-SUMMARY.md` … `05-10-SUMMARY.md` (all ten)
- `.planning/phases/02-live-log-view/02-UI-REVIEW.md` (inherited design system and baseline)

**Frozen frames (primary visual evidence)**
- `internal/tui/testdata/*.golden` (all 20)

**Rendering surface**
- `internal/tui/recap.go`, `buildpage.go`, `live.go`, `view.go`, `keys.go`, `model.go` (key routing), `measuredstate.go`
- `internal/render/text.go` (palette, `AgeLabel`), `internal/render/recap_text.go` (glyphs, mirror)
- `internal/tui/recap_test.go` (golden assertions, `assertKPIFrameFits`, measured-line shape), `golden_test.go`

**Dependency read from the module cache (wrap mechanism)**
- `charm.land/bubbles/v2@v2.2.1/viewport/viewport.go`
