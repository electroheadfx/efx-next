// This file is the phase's metrics tier: the coverage figure, the divergence
// rule and the declared-counter parse. Every value here is a derivation over
// facts the model already collected — the plans, the summaries, the counts the
// ROADMAP declared and the counters STATE.md wrote — and never a re-read of a
// file, so a rendered number and a counted artifact can never come from two
// decodes (D-12).
//
// Its shape is the same tier-level pattern flags.go takes: pure, total,
// deterministic, documented for whether it copies or aliases, and settled once
// inside RecomputeTotals' single walk over the phases. Divergences are the
// point of the phase (D-09): a declared claim and an artifact derivation are
// kept beside each other, the derived value is always the published figure, and
// a divergence exists only while the two sides actually differ.
package gsd

import (
	"strconv"
	"strings"
)

// Coverage is one coverage figure: the two halves — plans and the summaries
// that pair with them — plus the percentage derived from them. The percentage
// is stored rather than recomputed, because a presenter that divided would be
// the second place the boundary rule lives (D-12).
type Coverage struct {
	Plans     int
	Summaries int
	// Percent is the summary-over-plan ratio as a whole number, floored.
	Percent int
}

// coverageOf derives a coverage figure from the two halves.
//
// The percentage floors, so the figure can never claim more coverage than the
// artifacts support: 15 of 16 plans is 93, never 94. A project or phase with no
// plans publishes 100 over `(0/0 plans)` by construction — the zero-plan answer
// is part of the derivation rather than a guard every caller has to remember,
// which is what keeps a division by zero off every code path.
func coverageOf(plans, summaries int) Coverage {
	c := Coverage{Plans: plans, Summaries: summaries}
	if plans <= 0 {
		c.Percent = 100
		return c
	}
	c.Percent = summaries * 100 / plans
	return c
}

// The two questions a divergence answers. A kind is the *class* of
// disagreement, never a rendering: the annotation D-09 paints is built from the
// pairs, not from these strings.
const (
	// DivergenceCounts is a declared count pair — "N/M plans" in a ROADMAP
	// bullet or the Progress table's cell — that disagrees with the counts the
	// artifacts on disk yield.
	DivergenceCounts = "counts"
	// DivergenceCompletion is a declared completion claim that disagrees with
	// the derived Complete fact.
	DivergenceCompletion = "completion"
)

// The declaring sources, spelled the way every other path this package reports
// is spelled: relative to the project root, never absolute (T-02-04's rule).
const (
	sourceStateFile   = relPlanning + "/" + stateFile
	sourceRoadmapFile = relPlanning + "/ROADMAP.md"
)

// Divergence is one disagreement between a derived figure and a declared one.
// It carries both halves of both ratios, because the annotation a consumer
// renders names the declared pair beside the figure it contradicts.
//
// It is a value, never a pointer, and it aliases nothing: the slices it is
// collected into are built with make and are empty rather than nil when the
// sources agree, so "no divergence" marshals as `[]` and never `null`.
type Divergence struct {
	// Kind is which question the two sides disagree about: DivergenceCounts or
	// DivergenceCompletion.
	Kind string
	// Subject names what the pair is about — "phases" or "plans" at the project
	// level, the phase's own token at the phase level.
	Subject string
	// Source names the artifact the declared side was written in.
	Source string
	// DerivedDone/DerivedTotal are the artifact-derived pair: the published
	// figure, and the numerator/denominator a reader compares against.
	DerivedDone  int
	DerivedTotal int
	// DeclaredDone/DeclaredTotal are the pair as the artifact declared it.
	DeclaredDone  int
	DeclaredTotal int
}

// DeclaredCounter is one counter read from STATE.md: whether the artifact wrote
// one at all, whether it read as an integer, and the integer it read as.
//
// The zero value is "absent", which is a state and not damage — an artifact
// that declares no counters is not a broken one. Present-but-unreadable is the
// drift state: a real value that is not a number, reported once and never
// silently read as zero, because zero would manufacture a divergence the
// artifacts do not contain.
type DeclaredCounter struct {
	Present  bool
	Readable bool
	Value    int
}

// usable reports whether the counter can be compared: it was written and it
// read as a number.
func (c DeclaredCounter) usable() bool { return c.Present && c.Readable }

// DeclaredProgress is STATE.md's four declared counters, each parsed exactly
// once from the raw strings RawProgress preserves. The raw strings stay raw and
// stay published beside this: this is the interpretation, theirs is the text.
type DeclaredProgress struct {
	TotalPhases     DeclaredCounter
	CompletedPhases DeclaredCounter
	TotalPlans      DeclaredCounter
	CompletedPlans  DeclaredCounter
}

// parseDeclaredCounter parses one raw counter into its three-valued answer. The
// rule is exactly strconv.Atoi's own: anything that is not an integer —
// including a number larger than the platform integer, which overflows — is
// present but unreadable.
func parseDeclaredCounter(raw string) DeclaredCounter {
	text := strings.TrimSpace(raw)
	if text == "" {
		return DeclaredCounter{}
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		return DeclaredCounter{Present: true}
	}
	return DeclaredCounter{Present: true, Readable: true, Value: n}
}

// parseDeclaredProgress parses STATE.md's four counters and reports the drift
// they carry: exactly one low-severity problem per present counter that does
// not read as an integer, naming the counter and the file it came from.
//
// It is called exactly once per parse — from parseTree in gsd.go, never from
// RecomputeTotals — because RecomputeTotals runs twice on the torn path and
// AddProblem does not deduplicate, so a parse placed there would attach the
// same problem twice to a torn tree and the ladder would count it as two.
//
// path is the artifact's absolute path; the problem is reported relative to the
// project root like every other problem in this package.
func parseDeclaredProgress(state State, path string) (DeclaredProgress, []Problem) {
	raw := state.Progress
	out := DeclaredProgress{
		TotalPhases:     parseDeclaredCounter(raw.TotalPhases),
		CompletedPhases: parseDeclaredCounter(raw.CompletedPhases),
		TotalPlans:      parseDeclaredCounter(raw.TotalPlans),
		CompletedPlans:  parseDeclaredCounter(raw.CompletedPlans),
	}

	problems := make([]Problem, 0, 4)
	for _, c := range []struct {
		field  string
		raw    string
		parsed DeclaredCounter
	}{
		{"total_phases", raw.TotalPhases, out.TotalPhases},
		{"completed_phases", raw.CompletedPhases, out.CompletedPhases},
		{"total_plans", raw.TotalPlans, out.TotalPlans},
		{"completed_plans", raw.CompletedPlans, out.CompletedPlans},
	} {
		if c.parsed.Present && !c.parsed.Readable {
			problems = append(problems, vocabularyProblem(path, c.field, c.raw))
		}
	}
	return out, problems
}

// declaredRatio reads a declared done/total pair, reporting ok only when both
// counters are usable. One counter without the other is an incomplete claim:
// there is no declared pair to compare, so the pair is unclassified — no
// divergence and no problem.
func declaredRatio(done, total DeclaredCounter) (doneValue, totalValue int, ok bool) {
	if !done.usable() || !total.usable() {
		return 0, 0, false
	}
	return done.Value, total.Value, true
}

// newDivergence builds one divergence, reporting ok false when the two sides
// agree. It is the single place the rule "a divergence exists only while the
// sources differ" is implemented, so the structural guarantee — an agreeing
// pair is not in the slice at all — cannot drift between the call sites.
func newDivergence(kind, subject, source string, derivedDone, derivedTotal, declaredDone, declaredTotal int) (Divergence, bool) {
	if derivedDone == declaredDone && derivedTotal == declaredTotal {
		return Divergence{}, false
	}
	return Divergence{
		Kind:          kind,
		Subject:       subject,
		Source:        source,
		DerivedDone:   derivedDone,
		DerivedTotal:  derivedTotal,
		DeclaredDone:  declaredDone,
		DeclaredTotal: declaredTotal,
	}, true
}

// phaseDivergences compares one phase's ROADMAP-declared claims against the
// numbers its artifacts yield, in this order: the declared plan counts against
// the artifact-derived counts, then the declared completion claim against the
// derived Complete fact. The returned slice is always non-nil: an agreeing
// phase and a phase the ROADMAP declares nothing about both publish [].
//
// Phase.Status is deliberately not read. The merge lets a display field sourced
// from the ROADMAP outrank the one an artifact produced, so Status is not a
// derivation of the state on disk; a rule built on it would dress a declared
// value up as a derived one and report a disagreement between two claims. The
// completion question is therefore answered from the counts: the ROADMAP claims
// a phase is complete when its declared complete count equals its declared plan
// count.
//
// The declared side exists only while the ROADMAP declared a plan count —
// DeclaredPlans > 0 is that flag, the same zero-is-absence spelling mergeInventory
// uses. A phase with no declared side is unclassified: no divergence to publish
// and no problem to raise, never a fabricated zero-versus-zero pair.
func phaseDivergences(p Phase) []Divergence {
	out := make([]Divergence, 0, 2)
	if p.DeclaredPlans <= 0 {
		return out
	}

	// The counts question: the pair the artifacts yield is (summaries, plans),
	// the same spelling the project-level rule gives the plan ratio.
	if d, differs := newDivergence(DivergenceCounts, p.ID, sourceRoadmapFile,
		p.SummaryCount, p.PlanCount, p.DeclaredComplete, p.DeclaredPlans); differs {
		out = append(out, d)
	}

	// The completion question. Both sides are booleans, so each is spelled as a
	// count over the one answer that exists: derived 1/1 against declared 0/1
	// reads "the artifacts say complete, the claim does not", and the reverse.
	derived, declared := 0, 0
	if p.Complete {
		derived = 1
	}
	if p.DeclaredComplete == p.DeclaredPlans {
		declared = 1
	}
	if d, differs := newDivergence(DivergenceCompletion, p.ID, sourceRoadmapFile,
		derived, 1, declared, 1); differs {
		out = append(out, d)
	}
	return out
}

// projectDivergences compares STATE.md's declared counters against the derived
// roll-up: one divergence per ratio whose two sides differ, in the fixed order
// phases then plans.
//
// The derived side is the artifact-derived figure — CompletePhases for the
// phase ratio, Summaries for the plan ratio — and never the declared number
// wearing a derived name (D-09). An absent or unreadable counter contributes no
// divergence at all: absence is unclassified, and a counter that did not read
// as a number has already been reported as one vocabulary problem rather than
// being defaulted to zero.
//
// The returned slice is always non-nil.
func projectDivergences(declared DeclaredProgress, t Totals) []Divergence {
	out := make([]Divergence, 0, 2)

	if done, total, ok := declaredRatio(declared.CompletedPhases, declared.TotalPhases); ok {
		if d, differs := newDivergence(DivergenceCounts, "phases", sourceStateFile,
			t.CompletePhases, t.Phases, done, total); differs {
			out = append(out, d)
		}
	}
	if done, total, ok := declaredRatio(declared.CompletedPlans, declared.TotalPlans); ok {
		if d, differs := newDivergence(DivergenceCounts, "plans", sourceStateFile,
			t.Summaries, t.Plans, done, total); differs {
			out = append(out, d)
		}
	}
	return out
}
