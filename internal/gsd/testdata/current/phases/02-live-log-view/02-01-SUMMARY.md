---
phase: 02-live-log-view
plan: 01
subsystem: ui
tags: [bubbletea, lipgloss, bubbles, tui, golden-frames, pty]

requires:
  - phase: 01-core-pipeline
    provides: the bounded window pipeline (git.Extract, log.ParseWindow, log.Slice), the sanitized log.Commit/Window model, the internal/render palette and WriteText mirror, internal/follow's snapshot-on-event Follower, and the two-valued exit contract in cmd/efx-next
provides:
  - the interactive tier: a bare `efx-next` enters the Log view on the alternate screen, renders the loading row and then the follower's bounded window
affects: [02-02]

actuals:
  tokens: 17427
  tasks: 3
  commits: 6
plan_head_before: ef43d6b802a6bb333667bb7aacde53bf26b77798

tech-stack:
  added: []
  patterns:
    - "Clock seam: relative labels are computed when a window arrives and stored in row strings, so render() reads no clock and two consecutive frames are byte-identical"

key-files:
  created:
    - internal/tui/model.go
    - internal/tui/view.go
  modified:
    - cmd/efx-next/main.go

key-decisions:
  - "The help body is split into two macro-columns by the frame (mid = len(groups)/2), keeping Move/Page/Pan in the left column and Search/View/Copy/Quit in the right."

requirements-completed: [CLI-01, ROBUST-01]

coverage:
  - id: D1
    description: "A bare `efx-next` on a terminal enters the Log view on the alternate screen, never blank at launch, with the follower started from Init()"
    requirement: CLI-01
    verification:
      - kind: integration
        ref: "test/tui_pty_test.go#TestTerminalRestore"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestWindowMsgReceipt"
        status: pass
    human_judgment: false
  - id: D3
    description: "The two-valued exit contract: clean quit and interrupt exit 0, a recovered panic exits 1"
    requirement: ROBUST-01
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestTUIExitMapping"
        status: pass
    human_judgment: false
  - id: D8
    description: "Real-pane legibility at ~80, ~45, ~30 and 24x4 columns"
    verification: []
    human_judgment: true
    rationale: "Whether the layout reads well in an actual herdr pane is an aesthetic judgement the golden frames cannot make; the plan records it as the manual UAT item in 02-VALIDATION.md."

# Metrics
duration: 19min
---

# Phase 2 Plan 1: Live Log View Summary

A bare `efx-next` enters the Log view and the follower fills it from the bounded
window.
