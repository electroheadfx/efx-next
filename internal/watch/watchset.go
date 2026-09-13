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

// Roots are the directories the bounded watch set is derived from: the git
// directory git resolved for the process working directory
// (`git rev-parse --absolute-git-dir`), and the shared directory that holds the
// refs (`git rev-parse --git-common-dir`).
//
// In an ordinary checkout the two name the same directory. Inside a linked
// worktree they are distinct: GitDir is <main>/.git/worktrees/<name> — whose
// refs/ is empty — while CommonDir is its ancestor <main>/.git, where every ref
// the worktree creates is actually written. An empty CommonDir is the
// documented single-root spelling and folds onto GitDir.
type Roots struct {
	GitDir    string
	CommonDir string
}

// dirs returns the canonical root list: trimmed, absolutised, cleaned and
// symlink-resolved, deduped, and sorted so every derived list is deterministic.
//
// EvalSymlinks is load-bearing on macOS: `git rev-parse --absolute-git-dir`
// answers with the realpath (/private/var/...) while filepath.Abs of
// `--git-common-dir` answers with the path as spelled (/var/...), so the two
// spellings of one directory would otherwise be treated as two roots and
// watched twice. A path that cannot be resolved keeps its cleaned spelling and
// is rejected loudly by Build's os.Stat instead of being dropped here.
func (r Roots) dirs() []string {
	var out []string
	seen := make(map[string]struct{}, 2)
	for _, raw := range []string{r.GitDir, r.CommonDir} {
		p := canonicalRoot(raw)
		if p == "" {
			continue
		}
		if _, dup := seen[p]; dup {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// canonicalRoot resolves one root spelling to the canonical path every derived
// literal is built from. It never fails: a path that cannot be made absolute or
// resolved keeps its cleaned spelling, so the caller's os.Stat produces the
// loud error naming it rather than a silently dropped root.
func canonicalRoot(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = p
	}
	p = filepath.Clean(abs)
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		p = resolved
	}
	return p
}

// Set is the bounded watch set: exactly the git-internal directories that git
// actually mutates for ref/HEAD changes, and nothing else.
//
// Every entry exists because an event was observed on it for at least one of
// commit / branch / checkout / tag. Directory watches are not an optimisation:
// on checkout the old HEAD vnode fires a delete and fsnotify drops a file watch
// for good, and a file watch on HEAD never fires on a plain commit at all
// because HEAD's content does not change when committing (Anti-Pattern 1).
type Set struct {
	// Roots are the canonical directories every entry is derived from. They are
	// the only path components taken from outside this file, and they come from
	// `git rev-parse` — never from ref-name data, so a crafted branch name
	// cannot become a path-traversal vector (T-02-01). CommonDir is empty when
	// the two roots fold onto one directory.
	Roots Roots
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

// Build constructs the watch set for a repository's roots.
//
// Every path is a root plus a fixed literal. The justification for each entry,
// written down because an unjustified watch is a leaked descriptor:
//
//   - `<root>` — for the SHARED root this fires a Write on every commit (ref
//     churn, packed-refs.lock) and on every `git gc`; for the per-worktree root
//     it fires on index churn, COMMIT_EDITMSG, HEAD.lock and logs/HEAD.
//   - `<shared>/refs` — catches the creation and removal of whole ref
//     namespaces; required and cheap.
//   - `<shared>/refs/heads` — fires on every commit and on branch creation.
//     This is the entry that makes a worktree branch observable at all: the
//     worktree's own git dir has no refs/heads, so the shared root is the only
//     place the ref appears.
//   - `<root>/refs/tags` — required for `git tag`, which produced literally
//     zero events without it (D-03's `--all` scope depends on this).
//   - `<root>/refs/remotes` — same argument for remote-tracking refs, which
//     `--all` also covers. The directory itself only reveals the creation of a
//     remote namespace; the namespace directory itself is covered by the
//     discovered Namespaces list, because kqueue never enumerates a directory
//     it discovers inside another watch.
//   - `<root>/logs` — reflog writes; redundant with refs/heads, cheap.
//
// The two roots are NOT symmetric, and the asymmetry is the whole point. The
// shared root holds the refs, so its ref trees are asserted exactly as they
// always were. A distinct per-worktree root holds no refs by construction: git
// writes the worktree's refs into the common dir, so `<wt>/refs/heads` never
// exists, and its absence is a normal layout rather than an exotic ref backend.
// Its ref trees are therefore Optional and skipped silently — announcing them
// would print a diagnostic on every worktree run for a condition the product
// cannot fix (T-05-04).
func Build(roots Roots) (*Set, error) {
	if strings.TrimSpace(roots.GitDir) == "" {
		return nil, &Error{Op: "build", Path: roots.GitDir, Err: fmt.Errorf("empty git directory")}
	}
	gitDir := canonicalRoot(roots.GitDir)
	commonDir := canonicalRoot(roots.CommonDir)
	if commonDir == "" {
		// An empty CommonDir is the documented single-root spelling: the git dir
		// is its own common dir, which is the ordinary-checkout layout.
		commonDir = gitDir
	}
	dirs := roots.dirs()

	// Validate EVERY root, before anything is derived from it. A root that is
	// absent or is not a directory is a loud typed error naming it — never a
	// silent fall back to the root that happens to work, because a permanently
	// narrower watch set is precisely the stale-silently failure mode D-12
	// forbids (T-05-03).
	for _, r := range dirs {
		info, err := os.Stat(r)
		if err != nil {
			return nil, &Error{Op: "build", Path: r, Err: err}
		}
		if !info.IsDir() {
			return nil, &Error{Op: "build", Path: r, Err: fmt.Errorf("not a directory")}
		}
	}

	set := &Set{Roots: Roots{GitDir: gitDir}}
	if commonDir != gitDir {
		set.Roots.CommonDir = commonDir
	}

	// The union is deduped as it is built: a root that passed validation twice
	// (one directory reached by two spellings the caller failed to canonicalise
	// identically) must still cost exactly one registration, or kqueue takes two
	// descriptors for it and fires every event twice.
	requiredSeen := make(map[string]struct{}, len(dirs)+2)
	optionalSeen := make(map[string]struct{}, 3*len(dirs))
	addRequired := func(p string) {
		if _, dup := requiredSeen[p]; dup {
			return
		}
		requiredSeen[p] = struct{}{}
		set.Required = append(set.Required, p)
	}
	addOptional := func(p string) {
		if _, dup := optionalSeen[p]; dup {
			return
		}
		optionalSeen[p] = struct{}{}
		set.Optional = append(set.Optional, p)
	}

	for _, root := range dirs {
		addRequired(root)
		if root == commonDir {
			// The required ref directories are asserted, not assumed. A missing
			// one is reported and dropped from Required rather than failing
			// startup: a crash on an exotic ref backend would be a worse failure
			// mode than a diagnostic, and a directory that does not exist cannot
			// be registered anyway.
			for _, p := range []string{
				filepath.Join(root, "refs"),
				filepath.Join(root, "refs", "heads"),
			} {
				if !isDir(p) {
					set.Diagnostics = append(set.Diagnostics,
						fmt.Sprintf("required watch directory %s is absent; its parent is watched instead (exotic ref backend?)", p))
					continue
				}
				addRequired(p)
			}
		} else {
			// A distinct per-worktree root: present -> added, absent -> skipped
			// with no diagnostic.
			addOptional(filepath.Join(root, "refs"))
			addOptional(filepath.Join(root, "refs", "heads"))
		}
		addOptional(filepath.Join(root, "refs", "tags"))
		addOptional(filepath.Join(root, "refs", "remotes"))
		addOptional(filepath.Join(root, "logs"))
	}
	set.ProjectedDescriptors = projectDescriptors(set.Optional)

	// Namespace coverage: every directory beneath the ref trees. The fixed
	// entries above are the entry points into those trees, not the leaves — a
	// ref named feature/one lives one directory deeper, and kqueue will not
	// report a write there unless the directory itself was added.
	namespaces, nsDiagnostics := discoverNamespaces(set.Roots)
	set.Namespaces = namespaces
	set.Diagnostics = append(set.Diagnostics, nsDiagnostics...)

	// Assertion of the security invariant (T-02-01): every path must live
	// inside the git directory and outside the unbounded directories. The fixed
	// literals cannot violate it by construction; the namespace list is
	// repository-derived, so asserting over it is what keeps the invariant
	// meaningful for paths the filesystem proposes.
	for _, p := range setPaths(set) {
		if reason := unsafeWatchPath(set.Roots, p); reason != "" {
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

// rootLiteralSet is rootLiterals for every root, as the lookup a walk uses to
// leave the fixed paths Build registers out of its output while still
// descending through them.
func rootLiteralSet(roots Roots) map[string]struct{} {
	skip := make(map[string]struct{})
	for _, root := range roots.dirs() {
		for _, p := range rootLiterals(root) {
			skip[p] = struct{}{}
		}
	}
	return skip
}

// rootLiterals are the fixed paths derived from one root: the root itself, its
// ref entry points and its reflog tree. discoverNamespaces uses them to leave
// the paths Build registers out of the namespace list while still descending
// through them, because that is exactly where a namespace such as
// refs/heads/feature lives.
func rootLiterals(root string) []string {
	return []string{
		root,
		filepath.Join(root, "refs"),
		filepath.Join(root, "refs", "heads"),
		filepath.Join(root, "refs", "tags"),
		filepath.Join(root, "refs", "remotes"),
		filepath.Join(root, "logs"),
	}
}

// discoverNamespaces walks the namespace roots and returns every directory
// found beneath them, sorted, together with one diagnostic for each directory
// whose descent was truncated by maxNamespaceDepth.
//
// Every distinct root is walked: in a linked worktree the ref namespaces live
// under the common root while the per-worktree root contributes its own logs/
// tree, and both must be covered or a write inside either is invisible.
//
// The root's fixed literals are skipped rather than repeated — refs/heads is an
// entry point, not a namespace — but they are still descended through, because
// that is exactly where a namespace such as refs/heads/feature lives. Symlinks
// are never followed: os.ReadDir reports a symlink as a non-directory, so a
// link out of the git directory cannot drag the watch set with it. Paths
// unsafeWatchPath rejects are skipped without being descended.
func discoverNamespaces(roots Roots) (dirs []string, diagnostics []string) {
	rootsList := roots.dirs()
	skip := rootLiteralSet(roots)
	seen := make(map[string]struct{})
	for _, root := range rootsList {
		for _, ns := range namespaceRoots {
			base := filepath.Join(root, ns)
			if !isDir(base) {
				continue
			}
			for _, dir := range walkNamespaces(roots, base, 0, skip, &diagnostics) {
				if _, dup := seen[dir]; dup {
					continue
				}
				seen[dir] = struct{}{}
				dirs = append(dirs, dir)
			}
		}
	}
	sort.Strings(dirs)
	return dirs, diagnostics
}

// walkNamespaces recurses through one namespace root. depth counts the path
// components below the root, so refs/heads/feature is depth 2 under refs.
func walkNamespaces(roots Roots, dir string, depth int, skip map[string]struct{}, diagnostics *[]string) []string {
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
		if unsafeWatchPath(roots, child) != "" {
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
		out = append(out, walkNamespaces(roots, child, depth+1, skip, diagnostics)...)
	}
	return out
}

// NamespaceDir reports whether p may be added to the watch set at runtime: an
// absolute path that is a real directory (never a symlink) beneath one of the
// namespace roots of a watched root, with no `..` component anywhere in its
// spelling. The predicate is evaluated against every root, because one spelling
// can be outside one root's namespace trees and inside another's.
//
// It is the single structural guard on repository-derived watch paths, which is
// what the runtime path introduces: the path arrives from an fsnotify Create
// event — from the filesystem, not from this file's fixed literals — so it must
// be validated before it can reach watcher.Add (T-04-01, extending T-02-01).
//
// It deliberately does not consult s.Namespaces: its whole purpose is to admit
// a directory that did not exist when Build ran.
func (s *Set) NamespaceDir(p string) bool {
	if s == nil || s.Roots.GitDir == "" || !filepath.IsAbs(p) {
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
	for _, root := range s.Roots.dirs() {
		rel, err := filepath.Rel(root, p)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		first, _, _ := strings.Cut(rel, string(filepath.Separator))
		for _, ns := range namespaceRoots {
			if first == ns {
				return unsafeWatchPath(s.Roots, p) == ""
			}
		}
	}
	return false
}

// NamespaceDescendants returns every directory beneath p that may enter the
// watch set, sorted: the runtime counterpart of discoverNamespaces.
//
// It exists because a namespace directory can be created together with its own
// descendants in a single git command (`git branch hot/sub/one` creates
// refs/heads/hot, refs/heads/hot/sub and the ref at once). The Create event
// names only the outer directory, and kqueue registers it — and any child it
// discovers — with NOTE_DELETE|NOTE_RENAME only, so a descendant stays
// write-invisible until it is Added explicitly (CR-02).
//
// The walk applies the same guards as the build-time walk: the same
// unsafeWatchPath filter, symlinks never followed, and the maxNamespaceDepth
// bound, so the runtime path cannot become the fd bomb T-04-02 forbids.
// Truncation at that bound is deliberately silent here: Build emits the
// diagnostic before the stream opens, and a runtime Create event has no
// diagnostic channel left.
func (s *Set) NamespaceDescendants(p string) []string {
	if s == nil || !s.NamespaceDir(p) {
		return nil
	}
	depth, ok := namespaceRootDepth(s.Roots, p)
	if !ok {
		return nil
	}
	var ignored []string
	dirs := walkNamespaces(s.Roots, p, depth, rootLiteralSet(s.Roots), &ignored)
	sort.Strings(dirs)
	return dirs
}

// namespaceRootDepth returns p's depth below its namespace root — refs/heads is
// depth 1, refs/heads/feature depth 2 — and false when no watched root holds p
// beneath the refs or logs trees. Starting the runtime descent at this depth is
// what makes it and discoverNamespaces count maxNamespaceDepth identically.
func namespaceRootDepth(roots Roots, p string) (int, bool) {
	for _, root := range roots.dirs() {
		rel, err := filepath.Rel(root, p)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		first, _, _ := strings.Cut(rel, string(filepath.Separator))
		for _, ns := range namespaceRoots {
			if first == ns {
				return strings.Count(rel, string(filepath.Separator)), true
			}
		}
	}
	return 0, false
}

// unsafeWatchPath reports why p may not enter the watch set, or "" when it is
// acceptable. A path is acceptable when some root contains it and the
// root-relative path is not one of the forbidden directories (T-02-01). The
// roots themselves are authoritative and are accepted outright: they come from
// `git rev-parse`, never from an event name, which is the only reason a
// per-worktree root nested inside `<common>/worktrees/` may be watched while
// `worktrees/` stays forbidden for every repository-derived path.
func unsafeWatchPath(roots Roots, p string) string {
	dirs := roots.dirs()
	firstBad := ""
	for _, root := range dirs {
		rel, err := filepath.Rel(root, p)
		if err != nil {
			continue
		}
		if rel == "." {
			return "" // the root itself
		}
		if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue // this root does not contain p
		}
		bad := ""
		for _, forbidden := range forbiddenWatchDirs {
			if rel == forbidden || strings.HasPrefix(rel, forbidden+string(filepath.Separator)) {
				bad = "under " + forbidden + "/"
				break
			}
		}
		if bad == "" {
			return "" // some root contains it and no forbidden component
		}
		if firstBad == "" {
			firstBad = bad
		}
	}
	if firstBad != "" {
		return firstBad
	}
	return "outside the git directory"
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
