---
schema_version: 1
open_count: 6
waived_count: 0
fixed_count: 0
total_count: 6
last_updated: 2026-09-13T18:33:27.185Z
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
  }
]
````
