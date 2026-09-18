# Project Retrospective

*A living document updated after each milestone. Lessons feed forward into future planning.*

## Milestone: v1.0.0 — MVP

**Shipped:** 2026-09-18
**Phases:** 5 | **Plans:** 34 | **Sessions:** ~30 (estimated from plan + quick execution count)

### What Was Built
- A scriptable, strictly read-only `efx-next log` (`--json` + text mirror) over git's own graph, driven by a bounded, directory-only fsnotify watch set: exactly one refresh per observable change, zero timer polling.
- The live Log TUI: commit cursor/paging over the full history, pinned gutter with ANSI-aware horizontal pan down to 24×4, freeze + `+N new`, a live filter lens, OSC 52 hash copy, terminal restore on quit/crash.
- The deterministic `.planning/` parser: `efx-next recap` publishes one JSON envelope and a sectioned text mirror, tolerant of every damage class, walk contained and proven offline.
- The live recap dashboard: waves → phases → plans drill-down, a debounced `.planning/` watcher with keep-last-good, derived progress/attention KPIs with divergence diagnostics.
- Measured KPIs with provenance: LOC from git blobs (cached by commit), git state, and an on-demand build/test command from `.efx-next.yaml` (timeout + process-group kill), plus soak/leak and read-only proofs.

### What Worked
- Headless-first sequencing: the two dangerous unknowns (kqueue watcher semantics, reading `.planning/` mid-write) were retired behind CLI-only surfaces before any UI existed — 5 phases landed in 6 days with no UI-debugging detours.
- Real-tree fixtures: the parser was designed against this repository and the efx-mux predecessor, and every damage class drives `recap` end to end as an executable assertion.
- The golden-frame harness made narrow-pane behavior a regression surface (tier ladder frozen at 80/60/45/24), which kept three polish rounds cheap.
- Quick tasks as the polish channel: three UI design rounds and targeted fixes, each atomic and independently verified.

### What Was Inefficient
- Verification-freshness churn: every later write to covered files (`ROADMAP.md`/`REQUIREMENTS.md`) stales all five `VERIFICATION.md` fingerprints, so the close needed an explicit override and a post-close repair pass.
- Load-sensitive fsnotify test deadlines (3 s / 1 s) flaked under full-suite load in four different phases; each occurrence was recorded as scope-boundary debt and none was fixed — repeated recording cost more than the fix would have.
- The recap surfaces were re-cut three times by polish quicks (root split, plan-page bands); a design pass following phase 5's first UAT read would have compressed those rounds.
- One phase-2 SUMMARY keeps genuinely unparseable frontmatter, so live-tree runs publish a high-severity `malformed-frontmatter` by design (deliberate, to protect a coverage fingerprint).

### Patterns Established
- Derive once in `internal/gsd`; publish twice (JSON envelope + text mirror) and render a third time — presenters derive nothing, and the envelope grows by insertion only.
- Provenance is structural: `counted` markers, ages, methods, and `left out:` statements rendered as the transparency requirement.
- Read-only proven on state, not intent (lock walks, index/HEAD before-after, recursive digest).
- Loud over silent: a failed watcher extension is watcher death; a failed registration is announced before the first stdout line.
- Decisions land in PROJECT.md's Key Decisions with an outcome marker at each phase transition.

### Key Lessons
1. Sequence the dangerous unknowns headlessly first — nothing beats debugging watcher semantics where no TUI can hide the failure.
2. A freshness check over churning files will go stale by design; repair fingerprints last, after every writer stops.
3. Fix load-sensitive test deadlines at first flake; recording them across phases is pure interest paid on debt.
4. Budget a design round after the first real UAT read — G-05-1 moved Measured to the headline and reshaped the root.
5. Executor scope boundaries work: deferred items arrived with file:line and cheap-fix notes, which made the close's acknowledge pass fast and honest.

### Cost Observations
- Model mix: not tracked in-repo
- Sessions: ~30 (estimated)
- Notable: 34 plans + 9 quick tasks in 6 days; debt concentrated in narrow-width polish and load-sensitive timing windows, not in correctness.

---

## Cross-Milestone Trends

### Process Evolution

| Milestone | Sessions | Phases | Key Change |
|-----------|----------|--------|------------|
| v1.0.0 | ~30 | 5 | Headless-first sequencing; quick tasks as the polish channel; phase branching |

### Cumulative Quality

| Milestone | Tests | Coverage | Zero-Dep Additions |
|-----------|-------|----------|-------------------|
| v1.0.0 | 385 test functions | — | — |

### Top Lessons (Verified Across Milestones)

1. Sequence dangerous unknowns headlessly before any UI.
2. Provenance and tolerance are testable contracts, not aspirations.
