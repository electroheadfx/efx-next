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

// phaseDivergenceRoadmap declares counts for both phases: phase 1's claim
// matches its artifacts — one plan and the summary that pairs with it — while
// phase 2 is presented as finished (1/1 plans) over a directory that holds a
// plan and no summary. That second pair is the mid-execution window D-09 exists
// for, and the fixture that decides this test.
const phaseDivergenceRoadmap = "# Roadmap\n\n## Phases\n\n" +
	"- [x] Phase 1: Alpha (1/1 plans)\n" +
	"- [ ] Phase 2: Bravo (1/1 plans)\n"

// TestPhaseDivergences pins the per-phase D-09 rule: counts first then the
// completion claim, both compared against the artifact-derived figures and never
// against Phase.Status, and a phase the ROADMAP declares nothing about
// publishing nothing at all.
func TestPhaseDivergences(t *testing.T) {
	t.Run("agreeing sources publish an empty list", func(t *testing.T) {
		ds := phaseDivergences(Phase{
			ID: "3", DeclaredPlans: 2, DeclaredComplete: 2,
			PlanCount: 2, SummaryCount: 2, Complete: true,
		})
		if ds == nil {
			t.Fatal("divergences is nil, want an empty slice (a nil marshals as null)")
		}
		if len(ds) != 0 {
			t.Errorf("divergences = %+v, want none while the sources agree", ds)
		}
	})

	t.Run("a disagreeing count pair names the ROADMAP and both pairs", func(t *testing.T) {
		// The ROADMAP claims 1 of 3 plans done; the artifacts hold 2 of 3, so the
		// completion question agrees (neither side calls the phase complete) and
		// only the counts are in dispute.
		ds := phaseDivergences(Phase{
			ID: "2", DeclaredPlans: 3, DeclaredComplete: 1,
			PlanCount: 3, SummaryCount: 2,
		})
		if len(ds) != 1 {
			t.Fatalf("divergences = %+v, want exactly the count pair's one entry", ds)
		}
		want := Divergence{
			Kind:          DivergenceCounts,
			Subject:       "2",
			Source:        ".planning/ROADMAP.md",
			DerivedDone:   2,
			DerivedTotal:  3,
			DeclaredDone:  1,
			DeclaredTotal: 3,
		}
		if ds[0] != want {
			t.Errorf("divergences[0] = %+v, want %+v", ds[0], want)
		}
	})

	t.Run("a claimed-complete phase with no summaries publishes the completion divergence", func(t *testing.T) {
		// The window D-09 exists for: the ROADMAP presents phase 2 as finished
		// while its directory holds a plan and no summary.
		ds := phaseDivergences(Phase{
			ID: "2", DeclaredPlans: 1, DeclaredComplete: 1,
			PlanCount: 1, SummaryCount: 0,
		})
		if len(ds) != 2 {
			t.Fatalf("divergences = %+v, want the counts entry then the completion entry", ds)
		}
		if ds[0].Kind != DivergenceCounts {
			t.Errorf("divergences[0].Kind = %q, want the counts question first", ds[0].Kind)
		}
		got := ds[1]
		if got.Kind != DivergenceCompletion || got.Subject != "2" || got.Source != ".planning/ROADMAP.md" {
			t.Errorf("divergences[1] = %+v, want the completion question against the ROADMAP", got)
		}
		// The derived side is Complete's own value — the artifact-derived fact —
		// and never the ROADMAP's claim wearing a derived name.
		if got.DerivedDone != 0 || got.DerivedTotal != 1 {
			t.Errorf("the derived side = %d/%d, want the derived 0/1 (not complete)",
				got.DerivedDone, got.DerivedTotal)
		}
		if got.DeclaredDone != 1 || got.DeclaredTotal != 1 {
			t.Errorf("the declared side = %d/%d, want the ROADMAP's written 1/1",
				got.DeclaredDone, got.DeclaredTotal)
		}
	})

	t.Run("a phase the ROADMAP declares nothing about publishes nothing", func(t *testing.T) {
		// A directory with a plan and no summary, and no declared counts anywhere:
		// absence is unclassified, so there is no declared side to disagree with
		// and no zero-versus-zero pair is fabricated in its place.
		ds := phaseDivergences(Phase{ID: "2", PlanCount: 1, SummaryCount: 0})
		if ds == nil {
			t.Fatal("divergences is nil, want an empty slice")
		}
		if len(ds) != 0 {
			t.Errorf("divergences = %+v, want none for an undeclared phase", ds)
		}
	})

	t.Run("Phase.Status never enters the rule", func(t *testing.T) {
		// The same phase under every ROADMAP-declared status: the answer must not
		// move. The ROADMAP's own status outranks an artifact-derived one in the
		// merge, so Status is not a derivation of the state on disk — a completion
		// divergence built on it would be one declared value measured against
		// another. Here the counts claim 1 of 3 plans while the artifacts hold 2,
		// so exactly the counts divergence is owed whatever Status says.
		for _, status := range []string{"", "planned", "complete"} {
			ds := phaseDivergences(Phase{
				ID: "2", Status: status, DeclaredPlans: 3, DeclaredComplete: 1,
				PlanCount: 3, SummaryCount: 2,
			})
			if len(ds) != 1 || ds[0].Kind != DivergenceCounts {
				t.Errorf("status %q: divergences = %+v, want exactly the counts entry", status, ds)
			}
		}
	})

	t.Run("RecomputeTotals settles each phase's list", func(t *testing.T) {
		files := metricsFiles()
		files["STATE.md"] = stateDeclaring("", "", "", "")
		root := writePlanning(t, phaseDivergenceRoadmap, files)

		m, err := Parse(root)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if n := len(m.Problems); n != 0 {
			t.Fatalf("Problems = %+v, want none: a divergence is data, not damage", m.Problems)
		}

		// Phase 1's claim and its artifacts agree; phase 2's do not.
		one, ok := phaseByID(m.Phases, "1")
		if !ok {
			t.Fatal("phase 1 is not in the inventory")
		}
		if one.Divergences == nil {
			t.Fatal("phase 1's divergences is nil, want an empty slice")
		}
		if len(one.Divergences) != 0 {
			t.Errorf("phase 1's divergences = %+v, want none: the sources agree", one.Divergences)
		}

		two, ok := phaseByID(m.Phases, "2")
		if !ok {
			t.Fatal("phase 2 is not in the inventory")
		}
		if len(two.Divergences) != 2 {
			t.Fatalf("phase 2's divergences = %+v, want the counts and completion entries", two.Divergences)
		}
		want := Divergence{
			Kind:          DivergenceCounts,
			Subject:       "2",
			Source:        ".planning/ROADMAP.md",
			DerivedDone:   0,
			DerivedTotal:  1,
			DeclaredDone:  1,
			DeclaredTotal: 1,
		}
		if two.Divergences[0] != want {
			t.Errorf("phase 2's counts entry = %+v, want %+v", two.Divergences[0], want)
		}
		if two.Divergences[1].Kind != DivergenceCompletion || two.Divergences[1].DerivedDone != 0 {
			t.Errorf("phase 2's completion entry = %+v, want the derived 0/1 against the claim", two.Divergences[1])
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
