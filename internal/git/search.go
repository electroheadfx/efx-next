package git

import (
	"context"
	"fmt"
	"strings"
)

// SearchSpec is the structured form of a user query, and these three fields
// are the only query-to-git conduit: no other package may build search argv.
// The grammar in the TUI produces this value; only SearchArgs turns it into a
// child process's arguments, so no user text ever reaches a shell or a bare
// positional.
//
// A filter is a live lens (D-06), not a snapshot: the spec travels on
// follow.Options and every refresh re-runs the traversal, so the view always
// reflects the current history rather than a window that was filtered once.
//
// The nil *SearchSpec is how "no filter" is expressed. A zero-valued struct
// cannot say "unfiltered" without an extra boolean, and the unfiltered path
// must stay byte-identical to Phase 1's bounded extraction for the --follow
// regression net.
type SearchSpec struct {
	// Grep is the subject scope: git's --grep matches the commit message.
	Grep string
	// Author matches the author identity, exactly as git's --author does.
	Author string
	// Path is a pathspec, passed after `--` so it can never be read as a flag.
	// It is never empty-with-a-space: the grammar hands over one path token.
	Path string
}

// Empty reports whether the spec carries no filter at all. It is what tells
// the caller to clear the query (nil) rather than install an empty one.
func (s SearchSpec) Empty() bool {
	return s.Grep == "" && s.Author == "" && s.Path == ""
}

// String renders the spec back as the prefix grammar the prompt accepted:
// `author:<text> path:<text> <subject text>`, with empty scopes omitted.
//
// It is the footer marker's source, and it is deliberately reconstructed from
// the parsed fields rather than copied from the raw prompt buffer: a value the
// grammar dropped cannot come back through the marker, and the rendered text
// is reproducible from the exact spec that was handed to git.
func (s SearchSpec) String() string {
	parts := make([]string, 0, 3)
	if s.Author != "" {
		parts = append(parts, "author:"+s.Author)
	}
	if s.Path != "" {
		parts = append(parts, "path:"+s.Path)
	}
	if s.Grep != "" {
		parts = append(parts, s.Grep)
	}
	return strings.Join(parts, " ")
}

// SearchArgs returns the argv for a filtered traversal: LogArgs's elements
// (including the budget formatted by strconv.Itoa), then the query, then the
// pathspec.
//
// Option position is load-bearing, not cosmetic:
//
//   - --fixed-strings must precede both pattern options, and it is emitted only
//     when at least one pattern is present, so an unfiltered traversal stays
//     byte-identical to LogArgs.
//   - --grep=<text> / --author=<text> are --flag=value forms because a value in
//     that form is never re-parsed as a flag (probed: a bare --all IS a git
//     flag, while --grep=--all matches nothing and errors on nothing).
//   - -- terminates option parsing, so it must be last: everything after it is
//     a pathspec and nothing there can be read as an option again.
//
// --fixed-strings is also the correctness fix (Pitfall 5): git's limiting
// patterns are POSIX basic regex by default, so without it a typed `.` matches
// the whole history and a typed `*` makes git fail. It covers --author as well
// as --grep (probed).
//
// No shell is ever involved: runGitIn execs git with this slice directly, so an
// element can never be re-parsed a second time.
func SearchArgs(token string, maxCommits int, spec SearchSpec) []string {
	args := LogArgs(token, maxCommits)
	if spec.Grep != "" || spec.Author != "" {
		args = append(args, "--fixed-strings")
	}
	if spec.Grep != "" {
		args = append(args, "--grep="+spec.Grep)
	}
	if spec.Author != "" {
		args = append(args, "--author="+spec.Author)
	}
	if spec.Path != "" {
		args = append(args, "--", spec.Path)
	}
	return args
}

// Search is the traversal twin of Extract: it runs the filtered traversal
// (SearchArgs) through the shared read-only child environment — the same
// GIT_OPTIONAL_LOCKS=0 / GIT_PAGER=cat / GIT_TERMINAL_PROMPT=0 that no call
// site may bypass — and returns stdout split into lines, dropping the single
// trailing empty element produced by the final newline. It is the only place a
// query becomes a child process's argv.
//
// A search that matches nothing is not an error: git exits 0 with empty
// output, so the result is an empty slice and a nil error, and the caller
// renders the zero-match state (probed: `git log -- nonexistent-path`). There
// is deliberately no zero-exit-nonempty-output special case.
//
// Under a filter git draws lanes only among the commits it emits, so the
// returned rows are mostly a bare `* ` with no raccord lines: the graph loses
// its topology under a filter (Pitfall 6). That is expected, not a rendering
// defect, and the parse/render model handles it unchanged. "Fixing" it would
// need a second traversal and would contradict D-04's one-traversal-per-run
// rule.
func Search(ctx context.Context, gitDir string, maxCommits int, token string, spec SearchSpec) ([]string, error) {
	stdout, stderr, err := runGitIn(ctx, gitDir, SearchArgs(token, maxCommits, spec)...)
	if err != nil {
		return nil, fmt.Errorf("git log in %s: %w: %s", gitDir, err, strings.TrimSpace(string(stderr)))
	}
	lines := strings.Split(string(stdout), "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	return lines, nil
}
