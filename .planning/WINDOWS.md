---
schema_version: 1
open_count: 39
waived_count: 1
fixed_count: 2
total_count: 42
last_updated: 2026-09-16T20:57:25.617Z
---

# Broken Windows Ledger

> Cross-phase defect register. With `workflow.windows_enforce` enabled, `/gsd-ship` blocks while `open_count > 0`.
> Waive with `gsd-tools windows waive <id> "<reason>"` (reason required).
> Mark fixed with `gsd-tools windows fixed <id>`.

| id | phase | kind | file | line | description | status | reason | recorded_at | resolved_at |
|----|-------|------|------|------|-------------|--------|--------|-------------|-------------|
| 1 | 01 | deviation | internal/git/discover.go |  | Rule 2: added HeadSHAIn(ctx, dir) so the follower resolves HEAD in the git directory it was handed rather than the process cwd (HeadSHA delegates with "") | open |  | 2026-09-12T17:24:15.235Z |  |
| 2 | 02 | deviation | internal/tui/layout.go |  | Rule 2: added needsFillRequest(rootReached, loading, attempts) so the cursor-at-the-bottom auto-load shares the liveness and attempt-cap gate with needsFilling; the plan's literal !rootReached && needsFilling cannot fire on a full pane | open |  | 2026-09-13T17:52:02.854Z |  |
| 3 | 02 | unrun-verify | .planning/phases/02-live-log-view/02-04-PLAN.md |  | Task 3 human-check not run: manual readability pass in a real herdr pane at ~80/45/30/24x4 columns (02-VALIDATION.md manual-only item) | open |  | 2026-09-13T18:13:51.672Z |  |
| 4 | 02 | unrun-verify |  |  | 02-05 Task 2/3 verify: 'go test ./test/ -run TestLog' matches no test (exit 0, no tests to run); replaced with the full 'go test ./test/ -count=1' (67 s, green) | open |  | 2026-09-13T18:33:06.704Z |  |
| 5 | 02 | deviation | internal/tui/view.go |  | Rule 3: Task 1 also touched view.go (stateZone delegated to the new footerState) outside its declared file list, because Task 1's acceptance requires the +N counter to reach the frame; Task 3 then added the banner half | open |  | 2026-09-13T18:33:21.969Z |  |
| 6 | 02 | deviation | internal/tui/model_test.go |  | Rule 3: Task 3 also touched model_test.go (newTestModelLimit's call site moved to newModel's watch.Roots signature) outside its declared file list; the package does not compile otherwise | open |  | 2026-09-13T18:33:27.185Z |  |
| 7 | 02 | deviation | internal/tui/live.go |  | Rule 2: applied the UI-SPEC accent (SGRBoldYellow) to the three state-zone literals 02-06 introduced (copied <hash>, searching..., filter: marker) via the new stateStyle helper; the plan's task actions did not name the accent | open |  | 2026-09-13T18:56:55.172Z |  |
| 8 | 02 | deviation | go.mod |  | Rule 3: 'go mod tidy' added github.com/atotto/clipboard v0.1.4 (indirect) to go.mod/go.sum — required by bubbles/v2/textinput, which the / prompt imports; the plan's threat model T-02-SC assumed no dependency change in this plan | open |  | 2026-09-13T18:56:59.334Z |  |
| 9 | 02 | deviation | internal/tui/live_test.go |  | Rule 3: Task 2 also touched live_test.go (fakeFollower gains SetQuery/lastQuery and the 'hold' gate on ForceRefresh) outside the plan's files_modified list; the package's test build does not compile otherwise | open |  | 2026-09-13T18:56:59.452Z |  |
| 10 | 02 | deviation | internal/tui/live.go |  | Deferred: the +N new counter is not wrapped in the UI-SPEC accent (SGRBoldYellow reserved for the loud states, counter named among them); 02-06 styled the three literals it introduced but not 02-05's counter (scope boundary) — see deferred-items.md 'From plan 02-06' | open |  | 2026-09-13T18:56:59.571Z |  |
| 11 | 02 | deviation | internal/tui/filter_test.go |  | Rule 2: added TestPromptLiteralTraversal after the task commits — the threat register's T-02-28 mitigation names this plan asserting the prompt path's literal behaviour ("." reaching a traversal under --fixed-strings); the earlier commits asserted only the grammar side | open |  | 2026-09-13T18:59:10.629Z |  |
| 12 | 03 | stub | cmd/efx-next/main.go |  | writeRecapList prints a one-line-per-phase placeholder instead of the designed text mirror; 03-05 replaces it with render.WriteRecapText | fixed |  | 2026-09-14T10:18:37.605Z | 2026-09-14T11:48:07.940Z |
| 13 | 03 | deviation | internal/gsd/gsd.go |  | Rule 3: Task 3 also touched internal/gsd/gsd.go (readRoadmap owns the root+milestone ROADMAP merge) outside its declared file list; the merge has no other call site | open |  | 2026-09-14T10:18:41.592Z |  |
| 14 | 03 | deviation | internal/gsd/state.go |  | Rule 3: Task 1 also touched gsd.go/phase.go/state.go outside its declared file list — the corpus's malformed ROADMAP and STATE classes had no producer until classifyFrontmatterRegion was added and readRoadmap/readState called it | open |  | 2026-09-14T11:28:26.274Z |  |
| 15 | 03 | deviation | internal/gsd/frontmatter.go |  | Rule 3: Task 2 also touched phase.go/scan.go/uat.go/verify.go outside its declared file list — the truncation-state contract had to be threaded through every reader of the shared bounded frontmatter read | open |  | 2026-09-14T11:28:26.376Z |  |
| 16 | 03 | deviation | internal/gsd/verify.go |  | Rule 3: Task 3 also touched phase.go/uat.go/problems.go/uat_test.go outside its declared file list — the two-value findVerificationFile/findUAT signatures required call-site updates and every refusal had to be reported; problems.go gained File sanitization (ROBUST-03) | open |  | 2026-09-14T11:28:26.483Z |  |
| 17 | 03 | deviation | .planning/phases/02-live-log-view/02-06-SUMMARY.md |  | Live-tree verification: recap --json on this repository reports one pre-existing high malformed-frontmatter problem (plain scalar starting with a backtick), present already at the plan base ebd4efb; deliberately not fixed (out of scope, and a rewrite would perturb phase 2's coverage fingerprint) | open |  | 2026-09-14T11:28:26.584Z |  |
| 18 | 03 | deviation | internal/gsd/model.go |  | Rule 2: Task 1 also touched model.go and gsd.go outside its declared file list — Project.Current/LastComplete must live on the model and be computed once in parseTree after sortPhases, or the mirror (and Phase 4) would re-derive the position the plan prohibition forbids re-deriving | open |  | 2026-09-14T11:48:17.462Z |  |
| 19 | 03 | deviation | test/cli_contract_test.go |  | Rule 2: the --color=bogus rejection proof replaced with three invocations the flag set itself rejects (missing value, an unsupported flag, a trailing argument), because ProfileFrom published contract (internal/render/color.go) treats an unrecognised --color value as auto | open |  | 2026-09-14T11:48:17.584Z |  |
| 20 | 03 | deviation | test/live_tree_test.go |  | Rule 2: the unconditional live-tree half asserts the recorded malformed-frontmatter entry (WINDOWS id 17, 02-06-SUMMARY.md) verbatim plus a tolerated torn problem, rather than the empty problems array the plan action text names; the phase-2 artifact deliberately not fixed | open |  | 2026-09-14T11:48:17.698Z |  |
| 21 | 03 | deviation | test/network_test.go |  | Rule 2: measured import closure is 176 packages, not the 174 the plan action text recorded; the test comment carries the real measurement and its only net-prefixed members remain net/netip and net/url | open |  | 2026-09-14T11:48:19.936Z |  |
| 22 | 03 | deviation | .planning/phases/03-gsd-parser-headless/03-05-PLAN.md |  | Rule 2 (measurement correction): the wave gate predicted the predecessor tree at high and medium 0 with only low vocabulary drift; the real run publishes 24 problems (22 high malformed-frontmatter from its own @-leading YAML list items, 0 medium, the 2 predicted low drifts) — recorded as the real measurement, exit stays 0 | open |  | 2026-09-14T11:48:22.530Z |  |
| 23 | 04 | deviation | internal/render/recap_text.go |  | Rule 2 (one grammar): exported internal/render's report grammar (heading constants, glyphs, RecapIndent, RecapPositionLines, RecapAttentionLines, RecapCountColumn, RecapPhaseLine) so internal/tui/recap.go renders the mirror's vocabulary instead of a second spelling of it (D-10, T-04-03); the mirror's own output is byte-identical | open |  | 2026-09-14T16:09:20.504Z |  |
| 24 | 04 | deviation | internal/tui/keys.go |  | Rule 2/3 (D-08's cost): the log's footer ladder gained a NEW widest rung carrying `tab recap` so every UI-SPEC rung and width renders identically; under footerZones' unchanged precedence the ladder outranks the state, so at 80 cells with a state literal showing the state zone tail-truncates (`HEAD not loaded - r...`, `filter:path:interna...`) while the counter and `? help` survive. Phase-2 expectations (model_test.go, golden_test.go) and two goldens were re-measured, not loosened | open |  | 2026-09-14T16:09:25.664Z |  |
| 25 | 04 | deviation | internal/tui/model_test.go |  | Rule 3: replacing Run's Profile parameter with tui.Options broke the in-process call sites in model_test.go, a file the plan's files_modified does not name; call sites now pass Options{Profile: ...}, no assertion changed (committed with the feature) | open |  | 2026-09-14T16:09:28.593Z |  |
| 26 | 04 | deviation | internal/tui/view_test.go |  | Rule 3: Task 3 required extending TestHintLadder by name, and the per-view hintLadder/fullHelp signatures changed its call sites; the extracted assertions pin each ladder's switch entry and its trailing `? help` (file outside the plan's files_modified, committed in 4ffc022) | open |  | 2026-09-14T16:09:28.698Z |  |
| 27 | 04 | deviation | internal/render/recap_text_test.go |  | Rule 3 (plan-internal contradiction): Task 3's bar 'every existing assertion in recap_text_test.go must pass unmodified' is unsatisfiable for TestRecapTextSectionsAndOrder, whose whole-report byte comparison must admit the two added lines; the expectation was extended by exactly those two lines with every pre-existing line's bytes unchanged, and TestRecapTextGrowsByInsertionOnly proves the frozen pre-task sequence mechanically (T-04-13) | open |  | 2026-09-14T16:25:43.563Z |  |
| 28 | 04 | deviation | internal/tui/testdata/planning-fixture/ROADMAP.md |  | Phase 2's Progress row written 0/1 instead of the plan's literal 1/0 (phaseDivergences early-returns when DeclaredPlans <= 0) | open |  | 2026-09-14T16:38:38.335Z |  |
| 29 | 04 | deviation | internal/tui/testdata/golden-recap-root-80x24.golden |  | Root golden re-frozen deliberately for exactly one line: the recap root now marks its selected row with the > gutter (identity re-applied to the root), so '  ▸ 01 Fixture Diverging  0/1 plans' became '> ▸ 01 Fixture Diverging  0/1 plans'; no other body or footer byte moved (04-02) | open |  | 2026-09-14T17:06:18.322Z |  |
| 30 | 04 | deviation | internal/tui/keys.go |  | 04-02 Task 1 expanded the file set outside PLAN files_modified: keys.go (enterHint/escHint + the recap's Enter/Esc help group, D-08) and test/tui_pty_test.go (mark()/waitForOutputAfter, without which the ascent leg could pass on stale bytes) were required by the plan's own rules | open |  | 2026-09-14T17:06:18.723Z |  |
| 31 | 04 | stub | internal/tui/recap.go |  | D-13's reserved measured-KPI position renders no rows by design (T-04-22): the slot exists in the report grammar with no label, no placeholder and no zero, and Phase 5 fills it | open |  | 2026-09-14T18:01:14.461Z |  |
| 32 | 04 | stub | internal/tui/recap.go |  | D-13's reserved measured-KPI position renders no rows by design (T-04-22): the slot exists in the report grammar with no label, no placeholder and no zero; Phase 5 fills it | waived | duplicate of 31: the same reserved-position stub was appended twice by a retried call | 2026-09-14T18:01:18.106Z | 2026-09-14T18:01:26.431Z |
| 33 | 04 | deviation | internal/tui/testdata/golden-recap-stale-80x24.golden |  | Rule 3: the stale and updating goldens were regenerated in Task 1 rather than Task 3 — Task 1's verify regex covered them and their single-line diffs (the root progress line gaining the two annotations) were read there; Task 3 re-asserts stability | open |  | 2026-09-14T18:01:18.207Z |  |
| 34 | 04 | deviation | internal/tui/testdata/golden-recap-plan-80x24.golden |  | Planned regeneration turned out to be a no-op: the plan page's added coverage line sits in the summary block below the 80x24 band, so the frozen frame is byte-identical; asserted by the frozen-head check in TestRecapPlanPage and by the digest table in TestRecapKPIRules | open |  | 2026-09-14T18:01:18.307Z |  |
| 35 | 05 | deviation | internal/tui/testdata/golden-recap-kpi-clear-80x24.golden |  | 05-01 regenerated three further root-level goldens (kpi-clear, stale, updating) beyond the recap root the plan named: the Measured band renders in recapRootRows(), so every root-level frame carries it. | open |  | 2026-09-15T10:55:30.065Z |  |
| 36 | 05 | deviation | internal/tui/recap.go |  | THE GIT ROW IS UNREACHABLE AT 45x24: the recap report wraps past the body band at 45 cells and the measured rows are not selectable, so no root-level key scrolls them into view. Verified by driving the cursor to the last row and pressing page-down: the viewport offset stays 0 and the git row never enters the frame. TestGoldenRecapMeasured freezes the 45x24 frame as it renders rather than scrolling it into an unreachable shape. Phase 5 UAT call. | fixed |  | 2026-09-15T13:13:37.177Z | 2026-09-15T17:17:24.614Z |
| 37 | 05 | deviation | internal/render/box.go |  | Rule 3: render.WrapLine was exported rather than duplicating the wrap arithmetic in the tui: the fold's per-column wrap and the existing body wrap must be one function, and the export is the smallest change that keeps them so | open |  | 2026-09-15T21:23:16.239Z |  |
| 38 | 05 | deviation | internal/tui/recap.go |  | Rule 2: the measured card's left-column lines were cut and its clause rejoined via measuredCardClause/measuredCardParts, beyond the plan's named files, because a card line wider than 46 cells would otherwise break the joined frame's one-wrapped-row guarantee | open |  | 2026-09-15T21:23:16.341Z |  |
| 39 | 05 | deviation | internal/tui/recap_test.go |  | Rule 1: TestRecapWrapFollow's 80-tier leg was removed rather than repaired — at 80 cells the root folds, so the single-column follow premise that leg asserted no longer describes the shipped shape; the joined frame's own follow/reach gates cover it in TestJoinedFrameIntegrity | open |  | 2026-09-15T21:23:16.448Z |  |
| 40 | 05 | deviation | internal/tui/testdata/golden-recap-kpi-clear-80x24.golden |  | 05-12 regenerated six 80x24 root-level goldens deliberately (root, measured, measured-build, stale, updating, kpi-clear); the four band-free frames and the 45x24/30x10 stacked frames are pinned byte-identical by digest in TestJoinedFrameIntegrity and TestRecapFoldBoundary | open |  | 2026-09-15T21:23:16.556Z |  |
| 41 | quick-260916-bej | deviation | internal/tui/testdata/planning-fixture/STATE.md | 33 | The old section name survives in fixture prose (STATE.md blocker text + 02-UAT.md heading) and in the 7 goldens that render it; the quick task's Attention audit cannot reach zero without moving goldens the plan forbids moving | open |  | 2026-09-16T10:00:28.170Z |  |
| 42 | quick-260916-vj2 | deviation | internal/tui/model_test.go | 2031 | Rule 1: TestCopyHash's two assertions re-aimed off the plan's list — the copy confirmation is the state zone's own literal, so the +7-cell switch hint at 80 cells leaves it 13 cells beside the fixture's 11-cell counter and the 14-cell 'copied aaa1111' now truncates to 'copied aaa...'; the whole short hash no longer fits at that width, a cost the plan's measurement did not name | open |  | 2026-09-16T20:57:25.617Z |  |

````json
[
  {
    "id": 1,
    "kind": "deviation",
    "phase": "01",
    "file": "internal/git/discover.go",
    "line": null,
    "description": "Rule 2: added HeadSHAIn(ctx, dir) so the follower resolves HEAD in the git directory it was handed rather than the process cwd (HeadSHA delegates with \"\")",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-12T17:24:15.235Z",
    "resolved_at": null
  },
  {
    "id": 2,
    "kind": "deviation",
    "phase": "02",
    "file": "internal/tui/layout.go",
    "line": null,
    "description": "Rule 2: added needsFillRequest(rootReached, loading, attempts) so the cursor-at-the-bottom auto-load shares the liveness and attempt-cap gate with needsFilling; the plan's literal !rootReached && needsFilling cannot fire on a full pane",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-13T17:52:02.854Z",
    "resolved_at": null
  },
  {
    "id": 3,
    "kind": "unrun-verify",
    "phase": "02",
    "file": ".planning/phases/02-live-log-view/02-04-PLAN.md",
    "line": null,
    "description": "Task 3 human-check not run: manual readability pass in a real herdr pane at ~80/45/30/24x4 columns (02-VALIDATION.md manual-only item)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-13T18:13:51.672Z",
    "resolved_at": null
  },
  {
    "id": 4,
    "kind": "unrun-verify",
    "phase": "02",
    "file": "",
    "line": null,
    "description": "02-05 Task 2/3 verify: 'go test ./test/ -run TestLog' matches no test (exit 0, no tests to run); replaced with the full 'go test ./test/ -count=1' (67 s, green)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-13T18:33:06.704Z",
    "resolved_at": null
  },
  {
    "id": 5,
    "kind": "deviation",
    "phase": "02",
    "file": "internal/tui/view.go",
    "line": null,
    "description": "Rule 3: Task 1 also touched view.go (stateZone delegated to the new footerState) outside its declared file list, because Task 1's acceptance requires the +N counter to reach the frame; Task 3 then added the banner half",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-13T18:33:21.969Z",
    "resolved_at": null
  },
  {
    "id": 6,
    "kind": "deviation",
    "phase": "02",
    "file": "internal/tui/model_test.go",
    "line": null,
    "description": "Rule 3: Task 3 also touched model_test.go (newTestModelLimit's call site moved to newModel's watch.Roots signature) outside its declared file list; the package does not compile otherwise",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-13T18:33:27.185Z",
    "resolved_at": null
  },
  {
    "id": 7,
    "kind": "deviation",
    "phase": "02",
    "file": "internal/tui/live.go",
    "line": null,
    "description": "Rule 2: applied the UI-SPEC accent (SGRBoldYellow) to the three state-zone literals 02-06 introduced (copied <hash>, searching..., filter: marker) via the new stateStyle helper; the plan's task actions did not name the accent",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-13T18:56:55.172Z",
    "resolved_at": null
  },
  {
    "id": 8,
    "kind": "deviation",
    "phase": "02",
    "file": "go.mod",
    "line": null,
    "description": "Rule 3: 'go mod tidy' added github.com/atotto/clipboard v0.1.4 (indirect) to go.mod/go.sum — required by bubbles/v2/textinput, which the / prompt imports; the plan's threat model T-02-SC assumed no dependency change in this plan",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-13T18:56:59.334Z",
    "resolved_at": null
  },
  {
    "id": 9,
    "kind": "deviation",
    "phase": "02",
    "file": "internal/tui/live_test.go",
    "line": null,
    "description": "Rule 3: Task 2 also touched live_test.go (fakeFollower gains SetQuery/lastQuery and the 'hold' gate on ForceRefresh) outside the plan's files_modified list; the package's test build does not compile otherwise",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-13T18:56:59.452Z",
    "resolved_at": null
  },
  {
    "id": 10,
    "kind": "deviation",
    "phase": "02",
    "file": "internal/tui/live.go",
    "line": null,
    "description": "Deferred: the +N new counter is not wrapped in the UI-SPEC accent (SGRBoldYellow reserved for the loud states, counter named among them); 02-06 styled the three literals it introduced but not 02-05's counter (scope boundary) — see deferred-items.md 'From plan 02-06'",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-13T18:56:59.571Z",
    "resolved_at": null
  },
  {
    "id": 11,
    "kind": "deviation",
    "phase": "02",
    "file": "internal/tui/filter_test.go",
    "line": null,
    "description": "Rule 2: added TestPromptLiteralTraversal after the task commits — the threat register's T-02-28 mitigation names this plan asserting the prompt path's literal behaviour (\".\" reaching a traversal under --fixed-strings); the earlier commits asserted only the grammar side",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-13T18:59:10.629Z",
    "resolved_at": null
  },
  {
    "id": 12,
    "kind": "stub",
    "phase": "03",
    "file": "cmd/efx-next/main.go",
    "line": null,
    "description": "writeRecapList prints a one-line-per-phase placeholder instead of the designed text mirror; 03-05 replaces it with render.WriteRecapText",
    "status": "fixed",
    "reason": "",
    "recorded_at": "2026-09-14T10:18:37.605Z",
    "resolved_at": "2026-09-14T11:48:07.940Z",
    "milestone": "v2.0.5"
  },
  {
    "id": 13,
    "kind": "deviation",
    "phase": "03",
    "file": "internal/gsd/gsd.go",
    "line": null,
    "description": "Rule 3: Task 3 also touched internal/gsd/gsd.go (readRoadmap owns the root+milestone ROADMAP merge) outside its declared file list; the merge has no other call site",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T10:18:41.592Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 14,
    "kind": "deviation",
    "phase": "03",
    "file": "internal/gsd/state.go",
    "line": null,
    "description": "Rule 3: Task 1 also touched gsd.go/phase.go/state.go outside its declared file list — the corpus's malformed ROADMAP and STATE classes had no producer until classifyFrontmatterRegion was added and readRoadmap/readState called it",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T11:28:26.274Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 15,
    "kind": "deviation",
    "phase": "03",
    "file": "internal/gsd/frontmatter.go",
    "line": null,
    "description": "Rule 3: Task 2 also touched phase.go/scan.go/uat.go/verify.go outside its declared file list — the truncation-state contract had to be threaded through every reader of the shared bounded frontmatter read",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T11:28:26.376Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 16,
    "kind": "deviation",
    "phase": "03",
    "file": "internal/gsd/verify.go",
    "line": null,
    "description": "Rule 3: Task 3 also touched phase.go/uat.go/problems.go/uat_test.go outside its declared file list — the two-value findVerificationFile/findUAT signatures required call-site updates and every refusal had to be reported; problems.go gained File sanitization (ROBUST-03)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T11:28:26.483Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 17,
    "kind": "deviation",
    "phase": "03",
    "file": ".planning/phases/02-live-log-view/02-06-SUMMARY.md",
    "line": null,
    "description": "Live-tree verification: recap --json on this repository reports one pre-existing high malformed-frontmatter problem (plain scalar starting with a backtick), present already at the plan base ebd4efb; deliberately not fixed (out of scope, and a rewrite would perturb phase 2's coverage fingerprint)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T11:28:26.584Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 18,
    "kind": "deviation",
    "phase": "03",
    "file": "internal/gsd/model.go",
    "line": null,
    "description": "Rule 2: Task 1 also touched model.go and gsd.go outside its declared file list — Project.Current/LastComplete must live on the model and be computed once in parseTree after sortPhases, or the mirror (and Phase 4) would re-derive the position the plan prohibition forbids re-deriving",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T11:48:17.462Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 19,
    "kind": "deviation",
    "phase": "03",
    "file": "test/cli_contract_test.go",
    "line": null,
    "description": "Rule 2: the --color=bogus rejection proof replaced with three invocations the flag set itself rejects (missing value, an unsupported flag, a trailing argument), because ProfileFrom published contract (internal/render/color.go) treats an unrecognised --color value as auto",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T11:48:17.584Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 20,
    "kind": "deviation",
    "phase": "03",
    "file": "test/live_tree_test.go",
    "line": null,
    "description": "Rule 2: the unconditional live-tree half asserts the recorded malformed-frontmatter entry (WINDOWS id 17, 02-06-SUMMARY.md) verbatim plus a tolerated torn problem, rather than the empty problems array the plan action text names; the phase-2 artifact deliberately not fixed",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T11:48:17.698Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 21,
    "kind": "deviation",
    "phase": "03",
    "file": "test/network_test.go",
    "line": null,
    "description": "Rule 2: measured import closure is 176 packages, not the 174 the plan action text recorded; the test comment carries the real measurement and its only net-prefixed members remain net/netip and net/url",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T11:48:19.936Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 22,
    "kind": "deviation",
    "phase": "03",
    "file": ".planning/phases/03-gsd-parser-headless/03-05-PLAN.md",
    "line": null,
    "description": "Rule 2 (measurement correction): the wave gate predicted the predecessor tree at high and medium 0 with only low vocabulary drift; the real run publishes 24 problems (22 high malformed-frontmatter from its own @-leading YAML list items, 0 medium, the 2 predicted low drifts) — recorded as the real measurement, exit stays 0",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T11:48:22.530Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 23,
    "kind": "deviation",
    "phase": "04",
    "file": "internal/render/recap_text.go",
    "line": null,
    "description": "Rule 2 (one grammar): exported internal/render's report grammar (heading constants, glyphs, RecapIndent, RecapPositionLines, RecapAttentionLines, RecapCountColumn, RecapPhaseLine) so internal/tui/recap.go renders the mirror's vocabulary instead of a second spelling of it (D-10, T-04-03); the mirror's own output is byte-identical",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T16:09:20.504Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 24,
    "kind": "deviation",
    "phase": "04",
    "file": "internal/tui/keys.go",
    "line": null,
    "description": "Rule 2/3 (D-08's cost): the log's footer ladder gained a NEW widest rung carrying `tab recap` so every UI-SPEC rung and width renders identically; under footerZones' unchanged precedence the ladder outranks the state, so at 80 cells with a state literal showing the state zone tail-truncates (`HEAD not loaded - r...`, `filter:path:interna...`) while the counter and `? help` survive. Phase-2 expectations (model_test.go, golden_test.go) and two goldens were re-measured, not loosened",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T16:09:25.664Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 25,
    "kind": "deviation",
    "phase": "04",
    "file": "internal/tui/model_test.go",
    "line": null,
    "description": "Rule 3: replacing Run's Profile parameter with tui.Options broke the in-process call sites in model_test.go, a file the plan's files_modified does not name; call sites now pass Options{Profile: ...}, no assertion changed (committed with the feature)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T16:09:28.593Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 26,
    "kind": "deviation",
    "phase": "04",
    "file": "internal/tui/view_test.go",
    "line": null,
    "description": "Rule 3: Task 3 required extending TestHintLadder by name, and the per-view hintLadder/fullHelp signatures changed its call sites; the extracted assertions pin each ladder's switch entry and its trailing `? help` (file outside the plan's files_modified, committed in 4ffc022)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T16:09:28.698Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 27,
    "kind": "deviation",
    "phase": "04",
    "file": "internal/render/recap_text_test.go",
    "line": null,
    "description": "Rule 3 (plan-internal contradiction): Task 3's bar 'every existing assertion in recap_text_test.go must pass unmodified' is unsatisfiable for TestRecapTextSectionsAndOrder, whose whole-report byte comparison must admit the two added lines; the expectation was extended by exactly those two lines with every pre-existing line's bytes unchanged, and TestRecapTextGrowsByInsertionOnly proves the frozen pre-task sequence mechanically (T-04-13)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T16:25:43.563Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 28,
    "kind": "deviation",
    "phase": "04",
    "file": "internal/tui/testdata/planning-fixture/ROADMAP.md",
    "line": null,
    "description": "Phase 2's Progress row written 0/1 instead of the plan's literal 1/0 (phaseDivergences early-returns when DeclaredPlans <= 0)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T16:38:38.335Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 29,
    "kind": "deviation",
    "phase": "04",
    "file": "internal/tui/testdata/golden-recap-root-80x24.golden",
    "line": null,
    "description": "Root golden re-frozen deliberately for exactly one line: the recap root now marks its selected row with the > gutter (identity re-applied to the root), so '  ▸ 01 Fixture Diverging  0/1 plans' became '> ▸ 01 Fixture Diverging  0/1 plans'; no other body or footer byte moved (04-02)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T17:06:18.322Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 30,
    "kind": "deviation",
    "phase": "04",
    "file": "internal/tui/keys.go",
    "line": null,
    "description": "04-02 Task 1 expanded the file set outside PLAN files_modified: keys.go (enterHint/escHint + the recap's Enter/Esc help group, D-08) and test/tui_pty_test.go (mark()/waitForOutputAfter, without which the ascent leg could pass on stale bytes) were required by the plan's own rules",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T17:06:18.723Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 31,
    "kind": "stub",
    "phase": "04",
    "file": "internal/tui/recap.go",
    "line": null,
    "description": "D-13's reserved measured-KPI position renders no rows by design (T-04-22): the slot exists in the report grammar with no label, no placeholder and no zero, and Phase 5 fills it",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T18:01:14.461Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 32,
    "kind": "stub",
    "phase": "04",
    "file": "internal/tui/recap.go",
    "line": null,
    "description": "D-13's reserved measured-KPI position renders no rows by design (T-04-22): the slot exists in the report grammar with no label, no placeholder and no zero; Phase 5 fills it",
    "status": "waived",
    "reason": "duplicate of 31: the same reserved-position stub was appended twice by a retried call",
    "recorded_at": "2026-09-14T18:01:18.106Z",
    "resolved_at": "2026-09-14T18:01:26.431Z",
    "milestone": "v2.0.5"
  },
  {
    "id": 33,
    "kind": "deviation",
    "phase": "04",
    "file": "internal/tui/testdata/golden-recap-stale-80x24.golden",
    "line": null,
    "description": "Rule 3: the stale and updating goldens were regenerated in Task 1 rather than Task 3 — Task 1's verify regex covered them and their single-line diffs (the root progress line gaining the two annotations) were read there; Task 3 re-asserts stability",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T18:01:18.207Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 34,
    "kind": "deviation",
    "phase": "04",
    "file": "internal/tui/testdata/golden-recap-plan-80x24.golden",
    "line": null,
    "description": "Planned regeneration turned out to be a no-op: the plan page's added coverage line sits in the summary block below the 80x24 band, so the frozen frame is byte-identical; asserted by the frozen-head check in TestRecapPlanPage and by the digest table in TestRecapKPIRules",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-14T18:01:18.307Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 35,
    "kind": "deviation",
    "phase": "05",
    "file": "internal/tui/testdata/golden-recap-kpi-clear-80x24.golden",
    "line": null,
    "description": "05-01 regenerated three further root-level goldens (kpi-clear, stale, updating) beyond the recap root the plan named: the Measured band renders in recapRootRows(), so every root-level frame carries it.",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-15T10:55:30.065Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 36,
    "kind": "deviation",
    "phase": "05",
    "file": "internal/tui/recap.go",
    "line": null,
    "description": "THE GIT ROW IS UNREACHABLE AT 45x24: the recap report wraps past the body band at 45 cells and the measured rows are not selectable, so no root-level key scrolls them into view. Verified by driving the cursor to the last row and pressing page-down: the viewport offset stays 0 and the git row never enters the frame. TestGoldenRecapMeasured freezes the 45x24 frame as it renders rather than scrolling it into an unreachable shape. Phase 5 UAT call.",
    "status": "fixed",
    "reason": "",
    "recorded_at": "2026-09-15T13:13:37.177Z",
    "resolved_at": "2026-09-15T17:17:24.614Z",
    "milestone": "v2.0.5"
  },
  {
    "id": 37,
    "kind": "deviation",
    "phase": "05",
    "file": "internal/render/box.go",
    "line": null,
    "description": "Rule 3: render.WrapLine was exported rather than duplicating the wrap arithmetic in the tui: the fold's per-column wrap and the existing body wrap must be one function, and the export is the smallest change that keeps them so",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-15T21:23:16.239Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 38,
    "kind": "deviation",
    "phase": "05",
    "file": "internal/tui/recap.go",
    "line": null,
    "description": "Rule 2: the measured card's left-column lines were cut and its clause rejoined via measuredCardClause/measuredCardParts, beyond the plan's named files, because a card line wider than 46 cells would otherwise break the joined frame's one-wrapped-row guarantee",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-15T21:23:16.341Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 39,
    "kind": "deviation",
    "phase": "05",
    "file": "internal/tui/recap_test.go",
    "line": null,
    "description": "Rule 1: TestRecapWrapFollow's 80-tier leg was removed rather than repaired — at 80 cells the root folds, so the single-column follow premise that leg asserted no longer describes the shipped shape; the joined frame's own follow/reach gates cover it in TestJoinedFrameIntegrity",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-15T21:23:16.448Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 40,
    "kind": "deviation",
    "phase": "05",
    "file": "internal/tui/testdata/golden-recap-kpi-clear-80x24.golden",
    "line": null,
    "description": "05-12 regenerated six 80x24 root-level goldens deliberately (root, measured, measured-build, stale, updating, kpi-clear); the four band-free frames and the 45x24/30x10 stacked frames are pinned byte-identical by digest in TestJoinedFrameIntegrity and TestRecapFoldBoundary",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-15T21:23:16.556Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 41,
    "kind": "deviation",
    "phase": "quick-260916-bej",
    "file": "internal/tui/testdata/planning-fixture/STATE.md",
    "line": 33,
    "description": "The old section name survives in fixture prose (STATE.md blocker text + 02-UAT.md heading) and in the 7 goldens that render it; the quick task's Attention audit cannot reach zero without moving goldens the plan forbids moving",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-16T10:00:28.170Z",
    "resolved_at": null,
    "milestone": "v2.0.5"
  },
  {
    "id": 42,
    "kind": "deviation",
    "phase": "quick-260916-vj2",
    "file": "internal/tui/model_test.go",
    "line": 2031,
    "description": "Rule 1: TestCopyHash's two assertions re-aimed off the plan's list — the copy confirmation is the state zone's own literal, so the +7-cell switch hint at 80 cells leaves it 13 cells beside the fixture's 11-cell counter and the 14-cell 'copied aaa1111' now truncates to 'copied aaa...'; the whole short hash no longer fits at that width, a cost the plan's measurement did not name",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-09-16T20:57:25.617Z",
    "resolved_at": null,
    "milestone": "v1.0.0"
  }
]
````
