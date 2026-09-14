# Roadmap: efx-next

## Overview

efx-next is an event-driven state mirror: both views render a filesystem that
git and Claude Code rewrite continuously. Phase 1 builds the git seam and the
bounded-window data model; Phase 2 assembles the live log view over it.

## Phases

- [x] **Phase 1: Headless Foundation** - Git seam, bounded-window data model and event-driven watcher, exposed as a scriptable `efx-next log` (completed 2026-09-13)
- [ ] **Phase 2: Live Log View** - Keyboard-driven, narrow-pane commit log that keeps itself current without relaunching

## Phase Details

### Phase 1: Headless Foundation

**Goal**: The tool can watch a real repository and expose accurate, bounded commit data headlessly.
**Mode:** mvp
**Depends on**: Nothing (first phase)
**Requirements**: CLI-02, CLI-03, LOG-01
**Success Criteria** (what must be TRUE):

  1. Running `efx-next log` and `efx-next log --json` prints a bounded first window, usable outside a TTY.
  2. Committing, checking out, or branching triggers exactly one refresh within ~1 s of the change.

### Phase 2: Live Log View

**Goal**: A user in a narrow pane can read the repository's live commit history without relaunching.
**Mode:** mvp
**Depends on**: Phase 1
**Requirements**: CLI-01, LOG-03
**Success Criteria** (what must be TRUE):

  1. The commit graph is on screen from the bounded first window.

## Progress

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Headless Foundation | 1/1 | Complete    | 2026-09-13 |
| 2. Live Log View | 0/1 | In progress | - |
