# Quick Task 260916-bej: Design UI enhancement — recap, phase & plan screens - Context

**Gathered:** 2026-09-16
**Status:** Ready for planning

<domain>
## Task Boundary

The three recap surfaces — root recap, phase detail, plan detail — look too textish and need a real design pass: 2-column layouts, KPI-styled figures with color, per-block internal scrolling (never a global page scroll), and lipgloss-grade chrome. Each screen currently shares one global viewport per level (the whole page scrolls as one); the redesign gives each block its own viewport and a Tab-cycled focus model.

</domain>

<decisions>
## Implementation Decisions

### Section naming & wording
- "Measured" block header → "KPI" (`recapMeasuredHeading` in internal/tui/recap.go).
- "Attention" block header → "Warming" — the user was asked explicitly and confirmed the exact string "Warming" is INTENTIONAL (not a typo for "Warning").
- Warming block body: one blank line between each section (each blocker entry); replace the "-" marker with "•".
- The heading constants are shared between the TUI and the `efx-next text` mirror — renames follow the one-grammar discipline and stay in sync across both surfaces.

### Recap root — block layout & fit
- Keep the current block set and 2-column split: left column = KPI (loc figures), git stats, Phases; right column = Position, Warming.
- "Position" gets the same KPI-style presentation as the figure blocks (it is a stats block, not prose).
- The blocks must FIT the viewport: no page-level scroll. Each block has its own internal scroll.
- Block titles are embedded in the top border (`─── KPI ───`) to save vertical space.

### Focus & scroll model
- Primary block starts focused on entry: recap root → Phases; phase/plan detail → the waves/plans block.
- Inside the recap family, Tab / Shift+Tab cycle focus between blocks.
- Esc escapes the recap family back to the log view (from the recap root; at deeper levels Esc keeps stepping up a level as today).
- From the log view, Tab still opens the recap (unchanged).
- j/k move the selection within the focused block and only that block scrolls (selection-follows-scroll); page keys (space/b, d/u) and g/G also act inside the focused block. No global scroll exists anywhere.

### Phase & plan screens — layout
- KPI band across the top: coverage, verification (gaps / human checkpoints), blocked UAT — as colored KPI cards.
- Waves split into TWO independently scrolling columns below the band (waves 1–2 | waves 3–4 …).
- Plan detail screen: same treatment (KPI band + 2-column body, own scroll per block).

### Color system
- Accent chrome + semantic values: block titles/borders carry a signature accent (violet/pink family, lipgloss-example vibe); KPI values carry meaning colors — green ok/complete, amber in-progress/warn, red blocked; dim for labels and secondary text.
- Titles inside the border (see above).
- Must degrade cleanly under NO_COLOR / non-TTY — the existing `render.Profile` gate is the one color switch.

### Narrow panes
- Below a width threshold (~64 cols, exact value Claude's discretion) the 2-column screens stack their blocks into one vertical column; every block still scrolls internally, Tab still cycles, h/l still pan inside the focused block. Never a global scroll.

### Claude's Discretion
- Exact accent hue, exact stack threshold, KPI card internals (single- vs two-line), focus-highlight treatment, Tab cycle order, plan-detail column contents, and how the existing tests/golden files are updated.

</decisions>

<specifics>
## Specific Ideas

- The lipgloss example app (https://github.com/charmbracelet/lipgloss — the "Blush" sample the user linked) is the vibe reference: bordered boxes with embedded titles, accent-colored chips/labels, colored list rows.
- Current look is too "textish"; the user explicitly wants KPI figures with color, 2-col layouts on all three screens, and per-block scroll.
- Rejected state: the screenshot where scrolling the page moved Phases out of view while the Warming/Attention prose continued (global scroll).

</specifics>

<canonical_refs>
## Canonical References

- https://github.com/charmbracelet/lipgloss — design-language reference the user named.
- internal/render/recap_text.go — heading constants + text mirror ("one body, two surfaces": TUI and `efx-next text` share the model-derived bodies).
- internal/tui/recap.go — recap levels, rows, drill-down, current single viewport per level.
- internal/tui/keys.go — key map (`Switch` binding currently tab) and the footer hint ladder.
- `.claude/CLAUDE.md` — project constraints: keyboard-first, no mouse capture, narrow-pane, read-only, English labels.

</canonical_refs>
