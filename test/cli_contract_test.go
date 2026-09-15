package test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// sgrSequence matches the well-formed SGR sequences the text presenter emits
// (internal/render/text.go). Colour equivalence strips exactly these from the
// --color=always output and compares the remainder byte for byte, so styling
// is allowed to exist but is not allowed to change the logical content (D-05).
var sgrSequence = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// contractEnvelope decodes exactly the published fields of the `log --json`
// contract (D-06). Commits is a []json.RawMessage on purpose: an empty JSON
// array decodes to a non-nil empty slice while JSON null decodes to nil, so
// the empty-repository contract can distinguish the two — which is the whole
// point of the assertion.
type contractEnvelope struct {
	SchemaVersion int               `json:"schemaVersion"`
	Head          *string           `json:"head"`
	Count         int               `json:"count"`
	Commits       []json.RawMessage `json:"commits"`
}

// recapCoverage is the published coverage figure: the two halves and the
// percentage derived from them inside internal/gsd. It is a value type on
// purpose — an entity with no plans still publishes the three numbers, because
// the zero-plan figure is 100 over (0/0 plans) rather than an absence.
type recapCoverage struct {
	Plans     int `json:"plans"`
	Summaries int `json:"summaries"`
	Percent   int `json:"percent"`
}

// recapDivergence is one published D-09 disagreement: which question, what it
// is about, the artifact the declared side was written in, and both pairs.
type recapDivergence struct {
	Kind          string `json:"kind"`
	Subject       string `json:"subject"`
	Source        string `json:"source"`
	DerivedDone   int    `json:"derivedDone"`
	DerivedTotal  int    `json:"derivedTotal"`
	DeclaredDone  int    `json:"declaredDone"`
	DeclaredTotal int    `json:"declaredTotal"`
}

// recapPhase is the published per-phase projection, narrowed to the fields the
// contract and the live-tree inventories assert.
type recapPhase struct {
	ID           string        `json:"id"`
	Num          string        `json:"num"`
	Name         string        `json:"name"`
	Dir          string        `json:"dir"`
	Milestone    string        `json:"milestone"`
	Status       string        `json:"status"`
	PlanCount    int           `json:"planCount"`
	SummaryCount int           `json:"summaryCount"`
	Coverage     recapCoverage `json:"coverage"`
}

// recapProblem is the published problem record: a kind, a severity, a
// project-relative path and a sanitized message.
type recapProblem struct {
	File     string `json:"file"`
	Kind     string `json:"kind"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// recapMilestoneRef is one per-milestone ROADMAP file the parser found.
type recapMilestoneRef struct {
	Label string `json:"label"`
	File  string `json:"file"`
}

// recapContractEnvelope decodes exactly the published `recap --json` fields the
// suites assert. Phases and Problems are typed slices on purpose: an empty JSON
// array decodes to a non-nil empty slice while JSON null decodes to nil, so the
// no-planning-tree contract can distinguish the two — the same reason
// contractEnvelope's Commits is a slice rather than a count.
type recapContractEnvelope struct {
	SchemaVersion int `json:"schemaVersion"`
	Project       struct {
		Root        string `json:"root"`
		Milestone   string `json:"milestone"`
		HasPlanning bool   `json:"hasPlanning"`
		Layout      string `json:"layout"`
		Torn        bool   `json:"torn"`
	} `json:"project"`
	Roadmap struct {
		Layout     string              `json:"layout"`
		PhaseIDs   []json.RawMessage   `json:"phaseIds"`
		Milestones []recapMilestoneRef `json:"milestones"`
	} `json:"roadmap"`
	State struct {
		Status       string   `json:"status"`
		CurrentPhase string   `json:"currentPhase"`
		StoppedAt    string   `json:"stoppedAt"`
		Blockers     []string `json:"blockers"`
	} `json:"state"`
	Totals struct {
		Phases         int           `json:"phases"`
		CompletePhases int           `json:"completePhases"`
		Plans          int           `json:"plans"`
		Summaries      int           `json:"summaries"`
		Coverage       recapCoverage `json:"coverage"`
		Problems       int           `json:"problems"`
		ProblemsLow    int           `json:"problemsLow"`
		ProblemsMedium int           `json:"problemsMedium"`
		ProblemsHigh   int           `json:"problemsHigh"`
	} `json:"totals"`
	Phases []recapPhase `json:"phases"`
	// Divergences is typed rather than a count: JSON null decodes to nil while
	// [] decodes to an empty slice, so the contract can tell the two apart — the
	// same reason the log's commits list is a slice.
	Divergences []recapDivergence `json:"divergences"`
	Problems    []recapProblem    `json:"problems"`
}

// containsAnyGlyph reports whether s carries at least one of the text report's
// three phase glyphs. A colour-never capture that fails this check is a report
// whose only signal was an escape sequence (T-03-24).
func containsAnyGlyph(s string) bool {
	return strings.Contains(s, "✓") || strings.Contains(s, "▸") || strings.Contains(s, "○")
}

// runEfEnv is the environment-taking twin of runEf: one run of the built
// binary with extra entries appended to the inherited environment. The last
// occurrence of a duplicated key wins (os/exec semantics), so an appended
// value deliberately overrides an inherited one.
func runEfEnv(t *testing.T, dir string, env []string, args ...string) (stdout, stderr []byte, exitCode int) {
	t.Helper()
	cmd := exec.Command(efxBinary, args...)
	cmd.Dir = dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	var out, errBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errBuf
	err := cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("run %s %v: %v", efxBinary, args, err)
		}
		exitCode = exitErr.ExitCode()
	}
	return out.Bytes(), errBuf.Bytes(), exitCode
}

// commitDated creates an empty commit with a fixed date far in the past. The
// harness's commit helper cannot set the date (gitAt passes no environment),
// and the colour-equivalence assertion compares bytes, so the relative-date
// field must not race the "N seconds ago" ladder between two runs.
func commitDated(t *testing.T, dir, msg string) {
	t.Helper()
	cmd := exec.Command("git", "commit", "-q", "--allow-empty", "-m", msg)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_DATE=2001-02-03T04:05:06Z",
		"GIT_COMMITTER_DATE=2001-02-03T04:05:06Z",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("dated commit in %s: %v: %s", dir, err, out)
	}
}

// TestCLIContract freezes the published CLI edge-case and exit-code contract
// (D-05, D-09, D-11) as executable assertions against the built binary, so a
// later phase cannot silently break what scripts and agents already consume.
// One subtest per rule of the contract.
func TestCLIContract(t *testing.T) {
	t.Run("outside a repository", func(t *testing.T) {
		dir := t.TempDir()
		for _, args := range [][]string{{"log"}, {"log", "--json"}} {
			stdout, stderr, code := runEf(t, dir, args...)
			if code != 1 {
				t.Errorf("%v outside a repository: exit code %d, want 1", args, code)
			}
			if len(stdout) != 0 {
				t.Errorf("%v outside a repository: wrote %q to stdout, want nothing", args, stdout)
			}
			if len(stderr) == 0 {
				t.Errorf("%v outside a repository: stderr is empty, want a message", args)
			}
		}
	})

	t.Run("empty repository", func(t *testing.T) {
		repo := newUnbornRepo(t)

		stdout, stderr, code := runEf(t, repo, "log", "--json")
		if code != 0 {
			t.Fatalf("log --json on an unborn HEAD: exit code %d, want 0; stderr: %s", code, stderr)
		}
		if len(stderr) != 0 {
			t.Errorf("log --json on an unborn HEAD wrote to stderr: %q", stderr)
		}
		var env contractEnvelope
		if err := json.Unmarshal(stdout, &env); err != nil {
			t.Fatalf("stdout does not parse as one JSON object: %v", err)
		}
		if env.SchemaVersion != 1 {
			t.Errorf("schemaVersion = %d, want the published 1", env.SchemaVersion)
		}
		if env.Head != nil {
			t.Errorf("head = %q, want JSON null", *env.Head)
		}
		if !strings.Contains(string(stdout), `"head":null`) {
			t.Errorf("the envelope does not carry head:null: %s", stdout)
		}
		if env.Count != 0 {
			t.Errorf("count = %d, want 0", env.Count)
		}
		if env.Commits == nil {
			t.Error("commits decoded to nil; an empty repository must publish []")
		}
		if len(env.Commits) != 0 {
			t.Errorf("commits holds %d entries, want 0", len(env.Commits))
		}

		stdout, stderr, code = runEf(t, repo, "log")
		if code != 0 {
			t.Errorf("text mode on an unborn HEAD: exit code %d, want 0; stderr: %s", code, stderr)
		}
		if len(stdout) != 0 {
			t.Errorf("text mode on an unborn HEAD wrote %q to stdout, want nothing", stdout)
		}
	})

	// The shim writes a sentinel file and exits non-zero. If any rejected value
	// were acted on, the sentinel would exist; its absence proves the
	// validation happened before any git process was spawned (T-03-03), which
	// is a stronger claim than asserting the error message.
	t.Run("rejected window flags spawn no git process", func(t *testing.T) {
		shimDir := t.TempDir()
		dir := t.TempDir()
		path := []string{"PATH=" + shimDir + string(os.PathListSeparator) + os.Getenv("PATH")}

		cases := []struct {
			name string
			args []string
			flag string
		}{
			{"limit zero", []string{"log", "--limit", "0"}, "limit"},
			{"limit negative", []string{"log", "--limit", "-1"}, "limit"},
			{"skip negative", []string{"log", "--skip", "-1"}, "skip"},
			{"limit not an integer", []string{"log", "--limit", "abc"}, "limit"},
		}
		for i, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				sentinel := filepath.Join(dir, fmt.Sprintf("spawned-%d", i))
				script := "#!/bin/sh\n: > " + shellQuote(sentinel) + "\nexit 128\n"
				if err := os.WriteFile(filepath.Join(shimDir, "git"), []byte(script), 0o755); err != nil {
					t.Fatalf("write git shim: %v", err)
				}

				stdout, stderr, code := runEfEnv(t, dir, path, tc.args...)
				if code != 1 {
					t.Errorf("%v: exit code %d, want 1", tc.args, code)
				}
				if len(stdout) != 0 {
					t.Errorf("%v: wrote %q to stdout, want nothing", tc.args, stdout)
				}
				if !strings.Contains(string(stderr), tc.flag) {
					t.Errorf("%v: stderr does not name --%s: %q", tc.args, tc.flag, stderr)
				}
				if _, err := os.Stat(sentinel); err == nil {
					t.Errorf("%v: the git shim ran — a rejected value reached a git invocation", tc.args)
				} else if !errors.Is(err, fs.ErrNotExist) {
					t.Fatalf("stat sentinel: %v", err)
				}
			})
		}
	})

	t.Run("colour modes carry identical logical content", func(t *testing.T) {
		repo := newUnbornRepo(t)
		commitDated(t, repo, "dated commit")

		neverOut, _, code := runEf(t, repo, "log", "--color=never")
		if code != 0 {
			t.Fatalf("log --color=never: exit code %d, want 0", code)
		}
		alwaysOut, _, code := runEf(t, repo, "log", "--color=always")
		if code != 0 {
			t.Fatalf("log --color=always: exit code %d, want 0", code)
		}
		if !sgrSequence.Match(alwaysOut) {
			t.Fatal("--color=always wrote no SGR sequence: the equivalence assertion would be vacuous")
		}
		stripped := sgrSequence.ReplaceAll(alwaysOut, nil)
		if !bytes.Equal(stripped, neverOut) {
			t.Errorf("--color=always differs from --color=never beyond SGR:\nnever:    %q\nstripped: %q", neverOut, stripped)
		}

		// NO_COLOR changes the auto decision, never an explicit --color=always.
		noColorOut, _, code := runEfEnv(t, repo, []string{"NO_COLOR=1"}, "log", "--color=always")
		if code != 0 {
			t.Fatalf("log --color=always with NO_COLOR=1: exit code %d, want 0", code)
		}
		if !sgrSequence.Match(noColorOut) {
			t.Error("NO_COLOR=1 suppressed --color=always; an explicit mode must override the ambient decision")
		}
		if !bytes.Equal(sgrSequence.ReplaceAll(noColorOut, nil), neverOut) {
			t.Errorf("--color=always with NO_COLOR=1 differs from --color=never beyond SGR:\nnever:    %q\nstripped: %q", neverOut, sgrSequence.ReplaceAll(noColorOut, nil))
		}
	})

	// The --color=always case is the discriminating one: an implementation
	// that used Profile.Enabled as a stand-in for "stdout is a terminal" would
	// try to repaint into the pipe and exit 0, so this subtest pins the guard
	// to Profile.Terminal (D-11).
	t.Run("text follow without a terminal names --json", func(t *testing.T) {
		repo := newTempRepo(t)
		for _, args := range [][]string{
			{"log", "--follow"},
			{"log", "--follow", "--color=always"},
		} {
			stdout, stderr, code := runEf(t, repo, args...)
			if code != 1 {
				t.Errorf("%v with stdout redirected: exit code %d, want 1", args, code)
			}
			if !strings.Contains(string(stderr), "--json") {
				t.Errorf("%v with stdout redirected: stderr does not name --json: %q", args, stderr)
			}
			if len(stdout) != 0 {
				t.Errorf("%v with stdout redirected: wrote %q to stdout, want nothing", args, stdout)
			}
		}
	})

	// The recap group mirrors the log rules one for one — the same two-valued
	// exit contract, the same pre-git rejection proof, the same colour
	// equivalence — with one assertion the log's text mode does not need: the
	// glyphs must be present in the colour-never capture, because a report whose
	// only signal was colour would otherwise pass the equivalence check while
	// saying nothing (T-03-24).
	t.Run("recap outside a repository", func(t *testing.T) {
		dir := t.TempDir()
		for _, args := range [][]string{{"recap"}, {"recap", "--json"}} {
			stdout, stderr, code := runEf(t, dir, args...)
			if code != 1 {
				t.Errorf("%v outside a repository: exit code %d, want 1", args, code)
			}
			if len(stdout) != 0 {
				t.Errorf("%v outside a repository: wrote %q to stdout, want nothing", args, stdout)
			}
			if len(stderr) == 0 {
				t.Errorf("%v outside a repository: stderr is empty, want a message", args)
			}
		}
	})

	t.Run("recap on a repository with no planning tree", func(t *testing.T) {
		repo := newUnbornRepo(t)

		stdout, stderr, code := runEf(t, repo, "recap", "--json")
		if code != 0 {
			t.Fatalf("recap --json with no .planning/: exit code %d, want 0; stderr: %s", code, stderr)
		}
		if len(stderr) != 0 {
			t.Errorf("recap --json with no .planning/ wrote to stderr: %q", stderr)
		}
		if n := bytes.Count(stdout, []byte("\n")); n != 1 {
			t.Errorf("output holds %d newlines, want exactly 1 (one JSON object)", n)
		}
		var env recapContractEnvelope
		if err := json.Unmarshal(stdout, &env); err != nil {
			t.Fatalf("stdout does not parse as one JSON object: %v", err)
		}
		if env.SchemaVersion != 1 {
			t.Errorf("schemaVersion = %d, want the published 1", env.SchemaVersion)
		}
		if env.Project.HasPlanning {
			t.Error("hasPlanning = true in a repository with no .planning/")
		}
		if env.Phases == nil {
			t.Error("phases decoded to nil; a repository with no planning tree must publish []")
		}
		if len(env.Phases) != 0 {
			t.Errorf("phases holds %d entries, want 0", len(env.Phases))
		}
		if env.Problems == nil {
			t.Error("problems decoded to nil; D-04 requires the key present even when clean")
		}
		if len(env.Problems) != 0 {
			t.Errorf("problems holds %d entries, want 0", len(env.Problems))
		}
		if !strings.Contains(string(stdout), `"phases":[]`) {
			t.Errorf("the envelope does not carry phases:[]: %s", stdout)
		}
		if !strings.Contains(string(stdout), `"problems":[]`) {
			t.Errorf("the envelope does not carry problems:[]: %s", stdout)
		}

		stdout, stderr, code = runEf(t, repo, "recap")
		if code != 0 {
			t.Errorf("recap text mode with no .planning/: exit code %d, want 0; stderr: %s", code, stderr)
		}
		if len(stderr) != 0 {
			t.Errorf("recap text mode with no .planning/ wrote to stderr: %q", stderr)
		}
		for _, heading := range []string{"Position", "Phases", "Attention"} {
			if !strings.Contains(string(stdout), "\n"+heading+"\n") {
				t.Errorf("the report lacks the %s section:\n%s", heading, stdout)
			}
		}
		if !strings.Contains(string(stdout), "\n  no phases\n") {
			t.Errorf("the report lacks the no-phases Position form:\n%s", stdout)
		}
	})

	// The shim writes a sentinel file and exits non-zero: its absence proves the
	// rejection happened before any git process was spawned (T-03-03), a stronger
	// claim than the error message alone. An unrecognised --color value is
	// deliberately NOT among the rejected invocations: ProfileFrom's documented
	// contract is that an unrecognised mode behaves as auto (internal/render/
	// color.go), so the proof uses invocations the flag set itself rejects.
	t.Run("recap rejects a bad invocation before spawning git", func(t *testing.T) {
		shimDir := t.TempDir()
		dir := t.TempDir()
		path := []string{"PATH=" + shimDir + string(os.PathListSeparator) + os.Getenv("PATH")}

		cases := []struct {
			name string
			args []string
			word string
		}{
			{"missing colour value", []string{"recap", "--color"}, "color"},
			{"flag the subcommand does not take", []string{"recap", "--limit", "0"}, "limit"},
			{"trailing argument", []string{"recap", "bogus"}, "bogus"},
		}
		for i, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				sentinel := filepath.Join(dir, fmt.Sprintf("recap-spawned-%d", i))
				script := "#!/bin/sh\n: > " + shellQuote(sentinel) + "\nexit 128\n"
				if err := os.WriteFile(filepath.Join(shimDir, "git"), []byte(script), 0o755); err != nil {
					t.Fatalf("write git shim: %v", err)
				}

				stdout, stderr, code := runEfEnv(t, dir, path, tc.args...)
				if code != 1 {
					t.Errorf("%v: exit code %d, want 1", tc.args, code)
				}
				if len(stdout) != 0 {
					t.Errorf("%v: wrote %q to stdout, want nothing", tc.args, stdout)
				}
				if !strings.Contains(string(stderr), tc.word) {
					t.Errorf("%v: stderr does not name %q: %q", tc.args, tc.word, stderr)
				}
				if _, err := os.Stat(sentinel); err == nil {
					t.Errorf("%v: the git shim ran — a rejected invocation reached a git process", tc.args)
				} else if !errors.Is(err, fs.ErrNotExist) {
					t.Fatalf("stat sentinel: %v", err)
				}
			})
		}
	})

	t.Run("recap colour modes carry identical logical content", func(t *testing.T) {
		repo := newTempRepo(t)
		planningFixture(t, repo)

		neverOut, stderr, code := runEf(t, repo, "recap", "--color=never")
		if code != 0 {
			t.Fatalf("recap --color=never: exit code %d, want 0; stderr: %s", code, stderr)
		}
		alwaysOut, _, code := runEf(t, repo, "recap", "--color=always")
		if code != 0 {
			t.Fatalf("recap --color=always: exit code %d, want 0", code)
		}
		if !sgrSequence.Match(alwaysOut) {
			t.Fatal("recap --color=always wrote no SGR sequence: the equivalence assertion would be vacuous")
		}
		stripped := sgrSequence.ReplaceAll(alwaysOut, nil)
		if !bytes.Equal(stripped, neverOut) {
			t.Errorf("recap --color=always differs from --color=never beyond SGR:\nnever:    %q\nstripped: %q", neverOut, stripped)
		}

		// NO_COLOR changes the auto decision, never an explicit --color=always.
		noColorOut, _, code := runEfEnv(t, repo, []string{"NO_COLOR=1"}, "recap", "--color=always")
		if code != 0 {
			t.Fatalf("recap --color=always with NO_COLOR=1: exit code %d, want 0", code)
		}
		if !sgrSequence.Match(noColorOut) {
			t.Error("NO_COLOR=1 suppressed --color=always; an explicit mode must override the ambient decision")
		}
		if !bytes.Equal(sgrSequence.ReplaceAll(noColorOut, nil), neverOut) {
			t.Errorf("recap --color=always with NO_COLOR=1 differs from --color=never beyond SGR:\nnever:    %q\nstripped: %q", neverOut, sgrSequence.ReplaceAll(noColorOut, nil))
		}

		// The glyphs are the report's own signal, never an escape sequence.
		if !containsAnyGlyph(string(neverOut)) {
			t.Errorf("the colour-never capture carries no phase glyph; the report says nothing without SGR:\n%s", neverOut)
		}
		for _, heading := range []string{"Position", "Phases", "Attention"} {
			if !strings.Contains(string(neverOut), "\n"+heading+"\n") {
				t.Errorf("the colour-never capture lacks the %s section:\n%s", heading, neverOut)
			}
		}
	})

	t.Run("envelope shape", func(t *testing.T) {
		repo := newTempRepo(t)

		stdout, stderr, code := runEf(t, repo, "log", "--json")
		if code != 0 {
			t.Fatalf("log --json: exit code %d, want 0; stderr: %s", code, stderr)
		}
		if len(stderr) != 0 {
			t.Errorf("log --json wrote to stderr: %q", stderr)
		}
		if n := bytes.Count(stdout, []byte("\n")); n != 1 {
			t.Errorf("output holds %d newlines, want exactly 1 (one JSON object)", n)
		}
		var env contractEnvelope
		if err := json.Unmarshal(stdout, &env); err != nil {
			t.Fatalf("stdout does not parse as one JSON object: %v", err)
		}
		if env.SchemaVersion != 1 {
			t.Errorf("schemaVersion = %d, want the published 1", env.SchemaVersion)
		}
		if env.Head == nil {
			t.Error("head is JSON null in a repository with a commit")
		}
		if env.Count != len(env.Commits) {
			t.Errorf("count = %d but the array holds %d commits", env.Count, len(env.Commits))
		}
		if env.Count == 0 {
			t.Error("the envelope holds no commits; the fixture or the default limit is broken")
		}
	})
}

// TestRecapJSONDivergence is KPI-01's end-to-end leg: one run of the built
// binary against a real repository whose STATE.md declares progress the
// artifacts contradict. It proves the whole route in one pass — derivation in
// internal/gsd, projection in internal/render, publication through the CLI —
// and it asserts the precedence rule's direction: the derived pair is the
// artifact-derived figure, never the declared number wearing its name (D-09).
func TestRecapJSONDivergence(t *testing.T) {
	repo := newTempRepo(t)
	writeRecapFixture(t, repo, recapDivergingState())

	stdout, stderr, code := runEf(t, repo, "recap", "--json")
	if code != 0 {
		t.Fatalf("recap --json: exit code %d, want 0; stderr: %s", code, stderr)
	}
	if len(stderr) != 0 {
		t.Errorf("recap --json wrote to stderr: %q", stderr)
	}
	if bytes.Contains(stdout, []byte(`"divergences":null`)) {
		t.Fatalf("divergences marshalled as null, want [] or the entries: %s", stdout)
	}

	var env recapContractEnvelope
	if err := json.Unmarshal(stdout, &env); err != nil {
		t.Fatalf("stdout does not parse as one JSON object: %v", err)
	}

	// The artifacts: two phases, one complete, one summary over two plans.
	if env.Totals.Phases != 2 || env.Totals.CompletePhases != 1 ||
		env.Totals.Plans != 2 || env.Totals.Summaries != 1 {
		t.Errorf("totals = %d phases (%d complete) / %d plans (%d summaries), want the counted 2 (1) / 2 (1)",
			env.Totals.Phases, env.Totals.CompletePhases, env.Totals.Plans, env.Totals.Summaries)
	}
	if want := (recapCoverage{Plans: 2, Summaries: 1, Percent: 50}); env.Totals.Coverage != want {
		t.Errorf("totals.coverage = %+v, want %+v (the floor of 1 over 2)", env.Totals.Coverage, want)
	}

	// The per-phase figure rides the phase object, so a reader never reduces the
	// plan list to find it.
	if len(env.Phases) != 2 {
		t.Fatalf("phases = %d, want the 2 inventoried", len(env.Phases))
	}
	for _, tc := range []struct {
		id   string
		want recapCoverage
	}{
		{"1", recapCoverage{Plans: 1, Summaries: 1, Percent: 100}},
		{"2", recapCoverage{Plans: 1, Summaries: 0, Percent: 0}},
	} {
		found := false
		for _, p := range env.Phases {
			if p.ID != tc.id {
				continue
			}
			found = true
			if p.Coverage != tc.want {
				t.Errorf("phase %s coverage = %+v, want %+v", tc.id, p.Coverage, tc.want)
			}
		}
		if !found {
			t.Errorf("phase %s is not in the published inventory", tc.id)
		}
	}

	// STATE.md claims 4 of 5 phases and 8 of 9 plans; the artifacts hold 1 of 2
	// and 1 of 2. Both ratios are published, phases first, with the declared side
	// carried verbatim.
	want := []recapDivergence{
		{
			Kind: "counts", Subject: "phases", Source: ".planning/STATE.md",
			DerivedDone: 1, DerivedTotal: 2, DeclaredDone: 4, DeclaredTotal: 5,
		},
		{
			Kind: "counts", Subject: "plans", Source: ".planning/STATE.md",
			DerivedDone: 1, DerivedTotal: 2, DeclaredDone: 8, DeclaredTotal: 9,
		},
	}
	if len(env.Divergences) != len(want) {
		t.Fatalf("divergences = %+v, want the two disagreeing ratios", env.Divergences)
	}
	for i, w := range want {
		if env.Divergences[i] != w {
			t.Errorf("divergences[%d] = %+v, want %+v", i, env.Divergences[i], w)
		}
	}

	// The agreement arm: the same tree with a STATE.md that matches its
	// artifacts publishes an empty list and never a null.
	writeRecapFixture(t, repo, recapAgreeingState())
	stdout, stderr, code = runEf(t, repo, "recap", "--json")
	if code != 0 {
		t.Fatalf("recap --json after the agreeing rewrite: exit code %d, want 0; stderr: %s", code, stderr)
	}
	if !bytes.Contains(stdout, []byte(`"divergences":[]`)) {
		t.Errorf("an agreeing project does not publish divergences:[]: %s", stdout)
	}
	if err := json.Unmarshal(stdout, &env); err != nil {
		t.Fatalf("stdout does not parse as one JSON object: %v", err)
	}
	if env.Divergences == nil || len(env.Divergences) != 0 {
		t.Errorf("divergences = %#v, want an empty non-nil list", env.Divergences)
	}

	// D-13's boundary, tested behaviourally rather than by inspecting the types
	// (T-05-28). The measured figures the dashboard shows are functions of the
	// working tree and of HEAD, so a serialized surface that had quietly
	// acquired one would move when either moved. This arm moves both — a tracked
	// file edited in place, a file no commit knows about, and then a real commit
	// — and asserts the envelope and the text mirror are byte-identical across
	// it, in both directions and at both moves.
	//
	// The assertion is the one that catches a future change threading a measured
	// value into the derived model to reuse its formatting, which is why it is
	// made here rather than left to the type boundary alone: the repository the
	// fixture lives in has a commit, a tracked file a lines-of-code walk would
	// count and, after the first move, a dirty tree the git state would report —
	// so there is no state in which these outputs are identical because there was
	// nothing to measure.
	jsonBefore, _, code := runEf(t, repo, "recap", "--json")
	if code != 0 {
		t.Fatalf("recap --json before the measured moves: exit code %d, want 0", code)
	}
	textBefore, _, code := runEf(t, repo, "recap")
	if code != 0 {
		t.Fatalf("recap before the measured moves: exit code %d, want 0", code)
	}
	if len(jsonBefore) == 0 || len(textBefore) == 0 {
		t.Fatal("a surface wrote nothing, so the byte-identity below would be vacuous")
	}

	saveWorkingTreeFile(t, repo)
	if err := os.WriteFile(filepath.Join(repo, "untracked-code.go"),
		[]byte("package untracked\n\n// counted nowhere until a walk is asked for it\n"), 0o644); err != nil {
		t.Fatalf("write the untracked file: %v", err)
	}
	jsonDirty, _, code := runEf(t, repo, "recap", "--json")
	if code != 0 {
		t.Fatalf("recap --json over a dirty tree: exit code %d, want 0", code)
	}
	if !bytes.Equal(jsonBefore, jsonDirty) {
		t.Errorf("recap --json moved when the working tree moved, so a measured value reached the envelope (D-13):\n%s\n---\n%s",
			jsonBefore, jsonDirty)
	}
	textDirty, _, code := runEf(t, repo, "recap")
	if code != 0 {
		t.Fatalf("recap over a dirty tree: exit code %d, want 0", code)
	}
	if !bytes.Equal(textBefore, textDirty) {
		t.Errorf("the text mirror moved when the working tree moved (D-13):\n%s\n---\n%s", textBefore, textDirty)
	}

	commit(t, repo, "a commit the measured figures would follow")
	jsonCommitted, _, code := runEf(t, repo, "recap", "--json")
	if code != 0 {
		t.Fatalf("recap --json after the commit: exit code %d, want 0", code)
	}
	if !bytes.Equal(jsonBefore, jsonCommitted) {
		t.Errorf("recap --json moved when HEAD moved, so a measured value reached the envelope (D-13):\n%s\n---\n%s",
			jsonBefore, jsonCommitted)
	}
	textCommitted, _, code := runEf(t, repo, "recap")
	if code != 0 {
		t.Fatalf("recap after the commit: exit code %d, want 0", code)
	}
	if !bytes.Equal(textBefore, textCommitted) {
		t.Errorf("the text mirror moved when HEAD moved (D-13):\n%s\n---\n%s", textBefore, textCommitted)
	}
}

// writeRecapFixture plants a two-phase `.planning/` tree in repo, replacing any
// tree already there. Phase 1 is complete, phase 2 is mid-execution; the
// STATE.md is the caller's, because that is the only half the divergence tests
// vary.
func writeRecapFixture(t *testing.T, repo, state string) {
	t.Helper()
	files := map[string]string{
		".planning/ROADMAP.md":                       "# Roadmap\n\n## Phases\n\n- [ ] Phase 1: Alpha\n- [ ] Phase 2: Bravo\n",
		".planning/STATE.md":                         state,
		".planning/phases/01-alpha/01-01-PLAN.md":    "# Plan\n",
		".planning/phases/01-alpha/01-01-SUMMARY.md": "# Summary\n",
		".planning/phases/02-bravo/02-01-PLAN.md":    "# Plan\n",
	}
	for rel, content := range files {
		path := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir for %s: %v", rel, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
}

// recapDivergingState is STATE.md claiming more progress than the artifacts
// hold: 4 of 5 phases and 8 of 9 plans against the derived 1 of 2 and 1 of 2.
func recapDivergingState() string {
	return "---\nstatus: executing\nprogress:\n" +
		"  total_phases: 5\n  completed_phases: 4\n  total_plans: 9\n  completed_plans: 8\n" +
		"---\n\n# Project State\n"
}

// recapAgreeingState is the same file declaring exactly what the artifacts
// yield: 1 of 2 phases and 1 of 2 plans.
func recapAgreeingState() string {
	return "---\nstatus: executing\nprogress:\n" +
		"  total_phases: 2\n  completed_phases: 1\n  total_plans: 2\n  completed_plans: 1\n" +
		"---\n\n# Project State\n"
}
