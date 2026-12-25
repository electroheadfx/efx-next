---
phase: quick-261225-goq
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/gsd/roadmap_test.go
  - internal/gsd/roadmap.go
autonomous: true
requirements: [RECAP-01, KPI-01]

estimate:
  tokens: 16000
  raw_tokens: 16000
  tasks: 2
  confidence: low

must_haves:
  truths:
    - "A ROADMAP document with a `## Backlog` section inventories none of the phase headings or phase bullets inside it: `### Phase 999.1: Add Paint Layer Rotopaint (BACKLOG)` yields no phase 999.1."
    - "Normal phases keep inventorying exactly as today: phases declared before the backlog section, phases declared after it, and non-backlog archived milestone phases all reach the inventory unchanged."
    - "Regression: a root ROADMAP carrying `## Phases` + `## Backlog` (999.1 heading, 999.2 heading, 999.3 bullet) + a later section heading inventories only phases 70, 71 and the archived non-backlog phase 64, with zero problems."
    - "Masking lives in scanRoadmapDocument, so the root ROADMAP.md and every archived .planning/milestones/*-ROADMAP.md inherit it through the one scan call (readRoadmap, readMilestoneRoadmaps)."
    - "Live read-only check against /Users/lmarques/Dev/efx-motion-editor: recap --json lists phases 65, 66, 67, 68 and no 999.x id (baseline from HEAD ef0a458: 122 phases including 999.1; expected after: 121 phases, no 999.x). Nothing under that repository is edited."
    - "go test ./... -count=1 passes and gofmt -l internal/gsd is empty."
  artifacts:
    - "internal/gsd/roadmap_test.go — TestBacklogSectionIsNotAPhase regression appended after TestRootRoadmapOutranksMilestoneRoadmap"
    - "internal/gsd/roadmap.go — maskBacklogSections helper + masking call and updated doc comment in scanRoadmapDocument"
  key_links:
    - "scanRoadmapDocument -> maskBacklogSections -> masked raw/lines -> scanPhaseBullets + scanPhaseHeadings -> mergeInventory: nothing inside a ## Backlog body is inventoried"
    - "readRoadmap (internal/gsd/gsd.go:199) and readMilestoneRoadmaps (internal/gsd/scan.go:275) both call scanRoadmapDocument -> one masking point covers root and archived roadmaps"
    - "sectionEndAt (shared with sectionBounds) bounds a backlog body at the next same-or-shallower heading -> the backlog heading stays a section boundary and later sections scan normally"
---

<objective>
Fix the recap Phases inventory so a GSD `## Backlog` section is never inventoried as a phase. On efx-motion-editor the recap currently shows a stale `999.1 Add Paint Layer Rotopaint (BACKLOG)`: `readRoadmap` also reads every archived `.planning/milestones/*-ROADMAP.md` via `readMilestoneRoadmaps`, and `scanRoadmapDocument` -> `scanPhaseHeadings` matches the `### Phase 999.1: ... (BACKLOG)` heading inside archived `v0.3.0-ROADMAP.md`'s `## Backlog` section (line 245, heading at line 247). gsd-core's add-backlog workflow parks unsequenced ideas under `## Backlog` with 999.x numbering specifically to keep them out of the active phase sequence, so a backlog heading or bullet is not a phase. Quick 261215-fkl only let the root ROADMAP outrank the archives for phases declared in both; 999.1 exists only in the archive.

Purpose: drop the phantom backlog item from the recap while leaving every historical roadmap file untouched.
Output: a failing-then-green regression test in `internal/gsd/roadmap_test.go`, backlog body masking in `internal/gsd/roadmap.go`, and a read-only live proof against `/Users/lmarques/Dev/efx-motion-editor`.
</objective>

<execution_context>
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/workflows/execute-plan.md
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/STATE.md
@.claude/CLAUDE.md
@internal/gsd/roadmap.go
@internal/gsd/gsd.go
@internal/gsd/scan.go
@internal/gsd/roadmap_test.go

Paths in this plan are repo-root-relative; commands run from the checkout root. The sibling path `/Users/lmarques/Dev/efx-motion-editor` is an absolute foreign observation path, not a source: run only read-only `recap --json` against it and never edit, create, or delete anything there. Anchors were measured at planning time (branch main, commit ef0a458).

**The scan chain (task 2 edits):**
- `internal/gsd/roadmap.go:63-72` — `scanRoadmapDocument`: `raw := splitLines(content)`, `lines := stripEmphasisLines(raw)`, then `scanPhaseBullets(lines, milestone)` and `scanPhaseHeadings(raw, lines, milestone)`, merged by `mergeInventory`. This is the single place to mask backlog bodies.
- `internal/gsd/roadmap.go:142-164` — `scanPhaseHeadings` matches `phaseHeadingRe` (`roadmap.go:23`, level-agnostic, case-insensitive, optional parenthesised tag) anywhere in the document; the tag is what lets `### Phase 999.1: Add Paint Layer Rotopaint (BACKLOG)` match with name `Add Paint Layer Rotopaint (BACKLOG)`. Its detail body is read from `raw[i+1:end]` where `end := detailSectionEnd(lines, i)`.
- `internal/gsd/roadmap.go:109-137` — `scanPhaseBullets` matches `phaseBulletRe` (`roadmap.go:30`) anywhere in the document.
- `internal/gsd/roadmap.go:285-299` — `sectionBounds(lines, want)` finds a heading by exact trimmed text (EqualFold) and delegates to `sectionEndAt`; `:303-311` — `sectionEndAt(lines, headingAt, level)` returns `start = headingAt + 1` and `end` at the next heading of the same or a shallower level. Reuse `sectionEndAt` per backlog heading (loop all headings whose trimmed text equals `backlog` case-insensitively — do not stop at the first), so nested `###` headings inside a `## Backlog` stay in range and a later `##` section resumes scanning.
- `internal/gsd/roadmap.go:206-217` — `detailSectionEnd` stops at the next phase heading or the next heading at the same or shallower level. Masking only the backlog body (indices `headingAt+1` through `end-1`) and leaving the `## Backlog` heading line itself intact preserves that boundary for any phase detail section that precedes the backlog.
- `internal/gsd/gsd.go:181-231` — `readRoadmap` calls `scanRoadmapDocument(data, "")` for the root at `:199`; `internal/gsd/scan.go:240-279` — `readMilestoneRoadmaps` calls `scanRoadmapDocument(data, label)` for each archived `milestones/*-ROADMAP.md` at `:275`. No change is needed in either: masking inside `scanRoadmapDocument` covers root and archived documents alike.
- Out of scope, leave untouched: `roadmapLayout` (`roadmap.go:82-107`), `scanProgressTable` (`:230-264`), `mergeInventory`/`fillDisplay` (`:438-535`), `readRoadmap`, `readMilestoneRoadmaps`.

**The test surface (task 1 writes the regression):**
- `internal/gsd/roadmap_test.go:12-32` — `writePlanning(t, roadmap, files)` writes `.planning/ROADMAP.md` plus extra `.planning/`-relative files (a key like `milestones/v0.3.0-ROADMAP.md` lands under `.planning/milestones/`); `:35-42` — `phaseByID(phases, id)`.
- `internal/gsd/roadmap_test.go:359-430` — `TestRootRoadmapOutranksMilestoneRoadmap` is the last test in the file; append the new test after it. Its milestone fixture (`:369-375`) shows the exact `milestones/*-ROADMAP.md` shape and its assertions show the message style.
- `internal/gsd/roadmap_test.go:79-141` — `TestPhaseInventoryFromBothSources` pins the existing `milestone-grouped` fixture (3 phases: 1, 2, 6.1); its expectations must stay unchanged and green.

**Planning-time live observation (read-only, baseline from HEAD ef0a458):** built `./cmd/efx-next` to a temp path and ran `recap --json` with cwd `/Users/lmarques/Dev/efx-motion-editor`: 122 phases, including id `999.1` (name `Add Paint Layer Rotopaint (BACKLOG)`, milestone `v0.3.0`, dir empty) and ids 65, 66, 67, 68. Sibling source facts: `.planning/milestones/v0.3.0-ROADMAP.md:245` is `## Backlog` and `:247` is `### Phase 999.1: Add Paint Layer Rotopaint (BACKLOG)`; that is the only `## Backlog` heading across the sibling's root and archived roadmaps; the sibling root `.planning/ROADMAP.md` has no backlog section and declares phases 65-68; no `999*` phase directory exists in the sibling planning tree.
- Guardrail: nothing under `/Users/lmarques/Dev/efx-motion-editor` may be edited, created, or deleted. Only the read-only `recap --json` invocation belongs there.
</context>

<tasks>

<task type="tracer">
  <name>Task 1: Pin the backlog-skip contract with a failing regression test</name>
  <files>internal/gsd/roadmap_test.go</files>
  <action>
Append `TestBacklogSectionIsNotAPhase` to the end of `internal/gsd/roadmap_test.go`, using the existing `writePlanning` and `phaseByID` helpers. The root `ROADMAP.md` is: heading `# Roadmap: x`, then `## Phases` with the unchecked bullet `- [ ] **Phase 70: Real Root Phase** -- live root phase`, then a `## Backlog` section whose body holds `### Phase 999.1: Add Paint Layer Rotopaint (BACKLOG)` with a `**Goal:** parked backlog idea` line, `### Phase 999.2: Another Parked Idea (BACKLOG)` with a `**Goal:** another parked idea` line and the checkbox bullet `- [ ] Phase 999.3: Bullet Parked Idea` (pins both the heading path and the bullet path), then `## Notes` holding `### Phase 71: After The Backlog` with a `**Goal**: a real phase declared after the backlog section` line (pins that scanning resumes after the backlog range ends). Pass as the `files` map a `milestones/v0.3.0-ROADMAP.md` whose content is `# Roadmap: v0.3.0`, then `## Phase Details` with `### Phase 64: Medium Engine` and `**Goal**: archived non-backlog phase`, then a `## Backlog` section holding `### Phase 999.1: Add Paint Layer Rotopaint (BACKLOG)` and `**Goal:** parked in the archived milestone` (pins the archived-milestone path, which is where the bug lives). Parse the tree and assert: no error and zero problems; `len(m.Phases) == 3` (include `phaseIDs(m.Phases)` in the failure message); `phaseByID` returns not-found for each of `999.1`, `999.2`, `999.3` (one loop with a message naming the leaked id); phase `70` has Name `Real Root Phase`; phase `71` has Name `After The Backlog`; phase `64` has Name `Medium Engine` and Milestone `v0.3.0`. Do not touch any production file in this task; run the new test and confirm it FAILS because backlog ids are inventoried today (the RED proof).
  </action>
  <verify>
    <automated>grep -q 'func TestBacklogSectionIsNotAPhase' internal/gsd/roadmap_test.go</automated>
    <automated>go vet ./internal/gsd/</automated>
    <automated>! go test ./internal/gsd/ -run TestBacklogSectionIsNotAPhase -count=1</automated>
  </verify>
  <done>The regression test is present, compiles, and FAILS against the unmodified production code — phase count and/or the `999.1`/`999.2`/`999.3` absence assertions trip — the RED proof that backlog entries are currently inventoried as phases. No production file has been edited.</done>
</task>

<task type="auto">
  <name>Task 2: Mask backlog bodies in the roadmap scan and verify read-only live</name>
  <files>internal/gsd/roadmap.go</files>
  <behavior>
    - A `## Backlog` section body (heading line excluded, through the next heading at the same or shallower level) is never scanned for phase headings or phase bullets, in root and archived milestone ROADMAP files alike.
    - Normal phases declared before the backlog, after the backlog, and in non-backlog archived milestones inventory exactly as before.
    - Within a document a detail heading still outranks its bullet; the existing milestone-grouped expectations (3 phases: 1, 2, 6.1) are unchanged.
    - Full `go test ./... -count=1` and gofmt stay clean.
  </behavior>
  <action>
In `internal/gsd/roadmap.go`, add a `maskBacklogSections(raw, lines []string) ([]string, []string)` helper beside `sectionEndAt` (after line 311). It returns copies of both slices (same length, index-aligned) with every `## Backlog` section body blanked: loop `i` over `lines`; for each line where `headingText(lines[i])` reports a heading whose `strings.TrimSpace(text)` equals `backlog` case-insensitively (`strings.EqualFold`), read `lv, _ := headingLevel(lines[i])` and `_, end := sectionEndAt(lines, i, lv)`, set both `maskedRaw[j]` and `maskedLines[j]` to the empty string for every `j` from `i+1` to `end-1` inclusive (leave the heading line itself intact — it is not a phase, and `detailSectionEnd` keeps using it as a section boundary), then advance `i = end - 1`. Every backlog heading is handled, not just the first; nested headings inside the range are blanked with it.

In `scanRoadmapDocument` (`roadmap.go:63-72`), right after `lines := stripEmphasisLines(raw)` and before the two scans, add `raw, lines = maskBacklogSections(raw, lines)`. Extend the `scanRoadmapDocument` doc comment with one sentence: a `## Backlog` section is gsd-core's parking lot for unsequenced 999.x ideas (`add-backlog`), not a phase sequence, so its body is masked out before bullets and detail headings are scanned and nothing inside it is inventoried as a phase. Do not change `scanPhaseBullets`, `scanPhaseHeadings`, `detailSectionEnd`, `sectionBounds`, `sectionEndAt`, `roadmapLayout`, `scanProgressTable`, `mergeInventory`, `readRoadmap`, or `readMilestoneRoadmaps` — masking inside `scanRoadmapDocument` is inherited by both the root and the archived milestone callers.

Run the regression test and the full suite; the task 1 test must now pass without any assertion edits (GREEN), and the existing `TestPhaseInventoryFromBothSources` / `TestRootRoadmapOutranksMilestoneRoadmap` must stay green. Then perform the read-only live check: build the fixed binary to `/tmp/efx-next-261225-goq` with `go build -o /tmp/efx-next-261225-goq ./cmd/efx-next`, run `recap --json` with cwd `/Users/lmarques/Dev/efx-motion-editor` only (no edits, no git commands there), and assert phases 65, 66, 67, 68 are present and no id starting with `999.` is listed. Record the baseline (122 phases including 999.1) and after (expected 121 phases, no 999.x) outputs in the SUMMARY. If the sibling repo or an expected phase is missing, report that rather than editing anything under it.
  </action>
  <verify>
    <automated>go build ./...</automated>
    <automated>go test ./internal/gsd/ -run TestBacklogSectionIsNotAPhase -count=1</automated>
    <automated>go test ./internal/gsd/ -count=1</automated>
    <automated>go test ./... -count=1</automated>
    <automated>test -z "$(gofmt -l internal/gsd)"</automated>
    <automated>go build -o /tmp/efx-next-261225-goq ./cmd/efx-next</automated>
    <automated>(cd /Users/lmarques/Dev/efx-motion-editor && /tmp/efx-next-261225-goq recap --json) | python3 -c 'import json,sys; d=json.load(sys.stdin); ids=[p["id"] for p in d["phases"]]; missing={"65","66","67","68"}-set(ids); assert not missing, missing; leaked=[i for i in ids if i.startswith("999.")]; assert not leaked, leaked; print("phases 65-68 present, no 999.x; total", len(ids))'</automated>
  </verify>
  <done>The regression test passes unchanged, the full `go test ./... -count=1` suite is green, `gofmt -l internal/gsd` is empty, and the read-only `recap --json` run against `/Users/lmarques/Dev/efx-motion-editor` lists phases 65-68 with no 999.x id (999.1 gone) — with nothing under that repository modified. `scanRoadmapDocument`'s doc comment states the backlog-skip contract and `maskBacklogSections` carries its own doc comment.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| `.planning/` ROADMAP documents (root + archived milestones) -> phase inventory | Backlog section content is historical project data that must not mint phases the recap shows |
| built `efx-next` binary -> external repository `/Users/lmarques/Dev/efx-motion-editor` | Verification runs a read-only `recap --json` against another repo; no write is permitted there |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-261225goq-01 | Spoofing | `scanRoadmapDocument` backlog scan | medium | mitigate | mask every `## Backlog` body before phase bullets/headings scan (root and archived via the shared call); regression test pins 999.1/999.2/999.3 absent |
| T-261225goq-02 | Tampering | over-broad masking dropping real phases | medium | mitigate | mask only the body of a heading whose trimmed text equals `Backlog` case-insensitively through the next same-or-shallower heading; regression asserts phases before/after the backlog and an archived non-backlog phase still inventory; existing milestone-grouped test unchanged |
| T-261225goq-03 | Tampering | live verification against `/Users/lmarques/Dev/efx-motion-editor` | low | mitigate | only `recap --json` is invoked read-only with that cwd; no edits or git writes there; guardrail stated in tasks |
| T-261225goq-SC | Tampering | package installs | low | accept | no new dependency and no `go.mod` change; stdlib string handling only |
</threat_model>

<verification>
- Task 1 gate: `TestBacklogSectionIsNotAPhase` exists, compiles, and fails against unmodified production code (RED).
- Task 2 gate: `go build ./...`, the regression test green without assertion edits, `go test ./internal/gsd/ -count=1`, full `go test ./... -count=1`, `gofmt -l internal/gsd` empty.
- Live read-only proof: the built binary's `recap --json` run with cwd `/Users/lmarques/Dev/efx-motion-editor` lists phases 65, 66, 67, 68 and no `999.x` id; the foreign repository is never edited.
- Doc consistency: `scanRoadmapDocument` and `maskBacklogSections` doc comments state the backlog-skip contract.
</verification>

<success_criteria>
- `### Phase 999.1: Add Paint Layer Rotopaint (BACKLOG)` inside a `## Backlog` section yields no phase 999.1, in a root ROADMAP and in an archived `milestones/*-ROADMAP.md` alike; a phase bullet inside the backlog is equally skipped.
- Normal phases before/after the backlog section and non-backlog archived milestone phases inventory exactly as today; milestone-grouped expectations unchanged.
- `go test ./... -count=1` passes and gofmt is clean.
- The read-only live check confirms phases 65-68 present and 999.1 gone against `/Users/lmarques/Dev/efx-motion-editor`, with no edit under that repository.
</success_criteria>

<output>
Create `.planning/quick/261225-goq-issue-with-gsd-phases-list-the-recap-pha/261225-goq-SUMMARY.md` when done. Record the baseline/after live-readonly evidence (122 phases including 999.1 before; expected 121 phases with no 999.x and phases 65-68 present after), the regression test name and result, the masking helper's location and contract, and the full-suite result.
</output>
