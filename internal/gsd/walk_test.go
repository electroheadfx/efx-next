package gsd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// mustSymlink creates a symlink or skips the test where the platform has none:
// os.Symlink is unavailable on Windows, and a link is the fixture every refusal
// row exists to build.
func mustSymlink(t *testing.T, oldname, newname string) {
	t.Helper()
	if err := os.Symlink(oldname, newname); err != nil {
		t.Skipf("os.Symlink is unavailable on this platform: %v", err)
	}
}

// linkedDir is the name of the symlinked phase directory the refusal rows plant;
// linkedPlan is the name of the symlinked artifact inside the real phase
// directory.
const (
	linkedDir  = "02-linked"
	linkedPlan = "01-02-PLAN.md"
)

// outsideTree builds a legitimate-looking tree outside the parsed root, holding
// payload markers a followed link would pull into the model. The markers sit in
// decoded fields — a must-have truth — rather than in a body, because a plan's
// body is deliberately never decoded: a marker there would prove nothing.
func outsideTree(t *testing.T) string {
	t.Helper()
	out := t.TempDir()
	payload := func(rel, marker string) {
		path := filepath.Join(out, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		doc := planDoc("must_haves:\n  truths:\n    - \"" + marker + "\"\n")
		if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	// The linked directory's own phase inventory, and the file the linked
	// artifact points at.
	payload(linkedDir+"/02-01-PLAN.md", "LINKED-DIRECTORY-BYTES")
	payload("LINKED-TARGET-BYTES.md", "LINKED-ARTIFACT-BYTES")
	return out
}

// rawModel marshals the model and returns the text, so a test can assert a
// payload did not reach it without reaching into every field.
func rawModel(t *testing.T, m Model) string {
	t.Helper()
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	return string(raw)
}

// TestWalkRefusesSymlinkedEntries pins the first refusal: a phase directory that
// is a symlink and an artifact inside a real phase directory that is a symlink
// are both refused rather than followed — each with exactly one `unreadable`
// problem at high severity — while the rest of the tree still parses and the
// linked payloads never reach the model.
func TestWalkRefusesSymlinkedEntries(t *testing.T) {
	outside := outsideTree(t)
	root := writePlanning(t, "# Roadmap\n\n## Phases\n\n- [ ] **Phase 01: Real**\n- [ ] **Phase 02: Linked**\n", map[string]string{
		"phases/01-real/01-01-PLAN.md": planDoc(""),
	})

	mustSymlink(t, filepath.Join(outside, linkedDir), filepath.Join(root, ".planning", "phases", linkedDir))
	mustSymlink(t, filepath.Join(outside, "LINKED-TARGET-BYTES.md"),
		filepath.Join(root, ".planning", "phases", "01-real", linkedPlan))

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	// Exactly the two refusals, one problem each, and neither for an absence.
	if len(m.Problems) != 2 {
		t.Fatalf("Problems = %+v, want exactly the two refusals", m.Problems)
	}
	for _, want := range []wantProblem{
		{KindUnreadable, SeverityHigh, linkedDir},
		{KindUnreadable, SeverityHigh, linkedPlan},
	} {
		if !hasProblem(m.Problems, want) {
			t.Errorf("Problems = %+v, want %s", m.Problems, want)
		}
	}

	// The walk did not abort: the real phase is published in full, and the
	// ROADMAP-declared phase whose directory was refused keeps its declared
	// place with no directory and no plan — absence is state, not damage.
	real, ok := phaseByID(m.Phases, "1")
	if !ok {
		t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
	}
	if real.Dir != "01-real" || real.PlanCount != 1 {
		t.Errorf("phase 1 = Dir %q / %d plans, want 01-real / 1", real.Dir, real.PlanCount)
	}
	linked, ok := phaseByID(m.Phases, "2")
	if !ok {
		t.Fatalf("phase 2 missing from %v", phaseIDs(m.Phases))
	}
	if linked.Dir != "" || linked.PlanCount != 0 {
		t.Errorf("phase 2 = Dir %q / %d plans, want \"\" / 0", linked.Dir, linked.PlanCount)
	}

	// Not one byte of either linked target is in the model.
	for _, marker := range []string{"LINKED-DIRECTORY-BYTES", "LINKED-ARTIFACT-BYTES"} {
		if strings.Contains(rawModel(t, m), marker) {
			t.Errorf("%s reached the model: the linked target was followed", marker)
		}
	}
}

// TestRootContainmentRefusesTraversalPaths pins the second refusal in two
// halves: the predicate itself, over paths a listing could not produce today but
// a later call site could, and a tree whose entry name encodes a parent
// traversal, which must contribute nothing outside the root.
func TestRootContainmentRefusesTraversalPaths(t *testing.T) {
	const dir = "/root/.planning/phases"
	cases := []struct {
		name string
		dir  string
		path string
		want bool
	}{
		{"a child", dir, dir + "/01-alpha", true},
		{"the directory itself", dir, dir, true},
		{"a sibling sharing the prefix", dir, "/root/.planning/phases-evil", false},
		{"a parent traversal component", dir, dir + "/../../etc/passwd", false},
		{"a traversal that resolves back inside", dir, dir + "/../phases/01-alpha", false},
		{"an absolute path outside", dir, "/etc/passwd", false},
		{"the parent itself", dir, "/root/.planning", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := underDir(tc.dir, tc.path); got != tc.want {
				t.Errorf("underDir(%q, %q) = %v, want %v", tc.dir, tc.path, got, tc.want)
			}
		})
	}

	// On disk: an entry whose name encodes a traversal sequence contributes
	// nothing at all, and no published name escapes the tree.
	root := writePlanning(t, "# Roadmap\n\nNo phases declared yet.\n", map[string]string{
		"phases/01-real/01-01-PLAN.md": planDoc(""),
	})
	if err := os.WriteFile(filepath.Join(root, ".planning", "phases", "..escape.md"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Phases) != 1 || m.Phases[0].Dir != "01-real" {
		t.Errorf("Phases = %v, want only the real directory", phaseIDs(m.Phases))
	}
	for _, p := range m.Phases {
		if strings.ContainsAny(p.Dir, `/\`) || p.Dir == ".." {
			t.Errorf("phase Dir = %q, want a plain directory name inside .planning/phases", p.Dir)
		}
	}
	for _, p := range m.Problems {
		if strings.HasPrefix(p.File, "/") || strings.Contains(p.File, "..") {
			t.Errorf("problem File = %q escapes the tree", p.File)
		}
	}
}

// TestPhaseLookupNeverBuildsAPathFromRoadmapText pins the third refusal: the
// phase directory is matched by canonical key against the names the walk
// harvested, never assembled from ROADMAP-supplied text, so a hostile token in
// the document cannot become a filesystem path.
func TestPhaseLookupNeverBuildsAPathFromRoadmapText(t *testing.T) {
	// The bullet names `3`; the directory is spelled `03-real`. Only a match
	// over the harvested listing joins them — a path built from the token would
	// have looked for `.planning/phases/3` and found nothing.
	roadmap := "# Roadmap\n\n## Phases\n\n" +
		"- [ ] **Phase 3: Real**\n" +
		"- [ ] **Phase 4 (../../etc): Hostile token**\n"
	root := writePlanning(t, roadmap, map[string]string{
		"phases/03-real/03-01-PLAN.md": planDoc(""),
	})

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	real, ok := phaseByID(m.Phases, "3")
	if !ok {
		t.Fatalf("phase 3 missing from %v", phaseIDs(m.Phases))
	}
	if real.Dir != "03-real" || real.PlanCount != 1 {
		t.Errorf("phase 3 = Dir %q / %d plans, want the harvested directory 03-real / 1",
			real.Dir, real.PlanCount)
	}

	// The hostile bullet is inventoried as a declared phase with no directory,
	// and the lookup produced no problem: a path built from its tag would have
	// been an attempted open, which either fails (and would be reported) or
	// escapes (and would be visible as bytes from outside).
	hostile, ok := phaseByID(m.Phases, "4")
	if !ok {
		t.Fatalf("phase 4 missing from %v", phaseIDs(m.Phases))
	}
	if hostile.Dir != "" || hostile.PlanCount != 0 {
		t.Errorf("phase 4 = Dir %q / %d plans, want \"\" / 0", hostile.Dir, hostile.PlanCount)
	}
	if len(m.Problems) != 0 {
		t.Errorf("Problems = %+v, want none: no path was built from the ROADMAP text", m.Problems)
	}

	// Every directory the model publishes is one the listing actually held.
	harvested := map[string]bool{}
	entries, err := os.ReadDir(filepath.Join(root, ".planning", "phases"))
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, e := range entries {
		harvested[e.Name()] = true
	}
	for _, p := range m.Phases {
		if p.Dir == "" {
			continue
		}
		if !harvested[p.Dir] {
			t.Errorf("phase %s publishes Dir %q, which no listing harvested", p.ID, p.Dir)
		}
	}
}

// TestUnreadableArtifactIsReportedAndSkipped names the kind: `unreadable` is a
// real emitter, not a constant nobody produces. A name the phase's own
// predicate claims but the walk cannot read is refused with exactly one
// high-severity problem, its target's bytes never reach the model, and the rest
// of the phase still decodes.
func TestUnreadableArtifactIsReportedAndSkipped(t *testing.T) {
	t.Run("a symlinked plan", func(t *testing.T) {
		outside := outsideTree(t)
		root := writePlanning(t, "# Roadmap\n\nNo phases declared yet.\n", map[string]string{
			"phases/01-real/01-01-PLAN.md": planDoc("must_haves:\n  truths:\n    - \"the readable plan\"\n"),
		})
		mustSymlink(t, filepath.Join(outside, "LINKED-TARGET-BYTES.md"),
			filepath.Join(root, ".planning", "phases", "01-real", linkedPlan))

		m, err := Parse(root)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if len(m.Problems) != 1 {
			t.Fatalf("Problems = %+v, want exactly one", m.Problems)
		}
		p := m.Problems[0]
		if p.Kind != KindUnreadable || p.Severity != SeverityHigh || !strings.HasSuffix(p.File, linkedPlan) {
			t.Errorf("problem = %+v, want %q at %q naming %s", p, KindUnreadable, SeverityHigh, linkedPlan)
		}
		phase, ok := phaseByID(m.Phases, "1")
		if !ok {
			t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
		}
		if phase.PlanCount != 1 || phase.Plans[0].File != "01-01-PLAN.md" {
			t.Errorf("plans = %+v, want only the readable plan", phase.Plans)
		}
		if len(phase.Plans[0].MustHaves.Truths) != 1 {
			t.Errorf("MustHaves = %+v, want the readable plan still decoded", phase.Plans[0].MustHaves)
		}
		if strings.Contains(rawModel(t, m), "LINKED-ARTIFACT-BYTES") {
			t.Error("the linked target's bytes reached the model")
		}
	})

	t.Run("a symlinked verification", func(t *testing.T) {
		outside := outsideTree(t)
		root := writePlanning(t, "# Roadmap\n\nNo phases declared yet.\n", map[string]string{
			"phases/01-real/01-01-PLAN.md": planDoc(""),
		})
		mustSymlink(t, filepath.Join(outside, "LINKED-TARGET-BYTES.md"),
			filepath.Join(root, ".planning", "phases", "01-real", "01-VERIFICATION.md"))

		m, err := Parse(root)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if len(m.Problems) != 1 {
			t.Fatalf("Problems = %+v, want exactly one", m.Problems)
		}
		if p := m.Problems[0]; p.Kind != KindUnreadable || p.Severity != SeverityHigh ||
			!strings.HasSuffix(p.File, "01-VERIFICATION.md") {
			t.Errorf("problem = %+v, want %q at %q naming the verification", p, KindUnreadable, SeverityHigh)
		}
		phase, ok := phaseByID(m.Phases, "1")
		if !ok {
			t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
		}
		if phase.Verification != nil {
			t.Errorf("Verification = %+v, want none: the refused artifact is not read", phase.Verification)
		}
		if phase.PlanCount != 1 {
			t.Errorf("PlanCount = %d, want the plan still decoded", phase.PlanCount)
		}
	})

	t.Run("a FIFO plan", func(t *testing.T) {
		root := writePlanning(t, "# Roadmap\n\nNo phases declared yet.\n", map[string]string{
			"phases/01-real/01-01-PLAN.md": planDoc(""),
		})
		fifo := filepath.Join(root, ".planning", "phases", "01-real", linkedPlan)
		if err := syscall.Mkfifo(fifo, 0o644); err != nil {
			t.Skipf("syscall.Mkfifo is unavailable on this platform: %v", err)
		}

		m, err := Parse(root)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if len(m.Problems) != 1 {
			t.Fatalf("Problems = %+v, want exactly one for the FIFO", m.Problems)
		}
		if p := m.Problems[0]; p.Kind != KindUnreadable || p.Severity != SeverityHigh ||
			!strings.HasSuffix(p.File, linkedPlan) {
			t.Errorf("problem = %+v, want %q at %q naming the FIFO", p, KindUnreadable, SeverityHigh)
		}
		phase, ok := phaseByID(m.Phases, "1")
		if !ok {
			t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
		}
		if phase.PlanCount != 1 || phase.Plans[0].File != "01-01-PLAN.md" {
			t.Errorf("plans = %+v, want only the readable plan", phase.Plans)
		}
	})
}
