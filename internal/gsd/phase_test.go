package gsd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writePhaseDir creates a phase directory inside a fresh temp root and returns
// the directory's path. files is keyed by slash-separated paths relative to the
// phase directory, so a `plans/...` key writes into the nested subdirectory.
func writePhaseDir(t *testing.T, dirName string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), dirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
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
	return dir
}

// planDoc renders a minimal plan artifact carrying the given extra frontmatter
// lines (each already newline-terminated).
func planDoc(extra string) string {
	return "---\nphase: \"01\"\nplan: 01\nwave: 1\n" + extra + "---\n\n# Plan\n\nBody.\n"
}

// summaryDoc renders a minimal summary artifact carrying the given extra
// frontmatter lines.
func summaryDoc(extra string) string {
	return "---\nphase: \"01\"\nplan: 01\n" + extra + "---\n\n# Summary\n\nBody.\n"
}

// TestPlanFilePredicates is the port's table: every name form the producer
// recognises, every form it refuses, and each asserted against both the root
// and the nested reader.
func TestPlanFilePredicates(t *testing.T) {
	tests := []struct {
		name          string
		prefix        string
		rootPlan      bool
		nestedPlan    bool
		rootSummary   bool
		nestedSummary bool
	}{
		// The canonical scoped forms, including a decimal phase prefix.
		{"02-01-PLAN.md", "02", true, true, false, false},
		{"02-12-PLAN.md", "02", true, true, false, false},
		{"02.1-01-PLAN.md", "02.1", true, true, false, false},
		// The delimited fallbacks.
		{"PLAN.md", "02", true, true, false, false},
		{"PLAN-01-setup.md", "02", true, true, false, false},
		{"02-PLAN-01-setup.md", "02", true, true, false, false},
		// Summaries: the scoped form, the loose form, the bare one, and the
		// producer's numbered nested spelling.
		{"02-01-SUMMARY.md", "02", false, false, true, true},
		{"SUMMARY.md", "02", false, false, true, true},
		{"cleanup-SUMMARY.md", "02", false, false, true, true},
		{"SUMMARY-01-checkpoint.md", "02", false, false, false, true},
		// plan-scan.cjs #500: the legacy `<n>-PLAN-<nn>-SUMMARY.md` carries the
		// PLAN token and must be a summary, never a second plan.
		{"02-PLAN-01-SUMMARY.md", "02", false, false, true, true},
		// The three excluded derivative names.
		{"02-01-OUTLINE.md", "02", false, false, false, false},
		{"02-01.pre-bounce.md", "02", false, false, false, false},
		{"02-01-PLAN-REVIEW.md", "02", false, false, false, false},
		// The same three names refused even when they ALSO match the delimited
		// fallback: the exclusion is consulted first, so an outline can never be
		// promoted to a plan by adding a PLAN token to its name.
		{"02-PLAN-01-OUTLINE.md", "02", false, false, false, false},
		{"02-PLAN-01.pre-bounce.md", "02", false, false, false, false},
		{"02-PLAN-01-PLAN-REVIEW.md", "02", false, false, false, false},
		// PLAN embedded in a larger word is not the token.
		{"REPLAN.md", "02", false, false, false, false},
		{"02-01-PLANNING.md", "02", false, false, false, false},
		// Unrelated names.
		{"02-01-REPORT.md", "02", false, false, false, false},
		{"README.md", "02", false, false, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRootPlanFile(tt.name, tt.prefix); got != tt.rootPlan {
				t.Errorf("isRootPlanFile(%q, %q) = %v, want %v", tt.name, tt.prefix, got, tt.rootPlan)
			}
			if got := isNestedPlanFile(tt.name, tt.prefix); got != tt.nestedPlan {
				t.Errorf("isNestedPlanFile(%q, %q) = %v, want %v", tt.name, tt.prefix, got, tt.nestedPlan)
			}
			if got := isRootSummaryFile(tt.name, tt.prefix); got != tt.rootSummary {
				t.Errorf("isRootSummaryFile(%q, %q) = %v, want %v", tt.name, tt.prefix, got, tt.rootSummary)
			}
			if got := isNestedSummaryFile(tt.name, tt.prefix); got != tt.nestedSummary {
				t.Errorf("isNestedSummaryFile(%q, %q) = %v, want %v", tt.name, tt.prefix, got, tt.nestedSummary)
			}
		})
	}
}

// TestPairingAcrossConventions pins the cross-directory pairing rule: a
// root-level plan pairs with the nested summary of the same canonical stem and
// a nested plan pairs with the root-level summary, because the pairing is by
// stem equality and not by directory proximity.
func TestPairingAcrossConventions(t *testing.T) {
	dir := writePhaseDir(t, "01-pair-test", map[string]string{
		"01-01-PLAN.md":          planDoc(""),
		"plans/01-01-SUMMARY.md": summaryDoc("status: complete\n"),
		"plans/01-02-PLAN.md":    planDoc(""),
		"01-02-SUMMARY.md":       summaryDoc("status: complete\n"),
	})

	phase, problems := decodePhaseDir(dir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if phase.PlanCount != 2 || phase.SummaryCount != 2 {
		t.Errorf("counts = %d plans / %d summaries, want 2/2", phase.PlanCount, phase.SummaryCount)
	}
	if !phase.Complete {
		t.Error("Complete = false, want true")
	}
	if len(phase.Unsummarized) != 0 || len(phase.OrphanSummaries) != 0 {
		t.Errorf("Unsummarized = %v, OrphanSummaries = %v, want none", phase.Unsummarized, phase.OrphanSummaries)
	}
	for _, p := range phase.Plans {
		if p.Summary == nil {
			t.Errorf("plan %q has no summary", p.File)
			continue
		}
		// Each plan's partner sits on the other side of the root/nested split.
		wantPartnerNested := !strings.Contains(p.File, "plans/")
		if gotPartnerNested := strings.HasPrefix(p.Summary.File, "plans/"); gotPartnerNested != wantPartnerNested {
			t.Errorf("plan %q paired with summary %q: partner nested = %v, want %v",
				p.File, p.Summary.File, gotPartnerNested, wantPartnerNested)
		}
	}
}

// TestSupersededIsExcludedFromBothCounts pins plan-scan.cjs #2349: a plan whose
// frontmatter says `status: superseded` leaves the numerator and the denominator
// together, so the phase it was abandoned in still reads complete.
func TestSupersededIsExcludedFromBothCounts(t *testing.T) {
	dir := writePhaseDir(t, "01-superseded-test", map[string]string{
		"01-01-PLAN.md":    planDoc("status: superseded\n"),
		"01-02-PLAN.md":    planDoc(""),
		"01-02-SUMMARY.md": summaryDoc("status: complete\n"),
	})

	phase, problems := decodePhaseDir(dir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if phase.PlanCount != 1 {
		t.Errorf("PlanCount = %d, want 1 (the superseded plan is not counted)", phase.PlanCount)
	}
	if phase.SummaryCount != 1 {
		t.Errorf("SummaryCount = %d, want 1", phase.SummaryCount)
	}
	if !phase.Complete {
		t.Error("Complete = false, want true: a superseded plan is excluded from both counts")
	}
	for _, p := range phase.Plans {
		if p.ID == "01-01" {
			t.Errorf("the superseded plan stayed in the inventory: %+v", p)
		}
	}
}

// TestBlockedSummaryIsNotCountable pins the two halves of the summary-status
// rule (#2830, #3345): a `blocked` summary still pairs with its plan but is
// dropped from the countable set, while a `halted` summary is counted because a
// designed stop still wrote a completion record.
func TestBlockedSummaryIsNotCountable(t *testing.T) {
	dir := writePhaseDir(t, "01-blocked-test", map[string]string{
		"01-01-PLAN.md":    planDoc(""),
		"01-01-SUMMARY.md": summaryDoc("status: blocked # waiting on 02-01\n"),
		"01-02-PLAN.md":    planDoc(""),
		"01-02-SUMMARY.md": summaryDoc("status: halted\n"),
	})

	phase, problems := decodePhaseDir(dir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if phase.PlanCount != 2 {
		t.Errorf("PlanCount = %d, want 2", phase.PlanCount)
	}
	if phase.SummaryCount != 1 {
		t.Errorf("SummaryCount = %d, want 1 (blocked dropped, halted counted)", phase.SummaryCount)
	}
	if phase.Complete {
		t.Error("Complete = true with a blocked summary, want false")
	}
	for _, p := range phase.Plans {
		switch p.ID {
		case "01-01":
			if p.Summary == nil {
				t.Error("the blocked summary must still pair: pairing and counting are separate decisions")
			}
			if p.Status != planStatusPlanned {
				t.Errorf("blocked plan status = %q, want %q", p.Status, planStatusPlanned)
			}
		case "01-02":
			if p.Status != statusHalted {
				t.Errorf("halted plan status = %q, want %q", p.Status, statusHalted)
			}
		default:
			t.Errorf("unexpected plan %q", p.ID)
		}
	}
}

// TestZeroPlansIsNotVacuouslyComplete pins the completion gate's shape: a phase
// directory with no plan files reports incomplete rather than the vacuously
// true `0 >= 0`.
func TestZeroPlansIsNotVacuouslyComplete(t *testing.T) {
	dir := writePhaseDir(t, "01-empty-test", map[string]string{})

	phase, problems := decodePhaseDir(dir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if phase.Complete {
		t.Error("Complete = true for a directory with no plan files, want false")
	}
	if phase.PlanCount != 0 || phase.SummaryCount != 0 {
		t.Errorf("counts = %d/%d, want 0/0", phase.PlanCount, phase.SummaryCount)
	}
	if phase.Status != phaseStatusEmpty {
		t.Errorf("Status = %q, want %q", phase.Status, phaseStatusEmpty)
	}
}

// TestUnsummarizedAndOrphanAreStateNotDamage pins both halves of a pairing that
// did not join: each is recorded by name, neither produces a problem, and
// neither satisfies the completion rule.
func TestUnsummarizedAndOrphanAreStateNotDamage(t *testing.T) {
	dir := writePhaseDir(t, "01-loose-ends", map[string]string{
		"01-01-PLAN.md":    planDoc(""),
		"99-99-SUMMARY.md": summaryDoc("status: complete\n"),
	})

	phase, problems := decodePhaseDir(dir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none: a plan without a summary and a summary without a plan are state", problems)
	}
	if len(phase.Unsummarized) != 1 || phase.Unsummarized[0] != "01-01-PLAN.md" {
		t.Errorf("Unsummarized = %v, want [01-01-PLAN.md]", phase.Unsummarized)
	}
	if len(phase.OrphanSummaries) != 1 || phase.OrphanSummaries[0] != "99-99-SUMMARY.md" {
		t.Errorf("OrphanSummaries = %v, want [99-99-SUMMARY.md]", phase.OrphanSummaries)
	}
	if phase.PlanCount != 1 || phase.SummaryCount != 0 {
		t.Errorf("counts = %d plans / %d summaries, want 1/0", phase.PlanCount, phase.SummaryCount)
	}
	if phase.Complete {
		t.Error("Complete = true with an unsummarized plan, want false")
	}
}
