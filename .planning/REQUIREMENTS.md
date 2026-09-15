# Requirements: efx-next

**Defined:** 2026-09-12
**Core Value:** The project's state — live commits and GSD progress — is always visible and current in a narrow pane, without ever relaunching anything.

## v1 Requirements

Requirements for the initial release. Each maps to exactly one roadmap phase.

### CLI

- [x] **CLI-01**: User can run `efx-next` inside any git repository and get the interactive TUI, with the Log view shown by default, a `?` help overlay, and a manual refresh key
- [x] **CLI-02**: User can run scriptable subcommands (`efx-next log`, `efx-next recap`) with plain-text and JSON output usable outside a TTY (scripts, panes)
- [x] **CLI-03**: Tool ships as a single self-contained binary with no runtime dependency beyond the system `git`

### LOG

- [x] **LOG-01**: Log view renders the repository's commit graph on launch from a bounded first window (never loads full history)
- [x] **LOG-02**: Log refreshes automatically within ~1 s of a new commit, checkout, or branch change — zero polling, exactly one redraw per change, ~0 idle CPU
- [x] **LOG-03**: User can scroll back through the full history beyond the initial window (incremental paging)
- [x] **LOG-04**: User can navigate with a cursor: single steps, page/half-page jumps, `g`/`G`, and return-to-HEAD
- [x] **LOG-05**: User can scroll horizontally to read long commit lines; the commit graph and selection indicator stay pinned while only the line body pans
- [x] **LOG-06**: Truncation is explicit: edge markers show hidden content left/right and a position counter shows the horizontal offset
- [x] **LOG-07**: Layout stays usable in narrow panes (tiers: 45–80 default herdr, compact <45) with a hard floor of 24×4 and a guard message below it
- [x] **LOG-08**: When commits arrive while the user is reading older history, the view does not jump; an "N new commits" counter appears and jumping to them is a single action
- [x] **LOG-09**: Relative timestamps stay fresh without git events (label-only ticker with change comparison; absolute dates beyond a threshold)
- [x] **LOG-10**: User can search/filter the log (message, author, path) with results spanning all history — routed server-side to git, never an in-memory filter of the loaded window
- [x] **LOG-11**: User can copy the selected commit hash without a mouse (OSC 52) with visible confirmation

### RECAP

- [x] **RECAP-01**: Recap view deterministically parses `.planning/` artifacts (ROADMAP.md, STATE.md, phase PLAN/SUMMARY/VERIFICATION/UAT files) — no AI, no network
- [x] **RECAP-02**: User can drill down waves → phases → plans (Enter/Esc), with wave, dependencies and status derived from plan frontmatter (`wave`, `depends_on`, `autonomous`) and artifact existence
- [x] **RECAP-03**: Recap refreshes automatically when `.planning/` files change (debounced), e.g. while Claude Code is executing a phase
- [x] **RECAP-04**: Parsing is tolerant: torn/partial/malformed artifacts never blank the view (keep last good + subtle stale badge); all ROADMAP sections optional; decimal phase ordering (`02.1`); both plan filename conventions; both `must_haves` shapes
- [x] **RECAP-05**: Recap degrades gracefully outside GSD projects (no `.planning/` → clear empty state)

### KPI

- [x] **KPI-01**: Dashboard shows project progress (phases/plans) derived from artifacts with one documented precedence rule; divergences between sources surface as diagnostics
- [ ] **KPI-02**: Dashboard shows lines of code computed from git-tracked files only (`git ls-files` semantics), excluding vendor/generated/minified, cached by HEAD sha, computed off the UI thread
- [x] **KPI-03**: Dashboard counts verification failures, human checkpoints (`autonomous: false`), and blocked UAT items from artifacts, auto-refreshed
- [ ] **KPI-04**: Dashboard shows git state (conflicts, modified/untracked file counts)
- [ ] **KPI-05**: Build/test error count is computed on demand only: per-project configured command (argv, no shell), explicit key press, non-blocking, timeout + process-group kill on quit, bounded output, last-run time and classification method visible
- [ ] **KPI-06**: Every KPI carries provenance (derived vs measured); measured values display staleness

### ROBUST

- [x] **ROBUST-01**: Terminal state is always restored on quit and crash (SIGINT, panics) — no mangled alt-screen
- [ ] **ROBUST-02**: No goroutine or file-descriptor leaks under soak (watcher and subprocess lifecycles are clean across repeated commits/checkouts)
- [x] **ROBUST-03**: Untrusted content (commit messages, branch names, `.planning/` text) is sanitized at parse boundaries — terminal escape/OSC injection is neutralized
- [x] **ROBUST-04**: Tool is strictly read-only toward the repository and `.planning/` (never creates locks; sets `GIT_OPTIONAL_LOCKS=0`)

## v2 Requirements

Deferred to future releases. Tracked but not in the current roadmap.

### Attention & Guidance (v1.x candidates)

- **ATTN-01**: User sees an attention queue merging human checkpoints (`autonomous: false`), `human_needed` verifications, blocked UAT items, and STATE blockers
- **ATTN-02**: Recap recommends a deterministic "next action" (first incomplete wave → first runnable plan → verification/UAT status)

### Views

- **VIEW-01**: User can open commit detail with per-commit file diffs
- **VIEW-02**: User can view the working-tree diff
- **VIEW-03**: User can open a full-screen code/markdown viewer (glamour takeover, never a split)

### Cross-view & History

- **LINK-01**: Recap groups phases by milestone
- **LINK-02**: Commits link to the plans that produced them
- **HIST-01**: Log supports path-scoped history

### Write-back (revisit)

- **WRIT-01**: User can write back to `.planning/` from the TUI (check/mark plans) — requires resolving the read-only invariant against concurrently-running agents

## Out of Scope

Explicitly excluded. Documented to prevent scope creep.

| Feature | Reason |
|---------|--------|
| Word-wrapping commit lines | Destroys the one-row-per-commit model and graph alignment; horizontal scroll is the answer |
| Timer polling as a refresh fallback | Breaks the core value (zero-cost liveness) and masks watcher bugs |
| Mouse capture | Breaks herdr drag-select-to-copy; keyboard-first is a locked decision |
| Mutating git actions from the log (checkout, commit, rebase) | Read-only v1; a full git client is a different product |
| glamour-rendering recap artifact bodies | Structured rendering is the point of the recap; glamour belongs to the v2 file viewer |
| AI-generated recap | Deterministic parsing is instant, offline, free, and always current; revisit only if a real need appears |
| Tauri/Electron/desktop shell | Excluded by design — a small Go binary is the entire premise |

## Traceability

Which phases cover which requirements. Updated during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| CLI-01 | Phase 2 | Complete |
| CLI-02 | Phase 1 | Complete |
| CLI-03 | Phase 1 | Complete |
| LOG-01 | Phase 1 | Complete |
| LOG-02 | Phase 1 | Complete |
| LOG-03 | Phase 2 | Complete |
| LOG-04 | Phase 2 | Complete |
| LOG-05 | Phase 2 | Complete |
| LOG-06 | Phase 2 | Complete |
| LOG-07 | Phase 2 | Complete |
| LOG-08 | Phase 2 | Complete |
| LOG-09 | Phase 2 | Complete |
| LOG-10 | Phase 2 | Complete |
| LOG-11 | Phase 2 | Complete |
| RECAP-01 | Phase 3 | Complete |
| RECAP-02 | Phase 4 | Complete |
| RECAP-03 | Phase 4 | Complete |
| RECAP-04 | Phase 3 | Complete |
| RECAP-05 | Phase 4 | Complete |
| KPI-01 | Phase 4 | Complete |
| KPI-02 | Phase 5 | Gaps Found |
| KPI-03 | Phase 4 | Complete |
| KPI-04 | Phase 5 | Gaps Found |
| KPI-05 | Phase 5 | Gaps Found |
| KPI-06 | Phase 5 | Gaps Found |
| ROBUST-01 | Phase 2 | Complete |
| ROBUST-02 | Phase 5 | Gaps Found |
| ROBUST-03 | Phase 1 | Complete |
| ROBUST-04 | Phase 1 | Complete |

**Coverage:**

- v1 requirements: 29 total
- Mapped to phases: 29 ✓
- Unmapped: 0

**Per-phase counts:**

- Phase 1 (Headless Foundation): 6 — CLI-02, CLI-03, LOG-01, LOG-02, ROBUST-03, ROBUST-04
- Phase 2 (Live Log View): 11 — CLI-01, LOG-03, LOG-04, LOG-05, LOG-06, LOG-07, LOG-08, LOG-09, LOG-10, LOG-11, ROBUST-01
- Phase 3 (GSD Parser, Headless): 2 — RECAP-01, RECAP-04
- Phase 4 (Recap Dashboard & Derived KPIs): 5 — RECAP-02, RECAP-03, RECAP-05, KPI-01, KPI-03
- Phase 5 (Measured KPIs & Hardening): 5 — KPI-02, KPI-04, KPI-05, KPI-06, ROBUST-02

**Note:** CLI-02 rides the shared subcommand seam: `efx-next log` ships in Phase 1, `efx-next recap` in Phase 3.

**v2 requirements** (`ATTN-*`, `VIEW-*`, `LINK-*`, `HIST-*`, `WRIT-*`) are tracked under § v2 Requirements and are intentionally absent from this table — they map to no v1 phase. (A `phase.complete` scan flags them as "missing from Traceability"; that is expected, not drift.)

---
*Requirements defined: 2026-09-12*
*Last updated: 2026-09-14 after Phase 02*
