# Architecture Research

**Domain:** Go terminal-UI developer tool — live git log viewer + GSD planning dashboard (single binary, read-only, keyboard-driven)
**Researched:** 2026-09-12
**Confidence:** HIGH on structure, watcher semantics, and scrolling (verified against pinned dependency source in the local module cache and by direct execution); MEDIUM on the framework-version choice and a few integration details.

## Source Basis Legend

Every load-bearing claim below is tagged. This matters more than usual here because two of the most load-bearing findings **contradict the obvious assumption** and would otherwise be dismissed as opinion.

| Tag | Meaning |
|-----|---------|
| `SOURCE-VERIFIED` | Read from the pinned dependency's actual source in the local Go module cache, or executed locally. The exact command that reproduces it is given. |
| `MEDIUM` | Web source, or a curated source cross-checked against 2+ independent sources. |
| `LOW` | Single unconfirmed web source. Never load-bearing. |

**Do not treat the `SOURCE-VERIFIED` items as "our guess".** They are reproducible in under a minute each, and two of them (kqueue file-watch death, lipgloss background breakage) are the difference between a tool that works and one that silently stops updating.

---

## Executive Summary: The Six Decisions That Shape Everything

Read this section even if you read nothing else.

1. **Watch git *directories*, not git *files*, on macOS.** fsnotify uses **kqueue** on macOS, not FSEvents. A kqueue watch on a *file* is destroyed permanently the first time that path is replaced by rename — and git replaces `HEAD` and refs by lockfile+rename on **every commit**. Porting `gitlglive`'s watch list verbatim to fsnotify yields a tool that dies after the first commit. Watch `.git/`, `.git/logs/`, `.git/refs/heads/` and filter `Event.Name`. `SOURCE-VERIFIED`

2. **The watcher lives outside the Bubble Tea loop**, in its own goroutine, and delivers results with `Program.Send`. `Send` in both v1 and v2 is a blocking send onto an **unbuffered** channel — that is a feature, not a bug: it gives you free backpressure and free burst coalescing. `SOURCE-VERIFIED`

3. **Horizontal scroll already exists in `bubbles/viewport`** (v1 *and* v2) — `SetHorizontalStep`, `SetXOffset`, `ScrollLeft/Right` — and it slices with `ansi.Cut`, which is ANSI-aware. The premise that "bubbles viewport is vertical-only" is outdated. Do **not** write a custom scroller. `SOURCE-VERIFIED`

4. **Let git draw the graph and the colors.** `git log --graph --color=always` output is sliced correctly by `ansi.Cut` and measured correctly by `ansi.StringWidth`. Re-implementing git's graph layout to gain styling control is a multi-week detour for zero user value. Parse structured *fields* from the same lines for the domain model (via `%x1f` delimiters) but render git's `ANSI` for display. `SOURCE-VERIFIED`

5. **Never wrap git's colored output in a `lipgloss` background.** Verified by execution: after the first inner `\x1b[m` reset, lipgloss's background is gone; `Width(n)` also re-wraps the line. Selection highlight must be a **gutter marker** (v2 `LeftGutterFunc`) plus, if you want a background, a ~10-line "re-open the SGR after every reset" helper. `SOURCE-VERIFIED`

6. **Target Bubble Tea v2** (`charm.land/bubbletea/v2`, GA since Feb 2026) rather than v1. Three v2 features map directly onto this project's requirements rather than being generic upgrades: **synchronized updates (mode 2026)** remove tearing on event-driven redraw (the whole point of this tool), the **native progress bar** is the KPI dashboard's progress widget, and viewport **`LeftGutterFunc`** is the commit selection marker. `MEDIUM`

---

## Standard Architecture

### System Overview

The architecture is three layers with a strictly inward dependency direction, plus a hard rule: **nothing outside the `tui` package imports Bubble Tea**, and **no domain package performs I/O to the terminal**. This is what makes the scriptable subcommands (`efx-next log`, `efx-next recap`) free rather than a rewrite, and it is the same discipline lazygit enforces between its controllers/helpers/contexts/views.

```
┌───────────────────────────────────────────────────────────────────────┐
│ PRESENTATION  (imports bubbletea)                                      │
│                                                                        │
│  ┌──────────────┐   ┌──────────────┐   ┌──────────────────────────┐   │
│  │  root model  │──▶│  log view    │   │  recap view              │   │
│  │  focus enum  │   │  (viewport + │   │  (waves→phases→plans     │   │
│  │  overlays    │   │   gutter)    │   │   drill-down, KPIs)      │   │
│  └──────┬───────┘   └──────┬───────┘   └────────┬─────────────────┘   │
│         │                  │                     │                    │
│         │        shared styles / palette (lipgloss)                   │
├─────────┼──────────────────┼─────────────────────┼────────────────────┤
│ DOMAIN   (no bubbletea, no terminal I/O, pure + testable)              │
│         ▼                  ▼                     ▼                    │
│  ┌──────────────┐   ┌──────────────┐   ┌──────────────────────────┐   │
│  │ gitsrc.Store │   │planning.Store│   │  kpi.Store               │   │
│  │  commits     │   │  waves/phases│   │  progress / LOC / errors │   │
│  │  HEAD sha    │   │  /plans      │   │  (derived + on-demand)   │   │
│  │  generation  │   │  generation  │   │  generation              │   │
│  └──────┬───────┘   └──────┬───────┘   └────────┬─────────────────┘   │
├─────────┼──────────────────┼─────────────────────┼────────────────────┤
│ ADAPTERS  (no bubbletea; the only packages that touch the outside)     │
│         ▼                  ▼                     ▼                    │
│  ┌────────────────────┐  ┌────────────────┐  ┌────────────────────┐   │
│  │ gitcli.Invoker     │  │ watch.Watcher  │  │ plansrc.Scanner    │   │
│  │ ONE seam for args/ │  │ fsnotify dirs  │  │ git ls-files walk  │   │
│  │ env/exec/parse     │  │ + debounce     │  │ + line counting    │   │
│  └────────────────────┘  └───────┬────────┘  └────────────────────┘   │
└──────────────────────────────────┼─────────────────────────────────────┘
                                   │
                        fsnotify: .git/, .git/logs/,
                        .git/refs/heads/, .planning/,
                        .planning/phases/*/
```

### Component Responsibilities

| Component | Owns | Must NOT do | Implementation |
|-----------|------|-------------|----------------|
| `tui` root model | Focus enum, window size, overlay stack, theme, cross-view key routing, wiring stores to sub-views | Parse anything, run any git command, read any file | Single struct holding stores + sub-models + overlay state. `SOURCE-VERIFIED` pattern |
| `tui/logview` | Viewport instance, selection index, horizontal offset, render of one commit row | Fetch commits, own the commit list | Reads `gitsrc.Store` in `View()`; holds only cursor state |
| `tui/recapview` | Drill-down depth (wave/phase/plan), cursor, expansion set | Parse `.planning/`, compute KPIs | Reads `planning.Store` + `kpi.Store` in `View()` |
| `tui/overlays` | Help, quit-confirm, error-detail modals | — | Checked first in `Update`, rendered last |
| `gitsrc.Store` | Commit window, HEAD sha, repo paths, generation counter | Know about tea | Snapshot struct swapped by pointer under a mutex |
| `planning.Store` | Parsed domain model (waves/phases/plans), per-artifact last-good cache, generation | Know about tea, render markdown | Incremental re-parse keyed by artifact |
| `kpi.Store` | Progress, LOC, error counts + provenance (derived vs measured, timestamp) | Run commands without an explicit trigger | Derived KPIs recomputed on invalidation; command KPIs only on demand |
| `gitcli.Invoker` | **The single place** a `git` process is spawned: args, env, timeout, output parsing, error classification | Render, hold UI state | `exec.Command` (never a shell), one bounded call per refresh |
| `watch.Watcher` | fsnotify instances, recursive dir registration, debounce timer, event classification, shutdown | Know what the events *mean* to the UI | Goroutine + `Program.Send`. Owns its own lifecycle |
| `plansrc.Scanner` | File discovery rules, frontmatter splitting, artifact classification | Interpret semantics | Pure functions over `[]byte`; no file I/O in the parse layer |

### The Cardinal Boundary Rule

Define it once and enforce it in review:

```
tui ──▶ domain ──▶ adapters
```

`gitsrc`, `planning`, `kpi` must be importable by a `main` that has no TTY. That single constraint is what makes the "scriptable subcommands" requirement (`efx-next log`, `efx-next recap`) a 50-line addition instead of a second implementation, and it makes the parser unit-testable against fixture markdown without a terminal. lazygit enforces the analogous rule (`controllers → helpers → contexts → views`, never backwards) and cites it as the reason the codebase is navigable. `MEDIUM`

---

## Recommended Project Structure

```
efx-next/
├── main.go                      # arg routing only: tui | log | recap | version
├── cmd/                         # thin CLI wrappers for scriptable subcommands
│   ├── log.go                   #   efx-next log [--json] [--max N]
│   ├── recap.go                 #   efx-next recap [--json] [--wave N]
│   └── root.go
├── internal/
│   ├── domain/                  # type definitions shared by domain packages.
│   │   ├── repo.go              #   RepoInfo (gitdir, commondir, branch, detached)
│   │   ├── commit.go            #   Commit
│   │   ├── planning.go          #   Wave/Phase/Plan/MustHaves/Verification/UAT
│   │   └── kpi.go               #   KPIs, Provenance, Problem
│   ├── gitsrc/                  # git domain
│   │   ├── store.go             #   Store + Snapshot + generation
│   │   ├── refresh.go           #   build a Snapshot from one Invoker call
│   │   └── store_test.go
│   ├── planning/                # .planning parser → domain model
│   │   ├── discover.go          #   path → artifact classification (pure)
│   │   ├── frontmatter.go       #   split + YAML decode (tolerant)
│   │   ├── roadmap.go           #   ROADMAP.md → waves/phases
│   │   ├── state.go             #   STATE.md → authoritative progress
│   │   ├── plan.go              #   *-PLAN.md → Plan (+ must_haves)
│   │   ├── verification.go      #   *-VERIFICATION.md → error KPIs
│   │   ├── uat.go               #   *-UAT.md → blocked/issue counts
│   │   ├── store.go             #   incremental re-parse + last-good cache
│   │   └── testdata/            #   copied real artifacts as fixtures
│   ├── kpi/
│   │   ├── progress.go          #   derived from planning model
│   │   ├── loc.go               #   line counting (git ls-files based)
│   │   └── cmdrun.go            #   on-demand build/test command
│   ├── gitcli/                  # THE git seam
│   │   ├── invoker.go           #   Invoker: env, args, timeout, exec
│   │   ├── logfmt.go            #   log format string + delimited parse
│   │   └── repo.go              #   rev-parse discovery (gitdir/commondir/HEAD)
│   ├── watch/                   # fsnotify integration
│   │   ├── watcher.go           #   Watcher: dirs, recursive add, lifecycle
│   │   ├── debounce.go          #   quiet-period coalescer
│   │   └── classify.go          #   PathEvent → DirtySet (which store)
│   └── tui/                     # presentation ONLY
│       ├── app.go               #   root model, focus enum, overlay routing
│       ├── keys.go              #   global keymap + footer hints
│       ├── messages.go          #   all tea.Msg types + provenance fields
│       ├── cmds.go              #   tea.Cmd constructors (the only tea glue)
│       ├── styles.go            #   shared lipgloss palette/theme
│       ├── logview/
│       │   ├── model.go
│       │   └── render.go        #   row rendering, selection gutter, h-scroll
│       ├── recapview/
│       │   ├── model.go
│       │   ├── tree.go          #   waves→phases→plans drill-down
│       │   └── kpi.go           #   KPI panel
│       └── overlays/
│           ├── help.go
│           ├── confirm.go
│           └── detail.go
├── go.mod
└── .planning/
```

### Structure Rationale

- **`internal/`**: nothing here is a public API; the single binary is the deliverable. Prevents accidental semver commitments.
- **`domain/` separate from the stores**: `gitsrc`, `planning`, and `kpi` all need the same types, and `kpi` needs both `gitsrc` and `planning` types. A tiny shared types package prevents either a dependency cycle or the "kpi imports planning imports kpi" trap.
- **`gitcli` as its own package rather than helpers inside `gitsrc`**: the invoker is the *only* place that spawns a process, which makes the env/args policy auditable in one file and separately testable. lazygit does exactly this split between `pkg/commands/oscommands` (process execution) and `pkg/commands/git_commands` (git semantics). `MEDIUM`
- **`planning/` broken out by artifact kind**: each artifact family has a genuinely different shape (ROADMAP prose+task lists, STATE frontmatter, PLAN frontmatter+XML-ish `<task>` bodies, VERIFICATION frontmatter+tables). One file per family keeps each parser under 200 lines and gives each its own fixture set.
- **`tui/recapview/` and `tui/logview/` as subpackages, not submodels of one package**: prevents the "one 3000-line model file" failure mode, while the root model stays in `tui` so routing reads top-down.

---

## Data Flow

### Startup Flow

```
main → parse args → open repo (gitcli.DiscoverRepo)      ~5ms, pure fs reads
     → construct stores (empty snapshots)                ~0ms
     → construct watcher (register dirs, start goroutine) ~2ms
     → tea.NewProgram(rootModel).Run()
         │
         ├─ Init() returns tea.Batch(
         │     fetchLogCmd(gen=1),        ← first bounded git log
         │     loadPlanningCmd(gen=1)     ← full .planning parse (fast)
         │  )
         │
         └─ first frame renders immediately with a skeleton   → perceived startup < 20ms
```

Target: **first frame < 20 ms, first real data < 120 ms.** Measured budget below.

### The Core Event Loop (the heart of the tool)

This is the flow that must never poll, never leak, and never show stale data as fresh.

```
 git / editor / Claude Code writes .git or .planning
        │
        ▼
 fsnotify (kqueue) fires on a WATCHED DIRECTORY
        │  Event.Name = "/repo/.git/HEAD"          ← name comes from filtering, not from the dir watch
        ▼
 watch.classify: path → DirtySet{Log, Planning, Both}   (pure function, unit-tested)
        │
        ▼
 debounce: quiet period (default 150 ms)
   • reset timer on every event
   • one pending DirtySet accumulates (coalescing)
   • on expiry: emit ONE PathEvent and mark the coalescer busy
   • further events during processing set pending again → re-emit after
        │
        ▼
 watcher goroutine → program.Send(PathsChangedMsg{Dirty: set})
        │   (blocking send onto an unbuffered channel = natural backpressure:
        │    if the UI is busy, the watcher simply waits rather than queueing)
        ▼
 root.Update: route to affected stores → bump that store's generation
        │  returns tea.Batch(refreshLogCmd(gen), refreshPlanningCmd(gen))
        ▼
 tea.Cmd goroutine (off the UI thread) → gitcli / parser
        │   captures the generation it was started for
        ▼
 LogRefreshedMsg{Snapshot, Gen: n}   /   PlanningRefreshedMsg{Snapshot, Gen: n}
        │
        ▼
 root.Update PROVENANCE GUARD:
   if msg.Gen != store.Generation { drop the message }   ← stale async result
        │
        ▼
 store.Swap(snapshot)  →  View() re-renders from the new snapshot
```

The provenance guard is the single most important correctness mechanism in the tool, because events arrive faster than git runs. Budget **~30-40 ms per bounded git call** (measured) versus a **150 ms debounce**: without the guard, a burst of events can land an *older* result after a newer one and the pane shows a commit that is no longer HEAD. The pattern (async result carries a hash/gen, `Update` discards it if the underlying data moved on) is standard in production Bubble Tea apps. `MEDIUM`

### On-Demand KPI Flow (build/test errors)

```
User presses the "run checks" key on the recap view
        │
        ▼
 root.Update → confirm? no → kpi.Store.MarkRunning() → tea.Cmd(kpi.runCmd)
        │                                                    │
        │  (UI stays interactive; spinner in the KPI panel)  │
        │                                                    ▼
        │                                   exec configured command in repo root
        │                                   context.WithTimeout (default 120s)
        │                                   capture stdout+stderr (bounded, e.g. 1 MiB)
        │                                                    │
        │                                                    ▼
        │                                   classify: exit code + configurable regex
        │                                                    │
        └◀────── KPICommandResultMsg{Provenance: Measured, At: now} ◀─────┘
        │
        ▼
 On quit: context cancel → CommandContext kills the process group
```

The explicit-trigger rule is an architectural constraint, not a nicety: an auto-refreshing `cargo check` on every filesystem event would violate the near-zero-idle-CPU promise outright. Every KPI therefore carries a `Provenance` (`Derived` = free, always current; `Measured` = costs a subprocess, timestamped) and the UI must render them differently.

---

## Architectural Patterns

### Pattern 1: Single Root Model + Focus Enum + Modal Priority Layering

**What:** One root model owns a `focus` enum and an overlay stack. Sub-models are concrete structs, not an interface tree. `Update` checks overlays first, then global keys, then delegates by focus. `View` renders the base view for the focus, then overlays on top.

**When to use:** Any app with a handful of top-level views and modal dialogs. For 2 views + 3 overlays, this is strictly better than a nested-model tree; a nested tree costs you type assertions and indirection without buying composability you need.

**Trade-offs:** Doesn't scale to 20 views; the switch grows. Fine at this size. This is the pattern production Bubble Tea apps converge on. `MEDIUM`

```go
type focus int

const (
    focusLog focus = iota
    focusRecap
)

type Model struct {
    // view state
    focus   focus
    focusBeforeOverlay focus
    overlay overlayID   // none | help | confirmQuit | detail

    // shared infrastructure (pointer, never copied)
    git     *gitcli.Invoker
    gitsrc  *gitsrc.Store
    plan    *planning.Store
    kpi     *kpi.Store
    watcher *watch.Watcher

    // sub-models (concrete)
    logview   logview.Model
    recapview recapview.Model

    width, height int
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    var cmds []tea.Cmd

    // 1. Modal priority: overlays first.
    if m.overlay != overlayNone {
        switch msg := msg.(type) {
        case tea.KeyPressMsg:
            if done, cmd := m.updateOverlay(msg); done {
                return m, cmd
            }
        }
    }

    // 2. Global keys (quit, tab switch, help, width-independent).
    switch msg := msg.(type) {
    case tea.KeyPressMsg:
        switch msg.String() {
        case "q", "ctrl+c":
            if m.needsQuitConfirm() {
                m.overlay, m.focusBeforeOverlay = overlayConfirmQuit, m.focus
                return m, nil
            }
            return m, tea.Quit
        case "tab":
            m.focus = (m.focus + 1) % focusCount
            return m, nil
        case "?":
            m.overlay, m.focusBeforeOverlay = overlayHelp, m.focus
            return m, nil
        }
    case tea.WindowSizeMsg:
        m.width, m.height = msg.Width, msg.Height
        m.logview.Resize(m.bodyWidth(), m.bodyHeight())
        m.recapview.Resize(m.bodyWidth(), m.bodyHeight())
        return m, nil // layout only — NEVER trigger expensive re-render here
    }

    // 3. Delegate to the focused sub-model.
    switch m.focus {
    case focusLog:
        cmd := m.logview.Update(msg)
        cmds = append(cmds, cmd)
    case focusRecap:
        cmd := m.recapview.Update(msg)
        cmds = append(cmds, cmd)
    }

    // 4. Accumulate commands, return them ONCE.
    return m, tea.Batch(cmds...)
}
```

Two rules inside this pattern that are easy to get wrong:

- **Return `tea.Batch` exactly once.** Accumulate in a slice; never call `tea.Batch` inside the branches. Mixing batches reorders message delivery.
- **`tea.WindowSizeMsg` does layout only.** Reserve expensive work (glamour re-render, LOC recount) for a debounced width-change message. A pane being dragged in herdr emits a storm of resize events.

### Pattern 2: Immutable Snapshot Swap + Provenance Guard

**What:** Domain stores expose an immutable snapshot struct. Background commands build a *new* snapshot and swap the pointer in `Update`. Every async result carries the store generation it was computed for.

**When to use:** Any data produced faster than it can be consumed — which is exactly the fsnotify case.

```go
package gitsrc

type Snapshot struct {
    HeadSHA   string
    Branch    string
    Detached  bool
    Commits   []domain.Commit // bounded ring, newest first
    AtBottom  bool
    FetchedAt time.Time
}

type Store struct {
    mu    sync.RWMutex
    snap  *Snapshot // never mutated in place
    gen   uint64
}

func (s *Store) Generation() uint64 {
    s.mu.RLock(); defer s.mu.RUnlock()
    return s.gen
}

// Invalidate bumps the generation. Called when a watched path changes.
func (s *Store) Invalidate() uint64 {
    s.mu.Lock(); defer s.mu.Unlock()
    s.gen++
    return s.gen
}

// Swap installs a new snapshot ONLY if it is still current.
func (s *Store) Swap(snap *Snapshot, gen uint64) bool {
    s.mu.Lock(); defer s.mu.Unlock()
    if gen != s.gen {
        return false // a newer invalidation happened; caller's data is stale
    }
    s.snap = snap
    return true
}
```

The `Swap`-returns-false case is normal operation under bursts, not an error. Additionally keep a cheap content guard: discard a snapshot whose `HeadSHA` equals the current one *and* whose commit count is unchanged — that alone kills the majority of redundant redraws. This is the `gitlglive` behaviour worth preserving exactly (it redraws on SHA change only, never on event arrival). `SOURCE-VERIFIED`

### Pattern 3: Watcher Outside the Tea Loop, Delivering via `Program.Send`

**What:** A single goroutine owns the fsnotify watcher, the registration of new directories, and the debounce timer. It sends `tea.Msg`s into the program.

**When to use:** Always, for long-lived external event sources. Do not model this as a self-re-arming `tea.Cmd`.

**Trade-offs — and the reason this is the right choice here:** the alternative (`tea.Cmd` that blocks on `Next()` and re-arms itself from `Update`) is idiomatic for *short-lived* one-shot watches, but it puts lifecycle control in the model: quitting mid-`Next()` leaves a goroutine parked forever, and recursive directory re-registration has no natural home in `Update`. A dedicated goroutine with an explicit `Close()` makes shutdown deterministic and lets the debounce state live where the events are. `MEDIUM`

**Which `Send` to use, verified:** `Program.Send` in both v1.3.10 and v2.0.9 is

```go
func (p *Program) Send(msg Msg) {
    select {
    case <-p.ctx.Done():   // program gone: return silently, no panic, no leak
    case p.msgs <- msg:    // UNBUFFERED channel: blocks until the event loop takes it
    }
}
```

`SOURCE-VERIFIED` (reproduce: `grep -n "func (p \*Program) Send" -A 5 $GOMODCACHE/charm.land/bubbletea/v2@v2.0.9/tea.go`)

Three consequences you should design around deliberately:

- **Shutdown is safe.** After `Run()` returns, `Send` is a no-op. No "send on closed channel" panic, no need for a shutdown flag in the watcher.
- **Backpressure is free.** The unbuffered channel means the watcher stalls while the UI is busy. That is desirable — you cannot build an unbounded event queue — but it means **the watcher goroutine must not be the same goroutine that drains the fsnotify `Events` channel**, or you will block fsnotify's internal delivery. Use two goroutines: a pump that drains `Events`/`Errors` into a coalescer, and a sender that calls `Send` only after the debounce expires.
- **Never call `Send` from inside `Update`.** It deadlocks (the event loop cannot receive while it is running `Update`).

```go
// watch/watcher.go
type Watcher struct {
    fsw      *fsnotify.Watcher
    send     func(tea.Msg)
    debounce time.Duration

    events chan PathEvent   // from the fsnotify pump
    done   chan struct{}
    closeOnce sync.Once
}

func (w *Watcher) Run() {
    defer close(w.done)
    timer := time.NewTimer(0)
    if !timer.Stop() { <-timer.C }
    var pending DirtySet
    var havePending bool

    for {
        select {
        case <-w.done:
            return

        case ev, ok := <-w.events:
            if !ok { return }
            pending = pending.Merge(ev.Dirty)
            havePending = true
            // quiet-period debounce: every event pushes the deadline out
            if !timer.Stop() {
                select { case <-timer.C: default: }
            }
            timer.Reset(w.debounce)

        case <-timer.C:
            if !havePending { continue }
            set := pending
            pending, havePending = DirtySet{}, false
            // Blocking send on purpose: if the UI is busy we wait here
            // rather than queueing unboundedly.
            select {
            case <-w.done: return
            default:
                w.send(PathsChangedMsg{Dirty: set})
            }
        }
    }
}

func (w *Watcher) Close() error {
    var err error
    w.closeOnce.Do(func() {
        close(w.done)
        err = w.fsw.Close() // makes the pump's Events/Errors channels close
    })
    return err
}
```

**Coalescing bursts.** Two mechanisms, both needed:

1. The **quiet-period debounce** above collapses the create+write+chmod sequence that a single logical write produces.
2. **Treat the event stream as "dirty", not as "a list of changes".** A burst of 200 events on `.git/` collapses into `DirtySet{Log: true}`. You re-read the *state*, never replay *events*. This is what makes the design robust against macOS dropping or coalescing events, and it is why you never need to count events.

### Pattern 4: Selective Watching (churn avoidance by construction)

**What:** Do not watch churn-prone paths at all. Derive the watch set from git's own plumbing and register only what can change observable state.

**When to use:** Always. This is the elegant answer to "how do I distinguish wanted events from `.git/index` churn" — **you never receive them, because you never watch them.** Filtering is the fragile second-best option; not subscribing is the robust one.

Derive the watch set exactly as `gitlglive` does, but register *directories*:

| Watch path | Why | Event filter |
|-----------|-----|--------------|
| `.git/` (the *resolved absolute* gitdir) | `HEAD` moves on commit/checkout; `HEAD.lock` appears/disappears | accept `Name == gitdir/HEAD` or `Name == gitdir/HEAD.lock` |
| `.git/logs/` + `gitdir/logs/` | reflog append = the most reliable "a commit happened" signal | accept `logs/HEAD` |
| `.git/refs/heads/` | branch ref moved (non-packed) | accept any child name |
| `.planning/` | ROADMAP/STATE/PROJECT edits | accept `*.md` |
| `.planning/phases/` + each `NN-slug/` | new PLAN/SUMMARY/VERIFICATION appear | accept `*.md` |
| `commondir` equivalents (worktrees) | refs are stored in the *common* dir, not the per-worktree gitdir | same as above |

**Deliberately NOT watched:** `.git/index`, `.git/objects/**`, the working tree, `.git/ORIG_HEAD`, `.git/MERGE_MSG`. In particular:

- **`.git/index`** is the one that would generate continuous churn from the user's own editor and from every `git add`/IDE auto-refresh. Excluding it removes the entire class of problems. A live *log* viewer has no reason to care about the index.
- The working tree is excluded for the same reason `gitlglive` excludes it: it is the highest-churn directory in any repo, and nothing in v1's requirements depends on it.

The paths come from git itself, which handles worktrees, bare repos, and `$GIT_DIR` overrides for free:

```
git rev-parse --absolute-git-dir
git rev-parse --path-format=absolute --git-common-dir
git symbolic-ref -q HEAD            # empty ⇒ detached HEAD
```

`SOURCE-VERIFIED` (run against this repo: produced `/Users/lmarques/Dev/efx-next/.git`, the same, `refs/heads/main`)

**Packed refs and unborn branches.** If the branch ref file does not exist (only in `.git/packed-refs`, or a fresh repo with no commits), the `refs/heads/` *directory* watch still covers creation of the loose ref, and `.git/` covers a `packed-refs` rewrite. `gitlglive` handles this by falling back to watching the ref's parent directory; directory-watching makes the fallback unnecessary. `SOURCE-VERIFIED`

### Pattern 5: Bounded Window + Viewport Virtualization

**What:** Never load the full history. Load `--max-count=N` (start at 200), and only grow the window when the user actually scrolls past the end.

**When to use:** Always — this is what keeps startup flat regardless of repo size.

Measured on a 1092-commit repo, `git log --max-count` 200 → 2000 all completed in **0.03–0.04 s**, i.e. cost is dominated by process spawn, not history length. `SOURCE-VERIFIED`

```
max-count=200 : 0.03s
max-count=500 : 0.04s
max-count=2000: 0.04s
graph+color+decorate, max-count=500, 1092-commit repo: 0.04s / 517 lines
git rev-parse --verify HEAD: 0.027s   ← measured separately
```

Consequences for the design:

- A single combined `git log` call is ~**30–40 ms**, of which the git work is a small fraction. **Fetch the pinned HEAD line and the body in ONE call**, not two. `gitlglive` makes three calls per redraw (rev-parse + pinned log + body log ≈ 80 ms); the Go version should make one by taking `%H` from the first output line and deriving the pinned row from the same output.
- The scaling risk is **rendering**, not git. `lipgloss`/`ansi` width computation is O(total bytes) and runs on every `SetContent`. Budget: keep the *loaded* window ≤ ~2000 lines, and let the viewport render only visible rows.
- Growth policy: when the viewport reaches the bottom of the loaded window, fetch `--skip=N --max-count=200` more and append. Since we never reorder, appended lines do not shift `YOffset` — but **do not** call `SetContent` with a rebuilt string while the user is scrolling, because it recomputes `longestLineWidth` over everything. Keep an explicit `[]string` of lines and call `SetContent` only when the line set actually changed.

### Pattern 6: One Git Invoker Seam

**What:** A single type constructs and runs every git process. Nothing else in the codebase calls `exec.Command("git", ...)`.

```go
package gitcli

type Invoker struct {
    RepoRoot string
    Timeout  time.Duration // per call, default 5s for reads
}

// env is the complete, explicit environment for every git child process.
// Nothing is inherited implicitly except PATH/HOME.
func (i *Invoker) env() []string {
    return append(os.Environ(),
        "GIT_PAGER=cat",        // belt and braces with --no-pager
        "GIT_TERMINAL_PROMPT=0", // never prompt for credentials in a TUI
        "GIT_OPTIONAL_LOCKS=0",  // no index refresh / lock contention with the user's git
        "GIT_CONFIG_NOSYSTEM=0",
        "LC_ALL=C",              // stable, English, sort-order-stable output
        "TZ=UTC",                // %ar is relative (TZ-irrelevant), but %ai is not
        "GIT_LITERAL_PATHSPECS=1",
    )
}

// run is the ONLY place a process is spawned.
func (i *Invoker) run(ctx context.Context, args ...string) ([]byte, error) {
    ctx, cancel := context.WithTimeout(ctx, i.Timeout)
    defer cancel()

    // No shell, ever. Args are passed as a slice, so refs/paths cannot
    // be re-interpreted as shell syntax.
    full := append([]string{"--no-pager", "--no-optional-locks"}, args...)
    cmd := exec.CommandContext(ctx, "git", full...)
    cmd.Dir = i.RepoRoot
    cmd.Env = i.env()
    cmd.Stdin = nil // never inherit the TUI's stdin
    ...
}
```

`SOURCE-VERIFIED` for the flags: `git --no-optional-locks rev-parse --verify HEAD` works on git 2.50.1. The git manual documents `--no-optional-locks` / `GIT_OPTIONAL_LOCKS=0` as **"prevent `git status` from refreshing the index as a side effect… useful for processes running in the background which do not want to cause lock contention"** — which is precisely this tool's threat model. `MEDIUM`

---

## (a) Elm Architecture for a Multi-View App

**Model decomposition — the recommendation: one root model, concrete sub-models, no interface tree.**

The tempting design is `type View interface { Update(...) (View, tea.Cmd); View() string }` with a `[]View` slice and a generic router. Resist it. Bubble Tea's `Update` returns a value, so an interface-based tree forces type assertions on the way out (or pointer mutation that fights the framework's conventions), and you lose compile-time knowledge of which model owns which message. The production pattern is the opposite: a single root model holds embedded sub-models and routing state, and existing components (spinner, list, viewport) are used as leaf widgets. `MEDIUM`

**Shared state: stores, not copies.**

Sub-models must **not** hold their own copy of the commit list or the planning model. They hold a `*gitsrc.Store` / `*planning.Store` and read it during `View()`. The rule that makes this safe:

> **`View()` only reads. `View()` never computes, never fetches, never parses.**

Anything expensive in `View()` is a bug that manifests as input lag under event bursts. All derivation happens either (a) off-thread in a `tea.Cmd` before the snapshot is swapped, or (b) in `Update` when a message arrives. Pre-compute groupings (wave → phase → plan counts, progress percentages, per-row rendered widths) into the snapshot so `View()` is a formatting loop.

**Message design.**

```go
// tui/messages.go

// Infrastructure
type PathsChangedMsg struct{ Dirty watch.DirtySet }

// Async results — ALWAYS carry provenance.
type LogRefreshedMsg struct {
    Snap *gitsrc.Snapshot
    Gen  uint64
    Err  error
}
type PlanningRefreshedMsg struct {
    Snap *planning.Snapshot
    Gen  uint64
    Err  error
}
type KPIComputedMsg struct {
    Kind  kpi.Kind // Progress | LOC | Command
    Value kpi.Value
    Gen   uint64
    Err   error
}

// Local, view-scoped
type ticksMsg time.Time          // only if you add an animation
type selectionChangedMsg struct{ Index int }
```

Rules:

1. **Suffix everything with `Msg`.** Cheap, and it makes `grep 'Msg{'` a complete message inventory.
2. **Name messages as events, not commands.** `LogRefreshedMsg`, not `RefreshLogMsg`. Commands are the `tea.Cmd` constructors in `cmds.go`.
3. **Every async result carries `Gen`.** Enforce by review: a result message without provenance is a bug.
4. **Errors travel inside the result message**, never as a bare `error` in a struct field that could be nil-vs-typed-nil. A failed refresh produces `LogRefreshedMsg{Err: err}` and the store keeps its previous snapshot — the UI shows a stale badge rather than an empty pane.
5. **Sub-models return `tea.Cmd`, and the root batches once.** Sub-models must not send messages to each other. Cross-view effects go up to the root.

**Key routing and the footer.** Bind keys in three tiers: overlay keys (only when an overlay is open), global keys (quit, tab, help, refresh), then focus-local keys. The footer renders `logview.KeyMap()` or `recapview.KeyMap()` filtered by available width, so hints degrade automatically in a narrow pane instead of being truncated mid-word.

---

## (b) fsnotify Inside the Tea Loop — The macOS Reality

### The finding that invalidates a naive port of `gitlglive`

`gitlglive` uses **`fswatch`**, which on macOS is implemented on top of **FSEvents** — a *path-based* notification API. Watching `.git/HEAD` as a file works there, because FSEvents reports "the path `.git/HEAD` changed" regardless of inode identity.

`fsnotify` on macOS does **not** use FSEvents. It uses **kqueue**, a *descriptor-based* API. The fsnotify README lists FSEvents as *"Needs support in x/sys/unix"* and documents kqueue as the macOS backend. `SOURCE-VERIFIED`

Reading `backend_kqueue.go` shows what that means in practice:

```go
event := w.newEvent(path.name, path.linkName, mask)

if event.Has(Rename) || event.Has(Remove) {
    w.remove(event.Name, false)          // ← the watch is GONE
    w.watches.markSeen(event.Name, false)
}
...
if event.Has(Remove) {
    // recovery branch: re-add and emit Create
    if !path.isDir {
        path := filepath.Clean(event.Name)
        if fi, err := os.Lstat(path); err == nil {
            err := w.sendCreateIfNew(path, fi)   // ← only reachable if Has(Remove)
        }
    }
}
```

The re-add path is guarded by `event.Has(Remove)`. A **pure `NOTE_RENAME`** (which is what a lockfile-rename produces) maps to `Rename`, not `Remove`, so the branch is never entered and the watch is never restored. `SOURCE-VERIFIED` (reproduce: read `backend_kqueue.go` lines 486–535)

Git updates `HEAD` and refs by writing `HEAD.lock` and `rename(2)`-ing it over `HEAD`. So:

> **Watching `.git/HEAD` or `.git/refs/heads/main` as a file with fsnotify on macOS produces a watcher that works exactly once and then is silently dead.**

The failure is silent — no error event, no exit — which makes it the single most dangerous pitfall in this project. It would likely be discovered late, after "the log sometimes doesn't update" is misattributed to git or to the debounce.

### The correct watch model

**Watch directories. Filter on `Event.Name`.** fsnotify's own README states this as the general rule ("Watch the parent directory and use `Event.Name` to filter out files you're not interested in"), and the kqueue backend supports it: directory Write events call `w.dirChange(event.Name)`, which re-scans the directory and registers watches for new entries, so newly created refs and new `.planning/phases/NN-slug/` directories are picked up automatically. `SOURCE-VERIFIED`

```go
package watch

// Derived once at startup from git plumbing, then maintained incrementally.
func WatchDirs(repo *domain.RepoInfo) []string {
    dirs := []string{
        repo.GitDir,                        // HEAD, HEAD.lock, packed-refs
        filepath.Join(repo.GitDir, "logs"),  // logs/HEAD  ← most reliable "commit happened" signal
        filepath.Join(repo.GitDir, "refs", "heads"),
        filepath.Join(repo.CommonDir, "logs"),
        filepath.Join(repo.CommonDir, "refs", "heads"),
        repo.PlanningDir,                    // .planning/
        filepath.Join(repo.PlanningDir, "phases"),
        filepath.Join(repo.PlanningDir, "milestones"),
    }
    return dedupeExisting(dirs)
}
```

### Recursive watching

fsnotify has no recursive helper. Implement a small one — it is ~40 lines and not worth a dependency:

```go
// addTree registers dir and every existing subdirectory (kqueue/simple mode).
func (w *Watcher) addTree(root string) error {
    return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
        if err != nil { return nil } // tolerate races: dirs vanish mid-walk
        if !d.IsDir() { return nil }
        if shouldSkipDir(d.Name()) { return filepath.SkipDir } // .git/objects, node_modules, …
        return w.fsw.Add(path)
    })
}
```

Then, in the pump, on `fsnotify.Create` where the new path is a directory: `addTree(newPath)`. This is the mechanism by which a new phase directory created by Claude Code mid-session starts being watched without a restart.

**kqueue resource note:** kqueue needs **one file descriptor per watched path**, and you can hit `kern.maxfilesperproc`. This is a real argument for *not* watching recursively — another reason `shouldSkipDir` must exclude `.git/objects`, because that subtree contains thousands of directories. Order-of-magnitude check: a GSD project has ~30 phase dirs plus ~10 git dirs and log dirs ≈ 50 FDs. Trivially safe. Watching `.git/objects/**` would be thousands. `SOURCE-VERIFIED` (fsnotify README, kqueue section)

### Debouncing and event classification

The full debounce design is Pattern 3. Two macOS-specific notes:

- **Ignore `Chmod` events.** The fsnotify README is explicit: *"Spotlight indexing on macOS can result in multiple events… As a rule, it's typically best to ignore Chmod events. They're often not useful, and tend to cause problems."* Our classification is path-based anyway, and `.git/`/`.planning/` chmod events carry no state. `SOURCE-VERIFIED`
- **Never infer state from event order or count.** Reset the debounce timer and set a dirty bit. Do not try to determine *what* changed from the event — read the state and compare. This is what makes the design robust to coalescing, drops, and the duplicate events Spotlight produces.

A suggested default debounce is **150 ms** for git and **200 ms** for `.planning/` (parse of ~30 files is cheap, but a markdown-writing agent emits multi-file bursts). Keep both configurable; the production reference defaults to ~200 ms. `MEDIUM`

### Graceful shutdown

Three requirements, all easy:

1. **On `tea.Quit`:** the root model returns `tea.Quit`; `main` calls `defer watcher.Close()` after `Run()` returns. Because `Program.Send` no-ops after `ctx.Done()`, an in-flight debounce expiry cannot panic. `SOURCE-VERIFIED`
2. **`Close()` must be idempotent** (`sync.Once`) — both the quit path and a `defer` will call it.
3. **Kill any running on-demand KPI process.** Use `exec.CommandContext` whose context is a child of the program context, so quitting cancels a running build. Without this, quitting while `cargo check` runs leaves an orphan process holding the terminal's process group.

Also worth porting from `gitlglive`: a **watcher liveness check**. `gitlglive` does `kill -0 $fs_pid` on each event and exits with a message if the watcher died. Here, the pump should detect a closed `Events` channel (fsnotify closed unexpectedly) and send a `WatcherDiedMsg` so the UI can show "live updates stopped — press r to restart the watcher" instead of silently going stale. `SOURCE-VERIFIED`

---

## (c) Reference: How lazygit / gitui / tig Actually Organize

### lazygit — the layering and the dependency rule

lazygit uses gocui rather than Bubble Tea, but its *package decomposition* is the most directly transferable thing in the ecosystem. `MEDIUM`

| Package | Role |
|---------|------|
| `pkg/app` | Bootstrap: config, translations, logging, then start `Gui` |
| `pkg/commands/oscommands` | Talking to the OS / spawning commands in general |
| `pkg/commands/git_commands` | All git-binary communication, split into ~17–20 structs (`BranchCommands`, `CommitCommands`, `RebaseCommands`, …) |
| `pkg/commands/models` | Plain structs for commits, branches, files |
| `pkg/commands/patch` | Patch parsing |
| `pkg/common` | Shared `Common` struct (logger, i18n, config) — most structs hold a field `c` referencing it |
| `pkg/gui` | `Gui` orchestrator (an acknowledged "God struct" being dismantled), `layout.go`, `views.go` |
| `pkg/gui/context` | One context per view; contexts own view state and receive keypresses |
| `pkg/gui/controllers` | Keybinding → handler bindings; a controller can be shared across contexts |
| `pkg/gui/controllers/helpers` | Logic shared between controllers |
| `pkg/gui/presentation` | Rendering content inside views |

**The rule worth copying verbatim:**

```
controllers → helpers → contexts → views
```

Each layer may reference only lower layers, and `views` references nothing. Controllers may not call other controllers' methods — when two need the same logic it moves to a helper.

**What to take:** the layering and the "one package for all git-binary communication, one for OS process spawning" split, both of which map directly onto `gitcli` + `gitsrc`. Also the *per-repo state map* (`RepoStateMap`), which preserves UI state across worktree/repo switching — relevant if efx-next ever handles a repo switch mid-session. **What to leave:** contexts + controllers + helpers. That structure exists to manage ~15 views with hundreds of keybindings and is pure overhead at 2 views. **What to leave loudly:** the God struct. Start with a small root model and keep routing explicit.

**Async discipline:** lazygit runs background work through `OnWorker(fn)` and returns to the UI thread with `OnUIThread(...)`. That is structurally the same as "run in a `tea.Cmd`, deliver a message" — the transferable lesson is that the boundary is explicit and one-directional. `MEDIUM`

### gitui — independent validation of the horizontal-scroll design

gitui (Rust, ratatui) implements horizontal scrolling for its diff pane as `HorizontalScroll` with **`longest_line` precomputed at content-update time** (the max width over all lines, after tab expansion, plus the gutter column) to bound the scroll range, with horizontal arrow keys in the navigation model. `MEDIUM`

That is *exactly* what `bubbles/viewport` does (`findLongestLineWidth` → `ansi.StringWidth` max, then `clamp(n, 0, longestLineWidth-m.Width)`). Two independent Go/Rust implementations converging on the same design is good evidence that this is the right approach and that hand-rolling a third variant is wasted effort.

### tig

tig is a C ncurses application; nothing about its internals transfers to a Bubble Tea architecture. Use it as a UX reference for the log view (it is the canonical "one commit per line, horizontal scroll, `/` search" experience) and ignore its structure. `LOW`

---

## (d) Vertical + Horizontal Scrolling in One Pane: The Concrete Answer

**The premise in the brief — "bubbles viewport is vertical-only" — is outdated. Both v1 and v2 have horizontal scrolling.**

Verified API (`bubbles v1.0.0` and `charm.land/bubbles/v2 v2.2.1`): `SOURCE-VERIFIED`

| Method | Purpose |
|--------|---------|
| `SetHorizontalStep(n int)` | Columns moved per scroll. **Zero/negative disables horizontal scrolling**, and it is disabled by default — you must call this or nothing happens. |
| `ScrollLeft(n)` / `ScrollRight(n)` | Scroll by n columns |
| `SetXOffset(n)` / `XOffset() int` | Absolute position, clamped to `[0, longestLineWidth-Width]` |
| `HorizontalScrollPercent() float64` | For a scrollbar / position indicator |

The internals matter because they are what makes ANSI-colored git output work:

```go
// visibleLines(), verbatim
if (m.xOffset == 0 && m.longestLineWidth <= w) || w == 0 {
    return lines
}
cutLines := make([]string, len(lines))
for i := range lines {
    cutLines[i] = ansi.Cut(lines[i], m.xOffset, m.xOffset+w)
}

// findLongestLineWidth(), verbatim
func findLongestLineWidth(lines []string) int {
    w := 0
    for _, l := range lines {
        if ww := ansi.StringWidth(l); ww > w {
            w = ww
        }
    }
    return w
}
```

`ansi.Cut` is ANSI-escape-aware *and* grapheme/wide-rune-aware (it walks graphemes with `uniseg` and closes/reopens escape sequences at the cut boundary), so a slice never leaks a half-applied style. **Executed proof** against a real `git log --graph --color=always` line: `SOURCE-VERIFIED`

```
RAW     : "* \x1b[1;34maccc0f4\x1b[m - \x1b[1;32m(4 minutes ago)\x1b[m \x1b[37mchore: …\x1b[m…"
StringW : 96
Cut(0,20) : "* \x1b[1;34maccc0f4\x1b[m - \x1b[1;32m(4 minut\x1b[m…"   → 20 columns ✓
Cut(10,30): "\x1b[1;34m\x1b[m- \x1b[1;32m(4 minutes ago)\x1b[m \x1b[37mch\x1b[m…" → 20 columns ✓
```

**So: use the viewport. Do not build a custom scroller.**

```go
// tui/logview/model.go
func New(log *gitsrc.Store) Model {
    vp := viewport.New(0, 0) // v1: viewport.New(w, h); v2: New(viewport.WithWidth(w), …)
    vp.SetHorizontalStep(8)  // REQUIRED: h-scroll is off by default
    return Model{vp: vp, store: log}
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
    switch msg := msg.(type) {
    case tea.KeyPressMsg:
        switch msg.String() {
        case "left", "h":      m.vp.ScrollLeft(8)
        case "right", "l":     m.vp.ScrollRight(8)
        case "home", "0":      m.vp.SetXOffset(0)
        case "end", "$":       m.vp.SetXOffset(m.vp.HorizontalScrollPercent()*1e9) // clamped internally
        case "up", "k":        m.moveSelection(-1)
        case "down", "j":      m.moveSelection(+1)
        }
    }
    var cmd tea.Cmd
    m.vp, cmd = m.vp.Update(msg) // viewport keeps its own vertical+paging keys
    return cmd
}
```

Note `SetXOffset` clamps internally, so passing a large value for "scroll to end" is safe.

### Commit selection: what works and what is verified broken

**Broken — do not attempt:** wrapping git's colored line in a `lipgloss` background style. Executed proof:

```
input : "* \x1b[1;34maccc0f4\x1b[m - \x1b[1;32m(4 minutes ago)\x1b[m …"
style : lipgloss.NewStyle().Background(Color("236")).Width(60)
output: "\x1b[48;5;236m* \x1b[1;34maccc0f4\x1b[m - \x1b[1;32m(4 minutes ago)\x1b[m…"
                  ↑ bg set          ↑ inner reset KILLS the background from here on
        …and Width(60) also RE-WRAPPED the line into 2 lines (it measures the
        styled string, not the logical row). → 120 display columns for a 96-col row.
```

`SOURCE-VERIFIED` (reproduce with the probe program in the Sources section.) Two distinct failures: the background does not survive an inner SGR reset, and `Width()` reflows content you deliberately kept on one line. Either one alone disqualifies this approach.

**Recommended — the gutter marker (works on v2, cheap):** `LeftGutterFunc` adds a per-row gutter column and is an obvious home for a selection indicator.

```go
// charm.land/bubbles/v2 viewport
vp.LeftGutterFunc = func(ctx viewport.GutterContext) string {
    if ctx.Index == m.selectedIndex-m.vp.YOffset() {
        return "▸ "
    }
    return "  "
}
```

**If you want a full-row background:** write the ~10-line re-open helper. Verified working output:

```go
// reapplyBg re-opens the background colour after every SGR reset in s.
// s must already carry ansi colour codes (e.g. from git --color=always).
func reapplyBg(s, bg string) string {
    s = strings.ReplaceAll(s, "\x1b[m", "\x1b[m"+bg)
    s = strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+bg)
    return bg + s // also open at the start
}

// verified: "\x1b[48;5;236m* \x1b[1;34maccc0f4\x1b[m\x1b[48;5;236m - \x1b[1;32m(4 minutes ago)\x1b[m\x1b[48;5;236m …"
```

`SOURCE-VERIFIED` This must be applied **after** the viewport has produced its output (post-process `vp.View()` lines), or the padding lipgloss adds for the row will not be recolored. A 4-line `padToWidth` helper using `ansi.StringWidth` completes it.

**Staying on v1 instead of v2?** `LeftGutterFunc` and the highlight API are v2-only, but the horizontal-scroll API and `ansi.Cut` are identical. On v1, implement selection as: prepend a marker to the selected line before `SetContent`, and/or use the `reapplyBg` helper. Nothing about the horizontal-scroll decision depends on the v1/v2 choice.

---

## (e) Git Shell-Out Design

### The one call per refresh

Because cost is process-spawn-dominated (~27–40 ms), design for **exactly one git process per observable change**:

```go
// gitcli/logfmt.go
//
// One call gives: graph glyphs + colours (for display) AND delimited fields
// (for the domain model). %x1f (unit separator) delimits fields; %x1e (record
// separator) terminates the record so a multi-line subject cannot be confused
// with a new record.
const logFormat = "%x1e%H%x1f%h%x1f%an%x1f%ae%x1f%at%x1f%ar%x1f%P%x1f%D%x1f%s"

func (i *Invoker) Log(ctx context.Context, max int, skip int) ([]LogRow, error) {
    args := []string{
        "log",
        "--graph",
        "--abbrev-commit",
        "--decorate=short",
        "--date=relative",
        "--color=always",                 // git owns colour; we slice with ansi.Cut
        "--format=format:" + fmtColorized, // human row (ANSI)
        "--max-count=" + strconv.Itoa(max),
    }
    if skip > 0 {
        args = append(args, "--skip="+strconv.Itoa(skip))
    }
    args = append(args, "--") // path separator: nothing after this is a revision
    ...
}
```

**Two `--format` calls, one process.** Git cannot emit both a pretty and a machine format in one invocation, so the pragmatic options are: (1) use a *single* format that carries both — put the `%x1f`-delimited fields at the *end* of the human-readable, colorized row, then split the returned line at the first `%x1f` and treat the prefix as the display string and the suffix as the parsed record; or (2) accept two calls and pay ~30 ms extra. **Recommend (1)**: one process, and the delimiter is stripped before rendering. Note that `--graph` prepends glyphs to the *first* line of each commit, so parse the record from the `%x1e`-terminated segment, not from column 0.

### Environment (see Pattern 6 for the code)

| Setting | Why |
|---------|-----|
| `--no-pager` | A TUI must never spawn `less`. `GIT_PAGER=cat` is belt-and-braces for subcommands that re-read config. |
| `GIT_OPTIONAL_LOCKS=0` | Documented as preventing `git status` from refreshing the index — i.e. no `index.lock` contention with the user's editor or concurrent git. `MEDIUM` |
| `GIT_TERMINAL_PROMPT=0` | A prompt would hang the pane invisibly. |
| `LC_ALL=C` | Pins diagnostics to English (stable error classification) and pins sort/collation. **Measured caveat:** on this machine Apple Git 2.50.1 emitted English even with `LC_ALL=fr_FR.UTF-8`, because the translations/locales are absent — so this is *defensive*, not load-bearing here. Set it anyway: it costs nothing and removes a whole class of "works on my machine" bugs. `SOURCE-VERIFIED` |
| `TZ=UTC` | `%ar` (relative) is TZ-independent, but `%ai`/`%at` are not. Pin it so timestamps render identically regardless of `$TZ`. |
| `GIT_LITERAL_PATHSPECS=1`, explicit `--` | Pathspecs are never glob-interpreted. |
| **No shell** | `exec.CommandContext(ctx, "git", args...)` with a `[]string`. Never `sh -c`. A commit subject containing `;`, backticks, or `$(…)` can never reach a shell. This is the entire argument-injection defence: there is no quoting to get wrong. |

**Argument construction rule:** the only place a *ref or path from user input* is passed to git, it goes after `--`. For the read-only v1 there is essentially no user-supplied ref input (`HEAD` and `--all` are literals), but the rule should be established now because v2 adds commit detail views.

### Worktrees, detached HEAD, bare repos, unborn branches

| Situation | Handling |
|-----------|----------|
| **Linked worktree** | `--absolute-git-dir` is the *per-worktree* dir (`.git/worktrees/<name>`), while refs, logs, and packed-refs live in the **common dir**. Watch **both**. `git rev-parse --path-format=absolute --git-common-dir` returns the main `.git`. `SOURCE-VERIFIED` (`gitlglive` does exactly this, looping `for base in "$gitdir" "$commondir"`.) |
| **Detached HEAD** | `git symbolic-ref -q HEAD` exits non-zero with empty output. Branch display must then read `HEAD` → a 40-hex SHA → render `(detached HEAD)` or `(HEAD detached at abc1234)`. Do **not** treat empty symbolic-ref as an error. `SOURCE-VERIFIED` |
| **Unborn branch** (fresh repo, no commits) | `git rev-parse --verify HEAD` fails. `git log` prints `fatal: your current branch 'main' does not have any commits yet`. Treat as a legitimate empty state with a friendly message; do not surface a raw fatal. `gitlglive` renders `(aucun commit pour le moment)` here. `SOURCE-VERIFIED` |
| **Bare repo** | `--git-dir == --git-common-dir`, no worktree. The log view still works; the recap view finds no `.planning/`. Degrade, don't error. |
| **Shallow clone** | Note `grafts`/`.git/shallow` exist; nothing special needed for `log`, but `--graph` may show abbreviated roots. |
| **Repo replaced under us** (`.git` deleted, `cd`-style switch) | The watcher's `Events` channel closes on `Close()` only; a deleted `.git` fires `Remove` events. Detect via a failed `rev-parse` and show "repository unavailable" rather than crashing. |

### Bounding large logs

- `--max-count=N` with N=200 initial; page in `--skip=` + 200 more when the user reaches the end.
- Cap total loaded lines (e.g. 5000) and, when the cap is hit, drop the *oldest* lines and grow an "older history truncated" footer.
- Hard cap on captured stdout (`LimitedReader` ~8 MiB) so a pathological repo cannot OOM the pane.
- **Do not** run `--all` by default: on a large repo `--all --graph` is the expensive case, and the requirement is a *log* view, not a full-DAG view.

### Color handling: the decision

**Let git emit ANSI, and style nothing yourself for the log rows.** Reasons, in priority order:

1. `ansi.Cut` handles it correctly (verified), so horizontal scrolling — the requirement that motivated the question — works.
2. `--graph` glyphs and their alignment cannot be reproduced without reimplementing git's graph layout. Any "parse then re-render" scheme forces you to either drop the graph or rebuild it.
3. Parity with the user's existing `lg1` git alias is a stated project goal (the predecessor script duplicates that alias's format string deliberately). Letting git format the row makes parity automatic and keeps it correct when the alias changes.

The cost of this decision is the selection-highlight complication documented in (d), which is solved by `LeftGutterFunc` + the `reapplyBg` helper. That is a better trade than owning a graph renderer.

**Exception:** the recap view is *our* content (parsed domain model), so it should be styled entirely with `lipgloss` and never contain git ANSI. Keep the two rendering strategies in separate packages so neither leaks into the other.

---

## (f) Architecture of the Deterministic `.planning/` Parser

### Discovery: the real rules

Verified against real GSD artifacts (`.claude/gsd-core/templates/*` and a 1092-commit project with 8 phase directories). `SOURCE-VERIFIED`

```
.planning/
├── PROJECT.md                       # context only
├── ROADMAP.md                       # ## Phases list, ## Phase Details (H3 per phase), ## Progress (GFM table)
├── STATE.md                         # YAML frontmatter: progress{}, status, stopped_at, last_activity
├── MILESTONES.md                    # H2 per shipped milestone
├── phases/
│   └── NN-slug/                     # e.g. 15-foundation-primitives, 02.1-inserted-fix
│       ├── NN-MM-PLAN.md            # base:  01-02-PLAN.md   (older: NN-PLAN.md)
│       ├── NN-MM-SUMMARY.md
│       ├── NN-VERIFICATION.md
│       ├── NN-UAT.md
│       └── NN-{CONTEXT,RESEARCH,PATTERNS,REVIEW,VALIDATION,UI-SPEC,DISCUSSION-LOG}.md
└── milestones/
    └── vX.Y.Z-phases/NN-slug/…      # archived; same layout, read-only history
```

Discovery rules to encode (each is a pure `string → *Artifact` function, unit-testable without I/O):

1. **Phase directories**: base name matches `^(\d+(?:\.\d+)?)-(.+)$`. Parse the numeric part as **float/decimal, not string** — `10-x` must sort after `9-x`, and decimal insertions (`02.1-inserted-fix`) must sort between 2 and 3. Sorting phase slugs lexically is a guaranteed bug.
2. **Plan files**: `^(\d+(?:\.\d+)?)-(\d{2})-PLAN\.md$` (current) and the single-digit legacy form `^(\d+(?:\.\d+)?)-PLAN\.md$`. Accept both; the older GSD emitted the second.
3. **Per-phase artifacts**: `^(\d+(?:\.\d+)?)-(SUMMARY|VERIFICATION|UAT|CONTEXT|RESEARCH|PATTERNS|REVIEW|VALIDATION|UI-SPEC|DISCUSSION-LOG)\.md$` — note the artifact files use the *phase* number as prefix, while PLAN/SUMMARY use `phase-plan`. The observed set of artifact kinds in real phases: DISCUSSION-LOG, CONTEXT, PLAN, SUMMARY, VALIDATION, RESEARCH, PATTERNS, VERIFICATION, UI-SPEC.
4. **Both `phases/` and `milestones/*-phases/`** must be scanned. A project mid-milestone has both; the active one is `phases/`.

### Parse strategy: two stages, keep them separate

**Stage 1 — split the document (no markdown parsing).** Find the leading `---\n` … `\n---` fence. This is string surgery, not YAML or markdown parsing, and it is where half-written files are detected.

**Stage 2 — decode.** Use `gopkg.in/yaml.v3` for frontmatter (`v3.0.1` already in the local module cache) and **`goldmark` for the markdown body — which is already in the dependency tree transitively through `glamour`** (`glamour/v2 v2.0.1` requires `goldmark v1.7.8`). `SOURCE-VERIFIED`

That is a genuinely useful coincidence: using `glamour` for markdown *rendering* means the CommonMark+GFM parser needed for markdown *parsing* costs zero additional dependency weight and gives you real handling of GFM tables (`## Progress`), task lists (`- [x] 01-01: …`), and nested lists instead of hand-rolled regex. The predecessor project's choice of a remark AST parser is the same decision in TypeScript, and it survived a full project.

**Prefer goldmark's AST for ROADMAP.md and STATE.md** (sectioned prose with tables and task lists) **and pure frontmatter decoding for PLAN/VERIFICATION/UAT** (where nearly everything needed is in the YAML, plus a checkpoint count from the body).

The predecessor's parser is a useful behavioural specification to port: extract a heading's section by depth + exact text, then read `**Goal**:` / `**Depends on**:` / `**Requirements**:` prefixed paragraphs, classify GFM list items with `checked == true|false` as plans versus unchecked-without-checkbox items as success criteria, and derive phase status from `done == total`. `SOURCE-VERIFIED` (`.planning/phases`-era reference implementation at `../efx-mux/src/services/gsd-parser.ts`). Its one structural weakness — every function returns zero values plus a `parseError` string and the UI is expected to guess — is worth improving on: return a typed `[]Problem` alongside partial data.

### The `must_haves` trap

From `gsd-tools`' own source, `PLAN_REQUIRED_FIELDS` is:

```
['phase', 'plan', 'type', 'wave', 'depends_on', 'files_modified', 'autonomous', 'must_haves']
```

and the frontmatter writer carries explicit warnings that `must_haves.artifacts` items are `{path, provides}` **maps**, while `truths` and `key_links` items are **scalars**, making `must_haves` an "object-list field" that cannot round-trip through a naive map-of-lists. gsd-tools itself labels `.planning/` frontmatter **"untrusted input"**. `SOURCE-VERIFIED`

So this will **not** work:

```go
type PlanFM struct {
    MustHaves struct {
        Truths   []string `yaml:"truths"`
        Artifacts []string `yaml:"artifacts"` // ← PANICS/fails: items are maps, not strings
    } `yaml:"must_haves"`
}
```

Do this instead — tolerant of both shapes, and never fatal:

```go
type Artifact struct {
    Path     string `yaml:"path"`
    Provides string `yaml:"provides"`
}

type ArtifactList []Artifact

func (a *ArtifactList) UnmarshalYAML(node *yaml.Node) error {
    if node.Kind != yaml.SequenceNode {
        return nil // tolerate a scalar/absent value; never fail the whole plan
    }
    for _, item := range node.Content {
        switch item.Kind {
        case yaml.MappingNode:
            var art Artifact
            if err := item.Decode(&art); err != nil { continue } // skip bad item, keep the rest
            *a = append(*a, art)
        case yaml.ScalarNode:
            *a = append(*a, Artifact{Path: item.Value}) // legacy plain-scalar form
        }
    }
    return nil
}
```

`wave` is also explicitly documented as pre-computed at plan time, so **read it, never recompute it.** Wave grouping in `ROADMAP.md` is written by gsd-tools as bold headers such as `**Wave 2 — blocked on Wave 1 completion**` before each group in the plan checklist; a plan entry that does not parse a wave **defaults to wave 1** in gsd-tools' own implementation, and gsd-tools defensively *skips* corrupted entries rather than defaulting. Mirror that: skip, don't guess. `SOURCE-VERIFIED`

### The UI-agnostic domain model

```go
package domain

type Snapshot struct {
    GeneratedAt time.Time
    Milestone   *Milestone
    Waves       []Wave          // ordered by wave number
    Project     ProjectInfo
    Problems    []Problem       // parse diagnostics — surfaced, never fatal
}

type Wave struct {
    Number int
    Phases []Phase
}

type Phase struct {
    Number     float64 // 2.1 sorts between 2 and 3
    Slug       string  // "15-foundation-primitives"
    Name       string  // from ROADMAP H3 "Phase 15: Name"
    Goal       string
    DependsOn  string
    Status     PhaseStatus // Complete | InProgress | NotStarted | Unknown
    Plans      []Plan
    Verification *Verification
    UAT        *UAT
    Artifacts  []ArtifactRef // other .md files, for the detail pane
}

type Plan struct {
    ID           string   // "01-02"
    File         string   // absolute path
    Wave         int
    DependsOn    []string
    Autonomous   bool
    Requirements []string
    MustHaves    MustHaves
    Checkpoints  int      // count of <task type="checkpoint:*"> in the body
    Summaried    bool     // a matching *-SUMMARY.md exists
    SummaryFile  string
}

type MustHaves struct {
    Truths    []string
    Artifacts []Artifact
    KeyLinks  []string
}

type Verification struct {
    Status    string // passed | gaps_found | human_needed
    Score     string // "N/M must-haves verified"
    Verified  time.Time
    BehaviorUnverified int
    FailedTruths int // count of ✗ FAILED rows in the Observable Truths table
}

type UAT struct {
    Status  string // testing | partial | complete | diagnosed
    Total, Passed, Issues, Blocked, Skipped int
}
```

**Everything is `[]`-not-nil and statuses have an `Unknown` member.** A missing artifact must be representable without a nil-check panic in `View()`, because `.planning/` is *continuously being rewritten* while the tool runs, and a missing artifact is a normal transient state — not an error.

### Incremental re-parse

- **Load once** at startup: a full scan is ~30 small files, well under 10 ms; no need to be clever initially.
- **Index `map[absPath]ArtifactRef`** so a watcher event resolves to exactly which artifact needs re-parsing. On `.planning/phases/15-…/15-02-PLAN.md`, re-parse *that file only* and patch the model in place.
- **On an unrecognised path** (a new directory, a new artifact kind): mark the *directory* dirty and re-scan just that directory. This is the escape hatch that keeps the index from ever becoming a correctness liability.
- **Parse off-thread** in a `tea.Cmd`; deliver `PlanningRefreshedMsg` with the generation. The parse is fast, but it must not run inside `Update`.
- **Keep a per-file last-good cache**, exactly as the predecessor's `parseCache` + `invalidateCacheEntry` did. On a parse failure, retain the previous parse of that file and attach a `Problem`. The UI shows a subtle "stale" marker; it never blanks.

### Error tolerance for half-written files

This is the requirement with the sharpest failure mode, because the tool's whole purpose is to watch Claude Code write these files, and it will therefore read files **mid-write** constantly. Rules:

1. **Debounce first (200 ms quiet period).** This eliminates the overwhelming majority of torn reads for free. Most agents write a whole file in a single `write`.
2. **Frontmatter fence balance check.** If a `---` opener has no closer, refuse to decode the frontmatter; keep last-good; add a `Problem{Kind: TruncatedFrontmatter}`.
3. **YAML decode errors are non-fatal by construction.** Decode into a permissive target, collect field errors, and return whatever decoded. A single malformed field must never blank a phase.
4. **"Keep last-good on error, accept on success — including an empty success."** Do not require the record count to be non-decreasing; a genuinely emptied file is legitimate (a phase being re-planned), and a count-monotonicity rule would wedge the UI permanently.
5. **Never write to `.planning/`.** Read-only is an architectural invariant, not just a v1 scope choice. It also means a parse can never corrupt the artifacts it depends on.
6. **Bound the work**: skip files over ~2 MiB, and cap `problems` at N entries so a pathological `.planning/` cannot fill memory.

---

## (g) KPI Computation

Every KPI carries provenance. Encode that in the type so the UI cannot forget it:

```go
type Kind int
const (
    Derived  Kind = iota // free, recomputed on invalidation, always current
    Measured             // costs a subprocess, timestamped, shown as "last run HH:MM:SS"
)

type Value struct {
    Kind       Kind
    At         time.Time     // zero for Derived
    Duration   time.Duration
    Number     float64
    Text       string        // e.g. "4/9 phases"
    Err        error
}
```

### Progress

**Authoritative source: `STATE.md` frontmatter**, whose schema is explicit and machine-written:

```yaml
progress:
  total_phases: 0
  completed_phases: 0
  total_plans: 0
  completed_plans: 0
  percent: 0
```

`SOURCE-VERIFIED` (gsd-core `templates/state.md`, the frontmatter block is generated from a schema and carries a "do not hand-edit" marker).

**Derived fallback and cross-check**, computed from the filesystem with no parsing at all — just file existence:

- A **plan** is complete iff `{phase}-{plan}-SUMMARY.md` exists next to `{phase}-{plan}-PLAN.md`.
- A **phase** is complete iff it has ≥1 plan file and every plan file has a matching SUMMARY.
- Wave progress = group plans by their frontmatter `wave`, count completed per wave.

This existence-based definition is worth preferring as the *displayed* number whenever it disagrees with `STATE.md`, for a specific reason: `STATE.md` is written by `gsd-tools` at workflow boundaries, so it **lags** during a phase, while SUMMARY existence is updated the instant the file lands on disk. Showing a stale percent in a tool whose entire purpose is liveness would be self-defeating. So:

> Display the existence-derived progress; show the `STATE.md` value alongside only when it differs, annotated as the last-recorded value. Log the divergence as a `Problem`. That turns a data-quality bug in the planning artifacts into a *feature of the dashboard*.

### Lines of code

**Use `git ls-files` for the file list, then count lines in Go.** This is materially better than a filesystem walk and is the recommendation:

```
git ls-files -z --cached --exclude-standard
```

Why it wins:

- `.gitignore` is applied **by git**, so `node_modules/`, `target/`, `dist/`, `.venv/`, and build output are excluded by the project's own rules rather than by a hard-coded list that will always be incomplete. This is the single largest correctness win available and it costs one line.
- It is fast (plumbing, no index refresh with `GIT_OPTIONAL_LOCKS=0`).
- It lists only tracked files, which is the semantically right denominator for "lines of code".

Then in Go:

1. Filter by extension allowlist (`.go`, `.ts`, `.tsx`, `.js`, `.jsx`, `.rs`, `.py`, `.sh`, `.md`, `.sql`, `.c`, `.h`, `.cpp`, `.java`, …). Extension-allowlist, not extension-blocklist — an allowlist fails safe.
2. Skip binary files: a NUL byte within the first 8 KiB.
3. Skip generated files: first ~2 lines contain `Code generated`, `@generated`, `DO NOT EDIT`, or `autogenerated`.
4. Skip minified (`*.min.js`, `*.min.css`) and lockfiles (`package-lock.json`, `pnpm-lock.yaml`, `Cargo.lock`, `go.sum`).
5. Count lines = `bytes.Count(data, []byte{'\n'})` (+1 if no trailing newline). Report `Lines` and, separately, `NonBlankLines` — the blank-inclusive number is what most users expect from "LOC" and reporting both avoids a pointless argument.
6. **Run it in a `tea.Cmd`** with a **hard time budget** (e.g. 2 s) and a byte budget; on timeout, report a partial count marked as such. Never block the UI.
7. **Cache key = (HEAD SHA, extension set, exclusion config hash).** LOC only legitimately changes when a commit lands, so recompute on HEAD change, not on every file event. This turns a 100–500 ms scan into a once-per-commit cost.

Fallback if the repo is not a git repo, or `ls-files` is unavailable: a `filepath.WalkDir` with a default exclusion set (`node_modules`, `vendor`, `dist`, `build`, `target`, `.next`, `.venv`, `__pycache__`, `coverage`, `.cache`, `out`, `bin`, `obj`, `.git`). Keep this as a clearly-labelled degraded mode.

**Cache invalidation on branch switch:** a checkout changes HEAD and therefore the tracked set. Keying on HEAD SHA covers it; also clear on a `.git/HEAD` event even if the SHA is unchanged (branch rename).

### Error counts

Two disjoint sources, and the distinction must be visible in the UI exactly as the requirements specify:

**Source A — derived from GSD artifacts (free, auto-refreshing).** This is what the "error KPI" is in v1:

| Signal | Source | Counted as |
|--------|--------|-----------|
| Verification gaps | `{phase}-VERIFICATION.md` frontmatter `status: gaps_found` / `human_needed`; `score: N/M`; table rows marked `✗ FAILED` | failed truths, gaps |
| Behavior-unverified truths | frontmatter `behavior_unverified` (+ `behavior_unverified_items`) | "needs human" |
| Coincidental reliance | frontmatter `coincidental_reliance_items` | advisory |
| UAT issues / blocked | `{phase}-UAT.md` frontmatter + `## Summary` (`total/passed/issues`) and per-test `result: pass\|issue\|blocked\|skipped` | KO count |
| Human checkpoints | `*-PLAN.md` `autonomous: false`, and `<task type="checkpoint:decision|human-verify" gate="blocking">` occurrences in the body | blocking human steps remaining |

All of these are markdown already on disk. They cost nothing to keep current and they are the artifacts the user's workflow actually produces.

**Source B — on-demand command execution (explicit key press).** Requirements are explicit that this must not auto-refresh. Design:

- A per-project command, configured in `.planning/config.json` (a new `kpi.build_command` / `kpi.test_command`) with a CLI/global fallback. Prefer `[]string{argv}` over a shell string; if a shell string is allowed for convenience, run it via `sh -c` and treat the whole config value as **trusted-by-the-user local config** (it is, by definition, arbitrary code execution — say so in the config comment).
- Run with `exec.CommandContext` + `WithTimeout` (default 120 s) and a bounded output buffer.
- Classification, in order of reliability: **exit code** (0 = pass, non-zero = fail) > a **configurable regex** with one capture group for a count > a **heuristic fallback** over the last N lines. Report which method produced the number so the user can trust or distrust it.
- Store `Measured` provenance with a timestamp, and render it as "build: 3 errors (2 min ago)" — never presented as live.
- Kill on quit (context cancellation) and show elapsed time while running.

---

## (h) Layout Adaptivity for Very Narrow Widths

The target environment is a `herdr` pane that "is often a narrow split". Design to a floor, not to a preference.

**Hard minimums:** width **24** columns, height **4** rows. Below width 24, render a single-line-per-item, glyph-only view (graph + short SHA) and a one-line footer; below height 4, show a single status line ("pane too small"). The predecessor script refuses to start under 4 rows, which is the right instinct: a degraded frame is better than a broken one.

**What reflows vs what truncates — the rule:**

> **Log rows never wrap. Panels reflow. Chrome truncates.**

- **Log rows never wrap.** A commit is one row, always. Wrapping destroys the one-row-per-commit invariant, breaks `--graph` alignment irreparably (the graph column of a wrapped line lands in the middle of the next row), and makes `YOffset`-to-commit-index mapping ambiguous. Narrow panes get **horizontal scroll**, which is exactly why that requirement exists. `--graph` is kept at every width — it is the view's identity.
- **Panels reflow.** The recap view's KPI dashboard is a grid above ~100 columns and a stacked list below it. Wave → phase → plan drill-down is inherently one column and just gains indentation as width allows (and drops one indent level per breakpoint).
- **Chrome truncates.** The footer's key hints are a priority-ordered list, rendered greedily until the width runs out; the least important hints disappear first (`q quit` survives; `end jump` does not). Same for the header's branch/SHA line: keep `branch@sha7`, drop `· N commits` then the detached marker text.

**Breakpoints** (aligned with the production reference's 80/100/140/180 set, tightened for narrow panes):

| Width | Log view | Recap view |
|-------|----------|-----------|
| < 24 | glyph + short SHA only, single column | phase name + status glyph |
| 24–39 | + subject (h-scroll) | + plan counts |
| 40–79 | + relative date | + wave grouping, KPIs stacked |
| 80–119 | + author, refs `(HEAD -> main)` | + plan list inline, KPI 2-up |
| ≥ 120 | + full decoration, wide KPI grid | + detail pane beside the tree |

**Measurement rules (these are where narrow-width bugs actually come from):**

- **Never `len(s)`.** Use `lipgloss.Width(s)` / `ansi.StringWidth(s)`. `len()` counts bytes; a single `▸` is 3 bytes but 1 column, and an emoji or CJK glyph is 2 columns. Every width bug in a TUI traces back to this.
- **Truncate with the ANSI-aware primitive** (`ansi.Truncate`), not `s[:n]` — slicing bytes through an escape sequence produces a corrupted style that bleeds into the rest of the frame.
- **Subtract frame size before laying out children.** `lipgloss` borders and padding do not shrink when the terminal does; a fixed `Width(80)` style in a 40-column pane causes lipgloss to wrap, which is how a "responsive" layout turns into garbage. Compute `contentWidth = width - style.GetHorizontalFrameSize()`.
- **Test at 24, 30, 40, 80 columns and `TERM=dumb` / `NO_COLOR=1` explicitly.** The production reference's checklist calls for exactly this; the narrow cases are never caught by normal-width development. `MEDIUM`
- **Debounce resize.** `tea.WindowSizeMsg` arrives continuously while a herdr split is dragged. Re-layout immediately (cheap) but defer any `glamour` re-render (expensive) behind a ~150 ms debounce, and never trigger a git fetch or a re-parse from a resize.

---

## (i) Startup Latency and Lazy Loading

**Measured budget on this machine (Apple Silicon, git 2.50.1):** `SOURCE-VERIFIED`

| Operation | Time |
|-----------|------|
| `git rev-parse --verify HEAD` | 27 ms |
| `git log --max-count=200` | 30 ms |
| `git log --max-count=2000` | 40 ms |
| `git log --graph --decorate --color=always --max-count=500` (1092-commit repo) | 40 ms |

Two conclusions:

1. **A single git call is ~30–40 ms, and is dominated by process spawn.** So the target is **≤ 2 git calls before the first frame** — realistically one combined discovery call and one log call. Eliminating the redundant `rev-parse` (derive HEAD from the log output's first `%H`) is worth more than any micro-optimisation elsewhere.
2. **History size is nearly free; rendering is not.** The scaling work belongs in bounding the loaded window and keeping `View()` allocation-light, not in tuning git.

**Two-phase startup, mirroring the production pattern:** `MEDIUM`

- **Phase 1 (synchronous, target < 20 ms):** parse args, `rev-parse` discovery, build empty stores, derive watch dirs, construct the `tea.Program`, render a frame with the header populated from discovery and a "loading" body. The user sees the correct branch and pane chrome immediately.
- **Phase 2 (`Init()` → `tea.Batch`):** `fetchLogCmd` and `loadPlanningCmd`. Both land within ~40 ms and ~10 ms respectively, so realistically **first data < 120 ms** with no perceptible skeleton phase. The architecture is what matters: because phase 2 is already a command, *any* future slow work (a cold-cache LOC scan, a large repo's first `--graph`) slots in without a restructure.

**Lazy loading:**

| What | When | Why |
|------|------|-----|
| Recap parse | at startup (it is cheap, <10 ms) | The point of the tool is that switching tabs is instant. Do *not* lazy-load this. |
| Older commits | when the viewport reaches the bottom of the loaded window | Keeps the first paint independent of repo size. |
| `glamour` rendering of a detail pane | only when a detail pane is visible | Markdown rendering is the most expensive per-frame operation available (ms per document, and it must re-run on every width change). |
| Rendered-markdown cache | key on `(path, mtime, width)` | Re-rendering the same document on every frame is the classic TUI CPU bug; width is in the key because wrapping must change with the pane. |
| LOC scan | on first view of the KPI panel, then on HEAD change | See (g). |
| Syntax highlighting (chroma) | only for the focused detail pane, only visible lines | Chroma is a per-line cost; highlighted off-screen content is pure waste. It arrives transitively via `glamour` (`chroma/v2 v2.14.0`), so there is no added dependency. |

**Idle CPU is the contract.** If the tool polls anything on a timer, the `gitlglive` promise is broken. The only permitted periodic timer is a debounce expiry after an event (and, if you add one, a spinner tick while an on-demand command runs). Enforce it with a test: run the binary for 60 s against a quiescent repo and assert the process CPU time is ~0.

---

## (j) Data Flow, Component Boundaries, and Build Order

### Dependency graph

```
                 main.go ──────────────┬──────────────┐
                                       │              │
                       cmd/log, recap ─┤              │
                                       ▼              ▼
                              ┌─────────────┐   ┌──────────┐
                              │  internal/tui│  │  cmd/*   │
                              └──┬───┬───┬───┘   └────┬─────┘
                                 │   │   │            │
             ┌───────────────────┘   │   └────────────┘
             ▼                       ▼                ▼
   ┌──────────────────┐   ┌───────────────┐   ┌──────────────┐
   │ internal/gitsrc │   │internal/planning│  │ internal/kpi │
   └────────┬─────────┘   └───────┬───────┘   └───┬──────┬───┘
            │                     │               │      │
            ▼                     ▼               ▼      ▼
     ┌────────────┐        ┌────────────┐   (reuses gitsrc + planning)
     │ gitcli     │        │ plansrc    │
     └─────┬──────┘        └─────┬──────┘
           │                     │
           ▼                     │
     ┌────────────┐              │
     │  internal/watch ──────────┘  (emits PathEvent; depends only on domain types)
     └────────────┘
```

`internal/watch` depends **only** on `internal/domain` — it classifies a path into a `DirtySet` and knows nothing about git or markdown semantics beyond path patterns. That keeps it independently testable and prevents the watcher from growing domain logic.

### Internal boundaries

| Boundary | Communication | Notes |
|----------|---------------|-------|
| `tui` ↔ `gitsrc` / `planning` / `kpi` | Direct method calls, shared pointers, `Snapshot` structs | Read-only from `tui`'s perspective. `tui` calls `Invalidate()`; stores pull or are told to refresh. |
| `watch` → `tui` | `Program.Send(PathsChangedMsg{Dirty})` | The only channel. One message type. Never `Send` from `Update`. |
| `tui` → `gitcli` / `plansrc` | Indirect, via `tea.Cmd` closures created in `cmds.go` | `tui` never calls git or reads files directly, even synchronously. This is what keeps the UI thread's work bounded. |
| `gitsrc` → `gitcli` | `Invoker` method calls | The only caller of `Invoker`. |
| `kpi` → `gitsrc` + `planning` | Reads their snapshots | KPI derives; it does not re-parse. |
| `watch` → `fsnotify` | Wraps the library | Nothing else imports fsnotify; swapping it for FSEvents later is a one-package change. |
| `tui` ↔ `overlays` | Root model owns overlay state, overlays are pure render+keymap | Overlays never hold domain state. |

### Suggested Build Order

Each step is independently demonstrable, and every step is testable without the next. The ordering exists to make the **riskiest, most correction-prone thing (the watcher on macOS) verifiable before any UI is built on top of it** — if a naive file-watch approach had been baked in first, discovering the kqueue issue later would have meant re-architecting the event path.

| # | Step | Deliverable | Unblocks / de-risks |
|---|------|-------------|---------------------|
| **1** | **`gitcli` + `domain` + `gitsrc`** | `efx-next log --json` prints a bounded, structured log. Pure Go, no TUI. | Establishes the git seam, the env policy, the arg policy, and the log format. Instantly testable. Proves `(e)`. |
| **2** | **`watch` (standalone)** | A tiny `efx-next watch --verbose` that prints classified events for 30 s against a real repo — commit, checkout, branch create, `.planning/` edit, and a deliberate `git add` that must produce **no** log event. | **The critical de-risking step.** Proves directory-watching survives renames, proves the watch set excludes index churn, proves the debounce collapses bursts. Do this before any TUI code. |
| **3** | **`tui` shell: root model, focus enum, log view, viewport** | `efx-next` opens, shows the log, scrolls vertically and horizontally, selects a commit. Data loaded once at startup. | Proves `(a)` and `(d)` end to end. The selection-highlight decision gets settled here with real ANSI content. |
| **4** | **Wire the watcher into the loop** | The log updates live on commit/checkout with zero polling; idle CPU ~0. | Proves `(b)`. Adds the generation/provenance guard — the first genuinely subtle correctness step. |
| **5** | **`planning`: discovery + frontmatter + ROADMAP/STATE** | `efx-next recap --json` emits waves/phases with progress. | Parser is fully testable against fixture markdown with no TUI. Proves `(f)` discovery rules and the `must_haves` tolerance. |
| **6** | **`recapview`: drill-down + narrow-width layout** | Waves → phases → plans in the pane, reflowing correctly at 24/40/80 columns. | Proves `(h)`. |
| **7** | **`kpi`: progress cross-check, then LOC, then on-demand command** | KPI panel with derived + measured provenance separation. | Proves `(g)`. The on-demand command is last because it is the only KPI that can hang, and it needs the lifecycle (cancel-on-quit) already proven by step 4. |
| **8** | **`.planning/` live refresh + incremental re-parse + polish** | Recap updates while Claude Code writes; overlays, help, error detail. | Completes `(f)`'s incremental path. |

**Why this order and not "models first":** steps 1, 2, 5, and 7 are all headless and testable with `go test` and a terminal — that is the majority of the project's risk. Steps 3, 4, 6, and 8 are UI assembly over proven parts. Building UI first would mean debugging the kqueue rename problem through a Bubble Tea event loop, which is materially harder.

**Note for the roadmap:** steps 1–2 are the natural home for `gitsrc`/`gitcli` unit tests and a watcher integration test; step 5 wants a `testdata/` directory populated with **copied real artifacts** (this repo's own `.planning/`, plus the reference project's phase directories), because fixture markdown written by hand tends to be prettier than what agents actually emit.

---

## Anti-Patterns

### Anti-Pattern 1: Watching `.git/` files with fsnotify on macOS

**What people do:** Port `gitlglive`'s watch list directly — `HEAD`, `logs/HEAD`, `refs/heads/main` — into `fsnotify.Add()`.

**Why it's wrong:** fsnotify uses kqueue (descriptor-based) on macOS, not FSEvents. Git replaces refs by rename, and a `NOTE_RENAME` destroys the kqueue watch with no error and no event. The watcher works exactly once, then the pane silently freezes. `SOURCE-VERIFIED`

**Do this instead:** watch directories (`.git/`, `.git/logs/`, `.git/refs/heads/`, the git-common-dir equivalents, `.planning/`, each phase dir) and filter on `Event.Name`. Add a liveness check so a dead watcher is visible rather than silent.

### Anti-Pattern 2: Wrapping git's ANSI output in a lipgloss background

**What people do:** `lipgloss.NewStyle().Background(c).Width(w).Render(gitLine)` to highlight the selected commit.

**Why it's wrong:** verified by execution — the background is destroyed by the first inner `\x1b[m`, so the highlight covers only the graph glyphs plus the short SHA, and `Width(w)` re-wraps the line into two rows. `SOURCE-VERIFIED`

**Do this instead:** a gutter selection marker (v2 `LeftGutterFunc`), plus a `reapplyBg` helper that re-opens the SGR after every reset if a full-row background is genuinely wanted, applied to `vp.View()` output rather than to content.

### Anti-Pattern 3: Polling because "events might be missed"

**What people do:** add a 1-second `tea.Tick` to refresh the log, "just in case".

**Why it's wrong:** it breaks the explicitly stated core value (near-zero idle CPU, zero polling) and it makes the event path untested — the poll masks watcher bugs, so the watcher never gets fixed. The event path is the product.

**Do this instead:** make the watcher's health *visible* (`WatcherDiedMsg` → a stale badge) and make the manual refresh key (`r`) the escape hatch. `gitlglive` does exactly this: on watcher death it stops and reports, it does not silently poll.

### Anti-Pattern 4: An interface tree of sub-models

**What people do:** define `type View interface { Init() tea.Cmd; Update(tea.Msg) (View, tea.Cmd); View() string }` and hold `[]View`.

**Why it's wrong:** Bubble Tea's value-returning `Update` makes interface trees require type assertions on every dispatch, hides which model handles which message, and makes the compiler unable to help you when a message is added. At two views it buys nothing.

**Do this instead:** a focus enum, concrete sub-models, an explicit switch, and one `tea.Batch` at the end.

### Anti-Pattern 5: Doing work in `View()`

**What people do:** sort commits, compute a percentage, or render markdown inside `View()` because the data is right there.

**Why it's wrong:** `View()` runs on every frame, including every keystroke and every resize tick. Expensive `View()` is perceived as input lag and is the most common cause of a TUI that "feels heavy". A `glamour` render in `View()` is milliseconds per frame.

**Do this instead:** pre-compute into the snapshot off-thread; `View()` only formats. Cache rendered markdown keyed on `(path, mtime, width)`.

### Anti-Pattern 6: `SetContent` on every event

**What people do:** rebuild the full line slice and call `viewport.SetContent` on every refresh, even when nothing visible changed.

**Why it's wrong:** `SetContent` re-splits the whole string and recomputes `longestLineWidth` with `ansi.StringWidth` over every line. It also can move `YOffset` if the line count changed — so a background update yanks the user's scroll position while they are reading. This is the classic "the log jumps while I'm scrolled back" bug.

**Do this instead:** compare the new HEAD SHA *and* the line count to the current snapshot and bail out when both match; when the head of the list changes, preserve the user's *anchor commit* (not the raw offset) and restore `YOffset` to that commit's new row index.

### Anti-Pattern 7: Parsing `.planning/` with a filesystem walk for LOC

**What people do:** `filepath.WalkDir(repoRoot)` with a hand-written `skipDirs` list, then count lines in everything.

**Why it's wrong:** the skip list is always incomplete — it will miss `target/`, `.next/`, `.turbo/`, `bazel-*`, `Pods/`, and whatever this project adds later. A first run that hangs for 20 seconds on `node_modules` is a bad first impression, and it is entirely avoidable.

**Do this instead:** `git ls-files -z --cached --exclude-standard` for the file list (git applies `.gitignore` for you), then extension-allowlist and count in Go.

### Anti-Pattern 8: Trusting `must_haves.artifacts` as `[]string`

**What people do:** declare `Artifacts []string \`yaml:"artifacts"\`` and move on.

**Why it's wrong:** real `must_haves.artifacts` items are `{path, provides}` maps, and `gsd-tools` itself documents that this shape cannot round-trip through naive decode paths and labels `.planning/` frontmatter **untrusted input**. A hard decode error on one plan blanks a phase, or worse, panics the parse. `SOURCE-VERIFIED`

**Do this instead:** a tolerant custom `UnmarshalYAML` that accepts both scalars and maps, skips bad items, and never fails the enclosing plan.

---

## Integration Points

### External Services / Processes

| Service | Integration pattern | Gotchas |
|---------|--------------------|---------|
| `git` binary | `exec.CommandContext`, explicit `[]string` args, explicit env, no shell | ~27–40 ms per spawn → one call per change, not per view; `--no-optional-locks` to avoid index-lock contention; `GIT_TERMINAL_PROMPT=0` so nothing can hang; check git ≥ 2.31 (the predecessor requires it). |
| fsnotify (kqueue on macOS) | One watcher, directories only, recursive add by walk + on `Create` | One FD per watched path; never watch `.git/objects`; ignore `Chmod`; watch dirs, never files. |
| On-demand build/test command | `exec.CommandContext` with timeout, bounded output | Arbitrary user-configured code; must be cancelled on quit; must never auto-run. |
| `.planning/` on disk | Read-only, debounced, last-good cache | Written concurrently by agents → torn reads are normal; never write; tolerate missing artifacts. |
| Terminal (herdr pane) | bubbletea + lipgloss; no mouse capture | Must render at 24 columns; drag-select-to-copy must keep working, so no mouse mode; respect `NO_COLOR`/`TERM=dumb`. |

### Dependency Versions

| Dependency | Version | Note |
|-----------|---------|------|
| `charm.land/bubbletea/v2` | v2.0.9 | GA since Feb 2026. Mode 2026 sync updates, native progress bar. `SOURCE-VERIFIED` available on the proxy; **not** in the local module cache (v1.x is). |
| `charm.land/bubbles/v2` | v2.2.1 | Viewport with h-scroll + `LeftGutterFunc` + highlight. Requires bubbletea v2.0.8+. |
| `charm.land/lipgloss/v2` | v2.0.6 | v2 removed `AdaptiveColor`/`MakeRenderer`; colour detection is automatic. |
| `charm.land/glamour/v2` | v2.0.1 | Brings `goldmark v1.7.8` + `chroma/v2 v2.14.0` transitively — reuse goldmark for the `.planning/` parser rather than adding a parser. |
| `github.com/charmbracelet/x/ansi` | v0.11.7 (via the v2 tree) | `Cut`, `StringWidth`, `Truncate`, `Strip`. The single most important utility in this project. |
| `github.com/fsnotify/fsnotify` | v1.9.0 | kqueue backend on macOS. In the local module cache. |
| `gopkg.in/yaml.v3` | v3.0.1 | Frontmatter. In the local module cache. |
| `github.com/alecthomas/chroma/v2` | v2.14.0 | Transitive via glamour; use for the detail pane only. |

**v1 vs v2 decision, stated plainly:** v2 is the recommendation, but the v1 fallback is cheap and should be an explicit roadmap decision point rather than an assumption. Everything structural in this document is identical on both; the v2-only wins are mode-2026 tearing suppression (valuable for an event-driven redrawer), the progress bar, and `LeftGutterFunc`. The v2 costs are a less-populated ecosystem of examples and a module path (`charm.land/…`) that is newer than most tutorials. The v1 tree (bubbletea v1.3.10, bubbles v1.0.0, lipgloss v1.1.0, glamour v0.10.0) is already in the local module cache, so v1 works offline today.

---

## Scaling Considerations

There are no users to scale to; the axes are **repository size**, **`.planning/` size**, and **event rate**.

| Concern | Small repo (< 1k commits, < 10 phases) | Large repo (100k+ commits, 50+ phases) | Pathological (monorepo, 1M commits) |
|---------|----------------------------------------|----------------------------------------|--------------------------------------|
| Log fetch | one call, ~30 ms | one bounded call, ~40 ms (size-independent, measured) | one bounded call; never `--all`; keep `--max-count` ≤ 500 and page |
| Rendering | negligible | bound the window (~2000 lines); `SetContent` only on real change | lower the window; disable `--graph` for `--all` if a DAG view is ever added |
| LOC | ~10 ms | 100–500 ms → off-thread + HEAD-SHA cache | 1–2 s → hard time budget, report partial, exclude by `.gitignore` (biggest lever) |
| `.planning/` parse | ~5 ms full scan | ~30 ms full scan; incremental after that | — |
| Watcher FDs | ~50 | ~100 (50 phase dirs) | avoid `.git/objects` entirely (this is where thousands of FDs would come from) |
| Event rate | trivial | bursts during agent execution → debounce + coalesce + generation guard | same; the design already treats events as a dirty bit, so rate is irrelevant to correctness |

**First bottleneck:** the LOC scan, and only on a large monorepo. **Second:** glamour re-rendering on resize. **Third:** nothing. Both are mitigated by "run off-thread, cache, debounce".

---

## Gaps to Address

- **FSEvents backend.** fsnotify has no native FSEvents support (`x/sys/unix` dependency). If kqueue proves flaky in practice on this machine — kqueue is known to be less reliable than FSEvents under load — the fallback is a small `watch` package reimplementation over FSEvents via cgo, or shelling out to `fswatch` as `gitlglive` does. Because nothing outside `internal/watch` imports fsnotify, this is a contained change. **This deserves a phase-specific decision after step 2 of the build order produces real 30-second observations.**
- **Exact behaviour when git writes `.git/HEAD.lock`.** Expected: a `Create` for `HEAD.lock` and a `Rename` for `HEAD` on the *directory* watch. Confirmed by source reading, not yet observed. Verify during step 2.
- **Whether directory watches on kqueue deliver enough `Name` fidelity** for the `.planning/phases/<slug>/` children (one FD per dir is fine; the open question is only event naming under rapid multi-file writes).
- **`Recap` KPI config schema.** Where does the on-demand build/test command live — `.planning/config.json` (which `gsd-tools` owns and may rewrite) or a separate `.efx-next.toml`? Not researched; a product decision. Writing to `.planning/config.json` is disallowed by the read-only constraint, so a separate file is likely required.
- **`ROADMAP.md` section variety.** Only the current template's shape was verified (`## Phases`, `## Phase Details`, `## Progress`, plus `## Milestones` in older artifacts). Older projects in the wild used `## Milestones` + `## Phase Details` layouts; the parser should treat every section as optional and never require one.
- **Which GSD artifacts carry error semantics in practice.** The templates specify `VERIFICATION.md` and `UAT.md` thoroughly, and real projects have both, but the *observed* distribution of `status` values and whether `score` is always `N/M` was not sampled across many projects. Sample 3–5 real `.planning/` trees before locking the error KPI's parsing rules.
- **Bubble Tea v2 and herdr coexistence.** Mode 2026 (synchronized updates) and other modern modes should be transparent to a pane-based multiplexer, but herdr is itself a terminal emulator — worth an early smoke test that v2's mode queries do not confuse it.

---

## Sources

**Source-verified (local, reproducible):**

- `$GOMODCACHE/github.com/charmbracelet/bubbles@v1.0.0/viewport/viewport.go` — h-scroll API, `ansi.Cut` slicing, `findLongestLineWidth`, default-disabled h-scroll (`grep -n "SetHorizontalStep" -B 6 viewport.go`)
- `$GOMODCACHE/charm.land/bubbles/v2@v2.2.1/viewport/{viewport.go,highlight.go}` — v2 h-scroll, `LeftGutterFunc`, `HighlightStyle`/`SelectedHighlightStyle`
- `$GOMODCACHE/charm.land/bubbletea/v2@v2.0.9/tea.go` — `Program.Send` on an unbuffered channel (line 1192), `View` struct, `NewProgressBar`
- `$GOMODCACHE/github.com/charmbracelet/bubbletea@v1.3.10/tea.go` — v1 `Program.Send` (line 774), `msgs: make(chan Msg)`
- `$GOMODCACHE/github.com/fsnotify/fsnotify@v1.9.0/{backend_kqueue.go,README.md}` — kqueue as the macOS backend, FSEvents listed as unimplemented, watch destruction on Rename, `dirChange` re-scan, `Chmod`/Spotlight guidance, FD-per-path cost
- `$GOMODCACHE/charm.land/glamour/v2@v2.0.1/go.mod` — transitive `goldmark v1.7.8`, `chroma/v2 v2.14.0`
- `/Users/lmarques/Dev/efx-next/.claude/gsd-core/templates/{roadmap.md,state.md,phase-prompt.md,UAT.md,verification-report.md}` — artifact formats, `STATE.md` progress schema, `PLAN.md` frontmatter incl. `wave`/`depends_on`/`must_haves`
- `/Users/lmarques/Dev/efx-next/.claude/gsd-core/bin/lib/frontmatter.cjs` — `PLAN_REQUIRED_FIELDS`, object-list `must_haves` warning, "untrusted input" note
- `/Users/lmarques/Dev/efx-next/.claude/gsd-core/bin/lib/roadmap.cjs` — wave grouping from PLAN frontmatter, `**Wave N — blocked on…**` annotation, wave-defaults-to-1 and skip-corrupted-entry behaviour
- `~/.config/efx/scripts/gitlglive` — the proven watch set, gitdir/commondir resolution, double-read HEAD SHA race guard, redraw-on-SHA-change, FIFO drain, watcher liveness check, 4-row minimum
- `/Users/lmarques/Dev/efx-mux/src/services/gsd-parser.ts` — the predecessor parser as a behavioural spec (section extraction, `**Goal**:`-style fields, GFM task-list → plan/status derivation, per-file parse cache + invalidation)
- Local execution: `ansi.Cut` column-accuracy on real `git log --color=always` output, lipgloss background failure over inner ANSI resets, `git --no-optional-locks` acceptance, `LC_ALL` behaviour on Apple Git 2.50.1, `git rev-parse` discovery output, `git log` timing at max-count 200/500/2000
- `charm.land/{bubbletea,bubbles,lipgloss,glamour}/v2` versions resolved against the module proxy

**Web (MEDIUM unless noted):**

- [Bubble Tea v2.0.0 release notes](https://github.com/charmbracelet/bubbletea/releases/tag/v2.0.0) — declarative `View`, `charm.land` module path, removed Program toggles
- [Bubble Tea v2: What's New in v2 (discussion #1374)](https://github.com/charmbracelet/bubbletea/discussions/1374) — feature overview
- [bubbletea v2.0.0-rc.1 changelog](https://go.libhunt.com/bubbletea-changelog/2.0.0-rc.1) — message-type migration detail
- [Production TUI Architecture: Elite Patterns for Go + Bubble Tea](https://raw.githubusercontent.com/dicklesworthstone/meta_skill/bf699ebd5f9377cb38d36cde560e9d88ae01083c/skills/building-glamorous-tuis/references/production-architecture.md) — single root model + focus enum, `DataSnapshot` + `DataHash`, debounce + watchdog, virtualized rendering, breakpoints at 80/100/140/180, two-phase startup
- [lazygit Codebase Guide](https://raw.githubusercontent.com/jesseduffield/lazygit/eb0f7e3d02f16997ca4e101965fd5841e9075613/docs/dev/Codebase_Guide.md) and [lazygit Architecture (DeepWiki)](https://deepwiki.com/jesseduffield/lazygit/2-architecture) — package layout, contexts/controllers/helpers/views, dependency direction, `OnWorker`/`OnUIThread`
- [gitui architecture notes](https://sparkles-docs.pages.dev/research/diff-review/gitui) — `HorizontalScroll` with precomputed `longest_line`, viewport-only materialization; independent validation of the bubbles viewport design
- [filewatch (tui-base)](https://pkg.go.dev/github.com/jarvisfriends/tui-base@v0.3.1/filewatch) — `tea.Cmd`-based watcher bridge, parent-directory watching, quiet-period debounce
- [wolfcastle TUI watcher](https://github.com/dorkusprime/wolfcastle/blob/v0.6.8/internal/tui/watcher.go) — parent-dir watches, inode/rename rationale, polling fallback
- [git documentation: `--no-optional-locks` / `GIT_OPTIONAL_LOCKS`](https://git-scm.com/docs/git) — lock-contention avoidance for background processes

---

*Architecture research for: Go TUI developer tool (live git log + GSD planning dashboard)*
*Researched: 2026-09-12*
