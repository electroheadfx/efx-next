package gsd

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// fixtureRoot copies a testdata fixture into a temporary project root's
// `.planning/` directory and returns the root.
//
// The fixtures are stored as the `.planning` tree itself (D-12: artifact files
// only, no archive), so a test never carries a second `.planning` level and
// nothing ever writes into `testdata/`.
func fixtureRoot(t *testing.T, name string) string {
	t.Helper()
	root := t.TempDir()
	if err := copyTree(filepath.Join("testdata", name), filepath.Join(root, ".planning")); err != nil {
		t.Fatalf("copy fixture %q: %v", name, err)
	}
	return root
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

// TestParseCurrentFixture is the tracer's end-to-end assertion: a real-shaped
// `.planning` tree parses into a model with phases, the flat layout label and a
// present (never nil) problem list.
func TestParseCurrentFixture(t *testing.T) {
	root := fixtureRoot(t, "current")

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !m.Project.HasPlanning {
		t.Error("HasPlanning = false, want true")
	}
	if len(m.Phases) < 1 {
		t.Fatalf("len(Phases) = %d, want at least 1", len(m.Phases))
	}
	if m.Project.Layout != LayoutFlat {
		t.Errorf("Project.Layout = %q, want %q", m.Project.Layout, LayoutFlat)
	}
	if m.Roadmap.Layout != LayoutFlat {
		t.Errorf("Roadmap.Layout = %q, want %q", m.Roadmap.Layout, LayoutFlat)
	}
	if m.Problems == nil {
		t.Error("Problems is nil, want an empty slice")
	}
	if m.Totals.Phases != len(m.Phases) {
		t.Errorf("Totals.Phases = %d, want %d", m.Totals.Phases, len(m.Phases))
	}

	// The directory-sourced phase carries its identity, and the ROADMAP-sourced
	// claim is kept beside the artifact-derived counts rather than replacing
	// them.
	first := m.Phases[0]
	if first.ID != "1" || first.Num != "01" || first.Slug != "headless-foundation" {
		t.Errorf("phase 1 identity = (%q, %q, %q), want (1, 01, headless-foundation)",
			first.ID, first.Num, first.Slug)
	}
	if first.Dir != "01-headless-foundation" {
		t.Errorf("phase 1 Dir = %q, want %q", first.Dir, "01-headless-foundation")
	}
	if first.PlanCount != 1 || first.SummaryCount != 1 {
		t.Errorf("phase 1 counts = %d plans / %d summaries, want 1/1", first.PlanCount, first.SummaryCount)
	}
	if first.DeclaredComplete != 1 || first.DeclaredPlans != 1 {
		t.Errorf("phase 1 declared = %d/%d, want 1/1", first.DeclaredComplete, first.DeclaredPlans)
	}
	if first.Name != "Headless Foundation" {
		t.Errorf("phase 1 Name = %q, want %q", first.Name, "Headless Foundation")
	}
	// The detail section's display data: the labels carry their own emphasis,
	// so they are read from the raw lines rather than the matched ones.
	if first.Goal == "" {
		t.Error("phase 1 Goal is empty, want the `**Goal**:` line's text")
	}
	if first.Mode != "mvp" {
		t.Errorf("phase 1 Mode = %q, want %q", first.Mode, "mvp")
	}
	if len(first.SuccessCriteria) != 2 {
		t.Errorf("phase 1 SuccessCriteria = %v, want the two numbered items", first.SuccessCriteria)
	}

	// The second directory proves real-tree pairing: the committed phase-2 pair
	// is recognised and counted, and the plan carries its summary.
	if len(m.Phases) != 2 {
		t.Fatalf("len(Phases) = %d, want 2", len(m.Phases))
	}
	second := m.Phases[1]
	if second.ID != "2" || second.Num != "02" || second.Slug != "live-log-view" {
		t.Errorf("phase 2 identity = (%q, %q, %q), want (2, 02, live-log-view)",
			second.ID, second.Num, second.Slug)
	}
	if second.PlanCount != 1 || second.SummaryCount != 1 || !second.Complete {
		t.Errorf("phase 2 = %d plans / %d summaries / Complete %v, want 1 / 1 / true",
			second.PlanCount, second.SummaryCount, second.Complete)
	}
	if len(second.Plans) != 1 || second.Plans[0].Summary == nil {
		t.Errorf("phase 2 plans = %+v, want the one plan paired with its summary", second.Plans)
	}
}

// TestNestedPlansFixtureOrder is the published-order assertion: the fixture's
// six phases come back as 01, 02, 02.1, 02.2, 02A, 03 — each decimal between
// its integer neighbours, the letter suffix between the last decimal and the
// next integer — and they are read from ROADMAP bullets alone.
func TestNestedPlansFixtureOrder(t *testing.T) {
	root := fixtureRoot(t, "nested-plans")

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Problems) != 0 {
		t.Errorf("Problems = %v, want none on a healthy fixture", m.Problems)
	}

	// The fixture's ROADMAP carries no detail headings at all, so both
	// sequences are minted by the bullets and nothing else. ID is the canonical
	// token — the integer part and every decimal segment stripped of leading
	// zeros (03-01's LOCK) — and Num is the source spelling.
	wantIDs := []string{"1", "2", "2.1", "2.2", "2A", "3"}
	wantNums := []string{"01", "02", "02.1", "02.2", "02A", "03"}
	gotIDs := phaseIDs(m.Phases)
	if !equalStrings(gotIDs, wantIDs) {
		t.Fatalf("phase order = %v, want %v", gotIDs, wantIDs)
	}
	for i, want := range wantNums {
		if m.Phases[i].Num != want {
			t.Errorf("phases[%d].Num = %q, want %q", i, m.Phases[i].Num, want)
		}
	}

	// Adjacency, not just membership: each named neighbour is the immediate one.
	index := make(map[string]int, len(m.Phases))
	for i, p := range m.Phases {
		index[p.ID] = i
	}
	for _, probe := range []struct {
		id, before, after string
	}{
		{"2.1", "2", "2.2"},
		{"2A", "2.2", "3"},
	} {
		i, ok := index[probe.id]
		if !ok {
			t.Fatalf("phase %q missing from %v", probe.id, gotIDs)
		}
		prev, next := "", ""
		if i > 0 {
			prev = gotIDs[i-1]
		}
		if i < len(gotIDs)-1 {
			next = gotIDs[i+1]
		}
		if prev != probe.before || next != probe.after {
			t.Errorf("phase %s neighbours = %q/%q, want %q/%q", probe.id, prev, next, probe.before, probe.after)
		}
	}
}

// TestNestedConventionPairing pins the cross-directory pairing: a root-level
// plan pairs with a nested summary of the same canonical stem, and a nested
// plan pairs with a root-level summary, so the directory a file sits in is
// never what decides the pair.
func TestNestedConventionPairing(t *testing.T) {
	root := fixtureRoot(t, "nested-plans")

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var phase *Phase
	for i := range m.Phases {
		if m.Phases[i].ID == "1" {
			phase = &m.Phases[i]
			break
		}
	}
	if phase == nil {
		t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
	}
	if phase.PlanCount != 2 || phase.SummaryCount != 2 || !phase.Complete {
		t.Fatalf("phase 01 = %d plans / %d summaries / Complete %v, want 2 / 2 / true",
			phase.PlanCount, phase.SummaryCount, phase.Complete)
	}
	if len(phase.Unsummarized) != 0 || len(phase.OrphanSummaries) != 0 {
		t.Errorf("phase 01 unpaired = %v / %v, want none", phase.Unsummarized, phase.OrphanSummaries)
	}

	byID := make(map[string]Plan, len(phase.Plans))
	for _, p := range phase.Plans {
		byID[p.ID] = p
	}
	for _, want := range []struct{ planID, planFile, summaryFile string }{
		{"01-01", "01-01-PLAN.md", "plans/01-01-SUMMARY.md"},
		{"01-02", "plans/01-02-PLAN.md", "01-02-SUMMARY.md"},
	} {
		p, ok := byID[want.planID]
		if !ok {
			t.Fatalf("plan %q missing from %+v", want.planID, phase.Plans)
		}
		if p.File != want.planFile {
			t.Errorf("plan %s File = %q, want %q", want.planID, p.File, want.planFile)
		}
		if p.Summary == nil {
			t.Errorf("plan %s has no summary, want the cross-convention pair", want.planID)
			continue
		}
		if p.Summary.File != want.summaryFile {
			t.Errorf("plan %s summary File = %q, want %q", want.planID, p.Summary.File, want.summaryFile)
		}
		if p.Summary.Status != "complete" {
			t.Errorf("plan %s summary Status = %q, want complete", want.planID, p.Summary.Status)
		}
	}
}

// TestParseMilestoneGroupedFixture is the layout-B end to end: the root file's
// `## Milestones` section, its bullets and the per-milestone detail file all
// resolve into one model.
func TestParseMilestoneGroupedFixture(t *testing.T) {
	root := fixtureRoot(t, "milestone-grouped")

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if m.Project.Layout != LayoutMilestoneGrouped {
		t.Errorf("Project.Layout = %q, want %q", m.Project.Layout, LayoutMilestoneGrouped)
	}
	if m.Roadmap.Layout != LayoutMilestoneGrouped {
		t.Errorf("Roadmap.Layout = %q, want %q", m.Roadmap.Layout, LayoutMilestoneGrouped)
	}
	if len(m.Phases) != 3 {
		t.Fatalf("len(Phases) = %d, want 3: %v", len(m.Phases), phaseIDs(m.Phases))
	}
	if m.Totals.Phases != 3 || m.Totals.Plans != 1 || m.Totals.Summaries != 0 {
		t.Errorf("Totals = %+v, want 3 phases / 1 plan / 0 summaries", m.Totals)
	}
	if len(m.Problems) != 0 {
		t.Errorf("Problems = %v, want none on a healthy fixture", m.Problems)
	}
	if len(m.Roadmap.Milestones) != 1 || m.Roadmap.Milestones[0].Label != "v0.1.0" {
		t.Errorf("Roadmap.Milestones = %+v, want the one v0.1.0 ROADMAP file", m.Roadmap.Milestones)
	}
}

// TestParseEmptyPlanning is the D-05 empty-project case: no `.planning/` at all
// is a zero model and a nil error, never a failure.
func TestParseEmptyPlanning(t *testing.T) {
	root := t.TempDir()

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if m.Project.HasPlanning {
		t.Error("HasPlanning = true, want false")
	}
	if len(m.Phases) != 0 {
		t.Errorf("len(Phases) = %d, want 0", len(m.Phases))
	}
	if len(m.Problems) != 0 {
		t.Errorf("Problems = %v, want empty", m.Problems)
	}
	if m.Phases == nil || m.Problems == nil {
		t.Error("Phases and Problems must be non-nil so they marshal as []")
	}
}

// TestTornTreeIsPublishedWithAProblem is the recap's divergence from the log's
// contract: a tree that never settles is published with a `torn` problem at
// high severity and a nil error, never a typed failure.
func TestTornTreeIsPublishedWithAProblem(t *testing.T) {
	root := fixtureRoot(t, "current")

	original := fingerprintFn
	t.Cleanup(func() { fingerprintFn = original })
	calls := 0
	fingerprintFn = func(string) (string, error) {
		calls++
		return fmt.Sprintf("never-settles-%d", calls), nil
	}

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !m.Project.Torn {
		t.Error("Project.Torn = false, want true")
	}
	if len(m.Phases) == 0 {
		t.Error("the torn model must still carry the parsed phases")
	}

	found := false
	for _, p := range m.Problems {
		if p.Kind != KindTorn {
			continue
		}
		found = true
		if p.Severity != SeverityHigh {
			t.Errorf("torn severity = %q, want %q", p.Severity, SeverityHigh)
		}
		if p.File != relPlanning {
			t.Errorf("torn File = %q, want %q", p.File, relPlanning)
		}
		if p.Message == "" {
			t.Error("torn Message is empty")
		}
	}
	if !found {
		t.Errorf("no %q problem in %v", KindTorn, m.Problems)
	}
	if m.Totals.Problems != len(m.Problems) {
		t.Errorf("Totals.Problems = %d, want %d", m.Totals.Problems, len(m.Problems))
	}
}
