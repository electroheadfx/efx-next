package test

import (
	"encoding/json"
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
