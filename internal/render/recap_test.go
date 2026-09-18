package render

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/electroheadfx/efx-next/internal/gsd"
)

// TestWriteRecapEnvelopeEmptyModel is the D-04 contract at the wire: a zero
// model publishes one JSON object on one line, every collection as [] and never
// null, and schemaVersion 1.
func TestWriteRecapEnvelopeEmptyModel(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteRecapEnvelope(&buf, gsd.Model{}); err != nil {
		t.Fatalf("WriteRecapEnvelope: %v", err)
	}
	out := buf.String()

	if !strings.HasSuffix(out, "\n") {
		t.Error("the envelope must end with a newline")
	}
	if strings.Count(out, "\n") != 1 {
		t.Errorf("the envelope must be exactly one line, got %d newlines: %q", strings.Count(out, "\n"), out)
	}
	for _, want := range []string{`"phases":[]`, `"problems":[]`, `"phaseIds":[]`, `"milestones":[]`, `"blockers":[]`, `"pendingTodos":[]`} {
		if !strings.Contains(out, want) {
			t.Errorf("envelope does not carry %s: %s", want, out)
		}
	}
	if strings.Contains(out, "null") {
		t.Errorf("the envelope carries null, which breaks consumers expecting []: %s", out)
	}

	var got recapEnvelope
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.SchemaVersion != 1 {
		t.Errorf("schemaVersion = %d, want 1", got.SchemaVersion)
	}
	if got.Project.Layout != "" || got.Project.HasPlanning {
		t.Errorf("project = %+v, want the zero project", got.Project)
	}
}

// TestWriteRecapEnvelopeKeepsHostileTextReadable pins SetEscapeHTML(false): the
// parse-boundary sanitizer keeps artifact text inert, and the encoder must not
// mangle the legal characters it let through.
func TestWriteRecapEnvelopeKeepsHostileTextReadable(t *testing.T) {
	name := "GSD <Parser> & \"Headless\""
	var buf bytes.Buffer
	if err := WriteRecapEnvelope(&buf, gsd.Model{
		Phases: []gsd.Phase{{ID: "3", Name: name}},
	}); err != nil {
		t.Fatalf("WriteRecapEnvelope: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, `<Parser> &`) {
		t.Errorf("legal HTML characters were escaped: %q", out)
	}
	for _, escape := range []string{"\\u003c", "\\u003e", "\\u0026"} {
		if strings.Contains(out, escape) {
			t.Errorf("the encoder HTML-escaped as %s: %q", escape, out)
		}
	}
	assertNoControlByteExceptNewline(t, "recap envelope", out)

	var got recapEnvelope
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(got.Phases) != 1 || got.Phases[0].Name != name {
		t.Errorf("phase name round-trip = %+v, want %q", got.Phases, name)
	}
	if got.Phases[0].Requirements == nil || got.Phases[0].SuccessCriteria == nil {
		t.Error("a phase's requirement lists must marshal as [], never null")
	}
}

// TestRecapEnvelopeProjectsPlans pins the plan projection at the wire (RECAP-01,
// RECAP-04): the decode shapes 03-02 admits all reach JSON whole — the
// map-shaped and string-shaped must-haves, a plan whose source wrote no wave, an
// explicit empty depends_on — and both ends of the Summary pointer are not
// merely preserved but spelled distinctly (`null` for no summary, the full V9
// object otherwise).
//
// The envelope is decoded as raw JSON rather than into the package's own
// structs, so a renamed or dropped key is caught here instead of being shadowed
// by the mirror it is meant to protect.
func TestRecapEnvelopeProjectsPlans(t *testing.T) {
	yes := true
	waveTwo := 2

	model := gsd.Model{
		Phases: []gsd.Phase{{
			ID:   "3",
			Num:  "03",
			Slug: "gsd-parser-headless",
			Plans: []gsd.Plan{
				{
					ID:           "03-01",
					File:         "03-01-PLAN.md",
					Wave:         &waveTwo,
					Autonomous:   &yes,
					DependsOn:    []string{"03-00"},
					Requirements: []string{"RECAP-01", "RECAP-04"},
					Type:         "execute",
					GapClosure:   true,
					Status:       "complete",
					MustHaves: gsd.MustHaves{
						Truths: []string{"the envelope carries every declared field"},
						Artifacts: []gsd.MustHaveItem{{
							Path:     "internal/render/recap.go",
							Provides: "the plan projection",
							From:     "internal/gsd/phase.go",
							To:       "internal/render/recap.go",
							Via:      "the element-type mirror",
							Raw:      "path: internal/render/recap.go\nprovides: the plan projection\nnote: an unobserved key",
						}},
						KeyLinks:     []gsd.MustHaveItem{{Path: "internal/gsd/phase.go -> internal/render/recap.go"}},
						Prohibitions: []string{"no second element type"},
					},
					Summary: &gsd.Summary{
						ID:     "03-01",
						File:   "03-01-SUMMARY.md",
						Status: "complete",
						Coverage: []gsd.SummaryCoverage{
							{
								ID:          "01",
								Description: "the plan projection is published whole",
								Requirement: "RECAP-01",
								Verification: []gsd.SummaryVerification{
									{Kind: "test", Ref: "internal/render/recap_test.go", Status: "pass"},
								},
								HumanJudgment: &yes,
								Rationale:     "the key set is asserted, not sampled",
							},
							{
								ID:          "02",
								Description: "no human judgment was recorded",
								Requirement: "RECAP-04",
							},
						},
						Actuals:               gsd.SummaryActuals{Tokens: "62000", Tasks: "3", Commits: "6"},
						KeyFiles:              gsd.SummaryKeyFiles{Created: []string{"internal/gsd/phase.go"}, Modified: []string{"internal/render/recap.go"}},
						RequirementsCompleted: []string{"RECAP-01"},
					},
				},
				{
					ID:        "03-02",
					File:      "plans/03-02-PLAN.md",
					DependsOn: []string{"03-01"},
					Type:      "execute",
					Status:    "planned",
					MustHaves: gsd.MustHaves{
						Truths: []string{"a string-shaped item keeps its text"},
						Artifacts: []gsd.MustHaveItem{
							{Path: "internal/gsd/phase.go", Raw: "internal/gsd/phase.go"},
						},
						KeyLinks: []gsd.MustHaveItem{
							{Path: "phase.go -> recap.go", Raw: "phase.go -> recap.go"},
						},
						Prohibitions: []string{},
					},
					// Wave and Autonomous absent: the source wrote neither, and the
					// wire spells that null, never 0 and false.
				},
				{
					ID:        "03-03",
					File:      "03-03-PLAN.md",
					DependsOn: []string{},
					Status:    "planned",
					// Requirements, MustHaves and Summary are all nil: the zero plan.
				},
				{
					ID:        "03-04",
					File:      "03-04-PLAN.md",
					DependsOn: []string{"03-03"},
					Status:    "planned",
					// A summary that exists but could not be decoded keeps its place,
					// flagged unread, its collections empty rather than null.
					Summary: &gsd.Summary{
						ID:     "03-04",
						File:   "03-04-SUMMARY.md",
						Unread: true,
					},
				},
			},
			PlanCount:    4,
			SummaryCount: 2,
		}},
	}

	var buf bytes.Buffer
	if err := WriteRecapEnvelope(&buf, model); err != nil {
		t.Fatalf("WriteRecapEnvelope: %v", err)
	}
	assertNoControlByteExceptNewline(t, "recap envelope", buf.String())

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	phases := jsonArrayAt(t, got["phases"], "phases")
	if len(phases) != 1 {
		t.Fatalf("len(phases) = %d, want 1", len(phases))
	}
	plans := jsonArrayAt(t, jsonObjectAt(t, phases[0], "phases[0]")["plans"], "phases[0].plans")
	if len(plans) != 4 {
		t.Fatalf("len(phases[0].plans) = %d, want 4", len(plans))
	}

	planKeys := []string{"id", "file", "wave", "dependsOn", "autonomous", "requirements", "type", "gapClosure", "status", "mustHaves", "summary"}
	for i, raw := range plans {
		p := jsonObjectAt(t, raw, fmt.Sprintf("plans[%d]", i))
		if !jsonKeySetIs(p, planKeys...) {
			t.Errorf("plans[%d] keys = [%s], want [%s]", i, keyNames(p), strings.Join(planKeys, " "))
		}
	}

	first := jsonObjectAt(t, plans[0], "plans[0]")
	if first["id"] != "03-01" || first["file"] != "03-01-PLAN.md" {
		t.Errorf("plans[0] identity = %v/%v, want 03-01/03-01-PLAN.md", first["id"], first["file"])
	}
	if first["wave"] != float64(2) {
		t.Errorf("plans[0].wave = %#v, want 2", first["wave"])
	}
	if first["autonomous"] != true {
		t.Errorf("plans[0].autonomous = %#v, want true", first["autonomous"])
	}
	if deps := jsonStringsAt(t, first["dependsOn"], "plans[0].dependsOn"); !sameStrings(deps, []string{"03-00"}) {
		t.Errorf("plans[0].dependsOn = %v, want [03-00]", deps)
	}
	if reqs := jsonStringsAt(t, first["requirements"], "plans[0].requirements"); !sameStrings(reqs, []string{"RECAP-01", "RECAP-04"}) {
		t.Errorf("plans[0].requirements = %v, want [RECAP-01 RECAP-04]", reqs)
	}
	if first["type"] != "execute" || first["gapClosure"] != true || first["status"] != "complete" {
		t.Errorf("plans[0] scalars = %v/%v/%v, want execute/true/complete", first["type"], first["gapClosure"], first["status"])
	}

	mustHaves := jsonObjectAt(t, first["mustHaves"], "plans[0].mustHaves")
	if !jsonKeySetIs(mustHaves, "truths", "artifacts", "keyLinks", "prohibitions") {
		t.Errorf("plans[0].mustHaves keys = [%s], want exactly the four lists", keyNames(mustHaves))
	}
	artifacts := jsonArrayAt(t, mustHaves["artifacts"], "plans[0].mustHaves.artifacts")
	if len(artifacts) != 1 {
		t.Fatalf("len(plans[0].mustHaves.artifacts) = %d, want 1", len(artifacts))
	}
	item := jsonObjectAt(t, artifacts[0], "plans[0].mustHaves.artifacts[0]")
	if !jsonKeySetIs(item, "path", "provides", "from", "to", "via", "raw") {
		t.Errorf("artifact keys = [%s], want the six named fields", keyNames(item))
	}
	if item["path"] != "internal/render/recap.go" || item["provides"] != "the plan projection" {
		t.Errorf("artifact = %v, want path and provides carried", item)
	}
	if item["from"] != "internal/gsd/phase.go" || item["to"] != "internal/render/recap.go" || item["via"] != "the element-type mirror" {
		t.Errorf("artifact = %v, want the key-link endpoints carried", item)
	}
	const raw = "path: internal/render/recap.go\nprovides: the plan projection\nnote: an unobserved key"
	if item["raw"] != raw {
		t.Errorf("artifact.raw = %q, want the unfolded source map %q", item["raw"], raw)
	}
	if truths := jsonStringsAt(t, mustHaves["truths"], "plans[0].mustHaves.truths"); !sameStrings(truths, []string{"the envelope carries every declared field"}) {
		t.Errorf("plans[0].mustHaves.truths = %v", truths)
	}

	summary := jsonObjectAt(t, first["summary"], "plans[0].summary")
	if !jsonKeySetIs(summary, "file", "id", "status", "statusClass", "coverage", "actuals", "keyFiles", "requirementsCompleted", "unread") {
		t.Errorf("plans[0].summary keys = [%s], want the full V9 projection", keyNames(summary))
	}
	if summary["file"] != "03-01-SUMMARY.md" || summary["status"] != "complete" || summary["statusClass"] != "" || summary["unread"] != false {
		t.Errorf("summary identity = %v, want the file, the status, an empty class and false unread", summary)
	}
	keyFiles := jsonObjectAt(t, summary["keyFiles"], "plans[0].summary.keyFiles")
	if !jsonKeySetIs(keyFiles, "created", "modified") {
		t.Errorf("summary.keyFiles keys = [%s]", keyNames(keyFiles))
	}
	if created := jsonStringsAt(t, keyFiles["created"], "summary.keyFiles.created"); !sameStrings(created, []string{"internal/gsd/phase.go"}) {
		t.Errorf("summary.keyFiles.created = %v", created)
	}
	if rc := jsonStringsAt(t, summary["requirementsCompleted"], "summary.requirementsCompleted"); !sameStrings(rc, []string{"RECAP-01"}) {
		t.Errorf("summary.requirementsCompleted = %v", rc)
	}
	actuals := jsonObjectAt(t, summary["actuals"], "plans[0].summary.actuals")
	if !jsonKeySetIs(actuals, "tokens", "tasks", "commits") {
		t.Errorf("summary.actuals keys = [%s]", keyNames(actuals))
	}
	// Raw string scalars: a JSON number would decode as a float and fail here.
	if actuals["tokens"] != "62000" || actuals["tasks"] != "3" || actuals["commits"] != "6" {
		t.Errorf("summary.actuals = %v, want the raw strings preserved", actuals)
	}
	coverage := jsonArrayAt(t, summary["coverage"], "plans[0].summary.coverage")
	if len(coverage) != 2 {
		t.Fatalf("len(plans[0].summary.coverage) = %d, want 2", len(coverage))
	}
	entry := jsonObjectAt(t, coverage[0], "plans[0].summary.coverage[0]")
	if !jsonKeySetIs(entry, "id", "description", "requirement", "verification", "humanJudgment", "rationale") {
		t.Errorf("coverage[0] keys = [%s]", keyNames(entry))
	}
	if entry["humanJudgment"] != true || entry["rationale"] != "the key set is asserted, not sampled" {
		t.Errorf("coverage[0] human judgment = %v/%v, want true and its rationale", entry["humanJudgment"], entry["rationale"])
	}
	verification := jsonArrayAt(t, entry["verification"], "plans[0].summary.coverage[0].verification")
	if len(verification) != 1 {
		t.Fatalf("len(coverage[0].verification) = %d, want 1", len(verification))
	}
	record := jsonObjectAt(t, verification[0], "plans[0].summary.coverage[0].verification[0]")
	if !jsonKeySetIs(record, "kind", "ref", "status") || record["kind"] != "test" || record["status"] != "pass" {
		t.Errorf("verification[0] = %v, want kind/ref/status carried", record)
	}
	if judged, ok := jsonObjectAt(t, coverage[1], "plans[0].summary.coverage[1]")["humanJudgment"]; !ok || judged != nil {
		t.Errorf("coverage[1].humanJudgment = %#v, want present and null (absent is not false)", judged)
	}

	second := jsonObjectAt(t, plans[1], "plans[1]")
	if second["file"] != "plans/03-02-PLAN.md" {
		t.Errorf("plans[1].file = %v, want the nested inventory spelling", second["file"])
	}
	for _, key := range []string{"wave", "autonomous", "summary"} {
		if v, ok := second[key]; !ok || v != nil {
			t.Errorf("plans[1].%s = %#v, want present and null", key, v)
		}
	}
	secondMustHaves := jsonObjectAt(t, second["mustHaves"], "plans[1].mustHaves")
	secondArtifacts := jsonArrayAt(t, secondMustHaves["artifacts"], "plans[1].mustHaves.artifacts")
	if len(secondArtifacts) != 1 {
		t.Fatalf("len(plans[1].mustHaves.artifacts) = %d, want 1", len(secondArtifacts))
	}
	stringItem := jsonObjectAt(t, secondArtifacts[0], "plans[1].mustHaves.artifacts[0]")
	if stringItem["path"] != "internal/gsd/phase.go" || stringItem["raw"] != "internal/gsd/phase.go" {
		t.Errorf("a string-shaped item must keep its text in both path and raw: %v", stringItem)
	}
	if stringItem["provides"] != "" || stringItem["from"] != "" {
		t.Errorf("a string-shaped item's unnamed fields must be present as empty strings: %v", stringItem)
	}
	if prohibitions := jsonArrayAt(t, secondMustHaves["prohibitions"], "plans[1].mustHaves.prohibitions"); prohibitions == nil || len(prohibitions) != 0 {
		t.Errorf("plans[1].mustHaves.prohibitions = %#v, want [] and never null", secondMustHaves["prohibitions"])
	}

	third := jsonObjectAt(t, plans[2], "plans[2]")
	for _, key := range []string{"dependsOn", "requirements"} {
		list := jsonArrayAt(t, third[key], "plans[2]."+key)
		if list == nil || len(list) != 0 {
			t.Errorf("plans[2].%s = %#v, want [] for both an explicit empty sequence and a nil list", key, third[key])
		}
	}
	thirdMustHaves := jsonObjectAt(t, third["mustHaves"], "plans[2].mustHaves")
	for _, key := range []string{"truths", "artifacts", "keyLinks", "prohibitions"} {
		list := jsonArrayAt(t, thirdMustHaves[key], "plans[2].mustHaves."+key)
		if list == nil || len(list) != 0 {
			t.Errorf("plans[2].mustHaves.%s = %#v, want []", key, thirdMustHaves[key])
		}
	}
	if v, ok := third["summary"]; !ok || v != nil {
		t.Errorf("plans[2].summary = %#v, want present and null for the unsummarized plan", v)
	}

	fourth := jsonObjectAt(t, plans[3], "plans[3]")
	unread := jsonObjectAt(t, fourth["summary"], "plans[3].summary")
	if unread["unread"] != true {
		t.Errorf("plans[3].summary.unread = %v, want true", unread["unread"])
	}
	if coverage := jsonArrayAt(t, unread["coverage"], "plans[3].summary.coverage"); coverage == nil || len(coverage) != 0 {
		t.Errorf("an unread summary's coverage = %#v, want []", unread["coverage"])
	}
	if id := unread["id"]; id != "03-04" {
		t.Errorf("plans[3].summary.id = %v, want an unread summary to keep its identity", id)
	}
}

// TestRecapEnvelopeProjectsVerification pins the verification projection at the
// wire: the decoded artifact lands whole — the raw score beside its additive
// integer pair, the truth list with its verdicts — legal HTML characters in a
// truth cell survive unescaped, and a phase with no verification marshals
// `null`, because "not verified yet" is never flattened into an empty object.
func TestRecapEnvelopeProjectsVerification(t *testing.T) {
	num, den := 12, 12
	model := gsd.Model{
		Phases: []gsd.Phase{
			{
				ID: "1",
				Verification: &gsd.Verification{
					File:     "01-VERIFICATION.md",
					Status:   "passed",
					Score:    "12/12 must-haves verified",
					ScoreNum: &num,
					ScoreDen: &den,
					Truths: []gsd.VerificationTruth{
						{Text: "`W<24 & H>=4` renders only the guard", Verdict: "✓ VERIFIED", VerdictClass: "success"},
						{Text: "the compound verdict keeps its raw text", Verdict: "VERIFIED (code) / ? (runtime)"},
					},
				},
			},
			// No verification artifact: the normal pre-verification state.
			{ID: "2"},
		},
	}

	var buf bytes.Buffer
	if err := WriteRecapEnvelope(&buf, model); err != nil {
		t.Fatalf("WriteRecapEnvelope: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "W<24 & H>=4") {
		t.Errorf("legal HTML characters were escaped in the verification projection: %q", out)
	}
	assertNoControlByteExceptNewline(t, "recap envelope", out)

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	phases := jsonArrayAt(t, got["phases"], "phases")
	if len(phases) != 2 {
		t.Fatalf("len(phases) = %d, want 2", len(phases))
	}

	first := jsonObjectAt(t, phases[0], "phases[0]")
	verification := jsonObjectAt(t, first["verification"], "phases[0].verification")
	if !jsonKeySetIs(verification, "status", "statusClass", "score", "scoreNum", "scoreDen", "truths") {
		t.Errorf("verification keys = [%s], want the six named keys", keyNames(verification))
	}
	if verification["status"] != "passed" || verification["score"] != "12/12 must-haves verified" {
		t.Errorf("verification = %v, want the raw status and score preserved", verification)
	}
	if verification["scoreNum"] != float64(12) || verification["scoreDen"] != float64(12) {
		t.Errorf("scoreNum/scoreDen = %v/%v, want the derived integers 12/12",
			verification["scoreNum"], verification["scoreDen"])
	}
	truths := jsonArrayAt(t, verification["truths"], "phases[0].verification.truths")
	if len(truths) != 2 {
		t.Fatalf("len(truths) = %d, want 2", len(truths))
	}
	truth := jsonObjectAt(t, truths[0], "verification.truths[0]")
	if !jsonKeySetIs(truth, "text", "verdict", "verdictClass") {
		t.Errorf("truth keys = [%s], want text/verdict/verdictClass", keyNames(truth))
	}
	if truth["text"] != "`W<24 & H>=4` renders only the guard" {
		t.Errorf("truths[0].text = %v, want the cell preserved whole", truth["text"])
	}
	if truth["verdict"] != "✓ VERIFIED" || truth["verdictClass"] != "success" {
		t.Errorf("truths[0] = %v, want the verdict and its class", truth)
	}

	second := jsonObjectAt(t, phases[1], "phases[1]")
	if v, ok := second["verification"]; !ok || v != nil {
		t.Errorf("phases[1].verification = %#v, want present and null for a phase with no VERIFICATION.md", v)
	}
}

// TestRecapEnvelopeProjectsUAT pins the UAT projection at the wire: every item
// lands with its result raw — the bracket form included — and a phase with no
// UAT marshals `uat` as `null`, because "not tested yet" is a state of its own.
func TestRecapEnvelopeProjectsUAT(t *testing.T) {
	model := gsd.Model{
		Phases: []gsd.Phase{
			{
				ID: "2",
				UAT: &gsd.UAT{
					File:        "02-UAT.md",
					Status:      "complete",
					StatusClass: "known",
					Items: []gsd.UATItem{
						{Name: "OSC 52 yank and paste round-trip", Expected: "the clipboard receives the full hash", Result: "pass", ResultClass: "known"},
						{Name: "Filter marker clears on Esc", Expected: "the marker disappears", Result: "[pending]", Notes: "not run yet"},
					},
				},
			},
			// No UAT family file: the normal pre-testing state.
			{ID: "3"},
		},
	}

	var buf bytes.Buffer
	if err := WriteRecapEnvelope(&buf, model); err != nil {
		t.Fatalf("WriteRecapEnvelope: %v", err)
	}
	assertNoControlByteExceptNewline(t, "recap envelope", buf.String())

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	phases := jsonArrayAt(t, got["phases"], "phases")
	if len(phases) != 2 {
		t.Fatalf("len(phases) = %d, want 2", len(phases))
	}

	first := jsonObjectAt(t, phases[0], "phases[0]")
	uat := jsonObjectAt(t, first["uat"], "phases[0].uat")
	if !jsonKeySetIs(uat, "status", "statusClass", "items") {
		t.Errorf("uat keys = [%s], want status/statusClass/items", keyNames(uat))
	}
	if uat["status"] != "complete" || uat["statusClass"] != "known" {
		t.Errorf("uat = %v, want the status and its class", uat)
	}
	items := jsonArrayAt(t, uat["items"], "phases[0].uat.items")
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	item := jsonObjectAt(t, items[1], "uat.items[1]")
	if !jsonKeySetIs(item, "name", "expected", "result", "resultClass", "notes") {
		t.Errorf("uat item keys = [%s], want name/expected/result/resultClass/notes", keyNames(item))
	}
	if item["result"] != "[pending]" {
		t.Errorf("items[1].result = %v, want the bracket form preserved", item["result"])
	}
	if item["notes"] != "not run yet" || item["name"] != "Filter marker clears on Esc" {
		t.Errorf("items[1] = %v, want the name and the reporter's notes", item)
	}

	second := jsonObjectAt(t, phases[1], "phases[1]")
	if v, ok := second["uat"]; !ok || v != nil {
		t.Errorf("phases[1].uat = %#v, want present and null for a phase with no UAT file", v)
	}
}

// TestRecapEnvelopeProjectsFlags pins the D-13 roll-up at the wire: every phase
// carries the four counters as plain integers, a phase that counted nothing
// still publishes the four zeroes rather than `null` or a missing key, and the
// project's totals carry the same four numbers beside the three severity
// counters, which always add up to `problems`. The phase object's D-09 list is
// pinned here too: it is a key in the inventory, populated or not, and a nil
// model-side slice is projected as `[]` rather than as `null`.
func TestRecapEnvelopeProjectsFlags(t *testing.T) {
	model := gsd.Model{
		Phases: []gsd.Phase{
			{
				ID:    "3",
				Flags: gsd.Flags{HumanCheckpoints: 1, VerificationFailures: 1, BlockedUAT: 2, UnknownValues: 3},
				Divergences: []gsd.Divergence{{
					Kind: "counts", Subject: "3", Source: ".planning/ROADMAP.md",
					DerivedDone: 1, DerivedTotal: 2, DeclaredDone: 2, DeclaredTotal: 2,
				}},
			},
			// Nothing counted: the four zeroes are an answer, not an absence.
			{ID: "4"},
		},
		Totals: gsd.Totals{
			Phases: 2, Plans: 4, Summaries: 3, Problems: 5,
			ProblemsLow: 3, ProblemsMedium: 0, ProblemsHigh: 2,
			Flags: gsd.Flags{HumanCheckpoints: 1, VerificationFailures: 1, BlockedUAT: 2, UnknownValues: 3},
		},
		Problems: make([]gsd.Problem, 5),
	}

	var buf bytes.Buffer
	if err := WriteRecapEnvelope(&buf, model); err != nil {
		t.Fatalf("WriteRecapEnvelope: %v", err)
	}
	assertNoControlByteExceptNewline(t, "recap envelope", buf.String())

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	phases := jsonArrayAt(t, got["phases"], "phases")
	if len(phases) != 2 {
		t.Fatalf("len(phases) = %d, want 2", len(phases))
	}

	first := jsonObjectAt(t, phases[0], "phases[0]")
	if !jsonKeySetIs(first,
		"id", "num", "slug", "name", "dir", "milestone", "status", "goal", "mode",
		"plans", "planCount", "summaryCount", "declaredPlans", "declaredComplete",
		"coverage", "divergences", "requirements", "successCriteria", "verification", "uat", "flags") {
		t.Errorf("phase keys = [%s], want the inventory keys plus coverage, divergences and flags", keyNames(first))
	}
	divergences := jsonArrayAt(t, first["divergences"], "phases[0].divergences")
	if len(divergences) != 1 {
		t.Fatalf("phases[0].divergences = %#v, want the model's one entry as a list", first["divergences"])
	}
	divergence := jsonObjectAt(t, divergences[0], "phases[0].divergences[0]")
	if divergence["kind"] != "counts" || divergence["subject"] != "3" || divergence["source"] != ".planning/ROADMAP.md" {
		t.Errorf("phases[0].divergences[0] = %v, want the model's kind, subject and source verbatim", divergence)
	}
	if divergence["derivedDone"] != 1.0 || divergence["derivedTotal"] != 2.0 ||
		divergence["declaredDone"] != 2.0 || divergence["declaredTotal"] != 2.0 {
		t.Errorf("phases[0].divergences[0] pairs = %v, want the model's four numbers", divergence)
	}
	flags := jsonObjectAt(t, first["flags"], "phases[0].flags")
	if !jsonKeySetIs(flags, "humanCheckpoints", "verificationFailures", "blockedUat", "unknownValues") {
		t.Errorf("flags keys = [%s], want the four D-13 counters", keyNames(flags))
	}
	if flags["humanCheckpoints"] != 1.0 || flags["verificationFailures"] != 1.0 ||
		flags["blockedUat"] != 2.0 || flags["unknownValues"] != 3.0 {
		t.Errorf("phases[0].flags = %v, want the model's four counters verbatim", flags)
	}

	second := jsonObjectAt(t, phases[1], "phases[1]")
	empty := jsonObjectAt(t, second["flags"], "phases[1].flags")
	for _, key := range []string{"humanCheckpoints", "verificationFailures", "blockedUat", "unknownValues"} {
		if v, ok := empty[key]; !ok || v != 0.0 {
			t.Errorf("phases[1].flags[%s] = %#v, want a present zero rather than an omission", key, v)
		}
	}
	// A phase with nothing in dispute still carries the key, as an empty list:
	// the nil the model leaves behind is the projection's [] and never `null`.
	if v, ok := second["divergences"]; !ok || v == nil {
		t.Errorf("phases[1].divergences = %#v, want present and an empty list rather than null", v)
	} else if ds := jsonArrayAt(t, v, "phases[1].divergences"); len(ds) != 0 {
		t.Errorf("phases[1].divergences = %#v, want an empty list", v)
	}

	totals := jsonObjectAt(t, got["totals"], "totals")
	if !jsonKeySetIs(totals,
		"phases", "completePhases", "plans", "summaries", "coverage", "problems",
		"problemsLow", "problemsMedium", "problemsHigh", "flags") {
		t.Errorf("totals keys = [%s], want the counts, coverage, the three severities and flags", keyNames(totals))
	}
	totalFlags := jsonObjectAt(t, totals["flags"], "totals.flags")
	if !jsonKeySetIs(totalFlags, "humanCheckpoints", "verificationFailures", "blockedUat", "unknownValues") {
		t.Errorf("totals.flags keys = [%s], want the four D-13 counters", keyNames(totalFlags))
	}
	if totalFlags["humanCheckpoints"] != 1.0 || totalFlags["verificationFailures"] != 1.0 ||
		totalFlags["blockedUat"] != 2.0 || totalFlags["unknownValues"] != 3.0 {
		t.Errorf("totals.flags = %v, want the model's counters verbatim", totalFlags)
	}
	if totals["problemsLow"] != 3.0 || totals["problemsMedium"] != 0.0 || totals["problemsHigh"] != 2.0 {
		t.Errorf("totals severities = %v/%v/%v, want 3/0/2",
			totals["problemsLow"], totals["problemsMedium"], totals["problemsHigh"])
	}
	if totals["problems"] != float64(len(jsonArrayAt(t, got["problems"], "problems"))) {
		t.Errorf("totals.problems = %v, want the problem list's length", totals["problems"])
	}
}

// jsonObjectAt decodes one JSON object node, failing with its path rather than
// panicking.
func jsonObjectAt(t *testing.T, v any, what string) map[string]any {
	t.Helper()
	obj, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("%s = %#v, want a JSON object", what, v)
	}
	return obj
}

// jsonArrayAt decodes one JSON array node, returning nil for an explicit null
// so callers can tell `[]` from `null`.
func jsonArrayAt(t *testing.T, v any, what string) []any {
	t.Helper()
	if v == nil {
		return nil
	}
	items, ok := v.([]any)
	if !ok {
		t.Fatalf("%s = %#v, want a JSON array", what, v)
	}
	return items
}

// jsonStringsAt decodes an array node whose every element must be a string.
func jsonStringsAt(t *testing.T, v any, what string) []string {
	t.Helper()
	items := jsonArrayAt(t, v, what)
	out := make([]string, 0, len(items))
	for i, item := range items {
		s, ok := item.(string)
		if !ok {
			t.Fatalf("%s[%d] = %#v, want a string", what, i, item)
		}
		out = append(out, s)
	}
	return out
}

// jsonKeySetIs reports whether the decoded object carries exactly the named
// keys: as many keys as names, every name present.
func jsonKeySetIs(m map[string]any, keys ...string) bool {
	if len(m) != len(keys) {
		return false
	}
	for _, key := range keys {
		if _, ok := m[key]; !ok {
			return false
		}
	}
	return true
}

// keyNames spells an object's keys sorted, for failure messages.
func keyNames(m map[string]any) string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return strings.Join(keys, " ")
}

// sameStrings compares two string lists in order.
func sameStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
