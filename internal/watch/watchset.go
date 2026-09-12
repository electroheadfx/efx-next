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
	"sort"
	"strings"
)

// forbiddenWatchDirs are the git-internal directories that must never enter the
// watch set. kqueue requires one file descriptor for every file inside a watched
// directory, and objects/ scales with the repository's object count — a real
// repository has thousands of loose objects. hooks/, info/ and worktrees/ are
// simply never mutated by a commit, a checkout, a branch or a tag.
var forbiddenWatchDirs = []string{"objects", "hooks", "info", "worktrees"}

// namespaceRoots are the only git-internal trees the watch set ever enters: the
// ref trees that grow nested branch/tag/remote namespaces and their reflog
// mirrors. refs/heads, refs/tags and refs/remotes are the entry points into
// refs/; logs/ mirrors them (logs/refs/heads/<ns>/…). Nothing else under .git
// is descended into.
var namespaceRoots = []string{"refs", "logs"}

// maxNamespaceDepth bounds the descent below each namespace root. kqueue costs
// one descriptor per watched directory plus one per file inside it, and the
// number of namespace directories is repository-derived, so a pathologically
// deep ref tree truncates with a diagnostic rather than becoming an fd bomb
// (T-04-02). Eight levels covers refs/heads/<team>/<subteam>/<release>/… with
// room to spare.
const maxNamespaceDepth = 8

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
	// Namespaces is the declared coverage list: the absolute namespace
	// directories discovered beneath the namespace roots at build time, sorted.
	// Register adds it after Required and Optional. It exists because a ref
	// named feature/one lives in refs/heads/feature/, and fsnotify's kqueue
	// backend never enumerates a directory it discovers inside another watch —
	// only an explicit Add on the namespace directory makes a later write
	// inside it observable.
	Namespaces []string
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
//     `--all` also covers. The directory itself only reveals the creation of a
//     remote namespace; the namespace directory itself is covered by the
//     discovered Namespaces list, because kqueue never enumerates a directory
//     it discovers inside another watch.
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

	// Namespace coverage: every directory beneath the ref trees. The fixed
	// entries above are the entry points into those trees, not the leaves — a
	// ref named feature/one lives one directory deeper, and kqueue will not
	// report a write there unless the directory itself was added.
	namespaces, nsDiagnostics := discoverNamespaces(abs, set.Required, set.Optional)
	set.Namespaces = namespaces
	set.Diagnostics = append(set.Diagnostics, nsDiagnostics...)

	// Assertion of the security invariant (T-02-01): every path must live
	// inside the git directory and outside the unbounded directories. The fixed
	// literals cannot violate it by construction; the namespace list is
	// repository-derived, so asserting over it is what keeps the invariant
	// meaningful for paths the filesystem proposes.
	for _, p := range setPaths(set) {
		if reason := unsafeWatchPath(abs, p); reason != "" {
			return nil, &Error{Op: "build", Path: p, Err: fmt.Errorf("refusing to watch: %s", reason)}
		}
	}
	return set, nil
}

// setPaths returns Required, Optional and the discovered Namespaces.
func setPaths(set *Set) []string {
	out := make([]string, 0, len(set.Required)+len(set.Optional)+len(set.Namespaces))
	out = append(out, set.Required...)
	out = append(out, set.Optional...)
	out = append(out, set.Namespaces...)
	return out
}

// discoverNamespaces walks the namespace roots and returns every directory
// found beneath them, sorted, together with one diagnostic for each directory
// whose descent was truncated by maxNamespaceDepth.
//
// registered lists the paths the set registers separately (the fixed literals
// in Build): they are not repeated in the result — refs/heads is an entry
// point, not a namespace — but they are still descended through, because that
// is exactly where a namespace such as refs/heads/feature lives. Symlinks are
// never followed: os.ReadDir reports a symlink as a non-directory, so a link
// out of the git directory cannot drag the watch set with it. Paths
// unsafeWatchPath rejects are skipped without being descended.
func discoverNamespaces(gitDir string, registered ...[]string) (dirs []string, diagnostics []string) {
	skip := make(map[string]struct{})
	for _, list := range registered {
		for _, p := range list {
			skip[p] = struct{}{}
		}
	}
	for _, root := range namespaceRoots {
		base := filepath.Join(gitDir, root)
		if !isDir(base) {
			continue
		}
		dirs = append(dirs, walkNamespaces(gitDir, base, 0, skip, &diagnostics)...)
	}
	sort.Strings(dirs)
	return dirs, diagnostics
}

// walkNamespaces recurses through one namespace root. depth counts the path
// components below the root, so refs/heads/feature is depth 2 under refs.
func walkNamespaces(gitDir, dir string, depth int, skip map[string]struct{}, diagnostics *[]string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil // unreadable or vanished: nothing to cover, nothing to report
	}
	var out []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue // ref files, and symlinks (never followed)
		}
		child := filepath.Join(dir, entry.Name())
		if unsafeWatchPath(gitDir, child) != "" {
			continue
		}
		if depth+1 > maxNamespaceDepth {
			*diagnostics = append(*diagnostics, fmt.Sprintf(
				"ref namespace %s is deeper than the %d-level watch bound; it and its descendants are not watched",
				child, maxNamespaceDepth))
			continue
		}
		if _, ok := skip[child]; !ok {
			out = append(out, child)
		}
		out = append(out, walkNamespaces(gitDir, child, depth+1, skip, diagnostics)...)
	}
	return out
}

// NamespaceDir reports whether p may be added to the watch set at runtime: an
// absolute path that is a real directory (never a symlink) beneath one of the
// namespace roots, with no `..` component anywhere in its spelling.
//
// It is the single structural guard on repository-derived watch paths, which is
// what the runtime path introduces: the path arrives from an fsnotify Create
// event — from the filesystem, not from this file's fixed literals — so it must
// be validated before it can reach watcher.Add (T-04-01, extending T-02-01).
//
// It deliberately does not consult s.Namespaces: its whole purpose is to admit
// a directory that did not exist when Build ran.
func (s *Set) NamespaceDir(p string) bool {
	if s == nil || s.GitDir == "" || !filepath.IsAbs(p) {
		return false
	}
	// Reject a raw `..` component before anything else: the guard must not rely
	// on filepath.Rel's cleaning to neutralise a traversal spelling.
	for _, part := range strings.Split(filepath.ToSlash(p), "/") {
		if part == ".." {
			return false
		}
	}
	// Lstat, not Stat: a symlink is a non-directory here, so a link pointing out
	// of the git directory can never extend the watch set to its target.
	fi, err := os.Lstat(p)
	if err != nil || !fi.IsDir() {
		return false
	}
	rel, err := filepath.Rel(s.GitDir, p)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	first, _, _ := strings.Cut(rel, string(filepath.Separator))
	for _, root := range namespaceRoots {
		if first == root {
			return unsafeWatchPath(s.GitDir, p) == ""
		}
	}
	return false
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
