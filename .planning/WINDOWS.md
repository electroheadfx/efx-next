---
schema_version: 1
open_count: 2
waived_count: 0
fixed_count: 0
total_count: 2
last_updated: 2026-09-13T17:52:02.854Z
---

# Broken Windows Ledger

> Cross-phase defect register. With `workflow.windows_enforce` enabled, `/gsd-ship` blocks while `open_count > 0`.
> Waive with `gsd-tools windows waive <id> "<reason>"` (reason required).
> Mark fixed with `gsd-tools windows fixed <id>`.

| id | phase | kind | file | line | description | status | reason | recorded_at | resolved_at |
|----|-------|------|------|------|-------------|--------|--------|-------------|-------------|
| 1 | 01 | deviation | internal/git/discover.go |  | Rule 2: added HeadSHAIn(ctx, dir) so the follower resolves HEAD in the git directory it was handed rather than the process cwd (HeadSHA delegates with "") | open |  | 2026-09-12T17:24:15.235Z |  |
| 2 | 02 | deviation | internal/tui/layout.go |  | Rule 2: added needsFillRequest(rootReached, loading, attempts) so the cursor-at-the-bottom auto-load shares the liveness and attempt-cap gate with needsFilling; the plan's literal !rootReached && needsFilling cannot fire on a full pane | open |  | 2026-09-13T17:52:02.854Z |  |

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
  }
]
````
