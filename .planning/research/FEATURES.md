# Feature Research

**Domain:** Go single-binary terminal TUI — live git log viewer + deterministic GSD planning dashboard, keyboard-first, narrow-pane (herdr) native
**Researched:** 2026-09-12
**Confidence:** HIGH for git-log TUI conventions (tig/lazygit/gitui docs and keybinding references are authoritative); HIGH for narrow-pane layout tiers and Go/Charm implementation mechanics; MEDIUM for terminal dashboard KPI conventions (pattern-sourced, no single canonical spec); HIGH for GSD artifact structure (read directly from `.claude/gsd-core/templates/` in this repo).

## Scope & Method

Reference set studied: **tig** (tigmanual(7)), **lazygit** (official `Keybindings_en.md`), **gitui**, **gh-dash**, **wtfutil**, **viddy**, **k9s**, plus spec-driven-development dashboards: **spectatui** (GitHub Spec-Kit TUI), **kiro-radar**, **bmad-loop**, **bmad-dash**, and the **Charm** stack docs (bubbles viewport, lipgloss) that efx-next will build on.

Two behaviours are confirmed as *gaps in the reference tools themselves*, which is why they matter here:

1. **Horizontal scroll of the commit list.** tig has it (`Left`/`Right` scroll one column, `|` resets to column 0). lazygit does not have a real per-list horizontal model for commits — it exposes `H`/`L` "sideways scroll" as a generic list-panel binding, but the commits list is rendered into a fixed column budget and long subjects are handled by PR-level fixes for "very long subjects" rather than by panning. Truncation is the ecosystem default.
2. **Scrolling far back through history.** tig and lazygit both load the full rev-list by default (`--since`/`-n` are the documented performance escape hatches), so scrollback "works" but at a memory/time cost measured in the hundreds of MB to GB on large repos (gitui benchmark on the Linux repo: gitui 0.24 s / 0.17 GB, lazygit 57 s / 2.6 GB, tig 4 m 20 s / 1.3 GB). A live pane cannot pay that.

Both are exactly the two table stakes the user already named. Neither is solved well in the wild — that is the opening.

---

## (a) Live Git Log Browsing

### Table Stakes

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Vertical scroll with selection following cursor | Core reading motion; every git TUI has it | LOW | `j`/`k`, arrows. Selection must stay visible (`scrollOffBehavior`-style margin: keep 1–3 lines of context around the cursor rather than hard-clamping to the edge — lazygit added `gui.scrollOffBehavior` precisely because hard clamping feels broken). |
| Full-page and half-page jumps | Reading long distances without 200 keypresses | LOW | lazygit: `,`/`.` prev/next page, `<pgup>`/`<pgdown>` for the main panel. tig: `ScrollBack`/`ScrollFwd` page, `Insert`/`Delete` one line. Pick `Ctrl+u`/`Ctrl+d` (half page) + `PgUp`/`PgDn` (full page). |
| Jump to top (HEAD) / bottom (oldest) | Universally present; `g`/`G` muscle memory | LOW | lazygit `<`/`>`; tig Home/End-style. Also needed: a **return-to-HEAD** binding after the user has scrolled away. |
| Scrolling back beyond the initial window | The user's stated table stake #2. Missing = the pane shows "the last 30 commits" and nothing else | MEDIUM | Requires incremental history loading (`git log --skip=N -n M`) or a bounded full load. See dependency chain below — this is the single most load-bearing feature in the log view. |
| Commit line content: short hash + author + date + subject | Minimum identification set; all four tools show these | LOW | `git log --pretty=format:` with `%h %an %ar %s`. Field widths must be computed from the pane, not hardcoded. |
| Ref decorations (branches, tags) on the commit line | Users locate "where am I" by branch label; tig lists repo refs in the main view, lazygit draws branch labels in the list | LOW | `%d` / `--decorate=short`. In a narrow pane, abbreviate aggressively and use colour, not text, for identity. |
| Keyboard commit selection with visible highlight | Already a validated requirement | LOW | The highlight must survive horizontal scroll and resize. |
| `/` incremental search with `n`/`N` | tig (`/` fwd, `?` back, `n`/`N`, POSIX ERE or PCRE), lazygit (`/` in-panel search), gitui (browse/search commit log), k9s (`/` filter) | MEDIUM | Two distinct behaviours exist: **highlight-and-jump** (tig) vs **filter-the-list** (lazygit/k9s). Filtering is the better narrow-pane affordance — fewer visible rows means hiding non-matches beats hunting highlights. |
| Search scope must be the whole history, not the loaded window | Users search for an old commit, not the one on screen | MEDIUM | **Design consequence:** naive in-memory search over a windowed list is a lie. Either run `git log --grep=<pat>` server-side (cheap, exact, no full load) or load-to-end before searching. Prefer `--grep` / `--author` / `-- <path>` server-side filters. |
| Relative date display, toggleable to absolute | Relative ("3 hours ago") is the glanceable default in lazygit and gh-dash; tig makes the date format configurable | LOW–MEDIUM | **Trap:** with zero polling, a relative timestamp rendered once silently becomes a lie ("2 minutes ago" forever). Either (a) treat every filesystem event *and* every user interaction as a re-render trigger, or (b) show a compact absolute date (`09-12 14:03`) in the list and reserve relative time for the header/footer of the selected commit. Recommendation: **(b) plus a toggle**. |
| Commit graph column (`--graph`), toggleable | Graph is expected by anyone coming from `gitlglive` (which draws a graph) and from lazygit (`git.log.showGraph`) | MEDIUM | The graph is the reason long lines are long. **Do not make the graph scroll horizontally with the text** — pin it as a fixed-width gutter and pan only the body. That single decision resolves most of the narrow-pane tension. |
| Copy commit hash | lazygit `<c-o>` copy SHA, `y` copy-attribute menu; gh-dash `copyurl`/`copyNumber` | LOW–MEDIUM | In a no-mouse TUI the clipboard must go through **OSC 52** (`\x1b]52;c;<base64>\a`). Bubble Tea has built-ins (`tea.SetClipboard` / `ClipboardMsg`). Fall back to platform tools, and show visible confirmation — silent failure is the norm (GNOME/VTE ignores OSC 52 entirely). Optionally shorten the default copy to `--abbrev=12`-style short hashes (lazygit added a config for exactly this). |
| Manual refresh binding | tig `R`, lazygit `R`, gh-dash `refresh`/`refreshAll`, wtfutil `Ctrl+R` | LOW | Cheap insurance when a watcher misses an event. Must be visibly idempotent. |
| "N new commits" indicator when scrolled away from HEAD | Users must never lose their place to an incoming commit | MEDIUM | **The most important differentiator hiding inside a table stake.** tig/lazygit reload and keep the selection anchored. With event-driven refresh you *will* receive events while the user is reading history; the correct behaviour is to freeze the viewport, increment a "↕ 3 new commits — `G` to jump" counter, and only auto-follow when the user is already at HEAD. |
| Empty / detached / unborn-HEAD states | A pane in a fresh or mid-rebase repo must say something, not render blank | LOW | gh-dash and wtfutil both degrade to explicit messages. Cheap; missing it makes the tool look broken. |

### Differentiators

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| Event-driven live refresh (zero polling) | tig requires `R`; lazygit requires `R`; gh-dash polls every 30 min by default; wtfutil polls per-module. A pane that is *always* current with no refresh key is the entire thesis of this project and is genuinely rare | MEDIUM | Proven by `gitlglive`: watch `HEAD`, `logs/HEAD`, `refs/**`; double-read the HEAD sha to dodge the write race; redraw only when the sha actually changes. fsnotify caveats are real and must be designed for: watch **directories** not files, handle atomic-rename saves (`Create`/`Rename`, not just `Write`), re-add dropped watches after rename, debounce ~100 ms, and coalesce bursts. Keep a polling fallback only as a last resort. |
| Real horizontal scroll of commit lines (`H`/`L` or `←`/`→`) | The user's stated table stake #1, and the gap in lazygit. tig is the only reference implementation (`Left`/`Right` one column, `|` to column 0) | MEDIUM | Implemented almost for free by `bubbles/viewport` ≥ v0.21.0: it carries `xOffset`, `MoveLeft`/`MoveRight`, `SetHorizontalStep`, `ResetIndent`, and tracks `longestLineWidth` so it cannot over-scroll past the end. Slicing is ANSI-aware via `ansi.TruncateLeft` / `ansi.Truncate` from `github.com/charmbracelet/x/ansi` — styles survive the cut. Pin the graph/selection gutter so only the body pans. |
| Always-visible off-screen indicators (horizontal *and* vertical) | Makes invisible overflow a visible affordance; slim scrollbars exist in lazygit, and the layout guidance is explicit that a position indicator belongs on screen | LOW | Two cheap signals: (1) a dim edge marker (`›` / `‹`) on lines that overflow the pane, (2) a position counter in the header — tig's title format `[main] c622eefaa… − commit 1 of 61 1%` is the canonical pattern and fits a narrow pane. |
| Filter-first search that survives windowed history | Correctness under incremental loading; no other tool in the set does this well | MEDIUM | Route filters to `git log --grep` / `--author` / `-- <path>` so results are globally correct without loading the world. |
| "New commits" freeze + jump counter | Protects reading position during agent-driven commit storms — precisely the efx-next use case (herdr + Claude Code committing continuously) | MEDIUM | See table stakes row; the differentiator is that the auto-refresh tools (gh-dash, wtfutil) don't do it because they poll slowly enough not to notice. |
| Anchored repository context in the header | The pane must answer "which repo/branch am I looking at" without a shell command | LOW | lazygit's status panel and tig's title window both do this. For a pane that lives beside an agent, showing `repo-name  branch  ↑2↓1` is disproportionately valuable. |

### Anti-Features

| Anti-Feature | Why Requested | Why Problematic | Alternative |
|--------------|---------------|-----------------|-------------|
| Word-wrapping commit lines in the pane | "Then nothing is hidden" | Destroys the one-commit-per-line scanning model that is the entire point of a log view; breaks graph-column alignment; a 40-col pane turns one commit into 4 rows and kills history density | Horizontal scroll with pinned gutter + edge overflow marker |
| Commit detail pane / per-commit diff in v1 | Every reference tool has one (tig `Enter` splits and shows the diff, lazygit always shows it) | Explicitly deferred in PROJECT.md. It also forces a two-pane layout that is unworkable under ~90 columns — i.e. exactly the herdr splits this tool targets | Compensate by making the single line information-dense (hash, author, age, refs); revisit in v2 with a full-screen takeover rather than a split |
| `--follow` rename tracking as a mode | "Accurate history for renamed files" | `--follow` is single-path only, forces a full commit walk, and triggers rename detection whose cost and results are both unstable (`inexact rename detection was skipped due to too many files`). It cannot coexist with live incremental loading | Out of scope for v1. If path-history returns later, run `git log --follow -- <path>` as an explicit one-shot query, never as the live mode |
| Always-on path/author filter columns | Matches git GUI muscle memory | In a 40–60 col pane a filter UI (even a single-line prompt with chips) eats 1–2 rows and constantly needs clearing; contributes nothing while browsing | Server-side filter *mode* toggled by one key, with a visible dimmed state line only while active. No persistent filter chrome |
| Mouse selection / mouse capture in the TUI | "Standard in TUIs" | PROJECT.md constraint: herdr's drag-select-to-copy must keep working; mouse capture would break the user's primary copy path *and* add a second interaction paradigm to maintain | OSC 52 copy bindings + keyboard-only navigation |
| Infinite/lazy scroll that never terminates | Smooth feel | A live pane that keeps `git log` processes alive while the user idles violates the near-zero-idle-CPU promise, and `git log --skip=N` deep in history is O(N) | Bounded window (e.g. 200–500 commits) with explicit "load more" / page-to-end, or a `--since` default with an explicit "load full history" action. Cache the loaded window; never re-walk on every event |
| In-log commit actions (cherry-pick, checkout, tag, reset) | lazygit has ~25 of them; the muscle memory is strong | v1 is read-only by decision. Even read-only-looking actions like `<space>` checkout mutate the repo and re-trigger the watcher, creating feedback loops against the live view | Keep the key space free for navigation/filtering/copy. Mutation belongs in v2+ behind explicit confirmation, or stays in lazygit |

---

## (b) Narrow-Pane Behavior (herdr splits)

This area has the strongest cross-source consensus of anything researched. Four independent layout guides converge on the same breakpoint tiers.

### Table Stakes

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Width-responsive layout recomputed on `tea.WindowSizeMsg` | A pane is resized constantly by herdr splits; a frozen startup layout produces the classic "half-overwritten frame" | LOW | Compute layout in `Update`'s `WindowSizeMsg` handler — **never in `View`**, which runs every frame. Bubble Tea delivers `WindowSizeMsg` automatically on SIGWINCH; do not poll `term.GetSize`. |
| Scroll offsets and selection re-clamped on resize | Shrinking rows strands the selection past the end of the list; shrinking columns strands `xOffset` past `longestLineWidth` | LOW | Vendor guidance is explicit: on each size event, re-evaluate the tier, re-run layout, **re-clamp dependent state**, then repaint. `viewport.MoveRight` already clamps against `longestLineWidth - Width`. |
| Explicit truncation with ellipsis, never implicit clipping | Guidance: "always truncate explicitly — never rely on auto-wrap"; a cut line with no marker reads as a bug | LOW | Use ANSI-aware `ansi.Truncate`; never rely on terminal-level clipping. Pad *after* clipping, not before. |
| Off-screen content indicators | A dim scrollbar or counter; lazygit ships slim scrollbars, tig puts the counter in the title, layout guidance recommends counting over drawing | LOW | Combine: `commit 128/500 (26%) ↔ +12 cols` in a dim header line. |
| A minimum-size floor with a readable message | Guidance converged: below the hard floor, render a one-line guard instead of clipped fragments | LOW | Candidates: <20 cols or <6 rows → "pane too small — widen to N cols". Pick a floor below which no view is attempted. |
| Responsive breakpoints, single layout at typical herdr widths | See tier table below | MEDIUM | **Key decision:** with no side-by-side detail pane in v1, the only real breakpoint question is the KPI/detail row. Keep the log single-column at *all* widths — the layout problem largely dissolves |

**Breakpoint tiers from the sources (converged):**

| Tier | Width | Recommended behaviour |
|------|-------|-----------------------|
| Wide | ≥ 120–160 | Master-detail side-by-side is viable (this is where a future diff pane goes) |
| Standard | 80–120 | Single list + a one-row KPI strip; multi-column KPI cards |
| Narrow | 45–80 | **The efx-next default herdr case.** Single column, KPIs collapse to a single line of `key: value` pairs, no borders, 1-line header |
| Compact | < 45 | Focused pane only; drop column fields in priority order (author → date → refs); keep hash + subject; hiding fields beats slivers |
| Floor | < 20 cols or < 6 rows | One-line guard message |

### Differentiators

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| Column-priority degradation instead of fixed columns | gh-dash exposes per-column `hidden` / `width` / `grow`; the recurring complaint in the wild is fixed-width layouts that waste space when wide and truncate when narrow | MEDIUM | Define an ordered drop list per view (e.g. refs → author → date → graph) and drop fields by available width. Keep the subject last-to-die; it is the only field that must never be dropped |
| Pinned gutter for graph + selection marker | Makes horizontal scroll actually usable — the graph never leaves the screen, the subject pans under it | MEDIUM | This is the design answer to "graph eats 6 columns in a 40-col pane". No reference tool does it (they either truncate or pan everything) |
| Horizontal-scroll affordance that doesn't require discovery | A pan binding nobody knows about is a feature nobody has | LOW | Dim `›` on overflowing lines until the user first pans; keep the counter visible thereafter. Pair with a `?` help overlay listing bound keys |
| Zero-chrome narrow rendering | Border-everywhere is a named anti-pattern (visual weight without information in small panes) | LOW | In narrow tiers, separate regions with spacing, colour, or a single `─` divider rather than box borders. Preserve rows for content |
| Same view, both sizes | One renderer that adapts, not two code paths | MEDIUM | Test at 40 and 120 cols as standing fixtures; a renderer that only reads well at one width is a half-finished feature |

### Anti-Features

| Anti-Feature | Why Requested | Why Problematic | Alternative |
|--------------|---------------|-----------------|-------------|
| Fixed character grid layout (wtfutil-style `columns: [32,32,54]`) | Explicit control, and wtfutil proves it works | wtfutil's grid is specified in **characters**, so it is unusable on any pane narrower than the sum of its columns and wastes space on wider ones. gh-dash solves the same problem with `grow`/`width`/`hidden` for a reason | Proportional layout computed from `WindowSizeMsg`, with column drop-list degradation |
| Side-by-side master-detail below ~90 cols | Every git GUI does it; it "feels pro" | Below 90 columns both panes become unreadable slivers; guidance is unambiguous that hiding panes beats squeezing them | Single column with stack-of-views drill-down (k9s model: `Enter` in, `Esc` back) |
| Terminal-level clipping as the truncation strategy | Zero effort | Produces lines that are silently cut with no marker; wraps unpredictably with wide (CJK) glyphs, misaligning the graph | Explicit ANSI-aware truncate + ellipsis + overflow marker |
| `--graph` drawn at fixed width regardless of pane | Simpler | At 40 cols a deep merge graph can consume the whole line, leaving no subject visible | Compress/elide the graph at narrow tiers (collapse redundant lanes) and keep a minimum subject width; expose graph on/off like lazygit's `git.log.showGraph` |
| Mouse capture / mouse-wheel-as-primary-scroll | Convention in many TUIs; viddy even documents a `disable_mouse` toggle, i.e. it is a known trade-off | Breaks herdr drag-select-to-copy; adds a second input path to test | Keyboard scroll; leave mouse to the multiplexer |

---

## (c) Project-Status Dashboards in a Terminal

Sources: gh-dash (Go/Bubble Tea — the closest architectural sibling), wtfutil (tview, Go), k9s (the canonical drill-down TUI), viddy (diff/observer TUI), bmad-loop's TUI ("observer/launcher, never the engine"), dark-factory, Surge.

### Table Stakes

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Header line: identity + primary status | gh-dash sections, wtfutil module titles, dark-factory header (repo, milestone, timestamp) all open with this | LOW | For efx-next: `PROJECT  milestone  status  updated-ago`. One row. |
| Glanceable KPI values, not paragraphs | A dashboard exists to be read in one glance; the sources warn against status-bar overload (3–5 elements max: primary status left, help hint right) | LOW | Progress (X/Y plans, %), LOC, and error counts each get a compact representation. % + a block bar (`█░`) reads at any width |
| Progress bar rendered from blocks | Every reference does it; GSD's own `STATE.md` uses `[░░░░░░░░░░] 0%` — mirroring that idiom makes the recap feel native to the workflow | LOW | `ProgressBar(percent, width)` in a lipgloss loop; width must come from the pane. Pre-render/cache styled block strings — repeated `style.Render` calls are a measured cost in Surge |
| Status markers per row | dark-factory uses `■ complete ○ queued ⏳ in-progress`; k9s colours row status; GSD roadmap uses `[x]`/`[ ]` | LOW | Use a small, consistent glyph set. Keep emoji out (PROJECT.md: English labels; glyphs not emoji for alignment safety) |
| Drill-down tree with visible expansion state | The requested waves → phases → plans hierarchy | MEDIUM | `▸`/`▾` + indentation. Rendered-then-cached; recompute only when the parsed model or width changes |
| `?` help overlay listing bound keys | Present in gh-dash, k9s, wtfutil, viddy — effectively universal | LOW | Also the discovery mechanism for the less obvious bindings (copy hash, horizontal pan) |
| Keyboard navigation matching the log view | Inconsistent bindings between two views in the same binary is a usability bug | LOW | Shared navigation package: `j`/`k`, `Ctrl+d`/`Ctrl+u`, `g`/`G`, `Enter`, `Esc`, `q`, `/`. |
| Explicit loading/error states for on-demand KPIs | A key press that appears to do nothing reads as broken | LOW | Show `running: cargo check…` with elapsed time — tig's precedent (`loading 5s` appended to the title when a view takes >3 s) is the exact pattern to copy |

### Differentiators

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| KPI strip that collapses to one line at narrow widths | Nothing in the reference set does responsive KPI cards; wtfutil requires a wide terminal, gh-dash has no KPI concept | MEDIUM | Wide: bordered/space-separated cards. Narrow: `progress 12/31 · loc 8.4k · err 2`. Single source of truth for the numbers, two renderers |
| Deterministic "next action" recommendation | bmad-dash ships this as a "next steps recommendation ladder" (in-progress → review → ready-for-dev → backlog → retrospective) and it is the single most-loved feature of that class of tool | MEDIUM | Computable purely from artifacts: first incomplete wave → first incomplete plan → whether a VERIFICATION exists and its status → outstanding UAT. No AI required; this is the deterministic recap's best differentiator |
| Error KPI that separates *auto* from *on-demand* | PROJECT.md already decided this; no reference tool makes the distinction visible to the user | LOW–MEDIUM | Show the auto-refreshed counts unadorned and the on-demand ones with a "stale/never run" affordance + last-run time. Being explicit about staleness is the entire reason the design is acceptable |
| Non-blocking on-demand KPI execution | wtfutil runs each module on its own timer goroutine and cannot change intervals at runtime (documented limitation); gh-dash polls on a timer | LOW | Run the configured build/test command in a `tea.Cmd` goroutine, stream the result back as a message, allow cancellation, and enforce a timeout. UI never blocks |
| Attention queue ("what needs me") | bmad-loop's Deferred Work pane with outstanding counts, plus `R` to resolve escalations; k9s' "Error Zoom" | MEDIUM | One screen section listing: human checkpoints, `human_needed` verifications, blocked UAT items, unresolved blockers from STATE.md. This is the "what's next?" answer in its most actionable form |
| Section presets | spectatui ships four dashboard presets (Overview / Coding / Audit / Custom) with an in-app layout editor | LOW | Skip the editor; do offer 2–3 fixed views if the model grows. Out of v1 scope unless cheap |

### Anti-Features

| Anti-Feature | Why Requested | Why Problematic | Alternative |
|--------------|---------------|-----------------|-------------|
| Timer-based polling refresh (wtfutil/gh-dash model) | Simple and familiar | Directly contradicts PROJECT.md's zero-polling promise; wtfutil's own docs admit intervals can't be changed at runtime, and per-module timers mean the UI wakes up to do nothing | fsnotify on `.planning/` and `.git`, with a manual refresh binding as the escape hatch |
| Chromeless, border-heavy card grid | Looks like a dashboard | The named anti-pattern "border everywhere disease" — in a 50-col pane, three nested borders cost 6+ rows/cols of pure chrome | Spacing + colour + thin dividers; reserve borders for the single outer frame (if any) |
| Raw ANSI colour literals | Fast to write | Doesn't degrade on light terminals, no named palette, unmaintainable. Guidance recommends adaptive/semantic colour structs (`AdaptiveColor{Light, Dark}`) | One palette struct with semantic names (`palette.Error`, `palette.Dim`) |
| Sparkline/graph charts from `git log --numstat` per commit | Impressive-looking | Requires a full history walk per refresh, violating the idle-CPU promise; the LOC KPI already needs one bounded pass and should not be joined by more | LOC via a single bounded, cached pass (or `cloc`-style tooling on demand). Defer all charting |
| Auto-running build/test KPIs | "Always current" | Explicitly rejected in PROJECT.md key decisions; a `cargo check` on a timer is exactly the idle-cost failure the project exists to avoid | On-demand key press with visible running state and last-run timestamp |

---

## (d) Planning / Project-File Dashboards (the GSD recap)

### State of the art in the wild

There is **no existing terminal tool that parses GSD artifacts** — this view is genuinely novel, and defensibly so because the formats are local to this workflow. The closest analogues validate the design:

| Tool | Relevant behaviour | What it proves |
|------|--------------------|----------------|
| **spectatui** (GitHub Spec-Kit TUI) | Lifecycle stages `cons → spec → clar → plan → task → anly → impl`; artifacts strictly read-only ("Nx Console model: all state-mutating actions are delegated to the `specify` CLI"); **lifecycle stage is never stored — recomputed on each refresh by inspecting feature artifacts** | Direct validation of deterministic, no-AI, recompute-on-read parsing — and of the read-only stance. Cite this when defending "no write-back in v1" |
| **kiro-radar** | Auto-detects spec sets, parses `requirements.md`/`design.md`/`tasks.md`, derives progress from Markdown checklists, shows overall + per-spec progress, `j`/`k` navigation | Markdown checklists are a legitimate progress source; per-item and aggregate progress both shown |
| **bmad-loop** TUI | "The TUI is an observer/launcher, never the engine"; Deferred Work pane with outstanding counts; escalation resolution; comment-preserving policy editor | An observer TUI is a recognised, coherent product category. An "outstanding items" pane is the killer view |
| **bmad-dash** | "Next steps" recommendation ladder: in-progress → review → ready-for-dev → backlog → retrospective | Deterministic next-step derivation from artifacts is the highest-value dashboard feature in this class |

### GSD artifact → feature mapping (read from `.claude/gsd-core/templates/`)

| Artifact | Fields that matter | Feature it enables |
|----------|--------------------|--------------------|
| `ROADMAP.md` | `## Phases` checkbox list (`- [ ] **Phase N: Name** - desc`); `## Phase Details` per phase with `**Goal**`, `**Depends on**`, `**Requirements**`, `**Success Criteria**`, `**Plans**` (`- [ ] NN-NN: desc`); `## Progress` table (`Plans Complete / Status / Completed`); milestone-grouped `<details>` blocks after v1.0 ships; decimal INSERTED phases (2.1); status vocabulary `Not started / In progress / Complete / Deferred` | Phase list, phase detail, per-phase plan counts, milestone grouping, status badges |
| `STATE.md` frontmatter | `gsd_state_version`, `status`, `progress.{total_phases, completed_phases, total_plans, completed_plans, percent}` | The authoritative progress KPI (fast path — one small parse) |
| `STATE.md` body | Current Position (Phase X of Y / Plan A of B / Status / Last activity / ASCII progress bar); Performance Metrics (velocity, per-phase table, trend); Accumulated Context (Decisions, Pending Todos, Blockers/Concerns); Deferred Items table; Session Continuity (last session, stopped at, resume file) | Header status line, the **attention queue**, session-continuity footer |
| `phases/NN-slug/NN-MM-PLAN.md` frontmatter | `phase`, `plan`, `type`, `wave`, `depends_on`, `files_modified`, `files_deleted`, `coupling_justified`, `autonomous` (**`false` ⇒ contains human checkpoints**), `requirements`, `user_setup`, `must_haves.{truths,artifacts,key_links}` | **Wave grouping** (waves are a per-phase construct derived from `wave: N`), the plan detail view, the human-checkpoint KPI, `depends_on` → the dependency DAG |
| `phases/NN-slug/NN-VERIFICATION.md` frontmatter | `status: passed \| gaps_found \| human_needed`; `score: N/M must-haves verified`; `behavior_unverified`; `coincidental_reliance_items` | **Verification-failure KPI** == count of `status != passed`, weighted by `human_needed` |
| `phases/NN-slug/NN-UAT.md` frontmatter | `status: testing \| partial \| complete \| diagnosed`; per-test `result: pending \| pass \| issue \| skipped \| blocked`; `severity`; `reported` | **Human-checkpoint KPI** and the attention queue |
| Plan completion | Presence of a sibling `NN-MM-SUMMARY.md` (the same signal `execute-phase` uses: `has_summary`) | Per-plan completion, and the wave's "runnable now" derivation |

### Table Stakes

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Waves → phases → plans drill-down | The core requested view | HIGH | Highest-complexity item in the whole project. Plan the parser and the drill-down as separate phases |
| Progress KPI (phases/plans complete, %) | The question the dashboard exists to answer | LOW–MEDIUM | `STATE.md` frontmatter is the fast path. Reconcile against the ROADMAP `## Progress` table and plan checkboxes; **define one precedence rule and document it** — silent disagreement between sources is the top parser hazard |
| Verification / error counts | Already a validated requirement | MEDIUM | `*-VERIFICATION.md` `status != passed`, plus `human_needed`, plus UAT `issue`/`blocked` items. Auto-refreshed (file-watch driven) |
| Human checkpoint surfacing | `autonomous: false` in PLAN frontmatter is a precise machine-readable signal — a genuinely better signal than anything the reference tools have | LOW–MEDIUM | Derived, not stored. Also pick up `user_setup:` entries |
| Live refresh of the recap while agents write artifacts | `.planning/` churns continuously during GSD execution | MEDIUM | fsnotify on `.planning/` **recursively** (fsnotify is non-recursive — every directory must be added explicitly, and new phase directories must be added as they appear). Debounce ~100 ms and coalesce; a burst of writes during phase execution is normal |
| Read-only, always | PROJECT.md decision; spectatui's Nx Console model is the precedent | LOW | Enforce structurally: the parser returns a model, nothing in the render path holds a file handle for writing |
| Graceful handling of malformed/partial artifacts | Agents write files incrementally; a half-written PLAN.md will be read eventually | MEDIUM | fsnotify does not expose `IN_CLOSE_WRITE`, so a `Write` can be observed mid-write. Parse defensively, keep the last good model, show a dim "parse warning" instead of blanking the view |

### Differentiators

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| Deterministic "where am I / what's next" from artifacts | Nothing else does this for GSD; bmad-dash proves the pattern's appeal | MEDIUM | Composable from primitives already needed: first phase with incomplete plans → its first runnable wave (all `depends_on` complete) → first plan without a SUMMARY → whether its VERIFICATION exists and passed → outstanding UAT |
| Wave view derived from frontmatter, matching `execute-phase`'s own rules | Wave semantics are the user's mental model during execution; showing a plan "in wave 2, blocked on 01-01" is high-signal | MEDIUM | Group plans by `wave`; skip plans with a SUMMARY; compute runnable = all `depends_on` satisfied. Note `blocked_by` (transitive halt) exists in the execute workflow and should be surfaced rather than hidden |
| The attention queue (checkpoints + `human_needed` + blocked UAT + STATE blockers) | One screen answers "is anything waiting on me?" — the highest-frequency question in an agent-driven workflow | MEDIUM | Merges four artifact sources into one ranked list. bmad-loop's Deferred Work pane is the closest analogue |
| Status precedence documented and visible | Multiple sources of truth (STATE frontmatter, ROADMAP table, checkboxes) *will* disagree | LOW–MEDIUM | Pick one authoritative source per KPI, and when a secondary source disagrees, show a dim conflict badge rather than silently picking |
| Direct link from a plan to the commits that implemented it | GSD phases commit with plan IDs in messages; the live git log and the recap are two views of one timeline | MEDIUM | Genuinely novel. Requires a commit-message convention match (e.g. `phase 01-02`). High value in a herdr pane where both views are visible at once — but it is a **v1.x** feature, not v1 |

### Anti-Features

| Anti-Feature | Why Requested | Why Problematic | Alternative |
|--------------|---------------|-----------------|-------------|
| Rendering artifact bodies with glamour in the recap | glamour is in the stack and the markdown is right there | Turns a glanceable dashboard into a document reader; loses the structured hierarchy that makes the view valuable. PROJECT.md defers the markdown viewer to v2 | Structured rendering of parsed fields. Reserve glamour for the v2 viewer |
| Write-back (ticking checkboxes, marking plans) | The artifacts *are* checkboxes; it looks like a small step | PROJECT.md defers it; it also converts a read-only observer into a mutator with conflict handling, and would fight the agent that is concurrently editing the same files. spectatui's read-only Nx Console model is the defensible precedent | Delegate mutations to the GSD CLI. State the read-only contract in the help overlay |
| AI-generated recap | Already rejected | Instant/offline/free/always-current beats a network round trip; and the deterministic version is *more* trustworthy for KPIs | Deterministic parsing; the "next action" recommendation shows the deterministic path is enough |
| Re-parsing all artifacts on every filesystem event | Simplest correct thing | A phase execution produces bursts of writes; re-parsing the whole tree on each is the main idle-cost risk in the recap | Debounce + coalesce events (~100 ms), and re-parse only the affected subtree; keep the parsed model in memory |
| Per-artifact editable settings / in-TUI config editor | bmad-loop has one; wtfutil's whole config is YAML | Config editing is a large surface for a single-maintainer tool, and PROJECT.md specifies a per-project configurable command — a file, not an editor | Config in a file; read at start; document keys in the help overlay |
| Modelling GSD state beyond the artifacts | "Nicer types, richer view" | Any state not derivable from disk breaks the "always current" guarantee the moment an agent writes in a new format | Everything rendered must be derivable from artifacts on disk. This is the architectural invariant of the recap |

---

## Cross-Cutting Concerns (apply to both views)

| Concern | Decision | Complexity |
|---------|----------|------------|
| Refresh engine | One event-driven core: fsnotify on `.git` internals (`HEAD`, `logs/HEAD`, `refs/**`) and on `.planning/` (recursive, explicit `Add` per directory), debounced and coalesced, sha/version-compared before redraw | MEDIUM |
| Manual refresh | A single binding, both views; also the recovery path when a watcher drops | LOW |
| Shared navigation package | `j`/`k`, `Ctrl+d`/`Ctrl+u`, `g`/`G`, `Enter`, `Esc`, `q`, `/`, `?` behave identically in both views | LOW |
| Clipboard | OSC 52 first, platform fallback, visible confirmation; assume it may silently fail | LOW–MEDIUM |
| Staleness honesty | Any value that can go stale (relative dates, on-demand KPIs, parse warnings) carries a visible marker or is recomputed on interaction | LOW |
| Colour | One semantic palette struct with `AdaptiveColor`; no raw ANSI literals in view code | LOW |
| Help overlay | `?` in both views; lists bindings, states the read-only contract, and explains the zero-polling refresh | LOW |

---

## Feature Dependencies

```
[Event-driven refresh core (fsnotify)] ──requires──> [watch .git internals + .planning/ recursively]
        │
        ├──enables──> [Live git log always-current]
        │                    │
        │                    ├──requires──> [Bounded/incremental history window]
        │                    │                    │
        │                    │                    ├──enables──> [Scrollback beyond initial window]  ◄── table stake #2
        │                    │                    └──conflicts─> [In-memory whole-history search]
        │                    │                                        │
        │                    │                                        └──reframed as──> [Server-side --grep/--author/-- filter]
        │                    │
        │                    ├──enables──> ["N new commits" freeze + jump counter]
        │                    │                    └──requires──> [HEAD-sha comparison + scroll-anchor detection]
        │                    │
        │                    ├──requires──> [PINNED gutter (graph + selection)]  ◄── design decision
        │                    │                    │
        │                    │                    └──enables──> [Horizontal scroll of line body]  ◄── table stake #1
        │                    │                                            │
        │                    │                                            └──requires──> [ANSI-aware width + slice (x/ansi)]
        │                    │
        │                    └──requires──> [Relative-date recompute policy]
        │
        └──enables──> [Live recap]

[Recap parser] ──requires──> [STATE.md frontmatter] ──> [Progress KPI]
        │            ──requires──> [ROADMAP phases + Phase Details + Progress table] ──> [Phase list/detail]
        │            ──requires──> [PLAN frontmatter wave/depends_on/autonomous] ──> [Wave grouping] ──> [Plan detail]
        │                                                                          └──> [Human-checkpoint KPI]
        │            ──requires──> [VERIFICATION status] ──> [Error KPI (auto)]
        │            ──requires──> [UAT per-test result] ──> [Attention queue]
        │
        ├──requires──> [Parser robustness for partial/malformed artifacts] ──requires──> [Keep-last-good-model]
        └──enables──> [Deterministic "next action"] ──requires──> [Wave grouping + runnable derivation + SUMMARY presence]

[On-demand build/test KPI] ──requires──> [Per-project config command]
        └──requires──> [Non-blocking tea.Cmd execution + timeout + cancel]

[Copy commit hash] ──requires──> [OSC 52 + platform fallback]

[Responsive layout] ──requires──> [WindowSizeMsg handler + explicit truncation]
        └──enables──> [Column-priority degradation]
        └──enables──> [KPI strip collapse at narrow widths]

[Commit↔plan linking (v1.x)] ──requires──> [Recap parser] AND [git log access]
```

### Dependency Notes

- **Scrollback requires a bounded window strategy.** This is the first thing to design in the log view, because every other log feature sits on top of it — selection, search scope, and the new-commit freeze all behave differently under a windowed model. Decide the window policy (default `--since`/`-n`, explicit load-more, cached window) before building any of them.
- **Horizontal scroll requires the pinned-gutter decision first.** Pinning the graph/selection column is what makes panning tractable; retrofitting it later means rewriting the line renderer. `bubbles/viewport` ≥ v0.21.0 provides `xOffset`/`MoveLeft`/`MoveRight`/`SetHorizontalStep`/`ResetIndent` and tracks `longestLineWidth`, so the mechanism is cheap — the design decision is the expensive part.
- **Windowed history conflicts with in-memory search.** Resolve by making filters server-side (`--grep`, `--author`, `-- <path>`). Do not build client-side search over a window.
- **Event-driven refresh *enables* the "N new commits" feature and *obligates* its inverse.** Because refresh is automatic and frequent, the view *will* receive events while the user reads history. Freezing the viewport is not a nicety — it is required for the live model to be usable.
- **Every recap KPI depends on the parser, and the parser depends on robustness.** Partial writes are guaranteed (agents write files incrementally, and fsnotify does not surface `IN_CLOSE_WRITE`). Build keep-last-good-model and a visible parse-warning state in the same phase as the parser, not as a hardening pass later.
- **Attention queue depends on four artifact types** (PLAN `autonomous`, VERIFICATION status, UAT results, STATE blockers). Ship it after all four parsers exist; it is the natural capstone of the recap.
- **On-demand build/test KPI is independent** of the parser and the log — it can be scheduled in its own phase without blocking anything. It depends only on config + a non-blocking execution path.
- **commit↔plan linking is the only feature that depends on both views.** Defer to v1.x; it needs both parsers stable.
- **Copy-hash is independent** — it can land with the first log phase (it needs the viewport, not the parser).

---

## MVP Definition

### Launch With (v1)

- [ ] Live git log with event-driven refresh (fsnotify on `.git` internals, sha-compared redraw) — the core value
- [ ] Vertical scroll with cursor-following selection + page jumps + `g`/`G` — table stakes
- [ ] **Scrollback beyond the initial window** (user-identified table stake #2) — the "far better browsing" bar
- [ ] **Horizontal scroll with a pinned graph/selection gutter** (user-identified table stake #1) — the "far better browsing" bar
- [ ] Explicit truncation + off-screen indicators (edge markers + position counter)
- [ ] Keyboard commit selection with highlight
- [ ] `/` filter routed server-side (`--grep`, `--author`)
- [ ] Copy hash via OSC 52 with confirmation
- [ ] "N new commits" freeze + jump indicator
- [ ] Narrow-pane layout: responsive tiers, column-drop degradation, minimum-size floor
- [ ] Recap parser: ROADMAP + STATE + PLAN frontmatter (wave/depends_on/autonomous) + VERIFICATION + UAT
- [ ] Waves → phases → plans drill-down with expansion state
- [ ] KPI dashboard: progress (STATE-authoritative, with a documented precedence rule), LOC, verification failures, human checkpoints
- [ ] Auto-refresh of the recap on `.planning/` changes (recursive watch, debounced)
- [ ] On-demand build/test error KPI via a configured command, non-blocking, with last-run visibility
- [ ] Scriptable subcommands (`efx-next log`, `efx-next recap`)
- [ ] `?` help overlay in both views; manual refresh binding

### Add After Validation (v1.x)

- [ ] Attention queue (merged checkpoints + `human_needed` + blocked UAT + STATE blockers) — add once all four parsers are proven
- [ ] Deterministic "next action" recommendation — the differentiator that makes the recap more than a viewer
- [ ] Milestone grouping in the roadmap view (collapsed `<details>` for shipped milestones) — only matters once a milestone ships
- [ ] Commit↔plan linking (plan → implementing commits) — the only cross-view feature; needs both parsers stable
- [ ] Section presets (overview / execution / audit) — only if the model outgrows one screen

### Future Consideration (v2+)

- [ ] Commit detail + per-commit diff — deferred in PROJECT.md; must be a full-screen takeover, not a split, to remain usable in narrow panes
- [ ] Working-tree diff viewer — deferred in PROJECT.md
- [ ] Code/markdown viewer (glamour) — deferred in PROJECT.md; glamour is already in the stack
- [ ] Path-scoped history (`git log -- <path>`, optionally `--follow` as a one-shot) — depends on the server-side filter plumbing
- [ ] Write-back to `.planning/` — deferred; would break the read-only contract and fight concurrently-running agents
- [ ] Optional AI recap augmentation — rejected for v1; only viable as an explicit, opt-in extra on top of the deterministic one

---

## Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| Event-driven refresh core (fsnotify on `.git`) | HIGH | MEDIUM | P1 |
| Bounded/incremental history window | HIGH | MEDIUM | P1 — gates all log features |
| Vertical scroll + selection + page jumps + `g`/`G` | HIGH | LOW | P1 |
| Scrollback beyond initial window | HIGH | MEDIUM | P1 — stated table stake |
| Pinned gutter + horizontal scroll | HIGH | MEDIUM | P1 — stated table stake |
| Explicit truncation + overflow indicators + counter | HIGH | LOW | P1 |
| Keyboard selection highlight | HIGH | LOW | P1 |
| Responsive narrow-pane tiers + column-drop | HIGH | MEDIUM | P1 |
| Minimum-size floor message | MEDIUM | LOW | P1 (cheap, protects first impression) |
| `/` filter (server-side) | HIGH | MEDIUM | P1 |
| Copy hash (OSC 52) | MEDIUM | LOW–MEDIUM | P1 |
| "N new commits" freeze + jump | HIGH | MEDIUM | P1 |
| Manual refresh binding | MEDIUM | LOW | P1 |
| Recap parser + drill-down (waves → phases → plans) | HIGH | HIGH | P1 — the project's second half |
| Progress KPI + precedence rule | HIGH | LOW–MEDIUM | P1 |
| Verification-failure + human-checkpoint KPIs | HIGH | MEDIUM | P1 |
| Recap live refresh (recursive `.planning/` watch) | HIGH | MEDIUM | P1 |
| Parser robustness / keep-last-good | HIGH | MEDIUM | P1 |
| On-demand build/test KPI | MEDIUM | MEDIUM | P1 (explicit v1 requirement) |
| Scriptable subcommands | MEDIUM | LOW | P1 |
| `?` help overlay | MEDIUM | LOW | P1 |
| Attention queue | HIGH | MEDIUM | P2 |
| Deterministic "next action" | HIGH | MEDIUM | P2 — the recap's best differentiator |
| Milestone grouping | MEDIUM | LOW | P2 |
| Commit↔plan linking | MEDIUM | MEDIUM | P2 |
| Section presets | LOW | LOW | P3 |
| Sparklines / charts | LOW | HIGH | P3 — defer indefinitely |
| Path-scoped history | MEDIUM | MEDIUM | P3 |
| Commit detail / diffs | HIGH | HIGH | P3 — v2 per PROJECT.md |

**Priority key:**
- P1: Must have for launch
- P2: Should have, add when possible
- P3: Nice to have, future consideration

---

## Competitor Feature Analysis

| Feature | tig | lazygit | gh-dash / wtfutil | k9s | Our approach |
|---------|-----|---------|-------------------|-----|--------------|
| Live refresh | Manual `R` only; "loading Ns" in the title for slow views | Manual `R`; reloads on action/focus | Timer polling (gh-dash 30 min default; wtfutil per-module goroutines, not runtime-changeable) | Polls the API on a refresh interval | **fsnotify on `.git` internals, sha-compared, zero polling** |
| Horizontal scroll of the commit list | Yes — `Left`/`Right` one column, `|` to column 0 | Generic list-panel `H`/`L`; commits rendered to a fixed column budget, long subjects handled by truncation fixes | N/A | N/A (log viewer has `w` wrap, full-screen toggle) | **Yes — pinned gutter + panning body, with edge markers and an offset counter** |
| Historical scrollback | Full rev-list, `--since`/`-n` as escape hatches; 1.3 GB on the Linux repo | Full load; 2.6 GB and freezes on the Linux repo | N/A | N/A | **Bounded window + explicit load-more, cached** |
| Search | `/` and `?` regex with `n`/`N` | `/` in-panel search; global `Ctrl+S` filter-by-path | gh-dash `/` search; k9s `/` regex/label filter | `/` regex + label filters | **`/` filter routed to `git log --grep`/`--author` so it spans all history without loading it** |
| Copy hash | No dedicated binding | `<c-o>` copy SHA; `y` attribute menu; configurable short-hash truncation | gh-dash `copyurl`/`copyNumber` | `y` YAML, `Ctrl+s` save | **OSC 52 (no mouse needed), visible confirmation, platform fallback** |
| Jump to top/bottom | Home/End-style + `R` reload | `<` / `>` | gh-dash `firstLine`/`lastLine` | `g`/`G` in log viewer | **`g`/`G`, plus a HEAD indicator and return-to-HEAD binding** |
| Drill-down navigation | Enter splits into a diff (two-pane) | Panel-to-panel focus with tabs; `<enter>` shows files | gh-dash sidebar tabs; k9s `Enter` into, `Esc` back, stack of views | **The k9s model: `Enter` in / `Esc` back / stack of views, single column, no splits** |
| Nested hierarchy display | N/A | N/A | wtfutil fixed character grid; gh-dash section list | k9s XRay ownership tree; Pulses as the overview | **Responsive tree (`▸`/`▾`) with column-drop degradation; no fixed grid** |
| KPI / progress display | N/A | N/A | gh-dash CI-status column; wtfutil text modules; dark-factory `■ ○ ⏳` + summary bar; GSD `STATE.md` `[░░░░░░░░░░] 0%` | k9s Pulse counters | **Block progress bars mirroring GSD's own `STATE.md` idiom + a single-line KPI strip at narrow widths** |
| Planning-artifact dashboard | N/A | N/A | spectatui (Spec-Kit: recomputed lifecycle stages, read-only), kiro-radar (checklist progress), bmad-loop ("observer, never the engine"), bmad-dash (next-step ladder) | N/A | **Deterministic GSD recap: waves → phases → plans, recomputed from disk, read-only, plus a next-action recommendation** |
| On-demand heavy KPI | N/A | N/A | All timers | Polling | **Explicit key press, non-blocking `tea.Cmd`, visible running state + last-run time** |

---

## Sources

- **tig** — `tigmanual(7)` across Ubuntu/Debian/Fedora/openSUSE/FreeBSD mirrors (main view, scrolling bindings `Left`/`Right`/`|`/`Insert`/`Delete`/`ScrollBack`/`ScrollFwd`, `/` `?` `n` `N` search, `R` reload, `z` stop background loading, "loading Ns" title, `main-view-commit-title-graph`). HIGH.
- **lazygit** — official `docs/keybindings/Keybindings_en.md` (tag v0.40.2): list-panel navigation `,` `.` `<` `>` `/` `H` `L` `[` `]`; commits panel `<c-o>` copy SHA, `y` attribute copy, `v` range select; global `R` refresh, `Ctrl+S` filter-by-path. Plus PRs #3505 (hash length config), #3533 (very long subjects), #3402 (clipboard hash truncation), #3197 (`git.log.showGraph`), #3309 (`StatusPanelView`), and `gui.scrollOffBehavior`. HIGH.
- **gitui** — repo/docs (feature list incl. browse/search commit log, responsive/scalable layout, keyboard-only, RON key config) and the Linux-repo benchmark comparison (gitui 24 s/0.17 GB, lazygit 57 s/2.6 GB, tig 4 m 20 s/1.3 GB). MEDIUM–HIGH.
- **gh-dash** — README, gh-dash.dev configuration docs (sections, `prSections`/`issuesSections`, column `hidden`/`width`/`grow`, `defaults.preview` position/width, `refetchIntervalMinutes` default 30, `refresh`/`refreshAll`, universal command list, keybinding types). HIGH.
- **wtfutil** — wtfutil.com configuration/advanced + modules/github (character-unit `grid.columns`/`rows`, module `position`, per-module `refreshInterval`, `Ctrl+R`, focusable modules, tview-based) and discussion #1446 (refresh interval not runtime-changeable). HIGH.
- **k9s** — k9scli.io plus several cheat sheets (`:` resource jump, `/` regex/label filter, `Enter` drill / `Esc` back stack-of-views, `?` help, Pulses overview, XRay ownership tree, `crumbsless`/`headless` config). MEDIUM–HIGH.
- **viddy** — README and package docs (diff highlighting, time-machine ring buffer, pager, vim keymaps, `disable_mouse` config option, TOML keymap/colour sections). MEDIUM.
- **Narrow-pane / responsive TUI layout** — four converging guides: lyra-tui-designer `layout-and-responsive-composition.md` (LG/MD/SM/XS tiers, recompute-don't-patch, re-clamp scroll offsets, debounce resize), ratatui-family tiers (Wide ≥80 / Medium 60–79 / Narrow 45–59 / Compact <45 / hard floor), sam-mission-control issue #29 (stack below 80, "resize terminal" floor), kasmold-tui-design (layout in `WindowSizeMsg` handler, not `View`), plus pi-tui-design (`visibleWidth()`/`truncateToWidth()`, cached-width rendering) and the border-everywhere / status-bar-overload / raw-ANSI anti-pattern list. MEDIUM.
- **Charm stack mechanics** — bubbles v0.21.0 release notes and `viewport/viewport.go`: `xOffset`, `defaultHorizontalStep = 6`, `longestLineWidth`, `MoveLeft`/`MoveRight` (clamped to `longestLineWidth - Width`), `SetHorizontalStep`, `ResetIndent`, `ansi.TruncateLeft`/`ansi.Truncate` from `github.com/charmbracelet/x/ansi`; lipgloss `Width`/`MaxWidth` clamp semantics and the `WindowSizeMsg`-first rule; OSC 52 support in Bubble Tea (`SetClipboard`/`ReadClipboard`/`ClipboardMsg`, commit 6062461 / PR #1086) with the documented caveat that not all terminals support it (GNOME/VTE notably does not) and that device-control sequences should not be emitted through `View()`. HIGH.
- **fsnotify** — issue #372 ("Robustly watching a single file is HIGHLY nontrivial": consume events in a separate goroutine, watch `Write`+`Rename`+`Create`, no `IN_CLOSE_WRITE` exposure, watches dropped on rename, inode-based watches, coalescing) and the `beads` daemon watcher (watch parent dir + `.git/refs/heads` + `.git/HEAD`, prefix filtering, 500 ms debouncer, polling fallback), plus inotify limits (`max_user_watches` 8192, `max_queued_events` 16384, silently dropped events, `NewBufferedWatcher()` in v1.7.0). HIGH.
- **git log behaviour** — generation-number/commit-graph work for `--graph` topo-order performance; `--follow`/rename-detection limits (`inexact rename detection was skipped due to too many files`, `diff.renameLimit`); Magit's default 256-commit log limit as prior art for bounded windows. MEDIUM.
- **Planning-dashboard prior art** — spectatui (DeepWiki overview + Spec 001: recomputed lifecycle stages, read-only Nx Console model, four dashboard presets), kiro-radar (parses `requirements.md`/`design.md`/`tasks.md`, checklist-derived progress, j/k nav), bmad-loop README + TUI guide ("observer/launcher, never the engine", Deferred Work pane, settings editor), bmad-dash (next-steps ladder, epic boards). MEDIUM.
- **GSD artifact formats** — read directly from this repo: `.claude/gsd-core/templates/{roadmap,state,phase-prompt,verification-report,UAT,VALIDATION}.md` and `workflows/execute-phase.md` (wave grouping, `has_summary`, `blocked_by`). HIGH.

---

*Feature research for: efx-next — live git log TUI + deterministic GSD recap dashboard*
*Researched: 2026-09-12*
