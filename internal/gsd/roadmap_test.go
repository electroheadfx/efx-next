package gsd

import (
	"os"
	"path/filepath"
	"testing"
)

// writePlanning writes a synthesized test project: root holds a `.planning/`
// directory containing roadmap as ROADMAP.md plus any extra artifact files,
// given as slash-separated paths relative to `.planning/`.
func writePlanning(t *testing.T, roadmap string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, ".planning")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ROADMAP.md"), []byte(roadmap), 0o644); err != nil {
		t.Fatalf("write ROADMAP: %v", err)
	}
	for rel, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	return root
}

// phaseByID finds a phase by its canonical id.
func phaseByID(phases []Phase, id string) (Phase, bool) {
	for _, p := range phases {
		if p.ID == id {
			return p, true
		}
	}
	return Phase{}, false
}

// TestRoadmapLayoutDetection pins the layout label for both shapes and for a
// ROADMAP with no phase content at all: detection reads the heading structure,
// never a count of matches.
func TestRoadmapLayoutDetection(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		want    string
	}{
		{"a flat ROADMAP with `## Phases` bullets", "current", LayoutFlat},
		{"a milestone-grouped ROADMAP with a `## Milestones` section", "milestone-grouped", LayoutMilestoneGrouped},
		{"a ROADMAP with no phase content", "empty", LayoutFlat},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := Parse(fixtureRoot(t, tt.fixture))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if m.Project.Layout != tt.want {
				t.Errorf("Project.Layout = %q, want %q", m.Project.Layout, tt.want)
			}
			if m.Roadmap.Layout != tt.want {
				t.Errorf("Roadmap.Layout = %q, want %q", m.Roadmap.Layout, tt.want)
			}
		})
	}
}

// TestPhaseInventoryFromBothSources is the layout-B merge pin: the root file's
// bullets, the per-milestone detail headings and the phase directory all feed
// one inventory, so the union is inventoried once each and a phase named twice
// keeps the root bullet's name while the per-milestone detail heading fills
// Goal, Mode, Requirements and Success Criteria and supplies the milestone
// label.
func TestPhaseInventoryFromBothSources(t *testing.T) {
	m, err := Parse(fixtureRoot(t, "milestone-grouped"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Phases) != 3 {
		t.Fatalf("len(Phases) = %d, want 3 (1, 2, 6.1): %v", len(m.Phases), phaseIDs(m.Phases))
	}
	if len(m.Problems) != 0 {
		t.Errorf("Problems = %v, want none: every absence in this fixture is a state", m.Problems)
	}

	// Named by a root bullet and by a per-milestone detail heading: inventoried
	// once, keeping the root bullet's name while the detail heading fills its
	// Goal, Mode, Requirements and Success Criteria and supplies the filename
	// stem's milestone label.
	one, ok := phaseByID(m.Phases, "1")
	if !ok {
		t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
	}
	if one.Name != "Scaffold + Entitlements" {
		t.Errorf("phase 1 Name = %q, want the detail heading's name", one.Name)
	}
	if one.Milestone != "v0.1.0" {
		t.Errorf("phase 1 Milestone = %q, want %q", one.Milestone, "v0.1.0")
	}
	if one.Dir != "01-scaffold" || one.PlanCount != 1 {
		t.Errorf("phase 1 = dir %q / %d plans, want 01-scaffold / 1", one.Dir, one.PlanCount)
	}
	if one.Goal == "" || one.Mode != "mvp" {
		t.Errorf("phase 1 detail = goal %q / mode %q, want the detail section's", one.Goal, one.Mode)
	}
	if len(one.RequirementsList) != 2 || one.RequirementsList[0] != "LAYOUT-01" {
		t.Errorf("phase 1 requirements = %v, want [LAYOUT-01 LAYOUT-02]", one.RequirementsList)
	}
	if len(one.SuccessCriteria) != 2 {
		t.Errorf("phase 1 success criteria = %v, want 2 items", one.SuccessCriteria)
	}

	// Named only by a root bullet: still inventoried, with no directory.
	two, ok := phaseByID(m.Phases, "2")
	if !ok {
		t.Fatalf("phase 2 missing from %v", phaseIDs(m.Phases))
	}
	if two.Name != "Terminal Integration" {
		t.Errorf("phase 2 Name = %q, want the bullet's name", two.Name)
	}
	if two.Dir != "" || two.PlanCount != 0 {
		t.Errorf("phase 2 = dir %q / %d plans, want an undeclared directory", two.Dir, two.PlanCount)
	}

	// Named only by a per-milestone detail heading, decimal and INSERTED.
	six, ok := phaseByID(m.Phases, "6.1")
	if !ok {
		t.Fatalf("phase 6.1 missing from %v", phaseIDs(m.Phases))
	}
	if six.Name != "Migrate Arrow.js to Preact + Vite + TypeScript + Tailwind 4" {
		t.Errorf("phase 6.1 Name = %q, want the heading's name with the marker stripped", six.Name)
	}
	if six.Milestone != "v0.1.0" {
		t.Errorf("phase 6.1 Milestone = %q, want %q", six.Milestone, "v0.1.0")
	}
}

// TestBulletVariants feeds all three checkbox-bullet spellings directly at the
// scanner: the bolded form this repository uses, the dated ` -- ` form and the
// em-dash form with the insertion marker.
func TestBulletVariants(t *testing.T) {
	tests := []struct {
		name     string
		bullet   string
		wantID   string
		wantName string
	}{
		{
			name:     "bolded name with a short-dash separator",
			bullet:   "- [x] **Phase 3: GSD Parser (Headless)** - Deterministic phase parsing over the planning tree",
			wantID:   "3",
			wantName: "GSD Parser (Headless)",
		},
		{
			name:     "dated double-dash form",
			bullet:   "- [x] Phase 1: Scaffold -- completed 2026-04-06",
			wantID:   "1",
			wantName: "Scaffold",
		},
		{
			name:     "em-dash form with the INSERTED marker",
			bullet:   "- [x] Phase 6.1: Migrate Arrow.js to Preact — completed 2026-04-08 (INSERTED)",
			wantID:   "6.1",
			wantName: "Migrate Arrow.js to Preact",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			phases := scanRoadmapDocument([]byte("## Phases\n\n"+tt.bullet+"\n"), "")
			if len(phases) != 1 {
				t.Fatalf("len(phases) = %d, want 1: %v", len(phases), phases)
			}
			if phases[0].ID != tt.wantID {
				t.Errorf("ID = %q, want %q", phases[0].ID, tt.wantID)
			}
			if phases[0].Name != tt.wantName {
				t.Errorf("Name = %q, want %q", phases[0].Name, tt.wantName)
			}
			if phases[0].Status != "complete" {
				t.Errorf("Status = %q, want %q for a checked bullet", phases[0].Status, "complete")
			}
		})
	}
}

// TestCanonicalKeyCollapsesZeroPadding is the merge's identity pin: a ROADMAP
// bullet naming `Phase 3` and a directory named `03-<slug>` are one phase.
func TestCanonicalKeyCollapsesZeroPadding(t *testing.T) {
	root := writePlanning(t, "# Roadmap: x\n\n## Phases\n\n- [ ] Phase 3: GSD Parser\n", map[string]string{
		"phases/03-gsd-parser-headless/03-01-PLAN.md": "---\nphase: \"03-gsd-parser-headless\"\nplan: 01\n---\n",
	})

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Phases) != 1 {
		t.Fatalf("len(Phases) = %d, want 1: %v", len(m.Phases), phaseIDs(m.Phases))
	}
	p := m.Phases[0]
	if p.ID != "3" {
		t.Errorf("ID = %q, want the canonical key %q", p.ID, "3")
	}
	if p.Num != "03" {
		t.Errorf("Num = %q, want the directory's spelling %q", p.Num, "03")
	}
	if p.Dir != "03-gsd-parser-headless" || p.PlanCount != 1 {
		t.Errorf("phase = dir %q / %d plans, want the directory's identity and count", p.Dir, p.PlanCount)
	}
	if p.Name != "GSD Parser" {
		t.Errorf("Name = %q, want the bullet's name", p.Name)
	}
}

// TestSectionOptionality pins every absence shape to its observable result and
// to an empty problem list: absence is state, not damage.
func TestSectionOptionality(t *testing.T) {
	t.Run("a bullet with no detail heading", func(t *testing.T) {
		root := writePlanning(t, "# Roadmap: x\n\n## Phases\n\n- [x] Phase 1: Scaffold -- completed 2026-04-06\n", nil)
		m, err := Parse(root)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if len(m.Phases) != 1 || m.Phases[0].Name != "Scaffold" {
			t.Fatalf("Phases = %v, want the bullet's one phase", m.Phases)
		}
		if len(m.Problems) != 0 {
			t.Errorf("Problems = %v, want none", m.Problems)
		}
	})

	t.Run("a detail heading with no bullet", func(t *testing.T) {
		root := writePlanning(t, "# Roadmap: x\n\n## Phase Details\n\n### Phase 4: Persistence\n\n**Goal**: Restore the workspace.\n", nil)
		m, err := Parse(root)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if len(m.Phases) != 1 || m.Phases[0].Name != "Persistence" {
			t.Fatalf("Phases = %v, want the heading's one phase", m.Phases)
		}
		if len(m.Problems) != 0 {
			t.Errorf("Problems = %v, want none", m.Problems)
		}
	})

	t.Run("neither section", func(t *testing.T) {
		root := writePlanning(t, "# Roadmap: x\n\n## Overview\n\nNothing is planned yet.\n", nil)
		m, err := Parse(root)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if len(m.Phases) != 0 {
			t.Errorf("Phases = %v, want none", m.Phases)
		}
		if len(m.Problems) != 0 {
			t.Errorf("Problems = %v, want none", m.Problems)
		}
	})

	t.Run("a declared phase with no directory", func(t *testing.T) {
		m, err := Parse(fixtureRoot(t, "milestone-grouped"))
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if m.Project.Layout != LayoutMilestoneGrouped {
			t.Errorf("Project.Layout = %q, want %q", m.Project.Layout, LayoutMilestoneGrouped)
		}
		two, ok := phaseByID(m.Phases, "2")
		if !ok {
			t.Fatalf("the em-dash bullet's phase is missing from %v", phaseIDs(m.Phases))
		}
		if two.Dir != "" {
			t.Errorf("phase 2 Dir = %q, want empty for a declared, unstarted phase", two.Dir)
		}
		if len(m.Problems) != 0 {
			t.Errorf("Problems = %v, want none: a declared-but-unstarted phase is not damage", m.Problems)
		}
	})
}

// TestProgressTableIsColumnCountIndependent pins the header-keyed table parse:
// the row's column count is read through the header, never assumed.
func TestProgressTableIsColumnCountIndependent(t *testing.T) {
	four := []string{
		"## Progress",
		"",
		"| Phase | Plans Complete | Status | Completed |",
		"|-------|----------------|--------|-----------|",
		"| 1. Scaffold | 1/1 | Complete | 2026-04-06 |",
	}
	rows := scanProgressTable(four)
	if len(rows) != 1 || rows[0] != (progressRow{token: "1", complete: 1, plans: 1}) {
		t.Errorf("four-column table = %+v, want one row for phase 1 at 1/1", rows)
	}

	five := []string{
		"## Progress",
		"",
		"| Phase | Name | Plans Complete | Status | Completed |",
		"|-------|------|----------------|--------|-----------|",
		"| 3. Terminal Theming | theming | 3/3 | Complete | 2026-04-07 |",
	}
	rows = scanProgressTable(five)
	if len(rows) != 1 || rows[0] != (progressRow{token: "3", complete: 3, plans: 3}) {
		t.Errorf("five-column table = %+v, want one row for phase 3 at 3/3", rows)
	}

	mismatched := []string{
		"## Progress",
		"",
		"| Phase | Name | Plans Complete | Status | Completed |",
		"|-------|------|----------------|--------|-----------|",
		"| 4. Session | 4/1 | Complete | 2026-04-07 |",
	}
	if rows := scanProgressTable(mismatched); len(rows) != 0 {
		t.Errorf("a row whose cell count differs from its header resolved: %+v", rows)
	}

	// The same mismatched row through the whole model: no phase is produced and
	// no problem is recorded.
	root := writePlanning(t, "# Roadmap: x\n\n## Progress\n\n"+
		"| Phase | Name | Plans Complete | Status | Completed |\n"+
		"|-------|------|----------------|--------|-----------|\n"+
		"| 4. Session | 4/1 | Complete | 2026-04-07 |\n", nil)
	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Phases) != 0 {
		t.Errorf("Phases = %v, want none: a table row never creates a phase", m.Phases)
	}
	if len(m.Problems) != 0 {
		t.Errorf("Problems = %v, want none", m.Problems)
	}
}

// TestPhaseHeadingLevels proves the heading scan is level-agnostic: `##`, `###`
// and `####` phase headings all reach the same code path.
func TestPhaseHeadingLevels(t *testing.T) {
	for _, hashes := range []string{"##", "###", "####"} {
		t.Run(hashes, func(t *testing.T) {
			content := "## Phase Details\n\n" + hashes + " Phase 5: Build Command\n"
			phases := scanRoadmapDocument([]byte(content), "")
			if len(phases) != 1 {
				t.Fatalf("len(phases) = %d, want 1: %v", len(phases), phases)
			}
			if phases[0].ID != "5" || phases[0].Name != "Build Command" {
				t.Errorf("phase = %q / %q, want 5 / Build Command", phases[0].ID, phases[0].Name)
			}
		})
	}
}

// TestRootRoadmapOutranksMilestoneRoadmap pins the cross-document precedence:
// a phase the live root ROADMAP declares keeps its display fields from the
// root, while archived per-milestone ROADMAP files only fill phases the root
// does not declare and fields the root leaves empty.
func TestRootRoadmapOutranksMilestoneRoadmap(t *testing.T) {
	root := writePlanning(t,
		"# Roadmap: x\n\n## Phases\n\n"+
			"- [ ] **Phase 65: Reference Source Import & Megascans Decal Conversion** - live root name\n"+
			"- [ ] **Phase 69: Studio API/MCP** - live root phase\n",
		map[string]string{
			"milestones/v2.2.0-ROADMAP.md": "# Roadmap: v2.2.0\n\n## Phases\n\n" +
				"- [x] **Phase 65: Studio API/MCP** - archived name\n" +
				"- [ ] **Phase 64: Medium Engine** - archived-only phase\n\n" +
				"## Phase Details\n\n" +
				"### Phase 65: Studio API/MCP\n\n" +
				"**Goal**: filled by the archive\n" +
				"**Mode:** mvp\n",
		})
	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Problems) != 0 {
		t.Fatalf("Problems = %v, want none", m.Problems)
	}

	// Root-declared phase 65: the root Name and Status win over the archived
	// v2.2.0 declaration, while the archive fills the fields the root leaves
	// empty and supplies the milestone label.
	p65, ok := phaseByID(m.Phases, "65")
	if !ok {
		t.Fatalf("phase 65 missing from %v", phaseIDs(m.Phases))
	}
	if p65.Name != "Reference Source Import & Megascans Decal Conversion" {
		t.Errorf("phase 65 Name = %q, want the root's %q (the archive's %q must not win)",
			p65.Name, "Reference Source Import & Megascans Decal Conversion", "Studio API/MCP")
	}
	if p65.Status != "planned" {
		t.Errorf("phase 65 Status = %q, want the root checkbox's %q (the archive's [x] must not win)",
			p65.Status, "planned")
	}
	if p65.Goal != "filled by the archive" {
		t.Errorf("phase 65 Goal = %q, want the archive's %q", p65.Goal, "filled by the archive")
	}
	if p65.Mode != "mvp" {
		t.Errorf("phase 65 Mode = %q, want the archive's %q", p65.Mode, "mvp")
	}
	if p65.Milestone != "v2.2.0" {
		t.Errorf("phase 65 Milestone = %q, want the archive's label %q", p65.Milestone, "v2.2.0")
	}

	// Archive-only phase: still inventoried with its archive name and label.
	p64, ok := phaseByID(m.Phases, "64")
	if !ok {
		t.Fatalf("phase 64 missing from %v", phaseIDs(m.Phases))
	}
	if p64.Name != "Medium Engine" {
		t.Errorf("phase 64 Name = %q, want %q", p64.Name, "Medium Engine")
	}
	if p64.Milestone != "v2.2.0" {
		t.Errorf("phase 64 Milestone = %q, want %q", p64.Milestone, "v2.2.0")
	}

	// Root-only phase: unchanged by the precedence fix.
	p69, ok := phaseByID(m.Phases, "69")
	if !ok {
		t.Fatalf("phase 69 missing from %v", phaseIDs(m.Phases))
	}
	if p69.Name != "Studio API/MCP" {
		t.Errorf("phase 69 Name = %q, want %q", p69.Name, "Studio API/MCP")
	}
}

// TestBacklogSectionIsNotAPhase pins the backlog-skip contract: a gsd-core
// `## Backlog` section is a parking lot for unsequenced 999.x ideas
// (`add-backlog`), not a phase sequence, so nothing in its body — detail
// heading or checkbox bullet — is inventoried as a phase, whether the backlog
// lives in the root ROADMAP or in an archived milestone file. Real phases
// before and after the backlog still inventory unchanged.
func TestBacklogSectionIsNotAPhase(t *testing.T) {
	root := writePlanning(t,
		"# Roadmap: x\n\n"+
			"## Phases\n\n"+
			"- [ ] **Phase 70: Real Root Phase** -- live root phase\n\n"+
			"## Backlog\n\n"+
			"### Phase 999.1: Add Paint Layer Rotopaint (BACKLOG)\n\n"+
			"**Goal:** parked backlog idea\n\n"+
			"### Phase 999.2: Another Parked Idea (BACKLOG)\n\n"+
			"**Goal:** another parked idea\n\n"+
			"- [ ] Phase 999.3: Bullet Parked Idea\n\n"+
			"## Notes\n\n"+
			"### Phase 71: After The Backlog\n\n"+
			"**Goal**: a real phase declared after the backlog section\n",
		map[string]string{
			"milestones/v0.3.0-ROADMAP.md": "# Roadmap: v0.3.0\n\n" +
				"## Phase Details\n\n" +
				"### Phase 64: Medium Engine\n\n" +
				"**Goal**: archived non-backlog phase\n\n" +
				"## Backlog\n\n" +
				"### Phase 999.1: Add Paint Layer Rotopaint (BACKLOG)\n\n" +
				"**Goal:** parked in the archived milestone\n",
		})
	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Problems) != 0 {
		t.Errorf("Problems = %v, want none", m.Problems)
	}
	if len(m.Phases) != 3 {
		t.Fatalf("len(Phases) = %d, want 3 (64, 70, 71): %v", len(m.Phases), phaseIDs(m.Phases))
	}
	for _, id := range []string{"999.1", "999.2", "999.3"} {
		if p, ok := phaseByID(m.Phases, id); ok {
			t.Errorf("backlog id %q leaked into the inventory as phase %+v", id, p)
		}
	}

	p70, ok := phaseByID(m.Phases, "70")
	if !ok {
		t.Fatalf("phase 70 missing from %v", phaseIDs(m.Phases))
	}
	if p70.Name != "Real Root Phase" {
		t.Errorf("phase 70 Name = %q, want %q", p70.Name, "Real Root Phase")
	}

	p71, ok := phaseByID(m.Phases, "71")
	if !ok {
		t.Fatalf("phase 71 missing from %v", phaseIDs(m.Phases))
	}
	if p71.Name != "After The Backlog" {
		t.Errorf("phase 71 Name = %q, want %q", p71.Name, "After The Backlog")
	}

	p64, ok := phaseByID(m.Phases, "64")
	if !ok {
		t.Fatalf("phase 64 missing from %v", phaseIDs(m.Phases))
	}
	if p64.Name != "Medium Engine" {
		t.Errorf("phase 64 Name = %q, want %q", p64.Name, "Medium Engine")
	}
	if p64.Milestone != "v0.3.0" {
		t.Errorf("phase 64 Milestone = %q, want %q", p64.Milestone, "v0.3.0")
	}
}
