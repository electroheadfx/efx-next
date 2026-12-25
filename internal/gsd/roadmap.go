package gsd

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/electroheadfx/efx-next/internal/log"
)

// Layout labels. Detection is a read of the headings, never a count of
// matches: a flat ROADMAP with one bullet and a milestone-grouped ROADMAP with
// one milestone must be distinguishable.
const (
	LayoutFlat             = "flat"
	LayoutMilestoneGrouped = "milestone-grouped"
)

var (
	// phaseHeadingRe is the pinned gsd-core phase-heading grammar: level
	// agnostic (`##` through `####`), case-insensitive, an optional `Phase`
	// prefix, the phase token, an optional parenthesised tag, then the name.
	phaseHeadingRe = regexp.MustCompile(`(?i)^ {0,3}#{2,4}\s*(?:Phase\s+)?([A-Za-z]?\d+[A-Z]?(?:[.-]\d+)*)(?:\s*\(([^)\n]{0,200})\))?\s*:\s*(\S.*)$`)

	// phaseBulletRe accepts a checkbox bullet naming a phase. The token must be
	// followed by a colon (or end the line): gsd-core's checkbox pattern pins
	// the same `[:\s]` boundary, and without it the plan checklist entries in a
	// `Plans:` section (`- [x] 01-01-PLAN.md — ...`) would mint phantom phases
	// from their own plan ids.
	phaseBulletRe = regexp.MustCompile(`(?i)^-\s*\[([ x])\]\s*(?:Phase\s+)?([A-Za-z]?\d+[A-Z]?(?:[.-]\d+)*)(?:\s*\(([^)\n]{0,200})\))?(?:\s*:\s*(.*))?$`)

	headingRe = regexp.MustCompile(`^ {0,3}(#{1,6})\s+\S`)

	// milestoneHeadingRe reads a heading that names a milestone rather than a
	// phase: `## Milestones`, `## v0.1.0`, `## M3`.
	milestoneHeadingRe = regexp.MustCompile(`(?i)^(?:milestones?|v?\d+\.\d+\.\d+|m\d+)\b`)

	// milestoneSectionRe reads the section heading that groups a project's
	// phases under milestones rather than under `## Phases`.
	milestoneSectionRe = regexp.MustCompile(`(?i)^milestones?\b`)

	countdownRe = regexp.MustCompile(`\((\d+)\s*/\s*(\d+)\s+plans?\)`)
	insertedRe  = regexp.MustCompile(`(?i)\(INSERTED\)`)

	cellTokenRe      = regexp.MustCompile(`^[A-Za-z]?\d+[A-Z]?(?:[.-]\d+)*`)
	ratioRe          = regexp.MustCompile(`^(\d+)\s*/\s*(\d+)`)
	ratioNumeratorRe = regexp.MustCompile(`^(\d+)\s*/\s*\S+`)

	goalLineRe         = regexp.MustCompile(`(?i)^\s*\*\*Goal(?::\*\*|\*\*:)\s*(.*)$`)
	modeLineRe         = regexp.MustCompile(`(?i)^\s*\*\*Mode(?::\*\*|\*\*:)\s*(.*)$`)
	requirementsLineRe = regexp.MustCompile(`(?i)^\s*\*\*Requirements(?::\*\*|\*\*:)\s*(.*)$`)
	criteriaLineRe     = regexp.MustCompile(`(?i)^\s*\*\*Success Criteria(?:\*\*\s*(?:\([^)]*\))?|:\*\*)\s*:?[ \t]*$`)
	numberedItemRe     = regexp.MustCompile(`^\s*\d+[.)]\s+(\S.*)$`)
)

// scanRoadmapDocument parses one ROADMAP document into phase observations.
//
// Bullets and detail headings feed one inventory keyed by the canonical token,
// so a phase named by both sources is inventoried once and a phase named by
// only one is still inventoried. Sections are located by heading text and every
// one is optional: a missing section yields no phases from that source and no
// problem — absence is state, not damage. A `## Backlog` section is gsd-core's
// parking lot for unsequenced 999.x ideas (`add-backlog`), not a phase
// sequence, so its body is masked out before bullets and detail headings are
// scanned and nothing inside it is inventoried as a phase.
func scanRoadmapDocument(content []byte, milestone string) []Phase {
	raw := splitLines(content)
	lines := stripEmphasisLines(raw)
	raw, lines = maskBacklogSections(raw, lines)
	bullets := scanPhaseBullets(lines, milestone)
	// Headings are matched on the emphasis-stripped lines, but their sections
	// are read from the raw lines: the detail labels (`**Goal**:`) carry their
	// own emphasis, and stripping it would hide the label from the reader.
	headings := scanPhaseHeadings(raw, lines, milestone)
	return mergeInventory(bullets, headings)
}

// roadmapLayout classifies a ROADMAP document's layout from its headings — a
// read of the heading structure, never a count of matches, so a flat ROADMAP
// with one bullet and a milestone-grouped ROADMAP with one milestone stay
// distinguishable.
//
// The document is milestone-grouped when it carries a `## Milestones` section,
// or when its phase bullets sit under a milestone-labelled heading rather than
// under `## Phases`. Anything else is flat.
func roadmapLayout(content []byte) string {
	lines := splitLines(content)
	for _, line := range lines {
		text, ok := headingText(line)
		if !ok {
			continue
		}
		if milestoneSectionRe.MatchString(strings.TrimSpace(text)) {
			return LayoutMilestoneGrouped
		}
	}
	section := ""
	for _, line := range lines {
		if text, ok := headingText(line); ok {
			section = strings.TrimSpace(text)
			continue
		}
		if !phaseBulletRe.MatchString(stripEmphasis(line)) {
			continue
		}
		if milestoneHeadingRe.MatchString(section) {
			return LayoutMilestoneGrouped
		}
	}
	return LayoutFlat
}

// scanPhaseBullets reads the checkbox bullets that name phases.
func scanPhaseBullets(lines []string, milestone string) []Phase {
	out := make([]Phase, 0)
	for _, line := range lines {
		m := phaseBulletRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		token, rest := m[2], m[4]
		p := Phase{
			ID:               canonicalPhaseKey(token),
			Num:              log.Sanitize(token),
			Milestone:        log.Sanitize(milestone),
			Status:           statusFromCheckbox(m[1]),
			Plans:            make([]Plan, 0),
			SuccessCriteria:  []string{},
			RequirementsList: []string{},
		}
		if mm := countdownRe.FindStringSubmatch(rest); mm != nil {
			p.DeclaredComplete = atoi(mm[1])
			p.DeclaredPlans = atoi(mm[2])
			rest = countdownRe.ReplaceAllString(rest, "")
		}
		name, _ := splitNameDescription(rest)
		p.Name = log.Sanitize(cleanPhaseName(name))
		out = append(out, p)
	}
	return out
}

// scanPhaseHeadings reads the phase detail headings and their sections. Lines
// are the emphasis-stripped lines headings are matched on; raw is the same
// document, read for the section bodies.
func scanPhaseHeadings(raw, lines []string, milestone string) []Phase {
	out := make([]Phase, 0)
	for i := 0; i < len(lines); i++ {
		m := phaseHeadingRe.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		p := Phase{
			ID:               canonicalPhaseKey(m[1]),
			Num:              log.Sanitize(m[1]),
			Name:             log.Sanitize(cleanPhaseName(m[3])),
			Milestone:        log.Sanitize(milestone),
			Plans:            make([]Plan, 0),
			SuccessCriteria:  []string{},
			RequirementsList: []string{},
		}
		end := detailSectionEnd(lines, i)
		readPhaseDetail(raw[i+1:end], &p)
		out = append(out, p)
		i = end - 1
	}
	return out
}

// readPhaseDetail fills a phase's detail-section display data.
func readPhaseDetail(lines []string, p *Phase) {
	inCriteria := false
	for _, line := range lines {
		switch {
		case goalLineRe.MatchString(line):
			m := goalLineRe.FindStringSubmatch(line)
			p.Goal = log.Sanitize(strings.TrimSpace(m[1]))
			inCriteria = false
		case modeLineRe.MatchString(line):
			m := modeLineRe.FindStringSubmatch(line)
			p.Mode = log.Sanitize(strings.TrimSpace(m[1]))
			inCriteria = false
		case requirementsLineRe.MatchString(line):
			m := requirementsLineRe.FindStringSubmatch(line)
			p.RequirementsList = splitList(m[1])
			inCriteria = false
		case criteriaLineRe.MatchString(line):
			inCriteria = true
		default:
			if !inCriteria {
				continue
			}
			m := numberedItemRe.FindStringSubmatch(line)
			if m == nil {
				// The list ends at the first line that is not an item.
				if strings.TrimSpace(line) == "" {
					continue
				}
				inCriteria = false
				continue
			}
			p.SuccessCriteria = append(p.SuccessCriteria, log.Sanitize(strings.TrimSpace(m[1])))
		}
	}
}

// detailSectionEnd finds where the section opened at line start ends: at the
// next phase heading at any level, or at the next heading at the same or a
// shallower level — the boundary gsd-core's own detail scan uses.
func detailSectionEnd(lines []string, start int) int {
	level, _ := headingLevel(lines[start])
	for j := start + 1; j < len(lines); j++ {
		if phaseHeadingRe.MatchString(lines[j]) {
			return j
		}
		if lv, ok := headingLevel(lines[j]); ok && lv <= level {
			return j
		}
	}
	return len(lines)
}

// progressRow is one row of the `## Progress` table.
type progressRow struct {
	token    string
	complete int
	plans    int
}

// scanProgressTable reads the `## Progress` table, keyed by header name and
// never by column count: the four-column table this repository uses and the
// five-column table the predecessor uses must both resolve, and a row whose
// cell count differs from its header's yields no phase and no problem.
func scanProgressTable(lines []string) []progressRow {
	out := make([]progressRow, 0)
	start, end, ok := sectionBounds(lines, "progress")
	if !ok {
		return out
	}
	var header []string
	for _, line := range lines[start:end] {
		if !strings.HasPrefix(strings.TrimSpace(line), "|") {
			if header != nil {
				// The table ended at the first non-table line after the header.
				break
			}
			continue
		}
		cells := splitTableRow(line)
		if header == nil {
			header = cells
			continue
		}
		if len(cells) != len(header) {
			continue
		}
		token := leadingCellToken(cells, header, "phase")
		if token == "" {
			continue
		}
		complete, plans, ok := ratioFromCells(cells, header)
		if !ok {
			continue
		}
		out = append(out, progressRow{token: token, complete: complete, plans: plans})
	}
	return out
}

// applyProgress merges the table's declared completion counts into the
// inventory. A parsed count never creates a phase: a row naming a phase no
// source inventories is ignored.
func applyProgress(phases []Phase, rows []progressRow) []Phase {
	for i := range phases {
		for _, row := range rows {
			if canonicalPhaseKey(row.token) != phases[i].ID {
				continue
			}
			phases[i].DeclaredComplete = row.complete
			phases[i].DeclaredPlans = row.plans
		}
	}
	return phases
}

// sectionBounds finds a section by heading text and returns the half-open line
// range of its body: the lines after the heading, up to the next heading of the
// same or a shallower level. ok is false when no such heading exists.
func sectionBounds(lines []string, want string) (start, end int, ok bool) {
	for i, line := range lines {
		text, isHeading := headingText(line)
		if !isHeading {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(text), want) {
			continue
		}
		lv, _ := headingLevel(line)
		start, end = sectionEndAt(lines, i, lv)
		return start, end, true
	}
	return -1, -1, false
}

// sectionEndAt is sectionBounds' forward half: the body starts after the
// heading line and ends at the next heading of the same or a shallower level.
func sectionEndAt(lines []string, headingAt, level int) (start, end int) {
	start = headingAt + 1
	for i := start; i < len(lines); i++ {
		if lv, ok := headingLevel(lines[i]); ok && lv <= level {
			return start, i
		}
	}
	return start, len(lines)
}

// maskBacklogSections returns copies of raw and lines, index-aligned, with the
// body of every `## Backlog` section blanked. A backlog heading is gsd-core's
// parking lot for unsequenced 999.x ideas (`add-backlog`), not a phase
// sequence: its body — from the line after the heading through the next heading
// at the same or a shallower level — is never scanned for phase headings or
// phase bullets. The heading line itself stays intact so it remains a section
// boundary for any phase detail section that precedes it. Every backlog heading
// in the document is masked, and nested headings inside the range are blanked
// with it.
func maskBacklogSections(raw, lines []string) ([]string, []string) {
	maskedRaw := make([]string, len(raw))
	copy(maskedRaw, raw)
	maskedLines := make([]string, len(lines))
	copy(maskedLines, lines)
	for i := 0; i < len(lines); i++ {
		text, ok := headingText(lines[i])
		if !ok || !strings.EqualFold(strings.TrimSpace(text), "backlog") {
			continue
		}
		lv, _ := headingLevel(lines[i])
		_, end := sectionEndAt(lines, i, lv)
		for j := i + 1; j < end; j++ {
			maskedRaw[j] = ""
			maskedLines[j] = ""
		}
		i = end - 1
	}
	return maskedRaw, maskedLines
}

// headingText returns a heading's text with its leading hashes removed.
func headingText(line string) (string, bool) {
	if _, ok := headingLevel(line); !ok {
		return "", false
	}
	trimmed := strings.TrimLeft(line, " \t")
	return strings.TrimLeft(trimmed, "#"), true
}

// headingLevel returns an ATX heading's level (1-6), or ok=false when the line
// is not a heading.
func headingLevel(line string) (int, bool) {
	trimmed := strings.TrimLeft(line, " \t")
	if len(line)-len(trimmed) > 3 {
		return 0, false
	}
	m := headingRe.FindStringSubmatch(line)
	if m == nil {
		return 0, false
	}
	return len(m[1]), true
}

// splitTableRow splits a markdown table row into its trimmed cells, dropping
// the empty cells the leading and trailing pipes produce.
func splitTableRow(line string) []string {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	parts := strings.Split(s, "|")
	cells := make([]string, 0, len(parts))
	for _, p := range parts {
		cells = append(cells, strings.TrimSpace(p))
	}
	return cells
}

// leadingCellToken extracts the phase token from the cell named by headerName.
func leadingCellToken(cells, header []string, headerName string) string {
	for i, h := range header {
		if i >= len(cells) {
			break
		}
		if strings.Contains(strings.ToLower(h), headerName) {
			return cellTokenRe.FindString(strings.TrimSpace(cells[i]))
		}
	}
	return ""
}

// ratioFromCells reads the "N/M" completion ratio from the cell whose header
// names the plan counts. A non-numeric denominator ("0/TBD") is unknown, not an
// error: the numerator is still a fact.
func ratioFromCells(cells, header []string) (complete, plans int, ok bool) {
	for i, h := range header {
		if i >= len(cells) {
			break
		}
		lower := strings.ToLower(h)
		if !strings.Contains(lower, "plan") && !strings.Contains(lower, "complete") {
			continue
		}
		cell := strings.TrimSpace(cells[i])
		if m := ratioRe.FindStringSubmatch(cell); m != nil {
			return atoi(m[1]), atoi(m[2]), true
		}
		if m := ratioNumeratorRe.FindStringSubmatch(cell); m != nil {
			return atoi(m[1]), 0, true
		}
	}
	return 0, 0, false
}

// splitNameDescription splits a bullet's remainder into its name and its
// description at the earliest of the three date separators gsd-core tolerates.
func splitNameDescription(rest string) (name, description string) {
	best := -1
	bestSep := ""
	for _, sep := range []string{" -- ", " — ", " - "} {
		if i := strings.Index(rest, sep); i >= 0 && (best < 0 || i < best) {
			best, bestSep = i, sep
		}
	}
	if best < 0 {
		return strings.TrimSpace(rest), ""
	}
	return strings.TrimSpace(rest[:best]), strings.TrimSpace(rest[best+len(bestSep):])
}

// cleanPhaseName strips the `(INSERTED)` insertion marker from a name.
func cleanPhaseName(name string) string {
	return strings.TrimSpace(insertedRe.ReplaceAllString(name, ""))
}

// statusFromCheckbox maps a checkbox to the ROADMAP-declared status.
func statusFromCheckbox(mark string) string {
	if mark == "x" || mark == "X" {
		return "complete"
	}
	return "planned"
}

// splitList splits a comma-separated frontmatter-style list.
func splitList(s string) []string {
	out := make([]string, 0)
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, log.Sanitize(part))
		}
	}
	return out
}

// mergeInventory merges phase sources into one inventory keyed by the canonical
// token.
//
// Identity and count fields (Num, Slug, Dir, Milestone, PlanCount,
// SummaryCount, Declared*) are filled only while still empty, so an
// artifact-derived identity is never overwritten by a claim. Display fields
// (Name, Goal, Mode, Requirements, Success Criteria) are taken from the LAST
// source that carries them. Within one document a detail heading outranks its
// one-line bullet; across documents the caller orders the sources by
// precedence, and the root ROADMAP is merged last so its declaration outranks
// an archived per-milestone file, which fills only the phases and fields the
// root does not declare.
func mergeInventory(sources ...[]Phase) []Phase {
	order := make([]string, 0)
	byKey := make(map[string]*Phase)
	for _, src := range sources {
		for _, p := range src {
			key := p.ID
			if key == "" {
				key = canonicalPhaseKey(p.Num)
				p.ID = key
			}
			dst, exists := byKey[key]
			if !exists {
				cp := p
				if cp.Plans == nil {
					cp.Plans = make([]Plan, 0)
				}
				if cp.SuccessCriteria == nil {
					cp.SuccessCriteria = []string{}
				}
				if cp.RequirementsList == nil {
					cp.RequirementsList = []string{}
				}
				byKey[key] = &cp
				order = append(order, key)
				continue
			}
			fillIdentity(dst, p)
			fillDisplay(dst, p)
		}
	}
	out := make([]Phase, 0, len(order))
	for _, key := range order {
		out = append(out, *byKey[key])
	}
	// The sort is deliberately NOT here: ordering the assembled inventory is
	// sortPhases's single job (gsd.go), called once over the merged result. A
	// sort per source would let one source's order leak into the published one.
	return out
}

// fillIdentity copies identity fields that the destination does not yet have.
func fillIdentity(dst *Phase, src Phase) {
	if dst.Num == "" {
		dst.Num = src.Num
	}
	if dst.Slug == "" {
		dst.Slug = src.Slug
	}
	if dst.Name == "" {
		dst.Name = src.Name
	}
	if dst.Dir == "" {
		dst.Dir = src.Dir
	}
	if dst.Milestone == "" {
		dst.Milestone = src.Milestone
	}
	if dst.Status == "" {
		dst.Status = src.Status
	}
	if dst.PlanCount == 0 {
		dst.PlanCount = src.PlanCount
	}
	if dst.SummaryCount == 0 {
		dst.SummaryCount = src.SummaryCount
	}
	if len(dst.Plans) == 0 && len(src.Plans) > 0 {
		dst.Plans = src.Plans
	}
	if dst.DeclaredComplete == 0 {
		dst.DeclaredComplete = src.DeclaredComplete
	}
	if dst.DeclaredPlans == 0 {
		dst.DeclaredPlans = src.DeclaredPlans
	}
}

// fillDisplay copies display fields from the later source over the destination.
func fillDisplay(dst *Phase, src Phase) {
	if src.Name != "" {
		dst.Name = src.Name
	}
	if src.Status != "" {
		dst.Status = src.Status
	}
	if src.Goal != "" {
		dst.Goal = src.Goal
	}
	if src.Mode != "" {
		dst.Mode = src.Mode
	}
	if len(src.SuccessCriteria) > 0 {
		dst.SuccessCriteria = src.SuccessCriteria
	}
	if len(src.RequirementsList) > 0 {
		dst.RequirementsList = src.RequirementsList
	}
}

// stripEmphasisLines returns a copy of lines with markdown emphasis markers
// removed, so a bolded phase reference matches the same pattern as a plain one.
func stripEmphasisLines(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = stripEmphasis(line)
	}
	return out
}

// splitLines splits content into CRLF-tolerant lines.
func splitLines(content []byte) []string {
	raw := strings.Split(string(content), "\n")
	for i, line := range raw {
		raw[i] = strings.TrimSuffix(line, "\r")
	}
	return raw
}

// stripEmphasis removes markdown emphasis markers from a line.
//
// Asterisks are never content in these lines and are removed outright. A single
// underscore is NOT removed: it is an identifier character (`must_haves`,
// `live_refresh`), and eating it would corrupt a captured name; only a doubled
// `__`, which is bold and therefore never data, is removed.
func stripEmphasis(line string) string {
	if !strings.ContainsAny(line, "*_") {
		return line
	}
	line = strings.ReplaceAll(line, "**", "")
	line = strings.ReplaceAll(line, "__", "")
	return strings.ReplaceAll(line, "*", "")
}

// atoi parses a decimal integer, yielding 0 for anything unparseable.
func atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}
