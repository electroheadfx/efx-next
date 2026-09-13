---
phase: 01-headless-foundation
verified: 2026-09-13T07:52:44Z
status: human_needed
score: 12/12 must-haves verified
covered_files:
  - .planning/REQUIREMENTS.md
  - .planning/ROADMAP.md
  - .planning/phases/01-headless-foundation/01-01-PLAN.md
  - .planning/phases/01-headless-foundation/01-01-SUMMARY.md
  - .planning/phases/01-headless-foundation/01-02-PLAN.md
  - .planning/phases/01-headless-foundation/01-02-SUMMARY.md
  - .planning/phases/01-headless-foundation/01-03-PLAN.md
  - .planning/phases/01-headless-foundation/01-03-SUMMARY.md
  - .planning/phases/01-headless-foundation/01-04-PLAN.md
  - .planning/phases/01-headless-foundation/01-04-SUMMARY.md
  - .planning/phases/01-headless-foundation/01-05-PLAN.md
  - .planning/phases/01-headless-foundation/01-05-SUMMARY.md
  - .planning/phases/01-headless-foundation/01-REVIEW-FIX.md
  - .planning/phases/01-headless-foundation/01-REVIEW.md
  - cmd/efx-next/main.go
  - go.mod
  - go.sum
  - internal/follow/follow.go
  - internal/follow/follow_test.go
  - internal/git/discover.go
  - internal/git/discover_test.go
  - internal/git/env_test.go
  - internal/git/format.go
  - internal/git/log.go
  - internal/git/log_test.go
  - internal/git/refs.go
  - internal/git/refs_test.go
  - internal/log/model.go
  - internal/log/parse.go
  - internal/log/parse_test.go
  - internal/log/sanitize.go
  - internal/log/sanitize_test.go
  - internal/log/window.go
  - internal/log/window_test.go
  - internal/render/color.go
  - internal/render/json.go
  - internal/render/json_test.go
  - internal/render/text.go
  - internal/render/text_test.go
  - internal/watch/watch.go
  - internal/watch/watch_test.go
  - internal/watch/watchset.go
  - test/cli_contract_test.go
  - test/follow_integration_test.go
  - test/harness_test.go
  - test/hostile_test.go
  - test/readonly_test.go
covered_digest: "v1:sha256:20f12384d960a40b597f939ae76e219d939e5cabb88272ed4a7a519ab1a10b72"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: gaps_found
  previous_score: 11/12
  gaps_closed:
    - "Refs under a namespace directory that already existed when the follower started (or was created while running) refresh too — namespaced branch/tag creation is observed (truth #5 / LOG-02), including the CR-01 delete-and-recreate and CR-02 namespace-created-with-children sequences"
    - "Linked-worktree branch creation refreshes (common-dir refs covered via watch.Roots + git.CommonDir)"
    - "watch.Diagnostics() is surfaced to the user on stderr (and survives the TTY opening repaint)"
    - "Nested-ref regression tests exist and pass (integration + unit), so the blind spot cannot ship green again"
  gaps_remaining: []
  regressions: []
coincidental_reliance_items: []
human_verification:
  - test: "Run `efx-next log --follow` in a real terminal pane (herdr) and commit in another pane"
    expected: "The log repaints exactly once, promptly, with the new commit at the top; no flicker, no cursor artefacts, no drift; only one screen clear per change"
    why_human: "TTY repaint quality (flicker, cursor placement, visual stability) cannot be observed through the NDJSON stream; programmatic pty checks confirm ordering and repaint count only"
---

# Phase 01: Headless Foundation Verification Report

**Phase Goal:** The tool can watch a real repository and expose accurate, bounded commit data headlessly — refreshing on filesystem events with zero polling and never mutating the repository.
**Verified:** 2026-09-13T07:52:44Z
**Status:** human_needed
**Re-verification:** Yes — after gap closure (plans 01-04, 01-05) and the code-review fixes 7a950d6/4f9f160/a52c062/c40ce66/b0a6efb

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | `log` renders a bounded first window (default 100) outside a TTY, never the full history; `--limit`/`--skip` bound and slice the window | ✓ VERIFIED | `--limit 3 --skip 2 --json` on a 5-commit repo → `count:3`, subjects `c3,c2,c1`; `LogArgs` builds `--max-count=(skip+limit)`; unchanged this round |
| 2 | JSON envelope is a stable contract: schemaVersion/head/count/commits[] with all fields, empty slices never null | ✓ VERIFIED | All 32 NDJSON envelopes emitted across the refresh probes parsed as valid JSON with `count == len(commits)`; `parents`/`refs` render `[]` not `null` |
| 3 | Every commit/checkout on the current branch triggers exactly one refresh within ~1 s; working-tree save triggers none; idle CPU ~0 with no polling | ✓ VERIFIED | Probes: commit 0.301 s delta=1; checkout -b 0.281 s delta=1; checkout back 0.330 s delta=1; working-tree save (2 files written, no git command) delta=0; idle 2.5 s delta=0 with `ps time` flat at 0:00.16; pty run shows exactly 1 repaint in 2.5 s idle |
| 4 | Flat branch create/move/delete, tag create/move, and brand-new namespace create each trigger exactly one refresh | ✓ VERIFIED | Probes: `branch flat-one` +1, `tag flat-v1` +1, `branch hot/new` (new namespace) +1; delete paths exercised in the CR-01 sequences (+1 each) |
| 5 | Refs under a namespace directory that already existed when the follower started (or was created while running) refresh too — namespaced branch/tag creation is observed | ✓ VERIFIED | **Gap closed.** `branch feature/two` +1 (0.294 s), `branch feature/three` +1, `tag rel/v2` +1; `branch hot/again` (runtime ns) +1. CR-02: `branch hot2/sub/one` +1 then deeper writes `hot2/sub/two` +1, `hot2/sub/three` +1; remote twin `update-ref refs/remotes/origin/main` +1, `origin/dev` +1, `origin/next` +1. CR-01: pre-existing ns deleted (dir actually removed, verified) → `pre/two` +1 → `pre/three` +1; runtime ns deleted/recreated → `hot/other` +1 → `hot/third` +1. Final envelope refs carried every nested ref. Linked worktree: `branch wt/feature/two` +1, commit +1, stderr empty |
| 6 | `--follow --json` streams NDJSON, one valid object per refresh, with a final `{"error":...}` object on stream failure | ✓ VERIFIED | Every probe line valid NDJSON; `writeStreamError` path present in `cmd/efx-next/main.go`; `TestFollowWatcherDeathIsLoud` passes in the full suite |
| 7 | `git gc --prune=now` and `pack-refs --all` on a quiescent repo never kill or silently stop the watcher | ✓ VERIFIED | Probe: `git gc --prune=now` → 0 refreshes, process alive, subsequent commit +1 (2 lines total, stderr empty); degraded probe runs with fully packed refs |
| 8 | Detached HEAD and unborn HEAD are handled: unborn opens `head:null count:0` and the first commit is observed | ✓ VERIFIED | Probe: unborn follow opens `head:null count:0 commits:[]`, first commit → second envelope with real head and subject `first`; detached scenario covered by `TestFollowDetachedAndUnbornHeadStayAlive` (suite pass) |
| 9 | Real `git fetch` updates (refs/remotes/origin/main) are observed | ✓ VERIFIED | Remote-tracking namespace probes (`refs/remotes/origin/{main,dev,next}` created and updated while following) each produced exactly one refresh; the CR-02 fix specifically covers the first-fetch-in-a-session case |
| 10 | Read-only invariant: no lock files created, no index/ref/`.planning/` modification, works with `GIT_OPTIONAL_LOCKS=0`; single self-contained binary needing only system git | ✓ VERIFIED | Temp repo: `.git/index`/`.git/HEAD` sha256 unchanged after one-shot text+JSON runs; no `*.lock` after one-shot or follow session. Real repo: `.planning/` tree digest byte-identical (`38a13842673544bf…`), HEAD/index unchanged, no locks. `CGO_ENABLED=0` build ok, runs under `env -i PATH=/usr/bin:/bin HOME=/tmp`; `go vet ./...` clean |
| 11 | Hostile commit messages/branch names cannot inject terminal escapes | ✓ VERIFIED | Probe commit with CSI/OSC in subject: `--color=never` output has 0 control bytes below 0x20 (excl. TAB/NL/CR), 0 C1/DEL bytes |
| 12 | CLI contract: `--follow` without `--json` outside a TTY exits 1 naming `--json`; bad `--limit`/`--skip` exit 1; outside a repo exits 1 | ✓ VERIFIED | Live: `--limit 0` rc=1; `--skip -1` rc=1; `--follow` in a pipe rc=1 with `--json` named; non-repo dir rc=1 |

**Score:** 12/12 truths verified (0 present, behavior-unverified; 1 gap closed)

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `internal/watch/watchset.go` | Nested-namespace discovery, `NamespaceDir` guard, `NamespaceDescendants` bounded runtime walk, two-root `Roots` | ✓ VERIFIED | Read in full; `NamespaceDescendants` reuses `walkNamespaces`/`unsafeWatchPath`/`maxNamespaceDepth`, so runtime coverage cannot drift from build-time coverage; exercised live |
| `internal/watch/watch.go` | `Register` namespace loop (Lstat+IsDir, WR-02), `WatchDir` always-Add + descendant coverage (CR-01/CR-02), benign vanished-path Add (WR-01) | ✓ VERIFIED | No in-memory idempotence shortcut remains; `addNamespaceDir` maps ENOENT→nil; probes confirm recreated/descendant namespaces are re-covered |
| `internal/follow/follow.go` | `Create` → `WatchDir` coverage branch, `Diagnostics()`, exactly-one-timer debounce, fingerprint gate | ✓ VERIFIED | Read in full; only timer is `time.NewTimer(0)` then event-armed `Reset`; live probes show one envelope per change |
| `cmd/efx-next/main.go` | `--follow` wiring, `CommonDir` roots, diagnostics on stderr after the opening TTY repaint (WR-03) | ✓ VERIFIED | pty probe: clear-screen at byte 0, diagnostic at byte 123, exactly 1 repaint in 2.5 s |
| `internal/git/discover.go` | `CommonDir()` via `git rev-parse --git-common-dir`, absolutised | ✓ VERIFIED | Worktree probe: branch create and commit in a linked worktree each refresh exactly once |
| `test/follow_integration_test.go` | Nested-ref regression tests (pre-existing, runtime, recreated, children-in-one-command, worktree) | ✓ VERIFIED | 7 subtests incl. `recreated-namespace`, `recreated-runtime-namespace`, `branch-namespace`, `remote-tracking-namespace`; whole `test` package passes (63.7 s) |
| `internal/log/parse.go` | Two-stage parse with sanitization | ⚠️ PARTIAL (carried) | WR-01/WR-02/WR-03 from the previous verification remain: graph alphabet omits `-`/`.`, subject-only 0x1F rejoin, dates bypass sanitize. Data-quality warnings only; 0 ESC bytes observed |
| `internal/render/{json,text,color}.go` | Envelope, text rows, profile | ✓ VERIFIED (carried) | Envelopes valid in every probe; hostile bytes suppressed |
| `go.mod` / `go.sum` | fsnotify + x/term only; no Phase 2+ module; no cgo fallback | ✓ VERIFIED | `go.mod` lists fsnotify v1.10.1, x/term v0.31.0, x/sys v0.32.0 (indirect); no bubbletea/lipgloss/bubbles/glamour/goldmark/yaml/gocloc/chroma in go.mod, go.sum, or any import |

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| kernel `Create` event | `follow.onEvent` | `ev.Op.Has(fsnotify.Create) && Set.NamespaceDir(ev.Name)` | ✓ WIRED | Live: writes below a namespace created in the same git command refresh (CR-02 sequence) |
| `follow.onEvent` | `watch.WatchDir` → `raw.Add` + `NamespaceDescendants` | coverage branch | ✓ WIRED | Live: recreated namespaces are re-covered (CR-01 sequence, both declared and runtime namespaces) |
| `git rev-parse --git-common-dir` | `git.CommonDir` → `watch.Roots` → watch literals | `runFollow` resolves once for `--follow` | ✓ WIRED | Live linked-worktree probe: shared-dir ref writes observed |
| `Follower.Diagnostics()` | `runFollow` stderr | JSON: before stream; TTY: from emit wrapper after first repaint | ✓ WIRED | Degraded repo (refs/heads absent) → stderr names the missing directory; pty ordering confirmed |
| `internal/follow` | `internal/git` | `extractWindow` → `GuardedExtract` on timer tick | ✓ WIRED | Refreshed envelopes carry post-event refs (verified in final envelope) |
| events channel + errors channel | `Run` select loop | both drained incl. `ErrEventOverflow` → refresh-now | ✓ WIRED | Read in full; no Events-only drain path |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| --- | --- | --- | --- | --- |
| `cmd/efx-next/main.go` | one-shot `Window` | `internal/git.Extract` → `git log` | Yes — bounded window of real commits | ✓ FLOWING |
| `internal/follow` | refresh `Window` | timer tick → `GuardedExtract` → `git log` | Yes — final probe envelope carried all nested refs (`feature/two`, `rel/v2`, `origin/next`, `hot2/sub/three`, …) | ✓ FLOWING |
| `internal/render/json.go` | `Envelope.commits` | parsed Window | Yes — 32/32 parsed envelopes valid with real subjects/refs | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Static build gate + vet | `CGO_ENABLED=0 go build ./cmd/efx-next`; `go vet ./...` | both clean | ✓ PASS |
| Refresh contract (31 change operations) | built binary `log --follow --json`, temp repo, NDJSON line counting | every commit/checkout/branch/tag/flat/namespaced/remote/recreated write: exactly 1 envelope, 0.266–0.330 s | ✓ PASS |
| CR-02 sequence (namespace+children in one command) | `git branch hot2/sub/one` then `hot2/sub/two`, `hot2/sub/three` | 1 envelope each (was 0 after the first write before 4f9f160) | ✓ PASS |
| CR-01 sequence (namespace deleted and recreated) | `git branch -D pre/one` (dir removed, confirmed) then `pre/two`, `pre/three`; runtime `hot/*` twin | 1 envelope each (was 0 before 7a950d6) | ✓ PASS |
| Working-tree save | write tracked + untracked file, no git command | delta=0 | ✓ PASS |
| Idle / zero polling | 2.5 s idle; `ps -o time=` before/after; pty repaint count | delta=0, CPU flat 0:00.16→0:00.16, 1 repaint only | ✓ PASS |
| Linked worktree | follower in `git worktree` checkout | nested branch +1, commit +1, stderr empty | ✓ PASS |
| Degraded watch set visibility | `pack-refs --all` + remove `refs/heads`, follower | stream opens; stderr `watch diagnostic: required watch directory …/refs/heads is absent` | ✓ PASS |
| Read-only | index/HEAD sha256, `*.lock` walk, `.planning/` tree digest around one-shot and follow runs | all unchanged; no locks | ✓ PASS |
| gc / unborn / hostile / CLI edges | `git gc --prune=now`; unborn follow; CSI/OSC subject; invalid flags | gc 0 refreshes then commit +1; unborn `head:null` then first commit +1; 0 escape/C1 bytes; all bad invocations rc=1 | ✓ PASS |
| Full test suite (single run) | `go test ./... -count=1 -timeout 300s` | all 6 packages pass (`test` 63.7 s) | ✓ PASS |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist in this repository and no PLAN declares a probe path — section not applicable. All probes above were ad-hoc harnesses written for this verification (in `/tmp`, not committed).

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| CLI-02 | 01-01, 01-03 | Scriptable subcommands with text/JSON usable outside a TTY | ✓ SATISFIED | Bounded/windowed JSON and text verified live; CLI exit contract verified |
| CLI-03 | 01-03 | Single self-contained binary, no runtime dep beyond system git | ✓ SATISFIED | `CGO_ENABLED=0` build runs under `env -i PATH=/usr/bin:/bin` |
| LOG-01 | 01-01 | Commit graph on launch from a bounded first window | ✓ SATISFIED | Window bound and slice verified live; field-level accuracy verified in the previous round (parse warnings remain WARNING-level) |
| LOG-02 | 01-02, 01-04, 01-05 | Refresh within ~1 s of commit/checkout/branch change, zero polling, one redraw | ✓ SATISFIED | 31/31 change operations exactly one envelope; both review-reproduced stall sequences now refresh; zero-polling verified in code and by idle CPU/repaint count |
| ROBUST-03 | 01-01, 01-03 | Untrusted content sanitized at parse boundaries | ✓ SATISFIED | Hostile subject emits 0 control/C1 bytes in every probed mode |
| ROBUST-04 | 01-01, 01-02, 01-03 | Strictly read-only toward repo and `.planning/` | ✓ SATISFIED | index/HEAD lock-free and byte-identical; `.planning/` digest unchanged; `GIT_OPTIONAL_LOCKS=0` single exec env |

No orphaned phase-1 requirement IDs: all six map to plans (01-01: CLI-02/LOG-01/ROBUST-03/ROBUST-04; 01-02: LOG-02/ROBUST-04; 01-03: CLI-02/CLI-03/ROBUST-03/ROBUST-04; 01-04/01-05: LOG-02).

**Bookkeeping note:** `.planning/REQUIREMENTS.md` traceability still labels CLI-02, CLI-03, LOG-01, ROBUST-03, ROBUST-04 as "Gaps Found" from the earlier revert, and LOG-02 as "Complete". Evidence in this report re-verifies all six; the stale labels are a documentation update for the orchestrator, not a gap.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| --- | --- | --- | --- | --- |
| `internal/log/parse.go` | 15 | `graphAlphabet` omits `-` and `.` (carried WR-01) | ⚠️ Warning | Wide octopus rows lose `graphPrefix` (presentation only) |
| `internal/log/parse.go` | 55–61 | `0x1F` rejoin assumes only subject is free-form (carried WR-02) | ⚠️ Warning | A hostile author name containing the separator could shift fields |
| `internal/log/parse.go` | 76–77 | Dates emitted unsanitized (carried WR-03) | ⚠️ Warning | Malformed dates pass through; measured 0 ESC bytes |
| `internal/watch/watch.go` | 123–128 | EMFILE/ENOSPC classification duplicated inline (review IN-02, out of fix scope) | ℹ️ Info | Future drift between classifier call sites on the namespace path only |
| `internal/log/parse.go` | 168–172 region | `Chmod` bit-stripping (fixed in 01-04) | — | No longer an anti-pattern; verified live |

No `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` markers in any file modified by this phase. No stub artifacts: every function in the re-verified path has a production caller (`WatchDir` ← `onEvent`; `NamespaceDescendants` ← `WatchDir`; `CommonDir` ← `runFollow`; `Diagnostics` ← `runFollow`).

### Human Verification Required

1. **TTY repaint quality**

**Test:** Run `efx-next log --follow` in a real terminal pane (herdr) and, in another pane, commit, create a branch, and delete+recreate a namespaced branch.
**Expected:** Each change repaints exactly once, promptly, with the new state at the top; no flicker, no cursor artefacts, no duplicated frames; a degraded watch diagnostic stays visible after the opening paint.
**Why human:** Flicker/cursor/visual stability cannot be observed from NDJSON; the programmatic pty checks (which passed: clear-screen at byte 0, diagnostic after the frame, exactly one repaint per change and during idle) confirm ordering and count only.

### Gaps Summary

No gaps remain. The single blocker from the previous verification — namespaced refs under pre-existing (or runtime-created) namespace directories producing zero refreshes — is closed and independently re-proven end-to-end against the built binary, including the two sequences the code review proved were still broken after plan 01-04: a namespace created together with its children in one command (CR-02, fixed 4f9f160) and a namespace deleted and later recreated (CR-01, fixed 7a950d6). 31 of 31 change operations produced exactly one envelope (0.266–0.330 s), the working-tree save and idle periods produced none, and the linked-worktree gap is closed (01-05). All other phase truths were regression-checked and still hold. The only outstanding item is the inherently visual TTY repaint quality, which needs human eyes in a real pane.

---

_Verified: 2026-09-13T07:52:44Z_
_Verifier: Claude (gsd-verifier)_
