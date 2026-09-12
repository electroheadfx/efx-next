# efx-next

## What This Is

A single Go binary providing a keyboard-driven TUI that runs in a terminal pane (typically a herdr pane). It keeps a developer's view of a repository continuously current: a live-updating git log, and a deterministic dashboard/recap of the project's GSD planning state (`.planning/`). It succeeds an earlier Tauri/Rust desktop app (efx-mux) that became too expensive to maintain, and inherits the event-driven, zero-cost liveness model proven by the `gitlglive` zsh script.

The recap answers the question "where is this project and what's next?" — wave-by-wave status, plan details, human checkpoints — rendered from GSD artifacts without an AI call.

## Core Value

The project's state — live commits and GSD progress — is always visible and current in a narrow pane, without ever relaunching anything.

## Requirements

### Validated

(None yet — ship to validate)

### Active

- [ ] User can open efx-next in any git repo pane and see a live git log that refreshes on new commits/checkouts (watch `.git` internals, zero polling, near-zero idle CPU)
- [ ] User can scroll vertically through commit history (older/newer commits beyond the initial window)
- [ ] User can scroll horizontally to read long commit lines in a narrow pane (no truncation)
- [ ] User can select a commit with the keyboard and see it highlighted
- [ ] User can open a GSD recap view that deterministically parses `.planning/` (ROADMAP.md, STATE.md, phase PLAN/SUMMARY/VERIFICATION/UAT artifacts) into waves → phases → plans drill-down
- [ ] User can see a KPI dashboard: progress (phases/plans complete), lines of code, error counts
- [ ] Error KPIs: GSD verification failures (KO/blocked/human checkpoints) and git state refresh automatically; build/test errors compute on explicit key press via a per-project configurable command
- [ ] Recap refreshes automatically when `.planning/` files change on disk (e.g. while Claude Code is executing a phase)
- [ ] User can run scriptable subcommands (e.g. `efx-next log`, `efx-next recap`) in addition to the interactive TUI
- [ ] Tool works standalone in any terminal emulator (no hard dependency on herdr)

### Out of Scope

- Commit detail view + per-commit diff viewer — deferred to v2; v1 value is live state + recap
- Working-tree diff viewer — deferred to v2
- Code file viewer / markdown reader (glow-style) — deferred to v2
- AI-generated project recap (Claude/API) — rejected for v1: deterministic parsing is instant, offline, free and always current; may return later as an optional extra
- Write-back to `.planning/` from the TUI (checking boxes, marking plans) — deferred; v1 is read-only
- Mouse-first interaction — keyboard-first by design; no mouse capture, so herdr's drag-select-to-copy keeps working
- Tauri/Rust/Electron shells — explicitly excluded: the entire point is a small, low-maintenance Go binary

## Context

- **Predecessor: efx-mux** (`~/Dev/efx-mux`) — Tauri 2 + Preact, ~22k LOC, ~14 GB with dependencies. Feature-rich (multi-pane workspace with N sub-scopes, GSD pane with 5 sub-tabs, diff viewer, file tree), but too costly in time to keep developing. Development stops; its concepts and parser are the reference.
- **Seed: gitlglive** (`~/.config/efx/scripts/gitlglive`) — zsh script rendering a fullscreen live git graph. Watches only git internals (`HEAD`, `logs/HEAD`, refs — never the working tree) via `fswatch`; double-reads HEAD sha to avoid races; redraws only on sha change. Proven: effectively zero CPU cost. This philosophy (event-driven, no polling) is the foundation of efx-next.
- **What efx-mux had that matters**: the GSD parser (TypeScript, remark AST) parsing ROADMAP.md / MILESTONES.md / STATE.md into milestones/phases/progress/history/state views is the highest-value concept to port to Go.
- **What efx-mux did NOT have** (net-new in efx-next): per-commit diff selection, a KPI dashboard, horizontal scrolling / history navigation in the git log.
- **Target environment: herdr** — an agent multiplexer ("tmux rebuilt for coding agents", Rust, ~10 MB; hierarchy session → workspace → tab → pane; mouse-native). Panes are real terminals, often narrow splits. efx-next runs in a pane like any TUI and must render well at very narrow widths.
- **GSD-heavy workflow** — the user runs open-gsd workflows heavily, so `.planning/` artifacts change continuously during agent work; the recap must track them live.
- **Artifact truth available locally** — GSD-core templates and workflows live in this repo (`.claude/gsd-core/`), so the Go parser can be designed against the real artifact formats (ROADMAP waves, STATE frontmatter, `phases/NN-slug/*-PLAN.md` frontmatter with `wave`/`depends_on`/`must_haves`, SUMMARY/VERIFICATION/UAT).

## Constraints

- **Tech stack**: Go single binary. TUI = bubbletea + lipgloss + glamour (markdown) + bubbles (viewport/list/key). Syntax highlighting = chroma. File watching = fsnotify. Git access = shell-out to `git` (not go-git) to keep semantics identical to the user's existing tooling.
- **Environment**: must work in narrow herdr panes — horizontal scroll instead of truncation; must also run in any terminal (no herdr dependency).
- **Interaction**: keyboard-first; no mouse capture; English UI labels (the content of `.planning/` files is displayed as-is, whatever language it is written in).
- **Performance**: zero polling; redraw only on filesystem events; near-zero idle CPU (the gitlglive promise).
- **Read-only**: v1 never modifies the repository or `.planning/`.
- **Maintainability**: single maintainer; Go chosen for small static binary and low upkeep versus Tauri/Rust.

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Go + bubbletea/lipgloss/glamour instead of extending efx-mux (Tauri/Rust) | efx-mux proved too time-expensive to maintain; Go gives a small static binary and fast iteration | — Pending |
| Deterministic GSD parsing, no AI | Instant, offline, free, always current; an AI recap adds latency, cost, and a network dependency | — Pending |
| v1 = live git log + GSD recap only | These two are the daily-use value; diffs, commit detail, and viewers are deferred to v2 | — Pending |
| Single binary, multiple views + scriptable subcommands | One tool to install and carry; usable interactively and from scripts/panes | — Pending |
| English UI labels | TUI ecosystem standard; short labels fit narrow panes; `.planning/` content displays as-is | — Pending |
| Keyboard-first, no mouse capture | Preserves herdr's drag-select-to-copy; TUIs are keyboard-driven by convention | — Pending |
| Git via shell-out (not go-git) | Identical semantics to the user's `gitlglive` and git aliases; far less surface to maintain | — Pending |
| fsnotify watch on `.git` + `.planning/` | Proven by gitlglive: event-driven liveness at zero polling cost | — Pending |
| Build/test error KPI computed on demand only | Auto-refresh would run heavy project commands (e.g. `cargo check`) repeatedly | — Pending |
| glamour rather than glow for markdown | `glow` is an application, not a library; `glamour` is the rendering library underneath it | — Pending |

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
*Last updated: 2026-09-12 after initialization*
