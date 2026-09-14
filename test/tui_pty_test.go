package test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The renderer's alt-screen transition is the observable proof that the TUI
// took the terminal over and, on the way out, gave it back: both tests here key
// on the pair.
const (
	altScreenEnter = "\x1b[?1049h"
	altScreenLeave = "\x1b[?1049l"
)

// scriptPath is the only PTY this harness uses. BSD script gives the child a
// real tty and propagates its exit status, which is exactly the contract under
// test, and it is already on every host the binary targets — a third-party pty
// module would put a dependency in go.mod the plan forbids.
const scriptPath = "/usr/bin/script"

// TestTUINonTTYRefusal pins CLI-01's guard order: with stdout redirected the
// interactive view is refused before any git fork, so the refusal names the
// terminal rather than the repository even when the working directory is not a
// repository at all.
func TestTUINonTTYRefusal(t *testing.T) {
	// The whole refusal, not a fragment of it: the copy names the machine-
	// readable mode the redirected caller should use instead.
	const want = "efx-next: the interactive view needs a terminal; use efx-next log or efx-next log --json"

	t.Run("inside a repository", func(t *testing.T) {
		stdout, stderr, code := runEf(t, newTempRepo(t))
		if code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		if len(stdout) != 0 {
			t.Fatalf("a refused run wrote %d bytes to stdout: %q", len(stdout), stdout)
		}
		if !strings.Contains(string(stderr), want) {
			t.Fatalf("stderr does not carry the terminal refusal verbatim:\n%s", stderr)
		}
	})

	t.Run("guard precedes discovery", func(t *testing.T) {
		stdout, stderr, code := runEf(t, t.TempDir())
		if code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		if len(stdout) != 0 {
			t.Fatalf("a refused run wrote %d bytes to stdout: %q", len(stdout), stdout)
		}
		if !strings.Contains(string(stderr), want) {
			t.Fatalf("the terminal guard did not fire first:\n%s", stderr)
		}
		if strings.Contains(string(stderr), "not a git repository") {
			t.Fatalf("discovery ran before the terminal guard: %s", stderr)
		}
	})
}

// TestTerminalRestore is T-02-02's observable half: after a normal quit and
// after a real SIGINT the alt screen is left again, so the terminal is handed
// back in both cases. Both subtests run the binary under a genuine PTY.
func TestTerminalRestore(t *testing.T) {
	// assertTranscript holds the shared contract: both transitions present in
	// the session's own typescript.
	assertTranscript := func(t *testing.T, s *ptySession) {
		t.Helper()
		ts := s.transcript(t)
		if !strings.Contains(ts, altScreenEnter) {
			t.Fatalf("the session never entered the alt screen:\n%q", ts)
		}
		if !strings.Contains(ts, altScreenLeave) {
			t.Fatalf("the session never left the alt screen:\n%q", ts)
		}
	}

	t.Run("q restores the terminal", func(t *testing.T) {
		s := startPTY(t, newTempRepo(t))
		s.waitForOutput(t, altScreenEnter, 10*time.Second)
		s.waitForOutput(t, "help", 10*time.Second)
		if _, err := io.WriteString(s.stdin, "q"); err != nil {
			t.Fatalf("write q: %v", err)
		}
		if code := s.waitExit(t, 10*time.Second); code != 0 {
			t.Fatalf("exit = %d, want 0", code)
		}
		assertTranscript(t, s)
	})

	t.Run("SIGINT restores the terminal", func(t *testing.T) {
		s := startPTY(t, newTempRepo(t))
		s.waitForOutput(t, altScreenEnter, 10*time.Second)
		s.signal(t, syscall.SIGINT)
		if code := s.waitExit(t, 10*time.Second); code != 0 {
			t.Fatalf("exit = %d, want 0", code)
		}
		assertTranscript(t, s)
	})
}

// ptySession is one `script`-wrapped run of the built binary. Its stdout is
// drained on a goroutine into a buffer so a test can wait for a byte pattern
// before writing input, and the child's pid is read from the pidfile the shell
// payload wrote before exec'ing it.
type ptySession struct {
	cmd        *exec.Cmd
	stdin      io.WriteCloser
	typescript string
	pidfile    string

	mu  sync.Mutex
	out bytes.Buffer
	err error
	// notify is closed and replaced on every write, so a waiter sleeps in a
	// select instead of polling the buffer on a timer.
	notify chan struct{}

	done chan struct{}
}

// append stores one chunk of session output and wakes any waiter.
func (s *ptySession) append(p []byte) {
	s.mu.Lock()
	s.out.Write(p)
	close(s.notify)
	s.notify = make(chan struct{})
	s.mu.Unlock()
}

// startPTY runs the binary under a real tty in dir. The payload sets a 24x80
// window before exec'ing the binary, without which the PTY would report 0x0
// and the renderer would clip every frame.
func startPTY(t *testing.T, dir string) *ptySession {
	t.Helper()
	if _, err := os.Stat(scriptPath); err != nil {
		t.Skipf("no %s on this host, so the PTY contract cannot be exercised", scriptPath)
	}

	tmp := t.TempDir()
	s := &ptySession{
		typescript: filepath.Join(tmp, "session.ts"),
		pidfile:    filepath.Join(tmp, "child.pid"),
		notify:     make(chan struct{}),
		done:       make(chan struct{}),
	}

	// $$ is the shell's own pid and exec keeps it, so the pidfile names the
	// binary's process and a signal reaches it without racing a process lookup.
	// t.TempDir() paths carry no shell metacharacters.
	payload := fmt.Sprintf("echo $$ > %s; stty rows 24 cols 80 2>/dev/null; exec %s", s.pidfile, efxBinary)
	cmd := exec.Command(scriptPath, "-q", s.typescript, "/bin/sh", "-c", payload)
	cmd.Dir = dir

	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("stdin pipe: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	cmd.Stderr = &lockedBuffer{}
	s.cmd, s.stdin = cmd, stdin

	if err := cmd.Start(); err != nil {
		t.Fatalf("start %s: %v", scriptPath, err)
	}

	go func() {
		defer close(s.done)
		buf := make([]byte, 4096)
		for {
			n, err := stdout.Read(buf)
			if n > 0 {
				s.append(buf[:n])
			}
			if err != nil {
				break
			}
		}
		waitErr := cmd.Wait()
		s.mu.Lock()
		s.err = waitErr
		s.mu.Unlock()
	}()

	t.Cleanup(func() {
		select {
		case <-s.done:
		default:
			_ = cmd.Process.Kill()
			<-s.done
		}
	})
	return s
}

// snapshot is the session output so far, safe to read at any time.
func (s *ptySession) snapshot() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.out.String()
}

// waitForOutput blocks until the session's stdout carries want. It waits on the
// writer's notification rather than polling, and the timer is a deadline that
// fails the test, never a synchronization step: watching the byte stream is
// what makes the later input write race-free, because the pattern can only
// appear once the program's startup is complete.
func (s *ptySession) waitForOutput(t *testing.T, want string, timeout time.Duration) {
	t.Helper()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		s.mu.Lock()
		seen := strings.Contains(s.out.String(), want)
		notify := s.notify
		s.mu.Unlock()
		if seen {
			return
		}
		select {
		case <-notify:
		case <-s.done:
			t.Fatalf("the session ended before %q appeared:\n%q", want, s.snapshot())
		case <-deadline.C:
			t.Fatalf("no %q in the session output within %v:\n%q", want, timeout, s.snapshot())
		}
	}
}

// mark is a position in the session's output stream, taken before driving a leg
// whose target pattern the session has already displayed earlier.
func (s *ptySession) mark() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.out.Len()
}

// waitForOutputAfter blocks until the session's output past mark carries want.
// waitForOutput matches everything the session has ever written, which is
// exactly wrong for the legs that return to a state the session already showed:
// the drill-down's ascent waits for the root frame to come back, and the root
// frame's own heading was in the buffer before the descent. A pattern that
// straddles the mark still counts — the match has to *end* after it — so a frame
// split across two reads is not missed. The timer is a deadline that fails the
// test, never a synchronization step.
func (s *ptySession) waitForOutputAfter(t *testing.T, mark int, want string, timeout time.Duration) {
	t.Helper()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	from := 0
	if mark > len(want)-1 {
		from = mark - len(want) + 1
	}
	for {
		s.mu.Lock()
		out := s.out.String()
		notify := s.notify
		s.mu.Unlock()
		if i := strings.Index(out[from:], want); i >= 0 && from+i+len(want) > mark {
			return
		}
		select {
		case <-notify:
		case <-s.done:
			t.Fatalf("the session ended before %q appeared past the mark:\n%q", want, s.snapshot())
		case <-deadline.C:
			t.Fatalf("no %q in the session output within %v past the mark:\n%q", want, timeout, s.snapshot())
		}
	}
}

// signal sends sig to the binary itself, read from the pidfile the payload
// wrote before exec'ing it.
func (s *ptySession) signal(t *testing.T, sig syscall.Signal) {
	t.Helper()
	raw, err := os.ReadFile(s.pidfile)
	if err != nil {
		t.Fatalf("read pidfile: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatalf("parse pid %q: %v", raw, err)
	}
	if err := syscall.Kill(pid, sig); err != nil {
		t.Fatalf("kill %d: %v", pid, err)
	}
}

// waitExit waits for the session to end and returns the child's exit code as
// script propagated it.
func (s *ptySession) waitExit(t *testing.T, timeout time.Duration) int {
	t.Helper()
	select {
	case <-s.done:
	case <-time.After(timeout):
		_ = s.cmd.Process.Kill()
		t.Fatalf("the PTY session was still running after %v:\n%q", timeout, s.snapshot())
	}
	s.mu.Lock()
	err := s.err
	s.mu.Unlock()
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("script did not exit cleanly: %v", err)
	}
	return exitErr.ExitCode()
}

// transcript returns the typescript script wrote: the session as the terminal
// actually saw it, escape sequences included.
func (s *ptySession) transcript(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(s.typescript)
	if err != nil {
		t.Fatalf("read typescript: %v", err)
	}
	return string(raw)
}
