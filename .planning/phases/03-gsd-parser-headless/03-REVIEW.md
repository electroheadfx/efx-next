---
phase: 03-gsd-parser-headless
reviewed: 2026-09-14T12:00:56Z
depth: standard
files_reviewed: 40
files_reviewed_list:
  - cmd/efx-next/main.go
  - go.mod
  - go.sum
  - internal/gsd/flags.go
  - internal/gsd/flags_test.go
  - internal/gsd/frontmatter.go
  - internal/gsd/frontmatter_test.go
  - internal/gsd/gsd.go
  - internal/gsd/gsd_test.go
  - internal/gsd/model.go
  - internal/gsd/order.go
  - internal/gsd/order_test.go
  - internal/gsd/phase.go
  - internal/gsd/phase_test.go
  - internal/gsd/position.go
  - internal/gsd/position_test.go
  - internal/gsd/problems.go
  - internal/gsd/roadmap.go
  - internal/gsd/scan.go
  - internal/gsd/state.go
  - internal/gsd/testdata/current/phases/02-live-log-view/02-HUMAN-UAT.md
  - internal/gsd/testdata/current/phases/02-live-log-view/02-UAT.md
  - internal/gsd/testdata/empty/ROADMAP.md
  - internal/gsd/tolerance_test.go
  - internal/gsd/uat.go
  - internal/gsd/uat_test.go
  - internal/gsd/verify.go
  - internal/gsd/verify_test.go
  - internal/gsd/vocabulary.go
  - internal/gsd/vocabulary_test.go
  - internal/gsd/walk_test.go
  - internal/render/recap.go
  - internal/render/recap_test.go
  - internal/render/recap_text.go
  - internal/render/recap_text_test.go
  - test/cli_contract_test.go
  - test/hostile_test.go
  - test/live_tree_test.go
  - test/network_test.go
  - test/readonly_test.go
findings:
  critical: 1
  warning: 1
  info: 4
  total: 6
status: issues_found
---

# Phase 3: Code Review Report

**Reviewed:** 2026-09-14T12:00:56Z
**Depth:** standard
**Files Reviewed:** 40
**Status:** issues_found

## Summary

Phase 3 delivers the GSD artifact parser (`internal/gsd`), the recap envelope and text renderer (`internal/render`), the `recap` subcommand wiring (`cmd/efx-next/main.go`), and the end-to-end acceptance suites (`test/`). The implementation is unusually careful: the torn-read retry loop (`log.GuardedExtract` + fingerprint), the Lstat-before-open refusals, the sanitize-at-entry discipline, the problem taxonomy, the BOM/CRLF handling, and the read-only proof (digest + index-mtime + lock walk) all hold up under inspection, and `go vet` plus the full package and acceptance tests run clean.

One defect is Critical: the per-phase `status` field published in `recap --json` is written twice with two different meanings, and the second write wins, so for every phase that a ROADMAP bullet names — i.e. every real phase in both live trees — the JSON publishes the ROADMAP checkbox claim and the derived vocabulary documented in `phase.go` is unreachable. The same run's text mirror contradicts its own JSON (`status: "planned"` vs `✓ 5/5 plans`). One warning covers a missing entry-type gate in the milestone ROADMAP scan; four Info items record message-only, symmetry, and residual-race observations plus one test-hardening note.

## Critical Issues

### CR-01: `phases[].status` carries two incompatible facts; the declared one silently wins

**File:** `internal/gsd/phase.go:308` (write), `internal/gsd/gsd.go:126` + `internal/gsd/roadmap.go:518-520` (overwrite), `internal/render/recap.go:322` (publication)

**Issue:** `readPhase` derives a status at `phase.go:308`:

```go
phase.Status = derivePhaseStatus(phase.Plans, verificationStatusOf(phase.Verification))
```

whose vocabulary is documented at `phase.go:23-25` as `verified`/`complete`/`in-progress`/`planned`/`empty`, "computed here and rendered by Phase 4". But `mergeInventory` merges the disk-sourced phases first and the ROADMAP-sourced phases second (`gsd.go:126`: `mergeInventory(scan.Phases, rm.Phases)`), and `fillDisplay` takes `Status` from the last non-empty source (`roadmap.go:518-520`), where `scanPhaseBullets` sets it from the checkbox alone (`roadmap.go:118-120`, `statusFromCheckbox` at `roadmap.go:407-413`). Net effect for any phase a bullet names: the derived value is thrown away and `status` becomes `"complete"`/`"planned"` — the checkbox claim. Two consequences, both provable on live trees:

1. The derived rungs `verified`, `in-progress` and `empty` are unreachable for every bullet-named phase, i.e. all 5 phases of this repository and all 23 of the predecessor tree. A phase directory with no bullet keeps the derived value, so the field mixes both vocabularies depending on how the phase was sourced.
2. In a single run of the built binary (`recap --json` at this repository root, 2026-09-14), phase 3 publishes `"status": "planned"` with `planCount: 5, summaryCount: 5, declaredPlans: 5, declaredComplete: 5`, while the text mirror of the same model prints `✓ 03 GSD Parser (Headless) 5/5 plans` and `stopped at: Phase 03 complete`. A JSON consumer asking "is phase 3 done?" gets `planned`; every other field it can read says done. The envelope publishes no `complete` field, so `status` is the only status-shaped answer it has — and it is the wrong one. (The underlying tree is itself inconsistent — `ROADMAP.md:38` has an unticked `- [ ] **Phase 3...` bullet while the progress row at `ROADMAP.md:200` reads `5/5 | In Progress` — but the parser is what decides which claim to publish under which field name.)

The doc contract at `model.go:63-65` says `Status` is "the ROADMAP-declared state ... empty when no bullet names the phase" — which the derive write already contradicts (a directory-only phase publishes `empty`/`in-progress`/`complete`/`verified`; pinned by `phase_test.go`'s zero-plan cases), and which the overwrite then re-establishes for bullet-named phases. The two packages document the same field for two different facts. No test asserts the merged per-phase status — `recap_test.go` passes literals straight through — and `deferred-items.md` records the overwrite as known and deferred, so nothing currently pins whichever contract is intended.

**Fix:** Choose one contract and enforce it in both directions:

Option A — declared-only `status` (matches `model.go:63-65`): drop the derive write at `phase.go:308` (or write it to a new `DerivedStatus string` field), and publish the derived rung in the envelope beside it, e.g. add to `jsonRecapPhase` and its projection:

```go
Derived int // json:"derivedStatus" — "verified"|"complete"|"in-progress"|"planned"|"empty"
```

Option B — derived-only `status` (matches `phase.go:23-25`): stop copying `Status` in `fillDisplay` (`roadmap.go:518-520`) and apply the derived value after the merge, then update `model.go:63-65`'s doc. Either way, add one test asserting the merged value for a phase that has both a directory and a bullet, so the contract cannot silently flip again.

## Warnings

### WR-01: milestone ROADMAP entries are appended without the regular-file refusal every sibling position applies

**File:** `internal/gsd/scan.go:199-204`

**Issue:** `readMilestones` appends any entry whose name ends in `-ROADMAP.md` as a `MilestoneRef` without calling `refusedDirEntry`/`entry.IsDir()`:

```go
case strings.HasSuffix(name, "-ROADMAP.md"):
    scan.Milestones = append(scan.Milestones, MilestoneRef{
        Label: milestoneLabel(name),
        File:  log.Sanitize(name),
    })
```

while the adjacent `-phases` branch (`scan.go:205-219`) gates on `refusedDirEntry` and `IsDir` and reports one problem when it refuses. Downstream, `readMilestoneRoadmaps` skips directories silently (`scan.go:256-260`), so a directory (or symlink, or FIFO) named `v9.9.9-ROADMAP.md` is published in `roadmap.milestones[]` as a milestone file that contributes zero phases, with no `unreadable` problem anywhere — a directory becomes indistinguishable from an empty ROADMAP file in the output. This is the exact failure mode the sibling branches were written to prevent, and the envelope publishes the milestone list, so the inconsistency is consumer-visible.

**Fix:** gate before appending, mirroring the `-phases` branch:

```go
case strings.HasSuffix(name, "-ROADMAP.md"):
    if reason := refusedDirEntry(entry); reason != "" {
        scan.refuseEntry(dir, name, reason)
        continue
    }
    scan.Milestones = append(scan.Milestones, MilestoneRef{...})
```

## Info

### IN-01: `findUAT` and `findVerificationFile` swallow ReadDir errors

**File:** `internal/gsd/uat.go:117-119`, `internal/gsd/verify.go:86-88`

**Issue:** Both return `"", nil` on a `ReadDir` failure, so an unreadable phase directory silently reads as "no UAT" / "no verification" — precisely the failure mode `verify.go:80-83`'s doc forbids. It is currently safe only because `readPhaseEntries` already reported the same directory, a coupling stated nowhere at these call sites; a future caller that invokes either lookup without that prior read inherits the silent variant.

**Fix:** return the one `unreadable` problem, as the sibling refusal paths already do:

```go
if err != nil {
    return "", []Problem{newProblem(rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err)}
}
```

### IN-02: a file of exactly `frontmatterReadCap` bytes with an unclosed fence is reported as truncated

**File:** `internal/gsd/frontmatter.go:140-143` (via `readFrontmatter` at `frontmatter.go:164-173`)

**Issue:** `readFrontmatter` passes `full = n == frontmatterReadCap`, so a file whose size is exactly 64 KB and whose fence never closes classifies as `fmTruncated` ("exceeds the 64 KB read cap") although the fence is unterminated within the whole file. Same kind and severity either way, so only the published message is wrong — but it is the message an operator uses to decide whether to raise the cap.

**Fix:** distinguish the exact-size case (`n == frontmatterReadCap` and `io.ReadFull` returned no error means the read may equal the whole file); if cheap, stat the file and pass `full = n == frontmatterReadCap && size > frontmatterReadCap`.

### IN-03: residual Lstat-then-open window on artifact reads

**File:** `internal/gsd/scan.go:316-325` (gate) and `internal/gsd/frontmatter.go:157-161` (open)

**Issue:** `readArtifact` Lstats and then opens by path; `readFrontmatter` opens directly, relying on its caller's prior Lstat. The static FIFO/symlink case is closed by T-03-02, but an entry swapped for a FIFO between the check and the open would block `os.Open` indefinitely. This is the accepted pattern for this codebase, not a new defect; recorded as a residual race.

**Fix:** if hardened later, open first and `f.Stat()` the descriptor (`O_NONBLOCK` or a bounded read on the opened fd removes the race); otherwise leave as-is and keep the note.

### IN-04: the live-tree test's counted literals conflate tree drift with parser regression

**File:** `test/live_tree_test.go:102` and the counted literals at lines 145-148, 171, 184 (`TestRecapCurrentRepository`)

**Issue:** `liveProblemFile` pins the one recorded phase-2 damage entry, and the counted literals pin 5 bullets / 3 directories / 2 absent directories. Any legitimate tree evolution — a new phase directory, an agent writing one damaged artifact, or fixing the phase-2 artifact — turns the test red, and the failure text does not distinguish "the tree moved" from "the parser regressed". The plan mandates counted, non-vacuous literals, so this is a hardening note, not a redesign.

**Fix:** keep the non-vacuity pins but let the tolerated-damage set be a small allowlist (`map[string]bool` keyed by file+kind) with the failure message saying to update the record when the tree changed; leave the counts as-is, since they are what makes the assertion unfakeable by an empty model.

---

_Reviewed: 2026-09-14T12:00:56Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
