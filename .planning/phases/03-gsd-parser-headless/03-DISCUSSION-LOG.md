# Phase 3: GSD Parser (Headless) - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-09-14
**Phase:** 3-GSD Parser (Headless)
**Areas discussed:** Recap JSON contract, Tolerance & problems, recap text output, Real-tree corpus, recap target discovery, Derived-flags boundary, Fixture strategy

---

## Recap JSON contract

### How much interpretation should `recap --json` carry versus Phase 4?

| Option | Description | Selected |
|--------|-------------|----------|
| Derived model | JSON carries raw parsed fields AND roadmap-locked derived state (plan status from artifact existence, wave/deps/autonomous, phase completion); Phase 4 renders and adds KPIs only | ✓ |
| Raw mirror only | Faithful disk mirror (frontmatter + artifact-presence booleans); all interpretation in Phase 4's view layer | |
| You decide | Claude picks from PROJECT.md framing and P1 D-07 precedent | |

**User's choice:** Derived model
**Notes:** `recap --json` should headlessly answer "where is this project" — one derivation shared by the TUI and scripts/agents.

### How deep should the JSON decode artifact content?

| Option | Description | Selected |
|--------|-------------|----------|
| Structured decode | Full must_haves (both shapes), VERIFICATION per-truth verdicts + status/score, UAT per-item results, SUMMARY metadata; no raw prose | ✓ |
| Metadata + counts | Frontmatter fields, decoded counts, artifact presence; item-level content stays on disk | |
| You decide | Claude picks | |

**User's choice:** Structured decode
**Notes:** Agents should see what failed and which item is a human checkpoint, not just counts; follows the rich-JSON precedent of `log --json` (P1 D-07).

### How much of STATE.md enters the model?

| Option | Description | Selected |
|--------|-------------|----------|
| Position + actionable | Frontmatter + Current Position + Blockers/Concerns + Pending Todos + resume pointer | ✓ |
| Frontmatter + position only | Counters/status and Current Position block only | |
| You decide | Claude picks | |

**User's choice:** Position + actionable
**Notes:** These sections literally answer "where is this project and what's at risk"; skip Performance Metrics / Accumulated Context prose.

---

## Tolerance & problems

### Where do parse problems surface?

| Option | Description | Selected |
|--------|-------------|----------|
| In the envelope | `problems[]` always present (empty when clean); stderr reserved for fatal errors and usage | ✓ |
| stderr only | stdout stays pure data; diagnostics on stderr (P1 T-04-04 convention) | |
| You decide | Claude picks | |

**User's choice:** In the envelope
**Notes:** Self-describing document — scripts/agents see degradations in-band; Phase 4's stale badge reads the same structured list.

### Should a degraded parse ever exit non-zero?

| Option | Description | Selected |
|--------|-------------|----------|
| Always 0 if it ran | Degradation is data, not failure; exit 1 for rejected flags, outside-repo, unreadable .planning/ only | ✓ |
| Fail on empty result | Exit 1 when no phases found | |
| You decide | Claude picks | |

**User's choice:** Always 0 if it ran
**Notes:** Keeps scripts stable through mid-write flashes; mirrors log's unborn-HEAD precedent (D-09).

### Policy for values outside the known vocabulary?

| Option | Description | Selected |
|--------|-------------|----------|
| Preserve + flag | Raw value kept; low-severity problem entry names the unknown vocabulary; structural damage keeps higher severity | ✓ |
| Preserve + normalize | Map to nearest known bucket, raw kept alongside, no problem entry | |
| Preserve silently | Raw passes through; problems only for structural malformation | |
| You decide | Claude picks | |

**User's choice:** Preserve + flag
**Notes:** Lossless and self-describing; severities keep vocab drift from drowning real damage.

---

## recap text output

### Does Phase 3 ship a human-readable text output beside `--json`?

| Option | Description | Selected |
|--------|-------------|----------|
| Text mirror now | Bare `efx-next recap` prints text; fulfills CLI-02's plain-text clause; usable pane primitive before Phase 4 | ✓ |
| JSON-only in Phase 3 | Phase stays strictly the parse engine; bare `recap` refuses with pointer to --json | |
| You decide | Claude picks | |

**User's choice:** Text mirror now

### What shape should the text take?

| Option | Description | Selected |
|--------|-------------|----------|
| Compact glyph listing | Header + one line per phase + attention footer; dense, lg1-flavored | |
| Sectioned report | Position / Phases / Attention sections with bullet detail | ✓ |
| You decide | Claude picks | |

**User's choice:** Sectioned report (see the mockup in CONTEXT.md Specifics)

### Plans section granularity?

| Option | Description | Selected |
|--------|-------------|----------|
| Phase lines only | One line per phase; per-plan detail is Phase 4's drill-down | ✓ |
| Expand current phase | Current phase's plans listed in wave order | |
| You decide | Claude picks | |

**User's choice:** Phase lines only

---

## Real-tree corpus

### Which `.planning/` trees to sample and validate against?

| Option | Description | Selected |
|--------|-------------|----------|
| Criterion set + diverse vintages | This repo + efx-mux + 2–3 others with distinct GSD vintages, sampled read-only in research | ✓ |
| Criterion set only | Exactly this repo + efx-mux (criterion 4) | |
| Everything with a .planning/ | All 8 local trees including the zero-phase degenerates | |
| You decide | Claude picks | |

**User's choice:** Criterion set + diverse vintages
**Notes:** Candidates named: efx-motion-editor, efx-kanba, yt-analyzer, efx-paint-rust.

---

## recap target discovery

### Where does `recap` look for `.planning/`?

| Option | Description | Selected |
|--------|-------------|----------|
| Repo root via git | Same discovery as log/tui; subdir-safe; outside-repo exits 1 | ✓ |
| Walk up for .planning | Independent ascent to nearest `.planning/`; works outside git | |
| cwd only | Read `./.planning` exactly | |
| You decide | Claude picks | |

**User's choice:** Repo root via git
**Notes:** One discovery rule for the whole tool; Phase 4's TUI already discovers the same root.

---

## Derived-flags boundary

### Where is the line between 'derived model' and 'Phase 4 adds KPIs'?

| Option | Description | Selected |
|--------|-------------|----------|
| Counts in the model | Per-entity flags AND per-phase/project count roll-ups (human checkpoints, verification failures, blocked UAT); progress precedence stays Phase 4 | ✓ |
| Local flags only | Per-artifact booleans only; all aggregates in Phase 4 | |
| You decide | Claude picks | |

**User's choice:** Counts in the model
**Notes:** The counts have a single source, so no precedence is at stake; KPI-01's two-source progress precedence remains Phase 4's.

---

## Fixture strategy

### What gets committed to testdata/?

| Option | Description | Selected |
|--------|-------------|----------|
| Hybrid: snapshots + synthesized | Trimmed real snapshots of the two criterion trees + synthesized torn/decimal/must_haves/hostile fixtures | ✓ |
| Snapshots only | Trimmed real trees only; torn states untestable | |
| Synthesized only | Handcrafted minimal fixtures; no real-artifact guarantee | |
| You decide | Claude picks | |

**User's choice:** Hybrid: snapshots + synthesized
**Notes:** ROADMAP's premise — rules locked against real artifacts — keeps snapshots mandatory; torn/partial states can only be synthesized.

---

## Claude's Discretion

Deferred to Claude (recorded in CONTEXT.md): envelope key names/nesting and schema-version value; progress precedence rule (Phase 4); no `--path` flag in v1; snapshot trim rules; problem-record fields and severity naming; torn-read handling mechanics; empty-state text; parse architecture (goldmark vs line-based); package naming; exact JSON field names for flags/counts.

## Deferred Ideas

None — discussion stayed within phase scope.
