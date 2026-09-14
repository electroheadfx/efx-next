package test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// hostileSubject carries the four shapes the plan names — a CSI sequence, an
// OSC title sequence terminated by BEL, a TAB and the graph alphabet — plus a
// DEL. inertSubject is written out literally rather than computed with the
// sanitizer under test, so the end-to-end assertion stays independent of the
// implementation it proves.
const (
	hostileSubject = "evil \x1b[31mRED\x1b[0m \x1b]0;title\x07 * | \\ / _\tTAB\x7f"
	inertSubject   = "evil [31mRED[0m ]0;title * | \\ / _ TAB"
)

// hostilePlanningPayload carries the same four byte shapes minus the two
// markdown-significant ones: no `*` (the ROADMAP scanner removes emphasis
// markers before it matches a bullet) and no `|` (a table cell delimiter, which
// would split a verdict cell into two). Both omissions are structural — a copy
// carrying them could never reach the model, so an assertion about it would
// prove nothing. The inert form is written out independently, like inertSubject.
const (
	hostilePlanningPayload = "evil \x1b[31mRED\x1b[0m \x1b]0;title\x07\tTAB\x7f"
	inertPlanningPayload   = "evil [31mRED[0m ]0;title TAB"
)

// hostileSGR matches the well-formed SGR sequences the tool's own text styling
// emits, so --color=always can be checked for injected sequences without
// rejecting the presenter's styling.
var hostileSGR = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// assertNoControlRune fails when s carries any rune below 0x20 other than
// newline, any DEL, or any rune in the C1 range — the ROBUST-03 assertion.
func assertNoControlRune(t *testing.T, name, s string) {
	t.Helper()
	for i, r := range s {
		switch {
		case r == '\n':
		case r < 0x20:
			t.Errorf("%s: C0 rune %U at byte %d", name, r, i)
		case r == 0x7F:
			t.Errorf("%s: DEL at byte %d", name, i)
		case r >= 0x80 && r <= 0x9F:
			t.Errorf("%s: C1 rune %U at byte %d", name, r, i)
		}
	}
}

func containsRef(refs []string, want string) bool {
	for _, r := range refs {
		if r == want {
			return true
		}
	}
	return false
}

// TestHostileRepositoryContentStaysInert is the end-to-end half of the
// adversarial proof: a real repository holds a commit whose subject carries
// terminal escapes and branches whose names carry shell metacharacters, and the
// tool's stdout must be inert in every output mode.
func TestHostileRepositoryContentStaysInert(t *testing.T) {
	repo := newTempRepo(t)
	gitAt(t, repo, "commit", "-q", "--allow-empty", "-m", hostileSubject)
	gitAt(t, repo, "branch", "semi;colon")
	gitAt(t, repo, "branch", "dollar-$(whoami)")

	// Fixture self-check: git really did store the hostile bytes, so a green
	// run cannot be the accidental result of a benign fixture.
	raw := gitAt(t, repo, "log", "-1", "--format=%s")
	if !strings.Contains(raw, "\x1b[31m") {
		t.Fatalf("the fixture commit's subject lost its escape bytes: %q", raw)
	}

	t.Run("json", func(t *testing.T) {
		stdout, stderr, code := runEf(t, repo, "log", "--json")
		if code != 0 {
			t.Fatalf("exit code %d, want 0; stderr: %s", code, stderr)
		}
		assertNoControlRune(t, "json stdout", string(stdout))

		var envelope struct {
			SchemaVersion int `json:"schemaVersion"`
			Count         int `json:"count"`
			Commits       []struct {
				Subject string   `json:"subject"`
				Refs    []string `json:"refs"`
			} `json:"commits"`
		}
		if err := json.Unmarshal(stdout, &envelope); err != nil {
			t.Fatalf("stdout does not parse as one JSON object: %v", err)
		}
		if envelope.Count != len(envelope.Commits) {
			t.Errorf("count = %d but the array holds %d commits", envelope.Count, len(envelope.Commits))
		}

		found := false
		for _, c := range envelope.Commits {
			if strings.ContainsRune(c.Subject, 0x1b) {
				t.Errorf("a decoded subject still carries ESC: %q", c.Subject)
			}
			if c.Subject != inertSubject {
				continue
			}
			found = true
			for i, ref := range c.Refs {
				assertNoControlRune(t, "decoded ref name", ref)
				if ref == "" {
					t.Errorf("refs[%d] is the empty string", i)
				}
			}
			for _, want := range []string{"semi;colon", "dollar-$(whoami)"} {
				if !containsRef(c.Refs, want) {
					t.Errorf("refs = %q, want them to include %q", c.Refs, want)
				}
			}
		}
		if !found {
			t.Fatalf("no commit carried the inert subject %q; the hostile commit was not rendered", inertSubject)
		}
	})

	for _, mode := range []string{"never", "always"} {
		t.Run("text color="+mode, func(t *testing.T) {
			stdout, stderr, code := runEf(t, repo, "log", "--color="+mode)
			if code != 0 {
				t.Fatalf("exit code %d, want 0; stderr: %s", code, stderr)
			}
			out := string(stdout)
			if mode == "always" {
				// Strip only the presenter's own well-formed SGR: styling is
				// allowed, an injected sequence is not.
				out = hostileSGR.ReplaceAllString(out, "")
			}
			assertNoControlRune(t, "text stdout", out)
			if !strings.Contains(out, inertSubject) {
				t.Errorf("the hostile commit's inert subject is missing from the text output")
			}
		})
	}
}

// TestHostilePlanningContentStaysInert is the second half of the adversarial
// proof: the same byte shapes the repository fixture plants in git, planted
// instead in `.planning/` — the tree the recap reads and trusts — must be just
// as inert on stdout in both output modes.
//
// The carriers are the positions the recap actually publishes: the ROADMAP's
// phase name (both modes), the STATE's position Status line and blocker
// sentence, the VERIFICATION truth-table verdict cell and the UAT item result
// cell (JSON; the text mode this plan ships prints only the phase list). The
// PLAN file carries the bytes in its title, in its body: a plan's body is
// deliberately never decoded, so that copy exists to prove nothing leaks from a
// file the parse declines to read rather than to be published itself.
//
// The payload is hostilePlanningPayload, and inertPlanningPayload is written
// out literally, never computed with the sanitizer under test, so the assertion
// stays independent of the implementation it proves.
func TestHostilePlanningContentStaysInert(t *testing.T) {
	repo := newTempRepo(t)
	planningFixture(t, repo)

	write := func(rel, content string) {
		t.Helper()
		path := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	write(".planning/ROADMAP.md",
		"# Roadmap\n\n## Phases\n\n- [ ] Phase 01: "+hostilePlanningPayload+"\n")
	write(".planning/STATE.md",
		"---\nphase: 01\n---\n\n# State\n\n"+
			"## Current Position\n\n"+
			"Phase: 01\nPlan: 01\nStatus: "+hostilePlanningPayload+"\n\n"+
			"## Blockers/Concerns\n\n"+
			"- "+hostilePlanningPayload+"\n")
	write(".planning/phases/01-fixture/01-01-PLAN.md",
		"# "+hostilePlanningPayload+"\n\nthe plan body is never decoded\n")
	write(".planning/phases/01-fixture/01-VERIFICATION.md",
		"---\nphase: \"01\"\nstatus: passed\nscore: 1/1\n---\n\n"+
			"# Verification\n\n"+
			"| # | Truth | Verdict | Evidence |\n"+
			"| --- | --- | --- | --- |\n"+
			"| 1 | the fixture carries hostile bytes | "+hostilePlanningPayload+" | the recap stays inert |\n")
	write(".planning/phases/01-fixture/01-UAT.md",
		"---\nphase: \"01\"\nstatus: complete\n---\n\n"+
			"# UAT\n\n"+
			"## Tests\n\n"+
			"### 1. The hostile result cell\n"+
			"expected: The recap publishes it sanitized.\n"+
			"result: "+hostilePlanningPayload+"\n")

	// Fixture self-check: every planted file really did store the hostile bytes,
	// so a green run cannot be the accidental result of a benign fixture.
	for _, rel := range []string{
		"ROADMAP.md",
		"STATE.md",
		"phases/01-fixture/01-01-PLAN.md",
		"phases/01-fixture/01-VERIFICATION.md",
		"phases/01-fixture/01-UAT.md",
	} {
		data, err := os.ReadFile(filepath.Join(repo, ".planning", filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read fixture %s: %v", rel, err)
		}
		if !strings.Contains(string(data), "\x1b[31m") {
			t.Fatalf("the fixture %s lost its escape bytes", rel)
		}
	}

	t.Run("json", func(t *testing.T) {
		stdout, stderr, code := runEf(t, repo, "recap", "--json")
		if code != 0 {
			t.Fatalf("exit code %d, want 0; stderr: %s", code, stderr)
		}
		assertNoControlRune(t, "json stdout", string(stdout))

		var envelope struct {
			State struct {
				Position struct {
					Status string `json:"status"`
				} `json:"position"`
				Blockers []string `json:"blockers"`
			} `json:"state"`
			Phases []struct {
				Name         string `json:"name"`
				Verification *struct {
					Truths []struct {
						Verdict string `json:"verdict"`
					} `json:"truths"`
				} `json:"verification"`
				UAT *struct {
					Items []struct {
						Result string `json:"result"`
					} `json:"items"`
				} `json:"uat"`
			} `json:"phases"`
		}
		if err := json.Unmarshal(stdout, &envelope); err != nil {
			t.Fatalf("stdout does not parse as one JSON object: %v", err)
		}

		// The non-vacuity half: the decoded model carries the sanitized payload
		// in every position the fixture planted it. A model that never reached
		// the presenter, or a fixture that overwrote the bytes, is red here.
		if len(envelope.Phases) != 1 {
			t.Fatalf("phases = %d, want the one hostile phase", len(envelope.Phases))
		}
		phase := envelope.Phases[0]
		if phase.Name != inertPlanningPayload {
			t.Errorf("phase name = %q, want the sanitized %q", phase.Name, inertPlanningPayload)
		}
		if got := envelope.State.Position.Status; got != inertPlanningPayload {
			t.Errorf("position status = %q, want the sanitized %q", got, inertPlanningPayload)
		}
		if len(envelope.State.Blockers) != 1 || envelope.State.Blockers[0] != inertPlanningPayload {
			t.Errorf("blockers = %q, want exactly the sanitized blocker %q", envelope.State.Blockers, inertPlanningPayload)
		}
		if phase.Verification == nil || len(phase.Verification.Truths) != 1 {
			t.Fatalf("verification = %+v, want the one decoded truth row", phase.Verification)
		}
		if got := phase.Verification.Truths[0].Verdict; got != inertPlanningPayload {
			t.Errorf("verdict = %q, want the sanitized %q", got, inertPlanningPayload)
		}
		if phase.UAT == nil || len(phase.UAT.Items) != 1 {
			t.Fatalf("uat = %+v, want the one decoded item", phase.UAT)
		}
		if got := phase.UAT.Items[0].Result; got != inertPlanningPayload {
			t.Errorf("uat result = %q, want the sanitized %q", got, inertPlanningPayload)
		}
	})

	for _, mode := range []string{"never", "always"} {
		t.Run("text color="+mode, func(t *testing.T) {
			stdout, stderr, code := runEf(t, repo, "recap", "--color="+mode)
			if code != 0 {
				t.Fatalf("exit code %d, want 0; stderr: %s", code, stderr)
			}
			out := string(stdout)
			if mode == "always" {
				// Strip only the presenter's own well-formed SGR: styling is
				// allowed, an injected sequence is not.
				out = hostileSGR.ReplaceAllString(out, "")
			}
			assertNoControlRune(t, "text stdout", out)
			if !strings.Contains(out, inertPlanningPayload) {
				t.Errorf("the sanitized hostile phase name is missing from the text output")
			}
		})
	}
}
