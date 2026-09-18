# Phase 4: Recap Dashboard & Derived KPIs - Context

**Gathered:** 2026-09-14
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 4 delivers the interactive **Recap view** — the second view of the TUI, sitting beside the Log view on the same bubbletea program — over the Phase-3 `internal/gsd` model. In scope: RECAP-02 (waves → phases → plans drill-down with Enter/Esc, wave/depends_on/autonomous from plan frontmatter and artifact existence), RECAP-03 (live `.planning/` refresh while the view is visible, debounced, zero polling), RECAP-05 (clear, intentional empty state outside a GSD project), KPI-01 (progress under one documented precedence rule, divergences surfaced as diagnostics) and KPI-03 (verification failures, human checkpoints, blocked UAT counted and auto-refreshed), plus the session-added plan-coverage line (plans with summaries / plans). Out of scope: measured KPIs — lines of code (KPI-02), git state (KPI-04), the on-demand build/test command (KPI-05), provenance/staleness of measured values (KPI-06) — all Phase 5; the attention queue and next-action recommendation (v2 ATTN-01/02); milestone-grouped layouts (v2 LINK-01); test/file coverage (deferred, see Deferred Ideas); any glamour rendering of artifact bodies (Out of Scope table); any write-back; `recap --follow` for the headless subcommand (the live view is the refresh story).

</domain>

<decisions>
## Implementation Decisions

### Already locked upstream (do not re-litigate)
- The model derives every published fact exactly once inside `internal/gsd`; presenters derive nothing (Phase 3 D-01). The dashboard renders `Phase.Complete`, `Plan.Status`, `Project.Current`, `Totals`, `Flags` — it never re-runs a rule.
- The text mirror stays at phase granularity; per-plan detail is exactly this phase's drill-down job (Phase 3 D-09).
- The D-13 roll-ups (human checkpoints, verification failures, blocked UAT) exist per phase and per project: KPI-03 is a render, not a new count.
- Declared vs derived are deliberately kept apart in the model (STATE's `RawProgress`, ROADMAP's `DeclaredPlans`/`DeclaredComplete`, the derived `PlanCount`/`SummaryCount`/`Complete`) — "a claim and a derivation can disagree" is the recap's point.
- Zero timer polling; event-driven refresh only. Read-only toward the repository and `.planning/` (no writes, no locks). No mouse capture. English UI labels; artifact content displayed as-is.
- Structured rendering for the recap (no glamour). Sanitize at the parse boundary; the view renders sanitized strings only.
- Log view remains the default view (CLI-01). Two-valued exit contract untouched; the recap JSON envelope is a published contract — growth is additive only.
- Phase 2 TUI conventions inherited: the frame's bands (guard, banner, body, footer), D-12 degraded banner, D-13 `r` as the universal "fix my view" escape hatch, D-14 quiet-by-default footer (state appears only when abnormal, always loud, cleared by state change — never a timer), tiers 45–80 / compact <45 / hard floor 24×4.

### Navigation model (drill-down)
- **D-01:** Full-screen levels replace each other: Recap root → Phase → Plan. Enter descends, Esc ascends; a breadcrumb in the frame's header band names the path. There is no split pane and no in-place tree; every level owns the whole body. — **Reversibility:** costly — the level model defines the cursor, per-level viewport state, every renderer and the test fixtures; moving to a tree or split later re-touches navigation end-to-end and re-teaches the interaction.
- **D-02:** Inside a phase, plans are grouped under wave headers that are **collapsible**: the header is a selectable row and Enter toggles it open/closed. The ROADMAP's own wave layout is reproduced; collapsed headers keep their wave number and plan count visible.
- **D-03:** The plan level is the **complete plan page**: status, wave, `depends_on`, `autonomous` (human checkpoint), then the plan's `must_haves` (truths, artifacts, key_links, prohibitions) and its summary (status, coverage entries, key files created/modified). This is the per-plan detail the text mirror deliberately withheld (Phase 3 D-09).
- **D-04:** **Wrap everywhere**: the recap's viewport uses soft wrap and there is no horizontal pan in the recap — no pan keys, no position counter. Text is never hidden behind a cut; rows are not graph-tied (the log's one-row-per-commit + pinned graph constraint does not apply here).

### View switching & empty state
- **D-05:** **Tab cycles views** (log → recap → log). One binding both ways, extensible if a third view ever arrives. — **Reversibility:** costly — the switch key becomes user muscle memory; changing it later re-teaches the interaction and touches the keymaps, the hint ladders and the help overlay together.
- **D-06:** Each view **keeps its full state** across switches: level, cursor, scroll position, collapsed/expanded waves. Switching is lossless and instant — the switching twin of `r` preserving the anchor (Phase 2 D-13). The recap view never resets to root on re-entry.
- **D-07:** Outside a GSD project the recap opens anyway, with the log's empty-state convention: a heading (`no .planning/ found`) plus a body line naming what the recap reads and how to get one (the GSD commands are named in the copy). RECAP-05's "clear, intentional" = convention, not silence.
- **D-08:** The switch hint lives in the footer's **per-view hint ladder** (`tab recap` in the log, `tab log` in the recap — each view owns its ladder) and in the `?` overlay.

### KPIs & progress precedence
- **D-09:** **The artifact-derived value is THE number.** STATE.md's declared counters never displace it; when declared and derived disagree, the divergence surfaces as an **inline dim annotation next to the contradicted figure** (`phases 3/5 (state: 4/5)`), shown only while they differ. This applies at the project level (progress) and per phase (ROADMAP-declared counts/status vs the derived counts). — **Reversibility:** costly — the precedence rule is the published meaning of the progress number (KPI-01's whole point); flipping it later re-teaches every reader and reshapes what "complete" means on screen.
- **D-10:** **The root level IS the sectioned report** — Position, Phases (navigable), Attention — the same grammar as `efx-next recap`'s text mirror, made interactive. One grammar across the two surfaces: whoever reads one can read the other. — **Reversibility:** costly — this is the dashboard's information architecture, and Phase 5's measured KPIs are planned to slot into this same grammar; changing its shape later re-touches every line's renderer and breaks the mirror-consistency story.
- **D-11:** KPI content is **everything the model derives, mirror-style**: progress (phases N/M, plans N/M), verification failures, human checkpoints, blocked UAT, the parse-problems line (rendered even at zero — the "none" line is a guarantee, not noise), plus a **plan-coverage line**: plans with summaries / plans (`coverage 100% (16/16 plans)`), per project and per phase (Phase 3 already publishes both halves). Cards from the reference image become lines — a TUI paints no backgrounds and has no card chrome.
- **D-12:** Any new derived value the dashboard shows (divergences, the coverage roll-up as a single figure) is computed **once inside `internal/gsd` and published on the model** — presenters derive nothing (Phase 3 D-01 inherits). Envelope growth stays additive; the existing per-phase and total count fields are reused, never recomputed.
- **D-13:** Lines of code (KPI-02) stays a **Phase 5** deliverable: Phase 4 renders **no measured value** but **reserves the slot** in the report grammar where measured KPIs will land (the section that Phase 5 fills, provenance included per KPI-06).

### Live refresh & staleness
- **D-14:** The `.planning/` watcher **lives only while the recap view is visible**: created on entry (with a fresh parse, ~ms, invisible) and torn down on exit. A deliberately **broad/coarse watch detection is acceptable** (user refinement) — exhaustiveness is not required, because `r` in the recap forces an immediate re-parse (and rebuilds the planning watcher when degraded), the same universal escape hatch as the log's (Phase 2 D-13). Watching the log alone pays nothing.
- **D-15:** **Torn write → keep last good**: the torn parse is discarded, the previous model stays on screen, and a subtle `stale` badge (dim) says the display is behind; the first clean parse clears it (RECAP-04's letter). Structural problems (malformed frontmatter, vocabulary drift) are **not** staleness — they ride the normal parse and render in Attention as state. — **Reversibility:** costly — the keep-last-good rule defines the live model contract (never blank, never publish a torn snapshot); switching to publish-the-torn later changes the staleness semantics, the badge set and their tests.
- **D-16:** Two freshness states in the footer's state zone, one literal at a time, precedence **updating > stale**: `updating…` in **bold red** while writes are evidently in flight (a debounced burst being absorbed or a parse running), and `stale` in **dim** while holding the last good model after a torn attempt. Both clear on a clean parse. (User explicitly asked for the red `updating…` — it is deliberately the loud register, bounded by the debounce.)
- **D-17:** A refresh **preserves position by identity**: level, selected entity and scroll are kept as long as the entity still exists; if it vanished (an agent renamed or removed the phase), the view ascends to the nearest existing parent and says so in the state zone. Phase 2 D-10's spirit: the anchor is identity, never an offset.

### Claude's Discretion
- Glyphs, labels and exact widths of the KPI lines; breadcrumb form and content; the exact position of `tab recap` in each ladder; the recap's `?` overlay groups.
- The `no .planning/ found` copy body (given the convention and the named GSD commands); the first-frame state before the first parse lands.
- The state-zone precedence list extended with `updating`/`stale` beside the existing literals (`copied`, `filter:`, `searching...`); how a vanished-entity ascent announces itself.
- Planning-watcher failure semantics: a watcher that cannot register (or a `.planning/` that becomes unreadable mid-session) must be **loud, never silent** — Phase 1 D-12 and the Phase 2 banner vocabulary are the precedent; the exact mapping (banner row vs state zone) is for design/planning.
- Debounce mechanics (Phase 1's 100 ms unexported constant is the precedent) and the torn retry policy; the shape of the broad watch set (which directories, what depth) — the user accepts a coarse detection.
- Key letters inside the recap (j/k/g/G and the established Esc/Enter given); whether the headless text mirror grows the coverage/blocked-UAT lines (additive only — the mirror is a published surface); the exact row content at root and phase levels; sort order within a wave (the canonical order from Phase 3's `sortPhases` is the baseline).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Project & requirements
- `.planning/PROJECT.md` — constraints (read-only, zero polling, narrow panes), Core Value, Key Decisions table.
- `.planning/REQUIREMENTS.md` — RECAP-02, RECAP-03, RECAP-05, KPI-01, KPI-03 (this phase); KPI-02/04/05/06 (Phase 5 — the reserved measured section); the Out of Scope table (no glamour-rendered recap bodies, no mouse capture, no timer polling).
- `.planning/ROADMAP.md` — Phase 4 goal + success criteria; cross-phase guardrails (viewport panning, zero timer polling, watch dirs not files, structured rendering); Phase 5's measured-KPI scope.

### Prior phase decisions (inherit, don't re-litigate)
- `.planning/phases/01-headless-foundation/01-CONTEXT.md` — D-05 colour profile rules, D-09 empty-state-as-success, D-12 watcher-death loudness.
- `.planning/phases/02-live-log-view/02-CONTEXT.md` — D-12/D-13 (degraded banner, `r` escape hatch), D-14 (quiet-by-default footer), D-10 (identity anchor); D-11 (pan model — the recap deliberately does NOT inherit it, D-04).
- `.planning/phases/02-live-log-view/02-UI-SPEC.md` — the UI-SPEC conventions (copywriting contract, footer zones, tier ladder, help overlay, state-zone literals) the recap's UI-SPEC extends.
- `.planning/phases/03-gsd-parser-headless/03-CONTEXT.md` — D-01 (derivation once), D-03 (STATE extract), D-09 (mirror stays phase-granularity), D-13 (Flags roll-ups), and the agreed text mockup in Specifics.

### The model & renderer (the literal data surface)
- `internal/gsd/model.go` — the Model the dashboard renders (Phase, Plan, Totals, Flags, State, Project's derived position).
- `internal/gsd/flags.go` — KPI-03's counts (HumanCheckpoints, VerificationFailures, BlockedUAT, UnknownValues).
- `internal/gsd/problems.go` — problem kinds and severities for the Attention section.
- `internal/render/recap_text.go` — the sectioned mirror grammar the dashboard inherits (headings, glyphs ✓/▸/○, line shapes).
- `internal/render/recap.go` — the recap JSON envelope (published contract; additive growth only).
- `internal/tui/model.go`, `internal/tui/view.go`, `internal/tui/keys.go`, `internal/tui/row.go`, `internal/tui/layout.go` — the log view the recap sits beside: mode ladder, frame bands, footer zones (`footerZones`), hint ladder, tier constants.
- `internal/follow/follow.go`, `internal/watch/watch.go`, `internal/watch/watchset.go` — the follower composition and watch-roots patterns the planning watcher's lifetime model parallels.

### Artifact formats & references
- `.claude/gsd-core/templates/roadmap.md` — wave groupings and the phase detail sections.
- `.claude/gsd-core/templates/planner-subagent-prompt.md` — PLAN frontmatter (`wave`, `depends_on`, `autonomous`, `must_haves`).
- `.claude/gsd-core/templates/state.md` — STATE frontmatter (the declared progress counters).
- `/Users/lmarques/Dev/efx-mux/src/components/gsd-pane.tsx` — the predecessor's GSD pane (navigation reference for the drill-down).
- `/Users/lmarques/Dev/efx-mux/.planning/` — older milestone-grouped vintage the live view must tolerate mid-write.
- `.claude/CLAUDE.md` — stack constraints (bubbletea v2, viewport, no mouse, no go-git).

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `internal/gsd.Parse(root) (Model, error)` — the entire data surface, one call; the worst measured case is 0.01 s, so a parse per debounced burst is free at TUI timescales.
- `internal/tui` frame machinery — `footerZones` (counter/state/hints zones with the drop ladder), tier constants (`tierFullWidth`, `minWidth`/`minHeight`), the help overlay, the spinner-backed status row, and the `follower` interface seam (a settable field so tests drive it without forking) — the recap's planning-source seam and its tests follow the same shape.
- `internal/render` — `Profile`/`SGR` constants, `Style`; `recap_text.go`'s glyph set (`✓ ▸ ○`) and section headings are the dashboard's inherited vocabulary.
- `internal/watch` + `internal/follow` — the two-root watcher construction, directory-watch discipline and diagnostics the planning watcher mirrors.
- Phase 2's test harness — golden frames, `/usr/bin/script` PTY tests, CLI-contract rounds, the recursive `.planning/` read-only digest — all extend to the recap view.

### Established Patterns
- Presenters derive nothing; derived state is computed once in `internal/gsd` and published (Phase 3 D-01). New dashboard-only derivations (divergence flags, coverage figure) land in the model, additively.
- Render is a pure function of the model (no clock reads in render); frames are golden-tested for byte stability.
- Footer state literals are quiet-by-default and cleared by state change, never by a timer.
- Sanitization stays at the parse boundary; the view forwards no raw artifact text.
- Zero polling; every wake-up is event-driven. Read-only is absolute.

### Integration Points
- `cmd/efx-next/main.go` `runTUI` — already discovers `gitDir`; the recap needs the project root (`filepath.Dir(gitDir)`) threaded into `tui.Run` beside the watch roots and follower options.
- `internal/tui/model.go` — the `mode` ladder gains the view dimension (log/recap) with per-view state; the planning source (watcher + parse command) composes beside the git `follower`, both posting messages into the same update loop.
- `internal/gsd` — divergence/coverage derivations land here (D-12), published on `Model`/`Totals`; the JSON envelope grows additively.
- `internal/render/recap_text.go` — if the mirror grows the coverage / blocked-UAT lines, it grows additively and keeps `recap --json`/`--color` byte contracts intact.

</code_context>

<specifics>
## Specific Ideas

- The root level's grammar is the Phase-3 mockup made interactive (Position / Phases / Attention; glyphs ✓ complete, ▸ current, ○ pending; per-phase counts right-aligned in a column).
- Plan-coverage rendering comes from the user's reference card (`Coverage 100% · 1,248 / 1,248 files`): in a text UI the card becomes a line — `coverage 100% (16/16 plans)` — the figure leading, the detail behind.
- The dashboard counts all three Attention figures (blocked UAT joins the mirror's gaps + checkpoints line); the mirror growing the same line is additive and allowed.
- User refinement, quoted: "Au pire on peut mettre une détection large et on peut rafraichir de suite avec un refresh 'r'" — broad detection + `r` is the accepted combination for the planning watch.
- User refinement, quoted: "Il pourrait avoir un message en rouge: 'updating ...' si il y a une action en cours d'écriture si cela est possible" — realized as D-16's red `updating…` (write-in-flight = burst absorbing or parse running).
- Divergence annotations are dim and appear only while sources actually disagree — the transient mid-phase window (artifacts ahead of STATE) is the normal case they exist for.

</specifics>

<deferred>
## Deferred Ideas

- **Test / file coverage KPI** (the "1,248 / 1,248 files" card): measured (needs an external tool or a `git ls-files` walk), and no phase in the current roadmap owns it. Candidate for Phase 5 beside KPI-05's on-demand command (which may compute coverage as a by-product), or v2. Do not implement in Phase 4.

</deferred>

---

*Phase: 4-Recap Dashboard & Derived KPIs*
*Context gathered: 2026-09-14*
