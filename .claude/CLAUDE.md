<!-- GSD:project-start source:PROJECT.md -->

## Project

**efx-next**

A single Go binary providing a keyboard-driven TUI that runs in a terminal pane (typically a herdr pane). It keeps a developer's view of a repository continuously current: a live-updating git log, and a deterministic dashboard/recap of the project's GSD planning state (`.planning/`). It succeeds an earlier Tauri/Rust desktop app (efx-mux) that became too expensive to maintain, and inherits the event-driven, zero-cost liveness model proven by the `gitlglive` zsh script.

The recap answers the question "where is this project and what's next?" — wave-by-wave status, plan details, human checkpoints — rendered from GSD artifacts without an AI call.

**Core Value:** The project's state — live commits and GSD progress — is always visible and current in a narrow pane, without ever relaunching anything.

### Constraints

- **Tech stack**: Go single binary. TUI = bubbletea + lipgloss + glamour (markdown) + bubbles (viewport/list/key). Syntax highlighting = chroma. File watching = fsnotify. Git access = shell-out to `git` (not go-git) to keep semantics identical to the user's existing tooling.
- **Environment**: must work in narrow herdr panes — horizontal scroll instead of truncation; must also run in any terminal (no herdr dependency).
- **Interaction**: keyboard-first, with the mouse additive — cell-motion reporting only (`MouseModeCellMotion`: a left click focuses the block under the pointer and selects the row it lands on, a second click inside the window is the view's Enter, the wheel scrolls what is under the pointer, and there is no hover); the keys stay authoritative and a pane with no mouse loses nothing; drag-select-to-copy in herdr now needs the terminal's own modifier; English UI labels (the content of `.planning/` files is displayed as-is, whatever language it is written in).
- **Performance**: zero polling; redraw only on filesystem events; near-zero idle CPU (the gitlglive promise).
- **Read-only**: v1 never modifies the repository or `.planning/`.
- **Maintainability**: single maintainer; Go chosen for small static binary and low upkeep versus Tauri/Rust.

<!-- GSD:project-end -->

<!-- GSD:stack-start source:research/STACK.md -->

## Technology Stack

## The Short Answer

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

# Requires Go >= 1.25.8 (recommend 1.27.1)

# Core TUI stack (must all be v2, same major)

# Watching and parsing

# KPI

# Not needed for v1: chroma (transitive via glamour), x/ansi (transitive via lipgloss/bubbles)

## Decision Rationale (a–k)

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
| All-motion mouse reporting (`MouseModeAllMotion`) | A report per cell the pointer crosses is traffic the product has no answer for — it spends the zero-idle-CPU promise and captures the pointer for hovers, which is the reason the mouse row exists at all | `MouseModeCellMotion`: press, release and wheel only, with the mouse additive on every screen and the keyboard primary |
| cobra for two subcommands | Boilerplate (global state, init-style tree) with no payoff at this size | stdlib `flag`; `urfave/cli` v3 if it grows |

## Stack Patterns by Variant

- One `viewport.Viewport` with `SoftWrap = false`, dimensions set from `tea.WindowSizeMsg`.
- j/k + arrows → vertical; h/l + arrows → `SetXOffset`; the viewport handles ANSI-aware cutting (`ansi.Cut`) so colored lines stay intact.
- Reset `SetXOffset(0)` on view switch; expose the horizontal offset subtly in the footer (narrow panes hide it otherwise).
- One fsnotify watcher, one goroutine, events posted into the Bubble Tea loop via a `tea.Cmd` that reads from a channel (`Program.Send` pattern).
- Debounce/coalesce bursts (git writes several files per operation); recompute only when `git rev-parse HEAD` changes — the gitlglive discipline.
- Watch directories, not individual files (kqueue: one fd per file, no recursion); re-`Add` on Rename.
- Build one glamour renderer per width (`WithWordWrap(w)`), re-render on `WindowSizeMsg`, cache rendered output per source file hash.
- Render recap markdown *sections* rather than the entire ROADMAP when the pane is narrow; glamour output goes into a viewport, not directly to the screen.
- Build/test error count: run the per-project configured command via `tea.ExecProcess` (TUI released, command owns the terminal) or a background `tea.Cmd` with a spinner; never on a timer.
- LOC: gocloc `Analyze` in a `tea.Cmd`, cached by (HEAD sha, mtime watermark of the repo).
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

<!-- GSD:stack-end -->

<!-- GSD:conventions-start source:CONVENTIONS.md -->

## Conventions

Conventions not yet established. Will populate as patterns emerge during development.
<!-- GSD:conventions-end -->

<!-- GSD:architecture-start source:ARCHITECTURE.md -->

## Architecture

Architecture not yet mapped. Follow existing patterns found in the codebase.
<!-- GSD:architecture-end -->

<!-- GSD:skills-start source:skills/ -->

## Project Skills

No project skills found. Add skills to any of: `.claude/skills/`, `.agents/skills/`, `.cursor/skills/`, `.github/skills/`, or `.codex/skills/` with a `SKILL.md` index file.
<!-- GSD:skills-end -->

<!-- GSD:workflow-start source:GSD defaults -->

## GSD Workflow Enforcement

Before using Edit, Write, or other file-changing tools, start work through a GSD command so planning artifacts and execution context stay in sync.

Use these entry points:

- `/gsd-quick` for small fixes, doc updates, and ad-hoc tasks
- `/gsd-debug` for investigation and bug fixing
- `/gsd-execute-phase` for planned phase work

Do not make direct repo edits outside a GSD workflow unless the user explicitly asks to bypass it.
<!-- GSD:workflow-end -->

<!-- GSD:profile-start -->

## Developer Profile

> Profile not yet configured. Run `/gsd-profile-user` to generate your developer profile.
> This section is managed by `generate-claude-profile` -- do not edit manually.
<!-- GSD:profile-end -->
