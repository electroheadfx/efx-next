// Command efx-next is the single binary entry point: one `main` package, the
// only place os.Exit is called, and the only place typed errors are mapped to
// exit codes. Every package below returns errors instead.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/electroheadfx/efx-next/internal/follow"
	"github.com/electroheadfx/efx-next/internal/git"
	"github.com/electroheadfx/efx-next/internal/gsd"
	"github.com/electroheadfx/efx-next/internal/log"
	"github.com/electroheadfx/efx-next/internal/render"
	"github.com/electroheadfx/efx-next/internal/tui"
	"github.com/electroheadfx/efx-next/internal/watch"
)

// defaultLimit is the size of the bounded first window (D-08).
const defaultLimit = 100

// Exit codes. The published contract is deliberately two-valued so a script
// can branch on a single condition (01-03 decision lock): 0 is success,
// including the empty-repository case; 1 is every rejected flag, unknown
// invocation, outside-a-repository run and runtime failure.
const (
	exitOK      = 0
	exitFailure = 1
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	// No subcommand is the interactive view; a leading dash is its one flag
	// (`--color`), so it dispatches here rather than to the unknown-command
	// branch below.
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return runTUI(args)
	}
	switch args[0] {
	case "log":
		return runLog(args[1:])
	case "recap":
		return runRecap(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "efx-next: unknown command %q\n", args[0])
		return exitFailure
	}
}

// runTUI is the interactive entry point (CLI-01). Its guard order is the
// contract: the terminal probe first, so a redirected run is refused before
// any git fork and cannot leave partial alt-screen state; then discovery, so
// the Phase-1 copy is reused verbatim outside a repository.
func runTUI(args []string) int {
	fs := flag.NewFlagSet("efx-next", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	colorMode := fs.String("color", "auto", "colour output: auto, always or never")
	if err := fs.Parse(args); err != nil {
		// --help lands here too: the usage line is already on stderr and the
		// two-valued contract has no room for a third code.
		return exitFailure
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "efx-next: unknown command %q\n", fs.Arg(0))
		return exitFailure
	}

	// One probe per invocation, the same single call site runLog uses, so the
	// TUI never inspects the stream itself.
	profile := render.ProfileFrom(*colorMode, os.Stdout)
	if !profile.Terminal {
		fmt.Fprintln(os.Stderr, "efx-next: the interactive view needs a terminal; use efx-next log or efx-next log --json")
		return exitFailure
	}

	ctx := context.Background()

	gitDir, err := git.Discover(ctx)
	if err != nil {
		if errors.Is(err, git.ErrNotARepo) {
			fmt.Fprintln(os.Stderr, "efx-next: not a git repository")
			return exitFailure
		}
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}

	// The common dir is required for the same reason --follow requires it: an
	// unresolvable root is a loud failure, never a silently narrower watch set
	// (D-12/T-05-03).
	commonDir, err := git.CommonDir(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}

	// The model receives the same two-root watch set runFollow constructs: it is
	// what a degraded `r` rebuilds the watcher from, and it must be the roots
	// the follower was originally built on (D-13). The project root rides the
	// options struct, resolved here exactly as runRecap resolves it (D-10): the
	// work tree's top level, the tree the process is standing in — an ordinary
	// checkout, a subdirectory and a linked worktree alike. The empty dir is
	// this process's own working directory, the one Discover resolved the
	// repository from, so the root is never re-derived from a path that has
	// already been absolutised. The TUI package never calls os.Getwd: the root
	// is resolved here and handed over.
	root, err := git.WorktreeRoot(ctx, "")
	if err != nil {
		// A repository whose top level cannot be resolved must still render: the
		// derivation this function replaced is the fallback, never an exit.
		root = filepath.Dir(gitDir)
	}
	err = tui.Run(ctx, watch.Roots{GitDir: gitDir, CommonDir: commonDir}, follow.Options{Limit: defaultLimit},
		tui.Options{Profile: profile, ProjectRoot: root})
	code := tui.ExitCode(err)
	if code != exitOK {
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
	}
	return code
}

func runLog(args []string) int {
	fs := flag.NewFlagSet("log", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	asJSON := fs.Bool("json", false, "print one JSON envelope instead of the text mirror")
	limit := fs.Int("limit", defaultLimit, "maximum number of commits in the window")
	skip := fs.Int("skip", 0, "number of commits to skip (paging offset)")
	followMode := fs.Bool("follow", false, "stream refreshes as they happen")
	colorMode := fs.String("color", "auto", "colour output: auto, always or never")
	if err := fs.Parse(args); err != nil {
		// The flag package already names the offending flag on stderr; the
		// contract only fixes the exit code (decision lock).
		return exitFailure
	}
	// Validated on the parsed integers, before any argv is constructed and
	// before any git process is spawned, so a user value can never reach git
	// as a flag (T-01-03, T-03-03). A limit below 1 is rejected rather than
	// silently treated as unlimited.
	if *limit < 1 || *skip < 0 {
		fmt.Fprintln(os.Stderr, "efx-next: --limit must be at least 1 and --skip must be at least 0")
		return exitFailure
	}

	// The colour profile is resolved exactly once per invocation and passed
	// down; no presenter inspects the environment or the stream itself (D-05).
	profile := render.ProfileFrom(*colorMode, os.Stdout)

	ctx := context.Background()

	gitDir, err := git.Discover(ctx)
	if err != nil {
		if errors.Is(err, git.ErrNotARepo) {
			fmt.Fprintln(os.Stderr, "efx-next: not a git repository")
			return exitFailure
		}
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}

	if *followMode {
		return runFollow(ctx, gitDir, follow.Options{Limit: *limit, Skip: *skip}, profile, *asJSON)
	}

	head, headOK, err := git.HeadSHA(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}
	var headPtr *string
	if headOK {
		headPtr = &head
	}

	token, err := git.NewToken()
	if err != nil {
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}

	// An unborn HEAD has no history to walk; git log would fail on it. It is
	// a valid state: head stays null and the window stays empty (D-09).
	var lines []string
	if headOK {
		// The extraction budget is always skip+limit and --skip is never
		// passed to git: git re-derives the graph from wherever its traversal
		// starts, so delegating the offset would rewrite lane prefixes at the
		// page boundary (D-02). The double-read guard around it means a repo
		// that moved mid-extraction is retried, never rendered (Pattern 2).
		lines, err = log.GuardedExtract(4,
			func() ([]string, error) {
				return git.Extract(ctx, gitDir, *skip+*limit, token)
			},
			func() (string, error) {
				headBytes, err := git.ReadHead(gitDir)
				if err != nil {
					return "", err
				}
				refs, err := git.RefsList(ctx, gitDir)
				if err != nil {
					return "", err
				}
				return log.Fingerprint(headBytes, refs), nil
			})
		if err != nil {
			fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
			return exitFailure
		}
	}

	win := log.ParseWindow(lines, token)
	// Windowing happens on parsed commits, after the replay-from-root
	// extraction, so raccord rows are never counted (decision lock).
	win.Commits = log.Slice(win.Commits, *skip, *limit)
	win.Head = headPtr

	if *asJSON {
		if err := render.WriteEnvelope(os.Stdout, win); err != nil {
			fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
			return exitFailure
		}
		return exitOK
	}

	if err := render.WriteText(os.Stdout, win, profile); err != nil {
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}
	return exitOK
}

// runRecap is the headless recap entry point (RECAP-01). It mirrors runLog's
// order exactly — flags, then validation, then one colour probe, then
// discovery, then work — so the two subcommands cannot disagree about what a
// rejected invocation looks like.
func runRecap(args []string) int {
	fs := flag.NewFlagSet("recap", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	asJSON := fs.Bool("json", false, "print one JSON envelope instead of the text report")
	colorMode := fs.String("color", "auto", "colour output: auto, always or never")
	if err := fs.Parse(args); err != nil {
		// The flag package already names the offending flag on stderr; the
		// contract only fixes the exit code.
		return exitFailure
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "efx-next: unknown command %q\n", fs.Arg(0))
		return exitFailure
	}

	// Resolved exactly once per invocation; no presenter inspects the
	// environment or the stream itself.
	profile := render.ProfileFrom(*colorMode, os.Stdout)

	ctx := context.Background()

	gitDir, err := git.Discover(ctx)
	if err != nil {
		if errors.Is(err, git.ErrNotARepo) {
			fmt.Fprintln(os.Stderr, "efx-next: not a git repository")
			return exitFailure
		}
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}

	// D-10: the project root is the work tree's top level as git reports it,
	// never os.Getwd's literal result and never the discovered git directory's
	// parent — inside a linked worktree that parent is
	// <main>/.git/worktrees/<name>, a path with no work tree above it and no
	// `.planning/` under it. Running from a subdirectory therefore reads the
	// same tree as running from the root, and a linked worktree reads its own.
	// The empty dir is this process's working directory: the one Discover
	// resolved the repository from, so nothing is re-derived from an
	// already-absolutised path.
	root, err := git.WorktreeRoot(ctx, "")
	if err != nil {
		// An unresolvable top level is a degradation, not an exit: a bare-ish or
		// otherwise unusual repository still gets its report from the previous
		// derivation rather than a failure message.
		root = filepath.Dir(gitDir)
	}
	m, err := gsd.Parse(root)
	if err != nil {
		// Only the two typed input failures reach here — an unreadable
		// `.planning/` root, or a scan that cannot run at all. Artifact damage
		// is published as data in the model's problems array (D-05).
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}

	if *asJSON {
		if err := render.WriteRecapEnvelope(os.Stdout, m); err != nil {
			fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
			return exitFailure
		}
		return exitOK
	}

	if err := render.WriteRecapText(os.Stdout, m, profile); err != nil {
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}
	return exitOK
}

// runFollow wires D-11's three --follow surfaces and D-12's watcher-death
// contract. It is the only new stdout writer in the program, and every byte it
// writes is rendered from the sanitized model by internal/render — raw git
// output never reaches the terminal (T-02-06).
//
// Initial emission is the follower's contract, not re-decided here: Run emits
// the initial window exactly once before entering its loop, so a TTY repaint is
// populated at startup and the NDJSON stream opens with one complete snapshot
// envelope. Adding a second initial render here would duplicate the opening
// line.
func runFollow(ctx context.Context, gitDir string, opts follow.Options, profile render.Profile, asJSON bool) int {
	if !asJSON && !profile.Terminal {
		// The guard reads Profile.Terminal and never Profile.Enabled: colour
		// and terminal-ness are independent decisions, so keying on Enabled
		// would refuse to repaint a --color=never TTY and would happily
		// repaint a pipe under --color=always. Without a terminal, text output
		// could only be a silently truncated stream, so it is an explicit
		// error naming the machine-readable mode instead.
		fmt.Fprintln(os.Stderr, "efx-next: --follow needs a terminal to repaint; use --json for a line-per-refresh stream")
		return exitFailure
	}

	// diagnostics is filled once the watcher exists; the TTY emit wrapper reads
	// it at the first emit, which can only happen inside f.Run — after
	// follow.New has returned and the slice has been populated.
	var diagnostics []string
	diagnosticsReported := false
	reportDiagnostics := func() {
		if diagnosticsReported {
			return
		}
		diagnosticsReported = true
		for _, d := range diagnostics {
			fmt.Fprintf(os.Stderr, "efx-next: watch diagnostic: %s\n", d)
		}
	}

	var emit follow.EmitFunc
	if asJSON {
		// render.WriteEnvelope marshals the whole object before writing and
		// terminates every value with exactly one newline, so one call is one
		// complete NDJSON line with no stray blank separator. os.Stdout is
		// unbuffered, so a pipe reader sees each refresh as it happens.
		emit = func(win log.Window) error { return render.WriteEnvelope(os.Stdout, win) }
	} else {
		emit = func(win log.Window) error {
			if err := repaint(os.Stdout, win, profile); err != nil {
				return err
			}
			// The opening repaint begins by clearing the screen, so a
			// diagnostic written before it would be erased before it could be
			// read and a degraded watch set would look exactly like a healthy
			// idle log (WR-03). Write it once the first frame has been painted.
			reportDiagnostics()
			return nil
		}
	}

	// The second root is resolved HERE and nowhere else: --follow is the only
	// mode that watches anything, so a one-shot `log` invocation must not pay
	// for a second git fork (runLog never calls this), and it is resolved after
	// the terminal guard so a rejected invocation spends no fork either.
	//
	// An unresolvable common dir is a loud failure, never a fall back to the
	// git dir alone: a permanently narrower watch set is the stale-silently
	// failure mode D-12 forbids (T-05-03).
	commonDir, err := git.CommonDir(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}

	f, err := follow.New(watch.Roots{GitDir: gitDir, CommonDir: commonDir}, opts, emit)
	if err != nil {
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}
	defer f.Close()

	// A degraded watch set is announced once: registration-time degradation (an
	// absent required ref directory, a namespace directory that could not be
	// added) is otherwise indistinguishable from a healthy idle log. stderr
	// only — the stdout contract stays pure (T-04-04), and a diagnostic is not
	// an error, so the stream still opens.
	//
	// WHERE it lands is mode-dependent. A JSON consumer does not share a screen
	// between stderr and stdout, so it is written before the stream opens; the
	// TTY path instead writes it from the emit wrapper above, once the opening
	// repaint has cleared and redrawn the screen (WR-03).
	diagnostics = f.Diagnostics()
	if asJSON {
		reportDiagnostics()
	}

	if err := f.Run(ctx); err != nil {
		// A failure before the first frame still owes the diagnostics.
		reportDiagnostics()
		if asJSON {
			// D-12: the stream closes with a final machine-readable error
			// object, so a consumer can never mistake a dead follower for a
			// live one that has nothing to report.
			writeStreamError(os.Stdout, err)
		}
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}
	return exitOK
}

// repaint is the TTY full repaint, gitlglive-style: clear the screen, then
// redraw the whole bounded window from the top rather than appending, because
// the window is re-extracted whole. The escape sequence is the only one this
// program emits outside the presenters' SGR styling.
func repaint(w io.Writer, win log.Window, p render.Profile) error {
	if _, err := io.WriteString(w, "\x1b[2J\x1b[H"); err != nil {
		return err
	}
	return render.WriteText(w, win, p)
}

// writeStreamError writes the final NDJSON error object. A write failure is
// deliberately ignored: the stream is already failing, and there is nowhere
// left to report it to but the exit code, which the caller sets.
func writeStreamError(w io.Writer, err error) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(struct {
		Error string `json:"error"`
	}{Error: err.Error()})
}
