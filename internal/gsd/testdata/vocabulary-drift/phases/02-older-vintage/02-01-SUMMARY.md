---
phase: 02-older-vintage
plan: 01
status: verified
subsystem: parser
tags: [vocabulary]

requires: []
provides:
  - the SUMMARY-status drift this task's rule is pinned against

actuals:
  tokens: 42000
  tasks: 3
  commits: 5

key-files:
  created:
    - internal/gsd/flags.go
  modified:
    - internal/gsd/phase.go

key-decisions:
  - "The same vintage wrote `verified` for its verification status and its summary status."

requirements-completed: [RECAP-04]
---

# Phase 2 Plan 1: Older Vintage Summary

A summary whose status the current templates do not declare, kept raw and
flagged once.
