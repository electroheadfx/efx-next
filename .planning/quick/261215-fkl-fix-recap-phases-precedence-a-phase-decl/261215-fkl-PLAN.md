---
phase: quick-261215-fkl
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/gsd/roadmap_test.go
  - internal/gsd/gsd.go
  - internal/gsd/roadmap.go
  - internal/gsd/scan.go
autonomous: true
requirements: [RECAP-01, KPI-01]

estimate:
  tokens: 18000
  raw_tokens: 18000
  tasks: 2
  confidence: low

must_haves:
  truths:
    - "A phase declared in the root ROADMAP.md keeps its display fields from the root: Name, Status, Goal, Mode, Requirements and Success Criteria come from the root document when it declares them."
    - "An archived .planning/milestones/*-ROADMAP.md fills only phases the root does not declare and fields the root leaves empty; archive-only phases still appear in the inventory."
    - "Regression: root Phase 65 'Reference Source Import & Megascans Decal Conversion' vs archive Phase 65 'Studio API/MCP' => the root name and root status win, while archive-only phases still fill and root-only phases are unchanged."
    - "Live read-only check against /Users/lmarques/Dev/efx-motion-editor shows phases 65-69 with their live root names (65 Reference Source Import & Megascans Decal Conversion, 66 Reference Placement & Paint Stamp, 67 Projection Commit Integrity, 68 Decal Relief & Paper Grain, 69 Studio API/MCP); nothing under that repository is edited."
    - "go test ./... -count=1 passes and gofmt is clean."
  artifacts:
    - "internal/gsd/roadmap_test.go — TestRootRoadmapOutranksMilestoneRoadmap regression"
    - "internal/gsd/gsd.go — readRoadmap merge order puts archived milestone entries before the root document's entries, plus the corrected doc comment"
    - "internal/gsd/roadmap.go — mergeInventory doc states root-outranks-archive precedence"
    - "internal/gsd/scan.go — readMilestoneRoadmaps doc states the archived fill-only precedence"
  key_links:
    - "readRoadmap appending ms.Phases/ms.Rows before the root phases/rows -> mergeInventory's last-source-wins fillDisplay/fillIdentity -> root declaration wins while milestone fills gaps"
    - "parseTree's mergeInventory(scan.Phases, rm.Phases) at internal/gsd/gsd.go:137 -> Phase 65 displays the root Name despite archived v2.2.0/v2.1.0 ROADMAP files"
    - "Test through Parse/writePlanning -> end-to-end precedence pin, not a unit test of fillDisplay alone"
---

<objective>
Fix the recap phase-inventory precedence so a phase declared in the live root ROADMAP.md keeps its display fields from the root: archived `.planning/milestones/*-ROADMAP.md` files may only fill phases the root does not declare and fields the root leaves empty.

Today `readRoadmap` (`internal/gsd/gsd.go:180`) appends the per-milestone ROADMAP phases *after* the root document's phases, and `mergeInventory`'s `fillDisplay` (`internal/gsd/roadmap.go:513`) takes display fields from the last source. The archived `.planning/milestones/v2.2.0-ROADMAP.md` (and `v2.1.0-ROADMAP.md`) therefore overrides the live root Phase 65 name `Reference Source Import & Megascans Decal Conversion` with the old `Studio API/MCP` on efx-motion-editor.

Purpose: show the live root ROADMAP's phase names/fields in the recap; archived milestone files remain usable as a fallback for phases/fields the root does not declare.
Output: the reordered merge in `readRoadmap`, truthful doc comments, a failing-then-green regression test in `internal/gsd/roadmap_test.go`, and read-only live verification against `/Users/lmarques/Dev/efx-motion-editor` proving phase 65's live name and phases 66-69 unchanged.
</objective>

<execution_context>
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/workflows/execute-plan.md
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/STATE.md
@.claude/CLAUDE.md
@internal/gsd/gsd.go
@internal/gsd/roadmap.go
@internal/gsd/scan.go
@internal/gsd/roadmap_test.go

Paths in this plan are repo-root-relative; commands run from the checkout root. The sibling path `/Users/lmarques/Dev/efx-motion-editor` is an absolute foreign observation path, not a source: run only read-only `recap --json` against it and never edit or write anything there. Anchors were measured at planning time (branch main, commit be92877).

**The read/merge chain (task 2 edits):**
- `internal/gsd/gsd.go:172-226` — `readRoadmap`: root document read at `:188-199` (`scanRoadmapDocument(data, "")`, `scanProgressTable`), milestone read at `:207-215` (`ms := readMilestoneRoadmaps(root)`, then `out.Phases = append(out.Phases, ms.Phases...)` at `:213`, `out.Rows = append(out.Rows, ms.Rows...)` at `:214`), `PhaseIDs` dedup loop at `:217-224`. Its doc comment at `:172-179` currently claims the opposite precedence ("a name the milestone file spells out outranks the root's one-line bullet") and is stale once the fix lands.
- `internal/gsd/gsd.go:137` — `parseTree` calls `mergeInventory(scan.Phases, rm.Phases)`; directory phases come first for identity, then `rm.Phases`. `applyProgress(..., rm.Rows)` applies rows after the merge.
- `internal/gsd/roadmap.go:426-474` — `mergeInventory`: later sources fill display fields via `fillDisplay` (`:513-533`), which overwrites each non-empty field of the destination and leaves empty fields untouched; `fillIdentity` (`:477-511`) only fills empty fields. The comment at `:431-435` says "a per-milestone detail file outranks the root file's bullet" and must be corrected.
- `internal/gsd/roadmap.go:63-72` — `scanRoadmapDocument` merges bullets then detail headings via `mergeInventory(bullets, headings)`; within one document the detail heading already outranks the bullet. This intra-document rule must stay.
- `internal/gsd/scan.go:231-277` — `readMilestoneRoadmaps` returns every milestone file's phases in `os.ReadDir` order; no code change needed, only its doc comment gains the archived fill-only precedence note.
- `render/recap.go:331` passes `m.Roadmap.PhaseIDs` through to JSON; no test or consumer pins its order, so reordering `out.Phases` reordering `PhaseIDs` is accepted and the loop is left untouched.

**The test surface (task 1 writes the regression):**
- `internal/gsd/roadmap_test.go:12-42` — `writePlanning(t, roadmap, files)` writes `.planning/ROADMAP.md` plus extra `.planning/`-relative files; `phaseByID(phases, id)` finds a phase by canonical id.
- `internal/gsd/roadmap_test.go:73-137` — `TestPhaseInventoryFromBothSources` pins the milestone-grouped fixture; its phase 1 bullet and detail heading carry the same name, so its assertions stay green after the precedence fix, but its comments at `:73-76` and `:89-90` ("takes its name from the fuller source", "with the heading's name") will be stale and need updating.
- `internal/gsd/roadmap_test.go:338-353` ends with `TestPhaseHeadingLevels`; append the new test after it.

**Planning-time live observation (read-only, baseline):** built `./cmd/efx-next` to a temp path and ran `recap --json` with cwd `/Users/lmarques/Dev/efx-motion-editor`: phase 65 currently publishes `name` `Studio API/MCP` and `milestone` `v2.1.0`, while the live root `.planning/ROADMAP.md:120` declares `Phase 65: Reference Source Import & Megascans Decal Conversion` (detail heading line 143) and phases 66-69 are already the root names (`Reference Placement & Paint Stamp`, `Projection Commit Integrity`, `Decal Relief & Paper Grain`, `Studio API/MCP`). The two archive collisions are `milestones/v2.2.0-ROADMAP.md:120` and `milestones/v2.1.0-ROADMAP.md:111` (both `Phase 65: Studio API/MCP`). The live root file also has progress rows for 65-69 at `:246-250`; the archive tables carry no 65 row.
- Guardrail: nothing under `/Users/lmarques/Dev/efx-motion-editor` may be edited, created, or deleted. Only the read-only `recap --json` invocation belongs there.
</context>

<tasks>

<task type="tracer">
  <name>Task 1: Pin the root-over-archive precedence with a failing regression test</name>
  <files>internal/gsd/roadmap_test.go</files>
  <action>
Append `TestRootRoadmapOutranksMilestoneRoadmap` to the end of `internal/gsd/roadmap_test.go`, using the existing `writePlanning` and `phaseByID` helpers. Build a temp tree whose root `ROADMAP.md` declares under `## Phases` an unchecked `- [ ] **Phase 65: Reference Source Import & Megascans Decal Conversion** - live root name` bullet and a root-only `- [ ] **Phase 69: Studio API/MCP** - live root phase` bullet, and whose `milestones/v2.2.0-ROADMAP.md` declares under `## Phases` a checked `- [x] **Phase 65: Studio API/MCP** - archived name` bullet and an archive-only unchecked `- [ ] **Phase 64: Medium Engine** - archived-only phase` bullet, plus a `## Phase Details` section with a heading `### Phase 65: Studio API/MCP` whose body lines are `**Goal**: filled by the archive` and `**Mode:** mvp` (fields the root leaves undeclared). Parse the tree and assert: no error and zero problems; phase 65 exists with Name `Reference Source Import & Megascans Decal Conversion` (root name wins), Status `planned` (root checkbox beats the archive's `[x]`), Goal `filled by the archive`, Mode `mvp` and Milestone `v2.2.0` (archive fills what root leaves empty); phase 64 exists with Name `Medium Engine` and Milestone `v2.2.0` (archive-only phase still fills); phase 69 exists with Name `Studio API/MCP` (root-only phase unchanged). Keep the assertions unmistakable: a failure message should name the field and both the got and want values. This test is the end-to-end RED proof through `Parse` — do not touch any production file in this task; run the new test and confirm it fails on phase 65's Name (today the archive's `Studio API/MCP` overwrites the root's name).
  </action>
  <verify>
    <automated>grep -q 'func TestRootRoadmapOutranksMilestoneRoadmap' internal/gsd/roadmap_test.go</automated>
    <automated>go vet ./internal/gsd/</automated>
    <automated>! go test ./internal/gsd/ -run TestRootRoadmapOutranksMilestoneRoadmap -count=1</automated>
  </verify>
  <done>The regression test is present, compiles, and FAILS on the phase 65 Name assertion against the unmodified production code — the RED proof that the archived milestone currently overrides the root declaration. No production file has been edited.</done>
</task>

<task type="auto">
  <name>Task 2: Make the root ROADMAP outrank archived milestone files and verify read-only live</name>
  <files>internal/gsd/gsd.go, internal/gsd/roadmap.go, internal/gsd/scan.go, internal/gsd/roadmap_test.go</files>
  <behavior>
    - Root-declared Phase 65 Name and Status come from the root ROADMAP; archived Phase 65 name `Studio API/MCP` no longer wins.
    - Fields the root leaves empty on that phase (Goal, Mode) are still filled from the milestone detail, and archive-only phases (Phase 64) remain inventoried with their archive name/milestone label.
    - Root-only phases (Phase 69) and within-document precedence (root detail heading over root bullet; milestone detail heading over milestone bullet) are unchanged.
    - Full `go test ./... -count=1` and gofmt stay clean.
  </behavior>
  <action>
Change the merge precedence in `internal/gsd/gsd.go`'s `readRoadmap` so the root document's entries come last. After `ms := readMilestoneRoadmaps(root)` and the layout assignment, append the milestone entries BEFORE the root entries for both phases and rows: `out.Phases = append(ms.Phases, out.Phases...)` and `out.Rows = append(ms.Rows, out.Rows...)`; keep the `out.Problems` append unchanged. Because `mergeInventory` takes display fields from the LAST source (`fillDisplay` only overwrites when its source field is non-empty) and identity only fills empty fields, this makes a root-declared phase keep its root display fields while the archived milestone fills only phases the root does not declare and fields it leaves empty. Do not change `fillDisplay`, `fillIdentity`, `mergeInventory`, or `scanRoadmapDocument` mechanics; do not add a sort; leave the `PhaseIDs` dedup loop as-is (its order follows the reordered `out.Phases`, and no test or consumer pins that order).

Update the now-stale comments so they state the new contract:
- `internal/gsd/gsd.go:172-179` — rewrite the `readRoadmap` doc comment: the per-milestone files are archived history; a phase the root declares keeps its display fields from the root, and a milestone file may only fill phases the root does not declare and fields the root leaves empty; `mergeInventory` takes display fields from the last source, so the root document's phases are appended after the per-milestone ones.
- `internal/gsd/roadmap.go:426-435` — replace the "a per-milestone detail file outranks the root file's bullet" sentence in `mergeInventory`'s doc: within one document a detail heading outranks its one-line bullet; across documents the caller orders sources by precedence, and the root ROADMAP is merged last so its declaration outranks an archived per-milestone file, which fills only phases/fields the root does not declare.
- `internal/gsd/scan.go:231-237` — add one sentence to `readMilestoneRoadmaps`'s doc: these files are archived history merged ahead of the root document, so their phases only fill what the live root ROADMAP does not declare.
- `internal/gsd/roadmap_test.go:73-76` and `:89-90` — update the stale comments in `TestPhaseInventoryFromBothSources` to say the phase keeps the root bullet's name while the per-milestone detail heading fills Goal/Mode/Requirements/Criteria and supplies the milestone label; its assertions stay exactly as they are.

Run the regression test and the full suite; the task 1 test must now pass without any assertion edits (GREEN). Then perform the read-only live check: build the fixed binary to `/tmp/efx-next-261215-fkl` with `go build -o /tmp/efx-next-261215-fkl ./cmd/efx-next`, run `recap --json` with cwd `/Users/lmarques/Dev/efx-motion-editor` only (no edits, no git commands there), and assert the published names for ids 65-69 are: 65 `Reference Source Import & Megascans Decal Conversion`, 66 `Reference Placement & Paint Stamp`, 67 `Projection Commit Integrity`, 68 `Decal Relief & Paper Grain`, 69 `Studio API/MCP`. Record the before (phase 65 `Studio API/MCP`) and after outputs in the SUMMARY. If the sibling repo or an expected phase is missing, report that rather than editing anything under it.
  </action>
  <verify>
    <automated>go build ./...</automated>
    <automated>go test ./internal/gsd/ -run TestRootRoadmapOutranksMilestoneRoadmap -count=1</automated>
    <automated>go test ./internal/gsd/ -count=1</automated>
    <automated>go test ./... -count=1</automated>
    <automated>test -z "$(gofmt -l internal/gsd)"</automated>
    <automated>go build -o /tmp/efx-next-261215-fkl ./cmd/efx-next</automated>
    <automated>(cd /Users/lmarques/Dev/efx-motion-editor && /tmp/efx-next-261215-fkl recap --json) | python3 -c 'import json,sys; d=json.load(sys.stdin); n={p["id"]:p["name"] for p in d["phases"]}; want={"65":"Reference Source Import & Megascans Decal Conversion","66":"Reference Placement & Paint Stamp","67":"Projection Commit Integrity","68":"Decal Relief & Paper Grain","69":"Studio API/MCP"}; bad={k:(n.get(k),v) for k,v in want.items() if n.get(k)!=v}; assert not bad, bad; print("phases 65-69 match the live root ROADMAP")'</automated>
  </verify>
  <done>The regression test passes unchanged, the full `go test ./... -count=1` suite is green, `gofmt -l internal/gsd` is empty, and the read-only `recap --json` run against `/Users/lmarques/Dev/efx-motion-editor` shows phase 65 with the live root name and phases 66-69 unchanged — with nothing under that repository modified. The stale precedence comments in gsd.go, roadmap.go, scan.go and roadmap_test.go state the root-outranks-archive rule.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| `.planning/` ROADMAP files (root + archived milestones) -> phase inventory and display model | Archived milestone files are historical project data; they must not override the live root declaration the recap shows |
| built `efx-next` binary -> external repository `/Users/lmarques/Dev/efx-motion-editor` | Verification runs a read-only `recap --json` against another repo; no write is permitted there |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-261215fkl-01 | Spoofing | `readRoadmap` / `mergeInventory` precedence | medium | mitigate | root document entries merged last (milestone phases/rows appended first); regression test pins root Name/Status win, archive-only phase fills, root-only phase unchanged |
| T-261215fkl-02 | Tampering | live verification against `/Users/lmarques/Dev/efx-motion-editor` | low | mitigate | only `recap --json` is invoked read-only with that cwd; no edits or git writes there; package read-only invariant and existing readonly tests stay green |
| T-261215fkl-03 | Tampering | display fields from archived milestone files | low | accept | archived milestones are local project history, not external input; parsing is read-only and existing parse-boundary sanitization is unchanged |
| T-261215fkl-SC | Tampering | package installs | low | accept | no new dependency and no `go.mod` change; fix is stdlib slice ordering only |
</threat_model>

<verification>
- Task 1 gate: `TestRootRoadmapOutranksMilestoneRoadmap` exists, compiles, and fails on phase 65's Name against unmodified production code (RED).
- Task 2 gate: `go build ./...`, the regression test green without assertion edits, `go test ./internal/gsd/ -count=1`, full `go test ./... -count=1`, `gofmt -l internal/gsd` empty.
- Live read-only proof: the built binary's `recap --json` run with cwd `/Users/lmarques/Dev/efx-motion-editor` publishes phase 65's live root name and phases 66-69 unchanged; the foreign repository is never edited.
- Doc consistency: the precedence comments in `internal/gsd/gsd.go`, `internal/gsd/roadmap.go`, `internal/gsd/scan.go` and `internal/gsd/roadmap_test.go` describe root-outranks-archive and archived fill-only.
</verification>

<success_criteria>
- Root Phase 65 `Reference Source Import & Megascans Decal Conversion` wins over archived Phase 65 `Studio API/MCP`; root Status wins; archived Goal/Mode still fill the fields root does not declare; archive-only phases still appear; root-only phases are unchanged.
- `go test ./... -count=1` passes and gofmt is clean.
- The read-only live check confirms phase 65's live name and phases 66-69 unchanged against `/Users/lmarques/Dev/efx-motion-editor`, with no edit under that repository.
</success_criteria>

<output>
Create `.planning/quick/261215-fkl-fix-recap-phases-precedence-a-phase-decl/261215-fkl-SUMMARY.md` when done. Record the before/after live-readonly evidence (phase 65 `Studio API/MCP` before; phase 65 `Reference Source Import & Megascans Decal Conversion` after; phases 66-69 unchanged), the regression test name and result, the exact merge-order change, and the full-suite result.
</output>
