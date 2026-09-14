# Phase 4: Recap Dashboard & Derived KPIs - Research

**Researched:** 2026-09-14
**Domain:** Go TUI — a second view (`recap`) inside the existing bubbletea v2 model, over the Phase-3 `internal/gsd` model
**Confidence:** HIGH for library semantics and code surface (first-party pinned-source reads + verbatim code quotes); MEDIUM for the architecture recommendations (design judgment, one open viewport-wrap decision)

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Already locked upstream (do not re-litigate)
- The model derives every published fact exactly once inside `internal/gsd`; presenters derive nothing (Phase 3 D-01). The dashboard renders `Phase.Complete`, `Plan.Status`, `Project.Current`, `Totals`, `Flags` — it never re-runs a rule.
- The text mirror stays at phase granularity; per-plan detail is exactly this phase's drill-down job (Phase 3 D-09).
- The D-13 roll-ups (human checkpoints, verification failures, blocked UAT) exist per phase and per project: KPI-03 is a render, not a new count.
- Declared vs derived are deliberately kept apart in the model (STATE's `RawProgress`, ROADMAP's `DeclaredPlans`/`DeclaredComplete`, the derived `PlanCount`/`SummaryCount`/`Complete`) — "a claim and a derivation can disagree" is the recap's point.
- Zero timer polling; event-driven refresh only. Read-only toward the repository and `.planning/` (no writes, no locks). No mouse capture. English UI labels; artifact content displayed as-is.
- Structured rendering for the recap (no glamour). Sanitize at the parse boundary; the view renders sanitized strings only.
- Log view remains the default view (CLI-01). Two-valued exit contract untouched; the recap JSON envelope is a published contract — growth is additive only.
- Phase 2 TUI conventions inherited: the frame's bands (guard, banner, body, footer), D-12 degraded banner, D-13 `r` as the universal "fix my view" escape hatch, D-14 quiet-by-default footer (state appears only when abnormal, always loud, cleared by state change — never a timer), tiers 45–80 / compact <45 / hard floor 24×4.

#### Navigation model (drill-down)
- **D-01:** Full-screen levels replace each other: Recap root → Phase → Plan. Enter descends, Esc ascends; a breadcrumb in the frame's header band names the path. There is no split pane and no in-place tree; every level owns the whole body. — **Reversibility:** costly — the level model defines the cursor, per-level viewport state, every renderer and the test fixtures; moving to a tree or split later re-touches navigation end-to-end and re-teaches the interaction.
- **D-02:** Inside a phase, plans are grouped under wave headers that are **collapsible**: the header is a selectable row and Enter toggles it open/closed. The ROADMAP's own wave layout is reproduced; collapsed headers keep their wave number and plan count visible.
- **D-03:** The plan level is the **complete plan page**: status, wave, `depends_on`, `autonomous` (human checkpoint), then the plan's `must_haves` (truths, artifacts, key_links, prohibitions) and its summary (status, coverage entries, key files created/modified). This is the per-plan detail the text mirror deliberately withheld (Phase 3 D-09).
- **D-04:** **Wrap everywhere**: the recap's viewport uses soft wrap and there is no horizontal pan in the recap — no pan keys, no position counter. Text is never hidden behind a cut; rows are not graph-tied (the log's one-row-per-commit + pinned graph constraint does not apply here).

#### View switching & empty state
- **D-05:** **Tab cycles views** (log → recap → log). One binding both ways, extensible if a third view ever arrives. — **Reversibility:** costly — the switch key becomes user muscle memory; changing it later re-teaches the interaction and touches the keymaps, the hint ladders and the help overlay together.
- **D-06:** Each view **keeps its full state** across switches: level, cursor, scroll position, collapsed/expanded waves. Switching is lossless and instant — the switching twin of `r` preserving the anchor (Phase 2 D-13). The recap view never resets to root on re-entry.
- **D-07:** Outside a GSD project the recap opens anyway, with the log's empty-state convention: a heading (`no .planning/ found`) plus a body line naming what the recap reads and how to get one (the GSD commands are named in the copy). RECAP-05's "clear, intentional" = convention, not silence.
- **D-08:** The switch hint lives in the footer's **per-view hint ladder** (`tab recap` in the log, `tab log` in the recap — each view owns its ladder) and in the `?` overlay.

#### KPIs & progress precedence
- **D-09:** **The artifact-derived value is THE number.** STATE.md's declared counters never displace it; when declared and derived disagree, the divergence surfaces as an **inline dim annotation next to the contradicted figure** (`phases 3/5 (state: 4/5)`), shown only while they differ. This applies at the project level (progress) and per phase (ROADMAP-declared counts/status vs the derived counts). — **Reversibility:** costly — the precedence rule is the published meaning of the progress number (KPI-01's whole point); flipping it later re-teaches every reader and reshapes what "complete" means on screen.
- **D-10:** **The root level IS the sectioned report** — Position, Phases (navigable), Attention — the same grammar as `efx-next recap`'s text mirror, made interactive. One grammar across the two surfaces: whoever reads one can read the other. — **Reversibility:** costly — this is the dashboard's information architecture, and Phase 5's measured KPIs are planned to slot into this same grammar; changing its shape later re-touches every line's renderer and breaks the mirror-consistency story.
- **D-11:** KPI content is **everything the model derives, mirror-style**: progress (phases N/M, plans N/M), verification failures, human checkpoints, blocked UAT, the parse-problems line (rendered even at zero — the "none" line is a guarantee, not noise), plus a **plan-coverage line**: plans with summaries / plans (`coverage 100% (16/16 plans)`), per project and per phase (Phase 3 already publishes both halves). Cards from the reference image become lines — a TUI paints no backgrounds and has no card chrome.
- **D-12:** Any new derived value the dashboard shows (divergences, the coverage roll-up as a single figure) is computed **once inside `internal/gsd` and published on the model** — presenters derive nothing (Phase 3 D-01 inherits). Envelope growth stays additive; the existing per-phase and total count fields are reused, never recomputed.
- **D-13:** Lines of code (KPI-02) stays a **Phase 5** deliverable: Phase 4 renders **no measured value** but **reserves the slot** in the report grammar where measured KPIs will land (the section that Phase 5 fills, provenance included per KPI-06).

#### Live refresh & staleness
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

### Deferred Ideas (OUT OF SCOPE)
- **Test / file coverage KPI** (the "1,248 / 1,248 files" card): measured (needs an external tool or a `git ls-files` walk), and no phase in the current roadmap owns it. Candidate for Phase 5 beside KPI-05's on-demand command (which may compute coverage as a by-product), or v2. Do not implement in Phase 4.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| RECAP-02 | User can drill down waves → phases → plans (Enter/Esc), with wave, dependencies and status derived from plan frontmatter (`wave`, `depends_on`, `autonomous`) and artifact existence | `Plan.Wave *int`, `Plan.Autonomous *bool`, `Plan.DependsOn []string`, `Plan.Status`, `Plan.MustHaves`, `Plan.Summary` are all published by Phase 3 (`internal/gsd/model.go:192-220`). Grouping plans under wave headers is a layout step (like the log's `row.go` row building); Enter/Esc is a per-view level field on the TUI model. See Architecture Patterns 2 and 3, and the diagram. |
| RECAP-03 | Recap refreshes automatically when `.planning/` files change (debounced), e.g. while Claude Code is executing a phase | D-14's lifetime rule; fsnotify kqueue semantics verified from the pinned backend source (`backend_kqueue.go`): a directory watch must be Added per directory (no native recursion), new direct children do produce Create events, one fd per entry. Planning-source seam mirrors the existing `follower` interface. See Pattern 4 and Pitfall 3. |
| RECAP-05 | Recap degrades gracefully outside GSD projects (no `.planning/` → clear empty state) | `gsd.Parse` on a tree with no `.planning/` yields `Project.HasPlanning=false` with no error (absence is state, `internal/gsd/model.go:24`). The TUI empty-state convention is the log's: heading + body (`internal/tui/view.go:33-34`). See Pattern 6. |
| KPI-01 | Dashboard shows project progress (phases/plans) derived from artifacts with one documented precedence rule; divergences between sources surface as diagnostics | Derived: `Totals.Phases`, `Totals.Plans`, `Totals.Summaries`, `Phase.Complete`, `Phase.PlanCount`/`SummaryCount` (`internal/gsd/model.go:359-374`, `gsd.go:379-389`). Declared: `State.Progress` (`RawProgress`, model.go:333-341), `Phase.Status`/`DeclaredPlans`/`DeclaredComplete` (model.go:72-78). **Gap to close:** `Totals` has no complete-phase count today, and no divergence/coverage figure is published — both are new additive `internal/gsd` fields per D-12. See Pitfall 5 and the Code Examples. |
| KPI-03 | Dashboard counts verification failures, human checkpoints (`autonomous: false`), and blocked UAT items from artifacts, auto-refreshed | Already computed and stored per phase and project-wide: `Flags{HumanCheckpoints, VerificationFailures, BlockedUAT, UnknownValues}` (`internal/gsd/flags.go`), summed into `Totals.Flags` by `projectFlags`. KPI-03 is a **render** of stored numbers (CONTEXT "Already locked upstream"), refreshed by the same planning source as everything else. |
</phase_requirements>

## Summary

Phase 4 is a **pure composition phase**: every datum it shows already exists on the Phase-3 model, and every frame it paints must reuse the Phase-2 frame machinery. The work is (a) a new view dimension on the existing bubbletea model with full per-view state, (b) a planning source (fsnotify on `.planning/` + debounced re-parse) that lives only while the recap is visible, (c) a handful of genuinely new derived values (complete-phase count, coverage figure, divergence flags) that must be computed inside `internal/gsd` and published additively, and (d) two viewport disciplines the recap cannot inherit from the log: soft wrap instead of pan, and torn-read keep-last-good instead of publish-the-window.

Three findings from source reading shape the plan:

1. **bubbles' `SoftWrap` is a hard cell-boundary cut, not word wrap** (`viewport.go:406-445` — `ansi.Cut(line, idx, maxWidth+idx)`), and it turns every horizontal-offset API into a documented no-op (`SetXOffset`, `ScrollLeft`, `ScrollRight` — `viewport.go:552-566`). D-04's "no pan" is therefore structural, not just a keybinding decision. Word-boundary wrapping, if wanted, is an `ansi.Wordwrap` pre-pass feeding `SetContentLines`. Also: `YOffset` is in *wrapped-line* units, so cursor-following needs a row→wrapped-height map using the same `ceil(StringWidth/maxWidth)` formula the viewport uses (`viewport.go:273-300`).

2. **D-09's phase-level divergence cannot read a separate "derived status"** — `mergeInventory(scan.Phases, rm.Phases)` runs the ROADMAP last, and `fillDisplay` overwrites `Status` from the later source (`roadmap.go:514-532`; recorded in STATE.md: "The ROADMAP checkbox status outranks the artifact-derived phase status in mergeInventory"). The divergence inputs that *are* separately published: `DeclaredPlans`/`DeclaredComplete` vs `PlanCount`/`SummaryCount`, and (project level) `State.Progress` vs `Totals`. `Totals` also lacks a complete-phase count, so "phases N/M" needs one new field. Both new values land in `internal/gsd` per D-12.

3. **The live-tree test is currently RED — caused by this phase's own directory.** `test/live_tree_test.go:170` asserts 3 phase directories and `:184` asserts 2 phases without a directory; `.planning/phases/04-recap-dashboard-derived-kpis/` now exists, so the real values are 4 and 1 (verified: `go test ./...` fails only there). Repairing those two literals is a Wave 0 task, and they must be re-measured at execution time because Phase 4's own plans/summaries land in that directory as it executes.

**Primary recommendation:** Implement the recap as a `view` dimension on the existing `internal/tui` model — one `bubbles/viewport` (SoftWrap=true) per view, a `follower`-shaped planning-source interface with a settable constructor field for tests, new derived fields (`Totals.CompletePhases`, a coverage figure, per-phase/per-project divergence flags) added to `internal/gsd` and rendered — never computed — by the view; wrap the whole phase around a Wave-0 repair of the live-tree literals plus new golden fixtures for the four recap levels.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Drill-down levels (root/phase/plan), Enter/Esc, breadcrumb | TUI (`internal/tui`) | — | Interaction state, like the log's cursor/mode ladder; D-01's per-level state is TUI-owned |
| Wave grouping + collapse state | TUI (`internal/tui`) | Domain (`internal/gsd`) | Grouping is a layout step over published `Plan.Wave` (same class as `row.go`'s row building); no count is derived here |
| Plan page content (must_haves, summary, coverage entries) | TUI render | Domain | Fields already published (`Plan.MustHaves`, `Plan.Summary`); the view formats, never derives |
| KPI figures: complete-phase count, coverage figure, divergence flags | Domain (`internal/gsd`) | — | D-12: computed once and published on `Model`/`Totals`; presenters derive nothing (Phase 3 D-01) |
| KPI-03 counts (verification failures, checkpoints, blocked UAT) | Domain (`internal/gsd`) — already built | TUI render | `Flags` + `Totals.Flags` exist; the dashboard renders stored numbers |
| `.planning/` watch + debounced re-parse, visible-only lifetime | TUI lifetime + adapter | `fsnotify` via a planning watcher | D-14: lifecycle owned by the view; directory-watch mechanics mirror `internal/watch`'s discipline |
| Torn keep-last-good, `stale` / `updating…` state zone | TUI (`internal/tui`) | Domain signal | `gsd.Parse` publishes `Project.Torn` (gsd.go:71) and never errors on a torn tree; the *policy* is a view state machine |
| Empty state outside a GSD project (RECAP-05) | TUI | Domain | `Project.HasPlanning` is the signal; the copy follows the log's empty-state convention |
| View switching + per-view state preservation | TUI (`internal/tui`) | — | One bubbletea model; the view field and per-view sub-state live on it (D-05/D-06) |
| JSON envelope growth (new derived fields) | Render (`internal/render/recap.go`) | Domain | Published contract, additive only; the domain owns the values |

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `charm.land/bubbletea/v2` | v2.0.9 (resolved, `go list -m`) | TUI runtime — one program, one model, both views | Already in `go.mod`; the recap is a second view in the same program, never a second program |
| `charm.land/bubbles/v2` | v2.2.1 (resolved) | `viewport` (wrap-only recap body), `key`, `help`, `spinner`, `textinput` | The viewport is the only ANSI-aware scroller; `SoftWrap` + `LeftGutterFunc` cover D-04 without a custom scroller |
| `charm.land/lipgloss/v2` | **v2.0.5** (resolved; cache holds only this one) | Layout, styling | The pin is deliberate: CLAUDE.md names v2.0.6 but the local module cache only carries the `.mod` for v2.0.6 (offline builds fail on it) — **do not bump** |
| `github.com/charmbracelet/x/ansi` | v0.11.7 (resolved) | `StringWidth`, `Cut`, and the wrap helpers (`Wordwrap` wrap.go:128, `Hardwrap` :21) | ANSI-aware measurement; the only correct width source for styled strings |
| `github.com/fsnotify/fsnotify` | v1.10.1 (resolved) | `.planning/` change events | Already a dependency (the git watcher); kqueue backend verified read-only below |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `golang.org/x/term` | v0.31.0 (resolved) | TTY probe | Untouched by this phase (single call site in `internal/render/color.go`) |
| `go.yaml.in/yaml/v3` | v3.0.4 (resolved) | n/a for Phase 4 | Parsing stays in `internal/gsd`; the TUI never decodes YAML |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `viewport.SoftWrap=true` with hard cell cuts | Pre-wrap rows with `ansi.Wordwrap`, feed `SetContentLines`, SoftWrap stays on | Word boundaries look better in a 45-cell pane; the row-height map must then be computed from the *pre-wrapped* lines. Keep as the escape hatch (see Open Question 2) |
| New small planning watcher | Extend `internal/watch` with a planning mode | `internal/watch`'s `Roots{GitDir, CommonDir}` and refs/logs namespace guards are git-shaped; reusing it would carry git invariants into a non-git tree. Mirror its *discipline*, not its types |
| `bubbles/list` for the recap rows | — | Heavier abstraction with its own filtering model; the recap needs a level cursor + wave collapsing, not fuzzy filter. Build rows like `row.go` does for the log |

**Installation:**
```bash
# None — Phase 4 adds no external dependency. Every package needed is already
# a direct or transitive dependency in go.mod (verified: `go list -m` above).
```

**Version verification:** `go list -m` run 2026-09-14 against the local module cache returned: bubbletea v2.0.9, bubbles v2.2.1, lipgloss v2.0.5, x/ansi v0.11.7, fsnotify v1.10.1, x/term v0.31.0. `GOPROXY=off go build ./...` succeeds (offline build proven again this session).

## Package Legitimacy Audit

**Phase 4 installs no external package.** `go.mod` is unchanged by this phase; all needed libraries are pinned and were verified offline in Phase 2 (STATE.md: "the four `charm.land/*/v2` modules are pinned … and resolve from the local cache — the offline `GOPROXY=off` build was verified in Phase 2"; re-verified this session: `BUILD-OK-OFFLINE`).

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| charm.land/bubbles/v2 | Go modules | mature | n/a | github.com/charmbracelet/bubbles | OK (already pinned; no install) | Approved (unchanged) |
| charm.land/bubbletea/v2 | Go modules | mature | n/a | github.com/charmbracelet/bubbletea | OK (already pinned; no install) | Approved (unchanged) |
| charm.land/lipgloss/v2 | Go modules | mature | n/a | github.com/charmbracelet/lipgloss | OK (already pinned at v2.0.5) | Approved — do not bump to v2.0.6 |
| github.com/fsnotify/fsnotify | Go modules | mature | n/a | github.com/fsnotify/fsnotify | OK (already pinned; no install) | Approved (unchanged) |

**Note on the gate:** the `gsd-tools query package-legitimacy check` seam accepts `npm|pypi|crates` only — it cannot check Go modules (`Error: Usage: … --ecosystem <npm|pypi|crates>`). Since this phase installs nothing, no package is gated; any *new* Go dependency introduced during planning would have to be gated by hand (existence in the module cache + `GOPROXY=off` build) and would break the offline guarantee.

**Packages removed due to [SLOP] verdict:** none — no package is installed in this phase.
**Packages flagged as suspicious [SUS]:** none.

## Architecture Patterns

### System Architecture Diagram

```
        ┌──────────────────────────── one bubbletea program ────────────────────────────┐
        │                                                                                │
 user keypress                                                                            │
 (tab)  │                                                                                │
   │    ▼                                                                                │
   │  Update ──► mode ladder (prompt > help > filter/recap modes)                          │
   │    │             │                                                                    │
   │    │             ├─ tab ──► switch view (log ↔ recap)  ──► stop/start planning source │
   │    │             │                                        (D-05, D-06, D-14)          │
   │    │             └─ Enter/Esc ──► recap level transition (root→phase→plan)             │
   │    │                           └─ collapsible wave header toggle (D-02)              │
   │    ▼                                                                                  │
   │  planning source (only while recap visible)                     git follower (always) │
   │   fsnotify on .planning/ dirs ──► coalesce/debounce 100 ms ──┐   (Phase 1/2, untouched)│
   │                                       │                      │                        │
   │                                       ▼                      │                        │
   │                              gsd.Parse(root)  (0.01 s worst) │                        │
   │                                       │                      │                        │
   │                     ┌─────────────────┴──────────────┐       │                        │
   │                     │ Model.Project.Torn?             │       │                        │
   │                     │  yes → keep last good + mark    │       │                        │
   │                     │        stale (D-15)             │       │                        │
   │                     │  no  → adopt model, clear       │       │                        │
   │                     │        stale; set updating…     │       │                        │
   │                     └─────────────────┬──────────────┘       │                        │
   │                                       ▼                      │                        │
   │                    m.send(planningModelMsg{gen, model}) ─────┼──► Update loop          │
   │                                                              │                        │
   │                                                              └──► windowMsg (unchanged)│
   │  View()                                                                               │
   │    ├─ guard (W<24 or H<4) ──► "need 24x4"                                             │
   │    ├─ banner band (degraded / planning-watcher death)                                 │
   │    ├─ header band (breadcrumb for level path)                                         │
   │    ├─ body: ONE viewport per view; recap viewport SoftWrap=true                       │
   │    │        rows = sections (root) | wave headers + plans (phase) | plan page         │
   │    │        cursor-follow = SetYOffset(sum of wrapped heights of rows above)          │
   │    └─ footer: counter | state zone (updating… > stale > …) | per-view hint ladder      │
   └────────────────────────────────────────────────────────────────────────────────────────┘
```

Trace of the primary use case: user presses `tab` → the model switches view (log state preserved), starts a fresh `gsd.Parse` and the `.planning/` watch; an agent writes a PLAN file → fsnotify fires → 100 ms debounce → parse → `planningModelMsg` → the recap re-renders with the new plan while the selected level and cursor are preserved by identity (D-17).

### Recommended Project Structure

```
internal/gsd/                     # domain tier — new DERIVED values only, additive
├── model.go                      # + add fields to Model/Totals (CompletePhases, coverage, divergences)
├── flags.go                      # untouched (KPI-03 already derived)
├── gsd.go / phase.go             # + derivation functions (or a new derive_*.go file)
internal/tui/                     # interaction + rendering
├── model.go                      # + view field, per-view state, planning-source wiring, Run signature
├── recap.go                      # NEW: recap view state (levels, row model, collapse, cursor)
├── recapsource.go                # NEW: planning source (watch + debounce + parse), message types
├── keys.go                       # + Tab binding, recap movement keys, hint ladders per view
├── view.go                       # + recap render entry, breadcrumb, KPI lines; footer per view
├── live.go                       # + updating/stale state-zone literals and precedence
internal/render/
├── recap_text.go                 # optional: additive coverage line (discretion, mirror-parity)
├── recap.go                      # additive JSON growth only (never rename/retype existing keys)
test/
└── live_tree_test.go             # Wave 0: re-measure the 3→4 / 2→1 literals
```

### Pattern 1: Second view as a model dimension, not a second program

**What:** bubbletea runs exactly one model; "two views" is a `view` field on `model` plus per-view sub-state. The mode ladder (`prompt > help > filter > quit`) stays orthogonal — it overlays whichever view is current.
**When to use:** always (D-01/D-05/D-06).
**Example:**
```go
// internal/tui/model.go (existing shapes to extend)
type viewKind int
const ( viewLog viewKind = iota; viewRecap )

type model struct {
    // ... existing fields untouched ...
    view       viewKind
    log        logState            // extracted from existing fields OR kept as-is
    recap      recapState          // NEW: level, cursor, per-level YOffset, collapsed waves
    planning   planningSource      // nil while the recap is not visible (D-14)
    planningGen int                // epoch guard, mirrors followGen
}
// The help overlay's close branch currently hard-returns the log mode:
//   internal/tui/model.go:865-868  →  "m.mode = modeLog"
// It must return to the CURRENT view.
```

### Pattern 2: Row model for the recap body (mirrors `row.go`, not `commitText`)

**What:** build the visible body as a slice of typed rows per level (root/section rows, phase rows, wave-header rows, plan rows, plan-page lines), with a cursor that skips non-selectable rows and a prefix-sum of wrapped heights for scroll.
**When to use:** every level.
**Example:**
```go
// Conceptual shape — follows internal/tui/row.go's buildRows/rowOfCommit pattern.
type recapRow struct {
    kind    recapRowKind // sectionHeading | phase | waveHeader | plan | detail | kpi
    idx     int          // index into the model's Phases/Plans slice
    text    string       // already-sanitized display text (model strings only)
    height  int          // wrapped height at the current body width
}
// Selectable rows: phase, waveHeader, plan. Headings/KPI/detail rows are not
// selectable. Height uses the viewport's own formula so YOffset math agrees:
// height = max(1, (ansi.StringWidth(text)+bodyWidth-1)/bodyWidth)
```

### Pattern 3: Cursor-following under SoftWrap (wrapped-offset mapping)

**What:** with `SoftWrap=true`, `YOffset`, `maxYOffset` and `TotalLineCount` are in wrapped-line units (`viewport.go:273-306`). To reveal the selected row, compute its wrapped start = sum of heights of preceding rows, and set the offset so `start..start+height` is inside the window.
**When to use:** every cursor move, every refresh (D-17 identity preservation), every resize.
**Example:**
```go
// bodyWidth must match the viewport's own maxWidth():
// Width() - Style.GetHorizontalFrameSize() - gutter width (viewport.go:316-320).
func (s *recapState) yOffsetFor(row int) int { /* prefix sum over s.heights[:row] */ }
// On move: m.recapVp.SetYOffset(clampVisible(s.yOffsetFor(cursor), height, m.recapVp))
```

### Pattern 4: Planning source with the follower's shape (lifetime + epoch + send)

**What:** a small struct owning an fsnotify watcher plus a debounce timer, emitting into the update loop via the model's `send` function (`m.send = p.Send`, model.go:351); an epoch counter discards messages from a closed generation (mirrors `startFollower`'s `gen`).
**When to use:** RECAP-03/D-14.
**Key source facts (fsnotify v1.10.1 kqueue, `backend_kqueue.go`):**
- A directory watch must be **Added per directory**: `addWatch` enumerates a directory's *direct* entries only (`watchDirectoryFiles`, :582-612); subdirectories get an fd but their contents are not enumerated (flags lack `NOTE_WRITE`, :672-682). Recursion is the caller's job — `internal/watch.Build` already does this for git; the planning watcher must walk `.planning/` and Add each directory (the walk already exists in `internal/gsd/scan.go` as a precedent, but `internal/gsd` must stay read-only and watcher-free — do the walk in the TUI/adapter tier).
- New direct children *do* produce events: `dirChange` → `sendCreateIfNew` sends `Create` and opens a watch on the new path (`backend_kqueue.go:618-670`) — so a new phase directory is seen, but a directory created with contents in one swallow may only be partially covered. The user's accepted coarse detection + `r` covers this.
- Cost: one fd per direct entry of each Added directory; the source's own comment: "On macOS a single directory watch opens an fd for every file in the dir" (:252-254). Measured this repo: `.planning/` = 108 files, 11 dirs → ~130 fds if every directory is Added; `ulimit -n` = 1048576. Loud-failure discipline (typed error, Phase-1 D-12) still applies.
- Mirror `internal/watch`'s rules: directories never files; re-`Add` after Rename/Remove; typed `Error{Op,Path,Err}`; never silently narrow the set.

### Pattern 5: Torn keep-last-good keyed on `Project.Torn`

**What:** `gsd.Parse` never errors on a torn tree — it re-parses the last snapshot and returns it with `Project.Torn = true`, a high-severity problem and nil error (`gsd.go:65-74`). The TUI must therefore: on a new model with `Torn == true`, **discard** it and keep the previously displayed model, set `stale`, clear `updating`; on `Torn == false`, adopt and clear both.
**When to use:** every planning model message.
**Example:**
```go
case planningModelMsg:
    if msg.gen != m.planningGen { return m, nil }        // epoch guard
    m.recapUpdating = false
    if msg.model.Project.Torn {
        m.recapStale = true                              // keep m.recapModel as-is (D-15)
        return m, nil
    }
    m.recapModel, m.recapStale = msg.model, false
```

### Pattern 6: Empty state by convention (RECAP-05 / D-07)

**What:** when `Project.HasPlanning` is false, the recap opens and renders the log's empty-state convention: a heading plus a body naming what the recap reads and how to get one.
**Example:** the log's literals are `emptyHeading = "no commits yet"` / `emptyBody = "make a commit and it will appear here without relaunching"` (`internal/tui/view.go:33-34`); the recap's analog uses `no .planning/ found` as heading and a body naming `gsd` commands (the exact body text is discretion).

### Anti-Patterns to Avoid

- **Re-deriving counts in the renderer:** every number the dashboard paints must be a field (D-12 / Phase 3 D-01). If a render function contains a `for`-loop that counts, it is wrong.
- **A timer that polls `.planning/`:** forbidden globally (ROADMAP guardrail). The debounce timer is armed *by events* and must be the only timer; it must be stopped when the recap is left.
- **Publishing a torn snapshot:** `Torn == true` means "display the previous model", never "display this one dimmed".
- **Inheriting the log's pan model:** no `SetXOffset`, no pan keys, no position counter (D-04); under `SoftWrap` those calls are no-ops anyway.
- **Pad-to-pin in the recap:** Phase 2's fix B padded every line by a gutter so the pan could reach the tail; the recap does not pan, so rows must not carry that padding (it would wrap badly).
- **Watching files:** kqueue drops a file watch on rename with no error (ROADMAP guardrail); watch directories only.
- **Letting `.planning/` text reach the frame unsanitized:** the model guarantees sanitization at parse entry (`internal/gsd` package doc); never read files from the TUI tier.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Vertical scrolling of wrapped content | Custom offset arithmetic on strings | `bubbles/viewport` with `SoftWrap=true` | It already implements wrap-aware YOffset, maxYOffset, TotalLineCount, and pinning-free scrolling (`viewport.go:273-306, 406-445`) |
| ANSI-aware line cutting | Byte slicing | `viewport`'s internal `ansi.Cut`, or `x/ansi` directly | Styled strings break on byte slices; lipgloss colors are escape sequences |
| ANSI-aware word wrapping (if chosen) | `textwrap`-style manual code | `ansi.Wordwrap(s, limit, breakpoints)` (`wrap.go:128`) | Handles escape sequences and double-width runes |
| Key binding/matching | String comparisons on `msg.String()` | `bubbles/key` (`key.NewBinding(key.WithKeys("tab"))`, `key.Matches`) | The existing keymap (`internal/tui/keys.go`) is already the single source; Tab must join it |
| Directory-watch regstration discipline | New ad-hoc fsnotify usage | Mirror `internal/watch`'s structures (typed Error, Health/ReAdd, no silent narrowing) | Phase 1 already paid for the kqueue lessons (STATE.md decisions D-12/T-04-03) |
| Torn-read detection | Re-stat files in the TUI | `gsd.Parse`'s guarded extract + `Project.Torn` | The fingerprint guard (size/mtime/inode) exists and is tested (gsd.go:31-40, 55-75) |
| Progress/coverage arithmetic | Renderer-side division | New fields in `internal/gsd` | D-12; also keeps the JSON envelope and text mirror in one grammar |
| Help overlay and hint ladders | New overlay code | `help.Model` + `hintLadder()` extension | The log's overlay machinery (`FullHelp()` groups) is reusable per view |

## Common Pitfalls

### Pitfall 1: bubbles `SoftWrap` is a hard cut, and it silently disables pan
**What goes wrong:** a plan assumes `SoftWrap` wraps at word boundaries, and/or tries to keep `SetXOffset` working for edge cases.
**Why it happens:** the name suggests word wrap; the implementation cuts at cell boundaries (`ansi.Cut(line, idx, maxWidth+idx)`, `viewport.go:431`).
**How to avoid:** accept hard cuts (D-04 says only "text is never hidden"); if word breaks matter, pre-wrap rows with `ansi.Wordwrap` and feed `SetContentLines` (which itself only splits on `\r\n`/`\n`, `viewport.go:233-252`). Never call `SetXOffset`/`ScrollLeft`/`ScrollRight` — they return early under SoftWrap (`viewport.go:552-566`).
**Warning signs:** a golden frame showing a word split mid-glyph or a no-op pan key in the recap.

### Pitfall 2: YOffset units mismatch (wrapped lines ≠ rows)
**What goes wrong:** cursor-follow jumps by one wrapped line while the selected row is five wrapped lines tall; `maxYOffset` clamps unexpectedly.
**Why it happens:** under SoftWrap every offset API is in wrapped-line units, computed as `ceil(StringWidth(line)/maxWidth)` per logical line (`viewport.go:273-300`).
**How to avoid:** keep a per-row height prefix-sum (Pattern 3) computed with the same formula and the same `bodyWidth` (`Width() - frame - gutter`, `viewport.go:316-320`); recompute on `WindowSizeMsg` and on every rebuild.
**Warning signs:** golden frames where the selected row is half off-screen at the pane edges.

### Pitfall 3: kqueue needs each directory Added; new subdirectories may be under-covered
**What goes wrong:** adding only `.planning/` misses every nested event (phase dirs, `milestones/`, `plans/` subdirs); adding everything once misses directories created later.
**Why it happens:** fsnotify's kqueue backend enumerates only direct entries per Added directory (`backend_kqueue.go:582-612`; subdir Adds carry `dirFlags|NOTE_DELETE|NOTE_RENAME`, no `NOTE_WRITE`, :672-682).
**How to avoid:** on entry, walk `.planning/` (bounded depth, dirs only) and Add each directory; handle `Create` events naming a directory by Adding it too (the user accepted coarse detection + `r`, so missing a deep swarm is tolerable — silently *not* adding is not). Count fds (≈1 per entry) and treat registration failure as loud (typed error → banner).
**Warning signs:** edits to a nested `PLAN.md` not refreshing the recap while a root `STATE.md` edit does.

### Pitfall 4: the torn model is *not* an error — and it is fresh, not "last good"
**What goes wrong:** the view displays the returned torn model (it looks plausible) or treats a torn parse as a watcher failure and shows the degraded banner.
**Why it happens:** `Parse` returns `(model, nil)` for a torn tree (`gsd.go:65-74`), and the returned model *is* a new parse of the unstable tree.
**How to avoid:** key D-15 on `msg.model.Project.Torn`; keep the previously adopted model; set `stale`; torn is a *staleness* state, never an error/banner state (CONTEXT D-15, last sentence).
**Warning signs:** a block of recap rows flickering on screen during an agent write burst; `stale` never clearing.

### Pitfall 5: `Phase.Status` is the ROADMAP's status for phases the ROADMAP names
**What goes wrong:** the dashboard shows `verified` from artifacts for a phase whose ROADMAP bullet says `[ ]`, or the divergence annotation reports a false agreement.
**Why it happens:** `mergeInventory(scan.Phases, rm.Phases)` runs the ROADMAP last and `fillDisplay` overwrites `Status` whenever the later source carries one (`roadmap.go:514-520`); STATE.md records this explicitly ("verified is not published for phases both sources name (deferred to a later plan)").
**How to avoid:** build D-09's phase-level divergence from the fields that *are* separately published — `DeclaredPlans`/`DeclaredComplete` (declared) vs `PlanCount`/`SummaryCount` and `Phase.Complete` (derived) — and treat `Status` as "declared state" in the UI vocabulary. If a truly derived status rung is wanted in Phase 4, that is a `internal/gsd` change (publish the derived rung on a new field) and must be planned explicitly, not assumed.
**Warning signs:** a phase showing `complete` with a lower derived plan/summary count and no divergence annotation.

### Pitfall 6: `Totals` has no complete-phase count, and coverage has no published figure
**What goes wrong:** the renderer computes "phases 3/5" or `100%` itself, breaking D-12 and risking disagreement with the JSON envelope.
**Why it happens:** `Totals` carries `Phases`, `Plans`, `Summaries`, `Problems*`, `Flags` only (`model.go:359-374`); completion lives per phase on `Complete`.
**How to avoid:** plan an explicit additive `internal/gsd` task: e.g. `Totals.CompletePhases` and a published coverage figure (percent + "n/m plans") computed in `RecomputeTotals` (which already loops phases, `gsd.go:379-389`), plus divergence flags (`phases claimed vs derived`, `state: 4/5`). Extend `recap.go`'s envelope additively and assert the new keys in `internal/render` tests.
**Warning signs:** a KPI line whose value changes with pane width or formatter choice.

### Pitfall 7: the live-tree test is already failing because of this phase's directory
**What goes wrong:** the phase starts red, and every later plan inherits a failing suite (or the failure is "fixed" by deleting the assertion).
**Why it happens:** `test/live_tree_test.go:170` asserts `dirCount != 3` and `:184` asserts `absent != 2`; the real tree now has 4 phase directories and 1 phase without one (verified: `go test ./...` fails only on these two lines, plus the known 1-high malformed-frontmatter problem which is the recorded exception).
**How to avoid:** make the literal repair the first task of the phase (re-measure at execution start; Phase 4's own plan/summary files land in the 04 directory as the phase executes, but neither the dir count nor the absent count changes with them). Keep the snapshot-documenting intent (update the measured numbers), and re-read `internal/gsd/model.go`'s counts in the test's log line for the record.
**Warning signs:** `go test ./...` output showing only `test/live_tree_test.go` failures before any Phase 4 code exists.

### Pitfall 8: two viewports, one owner each
**What goes wrong:** the recap keys are forwarded into the log's viewport (or vice versa), or a shared `vp` field makes the views fight over the body.
**Why it happens:** Phase 2's `model` has a single `vp` plus `helpVp`; adding a third body invites reuse of the wrong field.
**How to avoid:** each view owns its own viewport (log `vp` untouched; recap gets `recapVp`); key handling dispatches on `m.view` after the shared mode ladder; only the help overlay's forward-movement exception (model.go:869-874) is allowed to write a viewport the user is not in.
**Warning signs:** switching views resets scroll; the log's freeze/counter stops working after a recap visit.

## Code Examples

Verified signatures and shapes from this session's reads (quote-anchored):

### The derivation inputs for D-09 (all published today)
```go
// internal/gsd/model.go:72-82 — the declared/derived split, quoted verbatim
// DeclaredPlans and DeclaredComplete are what the ROADMAP *claims* about
// this phase ("(3/3 plans)" in a bullet, the "Plans Complete" cell of the
// Progress table). They are deliberately kept apart from PlanCount and
// SummaryCount above, which are derived from artifacts on disk: the whole
// point of the recap is that a claim and a derivation can disagree.
DeclaredPlans    int
DeclaredComplete int
// Complete is the derived completion fact: at least one plan file was
// recognised and every one of them has a countable summary (#2349). A phase
// with no plan files is never vacuously complete.
Complete bool

// internal/gsd/model.go:333-341 — project-level declared counters, raw strings
// RawProgress carries STATE.md's progress counters as raw strings. They are
// numbers in the artifact and identifiers of nothing: re-reading them as text
// preserves "02" and "1.0" and leaves the interpretation to the consumer.
type RawProgress struct {
    TotalPhases     string
    CompletedPhases string
    TotalPlans      string
    CompletedPlans  string
}

// internal/gsd/model.go:376-389 — where a complete-phase count would be added
func (m *Model) RecomputeTotals() {
    t := Totals{ Phases: len(m.Phases), Problems: len(m.Problems) }
    t.ProblemsLow, t.ProblemsMedium, t.ProblemsHigh = severityCounts(m.Problems)
    t.Flags = projectFlags(m.Phases)
    for _, p := range m.Phases {
        t.Plans += p.PlanCount
        t.Summaries += p.SummaryCount
    }
    // ... (a CompletePhases accumulator belongs here)
}
```

### The torn-read contract the TUI must key on
```go
// internal/gsd/gsd.go:65-74 — quoted verbatim
// A torn tree is reported, never fatal: re-parse the last snapshot and
// publish it with the problem attached.
last, perr := parseTree(root)
if perr != nil {
    return Model{}, perr
}
last.Project.Torn = true
last.AddProblem(newProblem(relPlanning, KindTorn, SeverityHigh, "%v", err))
last.RecomputeTotals()
return last, nil
```

### The viewport wrap contract (bubbles v2.2.1)
```go
// viewport.go:406-445 — the wrap is a hard cell-boundary cut
idx = 0
for lineWidth > idx {
    truncatedLine = ansi.Cut(line, idx, maxWidth+idx)
    // LeftGutterFunc(GutterContext{Index: i+ridx, TotalLines: total, Soft: idx > 0})
    wrappedLines = append(wrappedLines, truncatedLine)
    idx += maxWidth
}

// viewport.go:552-557 — pan is a documented no-op under soft wrap
// SetXOffset sets the X offset.
// No-op when soft wrap is enabled.
func (m *Model) SetXOffset(n int) {
    if m.SoftWrap { return }
    m.xOffset = clamp(n, 0, m.maxXOffset())
}
```

### Tab binding and the existing dispatch seam
```go
// internal/tui/keys.go — add to defaultKeyMap(); name string verified in
// ultraviolet@v0.0.0-20260703014108 key.go:460-461,463 ("enter","tab","esc")
Tab: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "recap")),

// internal/tui/model.go:842-846 — where the view dimension slots in
func (m *model) updateKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
    m.clearCopy()
    if keyMatches(msg, m.keys.Interrupt) { return m, tea.Quit }
    if m.mode == modePrompt { return m, m.promptKey(msg) }
    if m.mode == modeHelp {
        // NOTE: model.go:865-868 currently does `m.mode = modeLog` on close —
        // must become "the current view" once a second view exists.
    }
    if keyMatches(msg, m.keys.Tab) { return m, m.switchView() }
    // ... existing log switch, then a recap branch on m.view
```

### The wiring point for the project root
```go
// internal/tui/model.go:347 — current signature
func Run(ctx context.Context, roots watch.Roots, opts follow.Options, profile render.Profile) error

// cmd/efx-next/main.go:88 — gitDir is already discovered in runTUI;
// runRecap derives the project root the same way (filepath.Dir(gitDir)).
// Phase 4 threads it into Run (recommend a small tui.Options/struct rather
// than a fifth positional parameter).
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| bubbletea v1 + viewport v1 (no soft wrap control, separate renderer) | bubbletea v2.0.9 + bubbles v2.2.1 (GA 2026-02-24) | 2026-02-24 | `View() tea.View` declarative, `SoftWrap`/`LeftGutterFunc` on the viewport, built-in color downsampling |
| Custom ANSI-stripping for width | `x/ansi.StringWidth` / `ansi.Cut` / `ansi.Wordwrap` | long-standing | Measurement and cutting are one library; never `go-runewidth` on styled strings |
| fsnotify file watches | Directory watches + per-directory Add | fsnotify's kqueue backend throughout | kqueue drops file watches on rename; recursion is the caller's job |

**Deprecated/outdated:**
- `viewport.SetXOffset` for the recap: not deprecated in general, but structurally inert under the required `SoftWrap=true` — do not plan panning features on it here.

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Plans with `Wave == nil` (absent frontmatter) get a synthetic "unassigned" bucket at the end of the phase level | Architecture Patterns 2 | Grouping rule is user-visible; a wrong default makes some plans feel misfiled. Frontmatter presence varies across real artifacts — verify against this repo's plans at planning time |
| A2 | A ~100 ms debounce constant (Phase-1 precedent, unexported) is the right absorber for `.planning/` write bursts | Pattern 4 | Too short → parse per file in a burst; too long → the ~1 s RECAP-03 target slips. The constant is cheap to tune; the *design* (one armed timer, event-driven) is what matters |
| A3 | The planning watcher's broad set = every directory under `.planning/` up to a bounded depth (≤ 8, matching `fingerprintMaxDepth`) | Pattern 4, Pitfall 3 | Shallow sets miss nested events; deep sets cost fds (measured ~130, ulimit 1048576 — non-issue here) |
| A4 | The Wave-0 fix is to update the two measured literals in `test/live_tree_test.go` rather than make the test count-agnostic | Pitfall 7, Wave 0 | If the maintainer prefers a robust test, the task changes shape (assert consistency, not literals) — the literals are deliberate per that file's own comment |
| A5 | The recap's default (non-plan) detail rows follow the mirror's glyph set (`✓ ▸ ○`) for phase status markers | Code Examples / D-10 | Display-only; changing glyphs later is cheap, but golden fixtures churn |
| A6 | `updating…`/`stale` sit *below* `copyConfirm`/`searching`/`filterMarker` in the state zone | Pattern 5 (state zone) | If the user wants `updating` louder than `copied`, the precedence flips — CONTEXT leaves this to discretion, D-16 fixes only updating>stale |

## Open Questions (RESOLVED)

All four questions below were resolved at planning time; each carries a one-line pointer to the task that implements its resolution. No question remains open, so no implementation may proceed on a different mechanism without revisiting the plan it points at.

1. **Where exactly do the new derived values live on the model?** → RESOLVED in 04-03: `Coverage` and `Divergence` are typed structs of ints published on `Totals`/`Phase` by `RecomputeTotals`; the envelope's new keys are additive and asserted in `internal/render`.
   - What we know: D-12 requires `internal/gsd` ownership; `Totals` has room; the JSON envelope grows additively.
   - What's unclear: field shapes — a `Divergence` struct per phase vs booleans; whether the coverage figure is `Percent int` + reused `Plans`/`Summaries`, or a formatted string.
   - Recommendation: publish numbers (ints) and let the view format; keep every new JSON key optional/additive and assert them in `internal/render` tests. Decide in planning, implement once.

2. **Hard cut vs word wrap in the recap body?** → RESOLVED in 04-01 (the wrap-everywhere viewport, D-04) and 04-02 (the wrapped-line-unit cursor-follow math): `SoftWrap=true` with the offset table built from the same wrapped strings the viewport receives. No custom wrapper.
   - What we know: `SoftWrap` cuts mid-word; `ansi.Wordwrap` exists and is ANSI-aware; D-04 only requires that text is never hidden.
   - What's unclear: whether mid-word cuts are acceptable aesthetically in a 45-cell pane (the user's "Wrap partout" choice came with a reference card, not a text sample).
   - Recommendation: ship `SoftWrap=true` first (simpler, offset math consistent); if golden frames read poorly, add the `ansi.Wordwrap` pre-pass as a follow-up plan task. Do not build a custom wrapper.

3. **Planning-watcher failure surface: banner row or state zone?** → RESOLVED in 04-04: the banner band, with a width-keyed literal pair naming the planning directory and the refresh key; the state zone keeps the two transient freshness literals only.
   - What we know: Phase 1 D-12 and the Phase 2 banner vocabulary are the precedent; CONTEXT leaves the mapping to discretion.
   - What's unclear: whether a recap-watcher death should reuse `bannerLong/Short` literals (new pair) or the state zone.
   - Recommendation: the banner — it is the frame's "always loud" band and the state zone is explicitly quiet-by-default; add a width-keyed literal pair, e.g. "planning watcher stopped - r restarts it".

4. **Does the headless text mirror grow the coverage / blocked-UAT lines in this phase?** → RESOLVED in 04-03's third task: both lines are added additively, with every pre-existing mirror assertion passing unmodified.
   - What we know: additive-only is allowed; the mirror is a published surface; D-10 wants one grammar.
   - What's unclear: whether mirror parity is a success criterion of this phase or a nice-to-have.
   - Recommendation: grow the mirror's Attention line with blocked UAT (one line, additive, mirror test updated) and the coverage line (one line) — cheap parity, and it keeps the "whoever reads one can read the other" property true.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|-------------|-----------|---------|----------|
| Go toolchain | Build/test | ✓ | go1.27.1 darwin/arm64 | — |
| git binary | `git.Discover` (unchanged) | ✓ | 2.50.1 (Apple Git-155) | — |
| Module cache (charm v2 pins, fsnotify, x/ansi) | Offline build | ✓ | verified `GOPROXY=off go build ./...` → OK | — |
| `/usr/bin/script` | PTY tests (terminal restore) | ✓ | present | — |
| `ulimit -n` | Broad `.planning/` watch | ✓ | 1048576 | n/a (self-imposed: typed descriptor budget + loud death) |

**Missing dependencies with no fallback:** none.
**Missing dependencies with fallback:** none.

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go stdlib `testing` (no third-party test deps), golden-frame harness in `internal/tui`, PTY tests via `/usr/bin/script` |
| Config file | none needed; `go test` defaults; fixtures under `internal/tui/testdata` and `internal/gsd/testdata` |
| Quick run command | `go test ./internal/tui/ ./internal/gsd/ -count=1` |
| Full suite command | `go test ./... -count=1` (measured this session: follow 12.4s, git 5.3s, gsd 0.5s, log 0.5s, render 0.8s, tui 1.0s, watch 2.8s, test/ ~68.7s) |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|--------------|
| RECAP-02 | Level transitions root→phase→plan and back; wave grouping; collapsed headers keep counts | unit + golden | `go test ./internal/tui/ -run 'TestRecap' -count=1` | ❌ Wave 0 |
| RECAP-02 | `Plan.Wave`/`DependsOn`/`Autonomous` decoded from real fixtures | unit (exists) | `go test ./internal/gsd/ -run 'TestPlan' -count=1` | ✅ (`phase_test.go`, `roadmap_test.go`) |
| RECAP-03 | Debounced refresh on `.planning/` write; watcher visible-only; `r` rebuilds | unit (fake source) + integration (temp tree + fsnotify) | `go test ./internal/tui/ -run 'TestPlanning' -count=1` | ❌ Wave 0 |
| RECAP-03 | Torn write keeps last good + `stale`; clean parse clears it | unit (model-level, `Torn` flag driven) | `go test ./internal/tui/ -run 'TestTorn' -count=1` | ❌ Wave 0 |
| RECAP-05 | Empty state outside a GSD project | golden | `go test ./internal/tui/ -run 'TestRecapEmpty' -count=1` | ❌ Wave 0 |
| KPI-01 | Complete-phase count + coverage figure published; divergence flags computed once | unit | `go test ./internal/gsd/ -run 'TestTotals\|TestCoverage\|TestDiverge' -count=1` | ❌ Wave 0 |
| KPI-01 | Divergence annotation rendered only when sources differ | golden | `go test ./internal/tui/ -run 'TestGoldenRecap' -count=1` | ❌ Wave 0 |
| KPI-03 | Flags counted per phase/project (build is done); dashboard renders stored numbers | unit (exists) + golden | `go test ./internal/gsd/ -run TestFlags -count=1` | ✅ (`flags_test.go`) |
| RECAP-04 continuity | Live tree inventory still publishes the recorded problem and counts | integration (exists) | `go test ./test/ -run TestRecapCurrentRepository -count=1` | ⚠️ currently RED — Wave 0 literal repair (Pitfall 7) |
| Terminal restore | Ctrl-C / SIGINT restores the terminal | PTY (exists) | `go test ./test/ -run TestTUI -count=1` | ✅ |

### Sampling Rate

- **Per task commit:** `go test ./internal/tui/ ./internal/gsd/ -count=1`
- **Per wave merge:** `go test ./... -count=1` (note: `./test/` takes ~69 s)
- **Phase gate:** full suite green (including the repaired live-tree test) before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `test/live_tree_test.go` — re-measure and update the two literals (3→4 phase directories, 2→1 phases without a directory) — **the suite is red today because of this** (Pitfall 7)
- [ ] `internal/tui/recap_test.go` (or similar) — recap view state, level transitions, cursor-follow math, collapse state
- [ ] `internal/tui/recapsource_test.go` — planning source with a fake watcher + the torn keep-last-good policy
- [ ] `internal/tui/testdata/golden-recap-*` — root (with KPI + divergence), phase (waves collapsed/expanded), plan page, empty state, updating/stale variants
- [ ] `internal/gsd/*_test.go` additions — `Totals.CompletePhases`, coverage figure, divergence flags (extend `gsd_test.go`/`flags_test.go` patterns)
- [ ] `internal/render/recap_test.go` additions — new additive JSON keys asserted (never renamed)

## Security Domain

`security_enforcement: true`, `security_asvs_level: 1`, `security_block_on: high` (`.planning/config.json`).

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | No auth surface (local read-only TUI) |
| V3 Session Management | no | No sessions |
| V4 Access Control | no | Single local user; read-only by design |
| V5 Input Validation | yes | Sanitization at the parse boundary (`internal/log.Sanitize` via `internal/gsd`'s "sanitizes every string at model entry", package doc gsd.go:11-12); the view renders sanitized strings only; watch paths validated before Add (mirror `internal/watch`'s `NamespaceDir` guard discipline for a `.planning/`-rooted set) |
| V6 Cryptography | no | `crypto/sha256` for fingerprints only (stdlib, not hand-rolled); no new crypto in this phase |

### Known Threat Patterns for {Go TUI + fsnotify + markdown artifacts}

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Terminal escape injection via artifact content or filenames | Spoofing / Tampering | Parse-boundary sanitization (already in `internal/gsd`); never render raw fs entries from the TUI tier; golden frames with hostile fixtures (Phase 1/3 tests exist to extend) |
| Filename path traversal / symlink escape in the watch walk | Tampering / Info disclosure | Walk with `os.ReadDir` + entry-type refusal (Phase 3 `unsafeEntryName`, no symlink following); the planning watcher walks the same tree and must keep the refusal |
| Resource exhaustion (fd budget) from a hostile/wide `.planning/` | Denial of Service | Bounded walk (depth ≤ 8 precedent), typed descriptor-budget error, loud watcher death (never silent narrowing — Phase 1 D-12 / T-04-03) |
| TOCTOU / torn read while an agent writes | Tampering / Integrity | `log.GuardedExtract` fingerprint guard + keep-last-good display policy (D-15) |
| Unbounded parse work on adversarial YAML | Denial of Service | Already bounded in Phase 3 (64 KB frontmatter cap, alias limit, 5 s watchdog — measured) |
| Slow-loris style event storms on `.planning/` | Denial of Service | Debounce (one armed timer), coalescing, no per-event parse |

## Sources

### Primary (HIGH confidence)
- Pinned dependency source, read this session (module cache — the exact code that will run):
  - `charm.land/bubbles/v2@v2.2.1/viewport/viewport.go` — SoftWrap (:59), SetContentLines (:233-252), calculateLine (:273-300), maxYOffset (:303-306), maxWidth (:316-320), visibleLines (:332-365), softWrap hard cut (:406-445), SetXOffset no-op (:552-566), GutterContext (:137)
  - `github.com/fsnotify/fsnotify@v1.10.1/backend_kqueue.go` — fd-per-entry comment (:252-254), AddWith flags (:277-290), addWatch directory enumeration (:351-434), watchDirectoryFiles (:582-612), dirChange/sendCreateIfNew (:618-670), internalWatch (:672-682)
  - `github.com/charmbracelet/ultraviolet@v0.0.0-20260703014108/key.go` — KeyEnter/KeyTab/KeyEscape strings (:460-463), reverse parse table (:613)
  - `github.com/charmbracelet/x/ansi@v0.11.7/wrap.go` — Hardwrap (:21), Wordwrap (:128), Wrap (:276)
- Repository source, read this session (verbatim quotes above):
  - `internal/gsd/model.go` — Phase (:40-108), Plan (:192-220), HasPlanning/Torn (:24-29), RawProgress (:333-341), Totals/RecomputeTotals (:359-389)
  - `internal/gsd/gsd.go` — package invariants (:1-13), Parse/torn contract (:42-75), parseTree merge+position (:121-133), sortPhases (:136-149)
  - `internal/gsd/roadmap.go` — bullet/countdown parse (:118-133), statusFromCheckbox (:407-413), mergeInventory doc (:426-435), fillIdentity (:476-511), fillDisplay (:513-532)
  - `internal/gsd/phase.go` — plan/derived status (:298-313), derivePhaseStatus doc+rules (:477-511)
  - `internal/tui/model.go` — Run (:347-359), Update KeyPressMsg (:484-485), syncBody (:700-712), updateKey/mode ladder (:842-895)
  - `internal/tui/view.go` — guard/tier constants (:19-27), empty-state literals (:33-34), footerZones (:256-264)
  - `internal/tui/live.go` — footerState precedence (:120-132)
  - `internal/gsd/flags.go`, `internal/gsd/problems.go` — Flags shape and problem kinds (KPI-03 inputs)
  - `internal/watch/watch.go`, `internal/watch/watchset.go` — watcher discipline to mirror (typed errors, Register/Health/ReAdd/Diagnostics)
  - `test/live_tree_test.go` — counted literals (:145-185) and the recorded problem assertion (:197-207)
- Tool measurements this session: `go version` (1.27.1), `git --version` (2.50.1), `ulimit -n` (1048576), `find .planning` (108 files / 11 dirs), `go list -m` (pins), `GOPROXY=off go build ./...` (OK), `go test ./... -count=1` (one failing package: `test/`, live-tree literals)

### Secondary (MEDIUM confidence)
- `.planning/phases/04-recap-dashboard-derived-kpis/04-CONTEXT.md`, `.planning/REQUIREMENTS.md`, `.planning/ROADMAP.md`, `.planning/STATE.md`, `.claude/CLAUDE.md` — user/contract sources, treated as authoritative for scope
- `gsd-tools query research-plan` / `classify-confidence` seam output (provider context7, tier MEDIUM; context7 MCP unavailable in this session → first-party module-cache reads substituted, as recorded in the cached digests)

### Tertiary (LOW confidence)
- None — no claim in this document rests on unverified web content.

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — resolved versions from `go list -m`; no new package; offline build re-proven
- Library semantics (viewport wrap, kqueue, key names): HIGH — read verbatim from the pinned module source that will execute
- Domain model surface (declared vs derived, torn contract, totals): HIGH — verbatim quotes with line references from `internal/gsd` and `internal/tui`
- Architecture recommendations (source seam, row model, YOffset mapping): MEDIUM — design judgment consistent with the codebase's established patterns; two open questions (wrap style, model field shapes)
- Pitfalls: HIGH for the code-anchored ones (1, 3, 4, 5, 7); MEDIUM for the integration ones (2, 6, 8)

**Research date:** 2026-09-14
**Valid until:** 2026-10-14 (stable: all findings are pinned-versions and in-repo code; re-verify only if `go.mod` pins move or the live-tree test is restructured)
