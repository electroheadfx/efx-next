---
phase: 01-headless-foundation
verified: 2026-09-13T14:42:33Z
status: passed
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
  - .planning/phases/01-headless-foundation/01-CONTEXT.md
  - .planning/phases/01-headless-foundation/01-RESEARCH.md
  - .planning/phases/01-headless-foundation/01-REVIEW-FIX.md
  - .planning/phases/01-headless-foundation/01-REVIEW.md
  - .planning/phases/01-headless-foundation/01-UAT.md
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
covered_digest: "v1:sha256:80cd59a09a9c625b914f7e472af6bc55b7bd33a5cc2085a7c0f105dfd07bff2a"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: human_needed
  previous_score: 12/12
  gaps_closed: []
  gaps_remaining: []
  regressions: []
coincidental_reliance_items: []
advisory: []
human_verification: []
---

# Phase 01: Headless Foundation Verification Report

**Phase Goal:** The tool can watch a real repository and expose accurate, bounded commit data headlessly — refreshing on filesystem events with zero polling and never mutating the repository.
**Verified:** 2026-09-13T14:42:33Z
**Status:** passed
**Re-verification:** Yes — fresh re-derivation over the current artifacts (HEAD `01ea2da`). The code and behaviour are unchanged since the previous pass; the two inputs that changed are documentation-metadata only: the `coverage:` blocks of 01-02/01-03-SUMMARY.md were rewritten into a classifier-valid shape, and 01-UAT.md was completed (17/17). Because those two summaries are covered files, the previous digest went stale; this report re-derives its evidence from the binary and re-attests the digest.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | `log` renders a bounded first window (default 100) outside a TTY, never the full history; `--limit`/`--skip` bound and slice the window, and page boundaries keep graph continuity (replay-from-root) | ✓ VERIFIED | Re-run live: purpose-built 150-commit repo → `count=100`, subjects `c150…c51`; `--skip 140 --limit 20` → `count=10`, `c10…c1`. On a repo with a real branch+merge topology, a deep page's `graphPrefix` values are byte-identical to the same commits in the full window (`'| * '`, `'* | '`, `'* | '`). `git.LogArgs` builds `--max-count=(skip+limit)` and never passes `--skip`; `log.Slice` windows parsed commits, so raccord rows are never counted |
| 2 | JSON envelope is a stable contract: `schemaVersion`/`head`/`count`/`commits[]` with all declared fields, and empty slices render `[]` never `null` | ✓ VERIFIED | `{"schemaVersion":1,"head":null,"count":0,"commits":[]}` on an unborn repo; `count == len(commits)` in every one-shot and every one of the 21 NDJSON envelopes of the follow probe; `parents`/`refs`/`raccord` are constructed through `nonNil()` (`internal/render/json.go:78`) so they marshal as arrays |
| 3 | Every commit/checkout triggers exactly one refresh within ~1 s; a working-tree save triggers none; idle CPU is ~0 with no polling | ✓ VERIFIED | Live 20-operation follow probe: **every** operation moved the stream by exactly +1 line. Latency 0.612–0.638 s (NDJSON) and 0.356 s (pty TTY). Working-tree save (tracked append + new untracked file, no git command) → delta **0**. Idle 2.5 s → delta 0 with `ps time` flat at 0:00.11→0:00.11. `grep` for `time.NewTicker`/`time.Tick`/`time.After`/`time.Sleep` in non-test code → no matches; the only timer is the event-armed debounce |
| 4 | Flat branch create/move/delete, tag create, and a brand-new namespace create each trigger exactly one refresh | ✓ VERIFIED | `branch flat-one` +1, `tag flat-v1` +1, `branch feature/two` (new ns) +1, `tag rel/v2` (new ns) +1, `branch hot/new` (runtime ns) +1 — each exactly one envelope, no duplicates |
| 5 | Refs under a namespace that already existed, or was created at runtime, refresh too; nested refs are covered at every level; a deleted-then-recreated namespace is re-covered; a linked worktree's shared refs are covered | ✓ VERIFIED | `branch feature/three` +1 (pre-existing ns); `branch hot/again` +1 (runtime ns); `branch hot2/sub/one` +1 then `hot2/sub/two` +1, `hot2/sub/three` +1 (ns+children in one command, CR-02); `update-ref refs/remotes/origin/main` +1, `origin/dev` +1; **CR-01 reproduced live**: `git branch -D feature/one` actually removed `refs/heads/feature` (confirmed on disk), then `pre/one` +1 and `pre/two` +1. Linked worktree: `branch wt/feature/two` +1, commit +1, stderr empty. Final envelope carried every nested ref (`feature-branch`, `hot2/sub/three`, `origin/next`-class refs, …) |
| 6 | `--follow --json` streams NDJSON, one valid object per refresh, with a final `{"error":…}` object on stream failure | ✓ VERIFIED | 21/21 probe lines parsed as standalone JSON objects; `writeStreamError` present at `cmd/efx-next/main.go:284` and reached from `Run`'s error return (`main.go:255–266`), which also exits 1 and writes to stderr; `TestFollowWatcherDeathIsLoud` passes in the full suite |
| 7 | `git gc --prune=now` / packed refs never kill or silently stall the watcher | ✓ VERIFIED | Live: `git gc --prune=now` → **0** refreshes, process still alive, and the very next commit → +1. The gc-invariance is structural: the fingerprint is `sha256(HEAD contents + 0x00 + for-each-ref output)` (`internal/log/window.go:49`), both inputs repack-invariant |
| 8 | Detached HEAD and unborn HEAD are handled: unborn opens `head:null count:0` and the first commit is observed | ✓ VERIFIED | Live unborn follow: opening envelope `head:null count:0 commits:[]`, then the first commit produced a second envelope with a real head and subject `first-unborn`. Live detached: follower opened with `count=2`, survived a new detached commit, still alive |
| 9 | Real remote-tracking updates (`refs/remotes/origin/*`) are observed, including the first fetch of a session | ✓ VERIFIED | Live: `git update-ref refs/remotes/origin/main` +1 and `origin/dev` +1 in a session where the namespace did not pre-exist (`NamespaceDescendants` walk covers the burst); the same case is pinned by `TestFollowNamespaceCreatedWithItsChildrenRefresh/remote-tracking-namespace` |
| 10 | Read-only invariant holds (no locks, no index/ref/`.planning/` writes, `GIT_OPTIONAL_LOCKS=0`) and the deliverable is one self-contained binary needing only system git | ✓ VERIFIED | Temp repo: HEAD sha256 and `.git/index` mtime unchanged after one-shot text + JSON; **0** `*.lock` files after one-shot and after a follow session that also committed. Real repo: recursive `.planning/` digest `732a2cc4…f51be97` byte-identical before/after one-shot text + JSON + a follow session; HEAD unchanged, index mtime unchanged, 0 locks. `CGO_ENABLED=0 go build` clean and the binary runs under `env -i PATH=/usr/bin:/bin HOME=/tmp` (rc=0, valid envelope); `go vet ./...` silent |
| 11 | Hostile commit messages/branch names cannot inject terminal escapes | ✓ VERIFIED | Commit with CSI + OSC-title + OSC-52 + TAB + DEL + C1 in the subject and a branch named `br;$(whoami)`: `--json` and `--color=never` → **0** ESC, **0** C1, **0** DEL bytes; `--color=always` → 20 ESC bytes, all of them SGR, and the SGR-stripped `--color=always` output is **byte-identical** to `--color=never` |
| 12 | CLI contract: `--follow` without `--json` outside a TTY exits 1 naming `--json`; bad `--limit`/`--skip` exit 1; outside a repo exits 1; unborn exits 0 | ✓ VERIFIED | Live: `--limit 0` rc=1, `--limit -5` rc=1, `--skip -1` rc=1 (all rejected before any git spawn, message on stderr); `--follow` into a pipe rc=1 with `--json` named in the message; non-repo dir rc=1; unborn `--json` rc=0 and unborn text rc=0 with 0 bytes of output |

**Score:** 12/12 truths verified (0 present, behavior-unverified; 0 overrides)

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `internal/watch/watchset.go` | Nested-namespace discovery, `NamespaceDir` guard, `NamespaceDescendants` bounded runtime walk, two-root `Roots`, canonicalisation + dedupe | ✓ VERIFIED | Read in full (540 lines). `NamespaceDescendants` reuses `walkNamespaces`/`unsafeWatchPath`/`maxNamespaceDepth` via `namespaceRootDepth`, so runtime coverage cannot drift from build-time coverage; `Build` validates every root before deriving anything (loud typed error, no silent single-root fallback); not a stub, production callers exist (`watch.WatchDir`, `follow.New`) |
| `internal/watch/watch.go` | `Register` namespace loop with Lstat+IsDir (WR-02), `WatchDir` always-Add + descendant coverage (CR-01/CR-02), benign vanished-path mapping (WR-01) | ✓ VERIFIED | Read in full (288 lines). No in-memory idempotence shortcut remains; `addNamespaceDir` maps ENOENT→nil and keeps other errors typed; the duplicated EMFILE/ENOSPC inline check remains at :124 (carried IN-02, Info). Live probes confirm recreated and descendant namespaces are re-covered |
| `internal/follow/follow.go` | `New(Roots)` → `watch.New`+`Register`, `Create` → `WatchDir` coverage branch, `Diagnostics()`, exactly-one-timer debounce, fingerprint gate | ✓ VERIFIED | Read in full (400 lines). The only timer is `newStoppedTimer()` + event-armed `Reset`; `onEvent` strips Chmod bits, extends coverage on namespace `Create`, checks health on registered `Remove`/`Rename`, then arms; `onTick` emits only on a moved fingerprint. Live probes show one envelope per change |
| `cmd/efx-next/main.go` | `--follow` wiring, `CommonDir` roots, diagnostics on stderr after the opening TTY repaint (WR-03), two-valued exit contract | ✓ VERIFIED | Read in full (290 lines). `git.CommonDir` has exactly one production call site (`main.go:227`, inside `runFollow`, after the terminal guard); the TTY emit wrapper writes diagnostics once after the first repaint; the `--follow` text guard keys on `Profile.Terminal`, not `Profile.Enabled` |
| `internal/git/discover.go` | `CommonDir()` via `git rev-parse --git-common-dir`, absolutised; `ErrNotARepo` classification | ✓ VERIFIED | Read in full; `CommonDir` deliberately does not resolve symlinks (watch tier owns canonicalisation); linked-worktree probe refreshes on shared-dir refs |
| `internal/log/{parse,window,sanitize,model}.go` | Sentinel split, %P/%D decode, raccord attach, sanitizer at the parse boundary, double-read guard | ✓ VERIFIED (carried warnings — see Anti-Patterns) | Read in full; every field passes `Sanitize` on entry; `decodeRefs("")`/`decodeParents("")` return `[]` not `[""]`; the three carried data-quality warnings are unchanged and reported below at the same severity |
| `internal/render/{json,text,color}.go` | Envelope, lg1 text mirror, one-shot colour profile | ✓ VERIFIED | Read in full; hostile content renders inert in every probed mode; SGR-stripped `--color=always` is byte-identical to `--color=never` |
| `internal/git/{format,log,refs}.go` | `NewToken`, `LogArgs` bounded tformat argv, `Extract`, `ReadHead`, `RefsList` | ✓ VERIFIED | Read in full; no `%C` placeholder; single shared read-only child env at the single exec site |
| `test/*.go`, `internal/**/*_test.go` | Hostile, CLI-contract, read-only, nested-namespace and worktree end-to-end proofs | ✓ VERIFIED | All present and substantive; the integration package drives the built binary as a subprocess against real temp repos (no git/kqueue mocks); full suite passes in 60.7 s |
| `go.mod` / `go.sum` | fsnotify + x/term only; no Phase 2+ module; no cgo fallback | ✓ VERIFIED | `go list -m all` → `fsnotify v1.10.1`, `x/term v0.31.0`, `x/sys v0.32.0` (indirect) and nothing else; no bubbletea/lipgloss/bubbles/glamour/goldmark/yaml/gocloc/chroma in the module graph or in any import |
| `.planning/REQUIREMENTS.md` / `.planning/ROADMAP.md` | Requirement traceability and the phase contract | ⚠️ STALE LABELS (bookkeeping) | Requirement IDs and roadmap success criteria are intact; the traceability table still labels CLI-02/CLI-03/LOG-01/ROBUST-03/ROBUST-04 "Gaps Found" and LOG-02 "Complete" from the earlier revert. Re-verified live here — see Requirements Coverage. Not a phase gap; an orchestrator documentation update |

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| kernel `Create` event | `follow.onEvent` | `ev.Op.Has(fsnotify.Create) && Set.NamespaceDir(ev.Name)` | ✓ WIRED | Live: a namespace created with its children in one command (`hot2/sub/one`) was covered, and the next two deeper writes refreshed |
| `follow.onEvent` | `watch.WatchDir` → `raw.Add` + `NamespaceDescendants` | coverage branch | ✓ WIRED | Live CR-01 sequence: a namespace whose directory git actually removed is re-covered after recreation (two successive refreshed writes) |
| `git rev-parse --git-common-dir` | `git.CommonDir` → `watch.Roots` → per-root watch literals | `runFollow` resolves it once (`main.go:227`) | ✓ WIRED | Live linked-worktree probe: a branch written only to the shared dir refreshed exactly once, stderr empty; single production call site confirmed by grep |
| `Follower.Diagnostics()` | `runFollow` stderr | JSON: before stream; TTY: from the emit wrapper after the first repaint | ✓ WIRED | Degraded repo (`refs/heads` removed, refs packed) → stderr names the missing directory and the stream still opens; the TTY ordering is the applied WR-03 fix |
| `internal/follow` | `internal/git` | `extractWindow` → `GuardedExtract` on timer tick | ✓ WIRED | Refreshed envelopes carry post-event refs (verified in the final envelope's ref set) |
| events channel + errors channel | `Run` select loop | both drained, incl. `ErrEventOverflow` → refresh-now | ✓ WIRED | Read in full: no Events-only drain path; a closed channel on either returns `ErrWatcherDeath` |
| `fsnotify` → `watch.Register` namespace loop | `raw.Add` per discovered namespace dir | Lstat + `IsDir` fail-closed guard | ✓ WIRED | Guard present at `watch.go:119–122`; live nested-namespace refresh proves the registration is effective |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| --- | --- | --- | --- | --- |
| `cmd/efx-next/main.go` | one-shot `Window` | `log.GuardedExtract` → `git.Extract` → real `git log --graph --all` | Yes — 100 real commits from a 150-commit repo; deep page `c10…c1` | ✓ FLOWING |
| `internal/follow` | refresh `Window` | timer tick → `GuardedExtract` → `git log` | Yes — 21 live envelopes, the last carrying the full nested-ref set | ✓ FLOWING |
| `internal/render/json.go` | `Envelope.commits` | parsed sanitized Window | Yes — every probed envelope parsed with real subjects/refs/short hashes | ✓ FLOWING |
| `internal/render/text.go` | `textRow` fields | sanitized model + Go-computed relative date | Yes — rows read `%h - (%ar) %s - %an %d` with graph prefix and inline decorations | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Static build + vet | `CGO_ENABLED=0 go build -trimpath ./cmd/efx-next`; `go vet ./...` | both clean | ✓ PASS |
| Full test suite (single run) | `go test ./... -count=1 -timeout 300s` | all 6 packages pass (`follow` 6.9 s, `git` 4.5 s, `log` 0.4 s, `render` 0.9 s, `watch` 2.5 s, `test` 60.7 s; `cmd/efx-next` has no test files) | ✓ PASS |
| Window bound | 150-commit repo, `log --json` | `count=100`, newest `c150`, oldest `c51`; full history not loaded | ✓ PASS |
| Deep paging | `log --json --skip 140 --limit 20` | `count=10`, `c10…c1` | ✓ PASS |
| Replay-from-root graph continuity | branch+merge repo, deep page vs full window | `graphPrefix` values identical for the same commits | ✓ PASS |
| Refresh contract (20 change operations) | built binary `log --follow --json`, temp repo, NDJSON line counting | every commit/checkout/branch/tag/namespaced/remote/recreated write → exactly **+1** line, 0.612–0.638 s | ✓ PASS |
| CR-02 sequence (namespace + children in one command) | `git branch hot2/sub/one` then `hot2/sub/two`, `hot2/sub/three` | +1 each (was 0 after the first write before 4f9f160) | ✓ PASS |
| CR-01 sequence (namespace deleted, then recreated) | `git branch -D feature/one` (dir removal confirmed) then `pre/one`, `pre/two` | +1 each (was 0 before 7a950d6) | ✓ PASS |
| Working-tree save | append to a tracked file + create an untracked file, no git command | delta=0 | ✓ PASS |
| Idle / zero polling | 2.5 s idle; `ps -o time=` before/after | delta=0, CPU flat 0:00.11→0:00.11 | ✓ PASS |
| Linked worktree | follower inside `git worktree` checkout | shared branch +1, commit +1, stderr empty | ✓ PASS |
| Degraded watch visibility | `pack-refs --all` + remove `<gitdir>/refs/heads`, follower | stream opens; stderr names the absent directory | ✓ PASS |
| gc survival | `git gc --prune=now` while following | 0 refreshes; process alive; next commit +1 | ✓ PASS |
| Unborn / detached HEAD | `git init` then follow; `git checkout --detach` then follow | unborn opens `head:null count:0` then first commit observed; detached follower survives a new commit | ✓ PASS |
| Hostile content | CSI/OSC/TAB/DEL/C1 subject + `$(whoami)` branch name, all three modes | 0 control bytes in json/never; only SGR bytes allowed in always | ✓ PASS |
| Colour equivalence | SGR-strip `--color=always` vs `--color=never`, byte compare | identical (169 bytes each) | ✓ PASS |
| Read-only | HEAD sha256, `.git/index` mtime, `*.lock` walk, recursive `.planning/` digest around one-shot + follow | all unchanged; 0 locks | ✓ PASS |
| Empty-environment run | `env -i PATH=/usr/bin:/bin HOME=/tmp efx-next log --json` | rc=0, valid envelope | ✓ PASS |
| CLI edges | bad `--limit`/`--skip`, piped `--follow`, non-repo dir | all rc=1 with a stderr message; piped `--follow` names `--json` | ✓ PASS |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist in this repository and no PLAN declares a probe path — not applicable. Every check above is an ad-hoc harness written for this verification in `/tmp` (not committed, not part of the repository).

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| CLI-02 | 01-01, 01-03 | Scriptable subcommands with text/JSON output usable outside a TTY | ✓ SATISFIED | Bounded/windowed JSON and text verified live on a 150-commit repo; two-valued exit contract and colour equivalence verified live |
| CLI-03 | 01-03 | Single self-contained binary, no runtime dependency beyond system git | ✓ SATISFIED | `CGO_ENABLED=0` build runs under `env -i PATH=/usr/bin:/bin HOME=/tmp`; `go list -m all` shows only fsnotify + x/term (+ x/sys indirect) |
| LOG-01 | 01-01 | Commit graph on launch from a bounded first window | ✓ SATISFIED | Window bound, deep paging and replay-from-root graph continuity verified live against a real merge topology; field-level accuracy covered by the suite (parse warnings remain WARNING-level) |
| LOG-02 | 01-02, 01-04, 01-05 | Refresh within ~1 s of commit/checkout/branch change, zero polling, exactly one redraw | ✓ SATISFIED | 20/20 change operations → exactly one envelope; nested, runtime, recreated and worktree-shared refs all covered; zero polling verified in code (no ticker/sleep) and by flat idle CPU |
| ROBUST-03 | 01-01, 01-03 | Untrusted content sanitized at parse boundaries | ✓ SATISFIED | Hostile subject and branch name emit 0 control/C1/DEL bytes in json and never modes; always mode emits only SGR |
| ROBUST-04 | 01-01, 01-02, 01-03 | Strictly read-only toward the repository and `.planning/` | ✓ SATISFIED | index/HEAD byte-identical and lock-free; `.planning/` recursive digest unchanged across one-shot and follow; single exec site appends `GIT_OPTIONAL_LOCKS=0` |

No orphaned phase-1 requirement IDs: all six map to plans (01-01: CLI-02/LOG-01/ROBUST-03/ROBUST-04; 01-02: LOG-02/ROBUST-04; 01-03: CLI-02/CLI-03/ROBUST-03/ROBUST-04; 01-04/01-05: LOG-02).

**Bookkeeping note (carried, not a gap):** The traceability table in `.planning/REQUIREMENTS.md` still labels CLI-02, CLI-03, LOG-01, ROBUST-03 and ROBUST-04 as "Gaps Found" from the earlier revert, with only LOG-02 marked "Complete". All six were re-verified live in this pass. These labels are stale documentation awaiting an orchestrator update; they are not evidence of unmet requirements.

### Decision Coverage

All 12 trackable CONTEXT.md decisions are honored by shipped artifacts (gate `workflow.context_coverage_gate` = true; `gsd-tools check.decision-coverage-verify` → `total: 12, honored: 12, not_honored: []`). D-01/D-03 (graph source of truth, `--all` scope), D-05 (colour matrix), D-06/D-07/D-08 (envelope, rich fields, window flags), D-09 (empty/absent edge cases), D-11 (three `--follow` stream shapes) and D-12 (loud watcher death, no silent degraded mode) each have live evidence above.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
| --- | --- | --- | --- | --- | --- | --- |
| `internal/log/sanitize_test.go` | ROBUST-03 | 2 | 0 | no | Value (byte-level inertness, invalid UTF-8, idempotence) | PASS |
| `internal/log/parse_test.go` | LOG-01 | 8 | 0 | no | Value (split, %P/%D shapes, graph alphabet) | PASS |
| `internal/render/json_test.go` | CLI-02 | 4 | 0 | no | Value (escaping, `[]`-not-null, per-line parseability) | PASS |
| `internal/git/env_test.go` | ROBUST-04 | 2 | 0 | no | Value (child env carries the read-only vars and appends) | PASS |
| `test/hostile_test.go` | ROBUST-03 | 1 | 0 | no | Behavioral (end-to-end hostile repo, all three modes) | PASS |
| `test/cli_contract_test.go` | CLI-02 | 1 | 0 | no | Behavioral (exit codes, flag validation, git-shim sentinel proving no spawn) | PASS |
| `test/readonly_test.go` | ROBUST-04 | 1 | 0 | no | Behavioral (locks, index mtime, `.planning/` digest, three paths) | PASS |
| `internal/watch/watch_test.go` | LOG-02 | 30 | 2 | no | Behavioral (coverage, guards, health, dedupe) | PASS |
| `internal/follow/follow_test.go` | LOG-02 | 16 | 0 | no | Behavioral (debounce, gate, health, diagnostics) | PASS |
| `test/follow_integration_test.go` | LOG-02 | 11 | 0 | no | Behavioral (built binary as subprocess, exactly-one-refresh) | PASS |

**Disabled tests on requirements:** 0 — the only two `t.Skipf` calls are `os.Symlink is unavailable on this platform` guards (they execute on this platform and are not the sole proof of any requirement).
**Circular patterns detected:** 0 — the `os.WriteFile` hits build temp repositories, fixture files and a git shim sentinel; no test derives expected values from the system under test.
**Insufficient assertions:** 0 — requirement-linked tests assert values and end-to-end behavior (exact envelope counts, byte comparisons, digest equality), not mere existence.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| --- | --- | --- | --- | --- |
| `internal/log/parse.go` | 15 | `graphAlphabet` omits `-` and `.` (carried WR-01) | ⚠️ Warning | Wide octopus rows lose `graphPrefix` (presentation only) |
| `internal/log/parse.go` | 55–61 | `0x1F` rejoin assumes only the subject is free-form (carried WR-02) | ⚠️ Warning | A hostile author name containing the separator could shift fields |
| `internal/log/parse.go` | 76–77 | Dates emitted unsanitized (carried WR-03) | ⚠️ Warning | Malformed dates pass through; measured 0 ESC bytes |
| `internal/watch/watch.go` | 124 | EMFILE/ENOSPC classification duplicated inline instead of calling the classifier (review IN-02, out of fix scope) | ℹ️ Info | Future drift between classifier call sites on the namespace path only |

Debt-marker gate: **clean**. No `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` marker exists in any Go file modified by this phase (the only matches on the branch are ROADMAP `Plans: TBD` placeholders for future phases and the plan summaries' own scans). No stub artifacts: the `return []…` matches are the documented never-null contract, and every function in the re-verified path has a production caller (`WatchDir` ← `onEvent`; `NamespaceDescendants` ← `WatchDir`; `CommonDir` ← `runFollow`; `Diagnostics` ← `runFollow`).

### Advisory (New Scope, Unevidenced)

None. Re-verification ran and produced no new-scope findings lacking deterministic evidence.

### Human Verification Required

None outstanding. The sole item carried by the previous report — TTY repaint quality of `efx-next log --follow` in a real herdr pane — was exercised by the human and recorded as **pass** in `01-UAT.md` (test 2 / coverage `D4`), alongside the `lg1`-shaped text mirror in a narrow pane (test 1 / coverage `D6`). `01-UAT.md` is complete: 17/17 passed, 0 issues, no gaps. No `<verify><human-check>` block was deferred in any PLAN (all five are `autonomous: true`), so nothing was harvested for this pass. The programmatic side of the same behaviours was re-confirmed here (clear-screen at byte 0 of the first frame, diagnostic written after the frame, one repaint per change, 0.356 s pty latency).

### Gaps Summary

No gaps. All 12 must-have truths are VERIFIED against the built binary and the current artifacts, every required artifact exists, is substantive and is wired to a production caller, all key links carry live evidence, and the data-flow trace terminates in real `git log` output at every hop. This pass re-derived its evidence end-to-end rather than copying the previous report: the bounded window was re-proven on a purpose-built 150-commit repository, graph continuity was re-proven against a real merge topology, the 20-operation refresh contract was re-run against a fresh temp repository (all exactly-one), the CR-01 delete-and-recreate sequence was reproduced with the directory removal confirmed on disk, the linked-worktree path was re-proven, read-only was re-proven by recursive `.planning/` digest and HEAD/index/lock state, and hostile content was re-proven byte-level in all three output modes. The two documentation-metadata changes since the last pass were confirmed to be exactly that: all five summaries now parse through `gsd-tools uat classify-coverage` (01-02 and 01-03 included), and `01-UAT.md` records the completed human verification. Four carried data-quality items remain at Warning/Info severity, unchanged and non-blocking. The only non-code observation is the stale requirement-traceability labelling in `.planning/REQUIREMENTS.md`, which is an orchestrator bookkeeping update.

---

_Verified: 2026-09-13T14:42:33Z_
_Verifier: Claude (gsd-verifier)_
