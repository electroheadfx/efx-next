---
gsd_state_version: "1.0"
milestone: v1.0.0
current_phase: 05
status: completed
stopped_at: Phase 05 complete — all phases complete
last_updated: "2026-09-16T21:01:42.192Z"
last_activity: 2026-09-16
last_activity_desc: "Completed quick task 260916-vj2: the pane's view name reads OpenGSD-core"
state_head: 2e03895e4a1f81d8b8074419d8a142ddee4279c3
progress:
  total_phases: 5
  completed_phases: 5
  total_plans: 34
  completed_plans: 34
  percent: 100
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-09-16)

**Core value:** The project's state — live commits and GSD progress — is always visible and current in a narrow pane, without ever relaunching anything.
**Current focus:** Milestone v1.0.0 complete — all 5 phases done; awaiting milestone close-out and the follow-up UI quicks

## Current Position

Phase: 05
Plan: Not started
Status: All phases complete
Last activity: 2026-09-16 — Completed quick task 260916-vj2: the pane's view name reads OpenGSD-core

Progress: [██████████] 100%

## Performance Metrics

**Velocity:**

- Total plans completed: 34
- Average duration: 14 min
- Total execution time: ~1.2 hours

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| 01 | 5 | - | - |
| 02 | 6 | - | - |
| 03 | 5 | - | - |
| 04 | 6 | - | - |
| 05 | 12 | - | - |

**Recent Trend:**

- Last 5 plans: —
- Trend: —

*Updated after each plan completion*
**Per-Plan Metrics:**

| Plan | Duration | Tasks | Files |
|------|----------|-------|-------|
| Phase 01 P01 | 13 min | 3 tasks | 18 files |
| Phase 01 P02 | 14min | 3 tasks | 11 files |
| Phase 01 P03 | 12min | 3 tasks | 8 files |
| Phase 01 P04 | 9min | 3 tasks | 7 files |
| Phase 01 P05 | 22min | 2 tasks | 9 files |
| Phase 02 P01 | 19 | 3 tasks | 14 files |
| Phase 02 P02 | 9 | 3 tasks | 6 files |
| Phase 02 P03 | 12min | 3 tasks | 10 files |
| Phase 02 P04 | 19 | 3 tasks | 15 files |
| Phase 02 P05 | 18min | 3 tasks | 8 files |
| Phase 02 P06 | 24min | 3 tasks | 12 files |
| Phase 03 P01 | 11min | 3 tasks | 26 files |
| Phase 03 P02 | 18min | 3 tasks | 25 files |
| Phase 03 P03 | 19min | 3 tasks | 24 files |
| Phase 03 P04 | 21min | 3 tasks | 17 files |
| Phase 03 P05 | 11 | 3 tasks | 11 files |
| Phase 04 P04-01 | 39min | 3 tasks | 16 files |
| Phase 04 P03 | 14min | 3 tasks | 9 files |
| Phase 04 P06 | 8min | 3 tasks | 9 files |
| Phase 04 P02 | 26min | 3 tasks | 10 files |
| Phase 04 P04 | 35min | 3 tasks | 11 files |
| Phase 04 P05 | 18min | 3 tasks | 8 files |
| Phase 05 P01 | ~21min | 3 tasks | 16 files |
| Phase 05 P02 | ~15min | 3 tasks | 8 files |
| Phase 05 P03 | ~1h12min | 3 tasks | 10 files |
| Phase 05-measured-kpis-hardening P04 | 12min | 3 tasks | 7 files |
| Phase 05 P05 | 28min | 3 tasks | 14 files |
| Phase 05 P06 | 34min | 3 tasks | 13 files |
| Phase 05 P07 | 39min | 3 tasks | 7 files |
| Phase 05 P08 | 16min | 3 tasks | 7 files |
| Phase 05 P09 | 8min | 3 tasks | 4 files |
| Phase 05 P10 | 8min | 3 tasks | 5 files |
| Phase 05 P11 | 38 | 3 tasks | 12 files |
| Phase 05 P12 | ~30min | 3 tasks | 13 files |

## Accumulated Context

### Decisions

Full log lives in PROJECT.md Key Decisions. Roadmap-shaping decisions made during creation:

- Risk-first, headless-first sequencing: watcher (Phase 1) and `.planning/` parser (Phase 3) are proven headlessly before the UIs that would make their failure modes hard to debug.
- Subcommands are not a phase: `efx-next log` falls out of Phase 1, `efx-next recap` out of Phase 3 (`tui -> domain -> adapters` seam; CLI-02 mapped to Phase 1).
- Hardening is distributed to the phase owning the behavior (read-only git P1, terminal restore P2, tolerant parsing P3); only the end-to-end soak sits in Phase 5 beside the on-demand command.
- Derived KPIs ship with the recap (Phase 4); measured KPIs — LOC, git state, on-demand command, provenance — are Phase 5.
- [Phase 01]: TTY probe is x/term.IsTerminal, called once in internal/render/color.go; Profile.Terminal is published independently of Enabled
- [Phase 01]: Fingerprint = sha256(HEAD contents + 0x00 + for-each-ref output) with a 4-attempt double-read guard; Extract/RefsList run with cmd.Dir = gitDir
- [Phase 01]: The `--limit`/`--skip` window flags count commits, not rendered rows; the extraction budget is always skip+limit and `--skip` never reaches git (D-02/D-08)
- [Phase 01]: Debounce window is a 100 ms unexported constant (debounceWindow), deliberately not a flag and not an environment override
- [Phase 01]: The watch set keeps its full bounded directory list and fails loudly rather than degrading silently under fd pressure
- [Phase 01]: isRegistered consults the bounded set's expected paths, never the live kernel watch list (fsnotify deregisters before dispatching Remove/Rename)
- [Phase 01]: The --follow text guard keys on Profile.Terminal, never Profile.Enabled: colour and terminal-ness are independent decisions
- [Phase 01]: Windowing happens on parsed commits after the replay-from-root extraction, so raccord rows are never counted
- [Phase 01]: Exit contract is two-valued: 0 success (including unborn HEAD), 1 for every rejected flag, unknown invocation, outside-a-repository run and runtime failure; --limit >= 1 and --skip >= 0 are validated on the parsed integers before any git process is spawned
- [Phase 01]: The parse boundary stays the single sanitize site: encoding/json escapes C0 as \u00XX but leaves DEL (0x7F) raw, so a presenter-level strip would remove our own SGR styling and hide parse-boundary regressions
- [Phase 01]: Read-only is proven on state, not intent: no *.lock anywhere under .git, unchanged .git/index mtime/status/HEAD after each one-shot run, and the recursive .planning/ digest reproduced after all three paths
- [Phase 01]: Namespace coverage is repository-derived and bounded: refs/ and logs/ are landed by ReadDir under maxNamespaceDepth=8, with symlinks never followed and EMFILE/ENOSPC fatal
- [Phase 01]: Set.NamespaceDir is the single structural guard for filesystem-proposed watch paths and deliberately does not consult Set.Namespaces (its purpose is to admit a directory Build never saw)
- [Phase 01]: A failed runtime coverage extension is watcher death (errors.Join(ErrWatcherDeath, err)), never a silently narrowed watch set (D-12/T-04-03)
- [Phase 01]: Chmod is stripped from the event bit set rather than dropping the whole event, so a Chmod|Write event no longer swallows a real change (WR-04)
- [Phase 01]: Watch diagnostics are written to stderr before f.Run's opening envelope, so a degraded watch set is announced before a consumer can read the first stdout line as readiness
- [Phase 01]: The common dir is resolved once in runFollow via git.CommonDir (rev-parse --git-common-dir + filepath.Abs); symlink canonicalisation is internal/watch's Roots.dirs() policy, because only the watch tier must decide whether two spellings name one directory
- [Phase 01]: watch.Roots{GitDir, CommonDir}: every root is validated before anything is derived from it, so an unusable root is a typed *watch.Error naming it — there is no code path that narrows the watch set to the root that works (D-12)
- [Phase 01]: Watch-set ref trees are asymmetric: <common>/refs and <common>/refs/heads are required, a distinct per-worktree root's ref trees are optional and silent, because git writes the worktree's refs into the common dir
- [Phase 01]: Only the two declared roots are exempt from the forbidden-directory rule: <common>/worktrees/<name> is watched because it is a root, while a sibling worktree stays unwatched
- [Phase 02]: The help overlay's two macro-columns are the frame's decision (mid = len(groups)/2, navigation left, actions right): the bubbles component lays the groups it is handed side by side and never stacks them
- [Phase 02]: PTY tests use /usr/bin/script only, with the child PID written to a pidfile before exec so the SIGINT case is race-free; no creack/pty dependency enters go.mod
- [Phase 02]: Colour and terminal-ness stay independent: --color=never on a TTY still repaints, --color=always into a pipe still refuses
- [Phase 02]: SearchArgs delegates the budget to LogArgs so the unfiltered traversal stays byte-identical to Phase 1's (the --follow regression net)
- [Phase 02]: ForceRefresh is a TryLock no-op while a debounced refresh is in flight; SetLimit clamps n<1 to 1
- [Phase 02]: Options.Query is *git.SearchSpec with nil = unfiltered; the graph alphabet was widened to git's own drawing set, never a general text filter
- [Phase 02]: needsFillRequest is the shared gate for every load request (history continues, no load in flight, cap has room); needsFilling adds the underfill question on top, so the cursor-at-the-bottom auto-load and the resize refill cannot disagree
- [Phase 02]: rootReached is evaluated on the arriving window before the prepend growth; the extraction budget that actually ran (m.limit, mu-guarded) is what window length is compared against, so r cannot shrink the region (D-09)
- [Phase 02]: The spinner tick chain starts only in requestLoad and is dropped without re-arming when loading is false; the spinner frame is baked into the status line by syncBody at transition time, so render() stays a pure function of the model
- [Phase 02]: 02-04: the counter's N is right-aligned to M's digit count so the footer field's width is a function of M alone — the UI-SPEC field never jitters as the offset crosses into two digits
- [Phase 02]: 02-04: m.maxXOffset is written only by syncBody, from the same padded lines handed to the viewport, so the counter's M is by construction the offset the pan actually reaches
- [Phase 02]: 02-04: the tier is a buildRows parameter revisited on setWindow and WindowSizeMsg, gated on an actual change so an unchanged window still renders byte-identical frames
- [Phase 02]: 02-04: fix B implemented as pad-to-pin — every content line padded by exactly the gutter width, making maxXOffset = (L+g) - W = L - bodyWidth the true body overflow
- [Phase 02]: 02-04: footer zones drop hint groups as binding sets before ShortHelpView renders them, because a post-hoc cut can sever an escape sequence at exactly the width the ladder exists for
- [Phase 02]: 02-04: tier fixtures use a short-field window (tierWindow) because goldenWindow's ~113-cell rows cannot show a label or author inside a 45-cell pane, making the boundary a width decision
- [Phase 02]: LOG-08's counter invariant is enforced in followCursor, not only in the g branch: any route back to offset 0 clears +N new, so the invariant holds for every key sequence
- [Phase 02]: AgeLabel lives in internal/render beside RelativeLabel so the ticker, the row builder and the headless text mirror render one rule; RelativeLabel and the one-shot output are untouched
- [Phase 02]: refreshCmd takes the healthy/degraded branch on the update goroutine and spawns the work as a command, so the refresh never races the arms that write m.degraded (T-02-26)
- [Phase 02]: Neither banner carries a generation counter: degraded clears only on a window arriving from a live follower, reducedCoverage only on an empty Diagnostics() re-capture, so r can never make the banner blink out while the watcher is still dead
- [Phase 02]: Esc has two meanings, one branch each: prompt Esc cancels the edit and keeps the applied filter; log Esc clears the filter, its marker and the follower's lens (the mode precedence prompt > help > filter > quit makes Esc twice from the prompt do exactly what D-06 promises)
- [Phase 02]: The filter is a lens, not a snapshot: the spec lives on the follower's options so every refresh re-runs it, and the marker is always the reconstructed query (never the raw prompt buffer), fitted to the state zone's real budget with the counter and '? help' never sacrificed
- [Phase 02]: The copy confirmation asserts 'the sequence was emitted', not 'the clipboard now holds it' (OSC 52 delivery is environment-dependent, Pitfall 3); it clears on the next keypress or state change and never on a timer, and the real-pane paste is the manual UAT row in 02-VALIDATION.md
- [Phase 03]: Task 1 checkpoint approved as specified: the two-valued exit contract (D-05) and the git-dir-derived discovery rule (D-10) ship as planned.
- [Phase 03]: The recap publishes its own recapSchemaVersion 1, never derived from render.SchemaVersion, and every collection marshals as [] (never null).
- [Phase 03]: Phase identity merges on the canonical token (02 == 2) across ROADMAP bullets, detail headings, per-milestone files and phase directories; declared counts stay separate from artifact-derived counts.
- [Phase 03]: Completion is gated on the pre-exclusion plan count: a phase whose only plans are superseded reports incomplete, not vacuously complete
- [Phase 03]: The fixture pins the canonical Phase.ID (1, 2.1, 2A) with the plan's literal source spellings asserted on Phase.Num (01, 02.1, 02A); Compare keeps the ported zero for 02 == 2
- [Phase 03]: sortPhases is the single []Phase sort call site (gsd.go, called once in parseTree); the old SortPhases call was removed from mergeInventory so one order is published
- [Phase 03]: The full V9 SUMMARY shape decodes rather than its status alone; wave/autonomous are pointers so absence is null, and every empty list marshals [] never null
- [Phase 03]: Summary.StatusClass stays empty until 03-03: derivation lives in phase.go and no internal/render code derives a status (D-01)
- [Phase 03]: Every unknown value at every classification site owes exactly one low-severity vocabulary problem; an absent value is unclassified and owes none
- [Phase 03]: The verified phase rung reads the raw status passed alone — the older verified spelling stays drift and never promotes
- [Phase 03]: phaseFlags takes the phase's own problem slice; Phase carries no problem list, so the fourth counter cannot be derived from the phase alone
- [Phase 03]: SeverityMedium is declared and ranked but emitted by no rule in this phase — reserved for the future dangling-reference rule, asserted by TestSeverityLadder
- [Phase 03]: The ROADMAP checkbox status outranks the artifact-derived phase status in mergeInventory, so verified is not published for phases both sources name (deferred to a later plan)
- [Phase 03]: The live tree publishes one pre-existing malformed-frontmatter problem (02-06-SUMMARY.md, a backtick-leading plain scalar); proven identical at base ebd4efb, deliberately not fixed so phase 2's coverage fingerprint is not perturbed.
- [Phase 03]: A zero-byte artifact is a readable empty file: its EOF folds into 'no frontmatter region' so it owes no problem, keeping the matrix's zero-byte rows state rather than damage.
- [Phase 03]: A damaged STATE frontmatter degrades the extract to the empty State with exactly one problem, never publishing a body that may sit inside an unterminated region; the shared bounded reader classifies ROADMAP.md's region too.
- [Phase 03]: RESEARCH A7 is discharged by measurement: the alias bomb decodes as rejected (one malformed@high naming the plan) in 0.01s under the 5s watchdog, so the bomb costs the plan its fields and never its place.
- [Phase 03]: Phase-directory lookup was already canonical-key over the harvested listing; the rule is pinned by TestPhaseLookupNeverBuildsAPathFromRoadmapText rather than changed, and the walk stays on os.ReadDir with the refusal on the entry's own type.
- [Phase 03]: os.Stat is kept for the .planning/ root itself: a linked planning directory is read deliberately, because D-05 forbids turning a readable project into an error.
- [Phase 03]: Hostile planning payloads drop '*' and '|' (stripEmphasis and table-cell splitting would make the carriers unreachable) and the PLAN copy rides the never-decoded body title because yaml.v3 rejects raw control bytes in any scalar.
- [Phase 03]: Derived position computed once in parseTree after sortPhases; Project.Current/LastComplete alias the inventory slice so the glyph rule compares by pointer identity; State.CurrentPhase deliberately not an input (this added model.go and gsd.go beyond the plan file set).
- [Phase 03]: recap --color=bogus cannot be a rejected invocation: ProfileFrom treats an unrecognised value as auto (published Phase-1 contract), so the contract subtest proves three invocations the flag set itself rejects, each spawning no git (shim sentinel).
- [Phase 03]: The live tree publishes one recorded malformed-frontmatter@high (.planning/phases/02-live-log-view/02-06-SUMMARY.md, WINDOWS id 17); the unconditional live-tree test asserts that entry verbatim plus a tolerated torn problem, and the phase-2 artifact stays unfixed.
- [Phase 03]: Measured import closure is 176 packages (the plan action text said 174); its only net-prefixed members are net/netip and net/url, and crypto/tls is absent.
- [Phase 03]: The predecessor tree publishes 24 problems (22 high malformed-frontmatter from its own @-leading YAML list items, 0 medium, the 2 predicted low vocabulary drifts) rather than the 0 high the wave gate predicted; recorded as the real measurement, exit stays 0.
- [Phase 03]: The 03-CONTEXT mockup governs line shapes; this repository flat tree does carry a milestone (STATE.md milestone: v2.0.5), so it exercises the separator header form and the no-separator branch is pinned at renderer level.
- [Phase 04]: 04-01: the log's footer ladder gains the switch in a new widest rung (so every UI-SPEC rung and width renders identically); footerZones' precedence is unchanged, so at 80 cells with a state literal showing the state zone tail-truncates to 21-22 cells while the counter and ? help survive
- [Phase 04]: 04-01: the recap root renders internal/render's exported grammar over the published gsd.Model and derives nothing; the Position progress line reads Totals (never STATE.md's declared counters, D-09)
- [Phase 04]: 04-01: the view dimension is orthogonal to the mode ladder and the help-close branch stays view-agnostic, which is what closes the overlay back into whichever view opened it
- [Phase 04]: 04-01: per-view overlays — the recap's ? lists the recap's own keys, the log's search grammar stays the log's alone; the recap's footer drops the log's pan counter (D-04, D-08)
- [Phase 04]: 04-01: the recap empty state branches on Project.HasPlanning — an existing .planning/ with zero phases renders the ordinary report, not the outside-a-project copy (D-07, RECAP-05)
- [Phase 04]: 04-03: the divergence rules never read Phase.Status (mergeInventory lets the ROADMAP outrank artifact-derived display fields, RESEARCH Pitfall 5) — the declared side is counts-based: DeclaredComplete == DeclaredPlans
- [Phase 04]: 04-03: DeclaredPlans <= 0 is the zero-is-absence convention — the ROADMAP declared nothing, so the phase is unclassified: no divergence and no problem, never a divergence against zero
- [Phase 04]: 04-03: Divergence is one shape for both kinds — the completion claim publishes both sides as X/1 counts, so no second struct and no presenter-side comparison enters the code
- [Phase 04]: 04-03: parseDeclaredProgress runs exactly once from parseTree — AddProblem does not deduplicate, so a torn-read re-parse would double the declared-progress problem list
- [Phase 04]: 04-03: the mirror grows by insertion only: the coverage line is third in Position, the blocked-UAT figure is its own line between verification and parse problems (T-04-13 forbids changing any existing line's bytes)
- [Phase 04]: 04-03: the zero-plan coverage figure is published (100% over 0/0 plans), never divided — presenter and model read one settled value (D-12)
- [Phase 04]: Phase 2 of the recap fixture declares 0/1 in its Progress row, not the plan's literal 1/0: phaseDivergences returns early when DeclaredPlans <= 0, so 1/0 would leave the phase unclassified rather than agreeing (04-06)
- [Phase 04]: Recap fixture and outside-a-project temp roots live in a fixed-name efx-next subdirectory because recapBreadcrumb renders filepath.Base(Project.Root) (04-06)
- [Phase 04]: The recap fixture is copied with os.CopyFS into a temp root before any parse, so no test ever writes the repository's own tree, and goldens are only re-frozen deliberately with -update (04-06)
- [Phase 04]: 04-02: Enter acts on the row's kind (recapRow.kind: phase/wave/plan), never its position; the selection identity is the entity's canonical key re-resolved against the freshly rendered rows on every publish
- [Phase 04]: 04-02: a collapsed wave header keeps its wave number and its plan count, and the toggle leaves the cursor on the header — folding hides the plans, never the magnitude (D-02)
- [Phase 04]: 04-02: the recap body has one writer — syncRecap calls recapPublish, so a resize re-applies the level's stored cursor and scroll instead of resetting it (D-06)
- [Phase 04]: 04-02: the follow math speaks the viewport's own unit — recapWrappedHeights (integer ceil over ansi.StringWidth at recapBodyWidth) is computed from the same strings and the same width recapPublish hands the viewport, one shared arithmetic
- [Phase 04]: 04-02: each level's cursor and offset live in map[string]recapOffset keyed by slot (root, phase:<id>, plan:<id>) so ascending restores rather than recomputes (D-06)
- [Phase 04]: 04-02: recapPhaseBody/recapPlanBody return []recapRow (kind + id + text), not []string — the key router needs the kind and the follow math needs the identity; the strings are derived once in recapLines
- [Phase 04]: 04-02: the breadcrumb orders line + path + milestone and drops the milestone clause first when the band does not fit — the path is what the band carries (D-01)
- [Phase 04]: The recap's freshness pair (updating…/stale) heads the state zone, above the copy confirmation and the search prompt: the pair describes the frame's currentness, so a transient view-local literal must not hide that the picture is behind (D-16 leaves the position to discretion)
- [Phase 04]: The planning banner is drawn only while the recap is the drawn view, while planningDegraded survives the switch: outside the recap there is no planning source to name and r retries nothing, and no key press may silently clear the verdict
- [Phase 04]: A composed degraded banner never drops a fact: both clauses fit widest-first and the row floors at '! watchers degraded - r', which names both watchers and the single retry key without dressing a narrowed follower as a death
- [Phase 04]: planningErr retires on a successful registration, never on a key press: the error describes the state at exit
- [Phase 04]: The recap's ascent announcement clears in updateKey (so Tab retires it too), and a discarded parse neither re-anchors nor announces
- [Phase 04]: The annotation renders inline, immediately behind the figure it contradicts, in the frame's dim register
- [Phase 04]: The agreeing frame is 04-06's model seam (a real fixture parse with both divergence lists emptied), never a second tree or hand-built model; the cell-level diff is the assertion
- [Phase 04]: The phase's KPI figures render on their own lines beneath its identity row, above the wave listing
- [Phase 04]: The plan page states its coverage contribution in the page's own grammar with no percentage (D-12)
- [Phase 04]: The reserved measured position is an empty helper whose only content is the Phase 5 comment (D-13)
- [Phase 04]: Frames whose levels did not gain a line are pinned by a digest table instead of regenerated
- [Phase 05]: [Phase 05]: 05-01: the measured refresh hangs off the follower's existing HEAD-fingerprint comparison, so a working-tree-only edit dispatches nothing and costs no git status fork (D-10)
- [Phase 05]: [Phase 05]: 05-01: the measured command's context is derived from the model's lifetime and cancelled in Close(), never from the triggering message
- [Phase 05]: [Phase 05]: 05-01: the Measured band's render call site is recapRootRows(), so the blast radius is exactly the root-level frames — the empty-state and plan-page goldens stay byte-identical
- [Phase 05]: [Phase 05]: 05-01: filepath.Dir(gitDir) survives only as git.WorktreeRoot's error fallback; both CLI entry points route Options.ProjectRoot through the worktree top level
- [Phase 05]: [Phase 05]: 05-01: startMeasuredGitRefresh is the only m.measured.gen increment site — one helper, three call sites (recap entry, r, a moved HEAD), and no view gating on the HEAD trigger
- [Phase 05]: [Phase 05]: 05-01: the TUI test harness gained runCmdTree (batch-aware command expansion, since tea.Batch returns a BatchMsg that Update silently ignores) and plants the measured state inside renderRecapModel so every compared pair of frames is symmetric
- [Phase 05]: 05-02: only modes 100644 and 100755 are yielded by HeadTree — a symlink is a blob whose contents are a path, a gitlink is a commit, and neither is a file whose lines can be counted (the plan's action text and its behaviour bullet disagreed; the test now states the contract)
- [Phase 05]: 05-02: the two new traversals stream through startGitIn, the package's second exec entry point — it owns gitEnv() exactly as runGitIn does, because a caller that builds its own exec.Command silently loses GIT_OPTIONAL_LOCKS=0, GIT_PAGER=cat and GIT_TERMINAL_PROMPT=0 with no compile error to say so
- [Phase 05]: 05-02: cat-file --batch replies are framed by the size their header declares (io.ReadFull for the body, exactly one delimiter after it) and a miss consumes nothing at all — the asymmetry a line-oriented reader gets wrong; a framing error retires the batch permanently, a missing object does not
- [Phase 05]: 05-02: Read refuses an object name carrying a newline before writing it, since the request protocol is line-delimited and an embedded newline would send a second request the caller never made
- [Phase 05]: 05-02: KPI-02 is deliberately not marked complete — it is claimed by 05-02, 05-04 and 05-05, and its text is about the dashboard showing a lines-of-code figure, which does not exist until those land
- [Phase 05]: The Classifier is per-run, not per-runner: Runner stores the pattern text, validates it once in NewRunner (ASVS V5, before any command exists), and builds a fresh Classifier inside Run so a reused runner cannot report the previous run's errors (TestRunnerCountsEachRunSeparately).
- [Phase 05]: io.Pipe is the single writer for both stdout and stderr, so the run's output arrives in process order and the reader holds one pipe; the Wait goroutine closes the write end, which is what ends the reader loop.
- [Phase 05]: bufio.Reader.ReadLine over bufio.Scanner: Scanner's ErrTooLong would end the read on a pathological line, so an over-long line is cut to MaxLineBytes and recorded in TruncatedLines instead of being dropped.
- [Phase 05]: A non-zero exit and a timeout are results, not errors: Result carries ExitCode/TimedOut and the error is nil; only a cancelled context returns a zero Result with an error, because a figure from a stream cut short cannot say how much of its evidence is missing (T-05-18).
- [Phase 05]: The exclusion chain is two stages, not one: the free path stage decides before any blob is read and the content stage only ever sees survivors — the performance contract stated as a type.
- [Phase 05]: A file the counter could not read in full contributes nothing to any total; a truncated count is not a smaller count, it is a wrong one.
- [Phase 05]: The code figure is cached against the commit: LOCResult.Commit is the cache key and the check is a string comparison, correct because 05-04 made the result a pure function of the commit
- [Phase 05]: One measuredCurrent epoch guard serves both measured figures; the epoch rule belongs to the model, not to each figure
- [Phase 05]: The provenance marker is the word 'counted', not a colour: the monochrome golden path must distinguish measured from derived figures
- [Phase 05]: Measured ages are stored strings composed in refreshMeasuredAges and read by the renderer, so View stays a pure function and two renders of an unchanged model are byte-identical
- [Phase 05]: The map is derived, the handlers are not guarded: keyMapFor builds the KeyMap from measured.Config, so a binding that would run nothing does not exist and no handler consults the configuration (D-03).
- [Phase 05]: A moved HEAD marks the held run result through the label refresh and never re-runs it: the stamp is the HEAD resolved at dispatch, and the only path to the runner is a key press (D-08, T-05-30, T-05-36).
- [Phase 05]: The run keeps its own epoch: runGen is bumped only by startMeasuredRun, so a git-state or lines-of-code refresh landing while a command runs cannot make the command's answer inert.
- [Phase 05]: The output page is a recap level, not a fourth view: recapLevelBuild reuses the recap's cursor, path and wraparound because D-07 describes descending and returning (D-07).
- [Phase 05]: The disclosure is one sentence in the recap overlay's footnote, present exactly when a configuration declares commands, plus a README; asserted as a substring and a 45-cell width rather than as a golden (D-05, T-05-33).
- [Phase 05]: D-03's absence is asserted on three surfaces separately — the ladder from hintLadder, the overlay from fullHelp, the section from the rendered rows and the ids its cursor can reach — because a frame alone cannot tell an absent binding from a narrow terminal.
- [Phase 05]: The configuration is read once in the constructor: an absent file is a state with no trace of the feature, a file that exists and cannot be read is retained as a problem for the recap to state, because a binding is a promise to run something.
- [Phase 05]: The soak's stressors run in sequence, not concurrently (A-05-16): a concurrent soak's failure is ambiguous between a leak and a race, while the leaks this phase can cause are lifecycle leaks, which sequencing reproduces
- [Phase 05]: The soak's descriptor instrument names what is open through the platform reporter rather than counting alone: five more descriptors says nothing about which lifecycle leaked them, and Darwin's fdescfs refuses readlink on /dev/fd/N
- [Phase 05]: fsnotify's internal child registrations are invisible to WatchList, so the follower keeps a bounded recency list of the paths a Create event announced and reaps a path that no longer exists on the next tick
- [Phase 05]: The orphan tests judge runs by the fixture command's own appends, because identical repeated runs can repaint nothing (the renderer skips a byte-identical frame) and the model ignores a press while a run is in flight
- [Phase 05]: Descent run rounds are driven as PTY sessions: the measured refresh starts on entering the recap and the run keys are bound only on its root frame, and measured.Load has no flag or environment override, so the fixture config lives in the tree and stays untracked
- [Phase 05]: Phase 05 gap closure — product call: 'exclude:' entries that name FILES (e.g. '*.pb.go', 'main.go') must be HONORED, not refused: extend the exclusion chain with a basename-matched file rule (glob + exact-basename forms) alongside the existing directory-segment rule. Chosen by Laurent 2026-09-15 over (a) refusing file-shaped entries at load and (b) correcting the README to directory-only. Rationale: README.md:46 and config.go:325's refusal message already advertise the '*.pb.go' glob, so the documented contract is the intended one; CR-01 in 05-REVIEW.md is the implementation falling short of it.
- [Phase 05]: A refused configuration is stated above every recap body state, `!valid` included: a refused configuration is a fact about the project, not about the page, and it disables the feature rather than the dashboard
- [Phase 05]: The configuration statement names only a remedy the tool implements (fix the file and restart): the config is read once at construction and no key re-reads it, so promising a retry key would be the same class of lie as the silence being repaired
- [Phase 05]: A failure with no figure behind it still earns a row: the alternative is a band that is absent, which the reader cannot tell apart from a band that has not loaded yet — and only one of those states is a problem the reader can fix
- [Phase 05]: The failure clause is additive and never replaces the age or the stale mark: the age is a fact about when the figure was measured, and a failed refresh changes nothing about that instant
- [Phase 05]: Both figures state the failure in one literal and one dim register, composed by measuredFailureClause: a failure is the section's fact and not either traversal's, and two spellings would be two grammars for one state
- [Phase 05]: The recap harness's fixture models drop the failure their own entry refresh leaves (their root is not a repository), because that artifact would put `git: refresh failed` into every golden; the failure rendering is asserted by tests that plant the error on the model instead
- [Phase 05]: The file reading is the fourth stage of Path's order, after the configured directory reading (05-09): additive by construction, so the change can only ever exclude more and no existing number's explanation is rewritten
- [Phase 05]: One split of an entry feeds both readings (splitComponents, 05-09): './main.go' reduces to 'main.go' under the root in the file reading exactly as it already did in the directory reading, so one spelling cannot be two rules
- [Phase 05]: The file reading anchors its leading components at the file's own directory where pattern.matches searches anywhere (05-09): both comments state the contrast, because collapsing the two over-excludes invisibly (T-05-45)
- [Phase 05]: The configured file rule compares the basename as exact bytes, case-sensitive and never folded, deliberately shared with the built-in suffix and file rules (05-09): two rules spelled alike behaving differently is a trap
- [Phase 05]: Degenerate entries keep no file reading, each guard named for what it prevents (05-09): a trailing slash is the directory it already is, and a bare '*' would match every basename and silently measure nothing (T-05-47) — '*' still excludes nothing, as it does today
- [Phase 05]: The configured-file tests use a tail no built-in carries (.gen.go, never .pb.go), 05-09: the built-in suffix carries .pb.go and runs first, so a test written with it would pass whether or not the configured entry worked — the masking that let CR-01 survive 05-04
- [Phase 05]: The README's example block is untouched and TestLocREADMEExample loads it from a real .efx-next.yaml (05-09): the documented example is truthful end to end, and the test's comment says it does not by itself prove the configured entry did the work
- [Phase 05]: The runner's own bound is a named cause (errRunTimeout) handed to context.WithTimeoutCause and the outcome switch reads context.Cause (05-10): with WithTimeout the two deadlines are indistinguishable by error alone, and the reader would be told the command was slow when the tool had simply abandoned it
- [Phase 05]: Only the runner's own sentinel arm sets TimedOut; the abandoned arm returns the caller's own cause with the zero Result (05-10): a deadline the tool did not configure is not the tool's bound, and a partial count from a cut stream cannot say how much of its evidence is missing
- [Phase 05]: The plan level resolves its phase once into pi and indexes Phases[pi], removing the second recapPhaseIndex() call rather than trusting it (05-10): the two calls are adjacent and mutation-free today, so the defect is latent, and the repair is one capture either way (T-05-51)
- [Phase 05]: The truncation notice's count is the result's own TruncatedLines, passed in rather than recomputed (05-10): the fixture is three cut against two retained, so a page that derived its own figure would state 2 and be caught by the test rather than by a reader
- [Phase 05]: The truncation notice is a sentence and not a bare count, with lineNoun giving the singular at one (05-10): a reader who counted the lines above it would otherwise be told nothing about their shape, and a count's noun belongs beside the sentence that spends it
- [Phase 05]: The truncation notice lives on the output page and not on the measured row, ordered before the omission notice with the argument written into the code (05-10): the row is one line at the narrow tier's width and already carries the figure, the shortfall and the age, while short lines are a fact about the evidence — and the row's equality across the two models is asserted, which pins the surface choice rather than describing it
- [Phase 05]: Each of the three repairs is tested by a state constructed on purpose, with the construction explained in the comment (05-10): the fallback case plants a subject the model no longer has, because the identity rule that makes it unreachable is the very thing under test (A-05-29)
- [Phase 05]: The Measured block leads the recap root, above Position: the UAT report (G-05-1) supersedes the pinned 05-CONTEXT decision that reserved the band for after Attention, and the layout assertion was inverted (Measured at-or-above Position, strictly above the parse-problems line) rather than deleted
- [Phase 05]: A figure's card isolates the figure on its own unindented line inside a printed border, with its qualifications beneath: the rail is the card's gutter, every styled span flows through render.Style, and stripping SGR returns the monochrome bytes exactly
- [Phase 05]: The run figures are drawn by the same composer as the code and git figures (measuredFigureRows, which reports the figure's own row so a selectable run's identity sits on the line the figure is read on), keep the marker-less provenance UAT test 7 accepted, and keep the SGRBoldRed register on a non-zero count with the card's emphasis wrapped around it
- [Phase 05]: render.BoxDrawn is exported as the predicate Box itself branches on, so the tui can find a card's first content line without re-deriving boxMinWidth; BoxDrawn, the card composer and the body width are one source for that geometry
- [Phase 05]: [Phase 05]: 05-12: the recap root folds into two columns at 60 cells and above — Measured then Phases in column one, Position then Attention in column two — reading G-05-1's 'it sits with Position at the top' as Position opening the second column; the UAT is the judge of that reading, and the frozen frames, gates and digest lists all follow it
- [Phase 05]: [Phase 05]: 05-12: the column budget at 80 cells is 46 left / 2 gap / 32 right, three fifths of the body less the gap — the left column is set by what must be carried whole on a card line (the 39-cell loc line, the 42-cell git line) and the right column's longer lines wrap instead, because keeping a 50-cell progress line whole beside the 42-cell git line is unsatisfiable at 80 cells
- [Phase 05]: [Phase 05]: 05-12: one boundary and one constant — helpTwoColumnWidth/helpColumnGap became twoColumnWidth/columnGap and both helpBody and recapRootRows read it, so the recap and the overlay cannot drift apart
- [Phase 05]: [Phase 05]: 05-12: below the threshold nothing changed — recapRootRows returns the shipped single-column order (Measured, Position, Phases, Attention) and the 45x24/30x10 frames are byte-identical; the fold's row-width and one-wrapped-row guarantees are fold-only properties, so the frame's width contract below 60 is assertFrameFits on the frame, not on the row
- [Phase 05]: [Phase 05]: 05-12: the gates resolve logical lines rather than drawn ones — a wrapped column's or card's pieces are stitched with the single space the wrap dropped — and frames a plan must not move are pinned by sha256 recorded at the plan base, so a regeneration cannot make a moved frame agree with a moved render

### Pending Todos

None yet.

### Blockers/Concerns

- [Phase 1, two of three closed by 02-02] Parse-side data-quality: `graphAlphabet` no longer omits `-`/`.` (widened to git's drawing set `*|\/_ -.`) and the surplus-`fieldSep` rejoin is anchored from the end — both fixed in Phase 2 with tests. Still accepted, not fixed: dates bypass sanitization (measured 0 ESC bytes).
- [Phase 4 UAT follow-up] The recap's fold default is expanded-by-default as planned; Laurent prefers waves collapsed by default. Routed as a `## Deferred Follow-Ups` entry in 04-UAT.md — flip via `/gsd-quick` (not a phase-04 gap).
- [Phase 5 UI re-audit, open] Five layout findings from the post-gap-closure UI audit are recorded in `05-measured-kpis-hardening/deferred-items.md` as W-10…W-14: the 60-78-cell fold's ratio is not a floor (both columns narrower than the git figure needs); Attention sits below the 45x24 band with no affordance; folded continuations drop the row indent; the cue marker replaces a selected run card's left rail; and `measuredMarker`'s doc plus `05-06-SUMMARY.md:253` still contradict the UAT-accepted marker-less run row. Laurent is routing these through `/gsd-quick` as design feedback — not phase gaps.
- [Phase 5 code review, open] WR-01: `measuredRunLine` (`internal/tui/recap.go:1803-1809`) writes through `rows[at]` unguarded while `render.Box` returns nil for width <= 0. Unreachable today (the saving invariant lives in `syncRecap`), accepted in UAT test 14; a one-line guard is the cheap hardening for whichever plan next touches `recap.go`.
- Toolchain: Go 1.27.1 installed; the four `charm.land/*/v2` modules are pinned (bubbletea v2.0.9, bubbles v2.2.1, lipgloss v2.0.5, x/ansi v0.11.7) and resolve from the local cache — the offline `GOPROXY=off` build was verified in Phase 2.

### Quick Tasks Completed

| # | Description | Date | Commit | Directory |
|---|-------------|------|--------|-----------|
| 260913-u1i | Fix LOG-08 freeze gap in Phase 2: a commit arriving while the user reads older history must not move the visible band (compensate the frozen YOffset by the prepended rows in `setWindow`) | 2026-09-13 | 1785547 | [260913-u1i-fix-log-08-freeze-gap-in-phase-2-a-commi](./quick/260913-u1i-fix-log-08-freeze-gap-in-phase-2-a-commi/) |
| 260915-c5e | Re-measure the live-tree literals after phase 05's directory landed (5 directories, 0 declared phases without one) and repoint the stale comments at the three fixture tests pinning the declared-without-a-directory property | 2026-09-15 | 0736266 | [260915-c5e-re-measure-the-live-tree-test-literals-b](./quick/260915-c5e-re-measure-the-live-tree-test-literals-b/) |
| 260915-qg1 | Fix the recap root's keyboard reachability defect (WINDOWS #36 / 05-UI-REVIEW B-1): a movement key at the end of the cursor's path falls through to the viewport, so the Measured rows below the last selectable row are reachable at 45x24 — the golden now freezes the scrolled frame | 2026-09-15 | 56ca59a | [260915-qg1-fix-the-recap-root-keyboard-reachability](./quick/260915-qg1-fix-the-recap-root-keyboard-reachability/) |
| 260916-bej | Redesign the three recap surfaces (root/phase/plan) as titled per-block dashboards — KPI/Warming renames, accent+semantic color, Tab focus with per-block scroll, KPI band + two wave columns | 2026-09-16 | e8af04a | [260916-bej-design-ui-enhancement-the-3-screens-reca](./quick/260916-bej-design-ui-enhancement-the-3-screens-reca/) |
| 260916-il5 | Design polish round 2 — the mouse goes end to end (cell-motion reporting on every screen: a click focuses the block under the pointer and selects the row it lands on, a second click is the view's Enter, the wheel scrolls what is under the pointer), the KPI block's figure groups abut (the blank separator row is gone), and the plan page's Execution facts lay two across with a stack fallback in narrow panes | 2026-09-16 | 2a592a9 | [260916-il5-design-polish-round-2-follow-up-to-quick](./quick/260916-il5-design-polish-round-2-follow-up-to-quick/) |
| 260916-oil | Design polish round 3 — the block band becomes per-band ratios (the waves page's two boxes go 1/2–1/2), the plan page re-cuts into [Execution 3/4 \| merged Status box 1/4] over [Must haves 1/2 \| Summary 1/2] with human labels and tone-coded values (Depends on:, Truths/Artifacts/Key links/Prohibitions, autonomous gone, single-width status glyphs) | 2026-09-16 | ff36ee9 | [260916-oil-design-polish-on-the-phase-page-and-the-](./quick/260916-oil-design-polish-on-the-phase-page-and-the-/) |
| 260916-rxc | Fix the plan page's short-pane collapse — band minimums seat before the weight split | 2026-09-16 | 91ecda0 | [260916-rxc-fix-the-plan-page-collapses-to-single-bl](./quick/260916-rxc-fix-the-plan-page-collapses-to-single-bl/) |
| 260916-sex | Set the plan page's first band to 1/2 — Execution beside Status | 2026-09-16 | f8888df | [260916-sex-follow-up-to-quick-260916-rxc-head-aad43](./quick/260916-sex-follow-up-to-quick-260916-rxc-head-aad43/) |
| 260916-vj2 | Rename the TUI's view label from 'recap' to 'OpenGSD-core' | 2026-09-16 | 2e03895 | [260916-vj2-rename-the-tui-s-user-visible-view-name-](./quick/260916-vj2-rename-the-tui-s-user-visible-view-name-/) |

## Deferred Items

Items acknowledged and deferred at milestone close, most recent first:

| Category | Item | Status | Deferred At | Milestone |
|----------|------|--------|-------------|-----------|
| *(none)* | | | | |

## Session Continuity

Last session: 2026-09-16T05:40:00.000Z
Stopped at: Phase 05 complete — milestone v1.0.0 100% (34/34 plans). UAT approved for all 14 items (2026-09-16). Next: close out the milestone and route the UI design feedback through `/gsd-quick`.
Resume file: None
