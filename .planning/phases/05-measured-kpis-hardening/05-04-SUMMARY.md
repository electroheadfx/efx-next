---
phase: 05-measured-kpis-hardening
plan: 04
subsystem: measured-kpis
tags: [go, gocloc, lines-of-code, git-blobs, exclusion-chain, commit-scoped]

requires:
  - phase: 05-measured-kpis-hardening
    provides: "git.HeadTree and git.BlobBatch — the commit-scoped tree walk and the object reader (05-02); this plan is their first real caller"
  - phase: 05-measured-kpis-hardening
    provides: "Config.Exclude and the package's sentinel error vocabulary (05-03)"
provides:
  - "LOCResult — three figures plus the four lists that say what is missing from them, and the commit they describe"
  - "Loc(ctx, root, commit, cfg) — the commit-scoped counting walk"
  - "Excluder and Decision — D-16's four-class exclusion chain in two stages, with per-rule attribution"
  - "LanguageFor — the guarded language resolver, and the panic it keeps unreachable"
affects: [05-05, 05-07]

actuals:
  tokens: 14881
  tasks: 3
  commits: 3
plan_head_before: 18f23c78736b5fb85c4f2e84172e3a65e1f86e87

tech-stack:
  added: []
  patterns:
    - "Two-stage decision: a free stage that decides before any I/O, then a paid stage that only ever sees survivors"
    - "Negative space as a result type: a figure's omissions are carried structurally, so a total cannot travel without them"
    - "Guard-before-call: an API that panics on a precondition is reached only through a helper that returns whether the precondition holds"

key-files:
  created:
    - internal/measured/exclude.go
    - internal/measured/exclude_test.go
    - internal/measured/language.go
    - internal/measured/loc.go
    - internal/measured/language_test.go
    - internal/measured/loc_test.go
    - internal/measured/testdata/locfix/README.md
  modified: []

key-decisions:
  - "The exclusion chain is two methods rather than one, because its stages cost different things: Path decides without reading a byte, Content inspects a blob head. The blob read is therefore gated by the free decision, which is the performance contract stated as a type."
  - "Directory rules match a contiguous run of whole path components, so both `vendor/` and a configured `tools/fixtures/` are the same kind of rule and `vendorish/`, `fixtures/` and `tools/` are none of them. Prefix matching is banned in the file and the ban is gated by a grep."
  - "A configured entry that names no path component is dropped rather than kept: an empty component run is contained in every path, so keeping it would silently measure nothing."
  - "The over-cap detector is two independent signals rather than the length-versus-sum comparison the plan sketched. A counting reader catches any early stop — which is the actual fault — and a line-length check closes the one case the byte count cannot see: a blob of exactly the scanner's cap with no line break, which the library consumes in full and then refuses to tokenize."
  - "A partially counted file contributes nothing to any total and is not in Files. A truncated count is not a smaller count, it is a wrong one."
  - "Resolution happens before counting and after content exclusion, so a file that is both over-cap and of an unresolvable language lands in Unresolved — the residual risk T-05-20 already states."
  - "A third top-level test, TestLocFailures, covers the absent-object outcome the plan's behaviour block requires. The four-step chain reaches exclusion and resolution but never a failure, and an untested list is a list that can silently stop being filled."

requirements-completed: []

coverage:
  - id: D1
    description: "D-16's four exclusion classes as a fixed-order chain — built-in directories, built-in suffixes, configured entries, then content markers — each decision attributed to the rule that made it"
    requirement: "KPI-02"
    verification:
      - kind: unit
        ref: "internal/measured/exclude_test.go#TestExcludeChain"
        status: pass
      - kind: unit
        ref: "internal/measured/exclude_test.go#TestExcludeRulesAreStated"
        status: pass
    human_judgment: false
  - id: D2
    description: "A language resolver that reports whether it resolved before the counter is reached, so the library's documented nil-language and nil-options panics are unreachable"
    requirement: "KPI-02"
    verification:
      - kind: unit
        ref: "internal/measured/language_test.go#TestLanguageFor"
        status: pass
    human_judgment: false
  - id: D3
    description: "A commit's blobs counted into code, comment and blank, with excluded, unresolved, failed and partial files each named and none folded into a total"
    requirement: "KPI-02"
    verification:
      - kind: integration
        ref: "internal/measured/loc_test.go#TestLocExclusions"
        status: pass
      - kind: integration
        ref: "internal/measured/loc_test.go#TestLocFailures"
        status: pass
    human_judgment: false
  - id: D4
    description: "The figure is a function of the commit alone: an uncommitted edit cannot move it and two runs agree down to list order, which is what makes 05-05's cache correct rather than merely fast"
    requirement: "KPI-02"
    verification:
      - kind: integration
        ref: "internal/measured/loc_test.go#TestLocDeterminism"
        status: pass
      - kind: integration
        ref: "go test ./internal/measured/ -count=1 -race"
        status: pass
    human_judgment: false

duration: 12min
completed: 2026-09-15
status: complete
---

# Phase 05 Plan 04: A commit's lines of code, counted from its blobs

**LOCResult and Loc(): a commit's blobs counted into code, comment and blank through a two-stage exclusion chain, with every excluded, unresolved, unreadable and partially scanned file named in the result rather than absorbed into a total.**

## Performance

- **Duration:** ~12 min
- **Started:** 2026-09-15T12:30:54Z
- **Completed:** 2026-09-15T12:45:00Z
- **Tasks:** 3
- **Files modified:** 7 created, 0 modified

## Accomplishments

- **The exclusion chain (D-16), split by cost.** `Excluder.Path` applies the built-in directory rules, the built-in filename rules and the user's configured entries without reading a byte; `Excluder.Content` inspects a blob's head for the generated-file markers and is only ever handed a file the first stage admitted. Directory rules match a *contiguous run of whole path components*, so `vendor/` catches `a/b/vendor/x.go` and leaves `vendorish/` alone, and a configured `tools/fixtures/` is the same kind of rule applied by the same matcher.
- **The figure is three numbers, read from the commit.** `Loc(ctx, root, commit, cfg)` walks `git.HeadTree`, gates every blob read behind the path stage, and counts through `gocloc.AnalyzeReader` with a single non-nil options value built once for the walk.
- **Every shortfall is structural.** `LOCResult` carries `Excluded` (with the rule that decided), `Unresolved`, `Failed` (with a closed-vocabulary reason) and `Partial`, all non-nil even when empty. A file in any of the four lists contributes to nothing; `Files` counts only files that were counted. A renderer holding this value cannot present the figure as complete without also holding what it left out (T-05-24).
- **The library's two panics are unreachable.** `LanguageFor` returns `(*gocloc.Language, bool)`, so there is no way to hand the counter a nil language, and the options value is constructed once and never nil (T-05-19).
- **The silent truncation is detected.** The library's scanner stops on a line past its one-megabyte cap without reporting an error, returning a short count as though the file had ended. Two independent detectors catch it and the path is reported as partial (T-05-20).
- **The contract is pinned against a real repository.** A temp repo built commit by commit, asserted after each step: a hand-counted baseline (4 code, 2 comment, 1 blank), a vendored tree at two depths, a minified bundle and a generated file each by its own rule, an unresolvable extension, an over-cap line, a tree of nothing but excluded files, a deleted blob object, and two runs over one commit compared whole with `MeasuredAt` the only field excluded.

## Task Commits

Each task was committed atomically:

1. **Task 1: The exclusion chain — four rules, a fixed order, each attributable** - `f877c14` (feat)
2. **Task 2: Resolve the language, then count the blob, with every shortfall recorded** - `1760a1c` (feat)
3. **Task 3: Prove the figure — the fixture tree, the traps, and determinism** - `9fc607b` (test)

**Plan metadata:** `docs(05-04): complete ...` (final commit of this plan)

## Files Created/Modified

- `internal/measured/exclude.go` — `Decision`, `Excluder`, `NewExcluder`, the two stages, the exported built-in rule lists and the closed rule vocabulary
- `internal/measured/exclude_test.go` — `TestExcludeChain` (the four classes plus their named near-misses) and `TestExcludeRulesAreStated`
- `internal/measured/language.go` — the once-built registry, `namedFiles`, `LanguageFor` and its two lookups in order
- `internal/measured/loc.go` — `Exclusion`, `Failure`, the `Reason*` constants, `LOCResult`, `Loc`, and the two over-cap detectors
- `internal/measured/language_test.go` — `TestLanguageFor`, including the unresolved case asserted as distinguishable from a zero-valued language
- `internal/measured/loc_test.go` — the temp-repo fixture, `TestLocExclusions`, `TestLocDeterminism`, `TestLocFailures`
- `internal/measured/testdata/locfix/README.md` — why the fixture is temporary rather than checked in

## Decisions Made

- **The chain is two methods, not one.** Splitting `Path` from `Content` is what makes "the blob read is gated by the free decision" visible in the code's shape rather than a comment someone has to trust.
- **Prefix matching is banned and the ban is gated.** `grep -v '^//' internal/measured/exclude.go | grep -c 'strings.HasPrefix'` must print `0`: a prefix test cannot tell `vendor/` from `vendorish/`. It prints 0.
- **An entry naming no path component is dropped.** `exclude: [""]` would otherwise name the component run every path contains, and the tool would measure nothing at all while looking configured.
- **The over-cap detector is stronger than the plan sketched.** The plan offered "compare the declared byte length against the sum the library reports"; that misses a file whose count is small but not obviously wrong. Instead a counting reader reports when the counter consumed less than the blob's length — the actual fault, robust to any early stop — and a line-length check against the library's cap closes the one case the byte count cannot see (a blob of exactly the cap with no line break, consumed in full and then refused). Both, and what neither can see, are stated at the code.
- **The generated marker is recognised only in the leading 4 KiB.** A whole-file scan would exclude this project's own tests, which quote the markers while asserting the rule works. The bound and its reason are at the constant and pinned by a near-miss subtest with a >4 KiB filler.
- **`namedFiles` restates the library's name-only rules.** The library resolves `Makefile` and `pom.xml` itself, but in a function that also opens the file to read a shebang — a working-tree read D-14 forbids — so the name half is restated and the reading half left out. `pom.xml` resolving to Maven rather than XML is asserted.
- **A third top-level test, `TestLocFailures`,** covers the absent-object outcome the plan's behaviour block requires; the four-step chain reaches exclusion and resolution but never a failure.

## Deviations from Plan

None — plan executed exactly as written.

No file outside the plan's `files_modified` set was touched by any of the three task commits, and no deviation rule (1–4) was invoked.

## Issues Encountered

- **A resolver bug the plan's own gate structure would not have caught, found before Task 2 was committed.** `extensionKey` returned the extension table's *value* (a language name) where `languageFor` expected a *key*, so `LanguageFor("x.go")` reported unresolved for every file. `go build`, `go vet` and the package's existing suite were all green — the counting tests that would have caught it are Task 3's, and they did not exist yet. Found by a scratch test written to sanity-check the over-cap detector before committing, and deleted in the same step. Fixed in the Task 2 commit.
- **`gocloc` needed no module change.** It was already a direct requirement from 05-02, so `go build` resolved it offline with nothing to tidy. T-05-SC's prohibition on `go get` and `go mod tidy` was honoured: neither was run.
- **One out-of-scope observation, logged not fixed.** `internal/measured/model.go`'s package doc still claims "nothing here performs I/O", which 05-03's `config.go` and `runner.go` already made false and `loc.go` does not restore. `model.go` is not in this plan's file set and the divergence predates it. Recorded in `deferred-items.md`; 05-05 is the natural place to correct it.

## User Setup Required

None — no external service configuration required. No package was installed; `github.com/hhatto/gocloc` was already a direct dependency at the version 05-02 fetched under the RESEARCH package-legitimacy audit, and it resolves from the local module cache.

## Verification

Every gate the plan names, run against the tree as committed:

| Gate | Result |
|------|--------|
| `go build ./... && go vet ./...` | clean |
| `go test ./internal/measured/ -run TestExclude -count=1 -v` | PASS — all six subtests, including the `vendorish` and non-minified near-misses |
| `grep -v '^//' internal/measured/exclude.go \| grep -c 'strings.HasPrefix'` | `0` |
| `go test ./internal/measured/ -run TestExclude -count=1 -race` | green |
| `go test ./internal/measured/ -count=1` (whole package) | green |
| `grep -v '^//' internal/measured/loc.go \| grep -c 'gocloc.AnalyzeFile\|gocloc.NewProcessor'` | `0` |
| `grep -v '^//' internal/measured/loc.go \| grep -c 'os\.Open\|os\.ReadFile\|filepath\.Walk'` | `0` |
| `go test ./internal/measured/ -run TestLoc -count=1 -v` | PASS — every named case including unchanged-after-edit and determinism |
| `go test ./internal/measured/ -count=1 -race` | green |
| `go test ./internal/measured/ -run TestLoc -count=1 -timeout 120s` | green, well inside the bound |
| `go test ./internal/git/ ./internal/tui/ -count=1` | green — this plan changes nothing outside `internal/measured` |
| `go test ./... -count=1` | green (whole module) |
| `gofmt -l internal/measured/` | no output |

## Next Phase Readiness

05-05 renders the figure and owns the cache. It receives:

- `LOCResult` with `Code`, `Comment`, `Blank`, `Files` and the four transparency lists, plus `Commit` and `MeasuredAt` — the two fields KPI-06's provenance rule and 05-05's cache need.
- `Loc(ctx, root, commit, cfg)`, which constructs and closes its own `BlobBatch`. If 05-05 wants to own the batch's lifetime across recomputations, the walk's body is already separable from the batch's construction; nothing else would change.
- The D-08 invalidation is a HEAD-identity check against `LOCResult.Commit` — the figure is a pure function of the commit, asserted by `TestLocDeterminism`.

**One requirement is deliberately not closed here.** `KPI-02` is claimed by four plans (05-02, 05-05, 05-07 and this one), so `requirements.ready-ids` returns it **blocked** and `requirements-completed` is empty. This plan builds the counting half of KPI-02 (the three figures, the exclusions, the commit scoping); the caching and the off-the-UI-thread parts belong to 05-05. Marking it complete here would close a requirement three other plans still own.

## Self-Check

Verified after writing this file:

- Every file listed under Key Files exists.
- Every commit hash listed under Task Commits exists and is reachable from HEAD.
- `commits: 3` is measured from `gsd-plan-head-before-05-04`, not narrated.

## Self-Check: PASSED
