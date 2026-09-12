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
