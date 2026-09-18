---
phase: 05-measured-kpis-hardening
plan: 02
subsystem: git object access — the commit-scoped tree walk, the batch blob reader, and the dependency the LOC walk will consume
tags: [git, plumbing, ls-tree, cat-file, framing, gocloc, offline-build]
requires:
  - 05-01 — the package's existing exec seam (`gitEnv`, `runGit`, `runGitIn`) and the fixture conventions this plan's tests reuse (`repo`, `newRepo`, `writeWorkTree`, `gitTry`, hermetic git environment)
  - 01-* — the `internal/git` package's read-only promise, of which `gitEnv()` is the single enforcement point
provides:
  - "`internal/git.HeadTree` / `TrackedBlob` — a commit-scoped tree walk yielding regular-file paths and object ids, never reading the index or the working tree"
  - "`internal/git.BlobBatch` / `ErrObjectMissing` — object contents by id over one long-lived `git cat-file --batch`, for the whole walk rather than one process per file"
  - "`internal/git.startGitIn` / `gitStream` — the package's second exec entry point, the one that hands back pipes instead of a finished buffer"
  - "`github.com/hhatto/gocloc` v0.7.0 as a direct require, fetched once, with the offline build proven and the module-graph count re-measured"
affects:
  - 05-04 — the LOC walk (exclusions, caching) reads object ids from the walk and contents from the batch; it is the first real caller of both
  - 05-05 — the dashboard figure that consumes 05-04's measurement
  - every later measured page — the seam is now the only way to start git with pipes, and the framing contract in `blobs.go` is what any second batch reader must match
tech-stack:
  added:
    - "github.com/hhatto/gocloc v0.7.0 — a direct require in go.mod, fetched once at its audited version; no package imports it yet, so the binary's import closure is unchanged by it"
    - "github.com/go-enry/go-enry/v2 v2.8.0 and github.com/go-enry/go-oniguruma v1.2.1 — indirect requires of gocloc's module graph, behind the `!oniguruma` build tag, so no cgo and no C compiler enter the build"
  patterns:
    - "the package's single exec seam grows a second entry point rather than being bypassed: `startGitIn` owns `gitEnv()` exactly as `runGitIn` does, because a caller that builds its own command silently loses GIT_OPTIONAL_LOCKS=0, GIT_PAGER=cat and GIT_TERMINAL_PROMPT=0 with no compile error to say so"
    - "size-delimited framing: a `cat-file --batch` body is read by the length its header declared, followed by exactly one delimiter, while a miss returns having consumed nothing — the asymmetry a line-oriented reader gets wrong"
    - "a traversal names a commit and yields object ids; content is fetched by id from the object database, never read by path from the working tree"
    - "the awkward-path fixture (tab, newline, space, subdirectory) asserted byte for byte against git's own answer, so a quoting or escaping regression cannot pass as a count"
key-files:
  created:
    - internal/git/head_tree.go
    - internal/git/blobs.go
    - internal/git/head_tree_test.go
    - internal/git/blobs_test.go
  modified:
    - internal/git/log.go
    - go.mod
    - go.sum
    - test/network_test.go

key-decisions:
  - "Only modes 100644 and 100755 are yielded. A symlink (120000) is a blob whose contents are a path and a gitlink (160000) is a commit in another repository, so neither is a file whose lines can be counted; the plan's action text and its behaviour bullet disagreed on the symlink, and the test now states the contract (`link.txt` is skipped, its target is not) rather than leaving it incidental."
  - "`HeadTree` streams through the new pipe seam instead of reusing `runGitIn`'s buffer, so the callback is honestly streaming and both new traversals share one exec entry point rather than two."
  - "A framing error retires the batch permanently while a missing object does not: the first means the reply stream has lost its place and no later reply can be attributed to its request, the second is a normal answer."
  - "`Close` closes stdin first (EOF is what ends `cat-file --batch`), drains stdout, and only then reaps, so the child cannot die of a broken pipe on its way out and no read is ever attempted after `Wait`."
  - "`Read` rejects an object name containing a newline before writing it: the request protocol is line-delimited, so an embedded newline would send a second request the caller never made."
  - "The plan's \"no `exec.Command` outside `internal/git/log.go`\" gate is read as non-test code. Every pre-existing fixture in the package (and in `internal/watch`, `internal/follow`, `test/`) already builds its own scratch repositories; the property the plan protects is that no source file outside the seam constructs a git subprocess, and that holds."
  - "The two `go-enry` indirect requires are bookkeeping `go get` recorded, not modules any package imports: `go mod tidy` will drop them again until 05-04's walk imports gocloc, at which point it should be re-run."

requirements-completed: []

coverage:
  - id: K1
    description: "The repository's tracked-file set is enumerable at a named commit without reading the index or the working tree, and the enumeration is unchanged by an uncommitted edit (D-14, and the plan's prohibition on measuring staged state)"
    requirement: KPI-02
    verification:
      - kind: unit
        ref: "internal/git/head_tree_test.go#TestHeadTree (tab, newline, space and subdirectory names round-trip byte for byte against `rev-parse <commit>:<path>`, executable mode included; a symlink and a gitlink are skipped while the symlink's target is not)"
        status: pass
      - kind: unit
        ref: "internal/git/head_tree_test.go#TestHeadTreeCoherence (an uncommitted edit that moves the index away from HEAD in both directions: the path removed from the index stays, the staged path stays out)"
        status: pass
    human_judgment: false
  - id: K2
    description: "Contents are readable from the object database by object id over one long-lived subprocess, and a reply whose bytes are not text cannot truncate or desynchronize the stream"
    requirement: KPI-02
    verification:
      - kind: unit
        ref: "internal/git/blobs_test.go#TestBlobBatch (a 4 MiB single-line blob, a blob holding NUL and invalid UTF-8, and a committed blob read back through the walk's object id — all byte for byte)"
        status: pass
      - kind: unit
        ref: "mutation probe: removing the size-delimited read turns the 4 MiB case into a short read and the delimiter check rejects it"
        status: pass
    human_judgment: false
  - id: K3
    description: "An object git does not have is reported as an absence, distinguishable from an empty object, and the reads that follow it stay framed"
    requirement: KPI-02
    verification:
      - kind: unit
        ref: "internal/git/blobs_test.go#TestBlobBatch (`errors.Is(err, git.ErrObjectMissing)` for the absent id, no error for the empty blob, and a valid-miss-valid sequence returning the third object's exact bytes)"
        status: pass
      - kind: unit
        ref: "mutation probe: consuming one extra byte on the missing branch makes the desynchronized reader block on the next read until killed"
        status: pass
    human_judgment: false
  - id: K4
    description: "The module graph gains exactly one new direct dependency, it is fetched once, and the build then succeeds with module downloads off — with the import closure still free of any network capability"
    requirement: KPI-02
    verification:
      - kind: other
        ref: "`grep -c 'github.com/hhatto/gocloc' go.mod` prints 1 and the line carries no `// indirect`; `GOPROXY=off go build ./...` exits 0"
        status: pass
      - kind: integration
        ref: "test/network_test.go#TestBinaryHasNoNetworkDeps (closure re-measured at 177 packages, net-prefixed still `net/netip` and `net/url`, crypto/tls absent)"
        status: pass
    human_judgment: false

# Metrics
duration: ~15min
completed: 2026-09-15
status: complete
actuals:
  tokens: 8373
  tasks: 3
  commits: 3
plan_head_before: edf3f0912d1efe18124f5a0d56a9f56af9696b8d
---

# Phase 05 Plan 02: The Commit-Scoped Tree Walk and the Batch Blob Reader Summary

**A NUL-framed walk of a named commit's tree that yields regular-file paths and their object ids, and a single long-lived `git cat-file --batch` that returns those objects' bytes — either of which a measurement can trust because neither reads the index, the working tree, or a line at a time.**

## Performance

- **Duration:** ~15 min
- **Started:** 2026-09-15T10:55:00Z (approximate: the earliest file write in the plan's set is 11:01:14Z, preceded by the one `go get` cycle)
- **Completed:** 2026-09-15T11:10:00Z
- **Ledger base:** recorded 11:00:53Z, immediately before the first task commit
- **Tasks:** 3
- **Files modified:** 8 (4 created, 4 modified; ~773 insertions)

## Accomplishments

- `internal/git/log.go` grows `startGitIn` and `gitStream`: the pipe-shaped sibling of `runGitIn`, setting `cmd.Dir` and `gitEnv()` the same way and handing back stdin, stdout and the process instead of a finished buffer. Its doc comment names the invariant it exists to protect — a caller that builds its own command loses the three environment variables that make the package read-only, silently.
- `internal/git/head_tree.go` walks one commit's tree with `ls-tree -r -z`, splits each record at its first tab, and yields only regular-file blobs. Paths containing a tab, a newline, a space or a directory separator all survive the round trip because nothing quotes, escapes or splits on whitespace.
- `internal/git/blobs.go` starts one `cat-file --batch` and frames its replies by the size each header declares: `io.ReadFull` for the body, exactly one delimiter after it, and nothing consumed at all for a miss. A missing object returns `ErrObjectMissing` and leaves the batch usable; any other failure reaps the process and poisons the batch, because the reply stream has lost its place.
- `go.mod` carries `github.com/hhatto/gocloc` v0.7.0 as a direct require, fetched once at its audited version, with `GOPROXY=off go build ./...` proven green afterwards and the module-graph test holding the closure at 177 packages with no network capability in it.
- The tests are pinned by the three failures this class of code actually has, each demonstrated rather than asserted: dropping `-z` makes git quote `"tab\there.txt"` and the walk fails on the truncated record; a short read fails the 4 MiB blob; and consuming one byte past a missing object's header wedges the reader on its next read, which is what the valid-miss-valid sequence exists to catch.

## Task Commits

Each task was committed atomically:

1. **Task 1: Fetch gocloc once, then prove the build survives with downloads off** - `294cb57` (chore)
2. **Task 2: The stdin seam, the commit's file walk, and the batch content reader** - `4ae8e3e` (feat)
3. **Task 3: Pin the framing — the tests that make the batch reader trustworthy** - `d46d5bf` (test)

**Plan metadata:** committed after this SUMMARY (docs: complete plan)

**Checkpoint gate:** none — `grep -c 'type="checkpoint'` on the plan returns 0, and auto mode is off (`_auto_chain_active` and `auto_advance` both false, `human_verify_mode` = end-of-phase). Pattern A: all three tasks executed in one pass, no halt.

## Files Created/Modified

- `internal/git/log.go` — `gitStream`, `startGitIn`, `describe`/`stderrText`/`wrap`/`wait`, and the rule that stderr is only read after the process is reaped
- `internal/git/head_tree.go` — `TrackedBlob` and `HeadTree`: `-r -z` listing, first-tab split, modes 100644/100755 only
- `internal/git/blobs.go` — `ErrObjectMissing`, `BlobBatch`, `NewBlobBatch`, `Read`, `Close`, `fail`
- `internal/git/head_tree_test.go` — `TestHeadTree` (awkward names; symlink and gitlink) and `TestHeadTreeCoherence` (D-14), plus the `enumerate`, `head`, `sortedPaths`, `blobOID` helpers
- `internal/git/blobs_test.go` — `TestBlobBatch` (seven subtests), plus `hashObject`, `newBatch`, `makeBlob`, `firstDifference`
- `go.mod`, `go.sum` — `github.com/hhatto/gocloc v0.7.0` as a direct require, with its two indirect companions
- `test/network_test.go` — the closure count re-measured to 177 with the reason recorded beside it

## Decisions Made

- Symlinks and gitlinks are not files: the walk yields 100644 and 100755 only, and the test states that contract instead of leaving it to the reader.
- The new traversals stream through the new seam rather than buffering through `runGitIn`, so a tree or a blob never has to fit in memory as a whole.
- A miss is an answer and a framing error is terminal; only the second reaps the process and poisons the batch.
- `Read` refuses an object name carrying a newline rather than letting it become two requests.
- The gate on `exec.Command` is a non-test property; the fixtures' own scratch repositories are not the seam's business.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] `go mod tidy` drops the requirement the plan's own acceptance criterion depends on**

- **Found during:** Task 1, running the plan's action sequence verbatim
- **Issue:** The plan says to fetch the package and tidy, then assert a *direct* require in `go.mod`. Since no package imports gocloc yet, `go mod tidy` removes it entirely — the plan's command sequence cannot produce its own acceptance criterion. Re-running `go get` restores it but marks it `// indirect`, and `go mod edit -require` alone preserves that marker.
- **Fix:** `go mod edit -droprequire=github.com/hhatto/gocloc` followed by `go mod edit -require=github.com/hhatto/gocloc@v0.7.0`, which records the direct require. Verified afterwards that the marker survives `GOPROXY=off GOFLAGS=-mod=mod go build ./...`, `GOPROXY=off go build ./...` and plain `go build ./...` (all exit 0). 05-04 should re-run `go mod tidy` once the walk imports gocloc; nothing else will tidy this lazily.
- **Files modified:** `go.mod`, `go.sum`
- **Committed in:** `294cb57` (Task 1)

**2. [Rule 1 - Bug] The recorded import-closure count named the wrong cause**

- **Found during:** Task 1, re-measuring the closure as the plan requires
- **Issue:** The plan and RESEARCH both predicted the count would grow because gocloc's packages enter the closure. Measured: 177 packages, and **no** gocloc, go-enry or go-oniguruma member is in it, because a requirement no package imports contributes nothing. The +1 (176 → 177) is 05-01's new `internal/measured` package, which is reachable from `cmd/efx-next`.
- **Fix:** Updated the comment beside `networkAllowlist` to 177 with that explanation, rather than to a number the toolchain did not report. The allowlist itself is unchanged, and `crypto/tls` remains absent.
- **Files modified:** `test/network_test.go`
- **Committed in:** `294cb57` (Task 1)

**3. [Rule 2 - Correctness] The mode filter excludes gitlinks as well as symlinks, and the test states it**

- **Found during:** Task 2, reconciling the plan's action text ("a symlink must not be presented as a readable file") with Task 3's behaviour bullet ("enumerates the symlink's blob as distinct from its target")
- **Issue:** The two readings disagree, and the resolution decides whether one path per symlink is counted as a file. A gitlink has the same character and was not named in either.
- **Fix:** Only 100644 and 100755 are yielded. `TestHeadTree`'s second subtest commits a symlink and a gitlink, proves both are in the tree (`ls-tree` shows `120000 blob` and `160000 commit`), asserts neither is yielded, and asserts the symlink's target still is — so the contract is written down rather than incidental, and a future change to it fails a test.
- **Files modified:** `internal/git/head_tree.go`, `internal/git/head_tree_test.go`
- **Committed in:** `4ae8e3e`, `d46d5bf`

---

**Total deviations:** 3 auto-fixed (1 blocking, 1 bug, 1 correctness)
**Impact on plan:** No scope creep and no architectural change. Deviation 1 is the plan's own command sequence being insufficient for its acceptance criterion; 2 is a stale measurement this plan was required to re-take anyway; 3 resolves an ambiguity the plan left open in the direction that keeps a symlink from being measured as its target's contents.

## Issues Encountered

- **The mutation probes, and one of them hanging.** Three probes were run against the committed code and the file restored after each: (a) removing `-z` from the `ls-tree` argv made git quote the awkward names and all three tests failed with the quoted record named in the message; (b) the missing-object branch was made to consume a stray byte, at which point the desync test did not fail but **blocked** — the buffered reader waited for a reply that only the next request could provoke, and the request could not be sent. The probe was killed after ~6 minutes rather than waited out to `go test`'s 10-minute timeout; the test as written cannot pass with that mutation. Both files were restored with `git checkout -- <path>` and re-verified green (`3` PASS lines from the named-test gate, `go test ./internal/git/ -count=1` ok).
- **Estimate against actuals.** The plan estimated 58,000 tokens for 3 tasks; the realized diff is 33,491 characters, i.e. 8,373 on the same instrument (chars/4 over `git diff edf3f09..HEAD`). The gap is roughly 7×, and it is not rounded here: the diff instrument measures the artifact, not the executor's reading and probing, and this plan's cost sat mostly in establishing git's actual output grammar for `ls-tree -r -z` and `cat-file --batch` beforehand. Recorded as a calibration point rather than as a match.
- **Untracked `.planning/milestone.lock`:** the GSD runtime artifact already logged in this phase's `deferred-items.md` by 05-01 (session id + pid, the same class as `.planning/state.json`). Left alone and not committed. No new deferred items were found, so `deferred-items.md` was not modified and no `.planning/WINDOWS.md` entries were added — there are no stubs, skipped tests, `TODO`s or unrun `<verify>` commands in this plan's output.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- 05-04 has both halves it needs: `HeadTree` yields the object ids at a named commit, and `BlobBatch` returns their bytes byte-exactly for any content, including a multi-megabyte single line, so exclusions and language detection can be built on the pair without re-litigating the git invocation.
- `startGitIn` is the only way to start git with pipes; a second batch reader (a diff or blame walk, say) must frame its replies the way `blobs.go` does or it will desynchronize on the first miss.
- `go mod tidy` must be re-run once the walk imports gocloc; until then the requirement is kept in `go.mod` deliberately, and `GOPROXY=off go build ./...` is the check that the offline promise survived the addition.
- KPI-02 is **not** marked complete. It is claimed by 05-02, 05-04 and 05-05, and its text is about the dashboard showing a lines-of-code figure — which does not exist yet. Marking it here would check a box for a figure no view renders; it should be marked when the last of the three lands.

---
*Phase: 05-measured-kpis-hardening*
*Completed: 2026-09-15*

## Self-Check: PASSED

- Files: all 4 created files and this SUMMARY verified present on disk; `git status --short` shows no modified file outside the plan's `files_modified` set.
- Commits: `294cb57`, `4ae8e3e`, `d46d5bf` all verified present in `git log --all`.
- Ledger: `git rev-list --count edf3f09..HEAD` = 3, matching the three task commits recorded above.
- Verification: `go build ./...`, `go vet ./...`, `gofmt -l` and `GOPROXY=off go build ./...` clean; the named-test gate prints 3 PASS lines, the coherence gate 1, `go test ./internal/git/ -count=1` ok, and `go test ./test/ -run TestBinaryHasNoNetworkDeps -count=1` ok with the closure at 177 packages.
