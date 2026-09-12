# Pitfalls Research

**Domain:** Go terminal-UI developer tool — live git log (fsnotify on `.git` internals) + deterministic GSD recap dashboard (`.planning/` markdown), single binary, bubbletea/lipgloss/glamour/bubbles, git via shell-out
**Researched:** 2026-09-12
**Overall confidence:** MEDIUM — mechanisms verified against official docs, fsnotify backend source, and git's own commit/race history; some user-facing symptoms come from single-source community reports (flagged LOW inline)

## How to Use This Document

Phases below are referenced by capability, not number. The roadmap should map them to something like:

- **[P1] Watcher + git-log foundation** — resolve git dirs, watch `.git` internals, exec git, event loop
- **[P2] Log navigation + rendering** — vertical/horizontal scroll, selection, narrow panes, time-ago
- **[P3] GSD recap parser + live refresh** — `.planning/` parsing, half-written files, glamour
- **[P4] KPI dashboard** — LOC, verification errors, per-project command (build/test on keypress)
- **[P5] Subcommands + hardening** — `efx-next log`/`recap`, standalone terminals, crash safety

The single most important structural fact in this document: **the proven `gitlglive` model does not port verbatim to fsnotify on macOS.** `gitlglive` uses `fswatch`, whose macOS default backend is FSEvents (verified locally: `fswatch 1.22.0` advertises `fsevents_monitor` / `kqueue_monitor` / `poll_monitor`). FSEvents is directory-level, so watching *file paths* survives git's atomic-rename ref updates. fsnotify on macOS uses **kqueue** (FSEvents is still "needs x/sys/unix support" in the official README), which allocates **one fd per watched entry** and **drops the watch when the file is renamed or removed**. Every section (a)–(d) below flows from that difference.

---

## Critical Pitfalls

### Pitfall C1: Watching ref files directly — the watch dies on the first atomic rename

**What goes wrong:**
The log freezes after the first commit/checkout, then "works again after restart". The watcher got no events after git updated the ref.

**Why it happens:**
Git updates refs (and HEAD) via lockfile + `rename()` (`commit_lock_file()`), which replaces the inode. fsnotify's own README says watching individual files "is generally not recommended"; on kqueue the backend explicitly calls `w.remove(event.Name)` when it sees `Rename` or `Remove` (`readEvents` in `backend_kqueue.go`). So a watch added on `refs/heads/main` is silently deleted the first time that ref moves. The `gitlglive` script does not hit this because fswatch/FSEvents watches at directory level — this is the #1 regression risk of the port.

**How to avoid:**
- Watch **directories**, filter by basename: `Add(filepath.Dir(path))` then match `filepath.Base(event.Name)`.
- Match with the bitmask API (`event.Has(fsnotify.Write)`, `... | Create | Rename`), never `==` or string matching.
- Treat `Remove`/`Rename` as "re-arm": re-`Add` any watch path that vanished (and reconcile after every event, cheaply).
- Do not rely on catching the ref file itself: also treat `logs/HEAD` (append-only reflog) and `HEAD` as primary signals, and always confirm with a HEAD sha re-read before redrawing.

**Warning signs:**
Live log updates exactly once per process start; a watch added before the first commit stops firing after commit #2; `fsnotify` emits `Rename`/`Remove` for paths you did not expect to change.

**Phase to address:**
P1 — this is the foundation; a design that gets this wrong invalidates the whole liveness promise.

---

### Pitfall C2: Watching the working tree, or `.git` recursively — event storms and fd blow-up

**What goes wrong:**
Idle CPU climbs, the event channel floods on every commit/checkout, and in extreme cases `Add` fails with "too many open files". Commit bursts drown the UI in redundant redraws.

**Why it happens:**
- A `git checkout` triggers *hundreds* of WRITE/REMOVE events; a commit touches `.git/index`, refs, and reflogs; `git gc` rewrites `packed-refs` wholesale.
- fsnotify on macOS/kqueue allocates **one file descriptor per watched entry** — the README's example: a directory holding five files consumes six descriptors. `Add(dir)` reads only the immediate entries (no recursion), but it opens a watch for *each* immediate entry, **including subdirectories** (verified in `backend_kqueue.go`, `watchDirectoryFiles`). Recursively adding `.git` would open an fd per loose object: catastrophic.
- On Linux, `fs.inotify.max_queued_events` (default 16384) overflows under bursts, surfacing `ErrEventOverflow`; the fsnotify `Events` channel is **unbuffered by default**, so a slow consumer blocks and drops events (`NewBufferedWatcher` exists for exactly this).

**How to avoid:**
- Watch an explicit **allowlist**, never a tree: `$gitdir/HEAD`, `$commondir/logs/HEAD`, the parent dir of the current ref (or `$commondir/refs/heads`), plus `$gitdir` only if needed for HEAD renames. Never `Add(".git")` recursively; never touch the working tree — this is the `gitlglive` rule and it must survive the port.
- Filter events by basename and op; drop `Chmod` (Spotlight, AV, backup, and git itself generate pure noise — fsnotify docs: "it's typically best to ignore Chmod events"), drop `*.lock` (`index.lock`, `packed-refs.lock`, `refs/**/*.lock` appear and vanish constantly).
- Coalesce: one debounce window per burst (200–500 ms is the range used by real tools: beads 500 ms + a Go fsnotify watcher on `.git/refs/heads` + `.git/HEAD`; codediff.nvim 500 ms), then do the `gitlglive` stability check (re-read HEAD sha; redraw only if changed).
- Use a buffered watcher (`fsnotify.NewBufferedWatcher(n)`, e.g. 1024) and always drain `Errors` in its own goroutine.
- Count fds on target repos: on macOS with kqueue, watching `refs/heads` costs **N+1 fds for N branches**. This machine has a raised soft limit (verified: `ulimit -n` = 1048576), but macOS defaults are commonly 256 — never assume. gitui shipped `--polling` specifically for users hitting fd limits, and fsnotify 1.10.x fixed a kqueue fd leak (#740) and made one bad entry no longer abort `Add` for the whole directory (#748) — pin >= 1.10.1.

**Warning signs:**
Idle CPU > ~0.5%; redraw count > 1 per commit; `lsof -p` fd count growing across events; `ErrEventOverflow` in the error channel; `Add` returning ENFILE/EMFILE on large repos.

**Phase to address:**
P1 (watcher design), re-verified in P5 with a soak test.

---

### Pitfall C3: Assuming loose refs exist — packed refs, unborn branches, detached HEAD

**What goes wrong:**
Works in the dev repo, silently goes stale in a repo where `git gc`/`git pack-refs` ran: there is no loose `refs/heads/x` file to watch, so no event ever fires for that branch. Similarly, a fresh repo with no commits has an unborn HEAD (`git rev-parse --verify HEAD` fails), and detached HEAD has no branch ref at all.

**Why it happens:**
`git gc` / `pack-refs --all` rewrites `packed-refs` and prunes loose refs; a later ref update may write a loose ref again that overrides the packed entry. `gitlglive` already knows this: when the ref file does not exist it falls back to watching the **parent directory** of the ref, in both `$gitdir` and `$commondir`.

**How to avoid:**
- Resolve paths with git plumbing, never by assumption: `git rev-parse --absolute-git-dir`, `--git-common-dir`, and `--git-path <name>`; per-worktree HEAD lives under `$gitdir`, shared refs under `$commondir`.
- If `$ref` doesn't exist, watch its parent directory; also always keep `HEAD` and `logs/HEAD` in the watch set — the reflog changes on commit/checkout/reset even when refs move between packed and loose storage.
- Treat `packed-refs` itself as an optional extra signal (it lives in `$commondir`, is rewritten by gc), but do not depend on it for redraws: `rev-parse` + sha compare is the source of truth.
- Handle unborn HEAD as a first-class state ("no commits yet"), not an error.

**Warning signs:**
Stale view on repos older than a week (gc has run there); working in the fresh repo but not in a clone with `--mirror`/many branches; `rev-parse` errors printed on empty repos.

**Phase to address:**
P1.

---

### Pitfall C4: Reading git state while git is still writing it

**What goes wrong:**
A redraw renders a state that never existed: ref updated but reflog not yet, index half-written, two different HEADs in one screen. Readers race git's multi-file, non-atomic ref transactions.

**Why it happens:**
Git guarantees per-file atomicity (lock + rename) but **no cross-file atomicity** — the ordering between index, refs, and reflogs is only "expected to hold" on a local filesystem. Watcher events fire mid-transaction.

**How to avoid:**
- Keep the `gitlglive` double-read protocol: read HEAD sha → run the log command → re-read HEAD sha; if changed (up to N attempts, gitlglive uses 4), retry. Never render from a single read.
- Only redraw when the sha actually changed; treat events as *hints*, the sha compare as *truth*.
- Debounce the burst before reading (C2) so you read after the transaction settles, not during it.
- Consider a run-generation counter: tag each async `git log` result with the generation it started in; discard results whose generation is stale (this also fixes C8's stale-response variant).

**Warning signs:**
Rare "torn" frames (duplicate or missing commits) under fast rebases; log showing a sha whose subject doesn't match; intermittent duplicate first lines.

**Phase to address:**
P1.

---

### Pitfall C5: Shelling out to git without hardening the environment

**What goes wrong:**
The TUI hangs with a pager waiting for input; parsing breaks in a French/UTF-8 locale; raw ANSI codes break horizontal slicing; `git status`-like calls write `.git/index` and take `index.lock`, causing contention with the user's own git commands and self-triggered watch events; huge repos make `git log` slow enough to stall input.

**Why it happens:**
Git's behavior depends on environment (`PAGER`, `GIT_PAGER`, locale, color config, `core.quotepath`) and on which plumbing/porcelain you call. `git log --graph` output is full of color SGR and box-drawing characters; naive byte slicing of it corrupts the terminal.

**How to avoid:**
- `--no-pager` on every invocation (`gitlglive` does this) or run with `GIT_PAGER=cat`; also `GIT_TERMINAL_PROMPT=0` so nothing can prompt, and `GIT_OPTIONAL_LOCKS=0` (equivalent to `--no-optional-locks`, git >= 2.15) so any status-like call cannot refresh/write `.git/index` as a side effect — currently this only affects `status`, but that's exactly the call that causes `index.lock` contention. Precedent: cmux and orchestkit added `--no-optional-locks` to all background `git status` calls.
- Fix the parse environment: `LC_ALL=C`, `TZ=UTC` (or read `%at` and format yourself), and do not rely on `NO_COLOR` — git does not consistently honor it (community reports, LOW). Control color explicitly: `--no-color` when parsing, or `--color=always` **only** when the renderer is ANSI-aware (see M8).
- Use plumbing for truth (`rev-parse`, `for-each-ref`, `log --format=...` with explicit separators such as `%x1f`/`%x00`) rather than scraping porcelain.
- Always bound cost: `--max-count`, `--no-walk`, and run git only in a `tea.Cmd` goroutine, never in `Update`/`View` (C7).
- Do not build command lines by string concatenation; use `exec.Command(name, args...)`. The per-project build/test command (P4) is *intentionally* a shell command from config — run it explicitly via `sh -c` (documented as a trusted, user-owned config value), never by splicing repo or commit data into a shell string.
- Support detached HEAD (`rev-parse --abbrev-ref HEAD` returns `HEAD`) and bare-ish/unborn states explicitly.

**Warning signs:**
Any `git log` without `--no-pager` in a code review; parsing code that uses `strings.Split(out, " ")` or `len(line)`; pager appearing in `ps` during TUI use; `index.lock` errors reported to the user when efx-next is running.

**Phase to address:**
P1 (log path), P4 (config command), P5 (audit).

---

### Pitfall C6: Rendering untrusted text into the terminal (escape-sequence injection)

**What goes wrong:**
A commit subject, branch name, tag, or `.planning/` markdown containing ANSI/OSC sequences hijacks the terminal: changes the window title, clobbers the clipboard via OSC 52, moves the cursor, clears the screen, or injects fake colors that break alignment. The TUI's own layout is corrupted by content it merely displayed.

**Why it happens:**
bubbletea and lipgloss are not sanitizers: they pass through whatever string `View()` returns. Content from git (authored by anyone, including agents) and `.planning/` files (written by tooling) is untrusted input crossing into a TTY.

**How to avoid:**
- Sanitize every external string before rendering: strip or replace C0/C1 control bytes (keep `\n` where intended), and specifically neutralize `ESC`/`\x9b` and OSC (`\x1b]`) sequences.
- Apply the same treatment to glamour-rendered markdown input, and to values extracted from frontmatter.
- Do this at a single choke point (a `sanitize(s string) string` applied at parse boundaries), so the rule is testable and cannot be forgotten per-view.
- If content must be shown verbatim, show a visible placeholder for control sequences rather than passing them through.

**Warning signs:**
A commit with "weird colors" in `git log` breaks the pane; grep the test corpus for `\x1b`; fuzzing `View()` with `\x1b]52;c;...` payloads.

**Phase to address:**
P1 (commit subject/branch path), P3 (markdown), P5 (audit).

---

### Pitfall C7: Bubbletea render-loop violations (expensive View, blocking Update, stdout logging)

**What goes wrong:**
Keystrokes lag, CPU spikes on every file event, the pane flickers. A first-frame hang where the whole TUI appears frozen until a keypress.

**Why it happens:**
- `View()` is called on every message; rebuilding a 10k-line styled string per frame is O(n) per keystroke.
- The known hang: the **first** lipgloss terminal query (`AdaptiveColor`, `HasDarkBackground`) can block the render loop while termenv reads the terminal — bubbletea >= v0.27.1 ships a workaround, but pre-querying before `tea.NewProgram` is the robust habit. `sync.Once` background detection has been observed timing out under load.
- Doing git execs, `glamour.Render`, or `fsnotify.Add` inline in `Update` freezes the event loop; real projects (agent-factory) had to move slow captures off the loop.
- Logging to stdout corrupts the TUI ("You can't really log to stdout with Bubble Tea because your TUI is busy occupying that") — use a log file.

**How to avoid:**
- Cache the rendered string keyed by `(content generation, width)`; recompose only when either changes. Render only the visible window (viewport already does this), and use `strings.Builder` with `Grow` for assembly (measured pattern: ~920 ns/op vs ~2850 ns/op for `fmt.Sprintf` rebuilds).
- Do all git exec + file parsing in `tea.Cmd` goroutines; deliver results as messages. Never block in `Update`/`View`.
- Debounce watcher events into one message per burst (single-flight), so one commit = one render.
- Pre-warm color detection (`_ = lipgloss.HasDarkBackground()`) before `tea.NewProgram`; keep bubbletea current (renderer alt-screen fixes landed in v1.2.3/v1.2.4).
- Log to a file (`$XDG_STATE_HOME/efx-next/log`), never stdout/stderr.
- Do not chase frame rate: bubbletea already coalesces frames (60 fps cap by default) and the deprecated `Sync`/`HighPerformanceRendering` machinery is not the fix for lag — a cheaper `View` is. Raising FPS or forcing syncs only multiplies the cost of an expensive `View`.

**Warning signs:**
CPU burning while idle at a prompt; `View` appearing in a pprof CPU profile; p99 key latency growing with history length; first keypress after startup taking > 500 ms; `WithFPS`/`Sync` calls appearing in a performance fix.

**Phase to address:**
P2 (log rendering), P3 (markdown), enforced as a rule from P1.

---

### Pitfall C8: Terminal left in alt-screen/raw mode (panic, non-renderer goroutine, kill)

**What goes wrong:**
After a crash the pane is unusable: no echo, no alt-screen exit, garbage on exit. Users blame the tool and lose trust in a "pane-resident" utility.

**Why it happens:**
bubbletea recovers panics *by default* (prints stack, disables raw mode, exits alt screen), but `WithoutCatchPanics()` disables that ("the terminal will be in a fairly unusable state after a panic"). More importantly, a panic in **your own worker goroutine** (watcher, exec orchestrator) is not caught by bubbletea's recovery and kills the process mid-raw-mode. `SIGKILL` can never be handled — the mitigation is that the next render must be able to recover, plus a documented `reset` instruction. Known alt-screen renderer bugs exist (#573 resize artifacts, copy/paste breakage reports in some terminals), so keep bubbletea patched.

**How to avoid:**
- Never set `WithoutCatchPanics`; add `defer p.ReleaseTerminal()`-style cleanup in `main` and a deferred restore that writes `\033[?25h\033[?1049l` (the escape sequence pair `gitlglive` restores in its `always` block) as a belt-and-braces fallback.
- Recover in every goroutine you spawn (a small `guard()` wrapper), or route all panics to `p.Kill()`.
- Handle SIGINT/SIGTERM through bubbletea; for SIGHUP (pane closed) assume the terminal is gone but still close watchers/exec children.
- Test: `kill -INT` during rendering, panic injected in the watcher goroutine, and a forced `os.Exit` path.

**Warning signs:**
Any `go func` without a recover in a file that touches the model; terminal needing `reset` after a crash; issues reproducing "terminal stuck" reports.

**Phase to address:**
P1 (skeleton), verified in P5.

---

### Pitfall C9: Relative timestamps are stale by construction (zero events ≠ zero staleness)

**What goes wrong:**
The pane has been open overnight and still says "2 minutes ago". The zero-polling promise was interpreted so literally that even the *display* never refreshes.

**Why it happens:**
"Redraw only on filesystem events" (correct for CPU) collides with a display value that is a function of wall-clock time, not of files. No fs event will ever fire for the passage of time. The turborepo TUI shows the canonical shape: a Tick event exists in the loop, but it is explicitly not treated as a render trigger unless something changed.

**How to avoid:**
- A single long ticker (60 s is enough) that recomputes relative labels and triggers a render **only if a rendered label actually changed** (compute new strings, compare with the cached render, skip if equal). This is a display timer, not a filesystem poll — document it that way so the "zero polling" invariant stays honest.
- Use a monotonic source (`time.Ticker`) for the cadence; read wall-clock time only to compute the label (a wall-clock jump backward must not stall the TUI).
- Fall back to an absolute date for ages beyond a threshold (the zfin pattern: prefix the date when the timestamp is not from today).
- Inject "now" into the render function for testability instead of calling `time.Now()` deep inside the view.

**Warning signs:**
Idle-CPU measurement ~0 but labels frozen; tests that cannot assert on relative output; a tick that causes a redraw every minute even when nothing changed.

**Phase to address:**
P2.

---

### Pitfall C10: Reading `.planning/` artifacts while an agent is mid-write

**What goes wrong:**
The recap flickers, shows empty frontmatter, or crashes a parser while Claude Code writes a phase file. A three-line YAML frontmatter arrives half-written; a file disappears then reappears (atomic rename) or is truncated in place.

**Why it happens:**
Writers differ: some tools write in place (torn reads possible), others temp+rename (file briefly missing, readers must handle ENOENT and re-read). Watch events fire on every intermediate state — editors and agents produce create/write/chmod bursts per save.

**How to avoid:**
- Parse defensively: on parse/validation failure, **keep the last good snapshot** and show it (with its age), never blank the pane or surface a raw error as the main view.
- Retry with backoff (3 attempts, ~50–150 ms) on parse errors; optionally re-hash after reading and retry if the content changed mid-read.
- Debounce `.planning/` events 150–500 ms and dedupe by content hash so mtime-only touches don't churn the UI.
- Watch directories (`.planning/`, `phases/NN-slug/`), not the artifact files, so rename-replace (which Claude Code may do) doesn't kill watches (C1).
- Treat "file missing" as a normal state during a rename window, not as deletion; only drop a phase from the tree after a quiet period or a second look.

**Warning signs:**
Recap emptying during agent runs; parser errors logged that self-resolve a moment later; `SetContent` thrash in logs; frontmatter with a missing closing `---`.

**Phase to address:**
P3.

---

## Moderate Pitfalls

### Pitfall M1: glamour in a narrow pane (width, wrapping, cost)

**What goes wrong:**
Markdown tables and code blocks overflow the pane or wrap badly at 30–40 columns; `glamour.Render` is called on every watcher event and costs milliseconds; list indentation produces extra blank lines (a real v0.8.0 width bug, `WordWrap - Indent*Margin`).

**Why it happens:**
glamour wraps *prose* to `WithWordWrap(width)` (default 80) but leaves code blocks, long URLs, and tables at natural width. It also does not know the terminal width unless told.

**How to avoid:**
- Always pass the **current** width (`WithWordWrap(viewportWidth)`) and re-render on width change, not just content change; cache by `(contentHash, width)`.
- Post-process with an ANSI-aware hard wrap (`ansi.Hardwrap(line, width, true)` — preserve leading whitespace) rather than truncating, so nothing is silently lost.
- Set a minimum render width and degrade to plain wrapped text below it (a known pattern: `MinWidthForMarkdown = 30`, and tell the caller which mode produced the output so ANSI in the text can be distinguished from ANSI glamour emitted).
- Keep tables wrapping on (`WithTableWrap(true)`).
- Prefer charm v2 glamour if the project adopts the v2 stack (wrapping rewritten on `lipgloss.Wrap`, better multi-byte/emoji handling, OSC 8 links) — but do not mix v1 and v2 imports (M4).

**Warning signs:**
Horizontal overflow only on markdown views; `Render` in CPU profiles during idle; extra blank lines under lists; a URL or code line forcing the pane wider than the terminal.

**Phase to address:**
P3.

---

### Pitfall M2: Width math with wide/emoji characters and ANSI codes

**What goes wrong:**
Borders misalign, truncation cuts mid-escape, horizontal scroll lands on the wrong column, and CJK/emoji columns drift.

**Why it happens:**
`len()` counts bytes, `len([]rune())` counts runes; both are wrong for display cells. lipgloss mis-measured some emoji/ZWJ sequences in v1.1.0 (issue #562 — disputed by the maintainer as a terminal-side issue; PR #563 adds a `go-runewidth` fallback for emoji/symbol ranges; CJK is already correct). Other sources of drift: Unicode line separators (U+2028/2029/0085) counted as inline but rendered as breaks, skin-tone/ZWJ modifiers, invisible spacers.

**How to avoid:**
- Use `lipgloss.Width()`/`Size()` everywhere; never `len()`.
- Slice with the ANSI-aware cut used by bubbles viewport internally (`ansi.Cut`) — it survives escape sequences and double-width runes.
- Set `RUNEWIDTH_EASTASIAN=0` in CJK locales; normalize input text and strip emoji modifiers for aligned columns.
- Add a golden-file test with a corpus of emoji, CJK, combining accents, and colored graph lines.

**Warning signs:**
Boxes that are 1 column wider only for some commits; horizontal scroll that cuts a colored sequence; misalignment reported by a CJK user.

**Phase to address:**
P2.

---

### Pitfall M3: bubbles viewport used as-is (SetContent cost, no wrapping, horizontal scroll off by default)

**What goes wrong:**
`SetContent` called per frame re-splits the whole 10k-line string and recomputes the longest line width every time; scroll height is wrong because the model has no concept of wrapped lines; horizontal scroll silently does nothing.

**Why it happens:**
`SetContent` normalizes CRLF, splits lines, and calls `findLongestLineWidth` synchronously — fine on content change, expensive per frame. It does **not** wrap, and on v1 horizontal scrolling is **disabled by default** (`SetHorizontalStep(0)`). Width/Height set inside the viewport's own `Style` are ignored (they conflict with the model's fields).

**How to avoid:**
- Call `SetContent` only when content or width actually changed; pre-wrap with `lipgloss.NewStyle().Width(w).Render(content)` if you need wrap-aware scrolling, or accept no-wrap + horizontal scroll (the product requirement favors the latter).
- Enable horizontal scrolling explicitly (`SetHorizontalStep(n)`), use `SetXOffset`/`ScrollLeft`/`ScrollRight`, and drive the scroll percent indicator from `HorizontalScrollPercent()`.
- For a 10k-commit history, do not feed the whole history to `SetContent` eagerly; page it (load in chunks as the user approaches the bottom/top) and keep the full history in the model.
- Do not use `HighPerformanceRendering`/`Sync`/`ViewDown`/`ViewUp` — deprecated in bubbletea v1, with no v2 replacement.

**Warning signs:**
Right-arrow doing nothing; scrollbar/percent not moving; per-frame CPU scaling with history length; wrap-related off-by-N scroll jumps.

**Phase to address:**
P2.

---

### Pitfall M4: Mixing charm v1 and v2 (this is now a live fork in the ecosystem)

**What goes wrong:**
Compile errors, subtle behavior differences, and duplicated dependencies when some packages are `github.com/charmbracelet/...@v1` and others are `charm.land/.../v2`. bubbletea v2 changed `View()` to return a `tea.View` struct (AltScreen/MouseMode/WindowTitle are declarative fields — `tea.WithAltScreen` is gone), made key messages interfaces (`KeyPressMsg`, `msg.Type`→`Code`, `Runes`→`Text`, space is `"space"`), moved mouse data behind `msg.Mouse()`, and removed `WithInputTTY`/`WithANSICompressor`. bubbles v2 moved to functional options/setters; glamour v2 exists too.

**Why it happens:**
The v2 generation (charm.land, ~Feb 2026) is recent; tutorials, examples, and most existing code target v1. Dependabot-style upgrades land halfway across the ecosystem.

**How to avoid:**
- Decide v1 vs v2 **at project start** (P1) and pin every charm dependency to the same generation. Do not "upgrade later" opportunistically mid-milestone.
- If choosing v2: `go get charm.land/bubbletea/v2 charm.land/bubbles/v2 charm.land/lipgloss/v2 charm.land/glamour/v2` and verify the altscreen/panic-restore behavior manually (it is now a View field, so a `nil`/zero View means no altscreen).
- Keep a smoke test that asserts `view.Content` (v2 testing pattern) rather than a raw string.

**Warning signs:**
Both import paths in `go.mod`; `tea.WithAltScreen` in v2 code; key handlers comparing `msg.Type`.

**Phase to address:**
P1 (decision), enforced by CI (`go mod tidy` diff).

---

### Pitfall M5: Assuming `.git` is a directory at the repo root

**What goes wrong:**
Nothing is watched in worktrees or submodules (the `.git` entry is a *file* containing `gitdir: <path>`), refs are watched in the wrong place (per-worktree HEAD vs shared refs), and the tool misses commits made from a sibling worktree.

**Why it happens:**
Linked worktrees use `$GIT_DIR = main/.git/worktrees/<id>` with `$GIT_COMMON_DIR = main/.git`; HEAD is per-worktree, but `refs/heads/*` is shared (except `refs/bisect`, `refs/worktree`, `refs/rewritten`). Submodules store their gitdir under `superproject/.git/modules/<name>`. The `gitlglive` script solves this with `git rev-parse --path-format=absolute --git-common-dir` and searching both `$gitdir` and `$commondir` — port that exactly.

**How to avoid:**
- Resolve with `git rev-parse --absolute-git-dir --git-common-dir` and `--git-path <path>`; never assume `<root>/.git`.
- Watch both `$gitdir` and `$commondir` candidates for refs/logs (dedupe the watch list, as gitlglive does with `${(u)watch}`).
- In a submodule, decide and document what is shown (the submodule's own log, resolved via its gitfile) — do not silently show the superproject.
- Test matrix: main repo, `git worktree add`, submodule, symlinked repo path.

**Warning signs:**
`os.Stat(".git").IsDir()` in code; empty watch list in a worktree; commits made in another worktree never appear.

**Phase to address:**
P1.

---

### Pitfall M6: `.git/index` churn and self-triggered reload loops

**What goes wrong:**
Idle churn every time the user's editor saves, `git status` runs, or the TUI itself shells out to a git command that touches the index. In the worst case the tool watches the index, sees its own writes, and loops.

**Why it happens:**
`git status` refreshes and writes `.git/index` by default (taking `index.lock`); editors and file watchers trigger it. Tools that poll status cause `index.lock` contention with the user's own rebase/commit (a documented complaint from build tools).

**How to avoid:**
- Do not watch `index` or `index.lock` at all; the log view needs refs/reflogs, not the index.
- Set `GIT_OPTIONAL_LOCKS=0` (or pass `--no-optional-locks`) on every git invocation the tool makes, so efx-next can never be the cause of index churn or `index.lock` errors.
- If a future view needs status, use `--porcelain=v2` and never a polling loop.

**Warning signs:**
Events arriving while the user is typing (not running git); `index.lock` errors correlating with efx-next running; the tool's own git calls appearing as event sources in a debug log.

**Phase to address:**
P1 (env hardening), P4 (if a status KPI is ever added).

---

### Pitfall M7: Naive LOC counting (inflated numbers, wrong files, slow walks)

**What goes wrong:**
The KPI shows a number 3–10× reality (node_modules, vendor, dist, lockfiles), changes for reasons unrelated to the project, or takes seconds on a large tree and stutters the TUI.

**Why it happens:**
Naive counters recurse and count newlines without ignore rules; `.gitignore` awareness is not automatic in many tools (cloc needs explicit `--exclude-dir`; tokei is gitignore-aware by default). Exclude patterns match literal path segments, not substrings (excluding `fixtures` does not exclude `__fixtures__`). Generated dirs not in `.gitignore` (`.next`, `.nuxt`, `out`) inflate silently; lockfiles alone can contribute tens of thousands of lines; extension-based language detection misclassifies; binaries must be skipped.

**How to avoid:**
- Count **tracked files only** via `git ls-files` (optionally `--cached --others --exclude-standard`), which inherits git's own ignore semantics for free, or implement a gitignore-aware walk and honor `.gitignore`/`.tokeignore`-style rules plus a hard-coded vendor/build exclusion list (`node_modules`, `vendor`, `dist`, `build`, `target`, `.venv`, `__pycache__`).
- Report the meaningful figure (code lines, not code+comment+blank) and label it as approximate ("Lines of code is an imperfect metric", tokei's own docs).
- Skip files above a size threshold and binary files; cap per-file line counts to avoid a minified bundle dominating the number.
- Compute asynchronously (a `tea.Cmd`), cache by tree generation, and never on the watcher redraw path — LOC is exactly the kind of heavy work that would break the zero-idle-CPU promise.

**Warning signs:**
LOC far above a hand count; numbers jumping by thousands after `npm install`; the recap freezing when the dashboard opens; counting files under `.git/objects` or `target/`.

**Phase to address:**
P4.

---

### Pitfall M8: `git log --graph` and horizontal scrolling don't compose naively

**What goes wrong:**
Horizontal scroll corrupts colored output, the graph column disappears when scrolled (leaving branch lines attached to nothing), the graph layout is unreadable at narrow widths, and vertical slice boundaries land mid-escape sequence.

**Why it happens:**
`--graph` emits box-drawing characters interleaved with SGR color codes; each rendered line is a sequence of cells, with the graph occupying a variable-width prefix. Byte slicing breaks escapes (see M2). Scrolling right past the graph desynchronizes branch lines from their commit lines.

**How to avoid:**
- Always slice ANSI-aware (`ansi.Cut`) and compute widths with `lipgloss.Width`; never index bytes.
- Pin or re-emit the graph column when scrolled, or drop the graph below a width threshold and switch to a plain `--format` log (a documented degradation, not a silent failure).
- Use the exact `gitlglive` format string as the baseline (`%h - (%ar) %s - %an %d` with `--color=always`) since it is the proven, colored, one-line-per-commit shape; only the graph is optional.
- Cap `--max-count` and paginate; do not materialize the full history for `--graph` on huge repos.

**Warning signs:**
Garbled colors after scrolling; branch lines that visually detach; CPU spikes proportional to history size when scrolling.

**Phase to address:**
P2.

---

### Pitfall M9: Watcher silently degrades (network mounts, WSL, containers, overflow)

**What goes wrong:**
The tool looks alive but is permanently stale: fsnotify gets no events on NFS/SMB/FUSE/`/proc`-like filesystems, inotify can exceed limits or overflow, and overlayfs can close the watcher reporting only through `Errors`.

**Why it happens:**
fsnotify's README is explicit that notifications do not work on network filesystems; kernel queues overflow under bursts (`ErrEventOverflow`); some filesystems close the watcher silently. `gitlglive` guards against watcher death with `kill -0 $fs_pid` after each event; fsnotify's equivalent is the `Errors` channel.

**How to avoid:**
- Never ignore the `Errors` channel: surface a visible "watcher degraded" banner and, like gitui (`--polling`) and beads (`BEADS_WATCHER_FALLBACK`, 5 s fallback), offer an explicit opt-out to polling rather than failing silently.
- Keep the manual refresh key (`r`, as in gitlglive) — it is the always-available escape hatch.
- Re-verify watcher liveness after events (cheap: errors channel + a watch-count sanity check), and surface a persistent hint instead of pretending to be live.

**Warning signs:**
Zero events on a repo on an external drive; `ErrEventOverflow` in logs; users on WSL/network mounts reporting "not updating".

**Phase to address:**
P5 (standalone hardening), with hooks built in P1.

---

### Pitfall M10: Child processes and goroutines leak on cancel/quit

**What goes wrong:**
`ps` keeps showing `git` processes after quit; zombies accumulate over a session; quitting appears to hang; a cancelled build/test command keeps running in the background and later writes to a dead pipe.

**Why it happens:**
`exec.CommandContext` cancels by killing only the **direct child**, and with `SIGKILL`; grandchildren survive unless put in their own process group. `Wait()`/`Run()` must follow `Start()` or the wait goroutine leaks forever. `Wait()` can block long after the context expired when grandchildren inherited stdout/stderr pipes (golang/go#21922) — Go 1.20's `Cmd.Cancel` + `Cmd.WaitDelay` exist precisely to bound this. Sharing one cancellable context across commands means the first command to finish kills the others.

**How to avoid:**
- Derive a **per-command** context from the program context; never share one cancellable context across concurrent git invocations.
- Set `Cmd.Cancel` (SIGTERM first, then let `WaitDelay` escalate) and `Cmd.WaitDelay` (e.g. 2 s); always `Wait()` on every command.
- On quit: cancel the context, wait for in-flight commands with a bounded timeout, close the watcher, then exit — bubbletea's shutdown path must not race the exec cleanup.
- For the configurable build/test command (P4) which may spawn children, run it in its own process group and kill the group; treat "command still running" as a state the TUI shows and can cancel.
- Distinguish intentional cancellation from failure by checking `ctx.Err()`, not the error string.

**Warning signs:**
Goroutine count (pprof) grows with events or with cancels; `ps` shows orphaned `git`/build processes after quit; a cancel key that does not stop the KPI command.

**Phase to address:**
P1 (git exec), P4 (config command).

---

## Minor Pitfalls

### Pitfall m1: Too-narrow panes and minimum-size handling
**What goes wrong:** Rendering garbles at 10–20 columns; the tool "works" but is unreadable in a herdr split.
**Prevention:** Enforce a documented minimum (gitlglive refuses below 4 lines with a clear message); below ~20–30 columns show a compact mode (short sha + subject, no graph, no sidebar) instead of broken output. Test at 20/30/40/80.
**Phase:** P2.

### Pitfall m2: Color degradation and `NO_COLOR`
**What goes wrong:** The UI emits 24-bit color into a 16-color terminal, or ignores a user's `NO_COLOR`/`TERM=dumb`.
**Prevention:** Let bubbletea/lipgloss detect the profile; honor `NO_COLOR` for efx-next's own styling even though git does not; keep a monochrome rendering path that is still legible (borders/spacing carry structure).
**Phase:** P2.

### Pitfall m3: Key handling regressions (ESC vs Alt/mouse sequences)
**What goes wrong:** Escape quits the app when the user meant Alt+key; mouse wheel or arrow sequences are misread.
**Prevention:** Use bubbletea's key parsing (it exists precisely because this is hard); do not reimplement gitlglive's ad-hoc ESC-timeout hack; keep mouse capture **off** so herdr's drag-select-to-copy keeps working (and note viewport exposes mouse-wheel keybindings — leave them inert at program level).
**Phase:** P2.

### Pitfall m4: Altscreen breaks the scriptable subcommands
**What goes wrong:** `efx-next log` in a pipe emits escape codes / waits on a TTY.
**Prevention:** Subcommands must detect non-TTY stdout and emit plain text (no altscreen, no cursor hiding); reserve altscreen for the interactive TUI only.
**Phase:** P5.

### Pitfall m5: Double redraws / duplicate work from overlapping events
**What goes wrong:** One commit causes 3–5 renders; git execs pile up.
**Prevention:** Debounce into a single message, single-flight git commands (cancel/skip in-flight when a new burst starts), and compare content hashes before rendering. Generations (C4) make this testable.
**Phase:** P1/P2.

### Pitfall m6: `git rev-parse` cost on every event
**What goes wrong:** A noisy directory (many filtered-out events) turns into many `git` process spawns — process-spawn cost dominates and idle CPU creeps up.
**Prevention:** Filter before spawning (basename + op bitmask), debounce first, then do exactly one sha read per burst. Consider reading `HEAD`/`logs/HEAD` directly for a fast local check before shelling out.
**Phase:** P1.

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| Watch `.git` root and filter in handlers | One `Add` call, simple setup | Noise from index/COMMIT_EDITMSG/lock files; kqueue fds for every top-level entry; harder to reason about re-arms | MVP only if the sha-compare guard is in place; replace with an allowlist before P5 |
| Poll every N seconds instead of watching | Never misses changes, trivially portable | Breaks the zero-idle-CPU promise that justifies the project; battery/CPU regressions | Only as an explicit, opt-in degraded mode (M9) |
| Re-render everything on every event | No cache invalidation logic | O(n) renders per event, UI jank, wasted CPU | Never past the first prototype |
| Parse `.planning/` with `regexp`/string splitting only | Fast to write for known formats | Breaks on the first artifact variance; no diagnostics | Only for a throwaway `recap` subcommand spike |
| Ignore `Chmod`/`lock` event classes later | Fewer events now | A flood of useless spawns/renders | Never — filter from day one |
| Single global watch list shared across repos | Simplest | Breaks multi-repo/pane use, confuses re-arm logic | Acceptable in v1 (one repo per process) — document it |

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| fsnotify on macOS | Assuming FSEvents-like directory semantics (fswatch trained you wrong) | kqueue: watch dirs, filter names, expect the watch to vanish on rename, one fd per entry |
| git refs | Watching `refs/heads/<branch>` as a file | Watch parent dir; fall back to parent dir when packed; treat `logs/HEAD` as a first-class signal |
| git process | Letting `PAGER`/`GIT_PAGER` leak in; locale-dependent parsing | `--no-pager`, `LC_ALL=C`, `TZ=UTC`, `GIT_TERMINAL_PROMPT=0`, `GIT_OPTIONAL_LOCKS=0` |
| `.planning/` files | Reading and parsing on the first event | Debounce, retry, keep-last-good, hash dedupe |
| glamour | `Render` with the default width (80) | Pass the live viewport width; cache by `(hash,width)`; ANSI-aware hardwrap |
| bubbletea v2 | Copying v1 examples (`tea.WithAltScreen`) | Declarative `tea.View` fields; pin one charm generation |
| LOC counting | naive walk or `wc -l` | `git ls-files` or gitignore-aware walk; async + cached |

## Performance Traps

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|----------------|
| Full-history string rebuilt per frame | Key latency grows with history | Cache render by (content, width); render visible window only | ~1k+ commits |
| `SetContent` on every event | CPU spikes per commit | Only on content/width change; page history | ~10k lines |
| glamour re-render per event | Idle CPU > 0 in markdown view | Cache by `(hash, width)` | Immediately on any event rate |
| Unfiltered event storm | Redraws per commit > 1 | Allowlist + debounce + sha compare | On any checkout/large commit |
| Blocking git exec in Update/View | Frozen UI during `git log` on huge repos | `tea.Cmd` goroutine + generation counter | Large repos, cold cache |
| LOC walk on every event | Stutter, disk I/O | `git ls-files` + cache by tree generation, on-demand | Monorepos / node_modules |
| Unbounded watcher fds | `Add` fails, "too many open files" | Watch dirs of interest only; count N+1 fds per refs dir | Hundreds of branches (macOS kqueue), low `ulimit -n` |
| Relative-time ticker redraws always | 1 render/min even when idle and unchanged | Compare labels before rendering | Never acceptable — trivial to prevent |

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| Rendering raw commit/branch/markdown text | Terminal escape injection (title changes, OSC 52 clipboard clobbering, cursor/screen control) | Single `sanitize()` choke point stripping control bytes/ESC/OSC before any render or glamour call |
| Splicing config/repo data into a shell string for the build/test KPI command | Command injection from a repo-controlled config file | Treat the command as an explicit user-owned config; run via `sh -c` only for that value, never concatenate repo/commit-derived strings; document the trust boundary |
| Trusting `.planning/` content for anything but display | A crafted artifact could inject ANSI into the pane or (if ever parsed into paths) traverse directories | Sanitize for display; never use parsed values as filesystem paths without validation |
| Logging to stdout/stderr in a TUI | Terminal corruption; possibly leaking repo content into scrollback | Log to a file; keep secrets out of log lines |

## UX Pitfalls

| Pitfall | User Impact | Better Approach |
|---------|-------------|-----------------|
| Silent staleness when the watcher degrades | User trusts a stale pane | Visible "watcher degraded / last updated" indicator; manual `r` refresh (as in gitlglive) |
| Recap blanking mid-agent-write | Looks broken exactly when it matters most | Keep-last-good + "updating…" indicator |
| Truncating instead of scrolling long commit lines | Information loss in narrow panes (the explicit product requirement) | Horizontal scroll with ANSI-aware slicing; visible scroll position |
| Treating "no commits yet"/detached HEAD as errors | Confusing empty screen | First-class empty states ("no commits yet", "detached at abc1234") |
| Mouse capture enabled "for convenience" | Breaks herdr drag-select-to-copy | Keep mouse off; keyboard-first as specified |
| Unclear minimum size behavior | Garbled rendering in a small split | Explicit minimum with a one-line explanation; compact mode above it |

## "Looks Done But Isn't" Checklist

- [ ] **Watcher lifecycle:** verified across commit #1, #2, checkout, branch create/delete, `git gc`/`pack-refs --all`, and a packed-then-loose ref — verify the log still updates after each, without restart.
- [ ] **Repo shapes:** main repo, `git worktree add`, submodule, symlinked `.git`, unborn HEAD, detached HEAD — verify watches resolve via `rev-parse`, not path assumptions.
- [ ] **Race protocol:** double-read sha implemented and exercised — verify by running commits in a loop while the TUI is open; no torn frames, no missed final state.
- [ ] **Idle cost:** CPU measured (e.g. `top`/`powermetrics`) at idle with the pane open — verify near-zero and no periodic wakeups beyond the 1-minute label tick.
- [ ] **Resource hygiene:** fd count (`lsof -p`) and goroutine count stable after 100+ events, after quit, and after Ctrl-C — verify watchers closed, exec children reaped, no zombie `git` processes.
- [ ] **Terminal restoration:** after `SIGINT` and after an injected panic in a worker goroutine — verify alt screen exited, cursor shown, echo restored.
- [ ] **Untrusted content:** commit subject containing `\x1b]52;c;...` and a branch name with control chars — verify nothing escapes into the terminal.
- [ ] **Narrow panes:** 20/30/40/80 columns with long subjects, CJK, emoji, and graph output — verify no overflow and horizontal scroll correct at the extremes.
- [ ] **Mid-write artifacts:** simulate torn/partial `.planning/` writes and file-replace renames — verify last-good is kept and no crash/blanking.
- [ ] **Time-ago:** leave the pane idle across a minute boundary with no fs events — verify the label updates, and that an unchanged label does not cause a redraw.
- [ ] **Subcommands:** `efx-next log | cat` and `efx-next recap > file` — verify no escape sequences and no TTY wait.
- [ ] **Charm generation:** `go.mod` uses exactly one generation (v1 or v2) across bubbletea/bubbles/lipgloss/glamour — verify in CI.

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| File-level watch lost after rename (C1) | LOW | Switch to parent-dir watches; re-arm on Remove/Rename events; add regression test that commits twice |
| Watch storm / fd exhaustion (C2) | MEDIUM | Narrow the allowlist; add buffered watcher + filtering; document `--polling`-style degraded mode |
| Packed-ref staleness (C3) | LOW | Add parent-dir fallback + `--git-common-dir` resolution (port gitlglive's watch computation verbatim) |
| Torn reads (C4) | LOW | Add sha double-read; discard stale generations |
| Escape-sequence injection (C6) | MEDIUM | Add the sanitize choke point, then sweep every render path |
| Terminal stuck after crash (C8) | LOW | Add deferred restore + recover-in-goroutines; publish a `reset` note in the README |
| Recap parser too strict (C10) | MEDIUM | Introduce keep-last-good + retry/backoff; loosen the parser to surface partial state rather than erroring |
| Charm v1/v2 split (M4) | HIGH | Pick one generation and migrate the whole stack in one dedicated phase — never piecemeal |
| LOC KPI nonsense (M7) | MEDIUM | Replace with `git ls-files`-based counting; add exclusion tests against a known fixture repo |
| Orphaned child processes (M10) | LOW | Add per-command contexts + `Cancel`/`WaitDelay`; verify with `ps` after quit |

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| C1 watch dies on rename | P1 | Integration test: two commits in a row without restart |
| C2 event storms / fds | P1, soak in P5 | Idle CPU measurement; fd count after 100 events; redraw count per commit == 1 |
| C3 packed/unborn/detached refs | P1 | Test on a repo after `git gc`; empty repo; detached HEAD |
| C4 mid-write git state | P1 | Commit-loop test asserting no torn frame |
| C5 git env hardening | P1 | Code audit: every exec has `--no-pager`, env fixed; no shell-string composition |
| C6 escape injection | P1 (log), P3 (md) | Fuzz/golden test with control-sequence payloads |
| C7 render-loop violations | P2, P3 | pprof: `View` cheap; key latency constant with history size |
| C8 terminal not restored | P1 | Panic-injection and SIGINT tests restore the terminal |
| C9 stale relative times | P2 | Idle-across-minute test; no redraw when labels unchanged |
| C10 half-written `.planning/` | P3 | Torn-write simulation keeps last good render |
| M1 glamour narrow panes | P3 | 20/30/40-col markdown golden files |
| M2 width/emoji math | P2 | Unicode corpus golden files |
| M3 viewport misuse | P2 | Horizontal scroll works; `SetContent` calls counted |
| M4 charm generations | P1 | CI check of `go.mod`; single import path generation |
| M5 worktrees/submodules | P1 | Worktree + submodule test matrix |
| M6 index churn | P1, P4 | `GIT_OPTIONAL_LOCKS=0` audit; no index watch |
| M7 LOC inflation | P4 | Fixture repo with node_modules/vendor/lockfiles asserting expected counts |
| M8 graph + horizontal scroll | P2 | ANSI-aware slicing test; narrow-width degradation test |
| M9 watcher degradation | P5 (hooks in P1) | Simulated watch failure surfaces a banner; `r` still refreshes |
| M10 process/goroutine leaks | P1, P4 | `ps`/pprof after quit; cancel a long KPI command |

## Sources

Verified at source level (read directly, 2026-09-12):

- fsnotify README (platform matrix — kqueue for macOS, FSEvents "needs x/sys/unix support"; file-vs-directory guidance; descriptor limits; Chmod noise) — https://github.com/fsnotify/fsnotify
- fsnotify kqueue backend source (`watchDirectoryFiles`, `readEvents` watch removal on rename, `dirChange`, `seen` map) — https://github.com/fsnotify/fsnotify/blob/main/backend_kqueue.go
- fsnotify CHANGELOG (1.10.1 / 1.10.0 / 1.9.0 / 1.8.0 — buffered watcher regression and restore, kqueue fd leak #740, dangling-symlink fix #748, symlink fixes #681/#682) — https://github.com/fsnotify/fsnotify/blob/main/CHANGELOG.md
- bubbles viewport API v1.0.0 (horizontal scroll since v0.21.0, `SetXOffset`/`ScrollLeft`/`ScrollRight`/`SetHorizontalStep`, `ansi.Cut` in `visibleLines`, deprecated `HighPerformanceRendering`) — https://pkg.go.dev/github.com/charmbracelet/bubbles/viewport
- bubbletea README (View/altscreen notes, no stdout logging) — https://github.com/charmbracelet/bubbletea
- local environment: `fswatch 1.22.0` monitor list (fsevents/kqueue/poll), `fswatch --help`; `ulimit -n` = 1048576 on this machine

Community and issue-tracker sources (single-source claims marked LOW inline):

- fsnotify issue #372, "Robustly watching a single file is HIGHLY nontrivial" — https://github.com/fsnotify/fsnotify/issues/372
- bubbletea issue #573, alt-screen resize artifacts — https://github.com/charmbracelet/bubbletea/issues/573
- bubbletea v2 module and docs — https://pkg.go.dev/charm.land/bubbletea/v2
- bubbles viewport horizontal-scroll PR #240 (byte-vs-cell review discussion) — https://github.com/charmbracelet/bubbles/pull/240
- lipgloss issue #562 (emoji width) and PR #563 (runewidth fallback) — https://github.com/charmbracelet/lipgloss/issues/562
- glamour v2 release notes (wrap rewrite on lipgloss.Wrap, OSC 8) — https://github.com/charmbracelet/glamour/releases
- git repository layout (gitfile, commondir, worktrees, submodules) — https://git-scm.com/docs/gitrepository-layout
- git `GIT_OPTIONAL_LOCKS` / `--no-optional-locks` — https://git-scm.com/docs/git
- git commit a613d4f "pack-refs: always refresh after taking the lock file" — https://git.zx2c4.com/git/commit/refs/packed-backend.c?id=a613d4f8176593e560628b174c3e10cfac3f6d58
- golang/go issue #21922 (CommandContext and pipes/Wait) — https://github.com/golang/go/issues/21922
- gitui v0.22.1 release notes (`--polling` opt-out for fd-limit users) — https://github.com/extrawurst/gitui/releases/tag/v0.22.1
- beads `daemon_watcher.go` (fsnotify on `.git/refs/heads` + `.git/HEAD`, 500 ms debounce, 5 s polling fallback) — https://github.com/gastownhall/beads/blob/v0.24.1/cmd/bd/daemon_watcher.go
- codediff.nvim PR #151 (`.git` watcher via `rev-parse --git-dir`, 500 ms debounce, worktree handling) — https://github.com/esmuellert/codediff.nvim/pull/151
- cmux PR #4805 / orchestkit commit (adding `--no-optional-locks` to background `git status`) — https://github.com/manaflow-ai/cmux/pull/4805
- turborepo PR #9121 (Tick events must not force re-render) — https://github.com/vercel/turborepo/pull/9121
- tokei (gitignore-aware by default; "Lines of code is an imperfect metric") — https://github.com/XAMPPRocky/tokei

---

*Pitfalls research for: efx-next (Go TUI: live git log + GSD recap)*
*Researched: 2026-09-12*
