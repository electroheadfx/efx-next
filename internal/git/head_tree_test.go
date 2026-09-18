package git_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/electroheadfx/efx-next/internal/git"
)

// head is the scratch repository's current commit id.
func head(r *repo) string {
	return strings.TrimSpace(r.git("rev-parse", "HEAD"))
}

// enumerate walks commit's tree and returns each blob's path paired with the
// object id the walk reported. Duplicate paths fail the test outright: a
// traversal that yielded the same path twice would make every count built on
// it wrong in a way no single-path assertion notices.
func enumerate(t *testing.T, dir, commit string) map[string]string {
	t.Helper()
	got := map[string]string{}
	err := git.HeadTree(context.Background(), dir, commit, func(b git.TrackedBlob) error {
		if _, dup := got[b.Path]; dup {
			t.Errorf("HeadTree yielded %q twice", b.Path)
		}
		got[b.Path] = b.OID
		return nil
	})
	if err != nil {
		t.Fatalf("HeadTree(%s): %v", commit, err)
	}
	return got
}

// sortedPaths is a walk's paths in a stable order, for whole-value comparison
// and for failure messages that show every path at once.
func sortedPaths(m map[string]string) []string {
	paths := make([]string, 0, len(m))
	for p := range m {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	return paths
}

// blobOID is the object id git records for one path in a commit's tree — the
// independent answer this test compares the walk against.
func blobOID(t *testing.T, r *repo, commit, path string) string {
	t.Helper()
	return strings.TrimSpace(r.git("rev-parse", commit+":"+path))
}

// TestHeadTree pins the walk's framing against the names that break naive
// ones. The names are asserted byte for byte, not counted: a quoted or escaped
// listing still yields the right number of entries, so a count passes while
// every path is wrong.
func TestHeadTree(t *testing.T) {
	t.Run("awkward names round-trip byte for byte", func(t *testing.T) {
		// The four shapes libgit2-style listings mangle: a tab (which the
		// record's own framing uses as its separator), a newline (which a
		// line-based listing cannot represent at all), a space (which a
		// whitespace-splitting parser cuts in half), and a subdirectory
		// (which only -r reaches).
		awkward := []string{
			"plain.txt",
			"space name.txt",
			"tab\there.txt",
			"new\nline.txt",
			"dir/nested.txt",
			"run.sh",
		}

		r := newRepo(t, 0)
		for _, name := range awkward {
			writeWorkTree(t, r.dir, name, "content of "+name+"\n")
		}
		if err := os.Chmod(filepath.Join(r.dir, "run.sh"), 0o755); err != nil {
			t.Fatalf("chmod run.sh: %v", err)
		}
		r.git("add", "-A")
		r.git("commit", "-qm", "awkward names")
		commit := head(r)

		if tree := r.git("ls-tree", "-r", commit); !strings.Contains(tree, "100755 blob") {
			t.Fatalf("the fixture recorded no executable file, so the mode filter is not exercised:\n%s", tree)
		}

		got := enumerate(t, r.dir, commit)
		if gotPaths, wantPaths := sortedPaths(got), slices.Sorted(slices.Values(awkward)); !slices.Equal(gotPaths, wantPaths) {
			t.Errorf("HeadTree paths = %q, want %q", gotPaths, wantPaths)
		}
		for _, name := range awkward {
			if want := blobOID(t, r, commit, name); got[name] != want {
				t.Errorf("HeadTree[%q] = %q, want %q (path bytes: % x)", name, got[name], want, []byte(name))
			}
		}
	})

	t.Run("a symlink and a gitlink are not presented as files", func(t *testing.T) {
		// Both are entries a tree walk meets and neither is a file whose
		// contents can be read as source: a symlink's blob holds a path, and a
		// gitlink's object is a commit in another repository. Presenting
		// either as a file would add a phantom path to every count taken from
		// this walk.
		r := newRepo(t, 1)
		target := blobOID(t, r, "HEAD", "file-000.txt")
		if err := os.Symlink("file-000.txt", filepath.Join(r.dir, "link.txt")); err != nil {
			t.Fatalf("symlink: %v", err)
		}
		r.git("add", "link.txt")
		// The gitlink is built through the index because adding a real
		// submodule would need a second repository; what a submodule leaves in
		// the parent's tree is exactly this entry.
		r.git("update-index", "--add", "--cacheinfo", "160000,"+head(r)+",submodule-at-head")
		r.git("commit", "-qm", "add a symlink and a gitlink")
		commit := head(r)

		tree := r.git("ls-tree", "-r", commit)
		if !strings.Contains(tree, "120000 blob") || !strings.Contains(tree, "160000 commit") {
			t.Fatalf("the fixture recorded neither both entry kinds:\n%s", tree)
		}

		got := enumerate(t, r.dir, commit)
		if oid, present := got["link.txt"]; present {
			t.Errorf("HeadTree yielded the symlink link.txt as a file (oid %s): a symlink's blob holds a path, not contents", oid)
		}
		if oid, present := got["submodule-at-head"]; present {
			t.Errorf("HeadTree yielded the gitlink submodule-at-head as a file (oid %s): its object is a commit", oid)
		}
		if got["file-000.txt"] != target {
			t.Errorf("HeadTree[file-000.txt] = %q, want %q: skipping the symlink must not skip the symlink's target", got["file-000.txt"], target)
		}

		// The symlink is a real tree entry — the walk skipped it deliberately,
		// not because the fixture failed to commit it. Its object id differs
		// from the target's, and its contents are the target's path, which is
		// why it must never be measured as the target's contents.
		symlinkOID := blobOID(t, r, commit, "link.txt")
		if symlinkOID == target {
			t.Fatalf("the symlink and its target share the object id %s, so this fixture cannot tell them apart", target)
		}
		if body := r.git("cat-file", "blob", symlinkOID); body != "file-000.txt" {
			t.Errorf("the symlink's blob holds %q, want the target's path", body)
		}
	})
}

// TestHeadTreeCoherence is D-14's claim stated directly: a committed
// enumeration is a function of the commit alone.
//
// It is the test that fails if this walk is ever swapped for one that reads
// the index — `git ls-files` — or the working tree, because both drift from
// HEAD the moment anything is staged, edited or reverted. The uncommitted
// state built here moves in both directions at once: a path in HEAD that has
// left the index, and a path in the index that is not in HEAD, so an
// index-reading traversal fails on either side.
func TestHeadTreeCoherence(t *testing.T) {
	r := newRepo(t, 2)
	commit := head(r)
	before := enumerate(t, r.dir, commit)
	if want := []string{"file-000.txt", "file-001.txt"}; !slices.Equal(sortedPaths(before), want) {
		t.Fatalf("the fixture enumerates %q, want %q", sortedPaths(before), want)
	}

	writeWorkTree(t, r.dir, "file-000.txt", "edited, never staged\n")
	writeWorkTree(t, r.dir, "staged-new.txt", "staged\n")
	r.git("add", "staged-new.txt")
	r.git("rm", "-q", "--cached", "file-001.txt")
	writeWorkTree(t, r.dir, "untracked.txt", "never added\n")

	after := enumerate(t, r.dir, commit)
	if _, present := after["file-001.txt"]; !present {
		t.Errorf("the path removed from the index is absent from the enumeration of %s: the walk is reading the index, not the commit", commit)
	}
	if _, present := after["staged-new.txt"]; present {
		t.Errorf("the staged-but-uncommitted path is in the enumeration of %s: the walk is reading the index, not the commit", commit)
	}
	if beforePaths, afterPaths := sortedPaths(before), sortedPaths(after); !slices.Equal(beforePaths, afterPaths) {
		t.Errorf("the enumeration of %s changed after an uncommitted edit: %q, then %q", commit, beforePaths, afterPaths)
	}
}
