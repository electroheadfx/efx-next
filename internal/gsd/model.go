package gsd

// Model is the whole recap model: one deterministic, sanitized read of a
// project's `.planning/` tree, assembled exactly once in this package (D-01).
//
// Every slice is built with make(...) of a known capacity and is never nil:
// `null` and `[]` are different JSON, and D-04 requires `problems` to be
// present even when there is nothing to report.
type Model struct {
	Project  Project
	State    State
	Roadmap  Roadmap
	Phases   []Phase
	Totals   Totals
	Problems []Problem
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
	// Detail-section display data, read verbatim from a `### Phase N:` section.
	// Empty strings mean the section or the line is absent — again state, not
	// damage.
	Goal             string
	Mode             string
	SuccessCriteria  []string
	RequirementsList []string
}

// Plan is one plan artifact. The declaration here is deliberately thin — the
// id, the wave, the autonomous flag and the artifact filename — and this line
// is the authoritative declaration of the element-type name: 03-02 adds fields
// to this struct in place and 03-05 consumes []Plan unchanged. No plan may
// introduce a second element type, and none may spell Phase.Plans any other
// way.
type Plan struct {
	// ID is the plan's own identifier ("01-01").
	ID string
	// File is the plan artifact's base filename.
	File string
	// Wave is a pointer so "absent in the source" stays distinguishable from
	// "present and zero".
	Wave *int
	// Autonomous is a pointer for the same reason: absent is not false.
	Autonomous *bool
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
	Phases    int
	Plans     int
	Summaries int
	Problems  int
}

// RecomputeTotals derives the roll-up from the inventory and the problem list
// and returns it. It is a pure function of the model's own fields, so a caller
// that mutates the inventory re-derives rather than patches.
func (m *Model) RecomputeTotals() {
	t := Totals{
		Phases:   len(m.Phases),
		Problems: len(m.Problems),
	}
	for _, p := range m.Phases {
		t.Plans += p.PlanCount
		t.Summaries += p.SummaryCount
	}
	m.Totals = t
}
