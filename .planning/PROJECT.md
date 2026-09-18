# efx-next

## What This Is

A single Go binary providing a keyboard-driven TUI that runs in a terminal pane (typically a herdr pane). It keeps a developer's view of a repository continuously current: a live-updating git log, and a deterministic dashboard/recap of the project's GSD planning state (`.planning/`). It succeeds an earlier Tauri/Rust desktop app (efx-mux) that became too expensive to maintain, and inherits the event-driven, zero-cost liveness model proven by the `gitlglive` zsh script.

The recap answers the question "where is this project and what's next?" — wave-by-wave status, plan details, human checkpoints — rendered from GSD artifacts without an AI call.

## Core Value

The project's state — live commits and GSD progress — is always visible and current in a narrow pane, without ever relaunching anything.

## Requirements

### Validated

- ✓ Scriptable `efx-next log` subcommand: bounded window over the commit graph with `--limit`/`--skip` paging, text and JSON output usable outside a TTY, frozen two-valued exit contract, and a colour contract (`--color=never` byte-identical to SGR-stripped `--color=always`) — Phase 1
- ✓ Zero-polling liveness: commit, checkout, branch/tag create-move-delete (flat, namespaced, and remote-tracking) each trigger exactly one refresh within ~1 s; working-tree saves trigger none; idle CPU ~0; `git gc`/packed refs and detached/unborn HEAD never kill the watcher — Phase 1
- ✓ Single self-contained static binary (`CGO_ENABLED=0`) with no runtime dependency beyond the system `git`; works in any terminal — Phase 1
- ✓ Strictly read-only toward the repository and `.planning/` — no lock files, no index/HEAD movement, recursive `.planning/` digest byte-identical after every run path — Phase 1
- ✓ Untrusted commit subjects and branch names cannot inject terminal escapes in either presenter — Phase 1
- ✓ Interactive live git log: bare `efx-next` opens the alt-screen Log view by default from the bounded first window, with `?` help and a manual refresh key — Phase 2
- ✓ Commit navigation: cursor steps, page/half-page jumps, `g`/`G`, return-to-HEAD, and paging back through the full history beyond the initial window — Phase 2
- ✓ Narrow-pane readability: horizontal pan of the line body with the graph and selection pinned, explicit edge markers and a position counter; tiers from 80 columns down to the 24×4 floor with a guard message below it — Phase 2
- ✓ Live arrivals never move the view: `+N new` counter with a one-action jump; relative labels stay fresh without git events — Phase 2
- ✓ Search/filter over all history (message/author/path) routed server-side to git, with a live lens marker and a zero-match state; OSC 52 copy of the selected commit's full hash with in-frame confirmation — Phase 2
- ✓ Terminal state always restored on quit and crash (SIGINT, panic) — Phase 2
- ✓ `efx-next recap` deterministically parses `.planning/` (ROADMAP.md, STATE.md, phase PLAN/SUMMARY/VERIFICATION/UAT artifacts) into a recap model — no AI, no network, tolerant of torn/malformed artifacts — Phase 3
- ✓ Scriptable `efx-next recap` subcommand: text mirror and `--json` envelope (the `efx-next log` half shipped in Phase 1) — Phase 3
- ✓ Live recap dashboard with waves → phases → plans drill-down (Enter/Esc), foldable wave groups, reached by Tab from the log and closed back into whichever view opened it — Phase 4
- ✓ Recap auto-refreshes when `.planning/` changes on disk — debounced, poll-free watcher, keep-last-good on torn writes, with the freshness pair (updating…/stale) heading the state zone — Phase 4
- ✓ Outside a GSD project the recap shows an intentional empty state (an existing `.planning/` with zero phases still renders the ordinary report) — Phase 4
- ✓ Progress KPI under one documented precedence rule (`coverage 42% (5/12 plans)`, `phases 3/5 · plans 5/12`), with source divergences as dim inline diagnostics rather than warnings — Phase 4
- ✓ Verification failures, human checkpoints and blocked UAT items counted on every recap level and refreshed with the recap — Phase 4
- ✓ Measured KPIs on the dashboard: lines of code (git-tracked only, vendor/generated/minified excluded, cached by commit, computed off the UI thread) and git state (conflicts, modified/untracked counts) refreshing automatically — Phase 5
- ✓ Build/test error KPI on explicit key press: the per-project `.efx-next.yaml` command runs non-blocking with a timeout and a process-group kill on quit, bounded output, and visible last-run time and classification method — Phase 5
- ✓ Every KPI visibly sourced as derived or measured; measured values carry a `counted` marker and a staleness age, and the measured surface reads as the recap's leading KPI block (bordered cards; two columns at ≥60 cells) — Phase 5
- ✓ Soak: repeated commits, checkouts and command runs leave goroutine and file-descriptor counts stable, with the watcher still firing — Phase 5
- ✓ Log follower works inside a linked worktree — refs written to the shared git common dir refresh, with the two-root layout (`.git` + common dir) and its containment rules — Phase 1 (v1.0.0)

### Active

- [ ] Load-sensitive watcher test deadlines — `TestFollowWatcherDeathIsLoud` (3 s) and the `internal/watch` namespace-recovery deadlines (1 s) flake under full-suite load; widen the windows or poll instead of sleeping — emerged across Phases 1–5
- [ ] Narrow-pane recap polish from the Phase 5 UI audits — word-wrap published recap lines at band width (UA-02), fold threshold as a floor (W-10), a fold affordance/offset at 45×24 (W-11), continuation indent (W-12), marker beside the selected card (W-13) — emerged in Phase 5
- [ ] Phase-status precedence decision — the ROADMAP checkbox outranks the artifact-derived status, so the `verified` rung never publishes (`internal/gsd/roadmap.go` `fillDisplay`); invert it or publish both fields — deferred from Phase 3

### Out of Scope

- Commit detail view + per-commit diff viewer — deferred to v2; v1 value is live state + recap
- Working-tree diff viewer — deferred to v2
- Code file viewer / markdown reader (glow-style) — deferred to v2
- AI-generated project recap (Claude/API) — rejected for v1: deterministic parsing is instant, offline, free and always current; may return later as an optional extra
- Write-back to `.planning/` from the TUI (checking boxes, marking plans) — deferred; v1 is read-only
- Mouse-first interaction — keyboard-first by design; the mouse stays additive (cell-motion reporting only, no hover), so a mouse-less pane loses nothing and drag-select-to-copy survives via the terminal's own modifier
- Tauri/Rust/Electron shells — explicitly excluded: the entire point is a small, low-maintenance Go binary

## Context

- **Predecessor: efx-mux** (`~/Dev/efx-mux`) — Tauri 2 + Preact, ~22k LOC, ~14 GB with dependencies. Feature-rich (multi-pane workspace with N sub-scopes, GSD pane with 5 sub-tabs, diff viewer, file tree), but too costly in time to keep developing. Development stops; its concepts and parser are the reference.
- **Seed: gitlglive** (`~/.config/efx/scripts/gitlglive`) — zsh script rendering a fullscreen live git graph. Watches only git internals (`HEAD`, `logs/HEAD`, refs — never the working tree) via `fswatch`; double-reads HEAD sha to avoid races; redraws only on sha change. Proven: effectively zero CPU cost. This philosophy (event-driven, no polling) is the foundation of efx-next.
- **What efx-mux had that matters**: the GSD parser (TypeScript, remark AST) parsing ROADMAP.md / MILESTONES.md / STATE.md into milestones/phases/progress/history/state views is the highest-value concept to port to Go.
- **What efx-mux did NOT have** (net-new in efx-next): per-commit diff selection, a KPI dashboard, horizontal scrolling / history navigation in the git log.
- **Target environment: herdr** — an agent multiplexer ("tmux rebuilt for coding agents", Rust, ~10 MB; hierarchy session → workspace → tab → pane; mouse-native). Panes are real terminals, often narrow splits. efx-next runs in a pane like any TUI and must render well at very narrow widths.
- **GSD-heavy workflow** — the user runs open-gsd workflows heavily, so `.planning/` artifacts change continuously during agent work; the recap must track them live.
- **Artifact truth available locally** — GSD-core templates and workflows live in this repo (`.claude/gsd-core/`), so the Go parser can be designed against the real artifact formats (ROADMAP waves, STATE frontmatter, `phases/NN-slug/*-PLAN.md` frontmatter with `wave`/`depends_on`/`must_haves`, SUMMARY/VERIFICATION/UAT).
- **Shipped v1.0.0 (MVP)** — 5 phases, 34 plans, 380 commits over ~6 days; ~54.7k lines of Go in one static binary; all 29 v1 requirements validated; residual debt recorded in `STATE.md`'s `## Deferred Items` table and `v1.0.0-MILESTONE-AUDIT.md`.
- **Feedback that reshaped v1** — UAT promoted the Measured block to the recap's headline (G-05-1) and drove three design-polish quick rounds: per-block dashboards, additive mouse (cell-motion), and the two-column fold.
- **Known debt carried into v1.x** — load-sensitive watcher test deadlines; narrow-width recap wrapping/fold polish; ROADMAP-checkbox status precedence; one deliberately unparseable phase-2 SUMMARY frontmatter.

## Constraints

- **Tech stack**: Go single binary. TUI = bubbletea + lipgloss + glamour (markdown) + bubbles (viewport/list/key). Syntax highlighting = chroma. File watching = fsnotify. Git access = shell-out to `git` (not go-git) to keep semantics identical to the user's existing tooling.
- **Environment**: must work in narrow herdr panes — horizontal scroll instead of truncation; must also run in any terminal (no herdr dependency).
- **Interaction**: keyboard-first, mouse additive — cell-motion reporting only (a left click focuses the block under the pointer and selects the row it lands on, the wheel scrolls what is under the pointer, no hover); the keys stay authoritative and a pane with no mouse loses nothing; drag-select-to-copy now needs the terminal's own modifier; English UI labels (the content of `.planning/` files is displayed as-is, whatever language it is written in).
- **Performance**: zero polling; redraw only on filesystem events; near-zero idle CPU (the gitlglive promise).
- **Read-only**: v1 never modifies the repository or `.planning/`.
- **Maintainability**: single maintainer; Go chosen for small static binary and low upkeep versus Tauri/Rust.

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Go + bubbletea/lipgloss/glamour instead of extending efx-mux (Tauri/Rust) | efx-mux proved too time-expensive to maintain; Go gives a small static binary and fast iteration | ✓ v1.0.0 — shipped as designed |
| Deterministic GSD parsing, no AI | Instant, offline, free, always current; an AI recap adds latency, cost, and a network dependency | ✓ v1.0.0 — the recap stayed instant and offline |
| v1 = live git log + GSD recap only | These two are the daily-use value; diffs, commit detail, and viewers are deferred to v2 | ✓ v1.0.0 — scope held; v2 deferrals unchanged |
| Single binary, multiple views + scriptable subcommands | One tool to install and carry; usable interactively and from scripts/panes | ✓ v1.0.0 — both views + `log`/`recap` subcommands shipped |
| English UI labels | TUI ecosystem standard; short labels fit narrow panes; `.planning/` content displays as-is | ✓ v1.0.0 |
| Keyboard-first, no mouse capture | Preserves herdr's drag-select-to-copy; TUIs are keyboard-driven by convention | ✓ v1.0.0 — evolved: the mouse became additive (cell-motion reporting only) in the final polish rounds; drag-select-to-copy now needs the terminal's own modifier |
| Git via shell-out (not go-git) | Identical semantics to the user's `gitlglive` and git aliases; far less surface to maintain | ✓ v1.0.0 — semantics identical to the user's tooling, no go-git surprises |
| fsnotify watch on `.git` + `.planning/` | Proven by gitlglive: event-driven liveness at zero polling cost | ✓ v1.0.0 — zero-polling liveness held through the soak |
| Build/test error KPI computed on demand only | Auto-refresh would run heavy project commands (e.g. `cargo check`) repeatedly | ✓ v1.0.0 — explicit key press with timeout and process-group kill |
| glamour rather than glow for markdown | `glow` is an application, not a library; `glamour` is the rendering library underneath it | ✓ v1.0.0 — decision stands; glamour is not yet a v1 dependency (the recap renders structured; glamour is reserved for the v2 file viewer) |
| Two-valued exit contract: 0 success (including unborn HEAD), 1 for every rejection and runtime failure | A script branches on one condition; the rejected-flag paths are proven to spawn no `git` process at all | ✓ Phase 1 |
| The parse boundary is the single sanitize site | `encoding/json` escapes C0 but leaves DEL raw, so a presenter-level strip would remove our own SGR styling and hide parse-boundary regressions | ✓ Phase 1 |
| Liveness gate is a gc-invariant fingerprint: sha256(HEAD contents + 0x00 + `for-each-ref`) | `git gc`/`pack-refs` rewrite the refs directory without changing observable state; gating on the fingerprint makes those non-events instead of spurious refreshes | ✓ Phase 1 |
| Read-only is proven on state, not intent | Asserting absence of intent is unfalsifiable; lock-file walks, index/HEAD before-after, and a recursive `.planning/` digest are checkable | ✓ Phase 1 |
| Watch the git common dir as a second root for linked worktrees | Git writes a worktree's refs into the shared common dir, so a single-root watch silently misses them — discovered by code review in Phase 1 | ✓ Phase 1 |
| A failed watch-set extension is watcher death, never a silently narrowed set | Degrading quietly would make the tool look live while it had stopped observing; the failure is loud instead | ✓ Phase 1 |
| Watch coverage is repository-derived and bounded (`refs/`/`logs/` walked under `maxNamespaceDepth=8`) | Build-time-only coverage missed namespaces created at runtime; bounded breadth keeps the fd budget finite | ✓ Phase 1 |
| lipgloss pinned to v2.0.5 (not v2.0.6) | The local module cache holds only the `.mod` of v2.0.6, so the pin keeps the `go get` offline-safe at the exact set the plans verify | ✓ Phase 2 |
| New commits never move a scrolled-away view: the frozen band is compensated by the prepended rows, and the `+N new` counter invariant is enforced on every route back to the top, not only the `g` jump | Without the compensation a prepend shifts the visible band; without the invariant the counter lies after a non-`g` return | ✓ Phase 2 |
| The filter is a lens, not a snapshot: the query spec lives on the follower's options and re-runs on every refresh; the marker always renders the reconstructed query | A snapshot would silently diverge from the live log the moment a commit arrives or a refresh lands | ✓ Phase 2 |
| Pan is pad-to-pin: every content line is padded by the gutter width, so the maximum pan offset is by construction the true body overflow | The counter's M and the pan clamp derive from the same padded lines and cannot disagree | ✓ Phase 2 |
| OSC 52 confirmation asserts emission, not delivery; it clears on state change and never on a timer | Clipboard delivery is environment-dependent (tmux/terminal policy); the real-pane paste is the manual UAT row, and a timer would make the confirmation stateful for no gain | ✓ Phase 2 |
| The recap publishes its own `recapSchemaVersion 1`, never derived from `render.SchemaVersion`; every collection marshals as `[]`, never `null` | A scripted consumer needs a stable envelope independent of the renderer's version, and `[]`-never-null keeps jq/consumer code uniform | ✓ Phase 3 |
| Every unknown value at every classification site owes exactly one low-severity vocabulary problem; an absent value is unclassified and owes none | Drift must be visible but never fatal — and absence is state, not damage | ✓ Phase 3 |
| Derived state (plan status, phase completion, position) is computed exactly once inside `internal/gsd`; presenters derive nothing | One derivation site means the JSON envelope and the text mirror cannot disagree | ✓ Phase 3 |
| The `.planning/` walk refuses symlinked entries, contains every read under the planning root, and caps artifacts at 64 KB | The parser reads untrusted trees; refusing symlinks and bounding size keeps every read inside the planning directory and every failure tolerant | ✓ Phase 3 |
| The recap UI derives nothing: the root renders the published model's exported grammar, the Position progress line reads `Totals` (never STATE.md's declared counters), and per-view overlays/listings are the view's own | One derivation site (`internal/gsd`) means the JSON envelope, the text mirror and the screen cannot disagree | ✓ Phase 4 |
| A collapsed wave header keeps its wave number and its plan count — folding hides the plans, never the magnitude | The fold is a navigation affordance; a header reduced to a bare "Wave 2" would hide what the reader folded it to survey | ✓ Phase 4 |
| Divergences are counts-based and one shape for both kinds: the ROADMAP checkbox outranks artifact-derived display fields, `DeclaredPlans <= 0` means unclassified (no divergence against zero), and the completion claim publishes both sides as X/1 | A single-shape comparison keeps the presenter free of comparison logic and the zero case honest instead of noisy | ✓ Phase 4 |
| The planning watcher is debounced and poll-free with keep-last-good: a torn parse never displaces a good model, `planningErr` retires only on a successful registration, and no key press clears a freshness literal | The same zero-polling discipline as the git side; a torn write during agent work must degrade the badge, not blank the view | ✓ Phase 4 |
| The recap text mirror and JSON envelope grow by insertion only — no existing line's bytes change as new KPIs land | A scripted consumer and the golden frames stay byte-stable while the dashboard gains fields | ✓ Phase 4 |
| The Measured block leads the recap root as bordered KPI cards, and the root folds to two columns at ≥60 cells (the help overlay's existing boundary) with each column wrapped to its own width before joining | The user's UAT (G-05-1) superseded the pinned decision that reserved the band for after Attention: measured KPIs are the dashboard's headline, not a footnote. Wrap-before-join is what keeps the soft-wrapping viewport from interleaving the columns | ✓ Phase 5 |
| The measured command is configured in a separate read-only project file (`.efx-next.yaml` at the worktree root), never in `.planning/config.json`; a refused configuration is stated on the recap as a fact about the project, and the tool never re-reads it | `.planning/` is read-only by contract, and a binding is a promise to run something — so a configuration that cannot be honoured must be said out loud rather than silently dropped | ✓ Phase 5 |
| The fold threshold is a single shared constant governing both the help overlay and the recap root; colour is never the only signal in the measured cards (borders are printable Unicode, structure survives monochrome) | One boundary cannot drift from itself, and the monochrome golden path must still distinguish measured from derived figures | ✓ Phase 5 |
| Below the threshold the root stacks in the order Measured, Position, Phases, Attention, and the narrow-tier frames stay byte-identical to the single-column shapes | The narrow herdr pane is the primary environment; a fold that changes what the narrow tier renders would be a regression dressed as a feature | ✓ Phase 5 |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-09-18 after v1.0.0 milestone*
