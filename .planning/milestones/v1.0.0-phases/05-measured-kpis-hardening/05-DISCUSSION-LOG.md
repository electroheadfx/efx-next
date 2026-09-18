# Phase 5: Measured KPIs & Hardening - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-09-15
**Phase:** 5-Measured KPIs & Hardening
**Areas discussed:** Build/test command config, Error classification, Git-state refresh, Measured reach & LOC

---

## Build/test command config

### Where does the config live?

| Option | Description | Selected |
|--------|-------------|----------|
| .efx-next.json (root) | stdlib encoding/json, zero new deps, offline-safe | |
| .efx-next.yaml (root) | go.yaml.in/yaml/v3 already a direct dep | ✓ |
| Inside .planning/ | lives with the GSD artifacts, but .planning/ is GSD's domain and a non-GSD repo has nowhere | |

**User's choice:** `.efx-next.yaml` at the repository root
**Notes:** No new dependency needed — yaml.v3 is already in go.mod.

### One command or named commands?

| Option | Description | Selected |
|--------|-------------|----------|
| Named: build + test | argv each, one key each, one line each | ✓ |
| Single command | strict KPI-05 minimum, one key, one line | |
| Sequential list | several commands on one key, sum counted, stop at first failure | |

**User's choice:** Named commands `build:` and `test:`
**Notes:** KPI-05's no-shell argv rule makes a single entry unable to chain build+test.

### Behaviour without config

| Option | Description | Selected |
|--------|-------------|----------|
| Inert keys + silent help | bindings do not exist at all | ✓ |
| Inert + guidance line | a "not configured" line in the Measured section | |
| Active key + message | declared key, "not configured" in the state zone | |

**User's choice:** Inert keys + silent help

### Timeout

| Option | Description | Selected |
|--------|-------------|----------|
| Default 120s + timeout: key | sensible default, per-project override | ✓ |
| Constant 120s | not configurable (Phase 1 debounce precedent) | |
| Default 300s + timeout: key | more permissive default | |

**User's choice:** Default 120 s with an optional `timeout:` key

---

## Error classification

### Counting rule

| Option | Description | Selected |
|--------|-------------|----------|
| Generic + regex override | default diagnostic-line rule, `error_pattern:` for the rest | ✓ |
| Declared kind (go/rust/...) | built-in per-language parsers in the binary | |
| Regex mandatory | no default, the project must declare the pattern | |

**User's choice:** Generic default + optional `error_pattern:` override
**Notes:** A language table in the binary was rejected against the maintainability constraint.

### Captured output

| Option | Description | Selected |
|--------|-------------|----------|
| Count + dedicated page | keep the first N error lines, Enter opens a full-screen page | ✓ |
| Count only | read, count, discard | |
| Count + modal overlay | keep the lines, show them over the view | |

**User's choice:** Count + dedicated page

### Staleness of a result

| Option | Description | Selected |
|--------|-------------|----------|
| Git event + age | HEAD fingerprint invalidation plus the timestamp | ✓ |
| Age only | the last-run timestamp is the whole staleness story | |
| Working tree included | uncommitted edits also invalidate | |

**User's choice:** Git event (Phase 1 HEAD fingerprint) + age

### Method visibility

| Option | Description | Selected |
|--------|-------------|----------|
| On the measured line | `test: 3 errors · generic · 2m ago` | ✓ |
| On the dedicated page | the line stays short, the method is one Enter away | |
| On the line only when non-default | show `(regex)` only when a custom pattern counted | |

**User's choice:** On the measured line

---

## Git-state refresh

### Refresh triggers

| Option | Description | Selected |
|--------|-------------|----------|
| Git events + entry + r | HEAD fingerprint and watched index churn, plus recap entry and the manual key | ✓ |
| + bounded working-tree watch | live on every file save, one fd per watched directory | |
| Git events + r only | no refresh on view entry | |

**User's choice:** Git events + recap entry + `r`; no working-tree watcher

### Counting semantics

| Option | Description | Selected |
|--------|-------------|----------|
| Modified = diff vs HEAD | staged ∪ unstaged deduped by path; untracked = `??` entries (dir = 1) | ✓ |
| Raw porcelain buckets | index/worktree/untracked exposed separately | |
| Real files everywhere | `--untracked-files=all` | |

**User's choice:** Modified = diff vs HEAD; untracked = `??` entries; conflicts = the unmerged set

### Conflicts treatment

| Option | Description | Selected |
|--------|-------------|----------|
| Loud when > 0 | error register as soon as one conflict exists | ✓ |
| Normal register | all three counters look alike always | |
| Raised into Attention | a conflict becomes an Attention entry | |

**User's choice:** Loud when > 0 (quiet at zero)

---

## Measured reach & LOC

### Do measured values reach the headless surfaces?

| Option | Description | Selected |
|--------|-------------|----------|
| Dashboard only | `recap --json` and the mirror stay pure .planning/ reads | ✓ |
| Dashboard + additive JSON | the envelope grows a measured section | |
| Everywhere (JSON + mirror) | one grammar on every surface | |

**User's choice:** Dashboard only

### LOC source

| Option | Description | Selected |
|--------|-------------|----------|
| HEAD blobs | `git cat-file --batch` over `git ls-files`; coherent with the HEAD-sha cache | ✓ |
| Working tree | read tracked files from disk | |

**User's choice:** HEAD blobs

### LOC granularity and engine

| Option | Description | Selected |
|--------|-------------|----------|
| gocloc + 3-column split | code/comments/blanks via AnalyzeReader; one new dependency | ✓ |
| gocloc single figure | code lines only, short line | |
| Hand-rolled total lines | zero dependency, no comment awareness | |

**User's choice:** gocloc v0.7.0 with the code/comment/blank split
**Notes:** Verified during discussion that gocloc exposes `AnalyzeReader(io.Reader)`, so HEAD blobs can be analyzed in memory without touching the working tree.

### LOC exclusions

| Option | Description | Selected |
|--------|-------------|----------|
| Defaults + content marker | path/suffix defaults + `@generated` markers + `exclude:` key | ✓ |
| Paths and suffixes only | no content semantics | |
| Everything in YAML | no defaults at all | |

**User's choice:** Built-in path/suffix defaults + content-marker detection + optional `exclude:` key

---

## Claude's Discretion

- Key letters for `build`/`test`, their hint-ladder and help-overlay placement; measured-line wording, ordering and widths.
- The retained-output bound N; the generic rule's pattern set beyond the two named shapes; the dedup predicate.
- The provenance/staleness marker vocabulary and the conflict register's styling.
- Config-load mechanics (when the YAML is read, how a change is noticed), argv shape validation, timeout parse format.
- Soak verification mechanics (instrumented Go test vs scripted UAT) and pass thresholds.
- The guard, if any, for a slow `git status` on very large repositories.
- Eager vs lazy scheduling of the LOC computation (off the UI thread either way).
- The measured section's exact heading and whether repo-global measured values repeat on phase/plan levels.

## Deferred Ideas

- **Test / file coverage KPI** (`1,248 / 1,248 files` card): Phase 4 parked it as a Phase-5 candidate or v2; no current requirement owns it, and it was not folded into this phase.
- A working-tree watcher (raised and rejected under Git-state refresh) must not re-enter through the ROBUST-02 hardening work.
