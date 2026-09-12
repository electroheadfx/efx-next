# Phase 1: Headless Foundation - Context

**Gathered:** 2026-09-12
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 1 delivers the headless foundation: a strictly read-only git seam (shell-out to the system `git`, never go-git), a bounded commit data model (bounded first window + offset-based paging), and an event-driven fsnotify watcher over `.git` internals with zero polling. Everything is exposed through the scriptable `efx-next log` subcommand — plain text, `--json`, and `--follow` — with no TUI in this phase. The live log view (Phase 2) and the GSD recap (Phases 3–4) build on this proven pipeline.

</domain>

<decisions>
## Implementation Decisions

### Already locked upstream (do not re-litigate)
- Zero timer polling, ever; redraws only on filesystem events.
- Watch directories, never files (kqueue silently drops file watches on rename); watch `.git` internals only — never the working tree.
- Strictly read-only: no writes to the repository; every git invocation sets `GIT_OPTIONAL_LOCKS=0`.
- Git access is a shell-out to the system `git` binary — identical semantics to the user's aliases and gitlglive; no go-git.
- Untrusted content (commit messages, branch names) is sanitized at parse boundaries (ROBUST-03).
- Committing, checking out, or branching must each trigger exactly one refresh within ~1 s; saving a file in the working tree triggers none (ROADMAP success criteria).
- Single self-contained binary; no runtime dependency beyond the system `git` (CLI-03).

### Graph (source & continuity)
- **D-01:** Graph source of truth = git's own `--graph` ASCII rendering. Each output line is split into `{graph prefix, body}` at ingestion; no lane-computation algorithm in Go. — **Reversibility:** costly — the split model feeds the text renderer, the JSON schema and the Phase 2 pinned-graph view; switching to computed lanes later would touch ingestion, serialization and rendering together.
- **D-02:** Graph continuity beyond the first window is preserved by replay from the root: run `git log --graph -n (offset + window)` and keep the tail slice. Background lanes keep their columns; no horizontal shifting at scroll boundaries. (The paging UI itself stays in Phase 2.)
- **D-03:** Default scope is `--all` (every ref, like lg1/lg2/gitlglive); a restriction flag (current branch only) may come later.

### Text output format
- **D-04:** `efx-next log` text output is a visual mirror of the user's `lg1` alias: `%h - (%ar) %s - %an %d` with `--graph --abbrev-commit --decorate --all`.
- **D-05:** Colors: auto — ANSI when stdout is a TTY and `NO_COLOR` is unset; plain when piped; overridable with `--color=always|never`. Same logical content either way, so scripts always receive the same structure.

### JSON contract (`efx-next log --json`)
- **D-06:** Output is an envelope: `{head, count, commits: [...]}` with a schema version field; extensible (watcher state, diagnostics) without breaking consumers. — **Reversibility:** one-way — this is the published machine contract (CLI-02): the user's scripts and agents consume it directly, so a shape change after publication is a breaking migration for them; the schema version field is the documented escape hatch.
- **D-07:** Per-commit fields are rich and stable: full hash, short hash, `parents[]`, decoded `refs[]` (decorations), subject, author `{name, email}`, `authorDate`, `committerDate`, plus the graph prefix and raccord (continuation) lines — a full mirror of the model, so an agent could even redraw the graph from JSON alone. Dates are ISO 8601 strict (`--date=iso-strict`), one field per date. — **Reversibility:** costly — removing or reshaping published fields breaks consumers and touches the model struct, serializer and tests together (additive growth stays cheap).
- **D-08:** Window flags from day one: `--limit N` (default 100) and `--skip M`. The continuous-replay contract already implies offsetting in the model, and headless paging stays testable before the Phase 2 UI.
- **D-09:** Edge cases: empty repository (unborn HEAD) → `--json` prints the envelope with `head: null` and `commits: []`, exit 0; text mode prints nothing, exit 0. Outside a git repository → message on stderr, exit 1.

### Liveness surface (`--follow`)
- **D-10:** Phase 1 ships `efx-next log --follow`: the only way to verify "commit → exactly one refresh ≤ 1 s" by hand, and a usable pane primitive before the Phase 2 TUI exists.
- **D-11:** Stream shape: in a TTY, full repaint on each change (clear + redraw, gitlglive-style). With `--json --follow`: NDJSON — one envelope object per refresh, pipe-friendly for scripts and agents. Text `--follow` without a TTY → clear error telling the user to use `--json`. — **Reversibility:** costly — the NDJSON event shape is a machine contract consumed by scripts and agents; changing it after publication breaks them.
- **D-12:** Watcher death (fd exhaustion, deleted refs directory, kqueue error) → stderr message + non-zero exit; in NDJSON mode, a final error object before the stream closes. Renaming a watched directory triggers a transparent resubscribe (normal, invisible). No silent degraded mode, no silent infinite retry.

### Claude's Discretion
- No explicit "you decide" was given during discussion. Deliberately left to research/planning, all subject to the decisions above: the exact split-robustness mechanism (e.g. an invisible separator token injected via our own `--format` so the prefix/body split is exact and immune to hostile subjects), fsnotify burst coalescing/debounce mechanics, and execution of the ROADMAP research flags (~30 s `watch --verbose` observation spike, FSEvents fallback question, real `.git/HEAD.lock` create + HEAD rename event sequence).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Project & requirements
- `.planning/PROJECT.md` — project context, constraints (read-only, zero polling), Key Decisions table.
- `.planning/REQUIREMENTS.md` — locked requirements for this phase: CLI-02, CLI-03, LOG-01, LOG-02, ROBUST-03, ROBUST-04; plus the Out of Scope table (no word-wrap, no timer polling, no mouse capture…).
- `.planning/ROADMAP.md` — Phase 1 goal and success criteria; cross-phase guardrails; research flags carried into plan-phase.

### Founding model (external, absolute paths)
- `/Users/lmarques/.config/efx/scripts/gitlglive` — the founding watch/redraw model: watched paths (`HEAD`, `logs/HEAD`, current branch ref + reflog, parent-directory fallback for packed refs / unborn branches), double-read SHA race guard, redraw only on SHA change, hard exit if the watcher dies.
- User git alias `lg1` (see `git config --global alias.lg1`) — the exact text format this phase must mirror.

### Predecessor (later phases)
- `/Users/lmarques/Dev/efx-mux` — Tauri/Rust predecessor; its GSD parser is the reference for Phase 3, not needed for Phase 1.

</canonical_refs>

<code_context>
## Existing Code Insights

Greenfield repository — no source code, no codebase maps. The only existing "code" is external and not reusable (gitlglive is zsh; efx-mux is TypeScript/Rust).

### Reusable Assets
- None in-repo.

### Established Patterns
- Behavioural patterns to inherit from gitlglive (concepts, not code): double-read SHA race guard, SHA-change-gated redraw, watcher-death visibility, directory watches with parent-dir fallback for packed refs / unborn branches.
- Research note: success criterion 2 includes *branching* as a refresh trigger, but creating a branch does not change the HEAD SHA — change detection must account for refs/decoration changes, beyond gitlglive's SHA-only comparison.

### Integration Points
- This phase reads only from `.git`; `.planning/` integration arrives in Phases 3–4.

</code_context>

<specifics>
## Specific Ideas

- Text format anchored to the `lg1` alias verbatim — it is the user's daily format and gitlglive renders the same one.
- One-shot JSON = envelope; `--follow --json` = NDJSON of the same envelope object per refresh.
- Default window 100 (`--limit`); deep paging by replay-from-root + tail slice.
- `--follow` gives the user a working event-driven live view in a pane before the Phase 2 TUI ships.

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope.

</deferred>

---

*Phase: 1-Headless Foundation*
*Context gathered: 2026-09-12*
