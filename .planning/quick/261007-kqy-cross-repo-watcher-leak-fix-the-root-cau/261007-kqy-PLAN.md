---
phase: quick-261007-kqy
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/watch/watch.go
  - internal/watch/watch_test.go
  - internal/follow/follow.go
  - internal/follow/follow_test.go
  - test/lockfile_fd_test.go
autonomous: true
requirements: [ROBUST-02, ROBUST-04]

estimate:
  tokens: 40000
  raw_tokens: 40000
  tasks: 2
  confidence: low
must_haves:
  truths:
    - "While a repository's `.git/index.lock` exists, no file descriptor of an efx-next process is open on that path — whether the lock existed before the follower started or was created while it ran — proven by an automated lsof-backed test in a temp repository and re-provable by hand against the live instances."
    - "Every watch root still derives solely from the target repository's `git rev-parse`: no watch root is a parent of, or points into, a foreign repository, and the live efx-next process running in efx-next holds zero paths under /Users/lmarques/Dev/efx-motion-editor (the planning-time lsof observation, re-verified after the fix)."
    - "The hard rule is stated where it is enforced and pinned by tests: a path whose name ends in `.lock` is never retained by the watch set — swept at registration, released on its Create event, and re-released on every debounce tick while it exists — and git's own ref-name grammar (a ref may not end in `.lock`) makes the predicate unmatchable by real ref content."
    - "Nothing that carries refresh signals is lost: a lock file's registration is dropped but its parent directory's own event still arms the debounce, so commits still emit exactly one line and the whole follow/watch suite stays green."
    - "Read-only stays true (efx-next itself creates no lock file anywhere), the installed binary is rebuilt from the fixed tree, and after the operator relaunches the watcher instances `lsof /Users/lmarques/Dev/efx-motion-editor/.git/index.lock` shows no efx-next holder."
  artifacts:
    - "internal/watch/watch.go — the lock-path predicate, the unconditional release, the registration-time sweep, and the Drop exception, each carrying the doc comment that states the rule and the fsnotify mechanics it exists to defeat"
    - "internal/follow/follow.go — the Create fast path that releases a lock registration before the debounce fires"
    - "test/lockfile_fd_test.go — the lsof-backed end-to-end proof for both a lock present at startup and one created while running, including the commit-after-drop refresh check"
    - "internal/watch/watch_test.go and internal/follow/follow_test.go — the predicate table, the release semantics, and the in-process lsof assertion at Register"
    - "The rebuilt installed binary at the path the live instance runs from (observed at planning time as /Users/lmarques/.config/efx/scripts/efx-next, re-verified before overwriting)"
  key_links:
    - "fsnotify enumerating a watched `.git` directory (backend watchDirectoryFiles) -> an O_EVTONLY fd on every direct child including index.lock -> the lsof symptom: the registration-time sweep and the release paths must break exactly this link, at startup and on every subsequent directory write"
    - "the Create event fsnotify sends BEFORE it opens its descriptor -> the follow fast path releasing immediately -> the tick's re-release closing the documented create-before-open window (follow.go reapCreated's exists-refusal was the wrong policy for a transient lock)"
    - "discover.go's `git rev-parse --absolute-git-dir`/`--git-common-dir` -> watchset Build -> Watcher.Register: the only chain by which any directory becomes watched, which is what makes a parent-of-a-foreign-repo watch structurally impossible"
    - "dropped lock registrations -> the parent directory's own NOTE_WRITE event still arriving -> arm() -> the fingerprint gate: refresh correctness survives the drop (the fingerprint already ignores lock existence, pinned by TestNoEmitWhenUnchanged)"
---

<objective>
Fix the cross-repo watcher leak reported from efx-motion-editor: a process named efx-next holds a READ-mode file descriptor on /Users/lmarques/Dev/efx-motion-editor/.git/index.lock, and a 0-byte index.lock there blocks every git commit in that repository. The reporter asks (1) to find which watcher in this project opens files under other repos' `.git/` — checking watch roots first, on the suspicion that something watches `/Users/lmarques/Dev` or a parent of the target repo — (2) to make it a hard rule never to watch or open a foreign repo's `.git/`, (3) to restart the watcher and prove with `lsof /Users/lmarques/Dev/efx-motion-editor/.git/index.lock` that nothing from efx-next holds it, and (4) to report the exact watch-root / ignore-rule change (file + line) and the lsof proof.

**Planning-time evidence (2026-10-07 — re-verify live, do not trust stale PIDs):** PID 85698 runs the installed binary /Users/lmarques/.config/efx/scripts/efx-next (built 2026-09-18) with cwd = /Users/lmarques/Dev/efx-motion-editor — it was *launched inside* the reporting repo, so its `.git` watch is its own target, not an escaped root; it holds read fds on that `.git` and its direct children. PID 15140 (cwd = efx-next) holds fds only under efx-next/.git and zero under motion-editor. `/Users/lmarques/Dev/.git` does not exist, so no parent-of-target git dir is watchable. motion-editor has no `.efx-next.yaml`, so the measured runner executes no commands there. The reporter's Next.js/chokidar framing does not apply: this repo is a Go binary whose watchers are fsnotify.

**Root cause (hypothesis the investigation confirms or corrects):** fsnotify's kqueue backend enumerates every direct child of a watched directory and opens an O_EVTONLY (lsof "read mode") fd on each — registering `.git` therefore opens a fd on `index.lock` whenever the file exists. `Watcher.Drop` (internal/watch/watch.go:271) refuses to reap a path that still exists ("a path that still exists is left strictly alone"), and fsnotify announces Create *before* it opens its own descriptor — so a lock file's registration and fd survive while the file lives, and the create-before-open race can hold it for the life of the process (the documented `.git/packed-refs.lock` soak finding). `reapCreated` (internal/follow/follow.go:451) inherits exactly the wrong policy for a transient lock. The watch roots themselves are not the leak; the fd retention on lock files is.

Purpose: keep the read-only follower's descriptor table clean on transient git lock files so a foreign repo's commits are never blocked and no efx-next process ever appears in an lsof over another repository's lock path.
Output: the lock-path rule enforced at all three layers (registration, Create event, debounce tick) with doc comments stating it; unit and lsof-backed integration proofs; a rebuilt installed binary; and a SUMMARY carrying the exact file+line of the change and the before/after lsof evidence.
</objective>

<execution_context>
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/workflows/execute-plan.md
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/STATE.md
@.claude/CLAUDE.md
@internal/watch/watch.go
@internal/watch/watchset.go
@internal/follow/follow.go
@test/harness_test.go
@test/follow_integration_test.go

Paths in this plan are repo-root-relative; commands run from the checkout root. Foreign paths (/Users/lmarques/Dev/efx-motion-editor/..., the installed binary) are absolute because they live outside this repo — they are observations, not sources. Read regions, not whole files; anchors were measured at planning time (branch main, 0f931d1).

**The watch tier (task 2 edits):**
- `internal/watch/watch.go:93-134` — `Register()`: adds Required (line 96), Optional (105), Namespaces (123). fsnotify opens each child fd *inside* `raw.Add` for a directory, so any lock file present in a registered dir is already open when Add returns — this is where the startup sweep belongs.
- `:271-277` — `Drop(path)`: Lstat succeeds → return false, "left strictly alone"; Lstat fails → `raw.Remove` and return true. The exists-refusal is correct for content files and wrong for `*.lock`. Its doc comment (`:251-270`) already documents the create-before-open race and the soak's `.git/packed-refs.lock` finding — extend it, do not contradict it.
- `:200-208` `addNamespaceDir`, `:231-239` `ReAdd`, `:244-249` `Remove` — `Remove` is unconditional deregistration; the new release path is `Drop`'s sibling with the lock-file exception, not a second mechanism.
- `internal/watch/watchset.go:52-55` `Roots{GitDir, CommonDir}` fed only by `internal/git/discover.go:26` (`rev-parse --absolute-git-dir`) and `:59` (`--git-common-dir`); `Build` (`watchset.go:174`) derives every entry from those roots; `unsafeWatchPath` (`:487`) rejects forbidden/outside entries; `Set.Roots` doc (`:113-118`) already states roots come from rev-parse and never from ref-name data (T-02-01). `TestBuildNeverReturnsForbiddenOrOutsidePaths` (watch_test.go:409) and `TestUnsafeWatchPathRejectsForbiddenAndOutsidePaths` (:732) pin the entry side — investigation checks whether the root side needs a pinning test.

**The follow loop (task 2 edit):**
- `internal/follow/follow.go:376-427` — `onEvent`: Chmod stripped, namespace-Create coverage (`:402`), Remove/Rename health (`:414`), `rememberCreated` for every Create (`:422`), then `arm()`.
- `:434-440` `rememberCreated` (cap 64 ring), `:451-462` `reapCreated` calling `Drop` at `:457` — "a path that still exists keeps its entry".
- `:469-493` `onTick`: `reapCreated()` runs at `:480` BEFORE the fingerprint gate — the re-drop of a still-present lock belongs there for the same reason the current reaper does: descriptor state must return to baseline regardless of whether the repo changed.
- The fingerprint already ignores lock-file existence: `internal/follow/follow_test.go:475-495` (TestNoEmitWhenUnchanged) creates and removes `index.lock` and asserts zero extra emissions — dropping lock registrations cannot change refresh behavior, and `test/follow_integration_test.go` (commits, branch, tag, gc, namespace churn) is the regression net.

**The end-to-end harness (task 1 writes a test here):**
- `test/harness_test.go:26` TestMain builds `efxBinary` once (`:27-33`); `:192` `startChild(t, dir, args...)` runs it with `cmd.Dir = dir` and registers `t.Cleanup(c.stop)`; `c.cmd.Process.Pid` is the lsof target; `:140` `runEf` for one-shot runs; helpers `newTempRepo` (`:60`), `commit` (`:87`), `gitAt` (`:47`).
- `test/follow_integration_test.go:101` — canonical spawn: `startChild(t, repo, "log", "--follow", "--json")` then `nextEnvelope(t, c)` for readiness (readiness = registration is done); `noRefreshWithin(t, c, quietPeriod)` for silence.

**Investigation targets (task 1):** every fsnotify Add site (`grep -rn "\.Add(" internal/ --include='*.go' | grep -v _test` → watch.go Register/WatchDir/ReAdd and `internal/tui/recapsource.go` `refreshWatchSet`); root construction (discover.go rev-parse; `planningWatchSet` recapsource.go:204 returns the project root — the planning watcher enumerates the project root's direct children, including the `.git` *directory*, but never `.git`'s children, so it cannot hold an index.lock fd — confirm); whether measured config discovery walks parent directories (`internal/measured/config.go` — if it walks up, a config found in a parent could run foreign-repo commands; motion-editor has none, but the walk is the boundary to check); gitEnv coverage (`internal/git/log.go:25-31` sets GIT_OPTIONAL_LOCKS=0; `internal/measured/runner.go:241` sets no `cmd.Env` and inherits — runner only runs when a config exists).

**Environment:** macOS/kqueue, Go test suite run with `go test ./... -count=1`; `lsof` is available (planning-time runs succeeded); this repo has no dev server — the "watcher" is the running efx-next instances themselves.
</context>

<tasks>

<task type="tracer">
  <name>Task 1: Pin the leak live and write the failing lsof proof</name>
  <files>test/lockfile_fd_test.go</files>
  <action>
Two halves: the investigation the reporter asked for, and the end-to-end test that reproduces the leak against the real binary. The test is the tracer — it wires git repo → spawned follower → kernel fd table → lsof verdict, it FAILS on today's code, and task 2 turns it green.

**(a) Investigation — live evidence first, then the code map. Do not assume Next.js, chokidar, or any JavaScript tooling; verify against this Go codebase.**
1. Identify the holder: `lsof /Users/lmarques/Dev/efx-motion-editor/.git/index.lock 2>/dev/null` (tolerant — the file may be absent right now; an empty stdout is a finding, not an error). Then `pgrep -x efx-next` (fall back to `pgrep -f efx-next`) and for each PID: `lsof -a -d cwd -p <pid>` for its working directory, the first lines of `lsof -p <pid>` for the binary path, and `lsof -p <pid> | grep efx-motion-editor` for every fd it holds in the foreign repo. Record PID, cwd, binary, start time (`ps -p <pid> -o lstart=`).
2. Parent-escape verdict: from those listings, check whether any held path is a *parent* of the target repo (e.g. /Users/lmarques/Dev itself) — that would be the reporter's suspected bug. Planning-time evidence says no: the holding instance's cwd IS motion-editor (its own target) and the efx-next instance holds nothing there; `/Users/lmarques/Dev/.git` does not exist. Re-derive this from live output; if a parent-directory watch IS found, name the Add site responsible and flag it for task 2's fix scope.
3. Who creates the lock: while the symptom is present, check `lsof` access mode on the lock path and `ps` for git child processes of each efx-next PID. This repo's git calls all carry GIT_OPTIONAL_LOCKS=0 through `gitEnv` (`internal/git/log.go:25-31`), and the measured runner (`internal/measured/runner.go:241`, no `cmd.Env` override) runs only when an `.efx-next.yaml` exists — check config discovery in `internal/measured/config.go` for a parent-directory walk. If the creator turns out to be an external process, say so plainly in the findings: the fd retention is still ours to fix.
4. Map every fsnotify Add site and root source: `grep -rn "\.Add(" internal/ --include='*.go' | grep -v _test` (expect `internal/watch/watch.go` Register/WatchDir/ReAdd and `internal/tui/recapsource.go` refreshWatchSet), roots from `internal/git/discover.go:26/:59`, planning roots from `planningWatchSet` (recapsource.go:204). Confirm structurally whether any root can be a parent of a foreign repo.
5. Keep every finding — holder PIDs/cwd/binary, escape verdict, creator verdict, the exact Add sites — as bullet facts in your final report: they become the SUMMARY's evidence section, alongside task 2's exact file+line change and the after-fix lsof output.

**(b) The failing test — `test/lockfile_fd_test.go`, package `test`.** One test, two subtests, both asserting the SAME verdict: after readiness, `lsof -p <child pid>` must contain NO line for any `index.lock` path under the child's repo.
- Helper: run `exec.Command("lsof", "-p", strconv.Itoa(pid))`, capture combined output; `exec.LookPath("lsof")` missing → `t.Skip` (the target platform is macOS, where lsof exists — the skip is for foreign CI only).
- Subtest `lock-present-at-startup`: `newTempRepo(t)`, write a zero-byte `.git/index.lock`, `startChild(t, repo, "log", "--follow", "--json")`, `nextEnvelope` for readiness, then poll the lsof helper up to `refreshBudget` for a settled verdict, and assert no holder line. Today fsnotify's enumeration of the watched `.git` opened the fd at Register and nothing ever releases it → this fails (RED).
- Subtest `lock-created-while-running`: start clean, `nextEnvelope`, write `.git/index.lock`, wait past the debounce (`refreshBudget`), assert no holder line. Today the Create arrives, `Drop` refuses while the file exists → RED.
- In BOTH subtests, after the assertion: remove the lock, `commit(t, repo, "fresh")`, and assert the follower still emits (`nextEnvelope`) — the proof that dropping the registration lost no refresh coverage. This is the line that keeps task 2 honest.
- Comment the mechanism at the top: kqueue enumerates watched-directory children and opens O_EVTONLY fds; Drop's exists-refusal plus fsnotify's announce-before-open keep them alive; git forbids ref names ending in `.lock`, so the path class under test can only ever be a lock.
  </action>
  <verify>
    <automated>grep -q 'func TestFollowerHoldsNoDescriptorOnGitLockFile' test/lockfile_fd_test.go</automated>
    <automated>go vet ./test/</automated>
    <automated>! go test ./test/ -run TestFollowerHoldsNoDescriptorOnGitLockFile -count=1</automated>
    <automated>grep -q 'rev-parse --absolute-git-dir' internal/git/discover.go</automated>
  </verify>
  <done>The holder is identified from live lsof/ps evidence (PID, cwd, binary) and the parent-escape question is answered with that evidence rather than assumption; every fsnotify Add site and root source is mapped, and the mechanism (enumeration opens the fd, exists-refusal keeps it) is stated with file+line anchors. The new test compiles and FAILS on both subtests for the fd-held reason — the red proof of the leak — and still encodes the commit-after-drop expectation that task 2 must satisfy. All findings are ready to carry into the SUMMARY.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: Enforce the hard rule — lock files are never retained by the watch set</name>
  <files>internal/watch/watch.go, internal/watch/watch_test.go, internal/follow/follow.go, internal/follow/follow_test.go, test/lockfile_fd_test.go</files>
  <behavior>
    - Predicate: a path whose basename ends in `.lock` is a lock path; `index.lock`, `packed-refs.lock`, `refs/heads/main.lock` are lock paths; `HEAD`, `config`, `index`, `main` are not. Git's own ref grammar forbids ref names ending in `.lock`, so no real ref file can match.
    - Registration sweep: after `Register` adds a directory, every `*.lock` child of that directory is deregistered immediately, whether or not a Create event was ever sent for it; after Register returns, lsof over the process shows no fd on a pre-existing `.git/index.lock`.
    - Event fast path: a Create naming a lock path triggers an immediate unconditional release, before the debounce fires.
    - Tick re-release: `Drop` on a still-present lock path releases the registration anyway (exception to the exists-refusal) and keeps the path in the reaper ring so each subsequent tick re-releases it — closing fsnotify's announce-before-open window and any re-enumeration after a later directory write. When the file is gone, the ring entry leaves exactly as today.
    - Coverage preserved: with the lock released and then removed, a subsequent commit still emits exactly one envelope (the existing test's final assertion).
    - Existing behavior byte-stable for non-lock paths: `Drop`'s exists-refusal for content files is unchanged, WatchList/Health/ReAdd semantics untouched, the full `go test ./...` suite green.
  </behavior>
  <action>
Implement the rule at all three layers, in one pass, each with the doc comment that states WHY the exception exists (the kqueue enumeration opens a read-mode fd on every child of a watched directory; a lock file is transient, fingerprint-invisible, and holding it is a cross-repo denial of service — the reported symptom). Do not weaken `Drop` for content files and do not add a second watch mechanism.

(1) `internal/watch/watch.go`:
   - Add an exported predicate `LockPath(path string) bool` — `strings.HasSuffix(filepath.Base(path), ".lock")`. Doc: git's ref grammar forbids ref names ending in `.lock`, so under the watch set's directories (all inside the target repo's git tree) the suffix names only lock files; this is the hard rule the reporter asked for — a lock file is never retained.
   - Add `Release(path string)` beside `Drop`: unconditional `raw.Remove(path)`, swallowing the already-gone/never-registered error exactly the way `Drop` swallows it at `:275`, no Lstat gate. Doc: the counterpart of Drop for paths whose registration is never coverage; called on the Create event and from the sweep, and by Drop itself for lock paths.
   - Extend `Drop` with the lock exception: if `LockPath(path)` and the file exists, call `Release(path)` and return false (the file is still there, so the reaper ring keeps its entry and re-releases next tick — re-enumeration after any later `.git` write reopens the fd, and the next tick closes it again); if the file is gone, behavior is unchanged (Release + return true). Rewrite the doc comment's "left strictly alone" sentence to carve out lock files and name the reason; keep the create-before-open paragraph and point at the tick re-release as the closing of that window.
   - Add the registration sweep: a small helper that `ReadDir`s one just-registered directory and `Release`s every `LockPath` child, called after each successful `raw.Add` in `Register` (Required, Optional, Namespaces loops). fsnotify's enumeration already opened those fds inside `Add`; the sweep closes them before `Register` returns, which is the only startup path with no Create event to catch them.

(2) `internal/follow/follow.go` — in `onEvent`, right after the Chmod strip (`:387-390`): if `watch.LockPath(ev.Name)` call `f.watcher.Release(ev.Name)` immediately (the fast path — closes the fd before the 100 ms debounce), then fall through to the existing flow unchanged (`rememberCreated` still records it, `arm` still fires — the parent directory event and the ring entry are what the tick re-release relies on). One comment: fsnotify sent this Create before opening its own descriptor, so the immediate release may run ahead of the open — the ring entry plus `Drop`'s lock exception at the next tick is the guaranteed second hit.

(3) Tests (RED is task 1's test — run it first, watch it fail, then go green):
   - `internal/watch/watch_test.go`: the predicate table from `<behavior>`; an in-process lsof subtest — build `Roots` over a temp dir containing `index.lock`, `New` + `Register`, assert `lsof -p os.Getpid()` shows no fd on that path (guard with the same `LookPath("lsof")` skip); a `Drop`-vs-lock test showing the exception returns with the registration released while a content file's exists-refusal still returns false.
   - `internal/follow/follow_test.go`: a unit leg for the Create fast path — feed `onEvent` a Create for a lock path in the git dir and assert the registration is released (observable via the same lsof helper against the follower's own pid, or via a tiny wrapper) while `rememberCreated` still holds the entry for the tick.
   - `test/lockfile_fd_test.go`: task 1's test must go green as written — both subtests plus the commit-after-drop emission. Do not relax its assertions to pass.

(4) Rebuild the installed binary: first re-verify the live path (`pgrep -x efx-next` → `lsof -a -d cwd -p <pid>` and the binary line; planning time observed /Users/lmarques/.config/efx/scripts/efx-next as a compiled binary). If it is a compiled binary, `go build -o <path> ./cmd/efx-next`; if it is a wrapper script, build to the path it resolves to instead. If evidence from task 1 shows the holder process cannot be restarted by you (an interactive herdr pane), leave the relaunch to the human-check — the file must still be rebuilt before handing off.

(5) Run the whole suite. `test/follow_integration_test.go` (exactly-one-line-per-commit, branch/tag, gc, namespace churn, watcher-death) and `test/readonly_test.go` (efx-next creates no locks) are the regression net for "the drop cost nothing" — they must be green without edits. If a follow integration test fails, the drop lost a real signal: fix the layering (the parent-directory event must still arm), never re-add lock coverage.
  </action>
  <verify>
    <automated>go build ./...</automated>
    <automated>go test ./internal/watch/ -count=1</automated>
    <automated>go test ./internal/follow/ -count=1</automated>
    <automated>go test ./test/ -count=1</automated>
    <automated>go test ./... -count=1</automated>
    <automated>test -z "$(gofmt -l internal/watch internal/follow test)"</automated>
    <automated>grep -q 'LockPath' internal/watch/watch.go && grep -q 'LockPath' internal/follow/follow.go</automated>
    <human-check>
Claude cannot restart efx-next instances you own in herdr panes. Relaunch both (the one running in efx-motion-editor and the one in efx-next) from the rebuilt binary, then run these two proofs and paste the outputs, or report what you see:
  1. `lsof /Users/lmarques/Dev/efx-motion-editor/.git/index.lock 2>/dev/null | awk '/efx-next/{exit 1}'` — exits 0 (no efx-next holder, or no file).
  2. `pgrep -x efx-next | while read p; do lsof -p "$p"; done | awk '/efx-motion-editor/ && /\.lock/{found=1} END{exit found?1:0}'` — exits 0 (no efx-next process holds any `.lock` in the foreign repo).
If no index.lock exists to prove against: `touch /Users/lmarques/Dev/efx-motion-editor/.git/index.lock`, run proof 1, then `rm` it immediately (the file blocks that repo's commits while present — remove it before walking away). Resume signal: "restarted, proofs pasted" or a description of what failed.
    </human-check>
  </verify>
  <done>The hard rule exists at all three layers — swept at registration, released on Create, re-released per tick while the file lives — each with a doc comment naming the kqueue enumeration and the cross-repo blocking symptom it defeats. Task 1's lsof test is green for both a startup-present and a runtime-created lock, and the commit-after-drop emission inside it proves no refresh signal was lost; the entire `go test ./... -count=1` suite is green with no edits to the follow integration or read-only tests. The installed binary is rebuilt from the fixed tree. The exact change locations (file + line) are recorded for the report, and the human-check carries the post-restart lsof proofs for the SUMMARY.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| filesystem events → follow loop | Untrusted, externally generated activity (any process writing the watched `.git`) decides when efx-next refreshes; events must arm, never blind |
| git dir contents → watch set construction | Paths come from `git rev-parse` of the target repo and directory enumeration — never from ref-name or filename data supplied by a foreign actor |
| foreign repo `.git` → this process's fd table | The reported boundary: a read-mode fd retained on a transient lock file there blocks the foreign repo's commits |
| running processes → lsof evidence | Observation only; investigation and verification touch other processes read-only |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-261007kqy-01 | Information disclosure | watch roots (a root escaping to a parent of a foreign repo, or config discovery walking up into one) | medium | mitigate | Task 1 maps every Add site and root source against live lsof evidence and answers the parent-escape question explicitly; roots derive only from `discover.go`'s rev-parse, `Set.Roots` states it (T-02-01), and `unsafeWatchPath`/`TestBuildNeverReturnsForbiddenOrOutsidePaths` pin the entry side; any escape found live is removed in task 2's scope |
| T-261007kqy-02 | Denial of service | retained fd on `.git/index.lock` (and every git lock file) blocking the holding repo's commits — the reported symptom | medium | mitigate | The three-layer rule (registration sweep, Create fast path, per-tick re-release) plus the lsof-backed test for both lock lifecycles; post-restart lsof proofs in the human-check |
| T-261007kqy-03 | Tampering | an over-broad release dropping a registration that carried refresh signal → silent stall (the D-12 class) | medium | mitigate | The predicate matches only the `.lock` suffix, which git's ref grammar forbids in ref names, so no real ref file can match; the parent directory's own event still arms the debounce; the commit-after-drop assertion inside the new test and the untouched follow integration suite fail loudly if coverage was lost |
| T-261007kqy-SC | Tampering | package installs | low | accept | No package-manager install in this quick: no new dependency, no `go.mod` line changes — the fix is stdlib (`os.ReadDir`, `strings.HasSuffix`) plus existing fsnotify calls |

No threat in this plan reaches the configured blocking threshold (`security_block_on=high`); none is rated high.
</threat_model>

<verification>
- Task 1 gate: the new test compiles and fails (the red proof); the rev-parse anchor grep passes; findings are reported with live PIDs and the escape verdict.
- Task 2 gate: `go build ./...`, then `go test ./internal/watch/ ./internal/follow/ ./test/ -count=1`, the full `go test ./... -count=1`, gofmt clean, `LockPath` present in both edited source files — and task 1's test green WITHOUT any assertion being relaxed.
- Regression net: `test/follow_integration_test.go` and `test/readonly_test.go` green unedited — refresh counts and the read-only promise are untouched.
- Live proof (human-check, harvested end-of-phase): both efx-next instances relaunched from the rebuilt binary; `lsof` over the foreign lock path and over every efx-next process shows no efx-next line on any `.lock` under motion-editor.
- The report: SUMMARY carries holder evidence (before), exact file+line of the rule change, and the lsof outputs (after).
</verification>

<success_criteria>
- `lsof /Users/lmarques/Dev/efx-motion-editor/.git/index.lock` (and the per-process sweep across all efx-next PIDs) shows no efx-next holder after the restart — the reporter's acceptance, verbatim.
- The automated lsof test proves it deterministically in a temp repository for both a lock present at startup and one created at runtime, and the commit-after-drop emission inside it proves the fix costs no refresh signal.
- The parent-escape question is answered from live evidence with the Add-site map — no watch root outside the target repo exists, or the one that does is removed.
- The rule is enforceable and stated: predicate, sweep, fast path, tick re-release, each with a doc comment naming the mechanism it defeats.
- `go test ./... -count=1` green, gofmt clean, installed binary rebuilt.
</success_criteria>

<output>
Create `.planning/quick/261007-kqy-cross-repo-watcher-leak-fix-the-root-cau/261007-kqy-SUMMARY.md` when done. The SUMMARY must contain, as its own section, the reporter's deliverable: (a) the watch-root / ignore-rule change as exact file+line references, (b) the before/after lsof evidence (holder PID, cwd, binary before; empty outputs after), and (c) the investigation's verdicts — parent-escape and lock-creator — with the commands that produced them.
</output>
