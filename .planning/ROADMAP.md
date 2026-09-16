# Roadmap: efx-next

## Overview

efx-next is an event-driven state mirror: both views render a filesystem that git and Claude Code rewrite continuously, so correctness lives in the watcher and refresh pipeline, not in the rendering code. This roadmap is sequenced risk-first and headless-first — the two dangerous unknowns (kqueue watcher semantics on `.git`, and reading `.planning/` while an agent is mid-write) are retired before any UI would make them hard to debug. Phase 1 builds the git seam, the bounded-window data model and the event-driven watcher, exposed as a scriptable `efx-next log`. Phase 2 assembles the live log view over that proven pipeline. Phase 3 builds the deterministic GSD parser headlessly (`efx-next recap --json`), and Phase 4 turns it into the live recap dashboard with artifact-derived KPIs. Phase 5 adds the measured KPIs (lines of code, git state, the on-demand build/test command) and closes the soak and leak guarantees.

**How this structure was derived:**

- Granularity is `coarse`; compression was applied wherever a boundary would deliver nothing observable on its own. Subcommands are not a phase — `efx-next log` falls out of Phase 1 and `efx-next recap` out of Phase 3, both riding the same `tui -> domain -> adapters` seam (CLI-02 is mapped to Phase 1, where the subcommand mechanism lands).
- Hardening is distributed to the phase that owns the behavior rather than pooled in a trailing polish phase: read-only git in Phase 1, sanitization at parse boundaries in Phase 1 and 3, terminal restoration in Phase 2. Only the end-to-end soak (ROBUST-02) stays in Phase 5, next to the only other long-lived subprocess (the on-demand command).
- The parser and its UI stay separate phases: the parser is the highest-complexity item in the project and is fully testable headless against fixture markdown, so its rules get locked against real artifacts rather than UI behavior.

**Cross-phase guardrails (research-verified):**

- Zero timer polling, ever — a 1 s "safety net" tick would break the core value and mask watcher bugs. Watcher health is made visible and the manual refresh key is the escape hatch.
- Watch directories, never files: kqueue drops a file watch on rename with no error, and git renames on every commit.
- Horizontal panning is `bubbles/viewport` (`SetHorizontalStep`) with an ANSI-aware cut — do not write a custom scroller. Commit selection is a gutter marker, never a lipgloss background over git's own SGR output.
- The recap structured-renders artifact data; glamour is reserved for the v2 viewer.
- Strictly read-only: no writes to the repository or `.planning/`, and every git invocation sets `GIT_OPTIONAL_LOCKS=0`.

**Research flags carried into plan-phase:**

- Phase 1: run the ~30 s `watch --verbose` observation spike, then settle the FSEvents fallback question (contained inside `internal/watch`); observe the real `.git/HEAD.lock` create + HEAD rename event sequence.
- Phase 3: sample 3–5 real `.planning/` trees before locking parse rules for `VERIFICATION` status/`score` shapes and UAT result vocabularies.
- Phase 5: decide where the per-project build/test command config lives — `.planning/config.json` is off-limits (read-only invariant), so use a separate read-only project file; document the command value as trusted, user-owned code execution.

## Phases

**Phase Numbering:**

- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

Decimal phases appear between their surrounding integers in numeric order.

- [x] **Phase 1: Headless Foundation** - Git seam, bounded-window data model and event-driven watcher, exposed as a scriptable `efx-next log` (completed 2026-09-13)
- [x] **Phase 2: Live Log View** - Keyboard-driven, narrow-pane commit log that keeps itself current without relaunching (completed 2026-09-14)
- [x] **Phase 3: GSD Parser (Headless)** - Deterministic, tolerant parser for `.planning/` artifacts, exposed as `efx-next recap --json` (completed 2026-09-14)
- [x] **Phase 4: Recap Dashboard & Derived KPIs** - Waves → phases → plans drill-down, live `.planning/` refresh, progress and error KPIs from artifacts (completed 2026-09-15)
- [x] **Phase 5: Measured KPIs & Hardening** - Lines of code, git state, on-demand build/test command with provenance, plus soak/leak guarantees (completed 2026-09-16)

## Phase Details

### Phase 1: Headless Foundation

**Goal**: The tool can watch a real repository and expose accurate, bounded commit data headlessly — refreshing on filesystem events with zero polling and never mutating the repository.
**Mode:** mvp
**Depends on**: Nothing (first phase)
**Requirements**: CLI-02, CLI-03, LOG-01, LOG-02, ROBUST-03, ROBUST-04
**Success Criteria** (what must be TRUE):

  1. Running `efx-next log` (and `efx-next log --json`) in any git repository prints a bounded first window of the commit graph as plain text or JSON, usable outside a TTY, and never loads the full history.
  2. Committing, checking out, or branching triggers exactly one refresh within ~1 s of the change; saving a file in the working tree triggers none; idle CPU stays at ~0 because nothing polls on a timer.
  3. Two commits in a row are both observed without restarting the process, and `git gc`, packed refs, and detached or unborn HEAD never silently kill the watcher.
  4. The deliverable is a single self-contained binary that runs with no runtime dependency beyond the system `git`.
  5. Hostile commit messages or branch names cannot inject terminal escapes, and after any run the repository shows no lock files, no writes, and no `.planning/` modification.

**Plans**: 5/5 plans executed (3 executed; 2 gap-closure after `01-VERIFICATION.md`)
Plans:

**Wave 1**

- [x] 01-01-PLAN.md — Headless log seam: bounded replay-from-root window, sentinel-token ingestion, sanitized model, lg1 text and JSON presenters (tracer)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 01-02-PLAN.md — Live refresh, zero polling: bounded directory watch set, debounce plus gc-invariant fingerprint gate, `--follow` and watcher-death contract

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 01-03-PLAN.md — Adversarial proof: hostile-content matrix, frozen CLI/exit-code contract, read-only invariant and static single-binary promise

**Gap closure** (from `01-VERIFICATION.md` — truth #5 / LOG-02; `gaps[].missing` items 1, 2 and 4)

- [x] 01-04-PLAN.md — Watch coverage for nested ref namespaces: registration-time traversal, `Create`-time extension, nested-ref regression tests, `watch.Diagnostics()` surfaced on stderr (wave 1, tracer)

**Gap closure continuation** *(blocked on 01-04)*

- [x] 01-05-PLAN.md — Linked-worktree common-dir coverage: two-root watch set (`--git-common-dir`), canonicalised roots, containment guard pinned, proven end-to-end (wave 2, tracer)

### Phase 2: Live Log View

**Goal**: A user in a narrow pane can read, navigate, and search the repository's live commit history without ever relaunching the tool.
**Mode:** mvp
**Depends on**: Phase 1
**Requirements**: CLI-01, LOG-03, LOG-04, LOG-05, LOG-06, LOG-07, LOG-08, LOG-09, LOG-10, LOG-11, ROBUST-01
**Success Criteria** (what must be TRUE):

  1. Running `efx-next` in a git repository opens the Log view by default with the commit graph on screen from the bounded first window; `?` shows help and a manual refresh key works.
  2. The user can move through the whole history — single steps, page/half-page jumps, `g`/`G`, return-to-HEAD — and can page back beyond the initial window to the oldest commit.
  3. Long commit lines are fully readable in a narrow pane: horizontal scroll pans only the line body while the commit graph and the selection stay pinned, with explicit edge markers and a horizontal position counter; the layout holds from 80 columns down to a hard 24×4 floor with a guard message below it.
  4. Commits arriving while the user reads older history never move the view — an "N new commits" counter appears and one action jumps to it; relative timestamps stay fresh without any git event.
  5. The user can search or filter the log by message, author, or path with results spanning all history, and can copy the selected commit hash without a mouse (OSC 52) with visible confirmation; quitting or crashing (Ctrl-C, SIGINT, panic) always restores the terminal.

**Plans**: 6/6 plans executed
Plans:

**Wave 1**

- [x] 02-01-PLAN.md — TUI skeleton end to end: offline Charm v2 dependency set (lipgloss pinned v2.0.5), AltScreen Log view from the bounded first window, two-valued exit contract with terminal restore, `?` help and manual refresh, golden-frame harness and the below-floor guard (tracer)
- [x] 02-02-PLAN.md — Search seam and graph-alphabet repair: argv-only `git.SearchSpec` with `--fixed-strings`, the follower's additive query/limit/force-refresh surface, and the widened pure-drawing graph alphabet

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 02-03-PLAN.md — Cursor, paging and the loaded region: viewport-backed body sized from the terminal, commit-indexed cursor with page/half-page jumps, viewport-derived load sizing, root detection and one-load-in-flight

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 02-04-PLAN.md — Pinned gutter and horizontal pan: gutters padded so the pan reaches the line tail, graph and selection pinned while the body pans, `[<]N/M[>]` footer, and the full/compact tiers down to the 24×4 floor

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 02-05-PLAN.md — Freeze, arrival counter and fresh labels: offset-derived freeze while reading old history, `+N new` counter with `g` to jump, 60 s label-only ticker, and the degraded / reduced-coverage banners with `r` as the rebuild path

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 02-06-PLAN.md — Filter prompt and copy hash: `/` prompt with the `author:`/`path:` prefix grammar over one git traversal, the live filter lens and zero-match state, and OSC 52 copy of the full hash with in-frame confirmation

**UI hint**: yes

### Phase 3: GSD Parser (Headless)

**Goal**: The tool can deterministically read a project's `.planning/` artifacts into a complete, tolerant data model — no AI, no network — and expose it as `efx-next recap --json`.
**Mode:** mvp
**Depends on**: Phase 1
**Requirements**: RECAP-01, RECAP-04
**Success Criteria** (what must be TRUE):

  1. `efx-next recap --json` prints parsed ROADMAP.md, STATE.md, and phase PLAN/SUMMARY/VERIFICATION/UAT data for a project, computed locally with no AI call and no network access.
  2. Torn, partial, or malformed artifacts never blank the output: the parser keeps the last good parse, reports the problems, and treats every ROADMAP section (including milestone-grouped layouts) as optional.
  3. Decimal phases (`02.1`) order between 2 and 3, both plan filename conventions parse, and both `must_haves` shapes decode without failing the plan.
  4. Running the parser against real artifact trees (this repository and the efx-mux predecessor) yields the full phase/plan inventory for each.

**Plans**: 5/5 plans executed
Plans:

**Wave 1**

- [x] 03-01-PLAN.md — Decision gate on the phase's two one-way doors, then `recap --json` end to end: git-root discovery, the bounded read-only walk, the sanitized model, the guarded torn-read fallback, and both ROADMAP layouts (flat and milestone-grouped) in one JSON object (tracer)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 03-02-PLAN.md — Phase and plan inventory: the `plan-scan` pairing predicates across both filename conventions, superseded/blocked count semantics, per-plan frontmatter decode with both `must_haves` shapes, and canonical decimal phase ordering

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 03-03-PLAN.md — Verification, UAT and vocabulary: the VERIFICATION status/score/truth-table decode, the UAT item decode and filename ranking, the known-vocabulary sets with unknown values preserved raw at low severity, and the per-phase and project flag roll-ups

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 03-04-PLAN.md — Tolerance and hardening: the degradation matrix over every damage class, the 64 KB frontmatter cap and its truncation semantics, the measured YAML alias limit, the walk's refusal of symlinks and root escapes, and the hostile `.planning/` inertness proof

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 03-05-PLAN.md — The sectioned text mirror with the derived position, the CLI-contract and read-only rounds for the new subcommand, the offline dependency-graph check, and the two real-tree inventory runs (this repository and the efx-mux predecessor)

### Phase 4: Recap Dashboard & Derived KPIs

**Goal**: A user can open the recap and see where the project is — waves, phases and plans, live — with progress, verification failures and human checkpoints derived from the artifacts.
**Mode:** mvp
**Depends on**: Phase 3
**Requirements**: RECAP-02, RECAP-03, RECAP-05, KPI-01, KPI-03
**Success Criteria** (what must be TRUE):

  1. The user can drill down waves → phases → plans and back with Enter/Esc, with wave, dependencies and status derived from plan frontmatter (`wave`, `depends_on`, `autonomous`) and artifact existence.
  2. The recap updates within ~1 s of a `.planning/` file changing on disk (e.g. while Claude Code executes a phase), and a torn write shows a subtle stale badge instead of a blank view.
  3. Outside a GSD project (no `.planning/`), the recap shows a clear, intentional empty state.
  4. The dashboard shows project progress (phases/plans) under one documented precedence rule, and divergences between sources surface as diagnostics.
  5. Verification failures, human checkpoints (`autonomous: false`) and blocked UAT items are counted and refresh automatically with the recap.

**Plans**: 6/6 plans executed
Plans:
**Wave 1**

- [x] 04-01-PLAN.md — Tracer: Tab reaches a recap rendered from the parsed project root, the Wave 0 live-tree repair, the empty state and the per-view ladders

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 04-03-PLAN.md — The model publishes coverage and divergences once, with the JSON envelope and the text mirror growing additively

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 04-06-PLAN.md — The test substrate: the real `.planning/` fixture with both divergence sides and all three attention facts, the golden harness, and the root and empty frames

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 04-02-PLAN.md — Drill-down: the phase level with collapsible wave groups, the complete plan page, wrapped-line cursor-follow and per-level state

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 04-04-PLAN.md — The planning source: a debounced, poll-free `.planning/` watcher, keep-last-good on torn writes, the freshness literals and identity-preserving refresh

**Wave 6** *(blocked on Wave 5 completion)*

- [x] 04-05-PLAN.md — The KPI lines on every recap level: progress with inline divergence annotations, coverage, the three attention roll-ups and the reserved measured position

**UI hint**: yes

### Phase 5: Measured KPIs & Hardening

**Goal**: The dashboard's measured values — lines of code, git state, build/test errors — are trustworthy and clearly sourced, and the tool survives long-running real use without leaking, hanging, or corrupting the terminal.
**Mode:** mvp
**Depends on**: Phase 4 (uses the process lifecycle built in Phases 1–2)
**Requirements**: KPI-02, KPI-04, KPI-05, KPI-06, ROBUST-02
**Success Criteria** (what must be TRUE):

  1. The dashboard shows lines of code computed from git-tracked files only (`git ls-files` semantics, vendor/generated/minified excluded), cached by HEAD sha and computed off the UI thread.
  2. The dashboard shows git state — conflicts and modified/untracked file counts — refreshed automatically.
  3. Build/test error count appears only on explicit key press: the per-project configured command runs non-blocking with a timeout and process-group kill on quit, bounded output, and visible last-run time and classification method.
  4. Every KPI is visibly sourced as derived or measured, and measured values display staleness.
  5. Soak: repeated commits, checkouts and command runs leave goroutine and file-descriptor counts stable, with the watcher still firing.

**Plans**: 12/12 plans executed, plus 3 gap-closure plans (05-08 … 05-10) from `05-VERIFICATION.md` and 2 gap-closure plans (05-11 … 05-12) from `05-UAT.md`
Plans:
**Wave 1**

- [x] 05-01-PLAN.md — Git state end to end: the worktree-root fix, the status traversal, the measured state and the recap's first measured band (tracer)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 05-02-PLAN.md — The commit's blobs: the stdin exec seam, the HEAD tree walk and the batch content reader

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 05-03-PLAN.md — The user's command: the `.efx-next.yaml` loader, the timeout/group-kill runner and the error classifier

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 05-04-PLAN.md — The lines-of-code figure: the exclusion chain, the language resolver and the commit-scoped count

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 05-05-PLAN.md — The Measured section: three numbers, provenance markers, every age

**Wave 6** *(blocked on Wave 5 completion)*

- [x] 05-06-PLAN.md — Build/test keys, the measured line, the output page and the trust statement

**Wave 7** *(blocked on Wave 6 completion)*

- [x] 05-07-PLAN.md — The soak, the orphan round and the read-only round

**Gap closure** *(from `05-VERIFICATION.md`; waves 1–2)*

- [x] 05-08-PLAN.md — State the retained failures: the refused configuration and the two failed refreshes
- [x] 05-09-PLAN.md — The `exclude:` contract: file-shaped entries are honored, and the README's example is tested
- [x] 05-10-PLAN.md — The three warnings: the caller's deadline, the plan level's index, and the shortened lines

**Gap closure (UAT)** *(from `05-UAT.md` G-05-1; waves 3–4)*

- [x] 05-11-PLAN.md — The Measured block becomes the KPI surface: the gated primitives, the cards and the regenerated frames
- [x] 05-12-PLAN.md — The two-column root: the KPI block beside Position, the remaining sections distributed

**UI hint**: yes

## Progress

**Execution Order:**
Phases execute in numeric order: 1 → 2 → 3 → 4 → 5

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Headless Foundation | 5/5 | Complete    | 2026-09-13 |
| 2. Live Log View | 6/6 | Complete    | 2026-09-14 |
| 3. GSD Parser (Headless) | 5/5 | Complete    | 2026-09-14 |
| 4. Recap Dashboard & Derived KPIs | 6/6 | Complete    | 2026-09-15 |
| 5. Measured KPIs & Hardening | 12/12 | Complete    | 2026-09-16 |
