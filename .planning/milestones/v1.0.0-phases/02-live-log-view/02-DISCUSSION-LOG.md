# Phase 2: Live Log View - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-09-13
**Phase:** 2-Live Log View
**Areas discussed:** Cursor & scrolling model, Search & filter UX, Deep paging & live refresh, Failure & refresh states

---

## Cursor & scrolling model

### Should the cursor land on every rendered row, or only on commits?

| Option | Description | Selected |
|--------|-------------|----------|
| Commits only | j/k hop over raccord rows; selection always rests on a commit; raccords render dimmed, non-selectable | ✓ |
| Every rendered row | Cursor steps row by row, including '| |' plumbing; actions need a "nearest commit above" rule | |

**User's choice:** Commits only
**Notes:** Selection model feeds copy (LOG-11), HEAD-jump and all actions; raccords stay rendered for graph continuity.

### While at the top and new commits arrive: follow automatically, or always freeze?

| Option | Description | Selected |
|--------|-------------|----------|
| Follow at top, freeze when scrolled | Tail-style at rest (cursor holds its commit); freeze + counter once the user scrolls away | ✓ |
| Always freeze, join via counter | Strictest reading of "never move the view"; resting view never automatically current | |

**User's choice:** Follow at top, freeze when scrolled

### What should 'N new commits' count?

| Option | Description | Selected |
|--------|-------------|----------|
| Every new commit in the window | Mirrors exactly the rows the `--all` window gains (branch, tag, remote-tracking) | ✓ |
| Only current branch | Quieter; costs an ancestry walk, diverges from what the window shows | |
| Only HEAD movement | Strictest; a fetch visibly changing the log would show rows with no counter | |

**User's choice:** Every new commit in the window

---

## Search & filter UX

### Should a search run on Enter, or live as-you-type?

| Option | Description | Selected |
|--------|-------------|----------|
| Enter-to-run | `/` prompt; Enter runs one git traversal; spinner on deep searches; results never churn mid-typing | ✓ |
| Live as-you-type | Debounced narrowing; fork per pause; view mutates while read | |

**User's choice:** Enter-to-run

### How should the user choose between message, author and path scopes?

| Option | Description | Selected |
|--------|-------------|----------|
| Prefix syntax in one prompt | Plain text = subject; `author:foo`, `path:bar`; combinable | ✓ |
| One key per scope | `/` message, `a` author, `p` path; no combining | |
| Tab-cycle scope toggle | Visible chip; one scope at a time | |

**User's choice:** Prefix syntax in one prompt

### While a filter is active: live lens on the log, or frozen snapshot?

| Option | Description | Selected |
|--------|-------------|----------|
| Live filtered log | Query stays applied; refreshes re-run it; same anchoring/counter rules; Esc clears | ✓ |
| Snapshot results view | Query runs once; results frozen; second mode to reason about | |

**User's choice:** Live filtered log

---

## Deep paging & live refresh

### How should paging past the loaded window start?

| Option | Description | Selected |
|--------|-------------|----------|
| Auto-load at the bottom edge | Next page loads when the cursor reaches the last loaded commit; one load in flight | ✓ |
| Explicit load key | Key loads the next page; reading stays fork-free unless asked | |

**User's choice:** Auto-load at the bottom edge
**Notes:** The user also asked to verify charm's pagination defaults (←/→ for pages). Verification against `charm.land/bubbles/v2@v2.2.1` source confirmed the defaults but found the `paginator` component is a keystroke+status helper over known-total in-memory slices (unfit for progressive replay-from-root loading) and that its keys collide with the viewport's horizontal-pan keys. Resolved as option B below.

### Page-jump key mapping (after verifying charm defaults)

| Option | Description | Selected |
|--------|-------------|----------|
| A. Charm-literal | Arrows (and h/l) page; horizontal pan moves to h/l only | |
| B. Roadmap-literal | `pgup`/`pgdn`/`space` full page, `ctrl+u`/`ctrl+d` half; arrows + h/l stay horizontal pan — viewport defaults, zero conflicts | ✓ |

**User's choice:** B
**Notes:** No paginator component; the verified charm paginator/list convention (left/right/h/l = page) is deliberately not adopted.

### How many commits should each auto-load fetch? (user override)

| Option | Description | Selected |
|--------|-------------|----------|
| 100 per load | Launch window size (D-08) | |
| 200–500 per load | Fewer pauses, heavier forks | |
| Growing pages (100, ×2) | Logarithmic loads, heavy late forks | |

**User's choice (free text, confirmed):** No fixed size — viewport-derived. Load size computed from the terminal height so the loaded region fills the pane (adjusted for raccord rows); on resize the size recomputes and the view re-extracts to fill the taller window (no key press, loads only more, never discards); reaching the root stops loading; the headless `efx-next log` default (100) is untouched.

### Once you've read deep into history, what stays in memory?

| Option | Description | Selected |
|--------|-------------|----------|
| Keep everything loaded | One growing (skip, limit) region; Phase 1 window model as-is; refresh re-extracts all loaded | ✓ |
| Bounded sliding cache | Flat memory; seam forks; page-cache machinery | |
| Grow, then stop at a cap | Bounded worst case; "why did it stop" friction | |

**User's choice:** Keep everything loaded

---

## Failure & refresh states

### If the watcher dies while the TUI is running, what should happen?

| Option | Description | Selected |
|--------|-------------|----------|
| Degraded banner + keep reading | Persistent banner; loaded history navigable; manual refresh rebuilds the watcher | ✓ |
| Exit like --follow | Loud exit, D-12 style; kills the pane on a transient hiccup | |

**User's choice:** Degraded banner + keep reading

### What should the manual refresh key do when the watcher is healthy?

| Option | Description | Selected |
|--------|-------------|----------|
| Force re-extract + rebuild | Bypasses the fingerprint gate; re-extracts now; rebuilds watcher when degraded; keeps anchor | ✓ |
| Re-arm watcher only | No-op when healthy; key useless exactly when nothing is wrong | |

**User's choice:** Force re-extract + rebuild

### How should the pane communicate its liveness state?

| Option | Description | Selected |
|--------|-------------|----------|
| Quiet by default | Footer = key hints + position counter; abnormal states always loud | ✓ |
| Always-on state chip | Persistent LIVE/FILTERED/DEGRADED chip; permanently eats footer width | |

**User's choice:** Quiet by default

---

## Claude's Discretion

- Key letters beyond the decided set (`g` top / `G` bottom / dedicated HEAD key); LOG-09 ticker interval and relative→absolute date threshold; OSC 52 details (hash form, confirmation toast); compact-tier content below 45 columns; loading indicator style; empty states; help-overlay contents.
- Research/planning discretion: TUI↔follower composition (`EmitFunc` → `tea.Msg`), cursor-position bookkeeping under prepend/append, resize handling details.

## Deferred Ideas

None — discussion stayed within phase scope.
