---
phase: 05-measured-kpis-hardening
plan: 09
subsystem: measured
tags: [go, measured-kpis, exclusion, exclude-config, kpi-02, gap-closure, readme-contract, path-matching, threat-mitigation]

requires:
  - phase: 05-measured-kpis-hardening
    provides: "The exclusion chain this plan extends: NewExcluder's reduction of every entry to a directory run, pattern.matches, dirSegments/baseName, Path's fixed order and the per-path rule attribution the result carries (05-04)"
  - phase: 05-measured-kpis-hardening
    provides: "measured.Load's acceptance of any scalar in the exclude list, whose refusal message's own example is the README's line — the loader is deliberately not where this was fixed (05-03, 05-04)"

provides:
  - "fileRule and reduceEntry — the file reading every configured entry now gets, in the two forms the README's example and an ordinary entry take: a `*`-leading last component becomes a basename suffix, any other last component an exact, case-sensitive basename, with the leading components held as a run anchored at the file's own directory"
  - "splitComponents — one split of an entry, shared by the directory and the file readings, so `./main.go` and `main.go` cannot diverge"
  - "The fourth stage of Path's order — built-in directories, built-in suffixes, configured directories, configured files — additive by construction, so no path excluded before this plan changes the rule it reports"
  - "anchors — the suffix-of-segments matcher, with its contrast against pattern.matches written into both comments"
  - "The three degenerate-entry guards: a trailing slash and a bare `*` keep no file reading, and an entry naming no component is still dropped"
  - "The README's exclude paragraph, one clause per reading and exhaustive, with the example block unchanged"
  - "TestLocREADMEExample and locAtWith — the README's own example loaded from a real .efx-next.yaml and walked to a real figure"

affects: [05-10, 05-VERIFICATION]

actuals:
  tokens: 6810
  tasks: 3
  commits: 3
plan_head_before: 0ea7b44a38ec2f301e41b91eed662fb0e616db94

tech-stack:
  added: []
  patterns:
    - "A rule is added beside an existing one, never in front of it: the file reading is a fourth stage after the configured directory reading, so the change can only ever exclude more and can never rewrite a number's existing explanation"
    - "A matcher's difference is carried in its comment: matches searches for a run anywhere in the segment list (a vendored directory is vendored at any depth) while anchors requires the run to end at the file's own directory — collapsing the two over-excludes invisibly, which is the failure mode this whole plan removes"
    - "One reduction of an entry feeds every reading of it: a single split (splitComponents) so the directory and file readings cannot interpret one spelling two ways"
    - "A test whose subject a built-in rule would mask is written with a tail no built-in carries, and its comment records why — `.gen.go`, never `.pb.go`, because on a path both rules match the two are indistinguishable"

key-files:
  created: []
  modified:
    - internal/measured/exclude.go
    - internal/measured/exclude_test.go
    - internal/measured/loc_test.go
    - README.md

key-decisions:
  - "The file reading is a fourth stage of Path's order, after the configured directory reading — additive by construction, so a path excluded before this plan is excluded after it under the same rule and no existing number's explanation changes (A-05-24 and the plan's fourth prohibition)"
  - "One split of an entry feeds both readings (splitComponents): `./main.go` reduces to `main.go` under the root in the file reading exactly as it already did in the directory reading, so one spelling cannot be two rules"
  - "The file reading anchors its leading components at the file's own directory where pattern.matches searches anywhere, and both comments state the contrast, because a reader who collapses them over-excludes invisibly (T-05-45)"
  - "The basename comparison is exact bytes, case-sensitive and never folded, deliberately shared with the built-in suffix rules: two rules spelled alike behaving differently is a trap, so `MAIN.GO` is not `main.go` for either"
  - "Degenerate entries keep no file reading, each guard named for what it prevents: a trailing slash is the directory it already is, and a bare `*` would match every basename and silently measure nothing (T-05-47) — `*` goes on matching nothing, as it does today"
  - "The reported rule is the user's own spelling, so the configured-file cases use a tail no built-in carries: `.pb.go` would have passed whether or not the configured entry worked, which is exactly how the defect survived 05-04"
  - "The README's example block is untouched and the new test loads it from a real file: the example was always right and the code was wrong, so the test proves the documented example is truthful end to end — and its comment says it does not by itself prove the configured entry did the work"

patterns-established:
  - "Additive rule stages: a new reading is consulted after every existing one and owns its own reported spelling"
  - "Guards for degenerate input are stated as what they prevent, not as what they allow"
  - "Documentation and code are joined by a test that walks the documented example, not by prose that agrees with itself"

requirements-completed: [KPI-02]

coverage:
  - id: D1
    description: "A configured entry whose last component begins with `*` excludes files by basename suffix at any depth, and the exclusion reaches the figure: the file is absent from the totals and present in LOCResult.Excluded under the user's own spelling"
    requirement: "KPI-02"
    verification:
      - kind: unit
        ref: "internal/measured/exclude_test.go#TestExcludeChain (subtest: a configured entry beginning with * leaves out files by their name, at any depth)"
        status: pass
      - kind: unit
        ref: "internal/measured/loc_test.go#TestLocExclusions (subtest: a file the user's own entry names is left out of the figure, and the figure does not move)"
        status: pass
    human_judgment: false
  - id: D2
    description: "An entry naming a file by its own name leaves exactly that file out: `main.go` and `cmd/efx-next/main.go` excluded while `main_test.go`, `domain.go`, `main.go.bak` and `MAIN.GO` are admitted; `gen/main.go` excludes `gen/main.go` and `a/gen/main.go` but not `other/main.go`, `gen/deep/main.go` or `gen/main.go.bak`; `./main.go` behaves as `main.go`"
    requirement: "KPI-02"
    verification:
      - kind: unit
        ref: "internal/measured/exclude_test.go#TestExcludeChain (subtests: a configured entry naming a file excludes exactly that file; a path-qualified entry anchors its file under the directory it names; a leading ./ is the root, not a directory component)"
        status: pass
    human_judgment: false
  - id: D3
    description: "No path excluded before this plan changed the rule it reports, and no degenerate entry over-excludes: a configured vendor/ or app.min.js is reported under the built-in rule that fires first, and `*`, `spikes/` and entries naming no component keep excluding nothing"
    requirement: "KPI-02"
    verification:
      - kind: unit
        ref: "internal/measured/exclude_test.go#TestExcludeChain (subtests: a configured entry is outranked by the built-in rule that also matches; a degenerate entry keeps no file reading, so nothing is silently left out; the first rule to match is the one reported)"
        status: pass
      - kind: unit
        ref: "internal/measured/exclude_test.go#TestExcludeRulesAreStated"
        status: pass
    human_judgment: false
  - id: D4
    description: "The README states all three readings exhaustively and its example is a tested example: the documented exclude line is loaded from a real .efx-next.yaml and walked, leaving the vendored file and the protobuf file out under vendor/ and *.pb.go, with the example block unchanged"
    requirement: "KPI-02"
    verification:
      - kind: unit
        ref: "internal/measured/loc_test.go#TestLocREADMEExample"
        status: pass
      - kind: automated_ui
        ref: "grep -c 'path components or globs' README.md  # prints 0"
        status: pass
      - kind: automated_ui
        ref: "grep -c '\"vendor/\", \"\\*.pb.go\"' README.md  # prints 1"
        status: pass
    human_judgment: false
  - id: D5
    description: "The package and its neighbours stay green: build, vet, the whole measured suite under -race, and the two packages that consume it"
    verification:
      - kind: other
        ref: "go build ./... && go vet ./... && go test ./internal/measured/ -count=1 -race"
        status: pass
      - kind: other
        ref: "go test ./internal/tui/ ./internal/git/ -count=1"
        status: pass
    human_judgment: false

duration: 8min
completed: 2026-09-15
status: complete
---

# Phase 05 Plan 09: File-Shaped Exclusions Honoured Summary

**A configured `exclude:` entry naming a file now excludes it — by basename suffix or exact name, at any depth or under the directory the entry names — with the user's own spelling carried to `LOCResult.Excluded`, every previously excluded path keeping its rule, and the README's own example walked end to end**

## Performance

- **Duration:** 8 min (measured from the plan ledger's base `0ea7b44` to the third task commit)
- **Started:** 2026-09-15T15:50:45Z (ledger base `0ea7b44`)
- **Completed:** 2026-09-15T15:58:54Z
- **Tasks:** 3 of 3
- **Files modified:** 4 (all in the plan's `files_modified` set)

## Accomplishments

- Gap 2 of `05-VERIFICATION.md` is closed and `05-REVIEW.md`'s CR-01 Blocker is repaired: the file-shaped entry the README has always shown is now a rule the chain can match. `exclude: ["vendor/", "*.pb.go"]` reaches `NewExcluder` as two readings of each entry — a directory run and a file rule — and the file rule decides for `api/service.pb.go` under the user's spelling rather than by the accidental coincidence of a built-in suffix.
- The change is additive in the strong sense the plan demanded: the directory reading keeps the third stage of `Path`'s order and the file reading is a fourth, so no path excluded before this plan changes the rule it reports. A configured `vendor/` is still reported as the built-in `vendor/`, a configured `app.min.js` as `*.min.js`, and the first-rule-reported subtest keeps its expectations untouched.
- The two failure modes that would have made the fix worse than the defect are named and guarded rather than left to the reader: the file reading anchors its leading components at the file's own directory (`anchors`) where the directory reading searches anywhere (`matches`), and a degenerate entry — a trailing slash, a bare `*`, an entry naming no component — keeps no file reading at all, so `*` still excludes nothing instead of the whole repository.
- The masking that let the defect survive 05-04 is now recorded where it did the damage: the configured-file tests use `.gen.go`, never `.pb.go`, and the case's comment says why — the built-in suffix carries `.pb.go` and runs first, so a test written with it would pass whether or not the configured entry worked at all.
- The README's contract, its example and the code are one thing: the paragraph states all three readings in one exhaustive sentence, the example block is byte-for-byte unchanged (the example was always right), and `TestLocREADMEExample` loads that exact line from a real `.efx-next.yaml` and walks a real commit — leaving the vendored file and the protobuf file out of the totals and listed in `Excluded` under `vendor/` and `*.pb.go`. The test's comment separates the claim it proves (the documented example is truthful end to end) from the one Task 1's `.gen.go` case proves (the configured entry did the work).

## Task Commits

Each task was committed atomically:

1. **Task 1: A file-shaped configured entry excludes files, end to end through the walk** — `3ee2466` (feat)
2. **Task 2: The exact-basename and path-qualified readings, with their bounds** — `c7a4e1c` (refactor)
3. **Task 3: The README's contract and the README's example are the same thing as the code** — `9176476` (docs)

**Plan metadata:** the SUMMARY commit follows this file.

## Files Created/Modified

- `internal/measured/exclude.go` — `fileRule` (name, anchored directory run, literal, exact) beside `suffixRule`; the `files` field with the order contract on it; `entryRules` and `reduceEntry`, the two reductions and the three guards in one function; `splitComponents`, the one split both readings use; `pattern.matches`'s comment extended with the contrast against the new matcher; `fileRule.matches` and `anchors`; `Path`'s fourth stage and its updated doc naming the four-step order and the additivity guarantee.
- `internal/measured/exclude_test.go` — seven new subtests under `TestExcludeChain`: the `*`-leading form and its near-misses with the masking comment, the exact-basename form with its admits and rejects side by side, the path-qualified form and its three ways of being beside rather than inside the entry, the leading `./`, built-in precedence, an entry naming nothing in the tree, and the degenerate entries (`*`, `spikes/`, the empty-run spellings).
- `internal/measured/loc_test.go` — `locAtWith`, the config-carrying sibling of the untouched `locAt`; the configured-entry figure leg and the names-nothing shadow case inside `TestLocExclusions`; `TestLocREADMEExample`.
- `README.md` — the `exclude` paragraph, now one clause per reading (trailing slash a directory at any depth, `*`-leading a filename suffix, any other entry a file by its own name under the directories before it), with the closing sentence about the figure naming what was left out kept.

## Decisions Made

- The file reading is the fourth stage of `Path`'s order, after the configured directory reading: additive by construction, so the change can only ever exclude more and no existing number's explanation is rewritten (A-05-24; the plan's fourth prohibition).
- One split of an entry feeds both readings (`splitComponents`): `./main.go` reduces to `main.go` under the root in the file reading exactly as it already did in the directory reading, so one spelling cannot be two rules.
- The file reading anchors its leading components at the file's own directory where `pattern.matches` searches anywhere, and both comments state the contrast — a reader who collapses them over-excludes invisibly, which is the failure mode this plan exists to remove (T-05-45).
- The basename comparison is exact bytes, case-sensitive and never folded, deliberately shared with the built-in suffix rules: two rules spelled alike behaving differently is a trap, so `MAIN.GO` is not `main.go` for either.
- Degenerate entries keep no file reading, each guard named for what it prevents: a trailing slash is the directory it already is, and a bare `*` would match every basename and silently measure nothing (T-05-47) — `*` goes on matching nothing, as it does today.
- The reported rule is the user's own spelling, so the configured-file cases use a tail no built-in carries: `.pb.go` would have passed whether or not the configured entry worked, which is exactly how the defect survived 05-04.
- The README's example block is untouched and the new test loads it from a real file: the example was always right and the code was wrong, so the test proves the documented example is truthful end to end — and its comment says it does not by itself prove the configured entry did the work.

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

- The boundary between Task 1 and Task 2 is a commit artifact rather than a scope line: both task texts touch the file reading, so Task 1 delivered the machinery (both forms, the guards, the suffix-form tests and the figure leg) and Task 2 unified the split into `splitComponents`, moved the trailing-slash guard onto the spelling, wrote the anchored matcher's comment against `pattern.matches`, and added the exact-basename and path-qualified bounds with the silent-entry walk leg. Every file both tasks list is in the plan's `files_modified` set, and Task 3's commit carries `README.md` and `loc_test.go` only, because `exclude_test.go` was complete after Task 2.
- The dispatch's git snapshot named HEAD as `3d8d19b`; the live HEAD at execution start was `0ea7b44` (05-08's tracking commit, committed after the snapshot). The plan ledger recorded `0ea7b44`, and every count here — three task commits — is measured against it.
- `.planning/milestone.lock` is present and untracked in the working tree. It is pre-existing, was not created or touched by this plan, and was deliberately left neither staged nor removed.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- Gap 2 of `05-VERIFICATION.md` is closed: a file-shaped entry is honoured and reported under the user's own spelling, the example the README has always shown is the tested example, and every path excluded before this plan still reports the rule it reported before.
- The attribution hop ends where the review accepted it: the rule names travel the `exclude:` list → `Excluder.files` → `Path` → `LOCResult.Excluded` route, and the recap's shortfall clause renders those counts rather than the rule names — the level `05-VERIFICATION` row 22 accepted and the `740e630` correction recorded for 05-10.
- 05-10 (wave 2, `depends_on: [05-08]`) edits `runner.go`, `recap.go`, `buildpage.go` and their tests — no file overlap with this plan. It rebases onto a chain whose configured entries now match files, with no data structure changed in shape and `NewExcluder`'s result still read-only after construction.
- The full suite is green: `go build ./... && go vet ./...` clean, `go test ./internal/measured/ -count=1 -race` in about 19 s, `go test ./internal/tui/ ./internal/git/ -count=1` both ok.

## Self-Check: PASSED

- `internal/measured/exclude.go`, `internal/measured/exclude_test.go`, `internal/measured/loc_test.go` and `README.md` all exist and are modified.
- Commits `3ee2466`, `c7a4e1c` and `9176476` exist on `gsd/phase-05-measured-kpis-hardening` (measured against the plan ledger's base `0ea7b44`).
- Working tree clean apart from the pre-existing untracked `.planning/milestone.lock`.
