# Stack Research

**Domain:** Go single-binary keyboard-driven TUI — live git log viewer + deterministic GSD planning dashboard
**Researched:** 2026-09-12
**Overall confidence:** HIGH on versions and module paths (verified first-party against GitHub releases and go.mod files at each tag); MEDIUM on a few judgment calls (CLI parsing, LOC library) flagged inline.

## The Short Answer

Use **Go 1.27.x** (minimum 1.25.8) and the **Charm v2 stack at its `charm.land` vanity import paths** — `charm.land/bubbletea/v2` v2.0.9, `charm.land/lipgloss/v2` v2.0.6, `charm.land/bubbles/v2` v2.2.1, `charm.land/glamour/v2` v2.0.1 — with `github.com/fsnotify/fsnotify` v1.10.1 for zero-polling events, `go.yaml.in/yaml/v3` for frontmatter, `github.com/yuin/goldmark` v1 (already in the tree via glamour) for markdown structure, `github.com/hhatto/gocloc` v0.7.0 for the LOC KPI, the **stdlib `flag`** package for the CLI, and **shell-out to the git binary** for all repository access.

The single most important stack decision: **start on Bubble Tea v2, not v1.** v2 went GA on 2026-02-24 and the entire Charm ecosystem moved to `charm.land/*/v2` import paths. Starting on v1 today means a forced migration within the first milestone, and v1 and v2 types (e.g. `lipgloss.Style`) are not interchangeable — the whole ecosystem must move together.

## Recommended Stack

### Core Technologies

| Technology | Version | Module path | Purpose | Why Recommended | Conf |
|------------|---------|-------------|---------|-----------------|------|
| Go | 1.27.1 (min **1.25.8**) | — | Toolchain | glamour v2.0.1's go.mod declares `go 1.25.8`; the machine currently has 1.25.6, so a toolchain bump is required before `go mod tidy` succeeds cleanly | HIGH |
| Bubble Tea | v2.0.9 | `charm.land/bubbletea/v2` | TUI runtime | v2 GA 2026-02-24; new ncurses-based renderer, built-in color downsampling, progressive keyboard support; declarative `View() tea.View` | HIGH |
| Lip Gloss | v2.0.6 | `charm.land/lipgloss/v2` | Layout, styling, ANSI-aware width/truncation | v2 styles are pure values (no global renderer), which is exactly right for a zero-idle-CPU redraw model | HIGH |
| Bubbles | v2.2.1 | `charm.land/bubbles/v2` | `viewport`, `list`, `key`, `help`, `spinner` | The viewport gives *both* scroll axes (vertical + horizontal, ANSI-aware) in one component — the core of the git log view | HIGH |
| Glamour | v2.0.1 | `charm.land/glamour/v2` | Render `.planning/` markdown to ANSI | The rendering library under `glow`; correct choice for a markdown *reader/dashboard* | HIGH |
| fsnotify | v1.10.1 | `github.com/fsnotify/fsnotify` | Watch `.git` internals and `.planning/` | The standard Go event notification lib; no polling since the kqueue implementation waits on `kevent` | HIGH |
| git binary (shell-out) | system git | — | Read-only log/refs/state | Identical semantics to the user's `gitlglive` and aliases; drops a large dependency surface | HIGH |

### Supporting Libraries

| Library | Version | Module path | Purpose | When to Use | Conf |
|---------|---------|-------------|---------|-------------|------|
| chroma | v2.27.0 | `github.com/alecthomas/chroma/v2` | Syntax highlighting | Transitive via glamour for fenced code blocks in markdown; add as a *direct* dependency only when v2 renders raw code or diffs | HIGH |
| goldmark | v1.8.6 | `github.com/yuin/goldmark` | Markdown AST for GSD artifact parsing | Same major as glamour's own dependency (goldmark v1.7.8), so no second parser enters the binary; use for ROADMAP/PLAN body structure | MEDIUM |
| yaml | v3.0.2 | `go.yaml.in/yaml/v3` | YAML frontmatter (`STATE.md`, `PLAN.md`) | Maintained successor of `gopkg.in/yaml.v3`; same API, new import path | MEDIUM |
| gocloc | v0.7.0 | `github.com/hhatto/gocloc` | Lines-of-code KPI | Library mode: `NewDefinedLanguages()` + `NewClocOptions()` + `NewProcessor(...).Analyze(paths)`; language-aware code/comment/blank counts | MEDIUM |
| x/ansi | v0.11.8 (transitive) | `github.com/charmbracelet/x/ansi` | ANSI-aware width/cut/truncate | Already pulled by lipgloss/bubbles; measure and slice styled strings with it instead of `go-runewidth` | HIGH |

### Development Tools

| Tool | Purpose | Notes |
|------|---------|-------|
| Go 1.27.1 toolchain | Build/lockfile correctness | Upgrade before writing `go.mod`; `glamour` v2 requires ≥1.25.8. `scc` v4 would require ≥1.26.4 (another reason not to use it) |
| `go vet` / `golangci-lint` | Static checks | Standard; no special config needed |
| GoReleaser v2.18.1 | Releases + Homebrew tap | Only needed once distributing. `brews` (formula) is **deprecated** in favor of `homebrew_casks` (since v2.10); validate locally with `goreleaser release --snapshot --clean` |
| GitHub Actions (tag-triggered) | Release automation | Standard pattern: push a SemVer tag → build → GitHub release → tap push (needs PAT with contents:write on the tap repo) |

## Installation

```bash
# Requires Go >= 1.25.8 (recommend 1.27.1)
# Core TUI stack (must all be v2, same major)
go get charm.land/bubbletea/v2@v2.0.9
go get charm.land/lipgloss/v2@v2.0.6
go get charm.land/bubbles/v2@v2.2.1
go get charm.land/glamour/v2@v2.0.1

# Watching and parsing
go get github.com/fsnotify/fsnotify@v1.10.1
go get github.com/yuin/goldmark@v1.8.6
go get go.yaml.in/yaml/v3@v3.0.2

# KPI
go get github.com/hhatto/gocloc@v0.7.0

# Not needed for v1: chroma (transitive via glamour), x/ansi (transitive via lipgloss/bubbles)
```

## Decision Rationale (a–k)

**(a) Bubble Tea v1 vs v2.** v2 is the answer. v2.0.0 GA'd 2026-02-24; current release v2.0.9 (2026-08-19). Module path is now `charm.land/bubbletea/v2` (vanity domain), not `github.com/charmbracelet/bubbletea/v2`. Migration facts that shape the code from day one: `View()` returns `tea.View` (not `string`); program options became view fields (`view.AltScreen`, `view.MouseMode`, `view.WindowTitle` — note: leave `MouseMode` unset to keep herdr drag-select-to-copy working); `tea.KeyMsg` split into `tea.KeyPressMsg`/`tea.KeyReleaseMsg`; `msg.Type` → `msg.Code`, `msg.Runes` → `msg.Text`, `msg.Alt` → `msg.Mod`; `tea.NewProgram(model)` with no options. The new Cursed renderer plus built-in `colorprofile` downsampling directly serve the "narrow pane, any terminal" constraint.

**(b) Lip Gloss.** v2.0.6 at `charm.land/lipgloss/v2`. v2 styles are renderer-free pure values and color adaptation is handled by Bubble Tea (`lipgloss.HasDarkBackground` now takes streams; `AdaptiveColor` moved to `compat` or is replaced by `lipgloss.LightDark(isDark)`). This matters for a tool that must render correctly in any terminal without global init.

**(c) Glamour.** v2.0.1 at `charm.land/glamour/v2` (the v1-era line was v0.10.0 — note the major jump). API: `glamour.Render(md, style)` for one-shots, or build one `NewTermRenderer(WithWordWrap(width), WithStylePath("dark"))` and reuse it — do not rebuild the renderer per redraw. `WithAutoStyle` and `WithColorProfile` were removed in v2 (downsampling is lipgloss's job now). Styles available: dark (default), light, pink, dracula, tokyo-night, ascii.

**(d) Bubbles.** v2.2.1 at `charm.land/bubbles/v2`. The `viewport` is the workhorse: vertical scrolling via Up/Down/PageUp/PageDown/HalfPage, and **horizontal scrolling via `SetXOffset`/`XOffset` plus the default Left/Right (`h`/`l`) bindings — enabled by setting `SoftWrap = false`**. Horizontal slicing is ANSI-aware (`ansi.Cut` internally), so colored commit lines scroll without corrupting escape sequences. `key` gives declarative bindings with help text; `help` renders the footer (must set `help.DefaultStyles(isDark)` explicitly in v2); `spinner` is useful for the on-demand build/test KPI run. `list` is available but is a poor fit for the git log (viewport is the right primitive); consider it for the recap drill-down only. v2 API breaks to remember: exported `Width`/`Height` fields are now methods, `DefaultKeyMap` vars are now functions.

**(e) Chroma.** Stay on **v2 (v2.27.0)**; v3 is alpha only (latest `v3.0.0-alpha.5`, 2026-07) and its API is still moving. glamour v2.0.1 depends on chroma v2.14.0 internally and highlights fenced code blocks itself — so for v1 you need **no direct chroma dependency**. Add chroma v2 as a direct dependency only when the v2 milestone renders raw diffs/code. Terminal output: the v2 `formatters` package registers `TTY16m` (terminal true-color) and `TTY256`/`tty_indexed`; use `quick.Highlight` for one-off strings.

**(f) fsnotify.** v1.10.1 (2026-05-04), requires Go ≥1.23. **Backend on macOS is kqueue, not FSEvents** — this is a behavioral difference from the `gitlglive` script's `fswatch` (which uses FSEvents on macOS). Consequences that must shape the architecture: kqueue holds an open file descriptor per watched file and does **not** watch recursively, so watch *directories* (`.git/refs`, `.git/refs/heads`, `.git/logs`, `.git` itself, `.planning/`, `.planning/phases`) and filter on `Event.Name`; re-`Add` a path after Rename events (git writes refs and HEAD via lockfile + rename); the fd budget on macOS is fine for a handful of directory watches. On Linux the same design works via inotify (recursive watch API differs, so a directory-by-directory walk is the portable approach). If you ever need FSEvents semantics, `github.com/fsnotify/fsevents` exists but uses cgo — do not use it; it breaks the static single-binary story.

**(g) CLI structure.** Prescribe **stdlib `flag`** with an explicit subcommand switch: `efx-next` (no args → TUI), `efx-next log`, `efx-next recap`. Rationale: two or three subcommands do not justify a framework; zero dependencies aligns with the single-maintainer/low-upkeep constraint; each subcommand gets its own `flag.FlagSet` (`--repo`, `--limit`, `--json`), and the interactive mode simply receives remaining args. The 2026 consensus is to pick by command-tree shape: stdlib for a tiny surface, `urfave/cli` v3.11.0 for 1–3 commands with less ceremony, cobra v1.10.2 for deep trees with completions (optionally styled with `charm.land/fang/v2` v2.0.1). Adopt urfave/cli v3 only if the command surface grows past ~4 commands (Conf: MEDIUM — this one is a judgment call; the version facts are HIGH).

**(h) Git access.** **Shell out to `git`; do not use go-git.** go-git's stable line is v5.19.2 while v6 is still alpha (`v6.0.0-alpha.5`, 2026-07-29), and public evidence shows real risk on larger repositories (Tekton reverted go-git to the git binary after a 145 MB repo consumed 25 GB during delta resolution; GitLab and others report the same direction). Shell-out also delivers exactly the semantics the user's existing tooling produces, which is a stated project goal. Shell discipline: invoke with `--no-pager` and `GIT_OPTIONAL_LOCKS=0`, `LC_ALL=C`, `GIT_TERMINAL_PROMPT=0`, and `NO_COLOR` (or force `--color=never`) so output is deterministic and never blocks on input; parse with NUL-delimited formats (`git log --format=...%x00...` + `-z`) rather than regexing human output; snapshot state with `git rev-parse HEAD` (the double-read trick from gitlglive remains valid); use `git for-each-ref` for refs, `git status --porcelain=v2 --branch` for state. (Conf: HIGH on the go-git version status and the shell-out decision per project constraints; MEDIUM on the anecdotal perf evidence.)

**(i) Markdown + YAML frontmatter.** For YAML, use **`go.yaml.in/yaml/v3` v3.0.2** — the YAML org's maintained successor to `gopkg.in/yaml.v3`, which multiple major projects now treat as unmaintained (cobra itself migrated to it in v1.10.2). API is identical to yaml.v3, so only the import path changes. Alternative: `goccy/go-yaml` v1.19.2 (actively maintained, richer errors, YAML 1.2) — only pick it if yaml.v3-style parsing hits a concrete limitation. For frontmatter, write a small helper: detect a leading `---\n`, slice to the closing `---`, `Unmarshal` the block; do not add a frontmatter wrapper library. For markdown structure (ROADMAP waves/phases, checkbox lists, headings), use **goldmark v1.8.6** — the same major as glamour's own dependency (goldmark v1.7.8/`github.com/yuin/goldmark`). Do not adopt goldmark v2 (`github.com/yuin/goldmark/v2`): v2.0.2 shipped 2026-09-10 and its README states v2 is "still in the early stages of release" with the extension ecosystem unported. If parsing proves to be fully covered by GSD's regular, template-generated structure, a line-based parser is an acceptable simplification — but goldmark v1 is the safe robustness/perf tradeoff and costs nothing extra in binary size.

**(j) Lines-of-code counting.** Use **gocloc v0.7.0** in library mode (`NewDefinedLanguages` → `NewClocOptions` → `NewProcessor` → `Analyze(paths)`), run only on demand and cached — matching the "heavy work on explicit key press" constraint. It is language-aware (code vs comment vs blank) with ~200 language definitions and MIT-licensed. Caveats: last release 2025-03, last commit 2025-11 — maintained but slow, acceptable for a stable format-level parser. Alternative `boyter/scc` v4.1.0 is more actively maintained (2026-09-07) but its go.mod requires **Go 1.26.4** and its API is CLI-oriented. A hand-rolled newline counter is trivial but not language-aware — only choose it if "non-blank line count" is an acceptable KPI definition.

**(k) Distribution.** Start with `go build`/`go install` (Makefile target installing to `~/bin` or `GOBIN`) — zero infrastructure, which is correct for a personal tool. When distribution matters, add **GoReleaser v2.18.1** with a tag-triggered GitHub Actions workflow: builds darwin/arm64 + linux/amd64, publishes a GitHub release, and pushes to a personal `homebrew-tap` repo. Important 2026 change: GoReleaser's `brews` (formula) publisher is deprecated in favor of **`homebrew_casks`** (since v2.10), which requires a PAT with contents:write on the tap repo and a post-install step to clear the macOS quarantine attribute on unsigned binaries. `go install <module>@latest` works as a secondary path once the repo is public.

## Alternatives Considered

| Recommended | Alternative | When to Use Alternative |
|-------------|-------------|-------------------------|
| bubbletea v2 (`charm.land/bubbletea/v2`) | bubbletea v1.3.x (`github.com/charmbracelet/bubbletea`) | Never for a greenfield project in 2026 — v2 is GA, v1 only for pre-existing apps that cannot migrate |
| viewport for the log | `bubbles/list` | If per-commit filtering/search is wanted later; list also handles fuzzy filtering, but it is a heavier abstraction for a read-only log |
| stdlib `flag` | `urfave/cli` v3.11.0 | When the command tree passes ~4 commands or per-command help/aliases get repetitive |
| stdlib `flag` | cobra v1.10.2 (+ `fang` v2.0.1 for styled help) | Only if completions/docs generation or a kubectl-style nested tree is wanted |
| shell-out to git | go-git v5.19.2 | If a pure-Go, cgo-free git implementation is required with no git binary present; accept the v6 API churn risk |
| `go.yaml.in/yaml/v3` | `goccy/go-yaml` v1.19.2 | If you need YAML 1.1 semantics, better error messages, or comment-preserving round-trips |
| goldmark v1 | goldmark v2 (`github.com/yuin/goldmark/v2`) | In a later milestone, once its extension ecosystem matures and semantic AST/position info is actually needed |
| glamour | writing your own ANSI markdown renderer | Never — glamour is exactly the right library and already handles chroma highlighting |
| gocloc | `boyter/scc` v4 | If the toolchain is upgraded to Go ≥1.26.4 anyway and CLI-grade accuracy/concurrency is wanted |

## What NOT to Use

| Avoid | Why | Use Instead |
|-------|-----|-------------|
| `github.com/charmbracelet/bubbletea` v1 and other v1 Charm paths | Superseded by v2 GA (2026-02-24); mixing v1 and v2 Charm packages breaks at the type level; `github.com/charmbracelet/bubbletea/v2` as an import path is also wrong — the vanity path is canonical | `charm.land/bubbletea/v2`, and the matching `charm.land/*/v2` packages |
| `gopkg.in/yaml.v3` | Widely treated as unmaintained; major projects (GitLab Runner, Apache Yunikorn, cobra) migrated off it | `go.yaml.in/yaml/v3` |
| go-git (both v5 and v6-alpha) | Real reports of memory blowups on delta-heavy work; v6 still alpha; unnecessary dependency for a strictly read-only local viewer | shell out to the `git` binary |
| chroma v3 (`github.com/alecthomas/chroma/v3`) | Alpha only (v3.0.0-alpha.5); unstable API | chroma v2.27.0, and only transitively via glamour for v1 |
| goldmark v2 | Released days ago (2026-09-03); extensions unported; its own README recommends v1 for extension users | goldmark v1.8.6 |
| `github.com/fsnotify/fsevents` | cgo dependency; breaks the static single-binary target; fsnotify's kqueue backend is sufficient | fsnotify v1.10.1 with directory watches |
| `fswatch` / `entr` via exec | External binary dependency; the whole point of efx-next is a self-contained Go binary | fsnotify |
| `tview`/`tcell`, `termui`, `gotui`, `promptui`, `AlecAivazis/survey` | Different paradigms, older ecosystems, unmaintained projects; Bubble Tea is the chosen and active ecosystem | bubbletea v2 + bubbles v2 |
| `glow` as a library | It is an application, not a library | glamour v2 |
| `termenv` directly | Superseded in the v2 stack; color profile handling is built into Bubble Tea via `colorprofile` | `tea.RequestBackgroundColor` / `tea.BackgroundColorMsg` |
| `go-runewidth` for styled text measurement | Not ANSI-aware; will mis-measure colored strings in a narrow pane | `github.com/charmbracelet/x/ansi` (or lipgloss width helpers) |
| Enabling mouse mode (`view.MouseMode`) | Product constraint: mouse capture would break herdr drag-select-to-copy | Leave `MouseMode` unset; keyboard-only bindings |
| cobra for two subcommands | Boilerplate (global state, init-style tree) with no payoff at this size | stdlib `flag`; `urfave/cli` v3 if it grows |

## Stack Patterns by Variant

**Narrow-pane git log (vertical + horizontal scrolling in one view):**
- One `viewport.Viewport` with `SoftWrap = false`, dimensions set from `tea.WindowSizeMsg`.
- j/k + arrows → vertical; h/l + arrows → `SetXOffset`; the viewport handles ANSI-aware cutting (`ansi.Cut`) so colored lines stay intact.
- Reset `SetXOffset(0)` on view switch; expose the horizontal offset subtly in the footer (narrow panes hide it otherwise).

**Zero-polling refresh model:**
- One fsnotify watcher, one goroutine, events posted into the Bubble Tea loop via a `tea.Cmd` that reads from a channel (`Program.Send` pattern).
- Debounce/coalesce bursts (git writes several files per operation); recompute only when `git rev-parse HEAD` changes — the gitlglive discipline.
- Watch directories, not individual files (kqueue: one fd per file, no recursion); re-`Add` on Rename.

**Markdown rendering inside a TUI (recap view):**
- Build one glamour renderer per width (`WithWordWrap(w)`), re-render on `WindowSizeMsg`, cache rendered output per source file hash.
- Render recap markdown *sections* rather than the entire ROADMAP when the pane is narrow; glamour output goes into a viewport, not directly to the screen.

**On-demand KPI computation:**
- Build/test error count: run the per-project configured command via `tea.ExecProcess` (TUI released, command owns the terminal) or a background `tea.Cmd` with a spinner; never on a timer.
- LOC: gocloc `Analyze` in a `tea.Cmd`, cached by (HEAD sha, mtime watermark of the repo).

**Frontmatter + body parsing of `.planning/` artifacts:**
- Split leading `---` block, `yaml.Unmarshal` into a typed struct, then parse the body with goldmark v1 (AST walk over headings/lists/checkboxes) or line-based if the structure proves fully regular.

## Version Compatibility

| Package A | Compatible With | Notes |
|-----------|-----------------|-------|
| `charm.land/bubbletea/v2` v2.0.9 | `charm.land/lipgloss/v2` v2.0.6, `charm.land/bubbles/v2` v2.2.1 | Bubbles v2.2.1 requires bubbletea ≥v2.0.8 and lipgloss ≥v2.0.5; all Charm modules must be on the v2 major together |
| `charm.land/glamour/v2` v2.0.1 | lipgloss/v2 ≥v2.0.4, chroma/v2 ≥v2.14.0, goldmark v1 ≥v1.7.8 | glamour also requires **go ≥1.25.8** in its go.mod — the binding toolchain constraint for this project |
| `charm.land/bubbletea/v2` v2.0.9 | Go ≥1.25.0 | — |
| `github.com/fsnotify/fsnotify` v1.10.1 | Go ≥1.23 | macOS backend = kqueue (fd per watch); Linux = inotify |
| `github.com/hhatto/gocloc` v0.7.0 | Go ≥1.19 | Last release 2025-03; stable, low-churn |
| `github.com/boyter/scc/v4` v4.1.0 | Go **≥1.26.4** | Would force a newer toolchain; noted only as an alternative |
| Project | Go 1.27.1 recommended (min 1.25.8) | Local toolchain is 1.25.6 → upgrade before `go mod tidy` |

## Confidence Summary

| Area | Confidence | Basis |
|------|------------|-------|
| Charm v2 versions and module paths (a–e) | HIGH | GitHub releases + go.mod files read at each tag (first-party), cross-checked against context7 docs and the v2 upgrade guide |
| fsnotify version and macOS backend (f) | HIGH | GitHub release metadata + repository README platform table + CHANGELOG (first-party) |
| CLI approach (g) | MEDIUM | Version facts HIGH (GitHub releases); the stdlib-vs-framework call is a reasoned judgment on command-surface size |
| Git access (h) | HIGH on status, MEDIUM on perf anecdotes | go-git version status first-party; comparative evidence from public PRs/discussions, no isolated local-read benchmark found |
| Markdown/YAML (i) | MEDIUM–HIGH | Library versions and maintenance status first-party; parser choice depends on how regular the GSD artifacts prove to be |
| LOC counting (j) | MEDIUM | gocloc library API confirmed on pkg.go.dev; maintenance cadence is slow but non-zero |
| Distribution (k) | MEDIUM | GoReleaser version first-party; `brews` → `homebrew_casks` deprecation confirmed in official docs |

## Sources

- GitHub Releases API, verified 2026-09-12: `charmbracelet/bubbletea` (v2.0.9), `charmbracelet/lipgloss` (v2.0.6), `charmbracelet/bubbles` (v2.2.1), `charmbracelet/glamour` (v2.0.1), `charmbracelet/fang` (v2.0.1), `alecthomas/chroma` (v2.27.0 stable, v3.0.0-alpha.5), `fsnotify/fsnotify` (v1.10.1), `spf13/cobra` (v1.10.2), `urfave/cli` (v3.11.0), `yuin/goldmark` (v1.8.6, v2.0.2), `go-git/go-git` (v5.19.2, v6.0.0-alpha.5), `hhatto/gocloc` (v0.7.0), `boyter/scc` (v4.1.0), `goreleaser/goreleaser` (v2.18.1), `yaml/go-yaml` (v3.0.2 line) — HIGH (first-party)
- go.mod files read at specific tags: `charm.land/bubbletea/v2` v2.0.9, `charm.land/glamour/v2` v2.0.1 (requires go 1.25.8; chroma v2.14.0; goldmark v1.7.8), `charm.land/bubbles/v2` v2.2.1, `charm.land/lipgloss/v2` v2.0.6, `charm.land/fang/v2` v2.0.1 — HIGH (first-party)
- context7 compiled docs (`context7.com/<org>/<repo>/llms.txt`): bubbletea v2 upgrade guide, lipgloss v2, glamour v2, bubbles v2 viewport/keymap source, chroma — MEDIUM
- fsnotify README platform table and CHANGELOG (kqueue on macOS; FSEvents unsupported) — HIGH (first-party)
- bubbles v2.2.1 `viewport/viewport.go` and `viewport/keymap.go` (SoftWrap, SetXOffset, ANSI-aware `ansi.Cut`, h/l bindings) — HIGH (first-party source)
- pkg.go.dev/github.com/hhatto/gocloc (library API surface) — MEDIUM
- Go download page (latest stable 1.27.1) — HIGH
- GoReleaser documentation (Homebrew, `brews` deprecated → `homebrew_casks`) — MEDIUM
- Web search corroboration: Tekton go-git revert, GitLab/shell-out migration discussions, cobra→`go.yaml.in/yaml/v3` migration, 2026 CLI framework comparisons — MEDIUM (LOW for opinion-only CLI survey)

---

*Stack research for: efx-next — Go TUI live git log + GSD recap dashboard*
*Researched: 2026-09-12*
