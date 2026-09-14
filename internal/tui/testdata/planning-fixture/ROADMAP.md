# Roadmap: recap fixture

## Overview

The smallest real GSD tree the recap's tests are rendered from: two phases whose
ROADMAP-declared counts disagree with their artifacts on one side and agree on
the other, and one phase carrying a failed verification, a non-autonomous plan
and a blocked UAT item at once.

## Phases

- [ ] **Phase 1: Fixture Diverging** - The phase whose ROADMAP row disagrees with the artifacts on disk
- [ ] **Phase 2: Fixture Phase** - The phase whose ROADMAP row agrees with the artifacts, attention facts included

## Phase Details

### Phase 1: Fixture Diverging

**Goal**: A phase whose declared counts and derived counts really disagree.
**Mode:** mvp
**Depends on**: Nothing (first phase)
**Requirements**: FIX-01
**Success Criteria** (what must be TRUE):

  1. The parse publishes both the declared pair and the artifact-derived pair.

### Phase 2: Fixture Phase

**Goal**: A phase whose declared counts agree while its attention figures are not zero.
**Mode:** mvp
**Depends on**: Phase 1
**Requirements**: FIX-02
**Success Criteria** (what must be TRUE):

  1. The three attention figures are non-zero on one entity.

## Progress

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Fixture Diverging | 2/2 | In progress | - |
| 2. Fixture Phase | 0/1 | In progress | - |
