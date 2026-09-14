package gsd

import (
	"fmt"
	"strings"
	"testing"
)

// metricsRoadmap declares two phases and counts nothing about them: every
// declared figure in these tests therefore comes from STATE.md, so a divergence
// asserted here cannot be an accident of a bullet's countdown.
const metricsRoadmap = "# Roadmap\n\n## Phases\n\n- [ ] Phase 1: Alpha\n- [ ] Phase 2: Bravo\n"

// metricsFiles is the artifact half of the pair: phase 1 is complete (one plan
// and the summary that pairs with it), phase 2 is mid-execution (one plan, no
// summary yet). The derived roll-up is therefore 2 phases, 1 complete, 2 plans
// and 1 summary — the numbers every case below compares against.
func metricsFiles() map[string]string {
	return map[string]string{
		"phases/01-alpha/01-01-PLAN.md":    "# Plan\n",
		"phases/01-alpha/01-01-SUMMARY.md": "# Summary\n",
		"phases/02-bravo/02-01-PLAN.md":    "# Plan\n",
	}
}

// stateDeclaring renders a STATE.md whose progress block declares exactly the
// four raw texts given. A counter passed as "" is a written key with no value,
// which is the absent state — never a zero.
func stateDeclaring(totalPhases, completedPhases, totalPlans, completedPlans string) string {
	return "---\nstatus: executing\nprogress:\n" +
		"  total_phases: " + totalPhases + "\n" +
		"  completed_phases: " + completedPhases + "\n" +
		"  total_plans: " + totalPlans + "\n" +
		"  completed_plans: " + completedPlans + "\n" +
		"---\n\n# Project State\n"
}

// parseMetricsProject writes the two-phase project with the given STATE.md and
// parses it, failing the test on a parse error.
func parseMetricsProject(t *testing.T, state string) Model {
	t.Helper()
	files := metricsFiles()
	files["STATE.md"] = state
	root := writePlanning(t, metricsRoadmap, files)

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Phases) != 2 {
		t.Fatalf("len(Phases) = %d (%v), want the two declared phases", len(m.Phases), phaseIDs(m.Phases))
	}
	return m
}

// TestCoverageRule pins the flagged boundary and precision rules of the
// coverage figure: the percentage floors so it can never claim more coverage
// than the artifacts support, and a project with no plans publishes 100 over
// `(0/0 plans)` rather than dividing by zero.
func TestCoverageRule(t *testing.T) {
	cases := []struct {
		name      string
		plans     int
		summaries int
		want      Coverage
	}{
		{"complete coverage", 16, 16, Coverage{Plans: 16, Summaries: 16, Percent: 100}},
		{"15 of 16 floors to 93, never 94", 16, 15, Coverage{Plans: 16, Summaries: 15, Percent: 93}},
		{"the half rounds down", 2, 1, Coverage{Plans: 2, Summaries: 1, Percent: 50}},
		{"one of three floors to 33", 3, 1, Coverage{Plans: 3, Summaries: 1, Percent: 33}},
		{"no plans publishes 100 over 0/0", 0, 0, Coverage{Plans: 0, Summaries: 0, Percent: 100}},
		{"summaries with no plans cannot divide", 0, 3, Coverage{Plans: 0, Summaries: 3, Percent: 100}},
		{"no coverage yet", 4, 0, Coverage{Plans: 4, Summaries: 0, Percent: 0}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := coverageOf(tc.plans, tc.summaries); got != tc.want {
				t.Errorf("coverageOf(%d, %d) = %+v, want %+v", tc.plans, tc.summaries, got, tc.want)
			}
			// The precision rule's whole point: a floored figure is never the
			// rounded-up one. Asserted separately so a future change to an
			// explicit round is red here rather than merely different.
			if tc.plans > 0 {
				if up := (tc.summaries*100 + tc.plans - 1) / tc.plans; tc.want.Percent > up {
					t.Errorf("coverageOf(%d, %d) = %d exceeds the exact ratio", tc.plans, tc.summaries, tc.want.Percent)
				}
			}
		})
	}

	t.Run("the empty model publishes the zero-plan figure", func(t *testing.T) {
		var m Model
		m.RecomputeTotals()
		if m.Totals.Coverage != (Coverage{Percent: 100}) {
			t.Errorf("an empty model's coverage = %+v, want 100 over (0/0 plans)", m.Totals.Coverage)
		}
	})

	t.Run("RecomputeTotals settles the project and per-phase figures", func(t *testing.T) {
		m := parseMetricsProject(t, stateDeclaring("", "", "", ""))

		want := Coverage{Plans: 2, Summaries: 1, Percent: 50}
		if m.Totals.Coverage != want {
			t.Errorf("Totals.Coverage = %+v, want %+v", m.Totals.Coverage, want)
		}
		for _, tc := range []struct {
			id   string
			want Coverage
		}{
			// Phase 1 is complete: its one plan has its summary.
			{"1", Coverage{Plans: 1, Summaries: 1, Percent: 100}},
			// Phase 2 is mid-execution: its plan has no summary yet.
			{"2", Coverage{Plans: 1, Summaries: 0, Percent: 0}},
		} {
			ph, ok := phaseByID(m.Phases, tc.id)
			if !ok {
				t.Fatalf("phase %s is not in the inventory", tc.id)
			}
			if ph.Coverage != tc.want {
				t.Errorf("phase %s coverage = %+v, want %+v", tc.id, ph.Coverage, tc.want)
			}
		}
	})
}

// TestProjectDivergences pins the project-level D-09 rule: the derived side of
// a divergence is the artifact-derived figure, the declared side is STATE.md's
// own text, and an agreeing project publishes an empty list rather than a pair
// of equal numbers.
func TestProjectDivergences(t *testing.T) {
	t.Run("agreeing sources publish an empty list", func(t *testing.T) {
		m := parseMetricsProject(t, stateDeclaring("2", "1", "2", "1"))

		if m.Divergences == nil {
			t.Fatal("Divergences is nil, want an empty slice (a nil marshals as null)")
		}
		if len(m.Divergences) != 0 {
			t.Errorf("Divergences = %+v, want none while the sources agree", m.Divergences)
		}
		if n := len(m.Problems); n != 0 {
			t.Errorf("Problems = %+v, want none", m.Problems)
		}
	})

	t.Run("declared counters that declare nothing publish an empty list", func(t *testing.T) {
		m := parseMetricsProject(t, stateDeclaring("", "", "", ""))

		if len(m.Divergences) != 0 {
			t.Errorf("Divergences = %+v, want none: absence is unclassified", m.Divergences)
		}
		if n := len(m.Problems); n != 0 {
			t.Errorf("Problems = %+v, want none: an absent counter is not drift", m.Problems)
		}
	})

	t.Run("a disagreeing plan ratio names both pairs", func(t *testing.T) {
		// The artifacts hold 1 summary over 2 plans; STATE.md claims 3 of 4.
		m := parseMetricsProject(t, stateDeclaring("2", "1", "4", "3"))

		if len(m.Divergences) != 1 {
			t.Fatalf("Divergences = %+v, want exactly the plan ratio's one entry", m.Divergences)
		}
		got := m.Divergences[0]
		want := Divergence{
			Kind:          DivergenceCounts,
			Subject:       "plans",
			Source:        ".planning/STATE.md",
			DerivedDone:   1,
			DerivedTotal:  2,
			DeclaredDone:  3,
			DeclaredTotal: 4,
		}
		if got != want {
			t.Errorf("Divergences[0] = %+v, want %+v", got, want)
		}
	})

	t.Run("a disagreeing phase ratio keeps the derived figure the artifact-derived one", func(t *testing.T) {
		// STATE.md claims every phase is complete; the artifacts hold one.
		m := parseMetricsProject(t, stateDeclaring("2", "2", "2", "1"))

		if len(m.Divergences) != 1 {
			t.Fatalf("Divergences = %+v, want exactly the phase ratio's one entry", m.Divergences)
		}
		got := m.Divergences[0]
		if got.Subject != "phases" || got.Kind != DivergenceCounts {
			t.Errorf("Divergences[0] = %+v, want the phase ratio's counts divergence", got)
		}
		if got.DerivedDone != m.Totals.CompletePhases || got.DerivedTotal != m.Totals.Phases {
			t.Errorf("the derived pair = %d/%d, want the derived roll-up %d/%d",
				got.DerivedDone, got.DerivedTotal, m.Totals.CompletePhases, m.Totals.Phases)
		}
		if got.DeclaredDone != 2 || got.DeclaredTotal != 2 {
			t.Errorf("the declared pair = %d/%d, want STATE.md's written 2/2",
				got.DeclaredDone, got.DeclaredTotal)
		}
	})

	t.Run("both ratios disagreeing publishes both, phases first", func(t *testing.T) {
		m := parseMetricsProject(t, stateDeclaring("5", "4", "4", "3"))

		if len(m.Divergences) != 2 {
			t.Fatalf("Divergences = %+v, want one per disagreeing ratio", m.Divergences)
		}
		if m.Divergences[0].Subject != "phases" || m.Divergences[1].Subject != "plans" {
			t.Errorf("subjects = %q, %q, want the fixed order phases then plans",
				m.Divergences[0].Subject, m.Divergences[1].Subject)
		}
	})

	t.Run("one counter without its pair is an incomplete claim", func(t *testing.T) {
		// total_plans is written, completed_plans is not: there is no declared
		// pair to compare, so nothing is classified.
		m := parseMetricsProject(t, stateDeclaring("2", "1", "4", ""))

		if len(m.Divergences) != 0 {
			t.Errorf("Divergences = %+v, want none for a half-written ratio", m.Divergences)
		}
		if n := len(m.Problems); n != 0 {
			t.Errorf("Problems = %+v, want none for a half-written ratio", m.Problems)
		}
	})
}

// TestDeclaredCounter pins the declared-counter rules per case: absent is
// unclassified, present-and-readable is compared, and present-but-unreadable is
// exactly one low-severity problem and no divergence — never a silent zero.
func TestDeclaredCounter(t *testing.T) {
	t.Run("parseDeclaredCounter's three answers", func(t *testing.T) {
		cases := []struct {
			name string
			raw  string
			want DeclaredCounter
		}{
			{"absent", "", DeclaredCounter{}},
			{"blank", "   ", DeclaredCounter{}},
			{"readable", "3", DeclaredCounter{Present: true, Readable: true, Value: 3}},
			{"leading zeros stay a number", "02", DeclaredCounter{Present: true, Readable: true, Value: 2}},
			{"surrounding space is trimmed", " 16 ", DeclaredCounter{Present: true, Readable: true, Value: 16}},
			{"not a number", "many", DeclaredCounter{Present: true}},
			{"not a number either", "12 plans", DeclaredCounter{Present: true}},
			{"overflow is unreadable", strings.Repeat("9", 30), DeclaredCounter{Present: true}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if got := parseDeclaredCounter(tc.raw); got != tc.want {
					t.Errorf("parseDeclaredCounter(%q) = %+v, want %+v", tc.raw, got, tc.want)
				}
			})
		}
	})

	t.Run("a clean project owes no problem", func(t *testing.T) {
		m := parseMetricsProject(t, stateDeclaring("2", "1", "2", "1"))

		if n := countProblems(m.Problems, "STATE.md", KindVocabulary); n != 0 {
			t.Errorf("the clean project published %d vocabulary problems, want 0: %+v", n, m.Problems)
		}
		if !m.State.DeclaredProgress.CompletedPlans.Readable {
			t.Error("the readable counter is not marked readable")
		}
		if got := m.State.DeclaredProgress.CompletedPlans.Value; got != 1 {
			t.Errorf("DeclaredProgress.CompletedPlans.Value = %d, want 1", got)
		}
	})

	t.Run("an unparseable counter is exactly one low problem and no divergence", func(t *testing.T) {
		m := parseMetricsProject(t, stateDeclaring("2", "1", "4", "many"))

		if n := countProblems(m.Problems, ".planning/STATE.md", KindVocabulary); n != 1 {
			t.Fatalf("the tree published %d vocabulary problems, want exactly 1: %+v", n, m.Problems)
		}
		p := m.Problems[0]
		if p.Severity != SeverityLow {
			t.Errorf("severity = %q, want %q: drift costs the classification, never the data", p.Severity, SeverityLow)
		}
		if !strings.Contains(p.Message, "completed_plans") || !strings.Contains(p.Message, "many") {
			t.Errorf("message = %q, want it to name the counter and the value it could not read", p.Message)
		}
		if !m.State.DeclaredProgress.CompletedPlans.Present {
			t.Error("a present counter was recorded as absent")
		}
		if m.State.DeclaredProgress.CompletedPlans.Readable {
			t.Error("an unparseable counter was recorded as readable")
		}
		if got := m.State.DeclaredProgress.CompletedPlans.Value; got != 0 {
			t.Errorf("an unreadable counter carries value %d, want no value at all", got)
		}
		for _, d := range m.Divergences {
			if d.Subject == "plans" {
				t.Errorf("Divergences = %+v, want none: a counter that did not read is not a disagreement", m.Divergences)
			}
		}
		// The raw string keeps its place beside the parse: the artifact's own
		// text is published as written.
		if got := m.State.Progress.CompletedPlans; got != "many" {
			t.Errorf("State.Progress.CompletedPlans = %q, want the raw %q preserved", got, "many")
		}
	})

	t.Run("an overflowing counter is the same single problem", func(t *testing.T) {
		m := parseMetricsProject(t, stateDeclaring("2", "1", "4", strings.Repeat("9", 40)))

		if n := countProblems(m.Problems, ".planning/STATE.md", KindVocabulary); n != 1 {
			t.Fatalf("the tree published %d vocabulary problems, want exactly 1: %+v", n, m.Problems)
		}
		if len(m.Divergences) != 0 {
			t.Errorf("Divergences = %+v, want none for an unreadable counter", m.Divergences)
		}
	})

	t.Run("the parse runs once per parse, torn tree included", func(t *testing.T) {
		// The torn path parses the tree twice (gsd.go's Parse). A parse placed in
		// RecomputeTotals would attach the same problem on both walks and the
		// ladder would count it twice; the count is exactly one on both paths.
		root := writePlanning(t, metricsRoadmap, map[string]string{
			"STATE.md": stateDeclaring("2", "1", "4", "many"),
		})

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
			t.Error("Project.Torn = false, want true: the fingerprint never settled")
		}
		if n := countProblems(m.Problems, ".planning/STATE.md", KindVocabulary); n != 1 {
			t.Errorf("the torn tree published %d vocabulary problems, want exactly 1: %+v", n, m.Problems)
		}
		if !hasProblem(m.Problems, wantProblem{KindTorn, SeverityHigh, relPlanning}) {
			t.Errorf("Problems = %+v, want the torn problem beside it", m.Problems)
		}
	})
}
