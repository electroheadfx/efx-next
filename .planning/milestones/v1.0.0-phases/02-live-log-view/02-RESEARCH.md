# Phase 2: Live Log View - Research

**Researched:** 2026-09-13
**Domain:** Bubble Tea v2 TUI over a proven headless event-driven pipeline (Go)
**Confidence:** HIGH

## Summary

Phase 2 assembles a keyboard-driven TUI over the Phase-1 pipeline. Almost none of the risk is in
"how do I draw a list" — it is in three places: (1) the **composition seam** between the
`follow.Follower` goroutine and the Bubble Tea update loop, (2) the **horizontal-pan arithmetic**
of `bubbles/viewport` against a pinned left gutter, and (3) **terminal lifecycle** (ROBUST-01).
All three were resolved this session against first-party source in the local module cache, and two
of them were settled by *executed probes* rather than reading.

The single most consequential finding is a **defect in the approved UI-SPEC's pan design**. The
UI-SPEC pins the gutter with `viewport.LeftGutterFunc` and relies on the viewport excluding the
gutter from its width math. The viewport does exclude the gutter from the *render cut* — but
`maxXOffset()` is computed as `longestLineWidth - m.Width()` using the **full** width, not the
body width. A probe run against `charm.land/bubbles/v2@v2.2.1` proves the last `gutterWidth`
cells of the longest line are **unreachable at maximum pan**, and that a line wider than the body
but narrower than the full width **cannot be panned at all** (silent truncation). This directly
breaks LOG-05/LOG-06 and success criterion 3. A verified one-line fix exists (pad content lines by
the gutter width), empirically confirmed; the planner must adopt it and record the UI-SPEC
correction.

Second: the dependency set resolves **fully offline** from the local module cache, but only if
`lipgloss` is pinned to **v2.0.5**. The UI-SPEC's stated `v2.0.6` has only its `.mod` cached, not
its `.zip` — pinning it would require network. `bubbles@v2.2.1` requires `lipgloss >= v2.0.5`, so
v2.0.5 satisfies every constraint. Likewise `x/ansi` resolves to **v0.11.7** (not the v0.11.8 that
`.claude/CLAUDE.md` lists as transitive), because v0.11.8's zip is also absent.

Third: the zero-idle-CPU promise is **mechanically underwritten by the v2 renderer**, not merely by
our event discipline. `cursedRenderer.flush` early-returns when the `tea.View` matches the last
rendered one, so a 0-write idle loop is real. That converts into a hard requirement on our code:
`View()` must be byte-stable when nothing visible changed.

**Primary recommendation:** Build one `internal/tui` package owning a single `tea.Model` whose
`Update` is a pure function of messages, fed by the Phase-1 `follow.Follower` through a
`Program.Send` bridge started from `Init()`; render rows as `{pinned gutter, pannable body}` where
the gutter is `LeftGutterFunc` and every content line is padded with `gutterWidth` trailing spaces
to repair the viewport's offset arithmetic.

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Already locked upstream (do not re-litigate)
- Zero timer polling — the only permitted periodic wake-up is LOG-09's label-only ticker: it re-renders relative-time labels from already-loaded data, never touches git, and never gates a refresh.
- Watch directories, never files; watch `.git` internals only — never the working tree.
- Strictly read-only toward the repository and `.planning/`; every git invocation sets `GIT_OPTIONAL_LOCKS=0`.
- Git access is a shell-out to the system `git`; no go-git.
- Untrusted content is sanitized at the parse boundary; presenters rebuild styling from the sanitized model and never forward git-produced SGR (Phase 1 T-01-01).
- Graph source is git's own `--graph` output, split into `{GraphPrefix, body}` at ingestion (Phase 1 D-01); continuity beyond a window is replay-from-root with the tail slice (D-02); default scope is `--all` (D-03).
- Horizontal panning runs through `bubbles/viewport` (`SetXOffset` / ANSI-aware cut) — never a custom scroller; commit selection is a gutter marker, never a lipgloss background over git's SGR output.
- Mouse mode stays unset (keyboard-first; preserves herdr drag-select-to-copy).
- The headless surfaces (`efx-next log` one-shot, `--follow`, the two-valued exit contract, JSON/NDJSON schemas) are published contracts — the TUI must not reshape them.

#### Cursor & scrolling model
- **D-01:** The cursor lands on commits only; raccord (graph-continuation) rows render dimmed and are never selectable. `j`/`k` hop over continuation rows; every action (copy, jumps) targets a commit. — **Reversibility:** costly — the selection model defines the row model that the viewport math, the gutter marker, copy and all later actions are written against; switching to a row-cursor later touches rendering, cursor arithmetic and every action target.
- **D-02:** Follow-at-top: while the view sits at the top, new commits prepend and the view rides them (the cursor holds its commit); once the user has scrolled away, the view freezes and the counter takes over (LOG-08).
- **D-03:** "N new commits" counts every commit the `--all` window gains — the exact rows prepended at the top of the window, whatever ref moved (branch, tag, remote-tracking). No branch scoping, no second traversal.

#### Search & filter UX
- **D-04:** `/` opens a prompt; the query runs on Enter — one server-side traversal per run, spinner while a deep search runs. No as-you-type filtering.
- **D-05:** One prompt with a prefix grammar: plain text matches the subject; `author:<text>` and `path:<text>` switch scope; prefixes compose in a single query (e.g. `path:internal/log fix parse`). Server-side routing is mandatory (LOG-10) — never an in-memory filter of the loaded window. — **Reversibility:** costly — the query grammar becomes user muscle memory; changing it later re-teaches the user and touches the parser, help overlay and docs.
- **D-06:** A filter is a live lens on the log, not a snapshot: the query stays applied (marked in the footer), refreshes re-run it, and D-02's follow/freeze + counter rules apply unchanged inside the filtered view. Esc clears back to the unfiltered live log. — **Reversibility:** costly — filter state threads through the refresh path (extraction, gate, counter); moving to a snapshot model later re-wires the follower integration and counter semantics.

#### Deep paging & live refresh
- **D-07:** Paging loads more history automatically when the cursor reaches the bottom of the loaded region; at most one load in flight. Reaching the root commit ends loading (end of history), whatever the pane height.
- **D-08:** Load size is viewport-derived, never a fixed constant: the extraction size is computed from the current terminal height so the loaded region fills the pane (adjusted for raccord rows, which render without being commits). On resize the size is recomputed and, when the taller pane needs more rows than are loaded, the view re-extracts to fill — no key press, loads only more, never discards. The headless `efx-next log` default (100, Phase 1 D-08) is untouched. — **Reversibility:** costly — the sizing function feeds startup extraction, auto-load and resize handling; replacing it with a constant later re-touches every load path.
- **D-09:** Retention is keep-everything: one growing `(skip, limit)` region — the exact Phase 1 window model — re-extracted whole on each refresh (one fork; cost grows with reading depth). No cap, no sliding cache. Memory ≈ 0.5 KB/commit.
- **D-10:** The loaded region is anchored by commit identity, not offsets: when concurrent commits shift the replay-from-root offsets, the region's commit set is preserved (the view never moves) and `skip`/`limit` are recomputed against the new state.
- **D-11:** Page/half-page jumps and horizontal pan keep the viewport's own default keys: `pgup`/`pgdn`/`space` = full page, `ctrl+u`/`ctrl+d` = half page; `left`/`right` arrows and `h`/`l` = horizontal pan. The `paginator` component is NOT used — verified against `charm.land/bubbles/v2@v2.2.1` source: it is a keystroke+status helper over known-total in-memory slices (`SetTotalPages`/`GetSliceBounds`), unfit for progressive replay-from-root loading, and its defaults (`left`/`right`/`h`/`l` = page) collide with the roadmap-mandated pan keys.

#### Failure & refresh states
- **D-12:** Watcher death in the TUI is an in-app degraded state, not an exit: a persistent banner announcing that watching is lost, while the loaded history stays fully navigable; the manual refresh key attempts a full watcher rebuild; the banner clears only when watching is restored. (Roadmap guardrail: health visible, manual refresh is the escape hatch. Phase 1 D-12's loud-exit contract remains the headless `--follow` behavior.)
- **D-13:** The manual refresh key forces a full re-extract now, bypassing the fingerprint gate, and attempts the watcher rebuild when degraded — the universal "fix my view" escape hatch. The user's anchor position is kept.
- **D-14:** Quiet-by-default state: the footer carries key hints and the horizontal position counter; state appears only when abnormal and is always loud — N-new-commits counter, degraded banner, active filter query, copy confirmation. No persistent status chip (footer width is the scarcest resource at 45–80 columns).

### Claude's Discretion
- Key letters beyond the decided set (`g` top / `G` bottom, a dedicated HEAD key), the LOG-09 ticker interval and the relative→absolute date threshold, OSC 52 details (which hash form, confirmation toast), the compact-tier content below 45 columns, the loading indicator style, empty states (no commits / zero matches), help-overlay contents.
- Deliberately left to research/planning: the TUI↔follower composition (`EmitFunc` → `tea.Msg`/`Program.Send` bridge), cursor-position bookkeeping under prepend/append, resize handling details, and whether a resize debounce is needed.

### Deferred Ideas (OUT OF SCOPE)
None — discussion stayed within phase scope.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| CLI-01 | `efx-next` in any git repo opens the TUI, Log view by default, `?` help overlay, manual refresh key | `cmd/efx-next/main.go:38-50` is the dispatch seam (`run()` returns 1 on no args today); `tea.Program` lifecycle + non-TTY refusal pattern verified; `help.Model.ShowAll`/`ShortHelpView` verified |
| LOG-03 | Scroll back through full history beyond the initial window (incremental paging) | `internal/log.Slice` + `git.Extract` replay-from-root already support arbitrary `(skip, limit)`; D-07/D-08 sizing rules defined; `viewport.SetYOffset` for cursor-follow |
| LOG-04 | Cursor navigation: single steps, page/half-page, `g`/`G`, return-to-HEAD | viewport default keymap verified verbatim (`keymap.go`); raccord-skipping cursor arithmetic is the new work; `git.HeadSHAIn` supplies the HEAD target |
| LOG-05 | Horizontal scroll to read long commit lines; graph and selection pinned | `viewport.LeftGutterFunc` + `ansi.Cut` verified — **and the `maxXOffset` defect found and fix proven** (see Pitfall 1) |
| LOG-06 | Truncation explicit: edge markers + horizontal position counter | `viewport.XOffset()` / `maxXOffset()` arithmetic established; the `<`/`>` marker + `N/M` counter become footers computed from the same numbers |
| LOG-07 | Narrow-pane tiers (45–80 default, compact <45), hard floor 24×4 with guard message | `tea.WindowSizeMsg` verified; guard is a pure `View()` branch on W/H, no Program involvement → testable headlessly |
| LOG-08 | New commits do not jump the view; "N new commits" counter; one action jumps to them | Delivered by the frozen state in the D-02 model; counter derives from comparing the leading commit identities of successive windows (D-03/D-10 identity anchoring) |
| LOG-09 | Relative timestamps stay fresh without git events (label-only ticker; absolute beyond threshold) | `internal/render/relativeAuthorDate` ladder is directly reusable; `tea.Tick`/`tea.Every` verified in v2 with proper timer cleanup; renderer frame-skip makes a no-change tick free |
| LOG-10 | Search/filter by message, author, path, spanning all history, routed server-side to git | git argv semantics **probed empirically**: `--grep`/`--author` are regex by default (hazard), `--fixed-strings` makes them literal, `--fixed-strings` covers both, `--grep`+`--author` compose as AND, `--` pathspec works, flag-shaped values are inert in `--flag=value` form |
| LOG-11 | Copy selected commit hash without a mouse (OSC 52) with visible confirmation | `tea.SetClipboard` → `ansi.SetSystemClipboard` verified end-to-end (base64 via `StdEncoding`, BEL terminator, no line wrapping); terminal support matrix researched; silent-failure modes documented |
| ROBUST-01 | Terminal state always restored on quit and crash (SIGINT, panics) | `tea.go` recover path + `shutdown`/`restoreTerminalState` read verbatim; `ErrInterrupted`/`ErrProgramPanic`/`ErrProgramKilled` exit mapping established; default panic catching confirmed (do not set `WithoutCatchPanics`) |
</phase_requirements>

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Commit ingestion, sanitization, windowing | **Domain (`internal/log`)** | — | Pure data model; TUI must not re-parse git output |
| Graph extraction, HEAD/refs resolution, search argv | **Adapter (`internal/git`)** | — | Only package that forks git; a new search-args builder belongs here |
| Event detection, debounce, refresh gate | **Application (`internal/follow`)** | Adapter (`internal/watch`) | Already proven; TUI composes it rather than reimplementing |
| Cursor model, row model, pan state, filter state | **TUI model (`internal/tui`)** | — | Pure `Update`/`View` functions; no I/O, so it stays unit-testable headlessly |
| Rendering rows, gutter, footer, banner, guard | **TUI view (`internal/tui`)** | Domain (`internal/render` for the relative-date ladder + SGR constants) | Styling is reconstructed from the sanitized model — never forwarded |
| Process/terminal lifecycle (alt screen, raw mode, panic restore, exit codes) | **Runtime (bubbletea `Program`)** | CLI (`cmd/efx-next`) | Framework owns restore; `main` only maps the error to an exit code |
| Search prompt input, key routing | **TUI model** | Bubbles (`textinput`, `key`, `help`) | Prompt is UI state; the *query execution* is server-side (git) |
| Clipboard write | **Runtime (`tea.SetClipboard`)** | TUI model (confirmation copy) | OSC 52 emission is a framework command; the model only records the confirmation state |

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `charm.land/bubbletea/v2` | **v2.0.9** | TUI runtime | v2 GA; `tea.View` returned from `View()`, alt screen as a View field, built-in panic catching + terminal restore, OSC 52 via `tea.SetClipboard` |
| `charm.land/bubbles/v2` | **v2.2.1** | `viewport`, `key`, `help`, `spinner`, `textinput` | The pan/scroll engine and every chrome component the UI-SPEC names |
| `charm.land/lipgloss/v2` | **v2.0.5** | SGR styles as pure values, ANSI-aware width | Required by bubbles ≥v2.0.5. **Pin v2.0.5, not v2.0.6** — see Environment Availability |
| `github.com/charmbracelet/x/ansi` | **v0.11.7** | `StringWidth`, `Cut`, OSC 52 sequence builder | Already transitive via lipgloss/bubbles; v0.11.7 is what MVS selects |
| system `git` | 2.50.1 (host) | Graph extraction + server-side search | Locked upstream (no go-git) |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `charm.land/bubbles/v2/textinput` | v2.2.1 | The `/` filter prompt | Prompt mode only; `CharLimit = 256`, width = footer width − prompt − 1 |
| `charm.land/bubbles/v2/help` | v2.2.1 | Footer hint line + `?` overlay | `ShowAll=false` for the footer, `ShowAll=true` for the overlay |
| `charm.land/bubbles/v2/spinner` | v2.2.1 | `spinner.Line` in-flight indicator | Load/search in flight only; the tick chain must not be re-armed when idle |
| `charm.land/bubbles/v2/key` | v2.2.1 | One binding source for footer + overlay | Every action key |
| `golang.org/x/term` | v0.31.0 (already direct) | `IsTerminal` probe | Already resolved in `render.ProfileFrom`; do not probe again |

**Deliberately NOT added:** `glamour`, `chroma`, `goldmark`, `yaml`, `gocloc`. Phase 2 renders no markdown and reads no `.planning/` — those belong to Phases 3–5 and would only grow the binary.

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `viewport.LeftGutterFunc` | Render the gutter as a separate column joined outside the viewport | Also fixes the offset arithmetic (probe C, both work) but changes the UI-SPEC's "pinned by construction" to "pinned by composition" and requires splitting/rejoining `View()` rows. Keep as the fallback if padding proves brittle. |
| Padding content lines by gutter width | `LeftGutterFunc` alone (as the UI-SPEC literally specifies) | **Broken**: the last `gutterWidth` cells are unreachable. Not viable. |
| `tea.Tick` for the LOG-09 label ticker | `tea.Every` | `Tick` starts its timer at invocation; `Every` aligns to the system clock. `Tick` is correct for a label-freshness ticker (no wall-clock alignment requirement). |
| Direct model tests for TUI logic | PTY-driven end-to-end tests for everything | Model tests are deterministic and need no TTY; reserve PTY for the two things that genuinely require it (non-TTY refusal, ROBUST-01 restore) |
| `github.com/creack/pty` for PTY tests | BSD `script` (already at `/usr/bin/script`) | `script` needs no new dependency; `creack/pty` gives programmatic control. See Package Legitimacy Audit — this one is a **checkpoint** item. |

**Installation:**

```bash
# Phase 2's only dependency change. Requires the local module cache only.
go get charm.land/bubbletea/v2@v2.0.9 \
       charm.land/bubbles/v2@v2.2.1 \
       charm.land/lipgloss/v2@v2.0.5 \
       github.com/charmbracelet/x/ansi@v0.11.7
```

**Version verification:** all four versions are present in `$(go env GOMODCACHE)` as extracted
directories and as `.zip`+`.ziphash` in the download cache (checked this session). No version in
this table was written from training memory.

## Package Legitimacy Audit

**The seam's `package-legitimacy check` verb supports `--ecosystem <npm|pypi|crates>` only — there
is no Go ecosystem.** The automated gate could not run for this phase. The equivalent manual
verification was performed and is reported here; the gap is recorded as a process limitation, not
silently stood in for.

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| `charm.land/bubbletea/v2` | Go proxy (`charm.land` vanity) | Charm first-party; v2 GA 2026-02-24 | n/a (Go) | `github.com/charmbracelet/bubbletea` | OK | Approved — already vetted in `.claude/CLAUDE.md` stack tables; source read first-party this session |
| `charm.land/bubbles/v2` | Go proxy | Charm first-party | n/a | `github.com/charmbracelet/bubbles` | OK | Approved — already vetted in `.claude/CLAUDE.md`; source read first-party this session |
| `charm.land/lipgloss/v2` | Go proxy | Charm first-party | n/a | `github.com/charmbracelet/lipgloss` | OK | Approved — vetted in `.claude/CLAUDE.md`; pin **v2.0.5** |
| `github.com/charmbracelet/x/ansi` | Go proxy | Charm first-party | n/a | `github.com/charmbracelet/x` | OK | Approved — already transitive |
| `github.com/creack/pty` | Go proxy | Long-established, widely depended upon | n/a | `github.com/creack/pty` | **SUS** | **Flagged — test-only candidate, NOT in `.claude/CLAUDE.md`'s vetted stack. Prefer the zero-dependency `script` route; if adopted, gate the install behind `checkpoint:human-verify`.** |

**Packages removed due to SLOP verdict:** none.
**Packages flagged as suspicious [SUS]:** `github.com/creack/pty` (test-only; alternative exists).

*The four `charm.land`/`x/ansi` entries are tagged `[VERIFIED: local module cache + .claude/CLAUDE.md]` — they are first-party Charm modules confirmed by official-documentation provenance (the project's own vetted stack tables, themselves derived from GitHub releases and go.mod reads) AND present in the local module cache. `github.com/creack/pty` was discovered from a module-cache listing, not from authoritative documentation for this project, so it is `[ASSUMED]` and must be gated.*

## Architecture Patterns

### System Architecture Diagram

```
                       argv: [] (no subcommand)
                              |
                    cmd/efx-next main.run()
                              |
              +---------------+----------------+
              |                                |
     not a TTY / not a repo            TTY + repo
              |                                |
     print, exit 1 (Phase-1 copy)     render.ProfileFrom(--color, stdout)
                                               |
                                     git.Discover(ctx) -> gitDir
                                     git.CommonDir(ctx) -> commonDir
                                               |
                                   +-----------+-----------+
                                   |                       |
                        (goroutine) follow.New(roots,       |
                                   opts, emit)             |
                                   follow.Run(ctx)         |
                                   |  emits log.Window      |
                                   |  once per change       |
                                   v                        v
                       emit(win) --------------------> Program.Send(winMsg)
                       (blocks on unbuffered              |
                        p.msgs while the                  v
                        event loop is busy)      tea event loop (Update)
                                                          |
                                          +---------------+----------------+
                                          |                                |
                                   log.Window -> row model         key/mouse/tick msgs
                                   (commits + raccord)             (nav, pan, filter, copy)
                                          |                                |
                                          +---------------+----------------+
                                                          v
                                                   View() tea.View
                                          +---------------+----------------+
                                          |               |                |
                                   gutter col      body: ansi.Cut     footer/banner
                                   (pinned)        at xOffset          (state + hints)
                                          |               |                |
                                          +---------------+----------------+
                                                          |
                                              cursedRenderer.flush()
                                              (writes ONLY if the View
                                               differs from lastRender)
                                                          |
                                                    terminal (alt screen)

  Search path (server-side, LOG-10):
    `/` prompt --Enter--> parse prefix grammar --+--> git search argv
                                                 |    --grep=<text> --fixed-strings
                                                 |    --author=<text> (fixed-strings)
                                                 |    -- <pathspec>
                                                 v
                                      git log --graph --all --max-count=skip+limit
                                                 |
                                          log.ParseWindow -> new Window
                                                 |
                                          filter is a live lens (D-06):
                                          every refresh re-runs it
```

### Recommended Project Structure

```
cmd/efx-next/
└── main.go                 # ADD: no-args -> runTUI(ctx). Still the only os.Exit site.
internal/
├── log/                    # (unchanged) domain model, parse, sanitize, slice
├── git/                    # (unchanged) + a search-args builder (new file, e.g. search.go)
├── follow/                 # (unchanged) + Options gains a query spec so the TUI composes it
├── render/                 # (unchanged) reuse ProfileFrom + relativeAuthorDate + SGR constants
├── watch/                  # (unchanged)
└── tui/                    # NEW — the whole view
    ├── model.go            # tea.Model: Update/View/Init; the state machine
    ├── row.go              # commit+raccord row model, cursor arithmetic (raccord-skipping)
    ├── view.go             # frame assembly: banner/body/footer, guard, below-floor
    ├── keys.go             # key.Binding set (one source for footer + help overlay)
    ├── filter.go           # prefix-grammar parse -> git search spec
    ├── layout.go           # D-08 sizing: viewport-derived extraction size
    └── *_test.go           # model-level golden frames; no TTY required
test/
├── tui_pty_test.go         # PTY only: non-TTY refusal, ROBUST-01 terminal restore
└── (existing harness)
```

Rationale for one `tui` package rather than `tui/log` + `tui/recap`: Phase 4 adds the recap as a
second view behind the same `tea.Model`; splitting now would force a seam before there is a second
consumer. Phase 2 may surface the view switch as an internal enum.

### Pattern 1: The EmitFunc → tea.Msg bridge (the flagged unknown)

**What:** `follow.Follower` already accepts `EmitFunc func(log.Window) error` and emits once per
observable change on its own goroutine. The bridge is one closure that forwards to the program.

**When to use:** This is the only permitted way to get follower data into the model. Do not
re-implement debounce/gate/extraction — Phase 1 proved them.

**Verified mechanics (`charm.land/bubbletea/v2@v2.0.9`):**

- `Program.Send(msg Msg)` is safe from any goroutine (`tea.go:1203-1208`), and it is
  **cancellation-aware**: it selects on `<-p.ctx.Done()` as well as the send, so a `Send` blocked
  on a dead program unblocks when `shutdown()` cancels the context.
- **`p.msgs` is UNBUFFERED** — `msgs: make(chan Msg)` (`tea.go:606`). `Send` therefore blocks until
  the event loop receives. This is backpressure, not a bug, but it has one ordering hazard:

**Hazard:** `Program.Send` called *before* `Program.Run()` reaches its event loop blocks for as
long as that takes; and if `Run` is never called at all, `p.ctx` is never cancelled, so the sender
blocks forever (a goroutine leak). Conversely, if `Run` returns early (init failure), `shutdown`
cancels the context and the sender unblocks — so the *recoverable* path is fine.

**Therefore:** start the follower **from `Init()`**, never before `Program.Run()`. `Init()` runs
inside the event loop's startup (`tea.go:1146`), so the event loop is guaranteed live before the
first `Send`. The returned command should spawn the goroutine and return `nil` (or the first
tick), rather than the goroutine being launched in `main`.

```go
// Source: first-party read of charm.land/bubbletea/v2@v2.0.9/tea.go (Send 1203-1208,
// msgs channel 606) and internal/follow/follow.go:52 (EmitFunc), :103 (New), :141 (Run).
func (m *model) Init() tea.Cmd {
    return func() tea.Msg {
        go func() {
            f, err := follow.New(m.roots, m.opts, func(w log.Window) error {
                m.send(windowMsg{win: w})   // m.send wraps Program.Send
                return nil
            })
            if err != nil { m.send(followErrMsg{err}); return }
            m.setFollower(f)
            if err := f.Run(m.ctx); err != nil { m.send(followErrMsg{err}) }
        }()
        return nil
    }
}

type windowMsg struct{ win log.Window }
```

**Also:** `follow.Options{Limit, Skip}` is fixed at `follow.New` time, but D-08 recomputes the
extraction size on resize and D-07/D-09 grow the region as the user pages. The follower's `opts` are
private and immutable after `New`. **The planner must decide the seam:** either (a) give
`follow.Options` mutable/updatable sizing and add the search spec (a Phase-1 package change), or
(b) have the TUI own the extract path and use `internal/watch` directly. **Recommendation: (a)** —
CONTEXT.md explicitly says "the TUI should compose it … rather than reimplement", and (b) would
duplicate the debounce+gate logic that Phase 1 proved. Keep the change additive: add an
`Options.Query` field and an `Options.SetSize(limit)` (or re-`New` on resize and rebuild).

### Pattern 2: Cursor on commits, not rows (D-01)

**What:** The viewport's content is a flat `[]string` of rendered rows (commit rows + raccord
rows), but the cursor indexes **commits**. Two parallel index spaces.

**When to use:** Every navigation and every action.

**The bug this prevents:** `viewport.Update(msg)` handles `j`/`k`/`pgup`/`pgdn` itself by moving
`yOffset` by *rows*. If key messages are forwarded to the viewport, raccord rows become reachable
and the cursor desyncs from the scroll position. The UI-SPEC's reconciliation note is exactly
right: keep the viewport's key *letters* (D-11) but do **not** forward movement keys to
`viewport.Update`; compute the new cursor commit, then set `SetYOffset` yourself.

Helper arithmetic: build `rows []row` where `row{kind: commit|raccord, commitIdx int}`, plus
`rowOfCommit []int` and `commitOfRow []int` so both directions are O(1).

**Verified default keymap** (`charm.land/bubbles/v2@v2.2.1/viewport/keymap.go:23-58`) — D-11's D-11
claim and the page/half-page key set are confirmed verbatim: `PageDown` = `pgdown`,`space`,`f`;
`PageUp` = `pgup`,`b`; `HalfPageUp` = `u`,`ctrl+u`; `HalfPageDown` = `d`,`ctrl+d`;
`Up` = `up`,`k`; `Down` = `down`,`j`; `Left` = `left`,`h`; `Right` = `right`,`l`. Note this binds
bare `u`/`d`/`b`/`f` as well — the UI-SPEC already reserves them.

### Pattern 3: Pinned gutter + repaired pan arithmetic (LOG-05/LOG-06)

**What:** `viewport.Model.LeftGutterFunc` prepends a gutter column that survives horizontal
scrolling and is excluded from the *cut*.

**Verified mechanics** (`charm.land/bubbles/v2@v2.2.1/viewport/viewport.go`):
- `LeftGutterFunc GutterFunc` is a field on `Model` (line 95); `type GutterFunc func(GutterContext) string` (131); `GutterContext{Index, TotalLines, Soft}` (137-146).
- The doc comment states the contract: *"It is expected that the real-width (as measured by [lipgloss.Width]) of the returned value is always consistent, regardless of index, soft wrapping, etc."* (89-94).
- `maxWidth()` = `m.Width() - frameSize - gutterSize`, where gutter size is measured by calling `m.LeftGutterFunc(GutterContext{})` (316-322) — so the gutter function must be safe to call with a zero context and return its true width.
- The pan is applied to the body only: `lines[i] = ansi.Cut(lines[i], m.xOffset, m.xOffset+maxWidth)` then `setupGutter` prepends (360-364, 448-461). **The pinned-gutter behaviour the UI-SPEC relies on is real.**

**The defect:** `maxXOffset()` = `max(0, m.longestLineWidth - m.Width())` (310-311) uses the **full**
width, while the cut uses the **body** width. Result: the reachable window ends `gutterSize` cells
before the line does. See Pitfall 1 for the executed proof and the fix.

### Pattern 4: Viewport-derived extraction size (D-08)

**What:** `limit` is computed from the terminal height, not a constant.

**Shape:** `limit = H - 1 - (banner?1:0) + marginRows`, where `marginRows` covers raccord rows
(unknown a priori — they depend on the region's actual topology). Practical approach: derive an
initial estimate from height, extract, then if `len(rows) < paneHeight` and history continues,
re-extract with a larger budget. D-08's rule — "loads only more, never discards" — is naturally
satisfied by always growing `skip+limit` and re-slicing from the front. Guard against a re-extract
loop by capping attempts per resize event.

### Pattern 5: Server-side search through git argv (LOG-10, D-04/D-05)

**What:** The `/` query is parsed into a `git` search spec and executed as one traversal.

**Empirically verified git semantics** (git 2.50.1, probe repo, this session):

| Probe | Result |
|-------|--------|
| `git log --grep="a.b"` | matched `fix axb thing` — **`.` is a regex wildcard** |
| `git log --fixed-strings --grep="a.b"` | matched nothing — literal semantics |
| `git log --fixed-strings --grep="fix"` | 2 matches |
| `git log --author="Alice"` | 2 matches |
| `git log --fixed-strings --grep="fix" --author="Alice"` | 1 match — `--grep` and `--author` compose as **AND** |
| `git log -- internal/log` | narrowed to that path |
| `git log -- "--weird"` | empty, no error — flag-shaped pathspecs are inert after `--` |
| `git log --grep="--all"` | empty — a value in `--flag=value` form is never re-parsed as a flag |
| `git log -- nonexistent-path` | exit 0, empty output — **no-match is not an error** |
| `git log --graph --all --fixed-strings --grep="commit 2"` | rows collapse to a bare `* ` each — **the graph loses topology under a filter** |
| `git log --fixed-strings --author="a.a"` | matched, because the author field literally is `Alice <a@a.a>` |

**Consequences for the design:**
1. `--fixed-strings` is **mandatory** for the "plain text" promise of D-05. Without it, a user
   typing `*` gets a git error and typing `.` matches everything.
2. Build argv as `--grep=<q>` / `--author=<q>` / `--` `<path>` — never as bare positionals. A bare
   `--all` typed by a user would otherwise be a git flag (probe 7 demonstrated the hazard).
3. **The graph degrades under a filter.** git draws lanes only among emitted commits, so filtered
   rows are mostly a bare `* ` with no raccord lines. The parse/render model handles this
   unchanged (it is the same `{GraphPrefix, body}` split), and the constant-gutter contract keeps
   the frame stable — the gutter simply gets narrow. This is expected behaviour worth documenting
   in the help overlay or footer, not a bug. `--all` + a filter is still the right traversal.
4. Sanitize the query at the **input boundary** (the prompt) with the same discipline as the parse
   boundary: the query is untrusted text heading for argv. `log.Sanitize` is a rune allowlist and is
   reusable, but note it permits spaces and `:` (required by the prefix grammar) — the argv-form
   discipline, not sanitization, is what makes the query safe.

### Pattern 6: Terminal lifecycle and exit codes (ROBUST-01)

**What:** Let the framework own restore; `main` only maps errors to the two-valued contract.

**Verified (`charm.land/bubbletea/v2@v2.0.9/tea.go`):**

- Panic catching is **on by default**; `WithoutCatchPanics` disables it (`options.go:72-79`). The
  flag is never set.
- The defer at `tea.go:1034-1041` recovers and sets
  `returnErr = fmt.Errorf("%w: %w", ErrProgramKilled, ErrProgramPanic)`.
- `recoverFromPanic` (`tea.go:1281-1299`) calls `p.shutdown(true)`, which calls
  `p.restoreTerminalState()` — so a panic restores the terminal, and then the stack trace is
  printed to stderr.
- SIGINT: `handleSignals` (`tea.go:651-682`) notifies SIGINT/SIGTERM and sends `InterruptMsg`;
  the event loop returns `ErrInterrupted` (`tea.go:777`). In raw mode `^C` is normally delivered
  as a **keystroke**, not a signal — the comment at `tea.go:656-659` says so explicitly.
- `QuitMsg` returns `(model, nil)` (`tea.go:775`).
- Exit mapping in `Run`'s tail (`tea.go:1168-1182`): `killed := externalCtx.Err() != nil || p.ctx.Err() != nil || err != nil`; when not killed it renders the final frame and shuts down gracefully.

**Exit-code table for `runTUI`:**

| Cause | `Program.Run()` returns | Exit |
|-------|------------------------|------|
| `q` / `tea.Quit` | `nil` | **0** |
| SIGINT / `InterruptMsg` | wraps `ErrInterrupted` (+ `ErrProgramKilled`) | **0** — use `errors.Is(err, tea.ErrInterrupted)` |
| panic (recovered) | wraps `ErrProgramPanic` (+ `ErrProgramKilled`) | **1** — `errors.Is(err, tea.ErrProgramPanic)`; stack already on stderr |
| init failure (e.g. not a TTY) | plain error | **1**, `efx-next: <err>` on stderr |

Because the panic error wraps `ErrProgramKilled` too, match on `ErrProgramPanic` **first**.

**AltScreen is a View field, not a Program option** — `View.AltScreen bool` (`tea.go:161`), set in
every `View()` return. There is no `tea.WithAltScreen()` in v2. `MouseMode` stays at its zero value
(`MouseModeNone`) — the UI-SPEC's no-mouse decision needs no code.

**`tea.Quit` is a function in v2** (`func Quit() Msg`, `tea.go:563`) and `type Cmd func() Msg`
(`tea.go:398`), so `return m, tea.Quit` (the function value) is valid. `return m, tea.Quit()` would
be a type error. A v1→v2 migration trap.

### Anti-Patterns to Avoid

- **Re-implementing debounce/gate/watch in the TUI.** Phase 1's `internal/follow` is the proven
  machine; a second implementation re-opens the "≈40 refreshes per empty commit" problem.
- **Forwarding movement keys to `viewport.Update`.** Raccord rows become reachable and the cursor
  desyncs (Pattern 2).
- **Writing `time.Now()`-derived content into `View()` unconditionally.** The renderer only skips
  identical frames; a monotonically changing string means a write every frame at 60 fps and the
  zero-idle-CPU promise is gone (Pitfall 4).
- **Re-arming the spinner tick when no work is in flight.** That is a polling loop by another name
  and the UI-SPEC forbids it.
- **Painting a background over a row to show selection.** The roadmap mandates the gutter marker;
  a background also fights git's own SGR.
- **Passing the raw query as a bare positional to git.** Use `--grep=`, `--author=`, `--`.
- **Calling `Program.Send` before `Program.Run`.** Unbuffered channel; blocking or leak (Pattern 1).
- **`tea.WithoutCatchPanics`.** It disables the very restore path ROBUST-01 depends on.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Horizontal/vertical panning with ANSI-aware cutting | A custom offset/cut scroller | `bubbles/viewport` (`SetXOffset`, `ScrollLeft/Right`, `ansi.Cut` internally) | `ansi.Cut` is the only thing that cuts styled strings without leaving broken SGR; a naive `s[i:j]` corrupts colour |
| Pinned gutter column | Re-prefixing rows after a manual cut | `viewport.LeftGutterFunc` (+ the pad fix) | The viewport already excludes the gutter from its cut and width math |
| Width measurement of styled text | `len()` or `go-runewidth` | `ansi.StringWidth` | Grapheme- and SGR-aware; `len()` counts escape bytes |
| Relative-time labels | A second date formatter | `internal/render.relativeAuthorDate` | Already proven against a fixed clock; LOG-09 explicitly reuses it |
| Terminal restore on panic/SIGINT | `signal.Notify` + manual `\x1b[?1049l` | bubbletea's default panic catcher + shutdown | Hand-rolled restore is exactly what ROBUST-01 exists to prevent |
| OSC 52 encoding | Writing `\x1b]52;c;` + `base64` by hand | `tea.SetClipboard` → `ansi.SetSystemClipboard` | Correct `StdEncoding` (no line wrapping — a known bug elsewhere) and BEL terminator |
| Debounced refresh + fingerprint gate | Any new ticker/goroutine in the TUI | `internal/follow.Follower` | The core value; a second implementation reintroduces refresh storms |
| Free-text search over the loaded window | An in-memory filter | git `--grep`/`--author`/`--` via a new argv builder | LOG-10 forbids in-memory filtering; git also handles the full history |
| Key/help binding metadata | Hand-written hint strings | `key.NewBinding` + `help.ShortHelpView`/`FullHelpView` | One binding source keeps the footer and the `?` overlay from drifting |

**Key insight:** every "don't hand-roll" item here is a place where Phase 1 already paid the
correctness cost, or the framework already owns an edge case (grapheme width, SGR-safe cutting,
terminal restore). Writing any of them again is how the phase loses its guarantees.

## Common Pitfalls

### Pitfall 1: `LeftGutterFunc` makes the last `gutterWidth` cells unreachable — **VERIFIED defect**

**What goes wrong:** With the gutter pinned via `LeftGutterFunc`, horizontal panning can never
reveal the tail of the longest line. Worse, a line wider than the body but narrower than the full
viewport width cannot be panned **at all**, so it is silently truncated with no scroll affordance —
and LOG-06's edge marker would not even appear.

**Why it happens:** `maxXOffset()` = `max(0, longestLineWidth - m.Width())` uses the **full** width
(`viewport.go:310-311`), while the render cut uses `maxWidth()` = `Width() - gutterSize`
(`viewport.go:316-322`, applied at `360-364`). The two disagree by exactly `gutterSize`. The gutter
is not part of `m.lines`, so `longestLineWidth` never accounts for it either.

**Evidence (executed, `charm.land/bubbles/v2@v2.2.1`, viewport 24×6, gutter 4 cells, line 40 cells):**

```
max reachable XOffset = 16  (lineWidth - fullWidth = 16)
at XOffset=16 the body shows source cells [16,36) => "67890123456789012345"
cells [36,40) of the line are NEVER displayed at max pan: "6789"

=== D: line narrower than viewport but wider than body (W=24 g=4 line=23) ===
  maxXOffset=0  => last 3 cells unreachable
```

**How to avoid (fix proven in the same probe):** pad every content line with `gutterWidth` trailing
spaces before `SetContentLines`. This raises `longestLineWidth` by exactly `g` so that
`maxXOffset = (L+g) - W = L - (W-g) = L - bodyWidth` — the correct maximum.

```
=== B: LeftGutterFunc + pad every content line by gutterWidth trailing spaces ===
padded by gutter width       srcLen=40 pad=4  maxXOffset=20  body=[20,40)
                             shown="01234567890123456789"  tailReachable=true
```

The equivalent alternative (probe C, also `tailReachable=true`) is to set the viewport width to the
**body** width and render the gutter as a separate column joined outside the viewport.

**Consequence for the LOG-06 counter:** with the fix, `N/M` where `M = XOffset_at_max =
longestLineWidth_padded - W`. Compute `M` from the same padded value the viewport uses, or the
counter will lie.

**This is a correction to the approved UI-SPEC.** The UI-SPEC's `## Interaction Contract` text
("the gutter is `1 + min(maxGutterTextWidth, W − 1 − 4)`" and "Its width must be constant (library
contract)") remains correct; only the claim that `LeftGutterFunc` alone yields full reachability is
wrong. The planner should record this as an explicit, evidenced deviation. **See Open Question 1.**

**Warning signs:** the tail of a long subject never becomes visible; `HorizontalScrollPercent()`
never reaches 100% on a line that is clearly longer than the pane.

### Pitfall 2: `Program.Send` on an unbuffered channel before the event loop runs

**What goes wrong:** the follower's first emit blocks, or (if `Run` is never entered) leaks a
goroutine forever.

**Why it happens:** `msgs: make(chan Msg)` is unbuffered (`tea.go:606`); `Send` selects on
`p.ctx.Done()` and the send (`tea.go:1203-1208`); `p.ctx` is cancelled only in `shutdown`.

**How to avoid:** start the follower from `Init()`, which runs inside the event loop startup.
Never launch it in `main` before `Program.Run()`.

**Warning signs:** the app hangs on startup with an empty pane; `go vet`/race-detector shows a
blocked goroutine in `Send`.

### Pitfall 3: OSC 52 fails silently under tmux/screen and the confirmation lies

**What goes wrong:** the footer says `copied <hash>` but nothing reached the clipboard.

**Why it happens:** OSC 52 support is terminal-dependent. iTerm2, WezTerm, kitty, Alacritty, foot
and (configured) xterm support it; Windows lacks it; tmux depends on `set-clipboard` and
`allow-passthrough` (the latter defaults **off** and drops DCS-wrapped sequences with no error);
GNU Screen needs a DCS wrapper; some builds compile OSC 52 out entirely. `ansi.SetSystemClipboard`
emits the plain, unwrapped `ESC ] 52 ; c ; <base64> BEL` — no tmux/screen passthrough wrapper.

**How to avoid:** treat the confirmation as *"the copy sequence was emitted"*, not *"the clipboard
now holds it"*. The UI-SPEC's copy (`copied <7-char short hash>`) is acceptable but must not be
documented as a delivery guarantee. Do **not** attempt to detect tmux from the TUI — there is no
reliable way (tmux options are not queryable over SSH). A 40-char hash is far below every
documented payload limit (~75 KB – 1 MiB), so size is a non-issue.

**Warning signs:** none in-app; this is a silent, environment-specific no-op. Acceptance testing
must be done in the user's actual terminal.

### Pitfall 4: an unstable `View()` destroys the zero-idle-CPU promise

**What goes wrong:** `efx-next` burns CPU while idle, contradicting the core value.

**Why it happens:** `cursedRenderer.flush` early-returns when the frame is unchanged
(`cursed_renderer.go:320-323`: `if !s.starting && !closing && !s.pendingErase && s.lastView != nil
&& viewEquals(s.lastView, &view) && frameArea == s.cellbuf.Bounds() { return nil }`), and
`viewEquals` compares `Content` byte-for-byte (`cursed_renderer.go:853-868`). The renderer still
ticks at `time.Second / p.fps` (default 60, `tea.go:1402-1403`), so **any** per-frame variation in
`View()` — a live clock, spinner frame, or nondeterministic map iteration — produces a write at
60 fps.

**How to avoid:** `View()` must be a pure function of the model, and the model must only change when
something visible changes. Concretely: the LOG-09 ticker recomputes labels and mutates the model
**only if a label actually changed** (the UI-SPEC says exactly this); the spinner runs only while
work is in flight; the prompt cursor blinks only while focused.

**Warning signs:** measurable idle CPU; `dtruss`/`ktrace` shows a steady write cadence.

### Pitfall 5: `git --grep` and `--author` are regular expressions by default

**What goes wrong:** a user searching `a.b` matches `axb`; a user searching `*` gets a git error;
the "plain text" promise of D-05 is violated, and a pathological pattern can burn CPU.

**Why it happens:** git's limiting patterns default to POSIX basic regex.

**How to avoid:** always pass `--fixed-strings` (verified to cover `--author` as well as `--grep`).
Combined with `--grep=`/`--author=` argv forms and `--` for pathspecs, the query can never be
re-parsed as a flag.

**Warning signs:** searching `.` matches the whole history; searching an unbalanced `(` errors.

### Pitfall 6: the graph is not topologically meaningful under a filter

**What goes wrong:** a filtered view shows every commit as a bare `* ` with no connecting lanes,
and someone files it as a rendering bug.

**Why it happens:** `git log --graph` draws lanes only among the commits the traversal emits, so a
filtered traversal has no parent links to draw.

**How to avoid:** accept and document it. The render model is unaffected (same split, same
pinning), the gutter just narrows. Do not attempt to "fix" the graph by rendering only matching
commits against the full topology — that would require a second traversal and contradicts D-04's
one-traversal-per-run rule.

### Pitfall 7: the initial `WindowSizeMsg` arrives after the first render

**What goes wrong:** a nil/zero-size model is rendered once at startup.

**Why it happens:** `go p.Send(resizeMsg)` is dispatched before `p.render(model)` (`tea.go:1100`,
`1131`), so the model's first `View()` sees its zero size.

**How to avoid:** make `View()` total for W=0/H=0 — the below-floor guard branch already covers it
(`W < 24 || H < 4`). The renderer coalesces the frame on its tick, so no flicker is expected, but
the guard must not panic on a zero width (e.g. negative `lipgloss.Width`, `ansi.Cut` with a
negative bound). Treat "guard view" as the correct first frame, not an error state.

### Pitfall 8: key handling must not double-route

**What goes wrong:** `j` moves the cursor *and* scrolls the viewport, so motion doubles.

**Why it happens:** the viewport's default keymap binds `j`/`k`/`pgup`/`pgdn`/`space`/`b`/`f`/`u`/`d`
and the model may also handle them.

**How to avoid:** one owner per key. Decide in `Update` whether a key is a movement key; if it is,
handle it in the model and **return early** without calling `viewport.Update(msg)`. Forward only
messages the viewport should own.

## Code Examples

All snippets below are grounded in first-party reads of the pinned versions this session.

### The program lifecycle and exit mapping (ROBUST-01)

```go
// Source: charm.land/bubbletea/v2@v2.0.9/tea.go:398 (type Cmd), :563 (func Quit),
// :1034-1041 (recover), :1281 (recoverFromPanic -> shutdown(true) -> restoreTerminalState),
// :1168-1182 (killed/exit), options.go:72-79 (WithoutCatchPanics exists, never used).
func runTUI(ctx context.Context, gitDir, commonDir string, opts follow.Options, profile render.Profile) int {
    m := newModel(ctx, gitDir, commonDir, opts, profile)
    p := tea.NewProgram(m)

    _, err := p.Run()
    switch {
    case err == nil:
        return exitOK
    case errors.Is(err, tea.ErrInterrupted):
        // A user interrupt is a normal quit; the terminal is already restored.
        return exitOK
    case errors.Is(err, tea.ErrProgramPanic):
        // The stack trace was already written to stderr by recoverFromPanic.
        return exitFailure
    default:
        fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
        return exitFailure
    }
}
```

### Alt screen and the no-mouse decision

```go
// Source: tea.go:84-190 (View struct), :149-161 (AltScreen field), :175-177 (MouseMode field).
func (m model) View() tea.View {
    v := tea.NewView(m.render())   // String content
    v.AltScreen = true             // matching gitlglive's ?1049h
    // v.MouseMode deliberately left at MouseModeNone: herdr drag-select-to-copy keeps working.
    return v
}
```

### Copy the full hash (LOG-11)

```go
// Source: bubbletea/v2@v2.0.9/clipboard.go:28-34 (SetClipboard -> setClipboardMsg),
// tea.go:821-822 (p.execute(ansi.SetSystemClipboard(...))),
// x/ansi@v0.11.7/clipboard.go:20-25 and :30-32 (base64.StdEncoding, BEL terminator, no wrapping).
case key.Matches(msg, m.keys.Copy):
    if c, ok := m.selectedCommit(); ok {
        m.copied = c.ShortHash            // footer: "copied <short>" — cleared on next key/state change
        return m, tea.SetClipboard(c.Hash) // full 40-char hash, OSC 52
    }
```

### The label-only ticker (LOG-09)

```go
// Source: bubbletea/v2@v2.0.9/commands.go:154-164 (Tick: NewTimer, Stop, drain); the
// re-arm-on-receive chain is the documented pattern (Tick sends exactly one message).
type labelTickMsg time.Time

func labelTick() tea.Cmd {
    return tea.Tick(60*time.Second, func(t time.Time) tea.Msg { return labelTickMsg(t) })
}

// In Update:
case labelTickMsg:
    // Recompute labels from ALREADY-LOADED data only — no git, no extraction.
    // Mutate the model only if a visible label actually changed, so an unchanged
    // tick leaves View() byte-identical and the renderer writes nothing.
    if m.refreshRelativeLabels(time.Time(msg)) {
        return m, labelTick()
    }
    return m, labelTick()
```

### Sufficient-size extraction with replay-from-root (D-07/D-08)

```go
// Source: internal/log/window.go:21-38 (Slice is tail-of-replay-from-root, counts COMMITS),
// internal/git/log.go:78-88 (Extract), internal/follow/follow.go:288-328 (extractWindow).
// The budget is always skip+limit; --skip is NEVER passed to git (Phase 1 D-02).
lines, err := log.GuardedExtract(4,
    func() ([]string, error) { return git.Extract(ctx, gitDir, skip+limit, token) },
    func() (string, error) { /* fingerprint: ReadHead + RefsList */ })
if err != nil { /* typed error */ }
win := log.ParseWindow(lines, token)
win.Commits = log.Slice(win.Commits, skip, limit)
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `View() string`; `tea.WithAltScreen()`; `tea.KeyMsg` | `View() tea.View` (`Content`, `AltScreen`); `tea.KeyPressMsg`; `tea.Quit` is a func | bubbletea v2 GA, 2026-02-24 | Alt screen is per-frame state, not a Program option. `tea.Cmd = func() Msg` makes `tea.Quit` usable directly as a Cmd |
| Timer-polling refresh loops | Event-driven refresh with a fingerprint gate | Phase 1, locked | The TUI inherits liveness; adds only a label-only ticker |
| `go-runewidth` for styled text | `ansi.StringWidth` / `ansi.Cut` | already locked in CLAUDE.md | Width and cutting are SGR-aware |
| In-memory fuzzy filtering (`list` component) | Server-side git search | LOG-10 | `bubbles/list` is explicitly not used (its filter model is exactly what LOG-10 forbids) |
| `paginator` for paging | Cursor model + `SetYOffset` | D-11 | `paginator` needs a known total over an in-memory slice; replay-from-root has neither |

**Deprecated/outdated:**
- `charmbracelet/bubbletea` v1 import paths — v2 is `charm.land/bubbletea/v2`.
- `tea.WithoutCatchPanics` — never set it; it disables ROBUST-01's mechanism.
- `bubbles/list` and `bubbles/paginator` — deliberately unused this phase, for stated reasons.

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `github.com/creack/pty` is a legitimate, safe test-only dependency | Package Legitimacy Audit | A supply-chain risk enters the test suite. Mitigation: prefer the zero-dependency `script` route; if adopted, `checkpoint:human-verify` before install. **Low blast radius: test-only, never in the binary.** |
| A2 | `follow.Options` can be extended (query + resizable limit) without destabilizing Phase 1's published contracts | Pattern 1 | If the extension proves invasive, the fallback is the TUI composing `internal/watch` directly — more code, and it duplicates proven logic. Verify by reading `01-SUMMARY` contracts before planning the change. |
| A3 | 60 s is an acceptable LOG-09 ticker interval and 30 days an acceptable relative→absolute threshold | Pitfalls / UX | Explicitly Claude's Discretion in CONTEXT.md. Both are trivially tunable constants; no plan restructuring needed. |
| A4 | The 24×4 floor is testable purely through `View()` at synthetic sizes (no Program needed) | Validation Architecture | If a real terminal behaves differently at tiny sizes, the golden-frame tests would pass while the real pane fails. Mitigation: one manual UAT step in a real 24×4 herdr pane. |
| A5 | `git log --graph` under a filter is acceptable UX with no topology | Pitfall 6 | If the user judges the filtered graph useless, the remedy is to hide the graph column in filtered mode — a view change, not a data change. Product question, not architectural. |

## Open Questions (RESOLVED)

All three questions were carried to the planning gate and decided; the resolutions are locked in
the executable plans and recorded here as the artifact of record.

1. **The `maxXOffset` defect requires an explicit UI-SPEC correction — which fix?**
   - What we know: the UI-SPEC's `LeftGutterFunc`-alone design loses the last `gutterWidth` cells
     (proven by executed probe). Two fixes both restore full reachability: (B) pad every content
     line with `gutterWidth` trailing spaces, or (C) set the viewport width to the body width and
     join the gutter outside the viewport.
   - **Resolved: fix (B)** — pad every content line by `gutterWidth`. Chosen by the user at the
     planning gate; **(C) was rejected**. Adjudicated in `02-04-PLAN.md`, whose Task 1 proves the
     tail is reachable and derives the footer counter's M from the same padded width; the plan
     records it as an evidenced UI-SPEC correction.

2. **How does the TUI update the follower's extraction size and query?**
   - What we know: `follow.New(roots, opts, emit)` freezes `Options`; D-08 recomputes size on
     resize, D-06 threads filter state through the refresh path.
   - **Resolved: the additive seam** — `Options.Query` plus the mutex-guarded `SetLimit`,
     `SetQuery` and `ForceRefresh` methods on `Follower`, implemented in `02-02-PLAN.md`. `Options`
     was confirmed to be an internal Go struct rather than a published headless contract (Phase 1's
     published surfaces are the CLI/JSON/exit contracts —
     `.planning/phases/01-headless-foundation/01-05-SUMMARY.md`), so the rebuild-the-`Follower`
     fallback is not required.

3. **Does the degraded-coverage banner (UI-SPEC "reduced coverage") duplicate `Follower.Diagnostics()`?**
   - What we know: the UI-SPEC flags this itself as pulling against D-14's "no persistent status
     chip", and suggests treating it as a resolver question.
   - **Resolved: the banner row, not the footer** — implemented in `02-05-PLAN.md` as the
     reduced-coverage form of the same banner row (`! watcher coverage reduced - r to rebuild` at
     W >= 41, `! coverage reduced - r` at 24 <= W < 41), because D-12's "health visible" outranks
     quiet-by-default for a *permanently* narrowed watch set. The state is not dropped.

**Also resolved during planning — dependency pins (verified against the local module cache, enforced
by `02-01-PLAN.md`):** `charm.land/lipgloss/v2` is pinned at **v2.0.5** (v2.0.6's `.zip` is absent,
so v2.0.6 would require network while v2.0.5 satisfies `bubbles >= v2.0.5`), and
`github.com/charmbracelet/x/ansi` resolves to **v0.11.7** (v0.11.8 has `.mod` only). See Environment
Availability below, which also carries the correction to the UI-SPEC's stated v2.0.6.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | Build | ✓ | go1.27.1 (module declares `go 1.25.8`) | — |
| `charm.land/bubbletea/v2` in module cache | TUI runtime | ✓ | v2.0.9 (`.zip` present) | — |
| `charm.land/bubbles/v2` in module cache | Components | ✓ | v2.2.1 (`.zip` present) | — |
| `charm.land/lipgloss/v2` in module cache | Styling | ✓ | **v2.0.5 only** (`.zip`); v2.0.6 has `.mod` but **no `.zip`** | Pin v2.0.5 — satisfies `bubbles ≥v2.0.5`. Do not request v2.0.6 offline |
| `github.com/charmbracelet/x/ansi` in module cache | Width/cut/OSC 52 | ✓ | v0.11.7 (`.zip`); v0.11.8 has `.mod` only | MVS selects v0.11.7 anyway |
| Full offline resolve of the dep set | Build | ✓ | `go mod tidy` + `go build` succeeded with `GOPROXY=off` | — (see note) |
| system `git` | All data | ✓ | 2.50.1 (Apple Git-155) | — |
| `/usr/bin/script` (BSD) | PTY test of terminal restore | ✓ | macOS built-in | `creack/pty` (needs a checkpoint) |
| `/usr/bin/expect` | PTY test (alternative) | ✓ | macOS built-in | — |
| `github.com/creack/pty` in module cache | PTY test (alternative) | ✓ | v1.1.24 | Prefer `script`; gate the dependency if used |

**Offline-resolution note (verified this session):** with the four modules pinned as above, a
scratch module importing all needed packages ran `go mod tidy` and `go build` successfully with
`GOPROXY=off`. `go mod tidy` printed one non-fatal complaint about
`github.com/charmbracelet/x/exp/golden` (a test-only dependency of a dependency) but still wrote
`go.mod`/`go.sum`. **Plan the first `go get` as an offline-safe step, and treat a network
requirement as a smell** — it would mean a version outside the pinned set crept in.

**Correction to two stale records:** `.planning/STATE.md` says the charm modules are *not* in the
local cache (they are). The UI-SPEC says `lipgloss v2.0.6` and "first `go get` needs no network" —
v2.0.6's zip is absent, so that combination *would* need network. Both are corrected above.

## Validation Architecture

`workflow.nyquist_validation` is `true` in `.planning/config.json` — section included.

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go stdlib `testing` (project convention; no third-party assertion lib) |
| Config file | none — see Wave 0 |
| Quick run command | `go test ./internal/tui/... -run . -count=1` |
| Full suite command | `go test ./... -count=1 && go vet ./...` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| CLI-01 | No-args dispatch enters the TUI; non-TTY stdout refuses with exit 1 | integration (PTY + pipe) | `go test ./test/ -run TestTUIRequiresTerminal -x` | ❌ Wave 0 |
| LOG-03 | Cursor reaching the bottom triggers the next load; root ends loading | unit | `go test ./internal/tui/ -run TestAutoLoad -count=1` | ❌ Wave 0 |
| LOG-04 | `j`/`k` skip raccord rows; `g`/`G`/`H` land correctly; page moves N commits | unit | `go test ./internal/tui/ -run TestCursor -count=1` | ❌ Wave 0 |
| LOG-05 | Body pans while gutter is pinned; the tail of the longest line is reachable | unit + golden | `go test ./internal/tui/ -run TestPanReachability -count=1` | ❌ Wave 0 |
| LOG-06 | Edge markers and `N/M` counter match the viewport offsets | unit | `go test ./internal/tui/ -run TestPanCounter -count=1` | ❌ Wave 0 |
| LOG-07 | Golden frames at 80, 45, 44, 30, 24×4 and the below-floor guard at 20×3, 10×2 | unit + golden | `go test ./internal/tui/ -run TestGoldenFrames -count=1` | ❌ Wave 0 |
| LOG-08 | Prepends at top hold the cursor; when frozen, `+N new` counts and `g` jumps | unit | `go test ./internal/tui/ -run TestFollowFreezeCounter -count=1` | ❌ Wave 0 |
| LOG-09 | Tick with no label change leaves `View()` byte-identical; a change redraws | unit | `go test ./internal/tui/ -run TestLabelTicker -count=1` | ❌ Wave 0 |
| LOG-10 | Query grammar → correct argv; `--fixed-strings` always present; pathspec after `--` | unit + integration | `go test ./internal/tui/ ./internal/git/ -run TestSearch -count=1` | ❌ Wave 0 |
| LOG-11 | `y` emits `tea.SetClipboard(fullHash)` and sets the confirmation state | unit | `go test ./internal/tui/ -run TestCopyHash -count=1` | ❌ Wave 0 |
| ROBUST-01 | SIGINT and a panic both restore the terminal; exit codes 0 / 1 | integration (PTY) | `go test ./test/ -run TestTerminalRestore -x` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `go test ./internal/tui/... -count=1`
- **Per wave merge:** `go test ./... -count=1 && go vet ./...`
- **Phase gate:** full suite green, plus the manual UAT items below, before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `internal/tui/` package skeleton + `model_test.go` — the package does not exist yet
- [ ] A **golden-frame harness**: render `View()` at synthetic sizes and diff against committed
      fixtures. This is the primary verification tool for LOG-05/06/07 and the UI-SPEC's two
      flagged `🧪 backstop` rows (guard view at 20×3 and 10×2; compact tier at 24×4, 30×10, 44×20).
      **The UI-SPEC's backstop rows require these tests to exist or verify-time returns
      `insufficient_spec` / `human_needed` — build the harness in Wave 0, not later.**
- [ ] A PTY helper in `test/` for the two tests that genuinely need a terminal (non-TTY refusal is
      the *pipe* case and needs none; terminal restore after SIGINT/panic does). Prefer
      `/usr/bin/script`; `creack/pty` is the gated alternative.
- [ ] Framework install: none — stdlib `testing` is already in use across the repo.
- [ ] `go get` of the four modules (Wave 0, offline-safe, see Environment Availability).

**Manual-only (justified):**
- **OSC 52 delivery** in the user's real terminal — silent-failure modes are environment-specific
  and cannot be asserted in CI. The automated test asserts the *sequence is emitted*; a human must
  confirm the paste in herdr.
- **Real-pane layout at 45–80 columns** in an actual herdr pane — golden frames at synthetic sizes
  cover the arithmetic; a human confirms it reads well.

## Security Domain

`security_enforcement` is enabled with `security_asvs_level: 1`.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | No auth surface — local read-only tool |
| V3 Session Management | no | No sessions |
| V4 Access Control | no | Single local user; no privilege boundaries |
| V5 Input Validation | **yes** | Query sanitization at the prompt boundary + argv-form discipline (`--grep=`, `--author=`, `--`, `--fixed-strings`); `log.Sanitize` rune allowlist already at the parse boundary |
| V6 Cryptography | no | Never hand-rolled. OSC 52 uses `ansi`'s base64 encoder; nothing else cryptographic |
| V7 Error Handling / Logging | yes | Untrusted-shaped error text never enters the frame (stderr only, Phase-1 discipline); panic stack goes to stderr after restore |
| V8 Data Protection | yes (integrity) | Read-only invariant: `GIT_OPTIONAL_LOCKS=0` via `gitEnv()`; no writes to repo or `.planning/` |
| V12 File & Resources | yes | fd/goroutine lifecycle: follower closed on every exit path; `p.msgs` unbounded-send hazard (Pitfall 2) |

### Known Threat Patterns for `shell-out git + bubbletea TUI`

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| **Terminal escape / OSC injection via commit text** | Tampering / Spoofing | Already mitigated at the parse boundary (`log.Sanitize`, Phase 1 ROBUST-03). The TUI must **not** forward git SGR — styling is reconstructed from the sanitized model. Reuse `internal/render`'s SGR constants; never pass through `GraphPrefix` colour |
| **argv flag injection via the search query** | Tampering | `--grep=<q>` / `--author=<q>` / `--` `<path>`; never a bare positional (probe: a bare `--all` *is* a git flag). No shell is ever involved (`exec.CommandContext` with an argv slice) |
| **Regex denial-of-service via `--grep`** | DoS | `--fixed-strings` on every pattern (also the correctness fix — Pitfall 5) |
| **Clipboard data exfiltration via OSC 52** | Information Disclosure | Only the selected commit hash is ever written; no repository content, no `.planning/` text. The hash is already public in the log view |
| **Terminal left in raw mode / alt screen on crash** | DoS (usability) | bubbletea's default panic catcher → `shutdown(true)` → `restoreTerminalState()` (verified). Never `WithoutCatchPanics`. Follower closed via `defer` |
| **Goroutine/fd leak from the follower bridge** | DoS | Start the follower from `Init()`; close it on every exit path; the unbuffered `p.msgs` makes `Send` cancellation-aware, so a dead program unblocks senders |
| **fd exhaustion from a hostile ref layout** | DoS | Inherited from Phase 1's bounded watch set — unchanged, and the TUI must not add watches |

**Residual risk accepted:** OSC 52 delivery is unverifiable from inside the process (Pitfall 3).
Documented as a known limitation with a manual UAT step; not a code defect.

## Sources

### Primary (HIGH confidence — first-party, read this session)

- `charm.land/bubbletea/v2@v2.0.9` (local module cache): `tea.go` (View struct 84-190; `Cmd` 398; `Quit` 563; signals 651-682; `ErrInterrupted` 777; clipboard dispatch 821-822; recovered-panic defer 1034-1041; `Send` 1203-1208; `shutdown`/`restoreTerminalState` 1250-1275; `recoverFromPanic` 1281-1299; killed/exit 1168-1182; `msgs` channel 606); `options.go` (with/without options, `WithWindowSize`, `WithoutCatchPanics` 72-79); `commands.go` (`Every` 102-114, `Tick` 154-164); `cursed_renderer.go` (frame-skip 320-323, `viewEquals` 853-868); `clipboard.go` (`SetClipboard` 28-34); `key.go` (`KeyPressMsg` 191, `KeyMsg` 259); `viewport/keymap.go` (defaults 23-58)
- `charm.land/bubbles/v2@v2.2.1/viewport/viewport.go`: `Model`/`LeftGutterFunc` 52-116, `GutterFunc`/`GutterContext` 118-146, `SetContentLines`/`longestLineWidth` 233-262, `maxXOffset` 310-312, `maxWidth`/gutter subtraction 316-322, `visibleLines` cut 332-365, `setupGutter` 448-461, `EnsureVisible` 471-484, `ScrollDown/Up` 518-542, `SetHorizontalStep` 543-546, `defaultHorizontalStep = 6` (line 16)
- `github.com/charmbracelet/x/ansi@v0.11.7/clipboard.go` (OSC 52 encoding 11-32; `RequestSystemClipboard` 67-70)
- `charm.land/bubbles/v2@v2.2.1`: `help/help.go` (`ShowAll` 78, `ShortSeparator` 80, `New` 93, `ShortHelpView` 128, `FullHelpView` 171); `spinner/spinner.go` (`Line` 28, `Model` 88, `FPS` defaults 30-62); `textinput/textinput.go` (`New` 157, `Prompt` 94, `Placeholder` 95, `CharLimit` 108, `Value` 235, `Focus` 268); `key/key.go` (`NewBinding` 54, `WithKeys` 63, `WithHelp` 70, `Help` 99)
- **Executed probes** (this session, against the pinned versions): viewport gutter-reachability probe at 24×6 with a 4-cell gutter and a 40-cell line — established the `maxXOffset` defect and verified both candidate fixes; git search-semantics probes in a scratch repository (regex vs `--fixed-strings`, `--author`, `--` pathspec, flag-shaped values, `--graph` under a filter)
- In-repo first-party reads: `cmd/efx-next/main.go` (dispatch 34-50, `runLog` 52-159, `runFollow` 171-268); `internal/follow/follow.go` (`Options` 44-47, `EmitFunc` 52, `ErrWatcherDeath` 58, `New` 103-129, `Run` 141-190, `Diagnostics` 202-204, `Close` 207-210, `extractWindow` 288-328); `internal/log/model.go` (Commit 8-20, Window 23-28); `internal/log/window.go` (`Slice` 21-38, `Fingerprint` 49-55, `GuardedExtract` 65-91); `internal/log/parse.go` (`SplitLine` 25-31, `ParseWindow` 43-83); `internal/log/sanitize.go` (`Sanitize` 23-35); `internal/git/log.go` (`gitEnv` 24-30, `Extract` 78-88); `internal/git/format.go` (`LogArgs` 38-51); `internal/git/refs.go`, `internal/git/discover.go` (`Discover` 25-34, `CommonDir` 58-72, `HeadSHAIn` 92-102); `internal/render/text.go` (SGR constants 17-24, `WriteText` 34-47, `relativeAuthorDate` 84-114); `internal/render/color.go` (`ProfileFrom` 32-38); `internal/render/json.go` (`SchemaVersion` 15, envelope 35-75); `test/harness_test.go` (helpers)
- Environment probes: `go env GOMODCACHE`; module-cache listings and `.mod` files; `GOPROXY=off go mod tidy`/`go build` in a scratch module; `git --version`; `/usr/bin/script`, `/usr/bin/expect` presence
- Project artifacts: `.planning/phases/02-live-log-view/02-CONTEXT.md`, `02-UI-SPEC.md`, `.planning/REQUIREMENTS.md`, `.planning/ROADMAP.md`, `.planning/STATE.md`, `.planning/config.json`, `.claude/CLAUDE.md`

### Secondary (MEDIUM confidence — external sources cross-checked against first-party code)

- OSC 52 terminal support matrix and failure modes (WebSearch, verified against `ansi@v0.11.7`'s encoder read first-party): iTerm2/WezTerm/kitty/Alacritty/foot/xterm(configured) support; Windows does not; tmux depends on `set-clipboard`/`allow-passthrough` (default off → silent drop); Screen needs a DCS wrapper; payload limits ~75 KB–1 MiB; base64 line-wrapping breaks some emulators (not applicable here — `StdEncoding` does not wrap)
- `tea.Tick` vs `tea.Every` re-arm pattern and renderer frame-skip rationale (WebSearch, verified against `commands.go:102-164` and `cursed_renderer.go:320-323` read first-party)

### Tertiary (LOW confidence — flagged for validation)

- WebSearch result sets on bubbletea internals referred largely to **v1** module paths
  (`github.com/charmbracelet/bubbletea`). Every v2 claim in this document was therefore
  re-verified against the pinned v2 source rather than accepted from search results. Nothing in the
  recommendations rests on v1-derived search output.

## Metadata

**Confidence breakdown:**
- Standard stack: **HIGH** — every version read from the local module cache (extracted directory + `.zip`), and the offline resolution was executed, not assumed
- Architecture: **HIGH** — the bridge, gutter pinning, renderer frame-skip, panic restore and exit mapping were all read verbatim from the pinned source; the one architectural unknown (the pan arithmetic) was settled by an executed probe
- Pitfalls: **HIGH for the layout/git/lifecycle pitfalls** (each backed by a first-party read or an executed probe); **MEDIUM for OSC 52 environment behaviour** (external sources, not reproducible in-process)
- Search semantics: **HIGH** — probed against git 2.50.1 with a purpose-built repository

**Research date:** 2026-09-13
**Valid until:** ~2026-10-13 for the stack (the Charm v2 line is young and moves fast — re-verify
module versions and the viewport offset arithmetic if more than ~30 days elapse or if any Charm
module is bumped). The git semantics and lifecycle findings are stable.
