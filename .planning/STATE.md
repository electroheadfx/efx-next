---
gsd_state_version: "1.0"
milestone: v1.0.0
status: Awaiting next milestone
stopped_at: Milestone v1.0.0 completed and archived
last_updated: "2026-12-25T11:09:40.464Z"
last_activity: 2026-12-15
last_activity_desc: Milestone v1.0.0 completed and archived
state_head: b7335fbdca5dce43a818f7f53ab61c796c0faa52
progress:
  total_phases: 5
  completed_phases: 5
  total_plans: 34
  completed_plans: 34
current_phase: 05
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-09-18)

**Core value:** The project's state — live commits and GSD progress — is always visible and current in a narrow pane, without ever relaunching anything.
**Current focus:** Planning the next milestone (`/gsd-new-milestone`)

## Current Position

Phase: Milestone v1.0.0 complete
Plan: —
Status: Awaiting next milestone
Last activity: 2026-12-25 - Completed quick task 261225-goq: Issue with GSD Phases list — skip ## Backlog sections in the roadmap phase scan (no 999.x backlog entries)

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
- Phase-level decisions (Phases 01–05, implementation detail) are archived with the milestone — the full pre-close list in git (`git show d74e413:.planning/STATE.md`), per-phase context in `.planning/milestones/v1.0.0-phases/*/*-CONTEXT.md`, and the outcome-marked log in PROJECT.md Key Decisions.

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
| 261007-kqy | Cross-repo watcher leak: never retain a lock file descriptor (fix root cause, lsof-proven) | 2026-10-07 | 4c91e4b | [261007-kqy-cross-repo-watcher-leak-fix-the-root-cau](./quick/261007-kqy-cross-repo-watcher-leak-fix-the-root-cau/) |
| 261215-fkl | Fix recap Phases precedence: a phase declared in the root ROADMAP.md must keep its display fields from the root; archived .planning/milestones/*-ROADMAP.md may only fill phases/fields root does not declare (archived v2.2.0-ROADMAP.md 'Phase 65: Studio API/MCP' currently overrides the live name via readRoadmap -> readMilestoneRoadmaps -> mergeInventory/fillDisplay in internal/gsd/gsd.go, scan.go, roadmap.go). Regression test: root Phase 65 'Reference Source Import & Megascans Decal Conversion' vs archive Phase 65 'Studio API/MCP' => root name wins; archive-only phases still fill. go test ./... ; verify read-only against /Users/lmarques/Dev/efx-motion-editor that 65 shows the live name and 66-69 are unchanged. Guardrail: do not edit anything under /Users/lmarques/Dev/efx-motion-editor; minimal focused change only. | 2026-12-15 | 0ffb883 | [261215-fkl-fix-recap-phases-precedence-a-phase-decl](./quick/261215-fkl-fix-recap-phases-precedence-a-phase-decl/) |
| 261225-goq | Issue with GSD Phases list — the recap Phases block shows "999.1 Add Paint Layer Rotopaint (BACKLOG)", a stale backlog entry, not a phase, coming from the archived milestone roadmap .planning/milestones/v0.3.0-ROADMAP.md (## Backlog section, "### Phase 999.1: Add Paint Layer Rotopaint (BACKLOG)"). Live root ROADMAP.md has no 999.x and no Backlog section. Root cause: readRoadmap also reads archived milestones via readMilestoneRoadmaps; scanRoadmapDocument -> scanPhaseHeadings matches the backlog heading. Fix: skip phase headings/bullets inside a ## Backlog section (root or archived) — a GSD Backlog section is not a phase sequence. Regression test: a ROADMAP with a ## Backlog section carrying "### Phase 999.1: Add Paint Layer Rotopaint (BACKLOG)" yields no phase 999.1 while normal phases still inventory; existing milestone-grouped expectations unchanged. go test ./... ; verify read-only against /Users/lmarques/Dev/efx-motion-editor that the recap lists 65-68 and no longer shows 999.1. Guardrail: patch only ~/Dev/efx-next; do not edit anything under efx-motion-editor. | 2026-12-25 | b7335fb | [261225-goq-issue-with-gsd-phases-list-the-recap-pha](./quick/261225-goq-issue-with-gsd-phases-list-the-recap-pha/) |

## Deferred Items

Items acknowledged and deferred at milestone close, most recent first:

| Category | Item | Status | Deferred At | Milestone |
|----------|------|--------|-------------|-----------|
| debug_sessions | measured-band-kpi-surface | diagnosed | 2026-09-18 | v1.0.0 |
| deferred_items | 02/deferred-items.md: From plan 02-01 - `test/follow_integration_test.go` — `TestFollowWatcherDeathIsLoud` flaked once under `go test ./...` with `no output line within 3s` (its `noLineWithin` deadline), then passed in isolation and in a full re-run of `./test/`. It is a Phase 1 test with a 3-second window under real fsnotify watchers; the failure did not reproduce. Pre-existing, unrelated to plan 02-01's changes (nothing in this plan touches `internal/follow` or `internal/watch`). | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 02/deferred-items.md: From plan 02-02 - `test/follow_integration_test.go` — the same `TestFollowWatcherDeathIsLoud` flake, second occurrence: `no output line within 3s` under a full `go test ./...`, then pass in isolation (0.68 s) and in a full re-run of `./test/` (65.9 s, exit 0). Plan 02-02 does touch `internal/follow` (the options/emit/refresh mutexes), but the test drives a real fsnotify watcher through a real CLI process and the failure is a 3-second readiness deadline, not a data race: `go test ./internal/follow/ -race -count=1` reports 0 races and `./test/` is green on re-run. Still pre-existing, not yet reproduced on demand. | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 02/deferred-items.md: From plan 02-04 - `internal/tui/view.go` — the below-floor guard frame is not width-clamped: `guard-10x2.golden` renders `current 10x2` (12 cells) into a 10-cell pane, so the terminal wraps the guard's second row. Found while scoping plan 02-04's frame-totality test, which therefore covers the five log fixtures and excludes the guard fixtures. The guard branch returns before any tier or footer code (02-03's), and the UI-SPEC fixes both literals verbatim, so neither the fix (cutting the size row) nor the spec change belongs to 02-04. No log-level frame is affected: `TestFooterFits` asserts every log fixture's row count and width. | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 02/deferred-items.md: From the wave 5 post-merge gate (orchestrator) - `internal/watch/watch_test.go` — `TestWatchDirExtendsCoverage` flaked once under the full `go test ./...` of the wave 5 gate: `no event within 1s for a ref written inside a namespace covered by WatchDir`. It passed 5/5 in isolation (0.03–0.05 s each), passed with `./internal/watch/ -count=2` alone, and the full suite re-ran green (exit 0). Another load-sensitive Phase-1 fsnotify deadline (1 s), not a regression: no Phase 2 plan touches `internal/watch`. Same family as the `TestFollowWatcherDeathIsLoud` flake recorded above. | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 02/deferred-items.md: From plan 02-06 - `internal/tui/live.go` — the `+N new` counter is not wrapped in the UI-SPEC's accent. The UI-SPEC's Color section reserves bold yellow (`render.SGRBoldYellow`) for the "loud" states, and names the counter among them; plan 02-06 applied the accent to the three literals it introduced (`copied <hash>`, `searching...`, the `filter:` marker — all via `stateStyle`) but left the counter as 02-05 wrote it (`return newCountLabel(m.newCount)`), because the counter's string is not this plan's to restyle (scope boundary). Fix is one line in `footerState`'s fall-through — `return m.stateStyle(newCountLabel(m.newCount))`; `stateStyle` already swallows the empty string, so the quiet default stays byte-identical (D-14). No test pins the counter's colour today, so the change is unpinned either way. | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 03/deferred-items.md: Found during 03-04 - **The live tree carries one genuinely unparseable SUMMARY frontmatter** (`.planning/phases/02-live-log-view/02-06-SUMMARY.md`). yaml.v3 fails at region line 19 — a plain scalar whose value starts with a backtick: `` provides: `footerState`'s precedence list … `` — because a backtick cannot start a plain scalar. The phase plan's verification bullet "reports no problems on the live tree" therefore cannot pass: `recap --json` publishes exactly one `malformed-frontmatter` problem at high severity for it. Verified pre-existing by building the plan's base commit `ebd4efb` and running it against the same tree — identical one-problem output — so 03-04 introduced nothing here. Deliberately not fixed: the file is a finished phase-2 artifact, and rewriting it would change its content hash and perturb phase 2's coverage fingerprint (see the repo memory note on the stale `covered_digest` loop). Whoever re-opens phase 2 documentation should quote that scalar. | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 03/deferred-items.md: Found during 03-03 - **The ROADMAP bullet's checkbox status overrides the artifact-derived phase status for a phase both sources name** (`internal/gsd/roadmap.go` `fillDisplay`, pre-existing 03-02 merge precedence, not touched here). 03-03 adds the `verified` rung to `derivePhaseStatus` (the research's declared union is `planned\|in-progress\|complete\|verified`); for a phase with a ROADMAP bullet, `statusFromCheckbox` (`[x]` → `complete`, `[ ]` → `planned`) is the value published, so the real repository's phases 1 and 2 — both `status: passed` with every plan complete — publish `complete` rather than `verified`, and phase 3 publishes `planned` although two of its five plans are complete. `derivePhaseStatus`'s rule is pinned directly by `TestDerivePhaseStatusVerificationRung`; whether the roadmap's declared status should keep outranking the artifact-derived one (or whether the two should be published as separate fields) is a decision for a later plan, since `roadmap.go` is outside every 03-03 task's file set. - **`TestFollowWatcherDeathIsLoud` is flaky under full-suite load** (`test/follow_integration_test.go:566`, "no output line within 3s"). It passes in isolation (`go test ./test/ -run TestFollowWatcherDeathIsLoud` → ok, 1.3s) but intermittently fails under `go test ./...` when the whole repository's packages run concurrently, because its 3-second output window is tight when the machine is loaded. The test and its package were last touched in phase 01 and have no relationship to 03-03's files (`internal/gsd`, `internal/render`). Out of scope per the executor's scope boundary; the plan's own gates (`go test ./internal/gsd/... ./internal/render/...`) and `go vet ./...` are clean. Possible fix later: widen the window or poll instead of sleeping. | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 04/deferred-items.md: Found during 04-01 - **`gsd.Totals.CompletePhases` reaches the recap frame but not the JSON envelope.** 04-01 added the derived complete-phase count to `internal/gsd/model.go` (`RecomputeTotals` accumulates it) and `internal/tui/recap.go`'s progress line reads it, but `internal/render/recap.go`'s `jsonRecapTotals` publishes only `phases`, `plans`, `summaries`, `problems`, the three severity counters and `flags`. `recap --json` therefore cannot show the same "phases N/M" figure the screen shows, which is the drift T-04-03's mitigation ("the recap rendering the same fixture the envelope test uses") exists to catch. The envelope's totals shape is 04-03's file (KPI-01, "progress derived from artifacts with one documented precedence rule"), so the field is left to that plan rather than added here. - **`TestFollowWatcherDeathIsLoud` (`test/follow_integration_test.go:566`) is flaky under full-suite load.** Observed once during 04-01's `go test ./... -count=1` wave gate ("no output line within 3s", 3.16s) and green in the very next full run (66.6s) and in isolation (`go test ./test/ -run TestFollowWatcherDeathIsLoud` → ok, 1.2s). Pre-existing phase-01 code, already recorded in `03-deferred-items.md` when 03-03 hit it; unrelated to every file 04-01 touched. Not fixed (scope boundary). Possible fix later: widen the 3-second output window or poll instead of sleeping. - **`TestWatchDirReCoversRemovedNamespaceDirectory` (`internal/watch`) failed once under full-suite load** ("covered" assertion) and passed standalone and on the package's re-run; the full suite has been green over it since. Watcher-recovery timing, pre-existing phase-02 code, no relationship to 04-01's files. Not fixed (scope boundary). | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 05/deferred-items.md: Found during 05-01 - **`TestFollowWatcherDeathIsLoud` (`test/follow_integration_test.go:566`) is flaky under full-suite load.** Observed once during 05-01's full-module run (the 3-second output window, 3.16s) and green in isolation (`go test ./test/ -run TestFollowWatcherDeathIsLoud` → ok, 0.74s) and on the `./test/` re-run (69.456s). Pre-existing phase-01 `--follow` timing; no file 05-01 touched. Already recorded in `02-`/`03-`/`04-deferred-items.md`. Not fixed (scope boundary). Possible fix later: widen the 3-second output window or poll instead of sleeping. - **`.planning/milestone.lock` appears untracked at the repository root of `.planning/`.** A GSD runtime artifact (session id + pid), the same class as `.planning/state.json`. Left uncommitted throughout 05-01; nothing in the plan's tests reads it. | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 05/deferred-items.md: Found during 05-04 - **`internal/measured/model.go`'s package doc still says "nothing here performs I/O".** It has been false since 05-03 (whose `config.go` calls `os.ReadFile` and whose `runner.go` spawns processes) and is false again for `loc.go`, which runs `git cat-file --batch` and reads a commit's blobs through it. The sentence was written when the package held only value types. Not fixed here: `model.go` is not in 05-04's `files_modified` set and the divergence predates this plan. The doc's other claim — "nothing here is imported by internal/gsd" — is still true, and is the structural one the package exists for. Worth a one-line correction in whichever plan next touches that file; 05-05 adds the model's measured state and is the natural candidate. | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 05/deferred-items.md: Found during the 05 code review (INFO — no gap plan claims either) - **IN-01 — `internal/measured/loc.go:157`: `hasOverlongLine`'s parameter `cap` shadows the predeclared builtin.** Nothing is wrong today — the function is short and never calls it — and the `>=` boundary is deliberate and documented (`loc.go:143-156`). Not fixed in the gap-closure round: no gap plan touches `loc.go` and the finding is INFO. Cheap fix when that file is next opened: rename the parameter to `limit` at `loc.go:157` and its call sites `:161`, `:163`, `:191`. - **IN-02 — a tracked symlink (mode `120000`) or gitlink (mode `160000`, a submodule) leaves the figure with no record, against `LOCResult`'s own exhaustiveness claim.** `git.HeadTree` yields only `100644`/`100755` and documents that choice; the claim on the other side is `loc.go:208-211` ("Every way a file can fall out of the totals is recorded in the result…") and `loc.go:66-70`, where the four lists are presented as the transparency requirement made structural. A submodule path falls out in a fifth way that appears in none of the four lists, so the measured line's `left out:` clause is not the complete account it reads as. The numbers are right — the impact is transparency only, and 05-VERIFICATION row 22 did not falsify on it. Not fixed in the gap-closure round: no gap plan touches `loc.go` or `head_tree.go`. Cheap fix when either file is next opened: widen the `loc.go:208-211` claim (a symlink or gitlink is not a regular file and is not offered as one — see `git.HeadTree`), or record the omission as a fifth value the way the other four are. | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 05/deferred-items.md: Found during the 05 UI audit (advisory — neither is a gap plan, neither was charged against the phase) - **UA-01 — the build row is the only measured row without the `counted` provenance marker.** `measuredRunRow` composes its prefix as `render.RecapIndent + kind.label() + ": "` (`recap.go:1764`) while the loc and git rows lead with `measuredMarker` (`recap.go:1643-1644`, `recap.go:1719-1720`); frozen as ` build: 3 errors · generic · 2 minutes ago` in `golden-recap-measured-build-80x24.golden:22`. This contradicts `05-06-SUMMARY.md:253` ("the run's own figure carries the same provenance marker"). The impact is the D-17/KPI-06 provenance rule on one of three rows — a reader whose pane cannot show the `Measured` heading meets no marker on the run row. Cheap fix when `recap.go` is next opened: lead the run prefix with `measuredMarker`, or record a decision that the classification's method value supersedes the marker, and regenerate that golden. - **UA-02 — the recap body's viewport soft wrap is character-based, so words break mid-word at every narrow width.** `bubbles/v2@v2.2.1`'s viewport computes line height from cell width and cuts at that column, so the frozen frames carry `Att`/`ention` and `state:`/`2/4` (`golden-recap-measured-45x24.golden:14-16, 21-23`), `unr`/`esolved` at 80 (`golden-recap-measured-80x24.golden:19-20`) and `creat`/`e them` (`golden-recap-empty-80x24.golden:3-4`). Every wrapped prose line — including the shortfall clauses and the failure statements phase 5 added — is read mid-word exactly where the pane is narrowest. Cheap fix when `recap.go` is next opened: word-wrap the published lines with `x/ansi`'s `Wordwrap` at the band width before `recapPublish` hands them to the viewport, re-applied on `WindowSizeMsg`, then regenerate the affected goldens. The recap's decision to wrap rather than pan (D-04) is preserved either way. | acknowledged | 2026-09-18 | v1.0.0 |
| deferred_items | 05/deferred-items.md: Found during the post-gap-closure UI audit (05-11/05-12 re-audit — advisory, no gap plan claims any) - **W-10 — the fold's column ratio is not a floor, so 60–78 cells reads worse than 59.** `columns.go:61-72` splits `(body-gap)*3/5`, which at the low end of the two-column range gives both columns less than the 42-cell git figure (that figure has zero slack even at 80), and collapses prose into a 22–30-cell ribbon — narrower than the stacked frame the pane one cell below renders. The fold is a cliff for a quality the stacked path never had. Cheap fix when `columns.go` is next opened: make the threshold a *floor* the columns must each clear (raise it until the left column fits the widest figure whole), rather than a fixed boundary the ratio then divides. - **W-11 — at 45×24 the fold leaves Attention below the band with no affordance.** Measured+Position+Phases now exactly consume the 45×24 band, so Attention is off-frame with no scrollbar and no footer offset to say so, and `j` carries two invisible roles (walk the cursor / scroll the band). Not a reach defect — the walk gate passes — but a reader cannot tell there is more below. Cheap fix: a footer offset field for the recap root (the log view already has one), or a fold/expand affordance. - **W-12 — folded continuations drop the row's own 2-cell indent.** `columns.go:86-95` continues a wrapped row at the column's left edge instead of under its content, so bullets are ragged (cell 48 against cell 50 at 80 wide). Cheap fix: carry the row's leading indent onto its continuation lines. - **W-13 — the marker replaces the card's left rail, opening the box on a selected run card.** The rail-aware marker (05-11 Task 1 step 4) swaps the leading two cells, which on a card row *is* the rail — so a selected card loses its left border where the cursor sits. No golden freezes a selected run card, so this is unfrozen and easy to regress. Cheap fix: compose the cue marker *beside* the card rather than over it, or freeze the selected frame as a golden. - **W-14 — `measuredMarker`'s doc comment and `05-06-SUMMARY.md:253` still contradict the shipped marker-less run row.** This is UA-01 (above) seen from the audit's side: the divergence itself was accepted by UAT test 7 and recorded by 05-11 as a decision, but the two prose statements that assert the opposite were never corrected. Cheap fix when either file is next opened: update the comment and the summary line to state the accepted divergence. | acknowledged | 2026-09-18 | v1.0.0 |

## Session Continuity

Last session: 2026-09-18T06:32:40.371Z
Stopped at: Milestone v1.0.0 completed and archived
Resume file: —

## Operator Next Steps

- Start the next milestone with /gsd-new-milestone
