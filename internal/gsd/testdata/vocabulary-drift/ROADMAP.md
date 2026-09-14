# Roadmap: vocabulary drift

## Overview

A two-phase tree written by a different vintage: every artifact kind carries at
least one value the current templates do not declare, so the classifier's drift
path is exercised end to end without touching the current-vintage fixture.

## Phases

- [x] **Phase 1: Drift** - An older vintage whose status, verdicts and results all sit outside the sets this tool knows
- [ ] **Phase 2: Older Vintage** - The same vintage's SUMMARY and UAT statuses, on a phase of their own

## Phase Details

### Phase 1: Drift

**Goal**: An artifact set written by another vintage parses end to end without losing a value.
**Mode:** mvp

### Phase 2: Older Vintage

**Goal**: The SUMMARY-status drift and the UAT-status drift are carried by their own phase.
**Mode:** mvp
