package test

import (
	"bytes"
	"debug/buildinfo"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildStaticBinary builds the real artifact through the CLI-03 gate —
// CGO_ENABLED=0 and -trimpath — into a throwaway path. The build inherits the
// normal environment because the Go toolchain needs HOME and GOCACHE; only the
// run below gets the minimal environment, which is what "no runtime dependency
// beyond the system git" is a claim about.
func buildStaticBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "efx-next-static")
	cmd := exec.Command("go", "build", "-trimpath", "-o", bin, filepath.Join("..", "cmd", "efx-next"))
	// The last occurrence of a duplicated key wins (os/exec semantics), so an
	// ambient CGO_ENABLED=1 cannot silently defeat the gate.
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Run(); err != nil {
		t.Fatalf("CGO_ENABLED=0 go build -trimpath ./cmd/efx-next: %v\n%s", err, output.String())
	}
	return bin
}

// assertCgoFreeBuildInfo reads the artifact's own embedded build record. The
// CGO_ENABLED setting travels inside the binary, so the check needs no platform
// tooling: `file` magic does not distinguish a cgo build on darwin/arm64
// (measured — both builds report the same Mach-O magic), and `otool`/`ldd` are
// platform-specific and brittle. A failure here means the build gate was
// bypassed or a cgo dependency crept in.
func assertCgoFreeBuildInfo(t *testing.T, bin string) {
	t.Helper()
	info, err := buildinfo.ReadFile(bin)
	if err != nil {
		t.Fatalf("read build info from %s: %v", bin, err)
	}
	found := false
	for _, s := range info.Settings {
		if s.Key == "CGO_ENABLED" {
			found = true
			if s.Value != "0" {
				t.Errorf("artifact records CGO_ENABLED=%s, want 0", s.Value)
			}
		}
	}
	if !found {
		t.Error("artifact records no CGO_ENABLED build setting; the cgo-free build cannot be verified")
	}
}

// minimalStaticEnv builds the exact environment the artifact is allowed to run
// under: the directory holding the system git plus the two canonical system
// directories on PATH, and a fresh HOME. Nothing is inherited — a dependency on
// any developer environment variable surfaces as a failed run instead of being
// masked by the ambient shell.
func minimalStaticEnv(t *testing.T) []string {
	t.Helper()
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("git is not on PATH: %v", err)
	}
	seen := make(map[string]bool)
	var dirs []string
	for _, dir := range []string{filepath.Dir(gitPath), "/usr/bin", "/bin"} {
		if !seen[dir] {
			seen[dir] = true
			dirs = append(dirs, dir)
		}
	}
	return []string{
		"PATH=" + strings.Join(dirs, string(os.PathListSeparator)),
		"HOME=" + t.TempDir(),
	}
}

// runWithEnv runs an explicit binary with an explicit, replaced environment.
// runEf and runEfEnv inherit the ambient environment; this one must not,
// because inheriting would defeat the minimal-environment premise.
func runWithEnv(t *testing.T, bin, dir string, env []string, args ...string) (stdout, stderr []byte, exitCode int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = env
	var out, errBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errBuf
	err := cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("run %s %v: %v", bin, args, err)
		}
		exitCode = exitErr.ExitCode()
	}
	return out.Bytes(), errBuf.Bytes(), exitCode
}

// TestStaticBinary proves CLI-03 on the build product: the artifact built with
// CGO_ENABLED=0 -trimpath runs correctly with no runtime dependency beyond the
// system git. The property belongs to the binary, not to the source, so it is
// asserted against a fresh build executed under env -i semantics inside a real
// scratch repository — the committed form of the recorded one-off proof.
func TestStaticBinary(t *testing.T) {
	bin := buildStaticBinary(t)

	t.Run("artifact records a cgo-free build", func(t *testing.T) {
		assertCgoFreeBuildInfo(t, bin)
	})

	t.Run("runs under a minimal environment with only the system git", func(t *testing.T) {
		repo := newTempRepo(t)
		commit(t, repo, "static check 2")
		commit(t, repo, "static check 3")

		stdout, stderr, code := runWithEnv(t, bin, repo, minimalStaticEnv(t), "log", "--json")
		if code != 0 {
			t.Fatalf("the static binary exited %d under a minimal environment, want 0; stderr: %s", code, stderr)
		}
		if len(stderr) != 0 {
			t.Errorf("the static binary wrote to stderr: %q", stderr)
		}
		if n := bytes.Count(stdout, []byte("\n")); n != 1 {
			t.Errorf("output holds %d newlines, want exactly 1 (one JSON envelope)", n)
		}

		var env contractEnvelope
		if err := json.Unmarshal(stdout, &env); err != nil {
			t.Fatalf("stdout does not parse as one JSON object: %v\nstdout: %s", err, stdout)
		}
		if env.SchemaVersion != 1 {
			t.Errorf("schemaVersion = %d, want the published 1", env.SchemaVersion)
		}
		if env.Head == nil {
			t.Error("head is JSON null in a repository with three commits")
		}
		if env.Count != 3 {
			t.Errorf("count = %d, want 3 (the fixture has three commits)", env.Count)
		}
		if env.Count != len(env.Commits) {
			t.Errorf("count = %d but the array holds %d commits", env.Count, len(env.Commits))
		}
	})
}
