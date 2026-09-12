# Project Research Summary

**Project:** efx-next
**Domain:** Go single-binary terminal TUI — live git log viewer + deterministic GSD planning dashboard, keyboard-first, narrow-pane (herdr) native
**Researched:** 2026-09-12
**Confidence:** HIGH (stack, features, architecture structure) / MEDIUM (some pitfall symptoms and integration details)

## Executive Summary

efx-next is not "a TUI that reads git" — it is an event-driven state mirror. Both views (live git log, GSD recap) are renderings of a filesystem that other processes — git and Claude Code — rewrite continuously, and the correctness of the tool lives in the watcher and refresh pipeline, not the rendering code. All four research efforts converge on the same architecture: watch **directories, never files** on macOS (fsnotify uses kqueue, not FSEvents), keep the watcher in its own goroutine outside the Bubble Tea loop and deliver events via `Program.Send`, treat events as dirty bits and re-read state, and gate every async result with a generation/provenance guard.

Two premises in the initial brief were disproven by source-level verification, and both change the plan. First, a verbatim port of `gitlglive`'s file-watch list (`HEAD`, `logs/HEAD`, `refs/heads/main`) is guaranteed to die silently after the first commit: git updates refs by lockfile + rename, and kqueue destroys a file watch on rename with no error. Directory watching with `Event.Name` filtering is mandatory, not stylistic. Second, `bubbles/viewport` is **not** vertical-only — horizontal scrolling with ANSI-aware `ansi.Cut` slicing already exists (one `SetHorizontalStep` call enables it), so the user's table-stake #1 is nearly free and no custom scroller should be written. A third verified finding: wrapping git's colored output in a lipgloss background does not work (the first inner SGR reset kills the background, and `Width()` re-wraps the line), so commit selection must be a gutter marker, not a background highlight.

The recommended approach is: Go 1.27.1 + the Charm **v2** generation pinned at `charm.land/*/v2` (bubbletea v2.0.9, bubbles v2.2.1, lipgloss v2.0.6, glamour v2.0.1), fsnotify >= 1.10.1, shell-out to the system `git` binary through a single hardened invoker seam. The roadmap should be risk-first: build the git seam and the watcher **headless** and prove them against a real repo (commit, checkout, branch create, `git gc`, an editor save that must produce no event) before any Bubble Tea code exists, then build the `.planning/` parser headless before any recap UI. The three dominant risks — kqueue watcher semantics, render-loop economics under event bursts, and reading `.planning/` files mid-write — each have a concrete, researched mitigation (directory allowlist + re-arm + liveness check; immutable snapshot swap + generation guard + render cache; debounce + frontmatter fence check + keep-last-good).

## Key Findings

### Recommended Stack

Verified first-party against GitHub releases and each dependency's `go.mod` at the tag. The single biggest stack decision is **start on Bubble Tea v2, not v1**: v2 GA'd 2026-02-24, the ecosystem moved to `charm.land/*/v2` vanity paths, and v1/v2 types are not interchangeable — starting on v1 forces a migration within the first milestone. A hard prerequisite: the local toolchain is Go 1.25.6 but glamour v2.0.1 declares `go 1.25.8`, so the toolchain must be bumped (recommend 1.27.1) before `go mod tidy` succeeds.

**Core technologies:**
- **Go 1.27.1** (min 1.25.8) — toolchain; binding constraint comes from glamour v2's go.mod
- **bubbletea v2.0.9** (`charm.land/bubbletea/v2`) — TUI runtime; v2's synchronized updates (mode 2026) directly suppress tearing on event-driven redraw, plus a native progress bar and viewport `LeftGutterFunc` for selection
- **bubbles v2.2.1** — `viewport` (vertical + horizontal scroll, ANSI-aware `ansi.Cut` slicing, `SetHorizontalStep` — **disabled by default**), `key`, `help`, `spinner`
- **lipgloss v2.0.6** — layout/styling; v2 styles are pure values (no global renderer), which suits the redraw-on-event model
- **glamour v2.0.1** — markdown rendering; only needed for the v2 viewer, but it brings **goldmark v1.7.8 and chroma v2.14.0 transitively** — reuse goldmark for the `.planning/` parser rather than adding a second parser
- **fsnotify >= v1.10.1** — watch `.git` internals and `.planning/`; >=1.10.1 specifically (kqueue fd leak #740 fixed, one bad entry no longer aborts `Add` #748). macOS backend is kqueue — one fd per watched path, no recursion, watches die on rename
- **git binary via shell-out (single `gitcli.Invoker` seam)** — not go-git (v6 alpha; real memory-blowup reports on large repos); identical semantics to the user's existing tooling
- **stdlib `flag`** — two or three subcommands do not justify cobra/urfave; each subcommand gets its own `FlagSet`
- **`go.yaml.in/yaml/v3` v3.0.2** — maintained successor to `gopkg.in/yaml.v3` (same API); fall back to `gopkg.in/yaml.v3` v3.0.1 only if offline module-cache constraints bite
- **`github.com/charmbracelet/x/ansi`** (transitive) — `Cut`/`StringWidth`/`Truncate`; the single most important utility in the project; never `len()` and never `go-runewidth`

**Conflict resolved:** STACK.md suggests `gocloc` for the LOC KPI; ARCHITECTURE.md recommends `git ls-files -z --cached --exclude-standard` + in-Go line counting, and PITFALLS.md M7 independently warns that naive counting inflates numbers 3–10x. **Recommendation: drop gocloc.** `git ls-files` gets `.gitignore` semantics for free (the largest correctness lever), needs no dependency, and the `gocloc` alternative is exactly the CLI-tool path the project is trying to avoid. Revisit only if a language-aware code/comment/blank breakdown is wanted later.

### Expected Features

Research across tig, lazygit, gitui, gh-dash, wtfutil, k9s, viddy, plus spec-dashboard prior art (spectatui, kiro-radar, bmad-loop, bmad-dash). Two of the user's stated table stakes are confirmed as **gaps in the reference tools themselves**: real horizontal scroll of the commit list (only tig has it; lazygit truncates) and history scrollback without loading the world (tig/lazygit both load full history and cost hundreds of MB to GB on large repos). That is the opening.

**Must have (v1 table stakes):**
- Live event-driven refresh, zero polling, sha-compared redraw — the entire thesis; no reference tool does it (all require `R` or poll on timers)
- Vertical scroll + cursor-following selection (with scroll-off margin), page/half-page jumps, `g`/`G`, return-to-HEAD
- **Scrollback beyond the initial window** (user table stake #2) — requires a bounded/incremental window policy decided first; every other log feature sits on top of it
- **Horizontal scroll with a pinned graph/selection gutter** (user table stake #1) — pin the graph as a fixed gutter, pan only the body; this decision must be made before the line renderer is written
- Explicit truncation + off-screen indicators (edge markers + position counter)
- `/` filter routed **server-side** (`git log --grep`/`--author`/`-- <path>`) so results span all history without loading it — client-side search over a window is a lie
- Copy hash via OSC 52 (no mouse) with visible confirmation
- "N new commits" freeze + jump counter — obligate, not optional: event-driven refresh *will* deliver commits while the user reads history
- Narrow-pane tiers (narrow 45–80 is the default herdr case; compact <45; hard floor <20 cols / <6 rows), column-priority degradation, minimum-size guard message
- Waves -> phases -> plans drill-down from GSD artifacts (highest-complexity item; plan parser and drill-down as separate phases)
- KPI dashboard: progress (one documented precedence rule across STATE.md / ROADMAP table / checkboxes), LOC, verification failures, human checkpoints (`autonomous: false`)
- Recap live refresh on recursive `.planning/` watch (debounced), keep-last-good on malformed/partial artifacts
- On-demand build/test error KPI via a per-project configured command — explicit key press only, non-blocking, last-run visible
- Scriptable subcommands (`efx-next log`, `efx-next recap`), `?` help overlay, manual refresh binding

**Should have (competitive, v1.x):**
- Attention queue merging human checkpoints + `human_needed` verifications + blocked UAT + STATE blockers
- Deterministic "next action" recommendation (first incomplete wave -> first runnable plan -> verification/UAT status) — the recap's best differentiator
- Milestone grouping, commit<->plan linking (the only cross-view feature; needs both parsers stable)

**Defer (v2+):** commit detail + per-commit diff, working-tree diff, glamour markdown/code viewer (as a full-screen takeover, never a split), path-scoped history, write-back to `.planning/`, any AI recap.

**Anti-features to keep out of v1:** word-wrapping commit lines (destroys the one-row-per-commit model and graph alignment), mouse capture (breaks herdr drag-select-to-copy), timer polling, in-log mutating actions, glamour-rendering the recap's artifact bodies, write-back, and re-parsing all artifacts on every filesystem event.

### Architecture Approach

Three layers with strictly inward dependencies — `tui -> domain -> adapters` — and two unbreakable rules: **nothing outside the `tui` package imports Bubble Tea**, and **no domain package performs terminal I/O**. That discipline is what makes the scriptable subcommands a 50-line addition instead of a second implementation, and it makes the parsers testable against fixture markdown with no terminal.

**Major components:**
1. `internal/tui` — root model (focus enum + overlay stack), `logview`, `recapview`, `overlays`; reads stores in `View()`, never computes there
2. `internal/gitsrc` — bounded commit snapshot, HEAD sha, generation counter; immutable `Snapshot` swapped by pointer under a mutex
3. `internal/planning` — `.planning/` discovery + per-artifact parsers (roadmap/state/plan/verification/uat), tolerant frontmatter, per-file last-good cache, `[]Problem` diagnostics
4. `internal/kpi` — progress (derived + cross-checked), LOC, on-demand command; every value carries `Derived` vs `Measured` provenance
5. `internal/gitcli` — **the only place a process is spawned**; explicit args (no shell), hardened env, timeout, output parsing
6. `internal/watch` — fsnotify directory allowlist, recursive `addTree`, quiet-period debounce (150 ms git / 200 ms planning), path->`DirtySet` classification, liveness detection, idempotent `Close()`

**Key patterns:**
- **Single root model + focus enum + modal priority layering** (overlays first, global keys, then delegate). No interface tree of sub-models — Bubble Tea's value-returning `Update` makes it type-assertion soup with no payoff at 2 views. Return `tea.Batch` exactly once.
- **Immutable snapshot swap + provenance/generation guard** — every async result carries the generation it was computed for; `Update` drops stale results. This is the single most important correctness mechanism because events arrive faster than git runs (~30–40 ms per git call vs a 150 ms debounce).
- **Watcher outside the tea loop** — `Program.Send` blocks on an unbuffered channel: safe after shutdown, free backpressure, and it coalesces bursts. Never call `Send` from `Update`. Use two goroutines (fsnotify pump + debounced sender).
- **Selective watching by construction** — never subscribe to `.git/index`, `.git/objects/**`, or the working tree; the watch set is derived from `git rev-parse --absolute-git-dir/--git-common-dir` and registered as directories. Not subscribing is robust; filtering is the fragile second-best.
- **Bounded window + viewport virtualization** — one combined `git log --max-count=200` call (graph + colors + `%x1f`-delimited fields in a single process); page in `--skip` + 200 on demand; `SetContent` only when the line set actually changed and the user's anchor commit preserved.
- **Parse strategy: split the frontmatter fence (string surgery), then decode** — YAML for frontmatter, goldmark v1 AST for ROADMAP/STATE bodies (already in the tree via glamour). `must_haves.artifacts` are `{path, provides}` **maps**, not strings: use a tolerant `UnmarshalYAML` that accepts scalars and maps, skips bad items, never fails the plan. Read `wave` from frontmatter, never recompute it.

**Narrow-width rule:** *log rows never wrap, panels reflow, chrome truncates.* Floor at 24 columns x 4 rows; breakpoints at 24 / 40 / 80 / 120. Use `lipgloss.Width`/`ansi.StringWidth` for all measurement, `ansi.Truncate` for all clipping, subtract frame size before laying out children, and debounce expensive re-render (glamour) on resize.

### Critical Pitfalls

1. **File watches die silently on rename (C1)** — the `gitlglive` model does not port to fsnotify: kqueue removes the watch on `Rename` with no error, and git renames on every commit. Watch directories, filter `Event.Name`, re-arm on Remove/Rename, keep `logs/HEAD` as the primary signal, always confirm with a HEAD sha re-read. Prevention phase: 1 — verify with a two-commit test.
2. **Event storms and fd blow-up (C2) / index churn and self-triggered loops (M6)** — never `Add(".git")` recursively (one kqueue fd per entry; `.git/objects` would be catastrophic); watch an explicit allowlist; filter `Chmod` and `*.lock`; use `NewBufferedWatcher`; set `GIT_OPTIONAL_LOCKS=0` on every invocation so the tool can never cause `index.lock` contention.
3. **Render-loop violations (C7) + polling as a "safety net"** — `View()` must never compute, fetch, parse, or render markdown; all git/parse work goes in `tea.Cmd` goroutines; a 1-second `tea.Tick` "just in case" breaks the project's core value and masks watcher bugs. Make watcher health *visible* and the manual refresh key the escape hatch.
4. **Escape-sequence injection (C6)** — commit subjects, branch names and `.planning/` content are untrusted input crossing into a TTY; bubbletea/lipgloss are not sanitizers. One `sanitize()` choke point at parse boundaries (strip C0/C1, neutralize ESC/OSC 52), applied to glamour input too. gsd-tools itself labels `.planning/` frontmatter "untrusted input".
5. **Reading `.planning/` mid-write (C10)** — agents write files incrementally and fsnotify has no `IN_CLOSE_WRITE`. Debounce first (200 ms), check frontmatter fence balance, decode YAML permissively, and **keep last-good on error, accept on success including an empty success**; show a subtle stale badge, never blank the pane. Build this in the same phase as the parser, not as a hardening pass.
6. **Terminal not restored (C8) and process/goroutine leaks (M10)** — never set `WithoutCatchPanics`; recover in every goroutine you spawn; per-command contexts with `Cmd.Cancel`/`WaitDelay` and process-group kill for the configurable build command; close watchers and reap children on quit.

## Implications for Roadmap

Based on combined research, the recommended structure is 5 phases, sequenced risk-first and headless-first. Both ARCHITECTURE (an 8-step build order) and PITFALLS (a P1–P5 capability map) independently converge on this shape; the mapping below merges them.

### Phase 1: Headless foundation — git seam + watcher core
**Rationale:** Every risk that can be retired without a UI sits here. The watcher's kqueue semantics are the project's single most dangerous unknown (silent failure mode), and the git seam's env/args policy is a 6-pitfall prevention point. Prove both against a real repo before any TUI exists — debugging the rename trap through a Bubble Tea event loop is materially harder.
**Delivers:** `internal/domain`, `internal/gitcli` (one spawn seam, hardened env, no shell), `internal/gitsrc` (bounded window, HEAD sha, generation), `internal/watch` (directory allowlist, debounce, classification, liveness check); `efx-next log --json`; a throwaway `efx-next watch --verbose` 30-second observation harness. Prerequisite: bump Go to >=1.25.8 (recommend 1.27.1) and pin fsnotify >=1.10.1.
**Addresses:** log data model and fields, scriptable-subcommand seed, bounded history window.
**Avoids:** C1, C2, C3, C4, C5, C6 (choke point established), M5, M6, m6.
**Verification:** two commits without restart; `git gc`/packed refs; worktree + submodule; unborn/detached HEAD; an editor save producing **no** log event; redraw count == 1 per commit.

### Phase 2: Live log view (TUI shell + viewport + narrow layout)
**Rationale:** Both user-named table stakes land here, and the generation/provenance guard is only exercisable once events flow into a running UI. The high-risk plumbing is already proven, so this is UI assembly over known-good parts.
**Delivers:** root model + focus enum + overlay stack; `tui/logview` on the bubbles viewport (`SetHorizontalStep`, pinned selection gutter via `LeftGutterFunc` or a marker prefix, `reapplyBg` only if a full-row background is truly wanted); width tiers 24/40/80 with floor at 24x4; explicit truncation + edge markers + position counter; "N new commits" freeze; relative-date policy (60 s label-only ticker with change comparison, absolute fallback beyond a threshold); manual refresh; OSC 52 copy hash; `?` help; watcher wired via `Program.Send` with generation guard and anchor-preserving scroll.
**Uses:** bubbletea v2 / bubbles v2 viewport / lipgloss v2 / x/ansi.
**Implements:** presentation layer + live event pipeline (ARCH steps 3–4).
**Avoids:** C7, C8, C9, M2, M3, M8, m1–m3.
**Verification:** horizontal scroll correct on real `--graph --color=always` output at 24/30/40/80 cols with CJK/emoji; idle CPU ~0; selection survives scroll and resize.

### Phase 3: GSD parser, headless (`recap --json`)
**Rationale:** FEATURES explicitly says to plan the parser and the drill-down as separate phases; the parser is the highest-complexity item and is fully testable without a terminal against fixture markdown. Keeping it headless means its rules get locked against **real** artifacts rather than against UI behaviour.
**Delivers:** `internal/planning` — discovery rules (decimal phase sort `02.1` between 2 and 3; both `NN-MM-PLAN.md` and legacy `NN-PLAN.md`; scan both `phases/` and `milestones/*-phases/`), two-stage parse (fence split, then tolerant YAML + goldmark AST), tolerant `must_haves` decoder, per-file last-good cache + `[]Problem`, progress cross-check rule (SUMMARY-existence-derived displayed; STATE.md shown alongside when divergent, logged as a Problem); `testdata/` populated with copied real artifacts from this repo and `~/Dev/efx-mux`.
**Avoids:** C10, Anti-pattern 8 (`must_haves` as `[]string`), ad-hoc regex parsing.
**Verification:** parser golden tests over torn/partial/empty/malformed fixtures; decimal phase ordering; tolerant decode of both `must_haves` shapes.

### Phase 4: Recap dashboard + live `.planning/` refresh
**Rationale:** The drill-down is UI assembly over a proven parser, and the recursive `.planning/` watch belongs with it — the watcher plumbing was proven in Phase 2, and incremental re-parse only makes sense once the model exists. Derived KPIs (progress, verification failures, human checkpoints, LOC) are computed from the same model.
**Delivers:** `tui/recapview` waves->phases->plans drill-down (k9s-style Enter/Esc stack, no splits); KPI strip with provenance-aware rendering (`Derived` unadorned, `Measured` timestamped/stale-marked); KPI collapse to one line below ~80 cols; recursive `.planning/` watch + `map[absPath]ArtifactRef` incremental re-parse with directory-level fallback; stale/parse-warning badge; LOC via `git ls-files` + extension allowlist + generated/lockfile/minified skip, cached by HEAD SHA, off-thread with a time budget.
**Avoids:** C10 (kept-last-good now end-to-end), M1 (structured rendering — do **not** glamour-render artifact bodies; glamour is a v2 viewer feature), M7, Anti-pattern 5/6.
**Verification:** recap updates live while a file is being written; torn-write simulation; LOC fixture repo with `node_modules`/lockfiles asserting expected counts.

### Phase 5: On-demand build/test KPI + hardening
**Rationale:** The on-demand command is the only KPI that can hang and the only component that executes arbitrary user-configured code; ARCHITECTURE sequences it last because it depends on the process lifecycle proven in earlier phases. Hardening closes the "looks done but isn't" checklist.
**Delivers:** per-project build/test command (config file with `argv` preferred; `exec.CommandContext` + timeout + process-group kill on quit + bounded output; classification exit-code -> configurable regex -> heuristic, reporting which method produced the number; "last run HH:MM:SS" display); watcher-degradation banner + `r` escape hatch (M9); non-TTY plain output for subcommands; soak tests (fd/goroutine stability, terminal restoration after SIGINT and injected worker panic, idle-CPU assertion).
**Avoids:** C5 trust boundary, C8, M9, M10, m4.
**Open decision:** where the on-demand command config lives — `.planning/config.json` is **read-only by constraint**, so prefer a separate read-only `.efx-next.toml`/`.efx-next.json`; resolve during plan-phase.

### Phase Ordering Rationale

- **Risk-first, not models-first.** Steps 1, 3, 5 are headless and `go test`-able; that is where the majority of the project's risk lives. UI phases then assemble over proven parts.
- **Bounded window gates everything in the log view.** Selection, search scope, and the new-commits freeze all behave differently under a windowed model — decide the window policy before building any of them (Phase 1).
- **Server-side search is forced** by the windowed model: `/` filters route to `git log --grep`/`--author`, never to in-memory filtering of the loaded window (Phases 1–2).
- **Parser robustness ships with the parser**, not as a later hardening pass — partial writes are guaranteed, not exceptional (Phase 3).
- **Derived KPIs before measured KPIs:** progress/LOC are free and belong with the recap; the command KPI is the only one that can hang and is last (Phases 4–5).
- **The subcommands are not a phase** — if the `tui -> domain -> adapters` boundary holds, `log --json` and `recap --json` fall out of Phases 1 and 3 respectively; Phase 5 only adds non-TTY polish.
- **Deferred cleanly:** attention queue and deterministic "next action" need all four artifact parsers proven (v1.x); commit<->plan linking needs both views stable (v1.x); diffs/viewers/write-back are v2 (write-back would also break the read-only invariant and fight concurrently-running agents).

### Research Flags

**Phases needing a deeper look during plan-phase (validation, not fresh research — the mechanism research is largely done):**
- **Phase 1:** run the 30-second `/watch --verbose` spike, then decide the FSEvents fallback question (ARCHITECTURE gap: kqueue is less reliable than FSEvents under load; the fallback stays contained because nothing outside `internal/watch` imports fsnotify). Also observe the actual `.git/HEAD.lock` Create + HEAD Rename event sequence in practice.
- **Phase 3:** sample 3–5 real `.planning/` trees to confirm the observed distribution of `VERIFICATION` statuses/`score` shapes and UAT result vocabularies before locking the error-KPI parse rules.
- **Phase 5:** resolve the config-file location and document the command trust boundary (arbitrary code execution from user-owned config).

**Phases with standard, well-documented patterns (skip research-phase):**
- **Phase 2:** Charm viewport/keymap patterns are documented and the API was source-verified; the only non-standard item is a smoke test that bubbletea v2's mode-2026 queries behave under herdr (a test, not research).
- **Phase 4:** recap drill-down is conventional single-column tree rendering; the parser is the hard part and it is Phase 3. No new third-party integration appears here.

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | HIGH | Versions, module paths and go.mod constraints verified first-party at each tag; MEDIUM judgment calls on CLI shape (stdlib `flag`) and the resolved LOC approach |
| Features | HIGH | Reference-tool docs (tig/lazygit/gh-dash/wtfutil/k9s) read directly; GSD artifact formats read from this repo's own templates/workflows; MEDIUM on terminal-dashboard KPI conventions (no canonical spec) |
| Architecture | HIGH | Watcher semantics, viewport h-scroll/`ansi.Cut` behaviour, lipgloss background failure and git timings verified against pinned dependency source in the local module cache and by direct execution; MEDIUM on framework choice and a few integration details (config file location, ROADMAP section variety) |
| Pitfalls | MEDIUM | Mechanisms verified against official docs, fsnotify backend source and git's own history; several user-facing symptom claims come from single-source community reports (flagged LOW in PITFALLS.md) |

**Overall confidence:** HIGH for the design direction — the two decisions that would otherwise sink the project (directory watching, viewport-based h-scroll) were verified at source level, not inferred. MEDIUM for a small set of integration details enumerated below.

### Gaps to Address

- **FSEvents fallback:** decide after the Phase 1 watcher spike produces real observations; keep the change contained to `internal/watch`.
- **On-demand KPI config location:** `.planning/config.json` is off-limits (read-only constraint); choose a separate project config file and document that its command value is trusted, user-owned code execution.
- **Error-status sampling:** the templates are well specified but real-world `status`/`score` distributions were not sampled across projects — validate before locking parser rules in Phase 3.
- **herdr + bubbletea v2 coexistence:** smoke-test mode 2026 (synchronized updates) and other modern terminal queries early in Phase 2.
- **ROADMAP section variety:** older projects used different section layouts — the parser must treat every section (including `## Milestones`) as optional and never require one.
- **Toolchain and dependency availability:** local Go is 1.25.6 (needs >=1.25.8); the `charm.land/*/v2` modules are not in the local module cache (first `go get` needs network); fsnotify 1.9.0 is cached but >=1.10.1 is recommended; use goldmark **v1**, never v2 (extensions unported); use `go.yaml.in/yaml/v3` (fall back to `gopkg.in/yaml.v3` only if offline).
- **Resolver-checked decisions for planning:** bubbletea v2 over v1 (pin one generation, CI-enforce it), git shell-out over go-git, `git ls-files`-based LOC over gocloc, stdlib `flag` over a CLI framework until ~4+ commands.

## Sources

### Primary (HIGH confidence)
- GitHub Releases API + `go.mod` files read at each tag (verified 2026-09-12): bubbletea v2.0.9, lipgloss v2.0.6, bubbles v2.2.1, glamour v2.0.1, fsnotify v1.10.1, goldmark v1.8.6/v2.0.2, go-git v5.19.2/v6-alpha, chroma v2.27.0, gocloc v0.7.0, cobra v1.10.2, urfave/cli v3.11.0, GoReleaser v2.18.1
- Local module cache source reads: `bubbles@v1.0.0` and `charm.land/bubbles/v2@v2.2.1` viewport (`xOffset`, `SetHorizontalStep` default-disabled, `findLongestLineWidth`, `ansi.Cut`, `LeftGutterFunc`); `charm.land/bubbletea/v2@v2.0.9`/`bubbletea@v1.3.10` `Program.Send` (unbuffered channel); fsnotify `backend_kqueue.go` (watch removal on Rename, `dirChange`, fd-per-path) + README platform matrix and Chmod guidance
- This repo's own GSD artifacts: `.claude/gsd-core/templates/{roadmap,state,phase-prompt,verification-report,UAT}.md`, `bin/lib/frontmatter.cjs` (`PLAN_REQUIRED_FIELDS`, `must_haves` shapes, "untrusted input"), `bin/lib/roadmap.cjs` (wave grouping, skip-don't-guess)
- `~/.config/efx/scripts/gitlglive` — proven watch set, gitdir/commondir resolution, double-read HEAD race guard, redraw-on-sha-change, watcher liveness check
- `~/Dev/efx-mux/src/services/gsd-parser.ts` — predecessor parser as behavioural spec
- Local execution measurements: `ansi.Cut` column accuracy on real colored `git log`, lipgloss background failure over inner SGR resets, `git log --max-count` 200/500/2000 timings (30–40 ms), `rev-parse` discovery output

### Secondary (MEDIUM confidence)
- tig manual, lazygit keybindings + PRs (#3505, #3533, #3402, #3197, #3309), gitui docs + Linux-repo benchmark, gh-dash docs, wtfutil docs + discussion #1446, k9s docs, viddy docs — feature conventions and scrollback-cost evidence
- Planning-dashboard prior art: spectatui, kiro-radar, bmad-loop, bmad-dash — read-only observer model, recompute-on-read, next-step ladders
- Narrow-pane/responsive TUI layout guides (lyra-tui-designer, ratatui-family tiers, sam-mission-control #29, kasmold-tui-design) — breakpoint convergence and anti-patterns (border-everywhere, status-bar overload, terminal-level clipping)
- Community watcher references: fsnotify issue #372, beads daemon watcher, codediff.nvim PR #151, gitui `--polling`; git `GIT_OPTIONAL_LOCKS` docs; golang/go #21922; production Bubble Tea architecture guide; lazygit Codebase Guide

### Tertiary (LOW confidence — flagged in PITFALLS.md, needs local validation)
- Single-source symptom reports: bubbletea #573 (alt-screen resize artifacts), lipgloss #562 (emoji width, disputed), NO_COLOR inconsistency in git, `--all --graph` pathological cases

---

*Research completed: 2026-09-12*
*Ready for roadmap: yes*
