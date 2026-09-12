// Package watch is the adapter tier that owns filesystem watching: the bounded
// directory-only watch set over a repository's git internals, the fsnotify
// registration, and the health invariant that turns a lost watch into a loud
// failure instead of a silent stall (D-12).
//
// It is deliberately the only package in efx-next that imports fsnotify and the
// only one that touches .git without executing git. Registration is read-only:
// watching a directory never opens the files inside it for writing, and no ref
// file is ever touched.
package watch

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// forbiddenWatchDirs are the git-internal directories that must never enter the
// watch set. kqueue requires one file descriptor for every file inside a watched
// directory, and objects/ scales with the repository's object count — a real
// repository has thousands of loose objects. hooks/, info/ and worktrees/ are
// simply never mutated by a commit, a checkout, a branch or a tag.
var forbiddenWatchDirs = []string{"objects", "hooks", "info", "worktrees"}

// Set is the bounded watch set: exactly the git-internal directories that git
// actually mutates for ref/HEAD changes, and nothing else.
//
// Every entry exists because an event was observed on it for at least one of
// commit / branch / checkout / tag. Directory watches are not an optimisation:
// on checkout the old HEAD vnode fires a delete and fsnotify drops a file watch
// for good, and a file watch on HEAD never fires on a plain commit at all
// because HEAD's content does not change when committing (Anti-Pattern 1).
type Set struct {
	// GitDir is the absolute git directory every entry is derived from. It is
	// the only path component taken from outside this file, and it comes from
	// `git rev-parse --absolute-git-dir` — never from ref-name data, so a
	// crafted branch name cannot become a path-traversal vector (T-02-01).
	GitDir string
	// Required entries must stay registered; losing one is a watcher-death
	// event, not a degraded mode.
	Required []string
	// Optional entries are registered only when they already exist: they are
	// absent in a fresh repository and after some ref backends repack.
	Optional []string
	// Diagnostics records the non-fatal observations made while building the
	// set — an absent required ref directory is reported here rather than
	// aborting startup, which is the hedge against an exotic (reftable) layout.
	Diagnostics []string
	// ProjectedDescriptors is the upper-bound file-descriptor cost of the watch
	// set, derived from the entry counts of the optional ref directories. It
	// exists so the descriptor-exhaustion diagnostic can name a number.
	ProjectedDescriptors int
}

// Build constructs the watch set for one git directory.
//
// Every path is `<gitDir>` plus a fixed literal. The justification for each
// entry, written down because an unjustified watch is a leaked descriptor:
//
//   - `<gitDir>` — fires a Write on every commit (index churn, COMMIT_EDITMSG),
//     on every checkout (HEAD.lock created, written and renamed away) and on
//     every `git gc` (gc.pid.lock, packed-refs.lock, packed-refs).
//   - `<gitDir>/refs` — catches the creation and removal of whole ref
//     namespaces; required and cheap.
//   - `<gitDir>/refs/heads` — fires on every commit and on branch creation.
//   - `<gitDir>/refs/tags` — required for `git tag`, which produced literally
//     zero events without it (D-03's `--all` scope depends on this).
//   - `<gitDir>/refs/remotes` — same argument for remote-tracking refs, which
//     `--all` also covers.
//   - `<gitDir>/logs` — reflog writes; redundant with refs/heads, cheap.
func Build(gitDir string) (*Set, error) {
	if strings.TrimSpace(gitDir) == "" {
		return nil, &Error{Op: "build", Path: gitDir, Err: fmt.Errorf("empty git directory")}
	}
	abs, err := filepath.Abs(gitDir)
	if err != nil {
		return nil, &Error{Op: "build", Path: gitDir, Err: err}
	}
	abs = filepath.Clean(abs)
	info, err := os.Stat(abs)
	if err != nil {
		return nil, &Error{Op: "build", Path: abs, Err: err}
	}
	if !info.IsDir() {
		return nil, &Error{Op: "build", Path: abs, Err: fmt.Errorf("not a directory")}
	}

	set := &Set{GitDir: abs, Required: []string{abs}}

	// The required ref directories are asserted, not assumed. A missing one is
	// reported and dropped from Required rather than failing startup: a crash
	// on an exotic ref backend would be a worse failure mode than a diagnostic,
	// and a directory that does not exist cannot be registered anyway.
	for _, p := range []string{
		filepath.Join(abs, "refs"),
		filepath.Join(abs, "refs", "heads"),
	} {
		if !isDir(p) {
			set.Diagnostics = append(set.Diagnostics,
				fmt.Sprintf("required watch directory %s is absent; its parent is watched instead (exotic ref backend?)", p))
			continue
		}
		set.Required = append(set.Required, p)
	}

	set.Optional = []string{
		filepath.Join(abs, "refs", "tags"),
		filepath.Join(abs, "refs", "remotes"),
		filepath.Join(abs, "logs"),
	}
	set.ProjectedDescriptors = projectDescriptors(set.Optional)

	// Assertion of the security invariant (T-02-01): every path must live
	// inside the git directory and outside the unbounded directories. The paths
	// above are fixed literals plus gitDir, so this cannot fire today; it fires
	// the day someone edits that list.
	for _, p := range setPaths(set) {
		if reason := unsafeWatchPath(abs, p); reason != "" {
			return nil, &Error{Op: "build", Path: p, Err: fmt.Errorf("refusing to watch: %s", reason)}
		}
	}
	return set, nil
}

// setPaths returns Required followed by Optional.
func setPaths(set *Set) []string {
	out := make([]string, 0, len(set.Required)+len(set.Optional))
	out = append(out, set.Required...)
	out = append(out, set.Optional...)
	return out
}

// unsafeWatchPath reports why p may not enter the watch set, or "" when it is
// acceptable. A path is acceptable only when it is the git directory itself or
// lives beneath it, and is not one of the forbidden directories.
func unsafeWatchPath(gitDir, p string) string {
	rel, err := filepath.Rel(gitDir, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "outside the git directory"
	}
	for _, bad := range forbiddenWatchDirs {
		if rel == bad || strings.HasPrefix(rel, bad+string(filepath.Separator)) {
			return "under " + bad + "/"
		}
	}
	return ""
}

// projectDescriptors is an upper-bound projection of the descriptors the watch
// set will cost: the number of entries in each optional directory. One `git gc`
// packs every loose ref away, so a tag-heavy repository is the realistic route
// to EMFILE — the number is what the diagnostic names.
func projectDescriptors(dirs []string) int {
	total := 0
	for _, d := range dirs {
		entries, err := os.ReadDir(d)
		if err != nil {
			continue // absent or unreadable directories cost nothing to watch
		}
		total += len(entries)
	}
	return total
}

func isDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}
