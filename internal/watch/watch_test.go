package watch

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// initRepo creates a throwaway repository and returns its absolute git dir.
// A real git is used on purpose: the watch set is derived from what git
// actually creates, so mocking git would only test the mock.
func initRepo(t *testing.T) string {
	t.Helper()
	dir := canonicalPath(t, t.TempDir())
	if out, err := exec.Command("git", "init", "-q", "-b", "main", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	return filepath.Join(dir, ".git")
}

// canonicalPath resolves the symlinks in a temporary path: t.TempDir() spells
// /var/... on darwin while git answers with the realpath /private/var/..., and
// Build canonicalises every root to the realpath.
func canonicalPath(t *testing.T, p string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatalf("EvalSymlinks(%s): %v", p, err)
	}
	return resolved
}

// gitCmd runs one git command in dir and fails the test on a non-zero exit.
func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v in %s: %v: %s", args, dir, err, out)
	}
}

// gitOutput runs one git command in dir and returns its trimmed stdout.
func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v: %s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

// initWorktreeRepo creates a repository with one commit plus two linked
// worktrees on their own branches, and returns the canonical common git dir and
// the first worktree's own git dir: the two roots a follower started in that
// worktree resolves. The second worktree exists to pin that a SIBLING worktree,
// which sits under the common root's forbidden worktrees/ directory, is never
// covered.
func initWorktreeRepo(t *testing.T) (common, wtGitDir string) {
	t.Helper()
	dir := canonicalPath(t, t.TempDir())
	gitCmd(t, dir, "init", "-q", "-b", "main")
	gitCmd(t, dir, "config", "user.email", "watch@example.com")
	gitCmd(t, dir, "config", "user.name", "Watcher")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("fixture\n"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	gitCmd(t, dir, "add", "README.md")
	gitCmd(t, dir, "commit", "-q", "-m", "initial")

	wt := filepath.Join(canonicalPath(t, t.TempDir()), "wt")
	gitCmd(t, dir, "worktree", "add", "-q", "-b", "wtbranch", wt)
	sibling := filepath.Join(canonicalPath(t, t.TempDir()), "sibling")
	gitCmd(t, dir, "worktree", "add", "-q", "-b", "siblingbranch", sibling)

	wtGitDir = canonicalPath(t, gitOutput(t, wt, "rev-parse", "--absolute-git-dir"))
	common = canonicalPath(t, gitOutput(t, wt, "rev-parse", "--git-common-dir"))
	return common, wtGitDir
}

// fakeGitDir returns a .git-shaped directory containing only the named
// subdirectories, so exotic layouts can be exercised without git.
func fakeGitDir(t *testing.T, dirs ...string) string {
	t.Helper()
	gitDir := filepath.Join(canonicalPath(t, t.TempDir()), ".git")
	mkdirAll(t, gitDir)
	for _, d := range dirs {
		mkdirAll(t, filepath.Join(gitDir, d))
	}
	return gitDir
}

func mkdirAll(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
}

func writeFiles(t *testing.T, dir string, names ...string) {
	t.Helper()
	mkdirAll(t, dir)
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644); err != nil {
			t.Fatalf("write %s: %v", n, err)
		}
	}
}

func hasPath(paths []string, want string) bool {
	for _, p := range paths {
		if p == want {
			return true
		}
	}
	return false
}

// allPaths flattens the set's halves for property assertions, including the
// repository-derived namespace list: the T-02-01 containment invariant must be
// asserted over the paths the filesystem proposes, not only the fixed literals.
func allPaths(set *Set) []string {
	out := append(append([]string{}, set.Required...), set.Optional...)
	return append(out, set.Namespaces...)
}

// waitEventFor drains the watcher's event channel until an event naming path
// arrives or the deadline passes. It asserts on the observable event, never on
// the registration list.
func waitEventFor(t *testing.T, w *Watcher, path string, timeout time.Duration) bool {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case ev, ok := <-w.Events():
			if !ok {
				t.Fatal("the watcher's event channel closed")
			}
			if ev.Name == path {
				return true
			}
		case <-deadline:
			return false
		}
	}
}

// drainEvents empties whatever is already queued, so an assertion about a later
// write cannot be satisfied by an earlier event.
func drainEvents(w *Watcher) {
	for {
		select {
		case <-w.Events():
		default:
			return
		}
	}
}

// TestNamespaceCoverageAtRegistration is the regression proof for the LOG-02
// gap: a ref written inside a namespace directory that already existed when the
// watcher registered must be observable. fsnotify's kqueue backend registers a
// directory it discovers inside another watch with NOTE_DELETE|NOTE_RENAME
// only and never enumerates its contents, so registration must descend into the
// namespace directory itself.
func TestNamespaceCoverageAtRegistration(t *testing.T) {
	gitDir := initRepo(t)
	covered := filepath.Join(gitDir, relRefsHeads, "feature")
	writeFiles(t, covered, "one")

	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()
	if err := w.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}
	drainEvents(w)

	// Positive: a write inside the pre-existing namespace is observable.
	writeFiles(t, covered, "two")
	if !waitEventFor(t, w, filepath.Join(covered, "two"), time.Second) {
		t.Errorf("no event for a ref written inside the pre-existing namespace %s: "+
			"the directory was covered but its contents were never enumerated", covered)
	}

	// Negative control: a namespace that did not exist when Build ran is not in
	// the declared set, so the identical write inside it is invisible — the
	// positive above cannot be an artefact of watching refs/heads generally.
	late := filepath.Join(gitDir, relRefsHeads, "late")
	mkdirAll(t, late)
	drainEvents(w)
	writeFiles(t, late, "one")
	if waitEventFor(t, w, filepath.Join(late, "one"), 300*time.Millisecond) {
		t.Errorf("an event arrived for a namespace directory that was not part of the declared watch set: %s", late)
	}
}

const (
	relRefs      = "refs"
	relRefsHeads = "refs/heads"
	relRefsTags  = "refs/tags"
	relRefsRem   = "refs/remotes"
)

func TestBuildFreshRepository(t *testing.T) {
	gitDir := initRepo(t)
	set, err := Build(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if set.Roots.GitDir != gitDir {
		t.Errorf("Roots.GitDir = %q, want %q", set.Roots.GitDir, gitDir)
	}
	for _, want := range []string{gitDir, filepath.Join(gitDir, relRefs), filepath.Join(gitDir, relRefsHeads)} {
		if !hasPath(set.Required, want) {
			t.Errorf("required watch set is missing %s: required=%v", want, set.Required)
		}
	}
	if len(set.Diagnostics) != 0 {
		t.Errorf("a fresh repository produced diagnostics: %v", set.Diagnostics)
	}
}

// TestBuildRootsFoldWhenCommonDirMatchesGitDir pins ordinary-checkout
// equivalence: spelling the common dir out when it names the same directory as
// the git dir must produce the identical watch set, with no path duplicated —
// the shape every non-worktree repository had before the two-root change.
func TestBuildRootsFoldWhenCommonDirMatchesGitDir(t *testing.T) {
	gitDir := initRepo(t)
	one, err := Build(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("Build(single-root spelling): %v", err)
	}
	two, err := Build(Roots{GitDir: gitDir, CommonDir: gitDir})
	if err != nil {
		t.Fatalf("Build(folded two-root spelling): %v", err)
	}

	for _, list := range []struct {
		name     string
		one, two []string
	}{
		{name: "Required", one: one.Required, two: two.Required},
		{name: "Optional", one: one.Optional, two: two.Optional},
		{name: "Namespaces", one: one.Namespaces, two: two.Namespaces},
	} {
		if !reflect.DeepEqual(list.one, list.two) {
			t.Errorf("%s differs between the one- and two-spelling forms:\n one: %v\n two: %v",
				list.name, list.one, list.two)
		}
		counts := make(map[string]int, len(list.one))
		for _, p := range list.one {
			counts[p]++
		}
		for p, n := range counts {
			if n != 1 {
				t.Errorf("%s contains %s %d times: a folded root must not watch one directory twice", list.name, p, n)
			}
		}
	}
	if one.ProjectedDescriptors != two.ProjectedDescriptors {
		t.Errorf("ProjectedDescriptors differ: %d (one root) vs %d (folded roots)",
			one.ProjectedDescriptors, two.ProjectedDescriptors)
	}
}

// TestBuildRecordsBothRoots pins the linked-worktree derivation: the shared ref
// trees are reached through the COMMON root (the worktree's own refs/ is
// empty), so both roots must be declared — and the forbidden worktrees/
// directory must still not leak into the set.
func TestBuildRecordsBothRoots(t *testing.T) {
	common, wtGitDir := initWorktreeRepo(t)
	set, err := Build(Roots{GitDir: wtGitDir, CommonDir: common})
	if err != nil {
		t.Fatalf("Build over a linked worktree: %v", err)
	}
	for _, want := range []string{wtGitDir, common, filepath.Join(common, relRefsHeads)} {
		if !hasPath(set.Required, want) {
			t.Errorf("Required is missing %s: %v", want, set.Required)
		}
	}
	// The per-worktree root itself sits inside <common>/worktrees/, so paths at
	// or under it are expected — they are admitted through the declared root,
	// never discovered — while any OTHER path under worktrees/ (a sibling
	// worktree, say) must stay out of the set (T-05-01).
	worktrees := filepath.Join(common, "worktrees")
	sibling := filepath.Join(worktrees, "sibling")
	for _, p := range allPaths(set) {
		if p == wtGitDir || strings.HasPrefix(p, wtGitDir+string(os.PathSeparator)) {
			continue
		}
		if p == worktrees || strings.HasPrefix(p, worktrees+string(os.PathSeparator)) {
			t.Errorf("watch path %s is under the forbidden worktrees/ tree and outside this worktree's root", p)
		}
		if p == sibling || strings.HasPrefix(p, sibling+string(os.PathSeparator)) {
			t.Errorf("watch path %s belongs to a sibling worktree", p)
		}
	}
}

// TestBuildRefusesNonDirectoryCommonDir is the falsifiability proof for the
// no-degraded-mode rule (D-12, T-05-03): a second root that is a regular file or
// does not exist must produce a typed *Error naming that exact root, never a nil
// error with a shrunken set. A silent fall back to the git dir would restore
// precisely the permanent staleness the two-root change exists to remove, and
// nothing else in the suite would notice.
func TestBuildRefusesNonDirectoryCommonDir(t *testing.T) {
	gitDir := initRepo(t)
	base := canonicalPath(t, t.TempDir())

	// A regular file, and a path that does not exist: os.Stat succeeds for one
	// and fails for the other, so both branches of the validation are covered.
	regular := filepath.Join(base, "not-a-directory")
	if err := os.WriteFile(regular, []byte("x"), 0o644); err != nil {
		t.Fatalf("write %s: %v", regular, err)
	}
	absent := filepath.Join(base, "absent")

	for _, bad := range []string{regular, absent} {
		set, err := Build(Roots{GitDir: gitDir, CommonDir: bad})
		if err == nil {
			t.Fatalf("Build(CommonDir=%s) returned a set with Required=%v, want a typed error: an unusable root must never be skipped",
				bad, set.Required)
		}
		var werr *Error
		if !errors.As(err, &werr) {
			t.Fatalf("Build(CommonDir=%s) error is %T (%v), want *watch.Error", bad, err, err)
		}
		if werr.Path != bad {
			t.Errorf("Build(CommonDir=%s) error names %q, want the offending root %q", bad, werr.Path, bad)
		}
		if werr.Op != "build" {
			t.Errorf("Build(CommonDir=%s) error Op = %q, want %q", bad, werr.Op, "build")
		}
	}
}

// TestBuildRootsDedupeAfterSymlinkResolution pins the merge half of the
// two-root contract (ROBUST-04 adjacency): a root reached by a symlinked
// spelling and by its realpath is ONE directory, so it must cost exactly one
// registration and leave no second spelling anywhere in the set. Without the
// canonicalisation step kqueue would take two descriptors for one directory and
// every event would fire twice.
func TestBuildRootsDedupeAfterSymlinkResolution(t *testing.T) {
	real := initRepo(t) // already the realpath: helpers canonicalise t.TempDir()
	link := filepath.Join(canonicalPath(t, t.TempDir()), "linked")
	if err := os.Symlink(filepath.Dir(real), link); err != nil {
		t.Skipf("os.Symlink is unavailable on this platform: %v", err)
	}
	linkedGitDir := filepath.Join(link, ".git")

	set, err := Build(Roots{GitDir: linkedGitDir, CommonDir: real})
	if err != nil {
		t.Fatalf("Build over one directory reached by two spellings: %v", err)
	}
	if set.Roots.GitDir != real {
		t.Errorf("Roots.GitDir = %q, want the canonical %q: the symlinked spelling must not survive", set.Roots.GitDir, real)
	}
	if set.Roots.CommonDir != "" {
		t.Errorf("Roots.CommonDir = %q, want empty: the two spellings name one directory and must fold",
			set.Roots.CommonDir)
	}

	for _, list := range []struct {
		name  string
		paths []string
	}{
		{name: "Required", paths: set.Required},
		{name: "Optional", paths: set.Optional},
		{name: "Namespaces", paths: set.Namespaces},
	} {
		counts := make(map[string]int, len(list.paths))
		for _, p := range list.paths {
			counts[p]++
			if strings.HasPrefix(p, link+string(os.PathSeparator)) {
				t.Errorf("%s contains %s: a pre-canonicalisation spelling survived", list.name, p)
			}
		}
		for p, n := range counts {
			if n != 1 {
				t.Errorf("%s contains %s %d times: one directory must be watched once", list.name, p, n)
			}
		}
	}
	if n := requiredCount(set.Required, real); n != 1 {
		t.Errorf("Required contains the canonical root %s %d times, want exactly 1: %v", real, n, set.Required)
	}
}

// requiredCount counts one exact path in a list, so the folded root is asserted
// to be registered once rather than merely at most once.
func requiredCount(paths []string, want string) int {
	n := 0
	for _, p := range paths {
		if p == want {
			n++
		}
	}
	return n
}

func TestBuildNeverReturnsForbiddenOrOutsidePaths(t *testing.T) {
	gitDir := initRepo(t)
	// Populate the directories that must never enter the set, plus the
	// optional ones that legitimately may.
	writeFiles(t, filepath.Join(gitDir, "objects", "ab"), "cdef")
	writeFiles(t, filepath.Join(gitDir, relRefsTags), "v1")
	writeFiles(t, filepath.Join(gitDir, relRefsRem, "origin"), "main")

	set, err := Build(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	forbidden := []string{"objects", "hooks", "info", "worktrees"}
	for _, p := range allPaths(set) {
		if !filepath.IsAbs(p) {
			t.Errorf("watch path %q is not absolute", p)
		}
		if p != gitDir && !strings.HasPrefix(p, gitDir+string(os.PathSeparator)) {
			t.Errorf("watch path %q is outside the git dir %q", p, gitDir)
		}
		for _, bad := range forbidden {
			under := filepath.Join(gitDir, bad)
			if p == under || strings.HasPrefix(p, under+string(os.PathSeparator)) {
				t.Errorf("watch path %q is under the forbidden %s/", p, bad)
			}
		}
	}
	if !hasPath(set.Optional, filepath.Join(gitDir, relRefsRem)) {
		t.Errorf("refs/remotes is not recorded as optional: %v", set.Optional)
	}
}

func TestBuildDiagnosticWhenRequiredRefDirectoryIsAbsent(t *testing.T) {
	// A bare .git directory with neither refs/ nor refs/heads/ stands in for an
	// exotic ref backend: Build must report, not crash.
	gitDir := fakeGitDir(t)
	set, err := Build(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("Build must not fail when a required ref directory is absent: %v", err)
	}
	if len(set.Diagnostics) == 0 {
		t.Error("absent required ref directories produced no diagnostic")
	}
	if !hasPath(set.Required, gitDir) {
		t.Errorf("the git dir itself must stay required: %v", set.Required)
	}
	for _, p := range set.Required {
		if p != gitDir {
			t.Errorf("absent required directory %s stayed in Required: %v", p, set.Required)
		}
	}
}

func TestBuildRecordsProjectedDescriptorCount(t *testing.T) {
	gitDir := fakeGitDir(t, relRefs, relRefsHeads, relRefsTags, relRefsRem)
	writeFiles(t, filepath.Join(gitDir, relRefsTags), "v1", "v2", "v3")
	writeFiles(t, filepath.Join(gitDir, relRefsRem), "origin", "upstream")

	set, err := Build(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if set.ProjectedDescriptors != 5 {
		t.Errorf("ProjectedDescriptors = %d, want 5 (3 tag entries + 2 remote entries)", set.ProjectedDescriptors)
	}
}

func TestBuildRecordsNamespaceDirectories(t *testing.T) {
	gitDir := initRepo(t)
	namespace := filepath.Join(gitDir, relRefsHeads, "feature")
	writeFiles(t, namespace, "one")

	set, err := Build(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !hasPath(set.Namespaces, namespace) {
		t.Errorf("Namespaces does not record the nested ref directory %s: %v", namespace, set.Namespaces)
	}
	if hasPath(set.Namespaces, filepath.Join(gitDir, relRefsHeads)) {
		t.Errorf("refs/heads is registered separately and must not be duplicated into Namespaces: %v", set.Namespaces)
	}
	if !sort.StringsAreSorted(set.Namespaces) {
		t.Errorf("Namespaces is not sorted: %v", set.Namespaces)
	}

	// Discovery adds to the set; it does not repartition the static lists.
	for _, want := range []string{gitDir, filepath.Join(gitDir, relRefs), filepath.Join(gitDir, relRefsHeads)} {
		if !hasPath(set.Required, want) {
			t.Errorf("Required lost %s: %v", want, set.Required)
		}
	}
	if len(set.Required) != 3 {
		t.Errorf("Required has %d entries, want exactly the three fixed paths: %v", len(set.Required), set.Required)
	}
	for _, want := range []string{filepath.Join(gitDir, relRefsTags), filepath.Join(gitDir, relRefsRem), filepath.Join(gitDir, "logs")} {
		if !hasPath(set.Optional, want) {
			t.Errorf("Optional lost %s: %v", want, set.Optional)
		}
	}
	if len(set.Optional) != 3 {
		t.Errorf("Optional has %d entries, want exactly the three fixed paths: %v", len(set.Optional), set.Optional)
	}
}

func TestNamespaceDepthBound(t *testing.T) {
	gitDir := fakeGitDir(t, relRefs, relRefsHeads)
	// refs/heads/a/b/c/d/e/f/g is exactly maxNamespaceDepth levels below refs;
	// the next level down must be truncated with a diagnostic, not watched and
	// not fatal.
	deep := filepath.Join(gitDir, relRefsHeads, "a", "b", "c", "d", "e", "f", "g")
	truncated := filepath.Join(deep, "h")
	mkdirAll(t, truncated)

	set, err := Build(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("Build must truncate a deep namespace, not fail: %v", err)
	}
	if !hasPath(set.Namespaces, deep) {
		t.Errorf("Namespaces does not record the depth-%d directory %s: %v", maxNamespaceDepth, deep, set.Namespaces)
	}
	if hasPath(set.Namespaces, truncated) {
		t.Errorf("the descent did not stop at maxNamespaceDepth=%d: %v", maxNamespaceDepth, set.Namespaces)
	}
	found := false
	for _, d := range set.Diagnostics {
		if strings.Contains(d, truncated) {
			found = true
		}
	}
	if !found {
		t.Errorf("truncation produced no diagnostic naming %s: %v", truncated, set.Diagnostics)
	}
}

func TestRegisterSkipsAbsentOptionalPaths(t *testing.T) {
	gitDir := initRepo(t)
	if _, err := os.Stat(filepath.Join(gitDir, relRefsRem)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("fixture assumption broken: %s exists after git init", relRefsRem)
	}
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()

	if err := w.Register(); err != nil {
		t.Fatalf("Register on a fresh repository must skip absent optional paths, got: %v", err)
	}
	list := w.WatchList()
	for _, want := range []string{gitDir, filepath.Join(gitDir, relRefs), filepath.Join(gitDir, relRefsHeads)} {
		if !hasPath(list, want) {
			t.Errorf("WatchList is missing %s: %v", want, list)
		}
	}
	objects := filepath.Join(gitDir, "objects")
	for _, p := range list {
		if p == objects || strings.HasPrefix(p, objects+string(os.PathSeparator)) {
			t.Errorf("WatchList contains an objects path: %s", p)
		}
	}
}

func TestWatchListContainsOnlyDirectories(t *testing.T) {
	gitDir := initRepo(t)
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()
	if err := w.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}
	list := w.WatchList()
	if len(list) == 0 {
		t.Fatal("WatchList is empty after Register")
	}
	for _, p := range list {
		fi, err := os.Stat(p)
		if err != nil {
			t.Errorf("registered path %s does not exist: %v", p, err)
			continue
		}
		if !fi.IsDir() {
			t.Errorf("registered path %s is not a directory (%s)", p, fi.Mode().Type())
		}
	}
}

// TestRegisterSkipsNamespacePathsThatAreNoLongerDirectories is the WR-02
// regression proof. The namespace list is derived by Build's ReadDir walk and
// consumed by Register later in New; a path swapped for a regular file or a
// symlink inside that window must be skipped rather than Add-ed. fsnotify's
// kqueue backend follows a symlink on a user Add, so registering one would
// extend the watch set to a target outside the git directory, and a file watch
// is a registration the directory-only invariant never sanctioned.
func TestRegisterSkipsNamespacePathsThatAreNoLongerDirectories(t *testing.T) {
	gitDir := initRepo(t)
	heads := filepath.Join(gitDir, relRefsHeads)

	link := filepath.Join(heads, "linked")
	if err := os.Symlink(filepath.Join(gitDir, relRefsTags), link); err != nil {
		t.Skipf("os.Symlink is unavailable on this platform: %v", err)
	}
	writeFiles(t, heads, "file")

	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()
	// The swap happens between the ReadDir walk (inside New) and Register:
	// forge the declared list the walk would have produced.
	w.set.Namespaces = append(w.set.Namespaces, link, filepath.Join(heads, "file"))
	if err := w.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}

	list := w.WatchList()
	if len(list) == 0 {
		t.Fatal("WatchList is empty after Register")
	}
	for _, p := range list {
		fi, err := os.Lstat(p)
		if err != nil {
			t.Errorf("registered path %s does not exist: %v", p, err)
			continue
		}
		if !fi.IsDir() {
			t.Errorf("registered path %s is not a real directory (%s): "+
				"a file or symlink must never enter the watch set", p, fi.Mode().Type())
		}
	}
}

func TestRegisterTypedErrorNamesThePath(t *testing.T) {
	gitDir := initRepo(t)
	heads := filepath.Join(gitDir, relRefsHeads)
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()
	if err := os.RemoveAll(heads); err != nil {
		t.Fatalf("remove %s: %v", heads, err)
	}

	err = w.Register()
	if err == nil {
		t.Fatal("Register must fail when a required directory cannot be added")
	}
	var we *Error
	if !errors.As(err, &we) {
		t.Fatalf("Register error is not the typed watch error: %T %v", err, err)
	}
	if we.Path != heads {
		t.Errorf("typed error names %q, want %q", we.Path, heads)
	}
}

func TestHealthDetectsLostWatchAndReAddRestoresIt(t *testing.T) {
	gitDir := initRepo(t)
	heads := filepath.Join(gitDir, relRefsHeads)
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()
	if err := w.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := w.Health(); err != nil {
		t.Fatalf("Health before any loss: %v", err)
	}

	if err := w.Remove(heads); err != nil {
		t.Fatalf("Remove(%s): %v", heads, err)
	}
	err = w.Health()
	if err == nil {
		t.Fatal("Health must report a registered path that went missing")
	}
	var we *Error
	if !errors.As(err, &we) {
		t.Fatalf("Health error is not the typed watch error: %T %v", err, err)
	}
	if we.Path != heads {
		t.Errorf("Health error names %q, want %q", we.Path, heads)
	}
	if !errors.Is(err, ErrWatchLost) {
		t.Errorf("Health error does not carry ErrWatchLost: %v", err)
	}

	if err := w.ReAdd(heads); err != nil {
		t.Fatalf("ReAdd(%s): %v", heads, err)
	}
	if err := w.Health(); err != nil {
		t.Errorf("Health after ReAdd: %v", err)
	}
}

func TestReAddNonexistentPathReturnsTypedError(t *testing.T) {
	gitDir := initRepo(t)
	missing := filepath.Join(gitDir, relRefsRem) // absent after git init
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()

	err = w.ReAdd(missing)
	if err == nil {
		t.Fatalf("ReAdd(%s) returned nil for a path that does not exist", missing)
	}
	var we *Error
	if !errors.As(err, &we) {
		t.Fatalf("ReAdd error is not the typed watch error: %T %v", err, err)
	}
}

// The containment guard introduced with the implementation: it is what turns
// "watch paths derive only from the git dir plus fixed literals" (T-02-01) into
// something an edit to that literal list cannot quietly break.
func TestUnsafeWatchPathRejectsForbiddenAndOutsidePaths(t *testing.T) {
	gitDir := "/repo/.git"
	for _, tc := range []struct {
		path string
		want string
	}{
		{gitDir, ""},
		{filepath.Join(gitDir, relRefs, "heads"), ""},
		{filepath.Join(gitDir, relRefs, "tags"), ""},
		{"/repo/.git/objects", "under objects/"},
		{"/repo/.git/objects/ab", "under objects/"},
		{"/repo/.git/hooks", "under hooks/"},
		{"/repo/.git/info", "under info/"},
		{"/repo/.git/worktrees", "under worktrees/"},
		{"/repo/.gitignore", "outside the git directory"},
		{"/etc", "outside the git directory"},
	} {
		if got := unsafeWatchPath(Roots{GitDir: gitDir}, tc.path); got != tc.want {
			t.Errorf("unsafeWatchPath(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

// TestUnsafeWatchPathRejectsForbiddenAndOutsidePathsUnderNestedRoots extends
// the guard's table to the shape the two-root change introduces: the
// per-worktree root is a DESCENDANT of the common root, and it lives inside the
// common root's forbidden worktrees/ directory. Nested roots must be admitted —
// the per-worktree root itself, its own logs/ tree — while the forbidden
// directories stay forbidden relative to EACH root, so a path that escapes one
// root's forbidden tree through the other's is still refused.
//
// Refusal strings are asserted exactly: a guard that refused everything would
// pass a bare "is it non-empty" assertion, and a guard loosened to drop the
// forbidden-directory check must fail here rather than pass silently.
func TestUnsafeWatchPathRejectsForbiddenAndOutsidePathsUnderNestedRoots(t *testing.T) {
	const (
		common = "/repo/.git"
		wt     = "/repo/.git/worktrees/wt"
	)
	roots := Roots{GitDir: common, CommonDir: wt}

	for _, tc := range []struct {
		path string
		want string
	}{
		// The two declared roots are authoritative and are admitted outright.
		{common, ""},
		{wt, ""},
		// The per-worktree root's own trees: not forbidden under their own root,
		// even though every one of them is under <common>/worktrees/.
		{filepath.Join(wt, "logs"), ""},
		// Deep inside the common root's forbidden worktrees/ tree, but admitted
		// through the per-worktree root that contains it.
		{filepath.Join(wt, "refs", "bisect"), ""},
		{filepath.Join(common, "refs", "heads", "feature"), ""},

		{filepath.Join(common, "objects", "ab"), "under objects/"},
		// Both roots refuse this one; the outer root sorts first in dirs(), so
		// its label is the one reported.
		{filepath.Join(wt, "objects", "ab"), "under worktrees/"},
		// An escape spelling is not cleaned by the caller: filepath.Rel cleans
		// both sides, and the result lands outside every root.
		{wt + "/../../../objects/ab", "outside the git directory"},
		{filepath.Join(common, "hooks"), "under hooks/"},
		{filepath.Join(common, "info"), "under info/"},
		// The root's own parent: the root is exempt, the forbidden directory is
		// not (T-05-01).
		{filepath.Join(common, "worktrees"), "under worktrees/"},
		// A SIBLING worktree is neither declared root, so nothing admits it.
		{filepath.Join(common, "worktrees", "other", "refs"), "under worktrees/"},
		{"/repo/.gitignore", "outside the git directory"},
		{"/etc", "outside the git directory"},
	} {
		if got := unsafeWatchPath(roots, tc.path); got != tc.want {
			t.Errorf("unsafeWatchPath(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

// TestNamespaceDirGuard pins the single structural guard on repository-derived
// watch paths (T-04-01): only a real directory beneath refs/ or logs/ inside
// the git directory may be handed to WatchDir. The guard deliberately does not
// consult Set.Namespaces — its whole job is to admit a directory that was
// created after Build ran.
func TestNamespaceDirGuard(t *testing.T) {
	gitDir := initRepo(t)
	writeFiles(t, filepath.Join(gitDir, relRefsHeads, "feature"), "two")
	writeFiles(t, filepath.Join(gitDir, relRefsTags, "rel"), "v1")
	mkdirAll(t, filepath.Join(gitDir, "logs", "refs", "heads", "feature"))
	mkdirAll(t, filepath.Join(gitDir, "objects", "ab"))
	mkdirAll(t, filepath.Join(gitDir, "hooks"))
	mkdirAll(t, filepath.Join(gitDir, "info"))
	mkdirAll(t, filepath.Join(gitDir, "worktrees", "wt"))

	set, err := Build(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for _, tc := range []struct {
		path string
		want bool
	}{
		{filepath.Join(gitDir, relRefsHeads, "feature"), true},
		{filepath.Join(gitDir, relRefsTags, "rel"), true},
		{filepath.Join(gitDir, "logs", "refs", "heads", "feature"), true},
		{filepath.Join(gitDir, relRefsHeads, "feature", "two"), false}, // a ref file
		{filepath.Join(gitDir, "objects", "ab"), false},
		{filepath.Join(gitDir, "hooks"), false},
		{filepath.Join(gitDir, "info"), false},
		{filepath.Join(gitDir, "worktrees", "wt"), false},
		{"/etc", false},
		{filepath.Join(gitDir, "refs", "..", "objects", "ab"), false}, // escape spelling
	} {
		if got := set.NamespaceDir(tc.path); got != tc.want {
			t.Errorf("NamespaceDir(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

// TestNamespaceDirGuardUnderTwoRoots extends the runtime guard to a linked
// worktree's real roots (T-05-01). The per-worktree root sits INSIDE the common
// root's forbidden worktrees/ tree, so a guard that evaluated containment
// against one root only — or that flattened the two roots into one — would
// either refuse a legitimate namespace directory or admit a forbidden one.
// Every refused path is materialised on disk first, so the test cannot pass
// merely because os.Lstat failed on a path that does not exist.
func TestNamespaceDirGuardUnderTwoRoots(t *testing.T) {
	common, wtGitDir := initWorktreeRepo(t)

	accepted := []string{
		filepath.Join(common, relRefsHeads, "feature"),
		filepath.Join(wtGitDir, relRefs, "bisect"),
		filepath.Join(wtGitDir, "logs", relRefs, "heads", "x"),
	}
	writeFiles(t, accepted[0], "one")
	writeFiles(t, accepted[1], "two")
	mkdirAll(t, accepted[2])

	// Every refused path exists on disk, so Lstat is never what refuses them.
	writeFiles(t, wtGitDir, "index")
	mkdirAll(t, filepath.Join(common, "objects", "ab"))
	mkdirAll(t, filepath.Join(wtGitDir, "objects", "ab"))

	set, err := Build(Roots{GitDir: wtGitDir, CommonDir: common})
	if err != nil {
		t.Fatalf("Build over a linked worktree: %v", err)
	}
	for _, p := range accepted {
		if !set.NamespaceDir(p) {
			t.Errorf("NamespaceDir(%q) = false, want true", p)
		}
	}

	// The escape spelling is built by concatenation on purpose: filepath.Join
	// would Clean the `..` away and test the cleaned path instead.
	escape := wtGitDir + "/refs/../objects/ab"
	if _, err := os.Lstat(escape); err != nil {
		t.Fatalf("fixture assumption broken: the escape spelling must reach a real directory: %v", err)
	}

	for _, tc := range []struct {
		path string
		why  string
	}{
		{filepath.Join(common, "worktrees", "wt"), "the per-worktree root itself: admitted as a declared root, never as a namespace directory"},
		{filepath.Join(common, "objects", "ab"), "under objects/"},
		{filepath.Join(wtGitDir, "index"), "a regular file, not a directory"},
		{escape, "a `..` component, refused before any stat"},
		{"", "not an absolute path"},
	} {
		if set.NamespaceDir(tc.path) {
			t.Errorf("NamespaceDir(%q) = true, want false (%s)", tc.path, tc.why)
		}
	}
}

// TestWatchDirExtendsCoverage is the runtime half of the LOG-02 fix: a
// namespace directory created after registration becomes observable only
// because WatchDir adds it explicitly.
func TestWatchDirExtendsCoverage(t *testing.T) {
	gitDir := initRepo(t)
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()
	if err := w.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}

	// The namespace does not exist at registration time — the case a Create
	// event announces — so WatchDir is the only way it can become covered.
	hot := filepath.Join(gitDir, relRefsHeads, "hot")
	mkdirAll(t, hot)
	if err := w.WatchDir(hot); err != nil {
		t.Fatalf("WatchDir(%s): %v", hot, err)
	}
	drainEvents(w)

	writeFiles(t, hot, "again")
	if !waitEventFor(t, w, filepath.Join(hot, "again"), time.Second) {
		t.Errorf("no event within 1s for a ref written inside a namespace covered by WatchDir: %s", hot)
	}
}

func TestWatchDirRefusesNonNamespacePaths(t *testing.T) {
	gitDir := initRepo(t)
	// The refused trees must exist on disk: a path that is already gone is a
	// benign race (TestWatchDirOnVanishedPathIsNotAnError), so existence is
	// what makes this a structural refusal rather than a vanished path.
	writeFiles(t, filepath.Join(gitDir, "objects", "ab"), "cdef")

	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()
	if err := w.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}

	for _, refused := range []string{
		filepath.Join(gitDir, "objects", "ab"),
		filepath.Join(gitDir, "hooks"),
		"/etc",
	} {
		err := w.WatchDir(refused)
		if err == nil {
			t.Errorf("WatchDir(%q) returned nil, want a typed refusal", refused)
			continue
		}
		var we *Error
		if !errors.As(err, &we) {
			t.Errorf("WatchDir(%q) error is not the typed watch error: %T %v", refused, err, err)
			continue
		}
		if we.Path != refused {
			t.Errorf("WatchDir(%q) refusal names %q, want %q", refused, we.Path, refused)
		}
	}

	// Nothing was added: a write inside the refused tree stays invisible.
	drainEvents(w)
	writeFiles(t, filepath.Join(gitDir, "objects", "ab"), "ef01")
	if waitEventFor(t, w, filepath.Join(gitDir, "objects", "ab", "ef01"), 300*time.Millisecond) {
		t.Error("an event arrived for a write inside objects/: the descriptor bomb must never be watched")
	}
}

func TestWatchDirOnVanishedPathIsNotAnError(t *testing.T) {
	gitDir := initRepo(t)
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()
	if err := w.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}

	// A Create event naming a directory can be delivered after that directory
	// has already been removed. There is nothing left to cover, so the race is
	// benign rather than watcher death.
	if err := w.WatchDir(filepath.Join(gitDir, relRefsHeads, "gone")); err != nil {
		t.Errorf("WatchDir on a directory that no longer exists = %v, want nil", err)
	}
}

// TestAddNamespaceDirVanishedPathIsBenignAndOtherErrorsStayLoud is the WR-01
// regression proof. WatchDir's NamespaceDir check Lstats the path, and fsnotify
// Lstats it again inside Add; a directory removed inside that two-syscall
// window comes back as a raw ENOENT. Unmapped, it would join ErrWatcherDeath
// and kill the follower over the benign race the code explicitly documents.
func TestAddNamespaceDirVanishedPathIsBenignAndOtherErrorsStayLoud(t *testing.T) {
	gitDir := initRepo(t)
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()

	gone := filepath.Join(gitDir, relRefsHeads, "gone")
	if err := w.addNamespaceDir(gone); err != nil {
		t.Errorf("addNamespaceDir(%s) on a vanished directory = %v, want nil: "+
			"the benign Create-vs-removal race must not become watcher death", gone, err)
	}

	// Control: an Add failure that is not a vanished directory stays typed, so
	// the mapping above cannot be passing because every error is swallowed. A
	// path through a regular file fails with ENOTDIR, which is not ENOENT.
	writeFiles(t, filepath.Join(gitDir, relRefsHeads), "file")
	err = w.addNamespaceDir(filepath.Join(gitDir, relRefsHeads, "file", "deeper"))
	if err == nil {
		t.Fatal("addNamespaceDir on a path that cannot be added returned nil, want a typed error")
	}
	var we *Error
	if !errors.As(err, &we) {
		t.Errorf("addNamespaceDir error is not the typed watch error: %T %v", err, err)
	}
}

// TestWatchDirReCoversRemovedNamespaceDirectory is the CR-01 regression proof:
// a namespace directory that git removes (deleting the last ref inside it) and
// later recreates must be covered again. fsnotify drops the kernel registration
// together with the directory, so an in-memory "already registered" shortcut
// would refuse the re-add for the rest of the session and every write inside
// the recreated directory would be invisible while the process looked healthy.
func TestWatchDirReCoversRemovedNamespaceDirectory(t *testing.T) {
	gitDir := initRepo(t)
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()
	if err := w.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}

	hot := filepath.Join(gitDir, relRefsHeads, "hot")
	writeFiles(t, hot, "one")
	if err := w.WatchDir(hot); err != nil {
		t.Fatalf("WatchDir(%s): %v", hot, err)
	}

	// `git branch -D hot/one` unlinks the ref and then the now-empty namespace
	// directory, which takes the kernel registration with it.
	if err := os.RemoveAll(hot); err != nil {
		t.Fatalf("remove %s: %v", hot, err)
	}
	mkdirAll(t, hot)

	// The Create event that announces the recreation is the only chance to
	// re-arm coverage.
	if err := w.WatchDir(hot); err != nil {
		t.Fatalf("WatchDir(%s) after the directory was recreated: %v", hot, err)
	}
	drainEvents(w)

	writeFiles(t, hot, "two")
	if !waitEventFor(t, w, filepath.Join(hot, "two"), time.Second) {
		t.Errorf("no event within 1s for a ref written inside the recreated namespace %s: "+
			"the vanished registration was never replaced", hot)
	}
}

// TestWatchDirCoversDescendantsCreatedInTheSameBurst is the CR-02 regression
// proof: `git branch hot/sub/one` creates refs/heads/hot, refs/heads/hot/sub
// and the ref in one command, so when WatchDir is handed the directory the
// Create event names, its child already exists and is registered by kqueue with
// NOTE_DELETE|NOTE_RENAME only — write-invisible until it is Added explicitly.
func TestWatchDirCoversDescendantsCreatedInTheSameBurst(t *testing.T) {
	gitDir := initRepo(t)
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()
	if err := w.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}

	hot := filepath.Join(gitDir, relRefsHeads, "hot")
	sub := filepath.Join(hot, "sub")
	writeFiles(t, sub, "one")

	if err := w.WatchDir(hot); err != nil {
		t.Fatalf("WatchDir(%s): %v", hot, err)
	}
	drainEvents(w)

	// The falsifiable half: a write at the deeper level is observable only if
	// the runtime walk covered the descendant directory too.
	writeFiles(t, sub, "two")
	if !waitEventFor(t, w, filepath.Join(sub, "two"), time.Second) {
		t.Errorf("no event within 1s for a ref written at %s: "+
			"the descendant of a namespace created in one burst was never covered", sub)
	}
}

// TestNamespaceDescendantsRespectDepthBound pins the bound on the runtime walk:
// an unbounded recursive Add would hand back the fd bomb maxNamespaceDepth
// exists to prevent (T-04-02), and the truncation must match the build-time
// walk's boundary exactly.
func TestNamespaceDescendantsRespectDepthBound(t *testing.T) {
	gitDir := initRepo(t)
	deep := filepath.Join(gitDir, relRefsHeads, "a", "b", "c", "d", "e", "f", "g")
	truncated := filepath.Join(deep, "h")
	mkdirAll(t, truncated)

	set, err := Build(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	got := set.NamespaceDescendants(filepath.Join(gitDir, relRefsHeads, "a"))
	if !hasPath(got, deep) {
		t.Errorf("NamespaceDescendants does not cover the depth-%d directory %s: %v", maxNamespaceDepth, deep, got)
	}
	if hasPath(got, truncated) {
		t.Errorf("NamespaceDescendants walked past the %d-level bound to %s: %v", maxNamespaceDepth, truncated, got)
	}
	if !sort.StringsAreSorted(got) {
		t.Errorf("NamespaceDescendants is not sorted: %v", got)
	}
}

func TestWatchDirIsIdempotent(t *testing.T) {
	gitDir := initRepo(t)
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer w.Close()

	hot := filepath.Join(gitDir, relRefsHeads, "hot")
	mkdirAll(t, hot)
	for i := 0; i < 2; i++ {
		if err := w.WatchDir(hot); err != nil {
			t.Fatalf("WatchDir call %d on the same directory: %v", i+1, err)
		}
	}
	count := 0
	for _, p := range w.WatchList() {
		if p == hot {
			count++
		}
	}
	if count != 1 {
		t.Errorf("WatchList contains %s %d times, want exactly once: %v", hot, count, w.WatchList())
	}
}

func TestClassifyAddErrorFlagsDescriptorExhaustion(t *testing.T) {
	for _, errno := range []error{syscall.EMFILE, syscall.ENOSPC} {
		err := classifyAddError("/g/refs/tags", errno)
		var we *Error
		if !errors.As(err, &we) {
			t.Fatalf("classifyAddError(%v) = %T, want a typed watch error", errno, err)
		}
		if we.Path != "/g/refs/tags" {
			t.Errorf("typed error path = %q, want /g/refs/tags", we.Path)
		}
		if !errors.Is(err, ErrDescriptorBudget) {
			t.Errorf("classifyAddError(%v) does not carry ErrDescriptorBudget: %v", errno, err)
		}
	}
	if errors.Is(classifyAddError("/g", os.ErrPermission), ErrDescriptorBudget) {
		t.Error("an unrelated error must not be classified as descriptor exhaustion")
	}
}

// ---- the lock-path rule (T-261007kqy): a lock file is never retained ----

// lsofSelf runs `lsof -p <own pid>` and returns its output. A platform
// without lsof skips the calling test: the target is macOS, where lsof exists;
// the skip is for foreign CI only.
func lsofSelf(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("lsof"); err != nil {
		t.Skipf("lsof not available: %v", err)
	}
	out, err := exec.Command("lsof", "-p", strconv.Itoa(os.Getpid())).CombinedOutput()
	if err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatalf("run lsof -p self: %v", err)
		}
	}
	return string(out)
}

// waitLsofHolds polls lsof until the process's descriptor state on path
// matches wantPresent, or fails on the deadline.
func waitLsofHolds(t *testing.T, path string, wantPresent bool, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		holds := strings.Contains(lsofSelf(t), path)
		if holds == wantPresent {
			return
		}
		if time.Now().After(deadline) {
			if wantPresent {
				t.Fatalf("no descriptor on %s appeared within %v", path, timeout)
			}
			out := lsofSelf(t)
			t.Fatalf("descriptor on %s was not released within %v:\n%s", path, timeout, out)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestLockPathPredicate pins the hard rule's predicate: the `.lock` suffix
// names lock files only. Git's ref grammar forbids ref names ending in
// `.lock`, so no real ref file can match — which is what makes sweeping every
// match safe for refresh coverage.
func TestLockPathPredicate(t *testing.T) {
	locks := []string{
		"index.lock",
		"packed-refs.lock",
		"refs/heads/main.lock",
		"/repo/.git/refs/heads/main.lock",
	}
	for _, p := range locks {
		if !LockPath(p) {
			t.Errorf("LockPath(%q) = false, want true", p)
		}
	}
	content := []string{
		"HEAD",
		"config",
		"index",
		"main",
		"locked",
		"index.lock.bak",
		"refs/heads/main.locked",
	}
	for _, p := range content {
		if LockPath(p) {
			t.Errorf("LockPath(%q) = true, want false", p)
		}
	}
}

// TestRegisterSweepsPreExistingLockFiles is the registration-time layer of the
// rule, asserted against the kernel: fsnotify's kqueue enumeration opens an
// O_EVTONLY descriptor on every direct child of a directory inside Add, so a
// `.git/index.lock` present before startup is already open when Register
// returns — unless the sweep closed it. No Create event will ever arrive for
// a file that already existed, so this is the only layer that can catch it.
func TestRegisterSweepsPreExistingLockFiles(t *testing.T) {
	gitDir := initRepo(t)
	lock := filepath.Join(gitDir, "index.lock")
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatalf("write pre-existing lock: %v", err)
	}

	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = w.Close() })
	if err := w.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}

	out := lsofSelf(t)
	if strings.Contains(out, lock) {
		t.Fatalf("Register left a descriptor on the pre-existing lock %s:\n%s", lock, out)
	}
}

// TestDropReleasesLockPathsButRefusesContentFiles pins the Drop exception:
// an existing lock file's registration is released anyway (returning false so
// the reaper ring keeps re-releasing it each tick), while a content file's
// exists-refusal is unchanged — a live content path's registration is real
// coverage and must be left strictly alone.
func TestDropReleasesLockPathsButRefusesContentFiles(t *testing.T) {
	gitDir := initRepo(t)
	w, err := New(Roots{GitDir: gitDir})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = w.Close() })
	if err := w.Register(); err != nil {
		t.Fatalf("Register: %v", err)
	}

	// A lock created after registration: kqueue's dirChange opens its
	// descriptor when it re-scans the directory for the Create event.
	lock := filepath.Join(gitDir, "index.lock")
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatalf("write lock: %v", err)
	}
	waitLsofHolds(t, lock, true, 5*time.Second)

	if w.Drop(lock) {
		t.Error("Drop on an existing lock returned true; it must return false so the reaper ring keeps its entry and re-releases next tick")
	}
	waitLsofHolds(t, lock, false, 5*time.Second)

	// A content file: same creation path, opposite Drop outcome — the
	// registration is coverage and the exists-refusal must still hold.
	content := filepath.Join(gitDir, "drop-sentinel")
	if err := os.WriteFile(content, []byte("x"), 0o644); err != nil {
		t.Fatalf("write content file: %v", err)
	}
	waitLsofHolds(t, content, true, 5*time.Second)

	if w.Drop(content) {
		t.Error("Drop on an existing content file returned true; the exists-refusal must refuse while the file exists")
	}
	if out := lsofSelf(t); !strings.Contains(out, content) {
		t.Errorf("Drop released the registration of an existing content file; the exists-refusal must stand:\n%s", out)
	}
}
