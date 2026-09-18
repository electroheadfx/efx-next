package git_test

import (
	"context"
	"sort"
	"strings"
	"testing"

	"github.com/electroheadfx/efx-next/internal/git"
	"github.com/electroheadfx/efx-next/internal/log"
)

func TestReadHead(t *testing.T) {
	r := newRepo(t, 3)

	head, err := git.ReadHead(r.gitDir())
	if err != nil {
		t.Fatalf("ReadHead: %v", err)
	}
	if !strings.Contains(string(head), "ref: refs/heads/main") {
		t.Fatalf("ReadHead = %q, want it to carry the symbolic ref target", head)
	}

	// A detached HEAD holds the object name itself. That is what makes the
	// fingerprint sensitive to a checkout away from a branch even when no
	// commit is created.
	r.git("checkout", "-q", "--detach", "HEAD")
	sha := strings.TrimSpace(r.git("rev-parse", "HEAD"))
	detached, err := git.ReadHead(r.gitDir())
	if err != nil {
		t.Fatalf("ReadHead (detached): %v", err)
	}
	if strings.TrimSpace(string(detached)) != sha {
		t.Fatalf("detached ReadHead = %q, want %q", strings.TrimSpace(string(detached)), sha)
	}
}

func TestRefsList(t *testing.T) {
	r := newRepo(t, 3)
	r.git("branch", "topic")
	r.git("tag", "v0.0.1")

	out, err := git.RefsList(context.Background(), r.gitDir())
	if err != nil {
		t.Fatalf("RefsList: %v", err)
	}
	for _, want := range []string{"refs/heads/main", "refs/heads/topic", "refs/tags/v0.0.1"} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("RefsList output is missing %q:\n%s", want, out)
		}
	}

	// for-each-ref sorts by refname, which is what makes the fingerprint
	// stable across runs (EDGE-ABSENT / ROBUST-04 ordering).
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if !sort.StringsAreSorted(lines) {
		t.Fatalf("RefsList output is not sorted:\n%s", out)
	}
}

func TestFingerprintIsGCInvariant(t *testing.T) {
	r := newRepo(t, 5)
	r.git("branch", "topic")
	ctx := context.Background()
	gitDir := r.gitDir()

	fp := func() string {
		t.Helper()
		head, err := git.ReadHead(gitDir)
		if err != nil {
			t.Fatalf("ReadHead: %v", err)
		}
		refs, err := git.RefsList(ctx, gitDir)
		if err != nil {
			t.Fatalf("RefsList: %v", err)
		}
		return log.Fingerprint(head, refs)
	}

	before := fp()
	if len(before) != 64 {
		t.Fatalf("Fingerprint = %q, want 64 lowercase hex characters", before)
	}
	if again := fp(); again != before {
		t.Fatalf("Fingerprint is not deterministic: %s != %s", again, before)
	}

	// gc repacks objects and refs; the fingerprint reads HEAD contents and
	// for-each-ref output, so it must not notice any of that (Pattern 2).
	r.git("gc", "--prune=now", "-q")

	if after := fp(); after != before {
		t.Fatalf("Fingerprint changed across `git gc --prune=now`:\n before %s\n after  %s", before, after)
	}
}
