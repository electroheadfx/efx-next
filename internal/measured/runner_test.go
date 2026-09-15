package measured

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The runner's tests execute a program, and the program they execute is this
// test binary re-running itself. That is deliberate: the runner has no shell,
// so a test that reached for `sh -c` would be testing a command form the
// runner cannot be given. Re-execution instead gives the tests full control
// over what the child prints, what it exits with and what it spawns, with no
// platform-specific utility and no string that a shell would have to parse.
//
// The mode travels in the argv, after the flag terminator, because that is the
// only channel the runner offers: it takes an argv and nothing else.

// helperArgv builds the command for one helper program. A pidfile names a file
// the helper writes what it started into, for the cases whose assertion is
// about the process group rather than about output.
func helperArgv(t *testing.T, mode, pidfile string) []string {
	t.Helper()
	return []string{os.Args[0], "-test.run=TestRunnerHelperProcess", "--", mode, pidfile}
}

// helperArgs reads the mode out of a re-executed binary's argv. It is empty in
// the ordinary test process, where nothing follows the terminator.
func helperArgs() (mode, pidfile string) {
	for i, arg := range os.Args {
		if arg == "--" && i+2 < len(os.Args) {
			return os.Args[i+1], os.Args[i+2]
		}
	}
	return "", ""
}

// TestRunnerHelperProcess is not a test of anything: it is the program the
// runner's tests run. In the ordinary test process it skips, which is how the
// same function can be a test to the toolchain and a command to the runner.
func TestRunnerHelperProcess(t *testing.T) {
	mode, pidfile := helperArgs()
	if mode == "" {
		t.Skip("helper process: this test only runs as a command under test")
	}
	switch mode {
	case "ok":
		os.Exit(0)

	case "fail":
		// One diagnostic and a non-zero status: a command that failed, which
		// the caller must be able to render without calling it a runner error.
		fmt.Fprintln(os.Stderr, "./main.go:12:5: undefined: foo")
		os.Exit(2)

	case "escape":
		// A diagnostic a hostile build script could print: the point is that
		// the sequence cannot survive into a retained line.
		fmt.Fprint(os.Stdout, "\x1b[31m./main.go:3:1: undefined: x\x1b[0m\n")
		os.Exit(0)

	case "burst":
		// More distinct accepted diagnostics than the retained head can hold,
		// each at its own position so each is its own error.
		for i := 0; i < 3*RetainedErrorLines; i++ {
			fmt.Fprintf(os.Stdout, "./burst.go:%d:1: undefined: x\n", i+1)
		}
		os.Exit(0)

	case "late":
		// Far more ordinary output than the retained bound allows, with the
		// diagnostics last: the count must not depend on what was kept.
		for i := 0; i < 3*RetainedErrorLines; i++ {
			fmt.Fprintf(os.Stdout, "ok: ordinary output with a colon and a number, 12:30 (%d)\n", i)
		}
		fmt.Fprintln(os.Stdout, "./late.go:9001:1: undefined: late")
		fmt.Fprintln(os.Stdout, "error[E0412]: cannot find type `Late`")
		os.Exit(0)

	case "huge":
		// One line longer than the reader will hold, carrying a diagnostic that
		// must still be counted.
		fmt.Fprintf(os.Stdout, "./huge.go:1:1: %s\n", strings.Repeat("x", MaxLineBytes+1024))
		os.Exit(0)

	case "spawn":
		// A process that starts a child and then waits: two members in the
		// group, which is the situation a leader-only kill would leave half
		// alive.
		child := exec.Command(os.Args[0], "-test.run=TestRunnerHelperProcess", "--", "sleep", "")
		if err := child.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "helper spawn: %v\n", err)
			os.Exit(3)
		}
		writePidfile(pidfile, fmt.Sprintf("group=%d child=%d ready\n", os.Getpid(), child.Process.Pid))
		time.Sleep(time.Minute)
		os.Exit(0)

	case "sleep":
		time.Sleep(time.Minute)
		os.Exit(0)

	case "stubborn":
		// A leader whose child refuses the polite signal and keeps running.
		// Nothing but a kill aimed at the group removes this pair, which is
		// what separates a runner that signals the group from one that signals
		// the leader and hopes.
		child := exec.Command(os.Args[0], "-test.run=TestRunnerHelperProcess", "--", "trap", "")
		if err := child.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "helper stubborn: %v\n", err)
			os.Exit(3)
		}
		writePidfile(pidfile, fmt.Sprintf("group=%d child=%d ready\n", os.Getpid(), child.Process.Pid))
		time.Sleep(time.Minute)
		os.Exit(0)

	case "trap":
		// The child the stubborn mode starts: it ignores the termination signal
		// and sleeps, so only an uncatchable group kill ends it.
		signal.Ignore(syscall.SIGTERM)
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	fmt.Fprintf(os.Stderr, "helper: unknown mode %q\n", mode)
	os.Exit(4)
}

// writePidfile records what a helper started. A failure is silent on purpose:
// the reader is a test that will report the missing file itself, with the mode
// that should have written it.
func writePidfile(path, content string) {
	if path == "" {
		return
	}
	_ = os.WriteFile(path, []byte(content), 0o600)
}

// readGroupPid reads the group a helper reported, requiring that the helper
// got as far as starting its child: an assertion that a group is gone asserts
// nothing if the group never had more than one member.
func readGroupPid(t *testing.T, pidfile string) int {
	t.Helper()
	raw, err := os.ReadFile(pidfile)
	if err != nil {
		t.Fatalf("read %s: %v — the command never reported the group it started", pidfile, err)
	}
	var group, child int
	if _, err := fmt.Sscanf(strings.TrimSpace(string(raw)), "group=%d child=%d ready", &group, &child); err != nil {
		t.Fatalf("the command reported %q, want the group and the child it started: a group that never had a second member is not the thing this test is about", strings.TrimSpace(string(raw)))
	}
	if child <= 0 {
		t.Fatalf("the command reported child pid %d, want a real process", child)
	}
	return group
}

// assertGroupGone requires that nothing in the group led by pid is still
// alive. It retries with a backoff rather than probing once: teardown is
// asynchronous — the runtime reaps, the kernel removes the group — and a test
// that races that is a test that gets disabled.
func assertGroupGone(t *testing.T, pid int, argv []string) {
	t.Helper()
	delay := time.Millisecond
	for attempt := 0; attempt < 60; attempt++ {
		if !groupAlive(pid) {
			return
		}
		time.Sleep(delay)
		if delay < 100*time.Millisecond {
			delay *= 2
		}
	}
	t.Fatalf("the process group led by %d is still alive after a run of %s ended", pid, strings.Join(argv, " "))
}

// groupAlive reports whether any process in the group led by pid remains.
// Signal 0 is the liveness probe that sends nothing: it fails with ESRCH only
// when the group is empty, which is the fact the runner promises.
func groupAlive(pid int) bool {
	err := syscall.Kill(-pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// newTestRunner builds a runner over a directory of its own with the given
// configuration.
func newTestRunner(t *testing.T, cfg Config) *Runner {
	t.Helper()
	r, err := NewRunner(t.TempDir(), cfg)
	if err != nil {
		t.Fatalf("NewRunner = %v, want no error", err)
	}
	return r
}

func TestRunnerExitZero(t *testing.T) {
	r := newTestRunner(t, Config{Timeout: 10 * time.Second})

	got, err := r.Run(context.Background(), helperArgv(t, "ok", ""))
	if err != nil {
		t.Fatalf("Run(a command that exits 0) = %v, want no error — a command that succeeded is a result, not a failure", err)
	}
	if got.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, want 0", got.ExitCode)
	}
	if got.TimedOut {
		t.Error("TimedOut = true for a command that exited on its own")
	}
	if got.Classification.Count != 0 {
		t.Fatalf("Count = %d, want 0 — a silent clean run reports no errors", got.Classification.Count)
	}
	if len(got.Errors) != 0 || got.DroppedErrors != 0 {
		t.Fatalf("Errors = %q, DroppedErrors = %d, want an empty head and nothing dropped", got.Errors, got.DroppedErrors)
	}
	if got.Duration <= 0 {
		t.Error("Duration = 0, want the run's own elapsed time")
	}
}

func TestRunnerNonZeroExitIsAResult(t *testing.T) {
	r := newTestRunner(t, Config{Timeout: 10 * time.Second})

	got, err := r.Run(context.Background(), helperArgv(t, "fail", ""))
	if err != nil {
		t.Fatalf("Run(a command that exits 2) = %v, want no error — a broken build is a result the pane states, not a runner failure", err)
	}
	if got.ExitCode != 2 {
		t.Fatalf("ExitCode = %d, want the command's own 2", got.ExitCode)
	}
	want := "./main.go:12:5: undefined: foo"
	if len(got.Errors) != 1 || got.Errors[0] != want {
		t.Fatalf("Errors = %q, want exactly [%q]", got.Errors, want)
	}
	if got.Classification.Count != 1 {
		t.Fatalf("Count = %d, want 1", got.Classification.Count)
	}
	if got.Classification.Method != MethodGeneric {
		t.Fatalf("Method = %q, want %q — a run with no configured pattern is classified by the built-in rule", got.Classification.Method, MethodGeneric)
	}
}

func TestRunnerRefusesEmptyArgv(t *testing.T) {
	r := newTestRunner(t, Config{Timeout: time.Second})

	for _, argv := range [][]string{nil, {}} {
		if _, err := r.Run(context.Background(), argv); err == nil {
			t.Fatalf("Run(%v) = nil error, want a refusal — the runner must never have a command of its own to fall back on", argv)
		}
	}
}

func TestRunnerSanitizesOutput(t *testing.T) {
	r := newTestRunner(t, Config{Timeout: 10 * time.Second})

	got, err := r.Run(context.Background(), helperArgv(t, "escape", ""))
	if err != nil {
		t.Fatalf("Run = %v, want no error", err)
	}
	if got.Classification.Count != 1 {
		t.Fatalf("Count = %d, want 1 — a line that carried an escape sequence is still a diagnostic", got.Classification.Count)
	}
	for _, line := range got.Errors {
		if strings.ContainsRune(line, 0x1b) {
			t.Fatalf("retained line %q still carries ESC: the runner is the parse boundary, so sanitization happens there and not at the renderer", line)
		}
	}
}

func TestRunnerRetainsAtMostTheBound(t *testing.T) {
	r := newTestRunner(t, Config{Timeout: 30 * time.Second})

	got, err := r.Run(context.Background(), helperArgv(t, "burst", ""))
	if err != nil {
		t.Fatalf("Run = %v, want no error", err)
	}
	const accepted = 3 * RetainedErrorLines
	if got.Classification.Count != accepted {
		t.Fatalf("Count = %d, want %d — the rule counts the whole stream", got.Classification.Count, accepted)
	}
	if len(got.Errors) != RetainedErrorLines {
		t.Fatalf("len(Errors) = %d, want exactly %d retained", len(got.Errors), RetainedErrorLines)
	}
	if got.DroppedErrors != accepted-RetainedErrorLines {
		t.Fatalf("DroppedErrors = %d, want %d — the page has to be able to say how much it is not showing", got.DroppedErrors, accepted-RetainedErrorLines)
	}
}

func TestRunnerCountsADiagnosticAfterLongOutput(t *testing.T) {
	r := newTestRunner(t, Config{Timeout: 30 * time.Second})

	got, err := r.Run(context.Background(), helperArgv(t, "late", ""))
	if err != nil {
		t.Fatalf("Run = %v, want no error", err)
	}
	if got.Classification.Count != 2 {
		t.Fatalf("Count = %d, want 2 — a diagnostic that follows more output than the retained bound allows is still counted; a count that comes from the retained head would report 0 here", got.Classification.Count)
	}
	if len(got.Errors) != 2 {
		t.Fatalf("len(Errors) = %d, want 2", len(got.Errors))
	}
	if got.DroppedErrors != 0 {
		t.Fatalf("DroppedErrors = %d, want 0 — nothing was omitted", got.DroppedErrors)
	}
}

func TestRunnerCapsAnOverLongLine(t *testing.T) {
	r := newTestRunner(t, Config{Timeout: 10 * time.Second})

	got, err := r.Run(context.Background(), helperArgv(t, "huge", ""))
	if err != nil {
		t.Fatalf("Run = %v, want no error", err)
	}
	if got.Classification.Count != 1 {
		t.Fatalf("Count = %d, want 1 — a line longer than the cap is cut, not dropped: a diagnostic whose message ran long is still an error", got.Classification.Count)
	}
	if got.TruncatedLines != 1 {
		t.Fatalf("TruncatedLines = %d, want 1 — the cut is recorded, so a count whose evidence was shortened says so", got.TruncatedLines)
	}
	if len(got.Errors) != 1 {
		t.Fatalf("len(Errors) = %d, want 1", len(got.Errors))
	}
	if len(got.Errors[0]) > MaxLineBytes {
		t.Fatalf("the retained line is %d bytes, want at most the %d-byte cap — one pathological line must not become unbounded memory", len(got.Errors[0]), MaxLineBytes)
	}
}

func TestRunnerTimeoutKillsGroup(t *testing.T) {
	root := t.TempDir()
	pidfile := filepath.Join(root, "group.pid")
	r, err := NewRunner(root, Config{Timeout: time.Second})
	if err != nil {
		t.Fatalf("NewRunner = %v, want no error", err)
	}
	argv := helperArgv(t, "spawn", pidfile)

	start := time.Now()
	got, err := r.Run(context.Background(), argv)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Run(a command that outlives its timeout) = %v, want no error — a run we stopped on purpose is an outcome, not a failure", err)
	}
	if !got.TimedOut {
		t.Fatal("TimedOut = false for a command that slept past its bound")
	}
	if elapsed > 3*time.Second {
		t.Fatalf("the run returned after %s against a 1s bound: a group kill that has to wait out the wait-delay is not a group kill", elapsed)
	}
	assertGroupGone(t, readGroupPid(t, pidfile), argv)
}

// runnerCallerBound is the bound the caller-ending cases give their runner: long
// enough that it cannot fire while the caller's own context expires, so the
// cause under test is the only one the run can end with.
const runnerCallerBound = time.Minute

// assertAbandoned is the shape every "the caller ended it" run has to have: no
// figure at all, and an error that unwraps to the cause the caller brought. It
// asserts on returned values rather than on the error's text — the strings are
// the project's prose and the causes are the contract — and it names the flag's
// absence first, because the flag is what the pair of cases exists to pin.
func assertAbandoned(t *testing.T, got Result, err error, want error, argv []string) {
	t.Helper()
	if got.TimedOut {
		t.Fatalf("Run(%s) reports TimedOut for a run its own bound never stopped: the flag is a claim about D-04's timeout, and a timeout invites raising a bound that was never reached",
			strings.Join(argv, " "))
	}
	if err == nil {
		t.Fatalf("Run(%s) = nil error, want the caller's own %v — the run was abandoned, not finished", strings.Join(argv, " "), want)
	}
	if !errors.Is(err, want) {
		t.Fatalf("Run(%s) = %v, want an error that unwraps to %v through the runError chain", strings.Join(argv, " "), err, want)
	}
	if !reflect.DeepEqual(got, Result{}) {
		t.Fatalf("Run(%s) returned %+v alongside the error, want the zero Result: a figure from a stream that was cut short cannot say how much of its evidence is missing", strings.Join(argv, " "), got)
	}
}

// TestRunnerCallersDeadlineIsNotTheRunnersTimeout pins the flag from the side
// that used to be absorbed into it: a caller's own deadline is a different
// deadline from the one the runner configured, and a run it ended is abandoned
// rather than stopped by the bound.
//
// The bound is a minute against a caller's fraction of a second, so whichever
// timer fires, it cannot be the runner's. The group is asserted gone for the
// reason the timeout case asserts it: the caller's ending takes the same kill
// path, and a run reported as abandoned while a descendant still runs would be
// an abandoned report over a live process.
func TestRunnerCallersDeadlineIsNotTheRunnersTimeout(t *testing.T) {
	root := t.TempDir()
	pidfile := filepath.Join(root, "group.pid")
	r, err := NewRunner(root, Config{Timeout: runnerCallerBound})
	if err != nil {
		t.Fatalf("NewRunner = %v, want no error", err)
	}
	argv := helperArgv(t, "spawn", pidfile)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	got, runErr := r.Run(ctx, argv)

	assertAbandoned(t, got, runErr, context.DeadlineExceeded, argv)
	assertGroupGone(t, readGroupPid(t, pidfile), argv)
}

// TestRunnerCallersCancellationIsNotTheRunnersTimeout is the pair's other half:
// an explicit cancellation is abandoned on the same terms and unwraps to the
// caller's cancellation. Two cases and not one, because the flag's meaning is
// pinned from both directions — a fix that told the two caller endings apart
// from each other but reported either as a timeout would pass a single case.
func TestRunnerCallersCancellationIsNotTheRunnersTimeout(t *testing.T) {
	r := newTestRunner(t, Config{Timeout: runnerCallerBound})
	argv := helperArgv(t, "sleep", "")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		time.Sleep(500 * time.Millisecond)
		cancel()
	}()

	got, err := r.Run(ctx, argv)

	assertAbandoned(t, got, err, context.Canceled, argv)
}

func TestRunnerNoOrphanOnClose(t *testing.T) {
	root := t.TempDir()
	pidfile := filepath.Join(root, "group.pid")
	// A bound far longer than the test: what ends this run is the caller's
	// context, which is the path the model's Close takes when the user quits.
	r, err := NewRunner(root, Config{Timeout: time.Minute})
	if err != nil {
		t.Fatalf("NewRunner = %v, want no error", err)
	}
	argv := helperArgv(t, "spawn", pidfile)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		time.Sleep(300 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	got, err := r.Run(ctx, argv)
	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run(cancelled mid-run) = %v, want an error wrapping context.Canceled", err)
	}
	if !reflect.DeepEqual(got, Result{}) {
		t.Fatalf("Run(cancelled) returned %+v alongside the error, want the zero Result: a figure from a stream that was cut short cannot say how much of its evidence is missing", got)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("the cancelled run returned after %s, want it prompt rather than waiting out the wait-delay", elapsed)
	}
	assertGroupGone(t, readGroupPid(t, pidfile), argv)
}

// runnerRepeat is how many runs each accumulation case repeats for. The
// existing lifecycle tests prove one run leaves nothing behind; eight of them
// is where a per-run residue that a single case cannot see becomes a number:
// a reader leaked per run, a group not signalled, a wait that was skipped.
const runnerRepeat = 8

// runnerRunBound is the per-run timeout these cases use. It is long enough
// that the command is genuinely still running when the bound fires — every
// case here is about a run that had to be stopped — and short enough that
// runnerRepeat runs stay well inside the package's gate.
const runnerRunBound = 500 * time.Millisecond

// runnerGoroutineSlack is the tolerance the footprint comparison allows: the
// runtime and the testing package keep a small number of their own goroutines
// coming and going, and a requirement of an exact match would be flaky about
// something that is not the runner's.
const runnerGoroutineSlack = 2

// TestRunnerRepeatedRunsLeaveNothing proves the runner's lifecycle under
// accumulation, which is the failure mode a soak exists to find and a single
// run cannot see.
func TestRunnerRepeatedRunsLeaveNothing(t *testing.T) {
	t.Run("sequential", func(t *testing.T) {
		root := t.TempDir()
		r, err := NewRunner(root, Config{Timeout: runnerRunBound})
		if err != nil {
			t.Fatalf("NewRunner = %v, want no error", err)
		}
		for i := 0; i < runnerRepeat; i++ {
			pidfile := filepath.Join(root, fmt.Sprintf("sequential-%d.pid", i))
			argv := helperArgv(t, "spawn", pidfile)

			got, err := r.Run(context.Background(), argv)

			if err != nil {
				t.Fatalf("run %d = %v, want no error — a run we stopped on purpose is an outcome, not a failure", i, err)
			}
			if !got.TimedOut {
				t.Fatalf("run %d: TimedOut = false for a command that slept past its %s bound", i, runnerRunBound)
			}
			// Every run's group is asserted, not just the last: a residue that
			// accumulates is the property under test, and checking only the
			// final run is exactly the sampling that misses it.
			assertGroupGone(t, readGroupPid(t, pidfile), argv)
		}
	})

	t.Run("concurrent", func(t *testing.T) {
		root := t.TempDir()
		r, err := NewRunner(root, Config{Timeout: runnerRunBound})
		if err != nil {
			t.Fatalf("NewRunner = %v, want no error", err)
		}
		type outcome struct {
			argv    []string
			pidfile string
			got     Result
			err     error
		}
		outcomes := make([]outcome, runnerRepeat)
		for i := range outcomes {
			// The argv is built here rather than inside the goroutine, and the
			// pidfile is kept beside it rather than read back out of the argv:
			// the helper reports through the test it is given, and that
			// belongs on the test's own goroutine.
			outcomes[i].pidfile = filepath.Join(root, fmt.Sprintf("concurrent-%d.pid", i))
			outcomes[i].argv = helperArgv(t, "spawn", outcomes[i].pidfile)
		}
		var wg sync.WaitGroup
		for i := range outcomes {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				outcomes[i].got, outcomes[i].err = r.Run(context.Background(), outcomes[i].argv)
			}(i)
		}
		wg.Wait()

		for i, out := range outcomes {
			if out.err != nil {
				t.Fatalf("concurrent run %d = %v, want no error — one Runner is documented to serve concurrent runs", i, out.err)
			}
			if !out.got.TimedOut {
				t.Fatalf("concurrent run %d: TimedOut = false for a command that slept past its bound — concurrent runs must each get their own deadline, not a shared one", i)
			}
			assertGroupGone(t, readGroupPid(t, out.pidfile), out.argv)
		}
	})
}

// TestRunnerStubbornChildKilled covers the pair the wait-delay bound exists
// for: a command whose child ignores the termination signal. It is also where
// the runner's own footprint is measured, because the kill path is the one
// that can strand a reader per run.
func TestRunnerStubbornChildKilled(t *testing.T) {
	root := t.TempDir()
	r, err := NewRunner(root, Config{Timeout: runnerRunBound})
	if err != nil {
		t.Fatalf("NewRunner = %v, want no error", err)
	}
	before := runtime.NumGoroutine()

	for i := 0; i < runnerRepeat; i++ {
		pidfile := filepath.Join(root, fmt.Sprintf("stubborn-%d.pid", i))
		argv := helperArgv(t, "stubborn", pidfile)

		start := time.Now()
		got, err := r.Run(context.Background(), argv)
		elapsed := time.Since(start)

		if err != nil {
			t.Fatalf("run %d = %v, want no error — a run stopped by its bound is an outcome", i, err)
		}
		if !got.TimedOut {
			t.Fatalf("run %d: TimedOut = false for a command that slept past its bound", i)
		}
		// Well inside the wait-delay bound: a run that has to wait it out is
		// one whose signal never reached the child, which is the defect this
		// case is about.
		if elapsed > 3*time.Second {
			t.Fatalf("run %d returned after %s against a %s bound: the child that ignores the termination signal was not killed, only waited on", i, elapsed, runnerRunBound)
		}
		assertGroupGone(t, readGroupPid(t, pidfile), argv)
	}

	assertGoroutinesSettled(t, before, "repeated stubborn-child runs")
}

// assertGoroutinesSettled requires the process's goroutine count to come back
// to what it was before the runs, within the slack the runtime's own workers
// need. It retries with a backoff rather than probing once: a killed command's
// readers exit after the runtime notices its pipes are closed, and a test that
// demanded an immediate return would be flaky and then disabled.
func assertGoroutinesSettled(t *testing.T, before int, stage string) {
	t.Helper()
	const tolerance = runnerGoroutineSlack
	delay := time.Millisecond
	now := runtime.NumGoroutine()
	for attempt := 0; attempt < 60 && now > before+tolerance; attempt++ {
		time.Sleep(delay)
		if delay < 100*time.Millisecond {
			delay *= 2
		}
		now = runtime.NumGoroutine()
	}
	if now > before+tolerance {
		t.Fatalf("goroutines after %s: %d, want at most %d (the count before them was %d) — a reader stranded per run is a hundred stranded under the soak's hundred runs",
			stage, now, before+tolerance, before)
	}
}

func TestRunnerRefusesAnUnusablePattern(t *testing.T) {
	_, err := NewRunner(t.TempDir(), Config{ErrorPattern: `^(FAIL|ERROR`})

	if err == nil {
		t.Fatal("NewRunner(a pattern that does not compile) = nil error, want a typed refusal — the pattern is validated before anything can be executed")
	}
	if !errors.Is(err, ErrConfigMalformed) {
		t.Fatalf("err = %v, want it to classify as ErrConfigMalformed with the loader's other refusals", err)
	}
}

func TestRunnerCountsEachRunSeparately(t *testing.T) {
	r := newTestRunner(t, Config{Timeout: 10 * time.Second})

	first, err := r.Run(context.Background(), helperArgv(t, "fail", ""))
	if err != nil {
		t.Fatalf("first Run = %v, want no error", err)
	}
	second, err := r.Run(context.Background(), helperArgv(t, "fail", ""))
	if err != nil {
		t.Fatalf("second Run = %v, want no error", err)
	}
	if first.Classification.Count != 1 || second.Classification.Count != 1 {
		t.Fatalf("counts = %d then %d, want 1 then 1 — the rule belongs to a run, so a reused runner cannot report the previous run's errors", first.Classification.Count, second.Classification.Count)
	}
}
