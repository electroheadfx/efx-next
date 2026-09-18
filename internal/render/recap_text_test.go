package render

import (
	"errors"
	"strings"
	"testing"

	"github.com/electroheadfx/efx-next/internal/gsd"
)

// mockupModel is the context session's agreed mockup as a literal model: the
// same phase names, tokens and counts, with the two derived pointers set the
// way internal/gsd sets them (an alias of the inventory element, never a copy).
// It is built by hand rather than read from a fixture on purpose — a fixture
// change must not be able to move a rendering expectation.
func mockupModel() gsd.Model {
	m := gsd.Model{
		Project: gsd.Project{HasPlanning: true, Layout: gsd.LayoutFlat, Milestone: "v2.0.5"},
		State: gsd.State{
			Status:   "planning",
			Blockers: []string{"Phase 5 command config location"},
		},
		Phases: []gsd.Phase{
			{ID: "1", Num: "01", Name: "Headless Foundation", PlanCount: 5, SummaryCount: 5, Complete: true},
			{ID: "2", Num: "02", Name: "Live Log View", PlanCount: 6, SummaryCount: 6, Complete: true},
			{ID: "3", Num: "03", Name: "GSD Parser (Headless)"},
			{ID: "4", Num: "04", Name: "Recap Dashboard"},
			{ID: "5", Num: "05", Name: "Measured KPIs"},
		},
	}
	m.Project.Current = &m.Phases[2]
	m.Project.LastComplete = &m.Phases[1]
	m.RecomputeTotals()
	return m
}

// renderRecap is the test-side call shape: one render into a strings.Builder,
// which is what every assertion below compares.
func renderRecap(t *testing.T, m gsd.Model, p Profile) string {
	t.Helper()
	var b strings.Builder
	if err := WriteRecapText(&b, m, p); err != nil {
		t.Fatalf("WriteRecapText: %v", err)
	}
	return b.String()
}

// TestRecapTextSectionsAndOrder pins the whole report against the agreed
// mockup: the header, the three sections in order, every body line's exact
// shape, the padded count column, and one newline per line with the final line
// included.
//
// Two lines are 04-03's additions — the coverage line in the Position section
// and the blocked-UAT line in the Warming section — inserted among the lines
// the mockup already had. The restyle moved the section's spelling once more
// (the heading, the • marker, the one-blank-line spacing), so this expectation
// carries both movements; TestRecapTextGrowsByInsertionOnly holds the
// insertion property mechanically.
func TestRecapTextSectionsAndOrder(t *testing.T) {
	got := renderRecap(t, mockupModel(), Profile{Enabled: false})

	want := strings.Join([]string{
		"efx-next · milestone v2.0.5",
		"",
		"Position",
		"  Phase 03 — GSD Parser (Headless)",
		"  status: planning · stopped at: Phase 02 complete",
		"  coverage 100% (11/11 plans)",
		"",
		"Phases",
		"  ✓ 01 Headless Foundation    5/5 plans",
		"  ✓ 02 Live Log View          6/6 plans",
		"  ▸ 03 GSD Parser (Headless)  0 plans",
		"  ○ 04 Recap Dashboard        0 plans",
		"  ○ 05 Measured KPIs          0 plans",
		"",
		"Warming",
		"  • blocker: Phase 5 command config location",
		"",
		"  • verification: 0 gaps, 0 human checkpoints",
		"",
		"  • blocked UAT: 0",
		"",
		"  • parse problems: none",
		"",
	}, "\n")
	if got != want {
		t.Errorf("the report differs from the agreed shape:\n--- got ---\n%s--- want ---\n%s", got, want)
	}
}

// TestRecapTextGrowsByInsertionOnly is T-04-13's mechanical assertion — the one
// a whole-output expectation cannot make on its own, because admitting the new
// lines forces it to be rewritten. The report rendered today must be this
// package's spelling with exactly two lines inserted: removing those two must
// restore the frozen sequence byte for byte, in order.
//
// The restyle moved the section's own bytes (the heading's word, the • marker
// and the one-blank-line spacing), so the frozen sequence below is the spelling
// as the restyle left it, with 04-03's two additions taken back out. What the
// test asserts is unchanged: the additions are insertions, never rewrites.
func TestRecapTextGrowsByInsertionOnly(t *testing.T) {
	// The restyled mockup report without 04-03's two lines, line for line: the
	// shape every pre-existing assertion in this file is written against.
	frozen := strings.Join([]string{
		"efx-next · milestone v2.0.5",
		"",
		"Position",
		"  Phase 03 — GSD Parser (Headless)",
		"  status: planning · stopped at: Phase 02 complete",
		"",
		"Phases",
		"  ✓ 01 Headless Foundation    5/5 plans",
		"  ✓ 02 Live Log View          6/6 plans",
		"  ▸ 03 GSD Parser (Headless)  0 plans",
		"  ○ 04 Recap Dashboard        0 plans",
		"  ○ 05 Measured KPIs          0 plans",
		"",
		"Warming",
		"  • blocker: Phase 5 command config location",
		"",
		"  • verification: 0 gaps, 0 human checkpoints",
		"",
		"  • parse problems: none",
		"",
	}, "\n")

	// The two lines 04-03 inserted, each with the exact bytes its removal takes
	// with it: the blocked-UAT entry is an entry of the restyled body, so it
	// carries the one blank line that now separates it from the entry behind it.
	added := []string{
		"  coverage 100% (11/11 plans)\n",
		"  • blocked UAT: 0\n\n",
	}
	after := renderRecap(t, mockupModel(), Profile{Enabled: false})
	kept := after
	for _, line := range added {
		if n := strings.Count(after, line); n != 1 {
			t.Errorf("the added line %q appears %d times, want exactly once", strings.TrimSuffix(line, "\n"), n)
		}
		kept = strings.Replace(kept, line, "", 1)
	}
	if kept != frozen {
		t.Errorf("the report is not the frozen spelling with two lines inserted:\n--- without the additions ---\n%s--- frozen ---\n%s", kept, frozen)
	}
}

// TestRecapTextCoverageLine is D-11's card-become-line: the derived percentage
// leads, the fraction it came from follows, and the three cases that decide its
// shape — the mockup's full coverage with nothing in dispute, a zero-plan
// project publishing the by-construction 100% over (0/0 plans), and a project
// whose sources disagree, where the derived figure still leads and no annotation
// text appears anywhere in the mirror.
func TestRecapTextCoverageLine(t *testing.T) {
	t.Run("the derived figure leads the parenthetical", func(t *testing.T) {
		m := mockupModel()
		// The fixture's premise, stated rather than assumed: with no declared
		// counters and no declared counts, there is no divergence to annotate.
		if len(m.Divergences) != 0 {
			t.Fatalf("the mockup carries a project divergence: %+v", m.Divergences)
		}
		for _, ph := range m.Phases {
			if len(ph.Divergences) != 0 {
				t.Fatalf("phase %s carries a divergence: %+v", ph.ID, ph.Divergences)
			}
		}

		got := renderRecap(t, m, Profile{Enabled: false})
		if want := "  coverage 100% (11/11 plans)\n"; !strings.Contains(got, want) {
			t.Errorf("no coverage line %q:\n%s", want, got)
		}
		// An annotation appears only while the sources differ (D-09); this project
		// has nothing to say, so the mirror says nothing.
		for _, annotation := range []string{"(state: ", "(ROADMAP"} {
			if strings.Contains(got, annotation) {
				t.Errorf("annotation text %q appears with no divergence behind it:\n%s", annotation, got)
			}
		}
	})

	t.Run("a zero-plan project publishes the zero-plan figure", func(t *testing.T) {
		// The model is settled the way Parse settles it before any presenter sees
		// it: the zero-plan answer belongs to the coverage derivation, so the
		// mirror divides nothing and prints the figure it was given.
		var m gsd.Model
		m.RecomputeTotals()

		got := renderRecap(t, m, Profile{Enabled: false})
		if want := "  coverage 100% (0/0 plans)\n"; !strings.Contains(got, want) {
			t.Errorf("no zero-plan coverage line %q:\n%s", want, got)
		}
	})

	t.Run("a diverging project publishes the derived figure, annotated nowhere", func(t *testing.T) {
		agreeing := renderRecap(t, mockupModel(), Profile{Enabled: false})

		m := mockupModel()
		// STATE.md claims 4 of 5 phases complete over artifacts holding 2, and
		// phase 04's ROADMAP row claims 2/2 over a phase with no plans at all:
		// both levels of the rule are in dispute at once.
		m.Phases[3].DeclaredPlans = 2
		m.Phases[3].DeclaredComplete = 2
		m.State.DeclaredProgress = gsd.DeclaredProgress{
			TotalPhases:     gsd.DeclaredCounter{Present: true, Readable: true, Value: 5},
			CompletedPhases: gsd.DeclaredCounter{Present: true, Readable: true, Value: 4},
		}
		m.RecomputeTotals()
		if len(m.Divergences) == 0 || len(m.Phases[3].Divergences) == 0 {
			t.Fatalf("the fixture carries no divergence to render against: %+v / %+v",
				m.Divergences, m.Phases[3].Divergences)
		}

		got := renderRecap(t, m, Profile{Enabled: false})
		if want := "  coverage 100% (11/11 plans)\n"; !strings.Contains(got, want) {
			t.Errorf("the derived coverage figure is not the published one %q:\n%s", want, got)
		}
		// Phase 04's row still reads its artifact-derived counts, never the
		// ROADMAP's 2/2 claim: the derived figure is THE number (D-09).
		if want := "  ○ 04 Recap Dashboard        0 plans\n"; !strings.Contains(got, want) {
			t.Errorf("the phase row does not read %q:\n%s", want, got)
		}
		// The annotation's home is the dashboard, not the mirror: on the headless
		// surface a divergence lives in the envelope's divergences list, so the
		// mirror's bytes are the same whichever way the sources read.
		if got != agreeing {
			t.Errorf("the diverging model changed the mirror's bytes:\n--- diverging ---\n%s--- agreeing ---\n%s", got, agreeing)
		}
	})
}

// TestRecapTextBlockedUATLine is KPI-03 on the headless surface: the blocked-UAT
// figure prints beside the gaps and checkpoints figures in the fixed order, and
// it prints at zero rather than disappearing — the same guarantee the problems
// line's `none` carries.
func TestRecapTextBlockedUATLine(t *testing.T) {
	t.Run("the three figures print in their fixed order", func(t *testing.T) {
		m := mockupModel()
		m.Phases[0].Flags = gsd.Flags{BlockedUAT: 2}
		m.RecomputeTotals()

		got := renderRecap(t, m, Profile{Enabled: false})
		want := "  • verification: 0 gaps, 0 human checkpoints\n" +
			"\n" +
			"  • blocked UAT: 2\n" +
			"\n" +
			"  • parse problems: none\n"
		if !strings.Contains(got, want) {
			t.Errorf("the Warming body does not read:\n%s--- in ---\n%s", want, got)
		}
	})

	t.Run("a zero figure prints and the problems line keeps its none", func(t *testing.T) {
		got := renderRecap(t, mockupModel(), Profile{Enabled: false})
		if want := "  • blocked UAT: 0\n"; !strings.Contains(got, want) {
			t.Errorf("the zero figure is omitted, want %q:\n%s", want, got)
		}
		if !strings.Contains(got, "  • parse problems: none\n") {
			t.Errorf("the zero-problem statement is missing:\n%s", got)
		}
	})
}

// TestRecapTextHeaderForms is the two header shapes: a flat tree renders the
// bare tool name, a milestone-carrying model renders the middle-dot form, and
// neither can produce a dangling separator.
func TestRecapTextHeaderForms(t *testing.T) {
	cases := []struct {
		name      string
		milestone string
		want      string
	}{
		{"milestone carried", "v2.0.5", "efx-next · milestone v2.0.5"},
		{"no milestone", "", "efx-next"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := mockupModel()
			m.Project.Milestone = tc.milestone

			lines := strings.Split(renderRecap(t, m, Profile{Enabled: false}), "\n")
			if lines[0] != tc.want {
				t.Errorf("header = %q, want %q", lines[0], tc.want)
			}
			if lines[1] != "" {
				t.Errorf("line 2 = %q, want the blank separator", lines[1])
			}
		})
	}
}

// TestRecapTextGlyphs is the glyph rule: completion wins, the current phase is
// compared by pointer identity against the model's own derived field, and every
// other phase is pending — including an incomplete phase that is not current.
func TestRecapTextGlyphs(t *testing.T) {
	m := gsd.Model{
		Phases: []gsd.Phase{
			{ID: "1", Num: "01", Name: "Complete", PlanCount: 1, SummaryCount: 1, Complete: true},
			{ID: "2", Num: "02", Name: "Current"},
			{ID: "3", Num: "03", Name: "Later"},
		},
	}
	m.Project.Current = &m.Phases[1]
	m.Project.LastComplete = &m.Phases[0]
	m.RecomputeTotals()

	got := renderRecap(t, m, Profile{Enabled: false})
	for _, tc := range []struct{ glyph, num, name string }{
		{GlyphComplete, "01", "Complete"},
		{GlyphCurrent, "02", "Current"},
		{GlyphPending, "03", "Later"},
	} {
		wantPrefix := "  " + tc.glyph + " " + tc.num + " " + tc.name
		if !strings.Contains(got, wantPrefix) {
			t.Errorf("no phase line starts %q:\n%s", wantPrefix, got)
		}
	}

	// Without the derived pointer, the current glyph is never emitted: the
	// renderer asks the model, it does not re-run the rule over "incomplete".
	m.Project.Current = nil
	got = renderRecap(t, m, Profile{Enabled: false})
	if strings.Contains(got, GlyphCurrent) {
		t.Errorf("the current glyph appears with a nil Project.Current:\n%s", got)
	}
	if !strings.Contains(got, "  "+GlyphPending+" 02 Current") {
		t.Errorf("phase 02 no longer renders as pending:\n%s", got)
	}
}

// TestRecapTextCounts is the two count forms: a phase with no plans prints the
// bare zero form rather than a fraction, and a phase with plans prints
// summaries over plans — the derived counts, never a declared claim. The names
// are equal-length so the count column's pad is one value and the expected
// lines stay readable.
func TestRecapTextCounts(t *testing.T) {
	m := gsd.Model{
		Phases: []gsd.Phase{
			// SummaryCount is set high on the planless phase on purpose: the
			// bare form must win on PlanCount alone.
			{ID: "1", Num: "01", Name: "Alpha", SummaryCount: 3},
			{ID: "2", Num: "02", Name: "Bravo", PlanCount: 5, SummaryCount: 5, Complete: true},
			{ID: "3", Num: "03", Name: "Delta", PlanCount: 4, SummaryCount: 3},
		},
	}
	m.RecomputeTotals()

	got := renderRecap(t, m, Profile{Enabled: false})
	for _, want := range []string{
		"  ○ 01 Alpha  0 plans\n",
		"  ✓ 02 Bravo  5/5 plans\n",
		"  ○ 03 Delta  3/4 plans\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no line reads %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "/0 plans") {
		t.Errorf("a planless phase rendered as a fraction:\n%s", got)
	}
}

// TestRecapTextPositionCases is the Position section's three exhaustive forms,
// plus the stopped-at clause's two states and the never-dangling status word.
func TestRecapTextPositionCases(t *testing.T) {
	t.Run("all phases complete", func(t *testing.T) {
		m := gsd.Model{
			State: gsd.State{Status: "complete"},
			Phases: []gsd.Phase{
				{ID: "1", Num: "01", Name: "One", PlanCount: 1, SummaryCount: 1, Complete: true},
				{ID: "2", Num: "02", Name: "Two", PlanCount: 2, SummaryCount: 2, Complete: true},
			},
		}
		m.Project.LastComplete = &m.Phases[1]
		m.RecomputeTotals()

		got := renderRecap(t, m, Profile{Enabled: false})
		if !strings.Contains(got, "\n  all phases complete\n") {
			t.Errorf("no `all phases complete` line:\n%s", got)
		}
		if strings.Contains(got, GlyphCurrent) {
			t.Errorf("a current glyph appears in an all-complete report:\n%s", got)
		}
		if !strings.Contains(got, "stopped at: Phase 02 complete") {
			t.Errorf("no stopped-at clause:\n%s", got)
		}
	})

	t.Run("empty inventory", func(t *testing.T) {
		got := renderRecap(t, gsd.Model{}, Profile{Enabled: false})
		if !strings.Contains(got, "\n  no phases\n") {
			t.Errorf("no `no phases` line:\n%s", got)
		}
		if !strings.Contains(got, "status: unknown") {
			t.Errorf("an empty status did not render as `unknown`:\n%s", got)
		}
		if strings.Contains(got, "stopped at") {
			t.Errorf("a stopped-at clause appears with no complete phase:\n%s", got)
		}
		// The Phases section has one line per phase and there are none: heading,
		// then the blank separator.
		if !strings.Contains(got, "\nPhases\n\n") {
			t.Errorf("the empty Phases section is not heading-only:\n%s", got)
		}
		// The Warming section is present and complete whatever the inventory.
		for _, want := range []string{"\nWarming\n", "• verification: 0 gaps, 0 human checkpoints", "• parse problems: none"} {
			if !strings.Contains(got, want) {
				t.Errorf("the empty report lacks %q:\n%s", want, got)
			}
		}
	})

	t.Run("current phase without a complete predecessor", func(t *testing.T) {
		m := gsd.Model{
			State:  gsd.State{Status: "executing"},
			Phases: []gsd.Phase{{ID: "1", Num: "01", Name: "First"}},
		}
		m.Project.Current = &m.Phases[0]
		m.RecomputeTotals()

		got := renderRecap(t, m, Profile{Enabled: false})
		if !strings.Contains(got, "  Phase 01 — First\n") {
			t.Errorf("no current-phase line:\n%s", got)
		}
		if strings.Contains(got, "all phases complete") || strings.Contains(got, "stopped at") {
			t.Errorf("a stopped-at clause appears with no complete phase:\n%s", got)
		}
	})

	t.Run("empty status renders unknown", func(t *testing.T) {
		got := renderRecap(t, mockupModelWithStatus(""), Profile{Enabled: false})
		if !strings.Contains(got, "status: unknown") {
			t.Errorf("no `status: unknown`:\n%s", got)
		}
		if strings.Contains(got, "status: \n") || strings.Contains(got, "status: ·") {
			t.Errorf("the status line is dangling:\n%s", got)
		}
	})
}

// mockupModelWithStatus is mockupModel with the artifact's own status replaced,
// for the status-line cases.
func mockupModelWithStatus(status string) gsd.Model {
	m := mockupModel()
	m.State.Status = status
	return m
}

// TestRecapTextWarmingLines is the Warming body: one • entry per blocker in
// model order, then the two flag roll-ups and the problem line, each pair of
// consecutive entries separated by exactly one blank line and the body ending
// with no trailing blank. The populated case asserts the whole body — heading
// included — as one contiguous string, so both halves of the design's spacing
// rule (the separator present between entries, absent after the last) are
// pinned at once; the problem line's severity breakdown is read off Totals.
func TestRecapTextWarmingLines(t *testing.T) {
	t.Run("populated", func(t *testing.T) {
		m := mockupModel()
		m.State.Blockers = []string{"first blocker", "second blocker"}
		m.Phases[0].Flags = gsd.Flags{HumanCheckpoints: 3, VerificationFailures: 2}
		m.AddProblem(gsd.Problem{File: "a.md", Kind: gsd.KindUnreadable, Severity: gsd.SeverityHigh, Message: "one"})
		m.AddProblem(gsd.Problem{File: "b.md", Kind: gsd.KindVocabulary, Severity: gsd.SeverityLow, Message: "two"})
		m.AddProblem(gsd.Problem{File: "c.md", Kind: gsd.KindVocabulary, Severity: gsd.SeverityLow, Message: "three"})
		m.RecomputeTotals()

		got := renderRecap(t, m, Profile{Enabled: false})
		want := "Warming\n" +
			"  • blocker: first blocker\n" +
			"\n" +
			"  • blocker: second blocker\n" +
			"\n" +
			"  • verification: 2 gaps, 3 human checkpoints\n" +
			"\n" +
			"  • blocked UAT: 0\n" +
			"\n" +
			"  • parse problems: 3 (1 high, 0 medium, 2 low)\n"
		if !strings.Contains(got, want) {
			t.Errorf("the Warming body does not read:\n%s--- in ---\n%s", want, got)
		}
		// The body is the report's last section, so the absence of a trailing
		// blank is read off the whole output's tail.
		if strings.HasSuffix(got, "\n\n") {
			t.Errorf("the body ends with a trailing blank line:\n%q", got)
		}
		if strings.Contains(got, "• parse problems: none") {
			t.Errorf("problems are present but the line reads none:\n%s", got)
		}
	})

	t.Run("nothing to report", func(t *testing.T) {
		m := mockupModel()
		m.State.Blockers = nil

		got := renderRecap(t, m, Profile{Enabled: false})
		if strings.Contains(got, "• blocker:") {
			t.Errorf("a blocker entry appears with no blockers:\n%s", got)
		}
		if !strings.Contains(got, "  • parse problems: none\n") {
			t.Errorf("the clean line does not read none:\n%s", got)
		}
	})
}

// TestRecapTextLongNameNeverTruncated is the no-wrap, no-truncate guarantee:
// a phase name far wider than any plausible terminal is printed whole, on its
// own line, with the count intact after it.
func TestRecapTextLongNameNeverTruncated(t *testing.T) {
	longName := strings.Repeat("wide-name-", 24) // 240 runes
	m := gsd.Model{
		Phases: []gsd.Phase{{ID: "1", Num: "01", Name: longName}},
	}
	m.RecomputeTotals()

	got := renderRecap(t, m, Profile{Enabled: false})
	want := "  " + GlyphPending + " 01 " + longName + "  0 plans\n"
	if !strings.Contains(got, want) {
		t.Errorf("the long name is not printed whole on one line:\n%q", got)
	}
	if n := strings.Count(got, longName); n != 1 {
		t.Errorf("the long name appears %d times, want once", n)
	}
}

// TestRecapTextColourEquivalence is D-08 at the renderer: the coloured and the
// monochrome render of one model are byte-identical once the presenter's own
// SGR is stripped, the coloured output really did emit SGR (otherwise the
// equivalence would be vacuous), and the glyphs are present in both — a glyph
// delivered as an escape sequence would say nothing with colour off.
func TestRecapTextColourEquivalence(t *testing.T) {
	m := mockupModel()

	plain := renderRecap(t, m, Profile{Enabled: false})
	coloured := renderRecap(t, m, Profile{Enabled: true})

	if !sgrPattern.MatchString(coloured) {
		t.Fatal("the coloured render emitted no SGR: the equivalence assertion would be vacuous")
	}
	stripped := stripSGR(coloured)
	if stripped != plain {
		t.Errorf("colour changed the logical content:\nplain:    %q\nstripped: %q", plain, stripped)
	}
	if strings.Contains(stripped, "\x1b") {
		t.Errorf("an escape byte survived SGR stripping; only well-formed SGR may reach the terminal:\n%q", stripped)
	}
	for _, glyph := range []string{GlyphComplete, GlyphCurrent, GlyphPending} {
		if !strings.Contains(plain, glyph) {
			t.Errorf("glyph %q is missing from the monochrome render:\n%s", glyph, plain)
		}
		if !strings.Contains(coloured, glyph) {
			t.Errorf("glyph %q is missing from the coloured render:\n%s", glyph, coloured)
		}
	}
}

// recapFailWriter fails every write with one sentinel, so the error contract is
// asserted on identity rather than on message text.
type recapFailWriter struct{ err error }

func (w recapFailWriter) Write([]byte) (int, error) { return 0, w.err }

// TestRecapTextReturnsTheWriteError is the writer contract: the first write
// error is returned unshortened, not swallowed and not wrapped into a new one.
func TestRecapTextReturnsTheWriteError(t *testing.T) {
	sentinel := errors.New("writer is closed")
	err := WriteRecapText(recapFailWriter{err: sentinel}, mockupModel(), Profile{Enabled: false})
	if !errors.Is(err, sentinel) {
		t.Errorf("WriteRecapText error = %v, want %v", err, sentinel)
	}
}
