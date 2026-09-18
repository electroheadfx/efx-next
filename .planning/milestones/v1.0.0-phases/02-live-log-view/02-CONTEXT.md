# Phase 2: Live Log View - Context

**Gathered:** 2026-09-13
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 2 delivers the interactive TUI over the Phase-1 pipeline: running `efx-next` in a git repository opens a keyboard-driven Log view (bubbletea v2) that renders the bounded commit graph in a narrow pane and keeps itself current from the proven event-driven refresh machine. In scope: default Log view + `?` help + manual refresh (CLI-01); cursor navigation and deep paging (LOG-03/04); pinned-graph horizontal panning with explicit truncation markers (LOG-05/06); narrow-pane tiers with a hard 24×4 floor (LOG-07); quiet live updates with an N-new-commits counter (LOG-08); label-only relative-timestamp refresh (LOG-09); server-side search/filter (LOG-10); OSC 52 hash copy (LOG-11); terminal restore on quit/crash (ROBUST-01). Out of scope: the recap view (Phases 3–4), measured KPIs (Phase 5), commit diffs and file viewers (v2), any write-back.

</domain>

<decisions>
## Implementation Decisions

### Already locked upstream (do not re-litigate)
- Zero timer polling — the only permitted periodic wake-up is LOG-09's label-only ticker: it re-renders relative-time labels from already-loaded data, never touches git, and never gates a refresh.
- Watch directories, never files; watch `.git` internals only — never the working tree.
- Strictly read-only toward the repository and `.planning/`; every git invocation sets `GIT_OPTIONAL_LOCKS=0`.
- Git access is a shell-out to the system `git`; no go-git.
- Untrusted content is sanitized at the parse boundary; presenters rebuild styling from the sanitized model and never forward git-produced SGR (Phase 1 T-01-01).
- Graph source is git's own `--graph` output, split into `{GraphPrefix, body}` at ingestion (Phase 1 D-01); continuity beyond a window is replay-from-root with the tail slice (D-02); default scope is `--all` (D-03).
- Horizontal panning runs through `bubbles/viewport` (`SetXOffset` / ANSI-aware cut) — never a custom scroller; commit selection is a gutter marker, never a lipgloss background over git's SGR output.
- Mouse mode stays unset (keyboard-first; preserves herdr drag-select-to-copy).
- The headless surfaces (`efx-next log` one-shot, `--follow`, the two-valued exit contract, JSON/NDJSON schemas) are published contracts — the TUI must not reshape them.

### Cursor & scrolling model
- **D-01:** The cursor lands on commits only; raccord (graph-continuation) rows render dimmed and are never selectable. `j`/`k` hop over continuation rows; every action (copy, jumps) targets a commit. — **Reversibility:** costly — the selection model defines the row model that the viewport math, the gutter marker, copy and all later actions are written against; switching to a row-cursor later touches rendering, cursor arithmetic and every action target.
- **D-02:** Follow-at-top: while the view sits at the top, new commits prepend and the view rides them (the cursor holds its commit); once the user has scrolled away, the view freezes and the counter takes over (LOG-08).
- **D-03:** "N new commits" counts every commit the `--all` window gains — the exact rows prepended at the top of the window, whatever ref moved (branch, tag, remote-tracking). No branch scoping, no second traversal.

### Search & filter UX
- **D-04:** `/` opens a prompt; the query runs on Enter — one server-side traversal per run, spinner while a deep search runs. No as-you-type filtering.
- **D-05:** One prompt with a prefix grammar: plain text matches the subject; `author:<text>` and `path:<text>` switch scope; prefixes compose in a single query (e.g. `path:internal/log fix parse`). Server-side routing is mandatory (LOG-10) — never an in-memory filter of the loaded window. — **Reversibility:** costly — the query grammar becomes user muscle memory; changing it later re-teaches the user and touches the parser, help overlay and docs.
- **D-06:** A filter is a live lens on the log, not a snapshot: the query stays applied (marked in the footer), refreshes re-run it, and D-02's follow/freeze + counter rules apply unchanged inside the filtered view. Esc clears back to the unfiltered live log. — **Reversibility:** costly — filter state threads through the refresh path (extraction, gate, counter); moving to a snapshot model later re-wires the follower integration and counter semantics.

### Deep paging & live refresh
- **D-07:** Paging loads more history automatically when the cursor reaches the bottom of the loaded region; at most one load in flight. Reaching the root commit ends loading (end of history), whatever the pane height.
- **D-08:** Load size is viewport-derived, never a fixed constant: the extraction size is computed from the current terminal height so the loaded region fills the pane (adjusted for raccord rows, which render without being commits). On resize the size is recomputed and, when the taller pane needs more rows than are loaded, the view re-extracts to fill — no key press, loads only more, never discards. The headless `efx-next log` default (100, Phase 1 D-08) is untouched. — **Reversibility:** costly — the sizing function feeds startup extraction, auto-load and resize handling; replacing it with a constant later re-touches every load path.
- **D-09:** Retention is keep-everything: one growing `(skip, limit)` region — the exact Phase 1 window model — re-extracted whole on each refresh (one fork; cost grows with reading depth). No cap, no sliding cache. Memory ≈ 0.5 KB/commit.
- **D-10:** The loaded region is anchored by commit identity, not offsets: when concurrent commits shift the replay-from-root offsets, the region's commit set is preserved (the view never moves) and `skip`/`limit` are recomputed against the new state.
- **D-11:** Page/half-page jumps and horizontal pan keep the viewport's own default keys: `pgup`/`pgdn`/`space` = full page, `ctrl+u`/`ctrl+d` = half page; `left`/`right` arrows and `h`/`l` = horizontal pan. The `paginator` component is NOT used — verified against `charm.land/bubbles/v2@v2.2.1` source: it is a keystroke+status helper over known-total in-memory slices (`SetTotalPages`/`GetSliceBounds`), unfit for progressive replay-from-root loading, and its defaults (`left`/`right`/`h`/`l` = page) collide with the roadmap-mandated pan keys.

### Failure & refresh states
- **D-12:** Watcher death in the TUI is an in-app degraded state, not an exit: a persistent banner announcing that watching is lost, while the loaded history stays fully navigable; the manual refresh key attempts a full watcher rebuild; the banner clears only when watching is restored. (Roadmap guardrail: health visible, manual refresh is the escape hatch. Phase 1 D-12's loud-exit contract remains the headless `--follow` behavior.)
- **D-13:** The manual refresh key forces a full re-extract now, bypassing the fingerprint gate, and attempts the watcher rebuild when degraded — the universal "fix my view" escape hatch. The user's anchor position is kept.
- **D-14:** Quiet-by-default state: the footer carries key hints and the horizontal position counter; state appears only when abnormal and is always loud — N-new-commits counter, degraded banner, active filter query, copy confirmation. No persistent status chip (footer width is the scarcest resource at 45–80 columns).

### Claude's Discretion
- Key letters beyond the decided set (`g` top / `G` bottom, a dedicated HEAD key), the LOG-09 ticker interval and the relative→absolute date threshold, OSC 52 details (which hash form, confirmation toast), the compact-tier content below 45 columns, the loading indicator style, empty states (no commits / zero matches), help-overlay contents.
- Deliberately left to research/planning: the TUI↔follower composition (`EmitFunc` → `tea.Msg`/`Program.Send` bridge), cursor-position bookkeeping under prepend/append, resize handling details, and whether a resize debounce is needed.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Project & requirements
- `.planning/PROJECT.md` — constraints (zero polling, read-only, narrow panes), Core Value, Key Decisions table.
- `.planning/REQUIREMENTS.md` — Phase 2 requirements CLI-01, LOG-03…LOG-11, ROBUST-01; the Out of Scope table (no word-wrap, no timer-polling fallback, no mouse capture, no glamour-rendered artifact bodies).
- `.planning/ROADMAP.md` — Phase 2 goal + success criteria; cross-phase guardrails (viewport panning, gutter marker, zero timer polling, watch dirs not files); research flags.
- `.planning/STATE.md` — current phase/status; carried blockers (Phase 1 parse-side warnings become visible in this phase).

### Prior phase decisions (inherit, don't re-litigate)
- `.planning/phases/01-headless-foundation/01-CONTEXT.md` — D-01…D-12: graph split, replay-from-root slicing, `--all` default, lg1 text format, JSON envelope, follow stream contract, watcher-death contract.
- `.planning/phases/01-headless-foundation/` — Phase 1 plan/SUMMARY/VERIFICATION artifacts: `internal/log`, `internal/git`, `internal/render`, `internal/follow`, `internal/watch` are the literal integration surface.

### Stack & conventions
- `.claude/CLAUDE.md` — Technology Stack tables (Charm v2 versions, canonical `charm.land/*/v2` module paths), What NOT to Use, "Stack Patterns by Variant" (viewport usage, Program.Send bridge).
- `~/.config/efx/scripts/gitlglive` (absolute path) — the founding liveness/redraw model whose feel this view inherits.

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `internal/log` (`Commit`: Hash/ShortHash/Parents/Refs/Subject/Author*/Dates/GraphPrefix/Raccord; `Window`; `Slice`; `GuardedExtract`; `Fingerprint`) — the TUI's data model as-is; the `{GraphPrefix, body}` split is literally what the pinned-graph pan renders (LOG-05).
- `internal/git` (`Extract` bounded replay-from-root, `HeadSHA`/`HeadSHAIn`, `RefsList`, `ReadHead`, `CommonDir`, `NewToken`, `Discover`) — every traversal the TUI needs, including server-side search routing.
- `internal/follow` (`Follower`, `Options{Limit,Skip}`, `EmitFunc`, `Diagnostics`, typed `Error`) — the proven debounce + fingerprint-gate + watcher composition; the TUI should compose it (EmitFunc → tea.Msg) rather than reimplement, and surface `Diagnostics()` in the same spirit as the banner.
- `internal/render` (`Profile`; `relativeAuthorDate`; SGR constants from `text.go`) — LOG-09's ticker reuses the Go-side relative-date ladder; the lg1 look is reconstructed from the sanitized model.
- `internal/watch` (`Roots`, bounded namespace coverage, `Diagnostics`) — unchanged; the TUI inherits watch coverage and health semantics.

### Established Patterns
- Typed errors per package; `cmd/efx-next/main.go` is the only place `os.Exit`/flag parsing live; the render layer is the single write path; sanitization stays at the parse boundary.
- Two-valued exit contract (0 success / 1 failure) — the TUI's own exit paths must respect it.
- `test/` harness (CLI contract, follow integration, hostile, read-only, static binary) — the terminal-restore (ROBUST-01) and TUI smoke tests fit this harness.
- Toolchain: go 1.25.8 (toolchain go1.27.1); `charm.land/*` v2 modules are now in the local module cache (bubbletea, lipgloss, bubbles, glamour).
- Known carry-over (from STATE.md blockers): `graphAlphabet` in `internal/log/parse.go` omits `-` and `.` (wide octopus rows lose `graphPrefix`), the `0x1F` rejoin assumes only the subject is free-form, and dates bypass sanitization (measured 0 ESC bytes). Phase 2 is where these become visible — decide in planning whether to fix in-phase.

### Integration Points
- `cmd/efx-next/main.go` `run()` switch: no-args currently prints usage and exits 1 — CLI-01 replaces this with the TUI dispatch (bubbletea v2 `Program` lifecycle + panics/SIGINT terminal restore for ROBUST-01). `runLog` stays untouched.
- `follow.Follower` emission is the TUI's refresh source; the watcher-death typed error maps to D-12's degraded banner instead of an exit.
- `bubbles/viewport` is the pan/scroll engine (SoftWrap=false, SetXOffset, ANSI-aware cut).

</code_context>

<specifics>
## Specific Ideas

- The feel is anchored to the user's daily tools: the lg1 rendering (mirrored in `internal/render`), the gitlglive liveness discipline, and real narrow herdr panes (LOG-07's 45–80 default tier).
- Verified finding to reuse in planning (don't re-derive): charm's `paginator`/`list` defaults bind `left`/`right`/`h`/`l` to page navigation; the viewport binds the same keys to horizontal pan; efx-next keeps the viewport mapping (D-11).
- Auto-load, viewport-derived sizing and the N-counter must remain consistent with the "exactly one refresh per observable change" contract — refresh rides the fingerprint gate; only the manual refresh key bypasses it (D-13).

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope.

</deferred>

---

*Phase: 2-Live Log View*
*Context gathered: 2026-09-13*
