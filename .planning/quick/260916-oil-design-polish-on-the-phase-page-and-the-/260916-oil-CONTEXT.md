# Quick Task 260916-oil: Design polish on the phase page and the waves page - Context

**Gathered:** 2026-09-16
**Status:** Ready for planning

<domain>
## Task Boundary

Design polish on the phase page (plan page screen) and the waves page (phase screen), both derived from the main recap page's 3/4 + 1/4 column layout.

- Plan page: move Execution up beside the status band; fold wave + autonomy into the status card; Must haves and Summary below at 1/2–1/2; remove the raw `must_haves` key titles inside the Must haves box.
- Waves page: the two wave section boxes become 1/2–1/2 instead of 3/4 + 1/4.
- Global: colorized titles/labels (e.g. "• Wave 1 • 3 plans" with "Wave 1" colored and "3 plans" gray), statuses tone-coded, consistent label colorization, graphic and readable rather than plain white text.

</domain>

<decisions>
## Implementation Decisions

### Must haves box
- Drop the raw `must_haves:` line — it duplicates the box title.
- `truths` / `artifacts` / `key_links` / `prohibitions` become styled, colored sub-headings rendered as human labels, not raw YAML keys.
- An empty list still renders the explicit `none` (project's explicit-absence rule stands: a reader can tell "declares nothing" from "not rendered").

### Plan page first row — Execution's new home
- Row 1 is [Execution 3/4 | status/wave/auto 1/4]: the Execution box moves up beside a single card that now carries status, wave and autonomy together.
- The Execution box drops `wave:` and `autonomous:` — the card owns them now.
- The Execution box keeps exactly two facts: `status` and `depends_on`, with `depends_on` relabeled **`Depends on:`** (human label, not the raw key).
- The page must never show both "Autonomy" and "autonomous" as separate words — the user flagged the pair as suspect/redundant; one term only. The word "autonomous" disappears from the plan page.
- With two facts left, the Execution box's content fits on one line.
- Row 2 is [Must haves 1/2 | Summary 1/2].

### Waves page
- The two wave section boxes (e.g. Waves 1–4 / Waves 5–7) split 1/2–1/2, not the current 3/5–2/5.

### Color & glyph system (all recap surfaces)
- Single-width unicode glyphs only (◆ ● ✓ ▸ • …); emoji are excluded (double-width breaks the narrow-pane grid).
- Titles colorized: e.g. "• Wave 1 • 3 plans" — "Wave 1" carries the color, "3 plans" (counts) render gray.
- Status words tone-coded: complete → green, in-progress/partial → amber, blocked/error → red — matching the existing coverage tone map (green at 100%, amber below).
- Labels such as `coverage:`, `status:`, `Depends on:` colorized consistently across the recap root, the phase page and the plan page.
- Raw YAML keys rendered as human labels everywhere they surface.

### Claude's Discretion
- Exact glyph per state; the merged card's exact title and internal composition (three labelled rows vs compact figures); tone shades; narrow-pane stacking thresholds; which existing tone helpers to reuse vs add.

</decisions>

<specifics>
## Specific Ideas

- The user's target is "a graphic ui, lisible and not white text overall" — visual hierarchy through color, not more content.
- Reference screenshots (in the task description): waves page with Waves 1–4 | Waves 5–7 boxes at 3/4 + 1/4; plan 05-01 page with Status/Wave/Autonomy cards, Execution, Must haves, Summary.
- Existing code anchors: `internal/tui/recap.go` (`recapPlanPage`, `recapPhaseBody`, `recapMustHaves`, `recapPlanExecution`, band card specs), `internal/tui/columns.go` (`columnWidthsSplit` 3/5 arithmetic), `internal/render` (tone helpers, e.g. `recapCoverageTone` green-at-100%).

</specifics>

<canonical_refs>
## Canonical References

- `internal/tui/recap.go` — the recap page composers (bands, blocks, headings).
- `internal/tui/columns.go` — the column-split arithmetic the pages lay out with.
- `internal/render/box.go` — the box/block chrome.
- Prior UI-SPEC two-column rule (referenced in `columns.go` comments as the shared threshold) — the 1/2 splits must keep honoring the fold-below-threshold behavior.

</canonical_refs>
