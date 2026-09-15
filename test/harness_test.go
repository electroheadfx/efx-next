// Package test holds efx-next's end-to-end integration tests. They drive the
// built binary as a subprocess against real temporary repositories: the
// phase's whole risk surface is git and kqueue behaviour, so mocking either
// would only test the mock.
package test

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// efxBinary is the binary under test, built once for the whole package.
var efxBinary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "efx-next-bin-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "harness: temp dir: %v\n", err)
		os.Exit(1)
	}
	efxBinary = filepath.Join(dir, "efx-next")
	build := exec.Command("go", "build", "-o", efxBinary, filepath.Join("..", "cmd", "efx-next"))
	build.Stdout = os.Stderr
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "harness: build %s: %v\n", efxBinary, err)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// gitAt runs one git command in dir and fails the test on a non-zero exit.
func gitAt(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v: %s", args, dir, err, out)
	}
	return string(out)
}

// newTempRepo creates a throwaway repository with one commit and returns its
// worktree root.
func newTempRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	gitAt(t, dir, "init", "-q", "-b", "main")
	gitAt(t, dir, "config", "user.email", "harness@example.com")
	gitAt(t, dir, "config", "user.name", "Harness")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("fixture\n"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	gitAt(t, dir, "add", "README.md")
	gitAt(t, dir, "commit", "-q", "-m", "initial commit")
	return dir
}

// newUnbornRepo creates a throwaway repository with no commits: a fresh
// `git init` whose HEAD does not resolve yet (D-09's head: null case).
func newUnbornRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	gitAt(t, dir, "init", "-q", "-b", "main")
	gitAt(t, dir, "config", "user.email", "harness@example.com")
	gitAt(t, dir, "config", "user.name", "Harness")
	return dir
}

// commit makes a real commit: a file is written, staged and committed, so the
// index, the reflog and the branch ref all move the way they do for a user.
func commit(t *testing.T, dir, msg string) {
	t.Helper()
	name := fmt.Sprintf("file-%d.txt", time.Now().UnixNano())
	if err := os.WriteFile(filepath.Join(dir, name), []byte(msg+"\n"), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	gitAt(t, dir, "add", name)
	gitAt(t, dir, "commit", "-q", "-m", msg)
}

func createBranch(t *testing.T, dir, name string) {
	t.Helper()
	gitAt(t, dir, "branch", name)
}

func checkout(t *testing.T, dir, ref string) {
	t.Helper()
	gitAt(t, dir, "checkout", "-q", ref)
}

func tag(t *testing.T, dir, name string) {
	t.Helper()
	gitAt(t, dir, "tag", name)
}

// gitGC rewrites the object store and moves every loose ref into packed-refs,
// which must be invisible to the follower's fingerprint.
func gitGC(t *testing.T, dir string) {
	t.Helper()
	gitAt(t, dir, "gc", "--prune=now")
}

// saveWorkingTreeFile edits a tracked file without staging it: a plain
// working-tree save, which must produce zero .git events and zero refreshes.
func saveWorkingTreeFile(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "README.md")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	if _, err := f.WriteString("working tree edit\n"); err != nil {
		f.Close()
		t.Fatalf("write %s: %v", path, err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close %s: %v", path, err)
	}
}

// runEf runs the built binary once in dir and returns its streams and exit
// code. dir is explicit because every invocation must run inside a specific
// repository: the binary resolves the repository from its working directory.
func runEf(t *testing.T, dir string, args ...string) (stdout, stderr []byte, exitCode int) {
	t.Helper()
	cmd := exec.Command(efxBinary, args...)
	cmd.Dir = dir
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

// lockedBuffer is a goroutine-safe io.Writer: the child's stderr is copied by
// the exec package while the test may read it.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// child is a running efx-next subprocess whose stdout is consumed line by line
// on a channel and whose stderr is drained in the background, so a full pipe
// can never deadlock the child.
type child struct {
	cmd    *exec.Cmd
	cancel context.CancelFunc
	lines  <-chan string
	stderr *lockedBuffer

	mu      sync.Mutex
	waitErr error
	waitCh  chan struct{}
}

// startChild starts the built binary in dir and returns the running child. It
// is registered for cleanup: t.Cleanup stops and reaps it.
func startChild(t *testing.T, dir string, args ...string) *child {
	t.Helper()
	return startChildEnv(t, dir, nil, args...)
}

// startChildEnv is startChild with extra environment entries appended, so a
// test can put a shim in front of git on the child's PATH.
func startChildEnv(t *testing.T, dir string, env []string, args ...string) *child {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	pr, pw, err := os.Pipe()
	if err != nil {
		cancel()
		t.Fatalf("pipe: %v", err)
	}
	cmd := exec.CommandContext(ctx, efxBinary, args...)
	cmd.Dir = dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdout = pw
	stderr := &lockedBuffer{}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		pw.Close()
		pr.Close()
		cancel()
		t.Fatalf("start %s %v: %v", efxBinary, args, err)
	}
	// The parent keeps only the read end, so the scanner sees EOF when the
	// child exits. cmd.Wait does not own this pipe.
	if err := pw.Close(); err != nil {
		t.Fatalf("close write end: %v", err)
	}

	c := &child{cmd: cmd, cancel: cancel, stderr: stderr, waitCh: make(chan struct{})}
	lines := make(chan string, 4096)
	c.lines = lines
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for sc.Scan() {
			lines <- sc.Text()
		}
		pr.Close()
	}()
	go func() {
		err := cmd.Wait()
		c.mu.Lock()
		c.waitErr = err
		c.mu.Unlock()
		close(c.waitCh)
	}()
	t.Cleanup(c.stop)
	return c
}

// stop terminates the child and waits for it to be reaped. It is idempotent.
func (c *child) stop() {
	c.cancel()
	select {
	case <-c.waitCh:
	case <-time.After(5 * time.Second):
	}
}

// waitForExit waits until the child has exited and returns Wait's error.
func (c *child) waitForExit(t *testing.T, timeout time.Duration) error {
	t.Helper()
	select {
	case <-c.waitCh:
	case <-time.After(timeout):
		t.Fatalf("the child was still running after %v", timeout)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.waitErr
}

// exitCode waits for the child to exit and returns its exit code.
func (c *child) exitCode(t *testing.T) int {
	t.Helper()
	err := c.waitForExit(t, 10*time.Second)
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("the child did not exit cleanly: %v", err)
	}
	return exitErr.ExitCode()
}

// stderrText returns everything the child has written to stderr so far.
func (c *child) stderrText() string { return c.stderr.String() }

// nextLine waits for the next stdout line and fails on the deadline.
func (c *child) nextLine(t *testing.T, timeout time.Duration) string {
	t.Helper()
	select {
	case line, ok := <-c.lines:
		if !ok {
			t.Fatal("the output stream ended before a line arrived")
		}
		return line
	case <-time.After(timeout):
		t.Fatalf("no output line within %v", timeout)
		return ""
	}
}

// noLineWithin asserts that no stdout line arrives during the quiet period and
// that the child is still running at the end of it: every caller of this
// helper expects a live follower, so a closed stream is itself a failure.
func (c *child) noLineWithin(t *testing.T, quiet time.Duration) {
	t.Helper()
	timer := time.NewTimer(quiet)
	defer timer.Stop()
	select {
	case line, ok := <-c.lines:
		if ok {
			t.Fatalf("unexpected output line %q within %v", line, quiet)
		}
		t.Fatal("the child exited while it was expected to stay alive")
	case <-timer.C:
	}
	select {
	case <-c.waitCh:
		t.Fatal("the child exited while it was expected to stay alive")
	default:
	}
}

// pid is the pid of the binary a PTY session runs, read from the pidfile the
// session's payload wrote before exec'ing it. It is a method on ptySession (the
// type lives in tui_pty_test.go) and it lives here because a failure that
// claims a process survived has to name it: "something was still alive" is not
// actionable, and the pid is what makes the survivor identifiable by hand after
// the test has reported it.
func (s *ptySession) pid(t *testing.T) int {
	t.Helper()
	raw, err := os.ReadFile(s.pidfile)
	if err != nil {
		t.Fatalf("read pidfile: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatalf("parse pid %q: %v", raw, err)
	}
	return pid
}
