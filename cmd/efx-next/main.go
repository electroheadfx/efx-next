// Command efx-next is the single binary entry point: one `main` package, the
// only place os.Exit is called, and the only place typed errors are mapped to
// exit codes. Every package below returns errors instead.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/lmarques/efx-next/internal/git"
	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/render"
)

// defaultLimit is the size of the bounded first window (D-08).
const defaultLimit = 100

// Exit codes: 0 success, 1 runtime failure (outside a repository, git error),
// 2 usage error (unknown flag, negative window value).
const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: efx-next log [--json] [--limit N] [--skip M]")
		return exitUsage
	}
	switch args[0] {
	case "log":
		return runLog(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "efx-next: unknown command %q\n", args[0])
		return exitUsage
	}
}

func runLog(args []string) int {
	fs := flag.NewFlagSet("log", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	asJSON := fs.Bool("json", false, "print one JSON envelope instead of the text mirror")
	limit := fs.Int("limit", defaultLimit, "maximum number of commits in the window")
	skip := fs.Int("skip", 0, "number of commits to skip (paging offset)")
	// --follow (plan 01-02) is declared here from day one so the CLI surface
	// is stable; it is wired in its own task.
	fs.Bool("follow", false, "stream refreshes as they happen")
	colorMode := fs.String("color", "auto", "colour output: auto, always or never")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	// Validated before any argv is constructed, so a user value can never
	// reach git as a flag (T-01-03).
	if *limit < 0 || *skip < 0 {
		fmt.Fprintln(os.Stderr, "efx-next: --limit and --skip must be non-negative")
		return exitUsage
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
