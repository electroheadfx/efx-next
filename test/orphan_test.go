package test

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The orphan promise (ROBUST-02) is about processes, so these tests identify
// processes the way the implementation does: by process group. The configured
// command records its own pid — which is its process group's id, because the
// runner makes every run a group leader — into a file the test owns and passes
// by absolute path. The assertion is then a signal-0 probe of that group, and
// nothing here walks a process tree or matches a process by name: a tree walk
// rooted at this test's own group would traverse the test runner and the
// developer's shell, and a name match would find the compiler they happen to be
// running elsewhere.
//
// The two failure modes are separate tests because they differ in kind:
// TestNoOrphanOnQuitMidRun is a group that was never signalled, and
// TestNoOrphanAfterRepeatedRuns is residue from groups that were signalled but
// never reaped.

const (
	// orphanRunCount is how many completed runs the accumulation case makes.
	// One run cannot show residue.
	orphanRunCount = 5
	// ptyWait bounds the waits the PTY rounds take on the tool's own progress:
	// a deadline that fails the test, never a synchronization step.
	ptyWait = 15 * time.Second
	// runPressInterval is how long one press of the run key is given to leave
	// a completed run behind before the key is pressed again. The model ignores
	// a press while a run is in flight, so a refusal is expected and retrying
	// is the remedy; the interval is short because the fixture command is an
	// echo, and the shared deadline is what bounds the retries.
	runPressInterval = 200 * time.Millisecond
)

// writeBuildConfig writes the project configuration that declares one build
// command, as an argv list — a command is never a single string, because the
// tool never runs a shell (D-02).
//
// The file goes in the repository's working tree because that is the one place
// the loader looks: the project root's own ConfigFileName, with no flag or
// environment override to point elsewhere. What the fixture keeps outside the
// repository is the command's own working state — its pidfile and any output —
// so nothing the fixture writes can be mistaken for the tool writing.
func writeBuildConfig(t *testing.T, repo string, argv []string) {
	t.Helper()
	var b strings.Builder
	b.WriteString("timeout: 60s\n\nbuild:\n")
	for _, arg := range argv {
		fmt.Fprintf(&b, "  - %s\n", yamlDoubleQuoted(arg))
	}
	if err := os.WriteFile(filepath.Join(repo, ".efx-next.yaml"), []byte(b.String()), 0o644); err != nil {
		t.Fatalf("write %s: %v", ".efx-next.yaml", err)
	}
}

// yamlDoubleQuoted renders one YAML scalar in double-quoted style, escaping the
// two characters that style treats specially. The fixture scripts contain
// shell metacharacters, so they are quoted rather than written bare.
func yamlDoubleQuoted(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// driveToRecap takes a freshly started session to the recap's root frame, the
// one level where the run keys are bound. Both waits are on output the program
// produced rather than on a duration: the alt-screen sequence means the TUI
// holds the terminal, and the Position heading means the recap parsed the
// project root.
func driveToRecap(t *testing.T, s *ptySession) {
	t.Helper()
	s.waitForOutput(t, altScreenEnter, 10*time.Second)
	s.waitForOutput(t, "help", 10*time.Second)
	if _, err := io.WriteString(s.stdin, "\t"); err != nil {
		t.Fatalf("write tab: %v", err)
	}
	s.waitForOutput(t, "Position", 10*time.Second)
}

// waitForFileLines waits until path holds want lines. It is how these tests see
// the fixture command start and finish without inspecting the tool's rendering:
// the file is written by the command itself, so a line in it is the process
// existing, and the count is monotonic in a way a repainted frame is not — the
// renderer skips a frame identical to the one before it, so two runs of the
// same command can produce a single repaint and a text-based count would
// silently under-count them.
func waitForFileLines(t *testing.T, path string, want int, timeout time.Duration) {
	t.Helper()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	delay := time.Millisecond
	for !fileHasLines(path, want) {
		time.Sleep(delay)
		if delay < 100*time.Millisecond {
			delay *= 2
		}
		select {
		case <-deadline.C:
			t.Fatalf("%s holds %d recorded lines after %v, want %d — the configured command never reported the processes it started",
				path, countNonEmptyLines(readFileOrEmpty(path)), timeout, want)
		default:
		}
	}
}

// fileHasLines reports whether path currently holds at least want non-empty
// lines.
func fileHasLines(path string, want int) bool {
	return countNonEmptyLines(readFileOrEmpty(path)) >= want
}

// pressRunUntilRecorded presses the run key until the fixture has recorded one
// more completed run than it had before.
//
// The retry is a requirement rather than a precaution, for two reasons that
// both end in a press being ignored: the model ignores a press while a run is
// in flight — one runner, single flight — and it still holds the previous
// run's result for the few milliseconds between the command writing its line
// and the update goroutine processing it. What the retry is not is a sleep
// standing in for synchronization: each press is judged by the command's own
// record and by nothing else, and the shared deadline is the single bound that
// turns a key that has stopped working into a failure.
//
// The completion evidence is the fixture's, not the session's, because the
// renderer skips a frame byte-identical to the one before it: repeated runs of
// the same command produce the same line, and a repaint that never happens is
// not a line a test can count. A line the command appends itself is monotonic
// however the renderer chooses to repaint.
func pressRunUntilRecorded(t *testing.T, s *ptySession, done string, want int) {
	t.Helper()
	deadline := time.NewTimer(ptyWait)
	defer deadline.Stop()
	for {
		if _, err := io.WriteString(s.stdin, "B"); err != nil {
			t.Fatalf("write B: %v", err)
		}
		attemptEnd := time.Now().Add(runPressInterval)
		for time.Now().Before(attemptEnd) {
			if fileHasLines(done, want) {
				return
			}
			select {
			case <-deadline.C:
				t.Fatalf("%s holds %d completed runs after %v, want %d — the run key stopped producing runs",
					done, countNonEmptyLines(readFileOrEmpty(done)), ptyWait, want)
			default:
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
}

// waitForOutputPast waits until the session's output past mark carries want.
//
// It matches the *last* occurrence, not the first: a token that was already on
// screen before the mark must not satisfy a wait for it to appear after the
// mark, and an earlier occurrence — from a previous iteration that rendered the
// same words — must not either. The failure message reports where the token
// actually is, because "arrived too early" and "never arrived" are different
// bugs and a message that cannot tell them apart costs the next reader a
// debugging session.
func waitForOutputPast(t *testing.T, s *ptySession, mark int, want string, timeout time.Duration) {
	t.Helper()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		s.mu.Lock()
		out := s.out.String()
		notify := s.notify
		s.mu.Unlock()
		if i := strings.LastIndex(out, want); i >= 0 && i+len(want) > mark {
			return
		}
		select {
		case <-notify:
		case <-s.done:
			t.Fatalf("the session ended before %q appeared past the mark:\n%q", want, s.snapshot())
		case <-deadline.C:
			out := s.snapshot()
			t.Fatalf("no %q past the mark within %v (mark %d, %d bytes of output, first match at %d, last at %d):\n%q",
				want, timeout, mark, len(out), strings.Index(out, want), strings.LastIndex(out, want), out)
		}
	}
}

func readFileOrEmpty(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(raw)
}

func countNonEmptyLines(s string) int {
	n := 0
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n
}

// assertGroupsGone requires every process group the fixture command recorded in
// pidfile to be empty, and names the survivor when one is not. It retries with
// a backoff because teardown is asynchronous — a signalled process is not
// reaped instantly — and a test that raced that would be flaky and then
// disabled.
//
// binaryPID is the efx-next process the groups belonged to; it is in every
// failure message so the report says what exited and what did not.
func assertGroupsGone(t *testing.T, pidfile string, binaryPID int, stage string) {
	t.Helper()
	pids := recordedPids(t, pidfile)
	if len(pids) == 0 {
		t.Fatalf("%s: %s recorded no pid, so an assertion that nothing survived would be vacuous", stage, pidfile)
	}
	delay := time.Millisecond
	alive := map[int]bool{}
	for _, pid := range pids {
		for attempt := 0; attempt < 60 && processGroupAlive(pid); attempt++ {
			time.Sleep(delay)
			if delay < 100*time.Millisecond {
				delay *= 2
			}
		}
		if processGroupAlive(pid) {
			alive[pid] = true
		}
	}
	if len(alive) == 0 {
		return
	}
	names := make([]string, 0, len(alive))
	for pid := range alive {
		names = append(names, strconv.Itoa(pid))
	}
	t.Fatalf("%s: the efx-next process (pid %d) is gone, but the process group led by %s is still alive — a configured command's group must not outlive the tool (pidfile %s)",
		stage, binaryPID, strings.Join(names, ", "), pidfile)
}

// recordedPids reads the pids the fixture command recorded, in the order it
// recorded them.
func recordedPids(t *testing.T, pidfile string) []int {
	t.Helper()
	raw, err := os.ReadFile(pidfile)
	if err != nil {
		t.Fatalf("read %s: %v — the fixture command never reported what it started", pidfile, err)
	}
	var pids []int
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		pid, err := strconv.Atoi(line)
		if err != nil {
			t.Fatalf("parse pid %q in %s: %v", line, pidfile, err)
		}
		pids = append(pids, pid)
	}
	return pids
}

// processGroupAlive probes the group led by pid with signal 0, which sends
// nothing: it reports ESRCH exactly when no process in that group remains.
// EPERM counts as alive, because a group this process may not signal is not a
// group that is gone.
func processGroupAlive(pid int) bool {
	err := syscall.Kill(-pid, 0)
	return err == nil || err == syscall.EPERM
}

// TestNoOrphanOnQuitMidRun quits while a configured command is still running
// and requires its whole group — the leader and the child it started — to be
// gone. The command's child is what makes this more than a leader check: a
// quit path that killed only the process it started would leave the child
// behind, and the group probe is what notices.
func TestNoOrphanOnQuitMidRun(t *testing.T) {
	repo := newTempRepo(t)
	writeMinimalPlanningTree(t, repo)

	pidfile := filepath.Join(t.TempDir(), "midrun.pid")
	// The command records its group and then waits: `sleep 600 &` is the child,
	// `$!` its pid, and a bare `wait` keeps the leader alive until it is
	// signalled. Nothing here writes inside the repository.
	script := fmt.Sprintf("echo $$ > %s; sleep 600 & echo $! >> %s; wait", pidfile, pidfile)
	writeBuildConfig(t, repo, []string{"/bin/sh", "-c", script})

	s := startPTY(t, repo)
	driveToRecap(t, s)

	mark := s.mark()
	if _, err := io.WriteString(s.stdin, "B"); err != nil {
		t.Fatalf("write B: %v", err)
	}
	// Both members of the group exist before the quit is driven, so the quit
	// races nothing: the assertion is about this run, not about whether it had
	// started.
	waitForFileLines(t, pidfile, 2, ptyWait)
	waitForOutputPast(t, s, mark, "build: ", ptyWait)

	if _, err := io.WriteString(s.stdin, "q"); err != nil {
		t.Fatalf("write q: %v", err)
	}
	if code := s.waitExit(t, ptyWait); code != 0 {
		t.Fatalf("exit = %d, want 0 — quitting mid-run is a normal quit", code)
	}

	assertGroupsGone(t, pidfile, s.pid(t), "quit while a configured command was running")
}

// TestNoOrphanAfterRepeatedRuns quits after several commands have run to
// completion and requires every group they created to be gone. This is the
// residue case rather than the interruption case: each run finished, so a
// survivor here is a leak that accumulates one process per run.
func TestNoOrphanAfterRepeatedRuns(t *testing.T) {
	repo := newTempRepo(t)
	writeMinimalPlanningTree(t, repo)

	dir := t.TempDir()
	pidfile := filepath.Join(dir, "runs.pid")
	done := filepath.Join(dir, "runs.done")
	// Two appending one-liners: each run records its own group and then its
	// own completion, so the pidfile ends up holding one pid per completed run
	// and the done file one line per completed run. The done file is what makes
	// the runs sequential by construction rather than by a timer — the model
	// ignores a press while a run is in flight, so a key press is not a run,
	// and only the command can say one finished.
	writeBuildConfig(t, repo, []string{"/bin/sh", "-c",
		fmt.Sprintf("echo $$ >> %s; echo done >> %s", pidfile, done)})

	s := startPTY(t, repo)
	driveToRecap(t, s)

	for want := 1; want <= orphanRunCount; want++ {
		pressRunUntilRecorded(t, s, done, want)
	}
	// The same shell writes the pid before the done line, so this settles
	// immediately after the last press; it is asserted rather than assumed so
	// the pidfile the groups are judged from is one the log says is complete.
	waitForFileLines(t, pidfile, orphanRunCount, ptyWait)

	if _, err := io.WriteString(s.stdin, "q"); err != nil {
		t.Fatalf("write q: %v", err)
	}
	if code := s.waitExit(t, ptyWait); code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}

	assertGroupsGone(t, pidfile, s.pid(t), "quit after repeated command runs")
}
