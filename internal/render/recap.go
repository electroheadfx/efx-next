package render

import (
	"encoding/json"
	"io"

	"github.com/lmarques/efx-next/internal/gsd"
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
	ID         string `json:"id"`
	File       string `json:"file"`
	Wave       *int   `json:"wave"`
	Autonomous *bool  `json:"autonomous"`
}

type jsonRecapPhase struct {
	ID               string          `json:"id"`
	Num              string          `json:"num"`
	Slug             string          `json:"slug"`
	Name             string          `json:"name"`
	Dir              string          `json:"dir"`
	Milestone        string          `json:"milestone"`
	Status           string          `json:"status"`
	Goal             string          `json:"goal"`
	Mode             string          `json:"mode"`
	Plans            []jsonRecapPlan `json:"plans"`
	PlanCount        int             `json:"planCount"`
	SummaryCount     int             `json:"summaryCount"`
	DeclaredPlans    int             `json:"declaredPlans"`
	DeclaredComplete int             `json:"declaredComplete"`
	Requirements     []string        `json:"requirements"`
	SuccessCriteria  []string        `json:"successCriteria"`
}

type jsonRecapTotals struct {
	Phases    int `json:"phases"`
	Plans     int `json:"plans"`
	Summaries int `json:"summaries"`
	Problems  int `json:"problems"`
}

type jsonRecapProblem struct {
	File     string `json:"file"`
	Kind     string `json:"kind"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type recapEnvelope struct {
	SchemaVersion int                `json:"schemaVersion"`
	Project       jsonRecapProject   `json:"project"`
	State         jsonRecapState     `json:"state"`
	Roadmap       jsonRecapRoadmap   `json:"roadmap"`
	Phases        []jsonRecapPhase   `json:"phases"`
	Totals        jsonRecapTotals    `json:"totals"`
	Problems      []jsonRecapProblem `json:"problems"`
}

// WriteRecapEnvelope writes one JSON envelope object: schemaVersion, project,
// state, roadmap, phases, totals and problems.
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
			Phases:    m.Totals.Phases,
			Plans:     m.Totals.Plans,
			Summaries: m.Totals.Summaries,
			Problems:  m.Totals.Problems,
		},
		Problems: make([]jsonRecapProblem, 0, len(m.Problems)),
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
			Requirements:     nonNil(p.RequirementsList),
			SuccessCriteria:  nonNil(p.SuccessCriteria),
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

// recapPlans mirrors a phase's plan inventory, never returning nil.
func recapPlans(plans []gsd.Plan) []jsonRecapPlan {
	out := make([]jsonRecapPlan, 0, len(plans))
	for _, p := range plans {
		out = append(out, jsonRecapPlan{
			ID:         p.ID,
			File:       p.File,
			Wave:       p.Wave,
			Autonomous: p.Autonomous,
		})
	}
	return out
}
