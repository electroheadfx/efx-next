package gsd

// Model is the whole recap model: one deterministic, sanitized read of a
// project's `.planning/` tree, assembled exactly once in this package (D-01).
//
// Every slice is built with make(...) of a known capacity and is never nil:
// `null` and `[]` are different JSON, and D-04 requires `problems` to be
// present even when there is nothing to report.
type Model struct {
	Project Project
	State   State
	Roadmap Roadmap
	Phases  []Phase
	Totals  Totals
	// Divergences is the project-level half of the D-09 rule: one entry per
	// STATE.md counter ratio that disagrees with the derived roll-up, in the
	// fixed order phases then plans. It is empty — never nil — when the sources
	// agree, so "no divergence" is published as [] rather than as null, and it
	// is settled by RecomputeTotals beside the totals it compares against.
	Divergences []Divergence
	Problems    []Problem
}

// Project is the discovered project identity. Root is the absolute working-tree
// root derived from the discovered git directory (D-10); this package never
// calls os.Getwd.
type Project struct {
	Root        string
	Milestone   string
	HasPlanning bool
	Layout      string
	// Torn records that the guarded read never saw an unchanged tree: the model
	// below is the last snapshot, published with a `torn` problem instead of an
	// error (D-05).
	Torn bool
	// Current and LastComplete are the derived position (D-01): the first phase
	// that is not complete in canonical order, and the last phase that is. Both
	// are nil when no phase satisfies them — see derivePosition — and both alias
	// elements of Phases, so a presenter compares them by pointer identity and
	// never re-runs the rule. They are derived, not declared: State carries
	// STATE.md's own claim beside them.
	Current      *Phase
	LastComplete *Phase
}

// Phase is one inventoried phase. A phase may be sourced from the ROADMAP (a
// bullet or a detail heading), from a phase directory on disk, or from both —
// the merge is keyed by the canonical token, so a phase is inventoried exactly
// once however many sources name it.
type Phase struct {
	// ID is the canonical token: the integer part and every decimal segment
	// stripped of leading zeros ("3", "2.1").
	ID string
	// Num is the token as one of the sources spelled it ("03" for a directory,
	// "3" for a heading). It is the display spelling, never a key.
	Num string
	// Slug is the directory's descriptive tail ("gsd-parser-headless"), empty
	// when no directory exists.
	Slug string
	// Name is the phase's display name, empty when no source carries one.
	Name string
	// Dir is the phase directory's base name, empty for a phase the ROADMAP
	// declares but no directory exists for. That absence is state, not damage:
	// it is published here rather than as a problem entry.
	Dir string
	// Milestone is the milestone label ("v0.1.0") when the phase was sourced
	// from a per-milestone directory or ROADMAP file.
	Milestone string
	// Status is the ROADMAP-declared state ("complete" for a ticked checkbox,
	// "planned" for an unticked one), empty when no bullet names the phase.
	Status string
	// Plans is the per-phase plan inventory; 03-02 deepens the element type in
	// place. PlanCount and SummaryCount are the same inventory's counts, kept
	// as fields so a consumer never has to re-reduce the slice.
	Plans        []Plan
	PlanCount    int
	SummaryCount int
	// DeclaredPlans and DeclaredComplete are what the ROADMAP *claims* about
	// this phase ("(3/3 plans)" in a bullet, the "Plans Complete" cell of the
	// Progress table). They are deliberately kept apart from PlanCount and
	// SummaryCount above, which are derived from artifacts on disk: the whole
	// point of the recap is that a claim and a derivation can disagree.
	DeclaredPlans    int
	DeclaredComplete int
	// Coverage is this phase's own plan-coverage figure, derived from the two
	// counts above by RecomputeTotals' single walk (D-12). It is the per-phase
	// half of the project percentage, and it is stored rather than recomputed so
	// no presenter ever divides.
	Coverage Coverage
	// Complete is the derived completion fact: at least one plan file was
	// recognised and every one of them has a countable summary (#2349). A phase
	// with no plan files is never vacuously complete.
	Complete bool
	// Divergences is this phase's D-09 list: the ROADMAP-declared claims that
	// disagree with the numbers the artifacts above yield — the declared counts
	// first, then the declared completion claim — each carrying both pairs. It is
	// empty, never nil, when the sources agree or when the ROADMAP declared no
	// counts at all, so "no divergence" marshals as [] and never null. It is
	// settled by RecomputeTotals in the same walk that writes Complete and
	// Coverage, and it never reads Status: see phaseDivergences.
	Divergences []Divergence
	// Unsummarized and OrphanSummaries are the two halves of a pairing that did
	// not join: plan files with no summary of their stem, and summaries with no
	// plan. Both are pre-execution or stray-artifact state, never damage, and
	// both carry the inventory spelling of the file they name.
	Unsummarized    []string
	OrphanSummaries []string
	// Detail-section display data, read verbatim from a `### Phase N:` section.
	// Empty strings mean the section or the line is absent — again state, not
	// damage.
	Goal             string
	Mode             string
	SuccessCriteria  []string
	RequirementsList []string
	// Verification is the phase's decoded VERIFICATION.md, nil when the
	// directory holds none — the normal pre-verification state, which is never a
	// problem entry.
	Verification *Verification
	// UAT is the phase's decoded UAT artifact, nil when the directory holds
	// none — the normal pre-testing state, which is never a problem entry.
	UAT *UAT
	// Flags is the phase's D-13 roll-up, derived once from the fields above and
	// the problems this phase's decode produced (phaseFlags). It is stored, not
	// recomputed by a presenter, so the number a KPI renders is the number the
	// model counted.
	Flags Flags
}

// UAT is one decoded UAT artifact: the frontmatter's own status and the
// per-item results preserved raw, each item carrying its name, its expected
// behaviour and the result the author wrote.
type UAT struct {
	// File is the artifact's inventory spelling: its base filename.
	File string
	// Status is the frontmatter's own `status` scalar, sanitized and stored
	// raw; 03-03's classifier fills StatusClass beside it.
	Status string
	// StatusClass is the classification derived from Status; empty means
	// unclassified.
	StatusClass string
	// Items is the decoded item list, never nil: an empty list marshals to [].
	Items []UATItem
}

// UATItem is one UAT test: what it is, what the author expected to observe, and
// the result exactly as written.
type UATItem struct {
	Name     string
	Expected string
	// Result is the result cell or field raw, sanitized. A bracket-annotated or
	// sentence-shaped result is preserved whole; 03-03's classifier fills
	// ResultClass beside it.
	Result string
	// ResultClass is the classification derived from Result; empty means
	// unclassified.
	ResultClass string
	// Notes carries the reporter's prose (a `reported`, `reason` or `notes`
	// field, or the table's notes column); empty when the artifact records none.
	Notes string
}

// Verification is one decoded VERIFICATION.md: the frontmatter's own status and
// score, an additive integer pair derived from a fraction-shaped score, and the
// report's truth list, merged from the document's list form and its verdict
// table.
type Verification struct {
	// File is the artifact's inventory spelling: its base filename.
	File string
	// Status is the frontmatter's own `status` scalar, sanitized. It is stored
	// raw and unclassified; 03-03's classifier fills StatusClass beside it.
	Status string
	// StatusClass is the classification derived from Status; empty means
	// unclassified.
	StatusClass string
	// Score is the frontmatter's `score` text preserved exactly as written. The
	// field is free text by nature, so the raw string is the published field and
	// ScoreNum/ScoreDen are an addition to it, never a re-serialisation of it.
	Score string
	// ScoreNum and ScoreDen are the best-effort integers: non-nil only when the
	// score text begins with an `N/M` fraction. A nil pair is a free-text score,
	// not damage.
	ScoreNum *int
	ScoreDen *int
	// Truths is the report's truth list, never nil: an empty list marshals to [].
	Truths []VerificationTruth
	// Unread records that the frontmatter could not be decoded: the file keeps
	// its identity, but the fields above are unavailable and the model says so
	// rather than publishing an empty decode as truth.
	Unread bool
}

// VerificationTruth is one truth of a verification report: its text and the
// verdict cell exactly as written.
type VerificationTruth struct {
	// Text is the truth's text: the document's list item when it has one, the
	// table's truth column otherwise.
	Text string
	// Verdict is the verdict cell raw, sanitized. Like Status it is stored
	// unclassified; 03-03's classifier fills VerdictClass beside it.
	Verdict string
	// VerdictClass is the classification derived from Verdict; empty means
	// unclassified.
	VerdictClass string
}

// Plan is one plan artifact, decoded from its frontmatter and joined to the
// summary it pairs with. This line is the authoritative declaration of the
// element-type name: 03-02 adds fields to this struct in place and 03-05
// consumes []Plan unchanged. No plan may introduce a second element type, and
// none may spell Phase.Plans any other way.
type Plan struct {
	// ID is the plan's own identifier ("01-01"), the filename stem.
	ID string
	// File is the plan artifact's inventory spelling: its base filename, or
	// `plans/<name>` when it was read from the phase's nested directory.
	File string
	// Wave is a pointer so "absent in the source" stays distinguishable from
	// "present and zero".
	Wave *int
	// Autonomous is a pointer for the same reason: absent is not false.
	Autonomous *bool
	// DependsOn and Requirements are the frontmatter's declared graph edges and
	// requirement ids, always present (possibly empty).
	DependsOn    []string
	Requirements []string
	// Type is the frontmatter's `type` scalar, empty when absent.
	Type string
	// GapClosure is the `gap_closure` flag; absent reads false.
	GapClosure bool
	// Status is the plan's derived state — complete, planned, superseded or
	// halted — resolved against the summary it pairs with.
	Status string
	// MustHaves is the plan's declared must-have set, decoded from both
	// frontmatter shapes.
	MustHaves MustHaves
	// Summary is the summary this plan pairs with by canonical stem, nil when
	// no summary file of that stem exists anywhere in the phase.
	Summary *Summary
	// SummaryCounted is the counting half of that pairing, published on the
	// plan at the same spot the count is made: true when this plan takes part
	// in Phase.SummaryCount's numerator. It is deliberately not "Summary !=
	// nil": a plan whose only paired summary is `blocked` still carries it (a
	// nil Summary is exactly and only "no summary file anywhere") while
	// counting as unsummarized. A consumer that renders a plan's coverage
	// contribution reads this field rather than re-deriving the countability
	// rule (D-12).
	SummaryCounted bool
}

// MustHaves is a plan's declared must-have set. Every list is always non-nil;
// the frontmatter may simply declare none.
type MustHaves struct {
	Truths       []string
	Artifacts    []MustHaveItem
	KeyLinks     []MustHaveItem
	Prohibitions []string
}

// MustHaveItem is one artifact or key-link entry. The producer's maps carry
// different keys per list, so the fields are a union: Path and Provides are the
// common spelling (`path` for artifacts, `provides` for key links; a string
// item keeps its text in Path), From/To/Via are the key-link's endpoints, and
// Raw preserves any key this model does not name so no declaration is lost.
type MustHaveItem struct {
	Path     string
	Provides string
	From     string
	To       string
	Via      string
	Raw      string
}

// Summary is one SUMMARY artifact, decoded from its frontmatter at the full V9
// shape: a summary is decoded once, at its richest, and never re-narrowed.
type Summary struct {
	// ID is the summary's own identifier (its filename stem).
	ID string
	// File is the summary artifact's inventory spelling, `plans/`-prefixed when
	// nested.
	File string
	// Status is the frontmatter's own `status` scalar, sanitized.
	Status string
	// StatusClass is the classification derived from Status (03-03 fills it);
	// empty means unclassified.
	StatusClass string
	// Coverage is the plan-coverage list: what the summary claims it covered,
	// with its per-item verification and human-judgment records.
	Coverage []SummaryCoverage
	// Actuals is the measured cost the summary reports, kept as raw strings.
	Actuals SummaryActuals
	// KeyFiles are the files the summary says it created and modified.
	KeyFiles SummaryKeyFiles
	// RequirementsCompleted lists the requirement ids the summary closed.
	RequirementsCompleted []string
	// Unread records that the summary's frontmatter could not be decoded: the
	// file keeps its identity and pairing, but every field above is unavailable
	// and the model says so rather than publishing an empty decode as truth.
	Unread bool
}

// SummaryCoverage is one coverage entry.
type SummaryCoverage struct {
	ID          string
	Description string
	Requirement string
	// Verification is the entry's verification records; empty means the entry
	// declares none.
	Verification []SummaryVerification
	// HumanJudgment is a pointer so "absent" stays distinguishable from "false".
	HumanJudgment *bool
	Rationale     string
}

// SummaryVerification is one verification record inside a coverage entry.
type SummaryVerification struct {
	Kind   string
	Ref    string
	Status string
}

// SummaryActuals is the summary's actuals block. Like RawProgress the values
// are kept as raw strings: they are numbers in the artifact and identifiers of
// nothing.
type SummaryActuals struct {
	Tokens  string
	Tasks   string
	Commits string
}

// SummaryKeyFiles is the summary's key-files block.
type SummaryKeyFiles struct {
	Created  []string
	Modified []string
}

// State is the D-03 extract of STATE.md: the frontmatter's identity and status
// scalars plus exactly four body extracts. Performance Metrics, Accumulated
// Context and the per-plan metrics tables are deliberately not read.
type State struct {
	Status       string
	CurrentPhase string
	StoppedAt    string
	LastUpdated  string
	Position     Position
	Blockers     []string
	PendingTodos []string
	ResumeFile   string
	Progress     RawProgress
	// DeclaredProgress is RawProgress parsed: the same four counters, each
	// carrying its present/readable distinction. It is filled exactly once per
	// parse by parseDeclaredProgress, beside the raw strings rather than in
	// place of them, and it is what the divergence rule compares against.
	DeclaredProgress DeclaredProgress
}

// Position is the Current Position block's four lines, kept as display data:
// the artifact's own claim about where the project is, published beside the
// derived answer rather than substituted for it.
type Position struct {
	Phase        string
	Plan         string
	Status       string
	LastActivity string
}

// RawProgress carries STATE.md's progress counters as raw strings. They are
// numbers in the artifact and identifiers of nothing: re-reading them as
// text preserves "02" and "1.0" and leaves the interpretation to the consumer.
type RawProgress struct {
	TotalPhases     string
	CompletedPhases string
	TotalPlans      string
	CompletedPlans  string
}

// Roadmap is the ROADMAP scan's own output. PhaseIDs is the sorted canonical
// inventory as the ROADMAP alone declares it; Milestones lists the
// per-milestone ROADMAP files found beside it.
type Roadmap struct {
	Layout     string
	PhaseIDs   []string
	Milestones []MilestoneRef
}

// MilestoneRef names one per-milestone ROADMAP file.
type MilestoneRef struct {
	Label string
	File  string
}

// Totals is the project-wide roll-up, derived once from the inventory.
type Totals struct {
	Phases int
	// CompletePhases counts the phases whose Complete flag is set: the derived
	// numerator of KPI-01's `phases N/M` line. It is accumulated in the same
	// pass as Plans and Summaries, so no presenter ever counts complete phases
	// itself (D-12).
	CompletePhases int
	Plans          int
	Summaries      int
	// Coverage is the project-level plan-coverage figure, derived from the two
	// counts on either side of it in the same pass that accumulates them: one
	// derivation, published whole, so the percentage on a screen and the
	// fraction in parentheses cannot come from two divisions.
	Coverage Coverage
	Problems int
	// ProblemsLow, ProblemsMedium and ProblemsHigh are the same problem list
	// counted by severity, so the D-06 ladder is readable at the top of the
	// envelope rather than only by reducing the list. They always add up to
	// Problems.
	ProblemsLow    int
	ProblemsMedium int
	ProblemsHigh   int
	// Flags is the project-wide D-13 roll-up: the field-wise sum of the phases'
	// own Flags (projectFlags), never a second derivation over the artifacts.
	Flags Flags
}

// RecomputeTotals derives the roll-up from the inventory and the problem list
// and returns it. It is a pure function of the model's own fields, so a caller
// that mutates the inventory re-derives rather than patches.
//
// It is also where the derived metrics settle: each phase's coverage figure and
// divergence list, and the project's coverage and divergence list, are computed
// in the same single walk that accumulates the counts, so there is no second
// pass over the phases and no presenter ever runs a rule (D-12). The
// declared-counter *parse* is deliberately not here — RecomputeTotals runs twice
// on the torn path and AddProblem does not deduplicate, so the parse lives in
// parseTree.
func (m *Model) RecomputeTotals() {
	t := Totals{
		Phases:   len(m.Phases),
		Problems: len(m.Problems),
	}
	t.ProblemsLow, t.ProblemsMedium, t.ProblemsHigh = severityCounts(m.Problems)
	t.Flags = projectFlags(m.Phases)
	// The walk is an index loop rather than a range over values: the per-phase
	// coverage figure and divergence list are written back onto the phase here,
	// and a value copy would publish nothing.
	for i := range m.Phases {
		p := &m.Phases[i]
		t.Plans += p.PlanCount
		t.Summaries += p.SummaryCount
		if p.Complete {
			t.CompletePhases++
		}
		p.Coverage = coverageOf(p.PlanCount, p.SummaryCount)
		p.Divergences = phaseDivergences(*p)
	}
	t.Coverage = coverageOf(t.Plans, t.Summaries)
	m.Totals = t
	m.Divergences = projectDivergences(m.State.DeclaredProgress, t)
}
