# Phase 2 — UI Review

**Audited:** 2026-09-14
**Baseline:** `02-UI-SPEC.md` (status: approved 2026-09-13, 0 BLOCKs / 2 corrected FLAGs) — audited against the contract, not abstract standards
**Screenshots:** not captured — no dev server (ports 3000 / 5173 / 8080 all closed) and the medium has no browser surface. Visual evidence used instead, per the audit brief: the eight committed golden frames in `internal/tui/testdata/`, the emitting code (`internal/tui/view.go`, `row.go`, `gutter.go`, `layout.go`, `live.go`, `keys.go`, `model.go`, `internal/render/text.go`), and the byte/cell measurements of each fixture.
**Medium:** terminal TUI (bubbletea v2 + lipgloss v2). "Styles" are SGR sequences, "spacing" is integer cells, "fonts" are weight + intensity roles. Every finding below is stated in those terms.

---

## Pillar Scores

| Pillar | Score | Key Finding |
|--------|-------|-------------|
| 1. Copywriting | 3/4 | Every declared literal is implemented verbatim as a named constant; but the two longest state strings are silently cut mid-word at the 24-cell floor and one banner literal (`! coverage reduced - r`) sits outside the contract. |
| 2. Visuals | 3/4 | One always-visible `>` marker in a pinned gutter plus build-time tier field sets give a clean hierarchy; the footer/overlay chrome renders undimmed (flat bottom row) and the below-floor guard's second row overflows panes ≤ 11 cells. |
| 3. Color | 3/4 | No hardcoded colours, no backgrounds anywhere, monochrome parity designed and tested; but the `+N new` counter misses its reserved accent, and two of the five declared secondary surfaces render in the dominant tier. |
| 4. Typography | 3/4 | Exactly the declared weight/dim set with the per-field budgets honoured (7-cell hash, 16-cell date max); the dim role is under-applied on two component-rendered surfaces and the `HEAD not loaded` notice renders in the dominant tier. |
| 5. Spacing | 3/4 | Every layout constant matches the spec formula exactly and all five log fixtures are exactly pane-sized; the guard frame's `current {W}x{H}` row exceeds its pane for W ≤ 11 and is explicitly excluded from the frame-totality test. |
| 6. Experience Design | 3/4 | Loading / empty / filtered-empty / degraded / reduced-coverage states are all covered with no-op semantics for in-flight actions and both manual UAT items closed; but a failed *initial* extraction renders "no commits yet" — false copy for a repository that has commits. |

**Overall: 18/24**

**0 BLOCKERs, 10 WARNINGs** (three of them are the priority fixes below; the other seven are tabulated at the end).

Score profile note: all six pillars land at 3 for one reason, and it is worth naming plainly rather than averaging it away — the *system* is contract-exact (palette origin, layout arithmetic, key tables, state strings), while the *application* of two chrome roles (dim, accent) and the treatment of the two extreme cases (the below-floor guard, the 28-and-57-cell state strings) are each short by a small, enumerable set of sites. No pillar reached 4, and none fell to 2. The uniform profile is a measurement of a uniformly near-contract phase, not a smoothed average: each score names concrete sites, and no pillar's finding set overlaps another's fix.

---

## Top 3 Priority Fixes

1. **`+N new` is not rendered in its reserved accent** — `internal/tui/live.go:131` returns `newCountLabel(m.newCount)` bare, while the UI-SPEC's Color section reserves bold yellow (`1;33`) for, in its own words, "exactly: the `>` selection marker, **the `+N new` counter**, the `filter:` marker, `copied <hash>`, and the `searching...`/`loading...` labels", and the Typography table lists "counter" under "Loud state … bold … yellow". **Impact:** this is the frozen reader's only "new commits arrived" signal, and it is the single element the accent reservation list names that the frame does not honour — the one loud state that renders as ordinary body text. **Fix:** `return m.stateStyle(newCountLabel(m.newCount))` (`stateStyle` already swallows the empty string, so D-14's quiet default stays byte-identical). No test pins the counter's colour today, so add the assertion in the same change: with `render.Profile{Enabled: true}` the state zone contains `render.SGRBoldYellow`, and with the profile disabled the fixture bytes are unchanged.
2. **The footer renders in the dominant tier, not the declared 30% dim chrome** — `internal/tui/view.go:167-173` composes the footer from `counterZone()` (a plain `fmt.Sprintf`, `view.go:219-230`) and the hint ladder from a help model whose styles are deliberately zeroed (`internal/tui/model.go:285`), so `[ ]0/0[ ]` and `j/k move  / search  y copy  ? help` emit no SGR at all. Both the Typography role table ("Chrome (footer, trailing status, …) | dim") and the Color 30% row ("dim `2` and dim white `2;37` | chrome: the footer, …") assign this row to the secondary tier, and three of its five declared siblings (author `2;37`, raccords `2`, trailing status `2`) *are* dim while it is not — so the 60/30 split is under-served exactly where the frame's bottom edge should recede. **Impact:** the most persistent chrome element competes with the body for attention, and the frame's reading order is carried by position alone. **Fix:** wrap the counter and each ladder entry in `render.Style(..., render.SGRDim, m.profile.Enabled)` at the frame level in `footerZones` — never via the help component's own `Styles`, which the zero-styles policy exists to keep out of the frame (T-02-19's escape-safety rationale). The overlay's key column is the other surface the tables name as dim, but there the spec contradicts itself ("help text" is listed as dominant in the Color 60% row), so raise that half to the resolver instead of coding it.
3. **The below-floor guard overflows its own pane** — `internal/tui/view.go:118-125` renders row 2 as `fmt.Sprintf("current %dx%d", m.width, m.height)` with no width clamp, and `internal/tui/testdata/guard-10x2.golden` proves it: 12 cells in a 10-cell pane (measured: the fixture's max row width is 12 at H=2, W=10), i.e. W ≤ 11 panes get a guard row that exceeds the frame. The UI-SPEC's Layout grid says "no overflow, no wrapping, no scrolling of the frame itself", and `TestFooterFits` (`internal/tui/golden_test.go:398-433`) asserts exactly that for the five log fixtures while explicitly excluding the guard fixtures — the one frame that can overflow is the one frame the totality test skips. **Impact:** the view whose entire job is to say `need 24x4` can itself wrap or be clipped, so the user's one instruction about how to fix the pane is the thing that breaks. **Fix:** pass the guard rows through the same totality clamp `footerZones` already uses (`if lipgloss.Width(row) > width { row = ansi.Cut(row, 0, width) }`, `view.go:301-303`), then extend `TestFooterFits`'s row-count/row-width assertions to the two guard fixtures instead of excluding them.

---

## Detailed Findings

### Pillar 1: Copywriting (3/4)

**Contract met.** Every string in the Copywriting Contract is implemented as a named constant and matches byte-for-byte — `view.go:31-60` declares `guardCopy`/`emptyHeading`/`emptyBody`/`loadingLabel`/`endOfHistory`/`headNotLoaded`/`searchingLabel`/`filterPrefix`/`copiedPrefix`/`zeroMatchHeading`/`zeroMatchHint`/`promptLabel`/`promptPlaceholder`/the four banner literals/`helpGrammarLine`, and `live.go:96-101` builds `+N new`. The file comment's claim ("No string in this file is invented at execution time") holds: a grep for generic labels (`Submit|Click Here|OK|Cancel|Save`) finds nothing, and the CLI refusals are verbatim too (`cmd/efx-next/main.go:78,87` ↔ UI-SPEC "Modes, CLI and terminal lifecycle"). The hint ladder is the declared one (`keys.go:117-124`: `{Down,Search,Copy,Help}` → `{Search,Copy,Help}` → `{Search,Help}` → `{Help}`), and `? help` is indeed never dropped.

**W-1 — the two longest state strings are wider than the narrowest supported body.** `no commits match this filter` is 28 cells and `make a commit and it will appear here without relaunching` is 57 (`model.go:712,716`), while at the 24-cell floor the body is 23 cells wide (`width 24 − gutter 1`, `gutter.go:65-74` with zero rows → `graphTextWidth` 0). They render cut mid-word — `no commits match this f`, `make a commit and it wi`. The cut itself is *correct*: the UI-SPEC forbids inline markers in lines ("lines are never decorated inline"), so no ellipsis belongs there, and the `N/M` counter plus the `>` edge marker are the designed affordance. The finding is narrower and real: no width-keyed variant exists for either string (the banner pair has one), no fixture covers the filtered empty state below 80 cells (`search-zero-matches.golden` is 80×24 — the phase's only empty-state fixture), and a *state* message that must be panned to be read has failed at its one job in a way a commit row's subject has not. **Fix:** declare a short form for both (or declare the pan as the intended answer) in the Copywriting Contract, and add a 24-cell filtered-empty fixture to pin it.

**W-2 — one banner literal is outside the contract.** `coverageShort = "! coverage reduced - r"` (`view.go:58`) has no row in the Copywriting Contract, which names only `! watcher coverage reduced - r to rebuild` (unlike the death banner, where both width-keyed forms are declared). It is also the only short banner form that drops its verb, so at 24 ≤ W < 41 the frame says what broke but not what `r` does, while its sibling at the same widths keeps `- r to retry`. **Fix:** name the pair in the contract (41 cells / 22 cells) and keep the verb where the width allows — `! coverage reduced - r to rebuild` is 32 cells and fits every pane ≥ 32.

### Pillar 2: Visuals (3/4)

**Contract met.** The frame has one unambiguous focal point and it is structural rather than cosmetic: the `>` marker is gutter column 1, bold accent (`gutter.go:44,98`), reached through a `cursorRow()` accessor so exactly one row carries it on every frame, including the movement paths that never re-sync the body (`model.go:787`). Because the gutter is `viewport.LeftGutterFunc`, the marker and the lane drawing survive the horizontal pan by construction, and raccord rows are pinned with them (`gutter.go:1-25`) — lane continuity is a real, verified property (`TestGutterRaccordPinning`), not an intention. Field hierarchy is role-based and readable: bold blue hash → bold green age → dominant subject → dim white author → yellow refs (`row.go:142-154`), and the compact tier is a *field set*, never a cut (`row.go:140`, LOG-07), so no row can render malformed. There are no icon-only controls to label.

**W-3 — the bottom row carries no intensity contrast.** Covered as Priority Fix 2; as a *visual* matter it means the frame reads top-weighted and the footer has the same weight as body content. `TestGoldenColourOverlay` (`golden_test.go:436-448`) cannot catch this class of defect: it asserts only that colour-enabled output carries SGR bytes and that stripping them returns the monochrome fixture — both true whether or not a given element is styled.

**W-4 — the guard frame breaks the frame's no-overflow rule.** Covered as Priority Fix 3; visually it is the one place the UI can wrap.

**INFO — the accent colour is not unique within a full-tier row.** Refs render `1;33` (`row.go:153`) and the accent is also `1;33` (`gutter.go:98`, `live.go:141`). The Color table sanctions both (refs under "Inherited lg1 field palette … content fields only", the accent under its own row), and the monochrome discipline is unaffected because every loud state also carries a token. Worth recording as a spec tension the resolver may want to revisit; it is not a code defect.

### Pillar 3: Color (3/4)

**Contract met.** A grep for `Background(`, `Color(`, `rgb(`, `#rrggbb` across `internal/tui` and `internal/render/text.go` returns nothing: every emission goes through the seven constants at `text.go:21-33`, which are the palette origin the spec names. No background is painted in any state, error red (`1;31`) appears at exactly one site (the death banner, `view.go:135`) and reduced coverage is dim as specified (`view.go:133`), and colour is a pure overlay: `render.Style` returns its input untouched when disabled (`text.go:80-85`), the monochrome fixtures carry no ESC byte, and the same `profile.Enabled` gate that `render.ProfileFrom` resolves (including `NO_COLOR`) is the only switch. Accent usage was counted site by site: `>` marker (`gutter.go:98`), `filter:` marker (`live.go:127`), `copied <hash>` (`live.go:123`), `searching...` (`live.go:125`), `loading...` (`model.go:797`) — five of the six reserved elements, with no accent used anywhere the list does not name.

**W-5 — the reserved accent is missing from the `+N new` counter.** Covered as Priority Fix 1 (`live.go:131`).

**W-6 — the secondary tier is under-applied on two of its five declared surfaces.** The footer (`view.go:167-173` + `model.go:285`) and the help overlay's key column render in the dominant tier. The overlay half is a genuine spec contradiction ("help text" is listed as dominant in the Color 60% row while "the help overlay's key column" is listed as secondary); the footer half is unambiguous and is the same fix as Priority Fix 2. Net effect on the declared 60/30/10 split: the dominant tier is larger than 60% and the secondary tier smaller than 30% — a quiet rather than a loud failure, which is why it is a WARNING and not more.

**W-7 — the `HEAD not loaded` notice renders in the dominant tier.** `m.state` is returned raw by `footerState()`'s fourth case (`live.go:128-129`), so `HEAD not loaded - r refreshes` (`model.go:1152`) emits no SGR while every other footer literal is either dim or accent. The spec's accent list does not include it, so the correct role is the dim chrome one. **Fix:** add a `chromeStyle` sibling to `stateStyle` and route `m.state` through it; `minStateCells`/`truncateCells` already bound the zone.

### Pillar 4: Typography (3/4)

**Contract met.** The declared style set is exactly what is used and nothing else: two weights (bold, normal) plus one intensity (dim), visible as `1;34` hash, `1;32` date, `1;33` refs/accent, `2;37` author, `2` chrome, `1;31` error, and plain for the dominant tier. Per-field budgets are honoured: the short hash is the `--abbrev=7` form the spec pins, the date's true maximum `(59 seconds ago)` is exactly the declared 16 cells and the absolute `(YYYY-MM-DD)` form is 12 (`render/text.go:97-122`), and the ladder's ≥30-day switch is implemented once, in `render`, so the TUI and the one-shot presenter cannot diverge. Chrome glyphs are ASCII-only as declared — the ellipsis is `...` (`view.go:78`), never U+2026, and the guard writes `x`, never U+00D7 (`view.go:117-122`). The counter is right-aligned to `M`'s digit count (`view.go:228-229`) so the field's width is a function of `M` alone and the hint ladder beside it cannot shift mid-pan — a small exceeds-contract detail.

**W-3 (typography instance) — the dim role is unapplied on the footer and the overlay key column.** As Priority Fix 2; both the Typography "Chrome" row and the Color 30% row name the footer as dim.

**W-8 — the `HEAD not loaded` notice has no declared role and renders dominant.** As W-7.

### Pillar 5: Spacing (3/4)

**Contract met.** Every geometry constant matches the spec character-for-character and lives in one named place: floor `minWidth 24`/`minHeight 4` (`view.go:18-21`), tier boundary `tierFullWidth 45` (`view.go:27`), overlay split `helpTwoColumnWidth 60` + 2-cell column gap (`view.go:65-68`), zone gap 2 cells (`view.go:76`), pan step 4 (`gutter.go:34`), body floor 4 (`gutter.go:39`), and the gutter cap `1 + min(maxGutterTextWidth, W − 1 − 4)` (`gutter.go:65-74`) is the spec formula verbatim. The layout grid is the declared one — banner 1 conditional, body `H − 1 − (banner ? 1 : 0)` (`layout.go:32-41`), footer exactly 1 last, trailing status row inside the body content and never reserved (`model.go:689-747`) — and it is *measured*, not asserted: all five log fixtures are exactly their pane's height and width, with the footer last and the counter present (`golden_test.go:398-433`). The `<`/`>` blank-cell substitution (`view.go:219-230`) is visible in the fixtures as the promised no-jitter field (`[ ]0/0[ ]` against `[ ] 0/69[>]`). No arbitrary spacing value exists anywhere: a grep for `[Npx]`/`[Nrem]` returns nothing, which is expected in this medium and is nonetheless worth stating for the medium-adapted template.

**W-4 (spacing instance) — the guard frame is the one row in the phase not derived from the pane width.** `guard-10x2.golden` measures 12 cells against a 10-cell pane; priority fix 3. Everything at W ≥ 24 is clamped by construction: the footer by `footerZones`' totality `ansi.Cut` (`view.go:301-303`), body lines by the viewport's cut, and the banner literals by their width-keyed thresholds (35/22 and 41/22 cells, matching the spec).

### Pillar 6: Experience Design (3/4)

**Contract met, and the hard part is.** Coverage is genuinely complete for the states the spec enumerates: loading (`loading...` + ASCII spinner from the very first frame, because `newModel` starts with `loading: true`; the row scrolls with the content as declared), empty (its own heading and dim body line), filtered-empty (its own heading *and* `Esc clears the filter`, with the `filter:` marker kept so the view never looks unfiltered), degraded and reduced-coverage (two banner kinds, width-keyed, cleared only on evidence of success — an arrival, or an empty re-captured diagnostics list), and error containment (the failure value never enters the frame; it reaches stderr after the terminal is restored, `model.go:347-361`). Disabled/no-op semantics are explicit rather than incidental: a second `Enter` while a traversal is in flight, `y` with no selected commit, `Esc` on an unfiltered view, a second load while one is in flight (`model.go:987-1073`, `copyHash`, `maybeLoad`). Destructive confirmations are correctly absent (read-only tool) and the spec says so. The zero-polling promise — the product's core value — is structurally respected: two wake-ups, the spinner's chain armed only while work is in flight and never re-armed once it lands, and the 60 s label ticker that mutates nothing and returns `false` when no visible label changed (`live.go:49-64`; both pinned by `TestSpinner` and `TestLabelTick`). Both manual-only verifications are closed with evidence in `02-UAT.md` (real 40-char OSC 52 paste; real-pane readability at ~80/~45/~30/24×4).

**W-9 — a failed initial extraction renders the empty state's copy.** `followErrMsg` sets `degraded = true` and `loading = false` (`model.go:410-423`); `syncBody`'s switch then falls through `len(m.rows.rows) == 0 && m.loading` (`model.go:706`) to the generic `len(m.rows.rows) == 0` case (`model.go:713-716`) and renders `no commits yet` + `make a commit and it will appear here without relaunching` — while the banner above it says `! live updates stopped - r to retry`. For a repository that has commits and whose extraction failed, the body asserts something false, and the frame's two halves contradict each other. No test covers it: every degraded fixture in `live_test.go` (`degradedModel` and its consumers) starts from a *populated* model. **Fix:** add a branch ahead of the generic empty case for "no rows and not healthy" that renders the banner's truth in the body instead of the empty-state copy, and add the missing golden.

**W-10 (spec tension, plan-sanctioned) — the death banner's trigger is broader than its copy.** `02-05-PLAN.md:235` deliberately defines `degraded` as "watcher death, **or any error returned by `Run`/`ForceRefresh`**", so a single failed forced re-extract flips the frame to `! live updates stopped`, a statement about the watcher that need not be true; it self-heals on the next arrival, but an idle repository keeps a stale claim on screen until `r`. The decision is locked at plan level, so this is a copy/telemetry question for the resolver (a distinct literal for "refresh failed" would price differently from watcher death), not a code bug. Recorded so it is not lost.

**INFO — accepted asymmetries.** While the reader is frozen mid-history, a load's `loading...` row sits at the content's bottom edge off-screen, so the footer reports an in-flight *filter* traversal but not an in-flight *load*; the spec explicitly accepts this ("accepted, and the cursor's commit is preserved"). `y`'s confirmation asserts emission, not delivery; the spec documents that and the real-pane paste is verified.

---

## All Findings at a Glance

W-3, W-4 and W-5 are the three priority fixes above; the remaining seven are available for a later pass. Severity is WARNING throughout — nothing here breaks a user task, and no pillar scored 1.

| # | Status | Finding | Evidence |
|---|--------|---------|----------|
| W-5 | **Priority fix 1** | `+N new` lacks its reserved accent | `live.go:131`; UI-SPEC Color "reserved for exactly" list |
| W-3 | **Priority fix 2** | Footer (+ overlay key column) render dominant, not dim | `view.go:167-173`, `model.go:285`; UI-SPEC Typography "Chrome" row, Color 30% row |
| W-4 | **Priority fix 3** | Guard row 2 overflows panes ≤ 11 cells; guard fixtures excluded from the totality test | `view.go:118-125`, `guard-10x2.golden` (12 cells / 10-cell pane), `golden_test.go:398-433` |
| W-1 | open | `no commits match this filter` (28) and `make a commit…` (57) exceed the 23-cell body at the floor, with no width-keyed variant and no fixture below 80 cells | `model.go:712,716`; `search-zero-matches.golden` is 80×24 |
| W-2 | open | `! coverage reduced - r` is outside the Copywriting Contract and drops the verb its sibling keeps | `view.go:58` vs UI-SPEC Copywriting Contract |
| W-7 | open | `HEAD not loaded - r refreshes` renders in the dominant tier rather than dim chrome | `live.go:128-129`, `model.go:1152` |
| W-8 | open | That notice has no declared typography role at all | as W-7 |
| W-9 | open | Degraded-with-no-window renders `no commits yet` + `make a commit…` (false for a repo with commits) | `model.go:410-423` + `model.go:704-716`; no covering fixture |
| W-10 | open (spec) | The death banner's trigger (any `Run`/`ForceRefresh` error) is broader than its copy (watcher death); plan-locked | `02-05-PLAN.md:235`, `live.go:152-158` |
| INFO | — | Refs and the accent share `1;33`, so the accent is not visually unique inside a full-tier row | `row.go:153`, `gutter.go:98` |
| INFO | — | `TestFollowWatcherDeathIsLoud` (Phase 1, `test/`) failed once in this audit's full `go test ./...` run (`no output line within 3s`) and passed `-count=3` in isolation — a load-sensitive 3 s deadline, already recorded as a flake; it weakens the liveness verification signal, not the UI | `deferred-items.md:8-25`; reproduced 2026-09-14 |
| INFO | — | Body rows carry no inline overflow marker by design; the `N/M` counter and the `<`/`>` cells are the only edge signals (matches the spec's "never decorated inline" rule) | `view.go:219-230` |

---

## Verification Performed During This Audit

- `go test ./... -count=1` — all six `internal/*` packages green (tui 0.537 s, follow 14.192 s, git 5.856 s, log 0.647 s, render 0.787 s, watch 2.936 s); `test/` failed once on `TestFollowWatcherDeathIsLoud` (3.18 s, `no output line within 3s`) and passed `-run TestFollowWatcherDeathIsLoud -count=3` in isolation (2.416 s).
- Eight golden fixtures measured row-count and max row width: `live-log-80x24` 24/80, `live-log-24x4` 4/24, `full-45x24` 24/45, `compact-44x20` 20/44, `compact-30x10` 10/30, `search-zero-matches` 24/80, `guard-20x3` 2/12, `guard-10x2` 2/12 — the last being the one row/pane mismatch in the phase.
- Colour emission audited: 13 `render.SGR*` call sites in non-test TUI code, all mapping to a declared role; zero `Background(`/`Color(`/hex/rgb sites.
- Component library read from the local module cache, not from recall: `charm.land/bubbles/v2@v2.2.1/spinner` (`New()` leaves `Style` at its zero value, and lipgloss v2's `Style.Render` returns early when `s.props == 0`, so the ASCII frames emit no SGR — the "undeclared third-party colour" hypothesis is false and is recorded here to close it), `spinner.Line` = `|/-\` at `time.Second/10`.
- Registry audit: **skipped** — `components.json` absent (no shadcn) and the UI-SPEC's Registry Safety table declares no third-party registries; the only supply chain is the Go module graph. No `## Registry Safety` section is required.
- Screenshot storage: `.planning/ui-reviews/.gitignore` created before any capture attempt (`*.png *.webp *.jpg *.jpeg *.gif *.bmp *.tiff`); no binaries were produced.

---

## Files Audited

**Contract and phase record**
- `.planning/phases/02-live-log-view/02-UI-SPEC.md`
- `.planning/phases/02-live-log-view/02-CONTEXT.md`
- `.planning/phases/02-live-log-view/02-01-SUMMARY.md` … `02-06-SUMMARY.md`, `02-01-PLAN.md` … `02-06-PLAN.md`
- `.planning/phases/02-live-log-view/02-VALIDATION.md`, `02-UAT.md`, `deferred-items.md`

**Rendering surface (the visual medium)**
- `internal/tui/view.go`, `row.go`, `gutter.go`, `layout.go`, `live.go`, `keys.go`, `model.go`, `filter.go`
- `internal/render/text.go`
- `cmd/efx-next/main.go` (refusal copy)

**Fixtures and tests**
- `internal/tui/testdata/*.golden` (all eight)
- `internal/tui/golden_test.go`, `model_test.go`, `live_test.go`, `view_test.go`, `gutter_test.go`, `row_test.go`, `layout_test.go`
- `test/follow_integration_test.go` (flake reproduction only)

**Dependencies read from the module cache**
- `charm.land/bubbles/v2@v2.2.1/spinner/spinner.go`
- `charm.land/lipgloss/v2@v2.0.5/style.go`
