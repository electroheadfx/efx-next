package measured

// This file is the one place in efx-next that starts a process, and every line
// of it is shaped by that fact. The command is an argv the loader produced and
// never a string a shell could re-interpret (D-02); the run is bounded by
// D-04's timeout; the whole process group it starts dies with it, so a build
// that leaves a compiler and a watcher behind cannot outlive the pane
// (ROBUST-02, T-05-13); and its output crosses the project's sanitization
// boundary before anything downstream looks at it (T-05-15).
//
// Two disciplines hold the rest of the shape. The stream is read to its end —
// abandoning it would leave the child blocked on a full pipe, which is a hang
// rather than a bound — while the memory the reader may hold is bounded, by
// RetainedErrorLines for what is kept and MaxLineBytes for one line. And the
// count is a property of the stream rather than of the retained head: the rule
// sees every line, so a diagnostic printed after long ordinary output is
// counted even though the head that would have held it filled up long before.

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/lmarques/efx-next/internal/log"
)

// groupWaitDelay bounds how long the runtime waits, after the context is done,
// for the command's output pipes to close.
//
// It exists for one case: a descendant that inherited the output pipe and
// survived the group signal. Without it, Wait blocks on that pipe until the
// descendant happens to die — a build that should have been stopped in 120
// seconds still alive because a grandchild held a file descriptor open.
const groupWaitDelay = 5 * time.Second

// errRunTimeout is the runner's own bound as a cause rather than as an error: it
// is what context.WithTimeoutCause is handed, so that the deadline this runner
// configured can be told apart from a deadline the caller brought with it.
//
// It exists only to be compared and is never returned to a caller. The two
// timers are indistinguishable by the error alone — a derived context reads
// DeadlineExceeded whichever of them fired — and they mean different things to
// the person reading the pane: one says the command was slow, the other says we
// abandoned it. Telling them apart is the cause's whole job here.
var errRunTimeout = errors.New("measured run: the configured timeout expired")

// runError is the runner's typed failure: the operation it was performing, the
// command it concerned, and the cause. It follows this project's other typed
// errors (follow.Error, watch.Error, planningWatchError) in naming what it was
// doing and what it was doing it to, so no caller has to match on a message.
//
// Argv is the command as it was executed, carried rather than rendered at the
// failure site so a caller that shows the user a problem can also show them
// which command produced it.
type runError struct {
	Op   string
	Argv []string
	Err  error
}

func (e *runError) Error() string {
	if len(e.Argv) == 0 {
		return fmt.Sprintf("measured %s: %v", e.Op, e.Err)
	}
	return fmt.Sprintf("measured %s %s: %v", e.Op, strings.Join(e.Argv, " "), e.Err)
}

func (e *runError) Unwrap() error { return e.Err }

// Result is what one run did: how it ended, what the rule found in its output,
// and how much of that evidence the retained head could hold.
//
// Every field is a fact about the run and none is a rendering decision. A
// renderer given a Result can say "the command exited 2 after 4.1s and
// reported 7 errors under the generic rule, of which 2 are listed and 5 were
// dropped" — which is the sentence T-05-18 asks for, because the count, the
// rule that produced it and the size of the omission all travel in one value.
type Result struct {
	// ExitCode is the process's exit status, or -1 when it did not exit
	// normally. A command that failed is a result rather than an error: the
	// caller renders "the build is broken" from this field, and "we could not
	// run your command" from the returned error instead.
	ExitCode int

	// TimedOut reports that the run was stopped by its configured timeout
	// rather than by the command finishing. It is set with ExitCode -1 (the
	// process was signalled) and with whatever classification the command had
	// produced by then, which is a real figure about a truncated run — and the
	// flag is what makes it readable as one.
	TimedOut bool

	// Duration is how long the run took, measured from just before the process
	// started and read from the run's own clock, nowhere else.
	Duration time.Duration

	// Errors is the retained head: the first RetainedErrorLines distinct
	// diagnostics the rule accepted, in the order they streamed past. It is the
	// evidence behind Classification.Count, never the count itself.
	Errors []string

	// DroppedErrors counts the accepted diagnostics that did not fit in the
	// head. It is a count and not a boolean because D-07 requires the page to
	// say how much was omitted, and "some" is not a number a reader can weigh.
	// It is zero whenever everything the rule accepted is listed.
	DroppedErrors int

	// TruncatedLines counts the lines the reader cut to MaxLineBytes. A cut
	// line is still observed by the rule — a diagnostic whose message ran long
	// is counted rather than dropped unclassified — and this field is what
	// keeps the cut from being invisible: a count derived from a line the
	// reader could only partly hold is a count whose evidence was shortened,
	// and the caller is told so (T-05-14).
	TruncatedLines int

	// Classification is the count and the rule that produced it, copied out of
	// the run's classifier so it cannot change under a caller still holding it.
	Classification Classification
}

// Runner executes a configured command under a bound and returns what it said.
//
// It holds the three things one run needs: the directory the command runs in,
// the bound on its lifetime, and the user's `error_pattern` when the
// configuration declared one. The pattern is held as text rather than as a
// built Classifier for one reason: a Classifier's count and dedup set belong
// to a run, so a runner reused for a second run must build a second rule or
// the second run would report the first run's errors. Construction validates
// the pattern once, through the same constructor the run uses, so an unusable
// one is refused before any command exists.
//
// A Runner is reusable but not safe for concurrent use: two runs at once would
// interleave two processes' output into one count of unclear meaning.
type Runner struct {
	root    string
	timeout time.Duration
	pattern string
}

// NewRunner builds the one runner a project's configuration describes. The
// root is the directory the command runs in, and it is required: a runner with
// no directory would inherit whatever the program's own working directory
// happened to be, which is a decision the user did not make.
//
// The configuration's pattern is compiled here, once, before anything can be
// executed — the ASVS V5 rule that input is validated before the operation it
// gates. A pattern that does not compile is returned as the classifier's typed
// *ConfigError rather than being carried as a failure to discover mid-run, and
// no Runner is returned alongside it.
//
// A configuration that declares no timeout gets DefaultTimeout. The
// substitution happens here rather than at the loader so that a Config built
// by hand — a test, a future caller — cannot produce an unbounded run, and
// cannot produce a zero bound either: a zero timeout is a deadline that has
// already passed, which would stop every command the instant it started.
func NewRunner(root string, cfg Config) (*Runner, error) {
	if root == "" {
		return nil, &runError{Op: "new", Err: errors.New("empty root: a command must be given a directory to run in")}
	}
	if _, err := NewClassifier(cfg); err != nil {
		return nil, err
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return &Runner{root: root, timeout: timeout, pattern: cfg.ErrorPattern}, nil
}

// Timeout reports the bound this runner applies to one run. It is exposed so a
// caller can state the bound it is about to apply — the interface owes the
// user that sentence before the command runs, not after it is killed.
func (r *Runner) Timeout() time.Duration {
	if r == nil {
		return DefaultTimeout
	}
	return r.timeout
}

// Run executes one command to completion and returns what it did.
//
// The command is an argv list and never a string: the process is built with
// exec.CommandContext, so no argument the user wrote can be re-interpreted as
// shell syntax (D-02, T-05-11). Nothing here synthesizes an argument, there is
// no default command, and an empty argv is refused before a process exists.
//
// The bound covers the whole process group the command starts rather than its
// leader alone. A build that starts a compiler, a test binary and a watcher
// leaves three processes, and killing the leader orphans the other two; the
// group is what makes "stopped" mean stopped. Cancelling ctx takes the same
// route, which is why the model's Close() leaves nothing running when the user
// quits mid-build.
//
// Three outcomes are deliberately distinct:
//
//   - The command ran. Result carries its exit code whether or not that code
//     was zero, and the error is nil. A build that fails is a result, not a
//     runner failure — "your build is broken" and "we could not run your
//     command" mean different things to the person reading the pane.
//   - The run hit its own configured bound. TimedOut is set, the classification
//     describes what the command said before it was stopped, and the error is
//     nil. It is an outcome the pane states, not a fault, and it is the only
//     outcome that sets the flag.
//   - The run was abandoned: the caller's own context ended mid-run. The
//     returned error wraps the cause of that ending — context.Canceled for an
//     explicit cancellation, the deadline for one the caller set itself — and
//     the Result is the zero value: a partial count from a stream that was cut
//     short is a figure that cannot say how much of its evidence is missing,
//     and T-05-18 requires that every displayed figure can. A run the caller
//     ended is deliberately not reported as a timeout: the flag is what the
//     pane says this runner's bound did, and it did nothing.
func (r *Runner) Run(ctx context.Context, argv []string) (Result, error) {
	if r == nil || r.root == "" || r.timeout <= 0 {
		return Result{}, &runError{Op: "run", Err: errors.New("the runner was not built by NewRunner: it has no directory and no bound")}
	}
	if len(argv) == 0 {
		return Result{}, &runError{Op: "run", Err: errors.New("no command: an empty argv names no program to execute")}
	}

	// The rule belongs to the run, not to the runner: a reused Runner must not
	// carry one run's count into the next. Construction already proved this
	// pattern compiles, so the error below can only be a configuration that
	// changed under a Runner that never saw it.
	classifier, err := NewClassifier(Config{ErrorPattern: r.pattern})
	if err != nil {
		return Result{}, &runError{Op: "run", Argv: argv, Err: err}
	}

	// WithTimeoutCause and not WithTimeout: the cause is the only thing that
	// distinguishes this bound from a deadline the caller's own context carries,
	// and the outcome switch below reads it rather than the error.
	runCtx, cancel := context.WithTimeoutCause(ctx, r.timeout, errRunTimeout)
	defer cancel()

	start := time.Now()
	cmd := exec.CommandContext(runCtx, argv[0], argv[1:]...)
	cmd.Dir = r.root
	// Its own group, so the kill below reaches everything the command starts.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		// The negative pid is the group. A group that is already gone is not a
		// failure: the command finished between the context ending and this
		// call, and ErrProcessDone is the runtime's own way of being told so.
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil {
			if errors.Is(err, syscall.ESRCH) {
				return os.ErrProcessDone
			}
			return err
		}
		return nil
	}
	cmd.WaitDelay = groupWaitDelay

	// One writer for both streams, so the run's output arrives in the order the
	// process produced it and the reader holds one pipe rather than two it
	// would have to merge. io.Pipe serializes concurrent writes, which is what
	// lets stdout's and stderr's copiers share it.
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw

	if err := cmd.Start(); err != nil {
		_ = pw.Close()
		_ = pr.Close()
		return Result{}, &runError{Op: "start", Argv: argv, Err: err}
	}

	waitC := make(chan error, 1)
	go func() {
		waitErr := cmd.Wait()
		// Nothing else closes the write end: the copiers the runtime runs for
		// this command write into it and do not own it. Closing it here is what
		// ends the reader's loop, and it is safe because Wait has already
		// finished with the copiers.
		_ = pw.Close()
		waitC <- waitErr
	}()

	c := captureStream(pr, classifier)
	waitErr := <-waitC
	_ = pr.Close()

	result := Result{
		ExitCode:       cmd.ProcessState.ExitCode(),
		Duration:       time.Since(start),
		Errors:         c.errors,
		DroppedErrors:  c.dropped,
		TruncatedLines: c.truncated,
		Classification: classifier.Classification(),
	}

	// The cause and not the error: runCtx derives from the caller's context, so
	// its Err reads DeadlineExceeded whichever of the two timers fired, while
	// its cause names the one that did — this runner's sentinel, or whatever
	// ended the caller's own context. The arms below are decided on it, and the
	// two deadlines are what the decision is for.
	cause := context.Cause(runCtx)

	switch {
	case waitErr == nil:
		// The command ran to completion under its own steam, however it exited.
		// First, and deliberately: a command that finished before its context
		// ended is a result whatever the context did afterwards.
		return result, nil

	case errors.Is(cause, errRunTimeout):
		// D-04's bound fired. What the command said before it was stopped is
		// worth showing; the flag is what says why it stopped.
		result.TimedOut = true
		return result, nil

	case cause != nil:
		// The caller's own context ended mid-run: the run was abandoned rather
		// than finished, so no figure from it is offered as one. The cause is
		// what the caller is told, so a caller that set the deadline learns
		// that its own deadline ended the run rather than this runner's bound.
		return Result{}, &runError{Op: "cancel", Argv: argv, Err: cause}

	default:
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			// A non-zero exit or a signal: the command's own outcome, already
			// carried by ExitCode.
			return result, nil
		}
		// Anything else is the runner's failure: a cancellation that could not
		// be delivered, or a wait-delay bound that expired with a descendant
		// still holding the pipe.
		return result, &runError{Op: "wait", Argv: argv, Err: waitErr}
	}
}

// capture is what one run's stream yielded: the retained head, the number of
// accepted diagnostics that did not fit, and the number of lines the reader
// had to cut to hold one.
type capture struct {
	errors    []string
	dropped   int
	truncated int
}

// captureStream reads a run's combined output to its end, sanitizing each line
// and feeding it to the rule.
//
// It reads to the end even when the retained budget was spent long before. The
// reader is the pipe's only consumer, so stopping would leave the child
// blocked writing into a full pipe: the bound is on what is kept, never on
// what is read, and that is also what makes DroppedErrors an honest count.
//
// The runner is the parse boundary (T-05-15). Output belongs to whatever the
// command ran — a dependency's build script, a test written to be hostile to a
// terminal — so each line crosses internal/log.Sanitize here, once, before the
// rule sees it and before any renderer could. A later change that moved
// sanitization to the renderer would fail the escape-sequence test first.
func captureStream(pr io.Reader, classifier *Classifier) capture {
	var c capture
	reader := &lineReader{br: bufio.NewReader(pr)}
	for {
		text, truncated, ok := reader.next()
		if !ok {
			return c
		}
		if truncated {
			c.truncated++
		}
		line := log.Sanitize(text)
		if !classifier.Observe(line) {
			continue
		}
		if len(c.errors) < RetainedErrorLines {
			c.errors = append(c.errors, line)
			continue
		}
		c.dropped++
	}
}

// lineReader turns a byte stream into lines, capping each at MaxLineBytes
// while still consuming the whole line.
//
// The cap is what keeps one pathological line — a minified bundle written to
// stderr, a progress bar emitted without a newline — from becoming unbounded
// memory. Consuming the rest of that line is what keeps the cap from becoming
// a truncation of the stream: the bytes past the cap are dropped rather than
// read as a line of their own, so the line after them is a line and not a
// fragment of the one before.
type lineReader struct {
	br  *bufio.Reader
	buf []byte
}

// next returns the next line, whether it had to be cut to MaxLineBytes, and
// whether there was a line at all.
//
// bufio.Reader.ReadLine is what does the work: it returns an over-long line in
// pieces rather than failing on it, so no line length can end the read. It
// strips the line's own ending, and its final call at end of input reports the
// end rather than a line, so a stream that does not end in a newline loses
// nothing.
func (r *lineReader) next() (string, bool, bool) {
	r.buf = r.buf[:0]
	truncated := false
	for {
		chunk, isPrefix, err := r.br.ReadLine()
		if err != nil {
			// End of input, or a read error. Either way there is no further
			// line: the run's outcome is the process's, and the stream's end is
			// the stream's.
			return "", false, false
		}
		if len(chunk) > 0 {
			if room := MaxLineBytes - len(r.buf); room > 0 {
				if len(chunk) <= room {
					r.buf = append(r.buf, chunk...)
				} else {
					r.buf = append(r.buf, chunk[:room]...)
					truncated = true
				}
			} else {
				truncated = true
			}
		}
		if !isPrefix {
			return string(r.buf), truncated, true
		}
	}
}
