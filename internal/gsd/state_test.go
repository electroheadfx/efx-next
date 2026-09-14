package gsd

import "testing"

// TestStateExtractFromCurrentFixture pins the D-03 extract against the
// fixture: the frontmatter scalars come back as written (`03`, not `3`) and the
// four body blocks land in their fields.
func TestStateExtractFromCurrentFixture(t *testing.T) {
	root := fixtureRoot(t, "current")

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if m.Project.Milestone != "v2.0.5" {
		t.Errorf("Project.Milestone = %q, want %q", m.Project.Milestone, "v2.0.5")
	}

	s := m.State
	if s.Status != "executing" {
		t.Errorf("Status = %q, want %q", s.Status, "executing")
	}
	if s.CurrentPhase != "03" {
		t.Errorf("CurrentPhase = %q, want the frontmatter spelling %q", s.CurrentPhase, "03")
	}
	if s.StoppedAt != "Phase 3 context gathered" {
		t.Errorf("StoppedAt = %q, want %q", s.StoppedAt, "Phase 3 context gathered")
	}
	if s.LastUpdated != "2026-09-14T09:58:21.615Z" {
		t.Errorf("LastUpdated = %q, want %q", s.LastUpdated, "2026-09-14T09:58:21.615Z")
	}
	if s.Progress != (RawProgress{
		TotalPhases:     "5",
		CompletedPhases: "2",
		TotalPlans:      "16",
		CompletedPlans:  "11",
	}) {
		t.Errorf("Progress = %+v, want the five/two/sixteen/eleven counters", s.Progress)
	}

	want := Position{
		Phase:        "03 (GSD Parser (Headless)) — EXECUTING",
		Plan:         "1 of 5",
		Status:       "Executing Phase 03",
		LastActivity: "2026-09-14 — Phase 03 execution started",
	}
	if s.Position != want {
		t.Errorf("Position = %+v, want %+v", s.Position, want)
	}

	if len(s.Blockers) != 2 {
		t.Fatalf("len(Blockers) = %d, want 2 (%v)", len(s.Blockers), s.Blockers)
	}
	if s.Blockers[0] != "Phase 5: on-demand build/test command config location unresolved — `.planning/config.json` is off-limits (read-only invariant); use a separate read-only project file." {
		t.Errorf("Blockers[0] = %q", s.Blockers[0])
	}
	if len(s.PendingTodos) != 0 {
		t.Errorf("PendingTodos = %v, want empty (`None yet.` is not a bullet)", s.PendingTodos)
	}
	if s.PendingTodos == nil {
		t.Error("PendingTodos is nil, want an empty slice so it marshals as []")
	}
	if s.ResumeFile != ".planning/phases/03-gsd-parser-headless/03-CONTEXT.md" {
		t.Errorf("ResumeFile = %q, want the Session Continuity pointer", s.ResumeFile)
	}
}

// TestStateAbsentIsNotADamage is the D-05 sibling the STATE extract inherits: a
// project with a `.planning/` but no STATE.md yields the zero extract, an empty
// (non-nil) list for both blocks, and no problem entry.
func TestStateAbsentIsNotADamage(t *testing.T) {
	root := fixtureRoot(t, "empty")

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	s := m.State
	if s.Status != "" || s.CurrentPhase != "" || s.StoppedAt != "" || s.LastUpdated != "" ||
		s.Position != (Position{}) || s.ResumeFile != "" || s.Progress != (RawProgress{}) {
		t.Errorf("State = %+v, want the zero extract", s)
	}
	if len(s.Blockers) != 0 || len(s.PendingTodos) != 0 {
		t.Errorf("State lists = %v / %v, want both empty", s.Blockers, s.PendingTodos)
	}
	if s.Blockers == nil || s.PendingTodos == nil {
		t.Error("both lists must be non-nil so they marshal as []")
	}
	if len(m.Problems) != 0 {
		t.Errorf("Problems = %v, want none: a missing STATE.md is a state, not damage", m.Problems)
	}
}
