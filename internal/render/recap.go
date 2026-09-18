package render

import (
	"encoding/json"
	"io"

	"github.com/electroheadfx/efx-next/internal/gsd"
)

// recapSchemaVersion is the published `efx-next recap --json` contract's own
// version. It is deliberately NOT derived from and never shared with
// SchemaVersion: the two envelopes are separate contracts that will evolve
// independently, and a shared constant would force a bump of one to be a bump
// of the other.
const recapSchemaVersion = 1

// The envelope's element types are lowerCamel-keyed mirrors of the gsd model.
// They are separate types rather than JSON-tagged model structs so the domain
// package never carries a presentation concern, and so a field rename in the
// domain is a compile error here rather than a silent contract change on the
// wire.
type jsonRecapProject struct {
	Root        string `json:"root"`
	Milestone   string `json:"milestone"`
	HasPlanning bool   `json:"hasPlanning"`
	Layout      string `json:"layout"`
	Torn        bool   `json:"torn"`
}

type jsonRecapPosition struct {
	Phase        string `json:"phase"`
	Plan         string `json:"plan"`
	Status       string `json:"status"`
	LastActivity string `json:"lastActivity"`
}

type jsonRecapProgress struct {
	TotalPhases     string `json:"totalPhases"`
	CompletedPhases string `json:"completedPhases"`
	TotalPlans      string `json:"totalPlans"`
	CompletedPlans  string `json:"completedPlans"`
}

type jsonRecapState struct {
	Status       string            `json:"status"`
	CurrentPhase string            `json:"currentPhase"`
	StoppedAt    string            `json:"stoppedAt"`
	LastUpdated  string            `json:"lastUpdated"`
	Position     jsonRecapPosition `json:"position"`
	Blockers     []string          `json:"blockers"`
	PendingTodos []string          `json:"pendingTodos"`
	ResumeFile   string            `json:"resumeFile"`
	Progress     jsonRecapProgress `json:"progress"`
}

type jsonRecapMilestone struct {
	Label string `json:"label"`
	File  string `json:"file"`
}

type jsonRecapRoadmap struct {
	Layout     string               `json:"layout"`
	PhaseIDs   []string             `json:"phaseIds"`
	Milestones []jsonRecapMilestone `json:"milestones"`
}

type jsonRecapPlan struct {
	ID           string             `json:"id"`
	File         string             `json:"file"`
	Wave         *int               `json:"wave"`
	DependsOn    []string           `json:"dependsOn"`
	Autonomous   *bool              `json:"autonomous"`
	Requirements []string           `json:"requirements"`
	Type         string             `json:"type"`
	GapClosure   bool               `json:"gapClosure"`
	Status       string             `json:"status"`
	MustHaves    jsonRecapMustHaves `json:"mustHaves"`
	Summary      *jsonRecapSummary  `json:"summary"`
}

// jsonRecapMustHaves is the plan's declared must-have set, projected whole: its
// four lists are always present, an empty one marshalling `[]`.
type jsonRecapMustHaves struct {
	Truths       []string                `json:"truths"`
	Artifacts    []jsonRecapMustHaveItem `json:"artifacts"`
	KeyLinks     []jsonRecapMustHaveItem `json:"keyLinks"`
	Prohibitions []string                `json:"prohibitions"`
}

// jsonRecapMustHaveItem projects one artifact or key-link item. Every field is
// emitted (empty string when unset) rather than omitted, because the way a
// consumer tells a string-shaped item from a map item missing a key is by
// reading Raw against the structured fields — an omitted key would erase that.
type jsonRecapMustHaveItem struct {
	Path     string `json:"path"`
	Provides string `json:"provides"`
	From     string `json:"from"`
	To       string `json:"to"`
	Via      string `json:"via"`
	Raw      string `json:"raw"`
}

// jsonRecapSummary is the summary a plan pairs with. StatusClass is published
// exactly as it stands on the model even while it is empty: 03-03 fills it by
// classification, and the key existing from this commit is what makes that an
// additive change rather than a new field.
type jsonRecapSummary struct {
	File                  string                     `json:"file"`
	ID                    string                     `json:"id"`
	Status                string                     `json:"status"`
	StatusClass           string                     `json:"statusClass"`
	Coverage              []jsonRecapSummaryCoverage `json:"coverage"`
	Actuals               jsonRecapSummaryActuals    `json:"actuals"`
	KeyFiles              jsonRecapSummaryKeyFiles   `json:"keyFiles"`
	RequirementsCompleted []string                   `json:"requirementsCompleted"`
	Unread                bool                       `json:"unread"`
}

type jsonRecapSummaryCoverage struct {
	ID            string                         `json:"id"`
	Description   string                         `json:"description"`
	Requirement   string                         `json:"requirement"`
	Verification  []jsonRecapSummaryVerification `json:"verification"`
	HumanJudgment *bool                          `json:"humanJudgment"`
	Rationale     string                         `json:"rationale"`
}

type jsonRecapSummaryVerification struct {
	Kind   string `json:"kind"`
	Ref    string `json:"ref"`
	Status string `json:"status"`
}

type jsonRecapSummaryActuals struct {
	Tokens  string `json:"tokens"`
	Tasks   string `json:"tasks"`
	Commits string `json:"commits"`
}

type jsonRecapSummaryKeyFiles struct {
	Created  []string `json:"created"`
	Modified []string `json:"modified"`
}

// jsonRecapFlags is the D-13 roll-up at the wire: four plain integers, each
// read off the model's own Flags and never recomputed here. It is a value type
// rather than a pointer, so an entity with nothing to count still marshals the
// four zeroes rather than `null` — "nothing was counted" and "no key" are
// different answers to a consumer.
type jsonRecapFlags struct {
	HumanCheckpoints     int `json:"humanCheckpoints"`
	VerificationFailures int `json:"verificationFailures"`
	BlockedUAT           int `json:"blockedUat"`
	UnknownValues        int `json:"unknownValues"`
}

// jsonRecapCoverage is the plan-coverage figure at the wire: the two halves and
// the percentage, all three read off the model's own Coverage and never divided
// here. It is a value type rather than a pointer, so an entity with no plans
// still marshals the three numbers — the zero-plan figure is 100 over `(0/0)`,
// which is an answer, not an absence.
type jsonRecapCoverage struct {
	Plans     int `json:"plans"`
	Summaries int `json:"summaries"`
	Percent   int `json:"percent"`
}

// jsonRecapDivergence is one D-09 disagreement at the wire: which question, the
// subject, the artifact the declared side was written in, and both pairs. All
// four numbers are published, because the annotation a consumer renders names
// the declared pair beside the figure it contradicts.
type jsonRecapDivergence struct {
	Kind          string `json:"kind"`
	Subject       string `json:"subject"`
	Source        string `json:"source"`
	DerivedDone   int    `json:"derivedDone"`
	DerivedTotal  int    `json:"derivedTotal"`
	DeclaredDone  int    `json:"declaredDone"`
	DeclaredTotal int    `json:"declaredTotal"`
}

type jsonRecapPhase struct {
	ID               string            `json:"id"`
	Num              string            `json:"num"`
	Slug             string            `json:"slug"`
	Name             string            `json:"name"`
	Dir              string            `json:"dir"`
	Milestone        string            `json:"milestone"`
	Status           string            `json:"status"`
	Goal             string            `json:"goal"`
	Mode             string            `json:"mode"`
	Plans            []jsonRecapPlan   `json:"plans"`
	PlanCount        int               `json:"planCount"`
	SummaryCount     int               `json:"summaryCount"`
	DeclaredPlans    int               `json:"declaredPlans"`
	DeclaredComplete int               `json:"declaredComplete"`
	Coverage         jsonRecapCoverage `json:"coverage"`
	// Divergences is the phase's D-09 list: present always, empty rather than
	// null when the sources agree or the ROADMAP declared nothing.
	Divergences     []jsonRecapDivergence  `json:"divergences"`
	Requirements    []string               `json:"requirements"`
	SuccessCriteria []string               `json:"successCriteria"`
	Verification    *jsonRecapVerification `json:"verification"`
	UAT             *jsonRecapUAT          `json:"uat"`
	Flags           jsonRecapFlags         `json:"flags"`
}

// jsonRecapUAT is the phase's decoded UAT artifact. Like the verification
// pointer it is nil for "no UAT file in this phase directory", which marshals
// `null` and is never flattened into an empty object.
type jsonRecapUAT struct {
	Status      string             `json:"status"`
	StatusClass string             `json:"statusClass"`
	Items       []jsonRecapUATItem `json:"items"`
}

// jsonRecapUATItem is one UAT item: its name, its expected behaviour, the
// result raw and the classification derived from it, plus the reporter's prose.
type jsonRecapUATItem struct {
	Name        string `json:"name"`
	Expected    string `json:"expected"`
	Result      string `json:"result"`
	ResultClass string `json:"resultClass"`
	Notes       string `json:"notes"`
}

// jsonRecapVerification is the phase's decoded VERIFICATION.md. The pointer in
// jsonRecapPhase is the published "no verification artifact" spelling: a nil
// value marshals `null` and is never flattened into an empty object, because
// "not verified yet" and "verified with nothing to report" are different states.
type jsonRecapVerification struct {
	Status      string                       `json:"status"`
	StatusClass string                       `json:"statusClass"`
	Score       string                       `json:"score"`
	ScoreNum    *int                         `json:"scoreNum"`
	ScoreDen    *int                         `json:"scoreDen"`
	Truths      []jsonRecapVerificationTruth `json:"truths"`
}

// jsonRecapVerificationTruth is one truth row: the text, the verdict cell raw,
// and the classification derived from it.
type jsonRecapVerificationTruth struct {
	Text         string `json:"text"`
	Verdict      string `json:"verdict"`
	VerdictClass string `json:"verdictClass"`
}

type jsonRecapTotals struct {
	Phases int `json:"phases"`
	// CompletePhases is the derived numerator of the `phases N/M` line, so the
	// envelope can publish the same figure the screen does rather than leaving a
	// consumer to recount the phase list.
	CompletePhases int `json:"completePhases"`
	Plans          int `json:"plans"`
	Summaries      int `json:"summaries"`
	// Coverage is the project-level plan-coverage figure, settled in
	// internal/gsd beside the counts it derives from.
	Coverage jsonRecapCoverage `json:"coverage"`
	Problems int               `json:"problems"`
	// The three severity counters make the D-06 ladder readable without
	// reducing the problem list, and they always add up to `problems`.
	ProblemsLow    int            `json:"problemsLow"`
	ProblemsMedium int            `json:"problemsMedium"`
	ProblemsHigh   int            `json:"problemsHigh"`
	Flags          jsonRecapFlags `json:"flags"`
}

type jsonRecapProblem struct {
	File     string `json:"file"`
	Kind     string `json:"kind"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type recapEnvelope struct {
	SchemaVersion int              `json:"schemaVersion"`
	Project       jsonRecapProject `json:"project"`
	State         jsonRecapState   `json:"state"`
	Roadmap       jsonRecapRoadmap `json:"roadmap"`
	Phases        []jsonRecapPhase `json:"phases"`
	Totals        jsonRecapTotals  `json:"totals"`
	// Divergences is the project-level D-09 list: empty rather than null when
	// the declared counters and the artifacts agree.
	Divergences []jsonRecapDivergence `json:"divergences"`
	Problems    []jsonRecapProblem    `json:"problems"`
}

// WriteRecapEnvelope writes one JSON envelope object: schemaVersion, project,
// state, roadmap, phases, totals, divergences and problems.
//
// encoding/json does the escaping — hand-rolled JSON is how injection bugs ship
// — with SetEscapeHTML(false), so hostile-but-legal artifact text stays
// readable while the parse-boundary sanitizer keeps it inert.
//
// Every slice is constructed with make(...) of the model's length: a nil Go
// slice marshals to null, which would break consumers expecting [] and would
// violate D-04's always-present `problems`.
func WriteRecapEnvelope(w io.Writer, m gsd.Model) error {
	out := recapEnvelope{
		SchemaVersion: recapSchemaVersion,
		Project: jsonRecapProject{
			Root:        m.Project.Root,
			Milestone:   m.Project.Milestone,
			HasPlanning: m.Project.HasPlanning,
			Layout:      m.Project.Layout,
			Torn:        m.Project.Torn,
		},
		State: jsonRecapState{
			Status:       m.State.Status,
			CurrentPhase: m.State.CurrentPhase,
			StoppedAt:    m.State.StoppedAt,
			LastUpdated:  m.State.LastUpdated,
			Position: jsonRecapPosition{
				Phase:        m.State.Position.Phase,
				Plan:         m.State.Position.Plan,
				Status:       m.State.Position.Status,
				LastActivity: m.State.Position.LastActivity,
			},
			Blockers:     nonNil(m.State.Blockers),
			PendingTodos: nonNil(m.State.PendingTodos),
			ResumeFile:   m.State.ResumeFile,
			Progress: jsonRecapProgress{
				TotalPhases:     m.State.Progress.TotalPhases,
				CompletedPhases: m.State.Progress.CompletedPhases,
				TotalPlans:      m.State.Progress.TotalPlans,
				CompletedPlans:  m.State.Progress.CompletedPlans,
			},
		},
		Roadmap: jsonRecapRoadmap{
			Layout:     m.Roadmap.Layout,
			PhaseIDs:   nonNil(m.Roadmap.PhaseIDs),
			Milestones: make([]jsonRecapMilestone, 0, len(m.Roadmap.Milestones)),
		},
		Phases: make([]jsonRecapPhase, 0, len(m.Phases)),
		Totals: jsonRecapTotals{
			Phases:         m.Totals.Phases,
			CompletePhases: m.Totals.CompletePhases,
			Plans:          m.Totals.Plans,
			Summaries:      m.Totals.Summaries,
			Coverage:       recapCoverage(m.Totals.Coverage),
			Problems:       m.Totals.Problems,
			ProblemsLow:    m.Totals.ProblemsLow,
			ProblemsMedium: m.Totals.ProblemsMedium,
			ProblemsHigh:   m.Totals.ProblemsHigh,
			Flags:          recapFlags(m.Totals.Flags),
		},
		Divergences: recapDivergences(m.Divergences),
		Problems:    make([]jsonRecapProblem, 0, len(m.Problems)),
	}
	for _, ms := range m.Roadmap.Milestones {
		out.Roadmap.Milestones = append(out.Roadmap.Milestones, jsonRecapMilestone{
			Label: ms.Label,
			File:  ms.File,
		})
	}
	for _, p := range m.Phases {
		out.Phases = append(out.Phases, jsonRecapPhase{
			ID:               p.ID,
			Num:              p.Num,
			Slug:             p.Slug,
			Name:             p.Name,
			Dir:              p.Dir,
			Milestone:        p.Milestone,
			Status:           p.Status,
			Goal:             p.Goal,
			Mode:             p.Mode,
			Plans:            recapPlans(p.Plans),
			PlanCount:        p.PlanCount,
			SummaryCount:     p.SummaryCount,
			DeclaredPlans:    p.DeclaredPlans,
			DeclaredComplete: p.DeclaredComplete,
			Coverage:         recapCoverage(p.Coverage),
			Divergences:      recapDivergences(p.Divergences),
			Requirements:     nonNil(p.RequirementsList),
			SuccessCriteria:  nonNil(p.SuccessCriteria),
			Verification:     recapVerification(p.Verification),
			UAT:              recapUAT(p.UAT),
			Flags:            recapFlags(p.Flags),
		})
	}
	for _, p := range m.Problems {
		out.Problems = append(out.Problems, jsonRecapProblem{
			File:     p.File,
			Kind:     p.Kind,
			Severity: p.Severity,
			Message:  p.Message,
		})
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(out)
}

// recapFlags mirrors the D-13 roll-up. It is an explicit field-by-field
// projection rather than a conversion, so a counter added to the domain type is
// a deliberate decision here — and a wire key — rather than arriving on the
// contract by accident.
func recapFlags(f gsd.Flags) jsonRecapFlags {
	return jsonRecapFlags{
		HumanCheckpoints:     f.HumanCheckpoints,
		VerificationFailures: f.VerificationFailures,
		BlockedUAT:           f.BlockedUAT,
		UnknownValues:        f.UnknownValues,
	}
}

// recapCoverage mirrors one coverage figure. It is an explicit field-by-field
// projection rather than a conversion, so a field added to the domain type is a
// deliberate decision here — and a wire key — rather than arriving on the
// contract by accident.
func recapCoverage(c gsd.Coverage) jsonRecapCoverage {
	return jsonRecapCoverage{
		Plans:     c.Plans,
		Summaries: c.Summaries,
		Percent:   c.Percent,
	}
}

// recapDivergences mirrors a divergence list, never returning nil: an agreeing
// project or phase publishes `[]`, which is the published spelling of "the
// sources agree" and is never confused with "the key is absent".
func recapDivergences(ds []gsd.Divergence) []jsonRecapDivergence {
	out := make([]jsonRecapDivergence, 0, len(ds))
	for _, d := range ds {
		out = append(out, jsonRecapDivergence{
			Kind:          d.Kind,
			Subject:       d.Subject,
			Source:        d.Source,
			DerivedDone:   d.DerivedDone,
			DerivedTotal:  d.DerivedTotal,
			DeclaredDone:  d.DeclaredDone,
			DeclaredTotal: d.DeclaredTotal,
		})
	}
	return out
}

// recapVerification mirrors the phase's decoded verification, nil in for nil
// out: the pointer is the "no VERIFICATION.md" state and the projection must
// not synthesise a zero object in its place. The score's integer pair keeps its
// pointers for the same reason — a free-text score marshals null for both, and
// that is not `0`.
func recapVerification(v *gsd.Verification) *jsonRecapVerification {
	if v == nil {
		return nil
	}
	out := &jsonRecapVerification{
		Status:      v.Status,
		StatusClass: v.StatusClass,
		Score:       v.Score,
		ScoreNum:    v.ScoreNum,
		ScoreDen:    v.ScoreDen,
		Truths:      make([]jsonRecapVerificationTruth, 0, len(v.Truths)),
	}
	for _, t := range v.Truths {
		out.Truths = append(out.Truths, jsonRecapVerificationTruth{
			Text:         t.Text,
			Verdict:      t.Verdict,
			VerdictClass: t.VerdictClass,
		})
	}
	return out
}

// recapUAT mirrors the phase's decoded UAT, nil in for nil out: the pointer is
// the "no UAT file" state, and the item list is always built with make so an
// empty UAT marshals `[]` and never `null`.
func recapUAT(u *gsd.UAT) *jsonRecapUAT {
	if u == nil {
		return nil
	}
	out := &jsonRecapUAT{
		Status:      u.Status,
		StatusClass: u.StatusClass,
		Items:       make([]jsonRecapUATItem, 0, len(u.Items)),
	}
	for _, item := range u.Items {
		out.Items = append(out.Items, jsonRecapUATItem{
			Name:        item.Name,
			Expected:    item.Expected,
			Result:      item.Result,
			ResultClass: item.ResultClass,
			Notes:       item.Notes,
		})
	}
	return out
}

// recapPlans mirrors a phase's plan inventory, never returning nil.
//
// The two pointer fields keep their pointers, so a plan whose source never
// wrote `wave` marshals `null` and stays distinguishable from `wave: 0` — the
// whole reason the model declares them as pointers. Summary likewise stays a
// pointer: a nil Plan.Summary marshals `null`, that null being the published
// spelling of "no summary file anywhere". Every slice is built with
// make(..., 0, ...), so an explicit `depends_on: []` marshals `[]` and never
// `null`.
func recapPlans(plans []gsd.Plan) []jsonRecapPlan {
	out := make([]jsonRecapPlan, 0, len(plans))
	for _, p := range plans {
		out = append(out, jsonRecapPlan{
			ID:           p.ID,
			File:         p.File,
			Wave:         p.Wave,
			DependsOn:    nonNil(p.DependsOn),
			Autonomous:   p.Autonomous,
			Requirements: nonNil(p.Requirements),
			Type:         p.Type,
			GapClosure:   p.GapClosure,
			Status:       p.Status,
			MustHaves: jsonRecapMustHaves{
				Truths:       nonNil(p.MustHaves.Truths),
				Artifacts:    recapMustHaveItems(p.MustHaves.Artifacts),
				KeyLinks:     recapMustHaveItems(p.MustHaves.KeyLinks),
				Prohibitions: nonNil(p.MustHaves.Prohibitions),
			},
			Summary: recapSummary(p.Summary),
		})
	}
	return out
}

// recapMustHaveItems mirrors an artifact or key-link list, never returning nil.
func recapMustHaveItems(items []gsd.MustHaveItem) []jsonRecapMustHaveItem {
	out := make([]jsonRecapMustHaveItem, 0, len(items))
	for _, item := range items {
		out = append(out, jsonRecapMustHaveItem{
			Path:     item.Path,
			Provides: item.Provides,
			From:     item.From,
			To:       item.To,
			Via:      item.Via,
			Raw:      item.Raw,
		})
	}
	return out
}

// recapSummary mirrors the plan's paired summary, nil in for nil out: the
// pointer is the "no summary file anywhere" state and the projection must not
// synthesise a zero summary in its place.
func recapSummary(s *gsd.Summary) *jsonRecapSummary {
	if s == nil {
		return nil
	}
	out := &jsonRecapSummary{
		File:        s.File,
		ID:          s.ID,
		Status:      s.Status,
		StatusClass: s.StatusClass,
		Coverage:    make([]jsonRecapSummaryCoverage, 0, len(s.Coverage)),
		Actuals: jsonRecapSummaryActuals{
			Tokens:  s.Actuals.Tokens,
			Tasks:   s.Actuals.Tasks,
			Commits: s.Actuals.Commits,
		},
		KeyFiles: jsonRecapSummaryKeyFiles{
			Created:  nonNil(s.KeyFiles.Created),
			Modified: nonNil(s.KeyFiles.Modified),
		},
		RequirementsCompleted: nonNil(s.RequirementsCompleted),
		Unread:                s.Unread,
	}
	for _, c := range s.Coverage {
		out.Coverage = append(out.Coverage, jsonRecapSummaryCoverage{
			ID:            c.ID,
			Description:   c.Description,
			Requirement:   c.Requirement,
			Verification:  recapSummaryVerifications(c.Verification),
			HumanJudgment: c.HumanJudgment,
			Rationale:     c.Rationale,
		})
	}
	return out
}

// recapSummaryVerifications mirrors one coverage entry's verification records.
func recapSummaryVerifications(items []gsd.SummaryVerification) []jsonRecapSummaryVerification {
	out := make([]jsonRecapSummaryVerification, 0, len(items))
	for _, item := range items {
		out = append(out, jsonRecapSummaryVerification{
			Kind:   item.Kind,
			Ref:    item.Ref,
			Status: item.Status,
		})
	}
	return out
}
