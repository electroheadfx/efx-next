package git_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/electroheadfx/efx-next/internal/git"
)

// absentOID is an object id no repository can contain: git rejects the all-zero
// name, so a batch asked for it must answer "missing" on any machine, whatever
// the fixture wrote.
const absentOID = "0000000000000000000000000000000000000000"

// hashObject writes content into the scratch repository's object store and
// returns the id git computed for it. Writing through stdin means the awkward
// blobs never exist as files: a several-megabyte single line and a NUL-bearing
// blob are both made in memory and need no cleanup.
func hashObject(t *testing.T, r *repo, content []byte) string {
	t.Helper()
	cmd := exec.Command("git", "hash-object", "-w", "--stdin")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "HOME="+testHome, "GIT_CONFIG_NOSYSTEM=1")
	cmd.Stdin = bytes.NewReader(content)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("git hash-object -w --stdin: %v\n%s", err, stderr.String())
	}
	return strings.TrimSpace(stdout.String())
}

// newBatch starts a batch against dir and closes it when the test ends.
func newBatch(t *testing.T, dir string) *git.BlobBatch {
	t.Helper()
	b, err := git.NewBlobBatch(context.Background(), dir)
	if err != nil {
		t.Fatalf("NewBlobBatch: %v", err)
	}
	t.Cleanup(func() {
		if err := b.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return b
}

// makeBlob fills n bytes with a cheap non-repeating pattern. Bytes that held a
// single repeated value would hide a reader that shifted the frame by a few
// bytes, because a shifted window of a constant is still that constant — and
// the value stays out of the newline range, so a line-based reader meets one
// line rather than many short ones.
func makeBlob(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('a' + (i*7)%23)
	}
	return b
}

// firstDifference describes where got diverges from want, so a truncated or
// shifted read names the byte it went wrong at instead of printing megabytes.
func firstDifference(got, want []byte) string {
	n := min(len(got), len(want))
	for i := 0; i < n; i++ {
		if got[i] != want[i] {
			return fmt.Sprintf("byte %d of %d returned, %d written", i, len(got), len(want))
		}
	}
	return fmt.Sprintf("%d bytes returned, %d written", len(got), len(want))
}

// TestBlobBatch pins the batch framing by the three ways it can go wrong:
// truncating a long line, refusing arbitrary bytes, and losing its place in the
// stream after an object git does not have.
func TestBlobBatch(t *testing.T) {
	ctx := context.Background()

	t.Run("a several-megabyte single line round-trips", func(t *testing.T) {
		// The scanner line cap is what this size exists for: a reader built on
		// a line-oriented scanner either cuts the blob at the cap or errors on
		// it, and both would be invisible on a fixture of a few hundred bytes.
		r := newRepo(t, 0)
		content := makeBlob(4 << 20)
		oid := hashObject(t, r, content)

		got, err := newBatch(t, r.dir).Read(oid)
		if err != nil {
			t.Fatalf("Read(%s): %v", oid, err)
		}
		if !bytes.Equal(got, content) {
			t.Errorf("Read(%s, %d bytes) returned %s", oid, len(content), firstDifference(got, content))
		}
	})

	t.Run("a blob holding NUL and invalid UTF-8 round-trips", func(t *testing.T) {
		r := newRepo(t, 0)
		content := []byte{0x00, 0xff, 0xfe, 'a', 0x00, '\n', 0xc3, 0x28, 0x80, 0x00, '\r'}
		oid := hashObject(t, r, content)

		got, err := newBatch(t, r.dir).Read(oid)
		if err != nil {
			t.Fatalf("Read(%s): %v", oid, err)
		}
		if !bytes.Equal(got, content) {
			t.Errorf("Read(%s) = % x, want % x: %s", oid, got, content, firstDifference(got, content))
		}
	})

	t.Run("an empty blob and an absent object are distinguishable", func(t *testing.T) {
		// A reader that answered both with an empty slice would report a
		// deleted file and a file of no lines identically, and for a
		// lines-of-code measurement those mean opposite things.
		r := newRepo(t, 0)
		b := newBatch(t, r.dir)

		got, err := b.Read(hashObject(t, r, nil))
		if err != nil {
			t.Fatalf("Read(empty blob): %v", err)
		}
		if len(got) != 0 {
			t.Errorf("Read(empty blob) = % x, want no bytes", got)
		}

		if _, err := b.Read(absentOID); !errors.Is(err, git.ErrObjectMissing) {
			t.Errorf("Read(%s) = %v, want ErrObjectMissing", absentOID, err)
		}
	})

	t.Run("a miss does not desynchronize the reads after it", func(t *testing.T) {
		// cat-file answers a missing object with a header carrying no body and
		// no delimiter. A reader that consumed a terminator anyway would eat
		// the first byte of the next reply, and only this sequence notices:
		// every other test in this file would still pass.
		r := newRepo(t, 0)
		first := makeBlob(1 << 20)
		third := []byte("third object, still framed\n")
		firstOID, thirdOID := hashObject(t, r, first), hashObject(t, r, third)

		b := newBatch(t, r.dir)
		got, err := b.Read(firstOID)
		if err != nil {
			t.Fatalf("Read(%s): %v", firstOID, err)
		}
		if !bytes.Equal(got, first) {
			t.Fatalf("Read(%s, %d bytes) returned %s", firstOID, len(first), firstDifference(got, first))
		}

		if _, err := b.Read(absentOID); !errors.Is(err, git.ErrObjectMissing) {
			t.Fatalf("Read(%s) = %v, want ErrObjectMissing", absentOID, err)
		}

		got, err = b.Read(thirdOID)
		if err != nil {
			t.Fatalf("Read(%s) after a miss: %v", thirdOID, err)
		}
		if !bytes.Equal(got, third) {
			t.Errorf("Read(%s) after a miss = %q, want %q: the reply stream lost its place", thirdOID, got, third)
		}
	})

	t.Run("a committed blob reads back through the walk's object id", func(t *testing.T) {
		// The two halves compose: the walk reports the ids the batch resolves.
		r := newRepo(t, 1)
		commit := head(r)
		blobs := enumerate(t, r.dir, commit)
		oid, ok := blobs["file-000.txt"]
		if !ok {
			t.Fatalf("HeadTree(%s) did not yield file-000.txt (got %q)", commit, sortedPaths(blobs))
		}

		got, err := newBatch(t, r.dir).Read(oid)
		if err != nil {
			t.Fatalf("Read(%s): %v", oid, err)
		}
		if want := "file-000.txt\n"; string(got) != want {
			t.Errorf("Read(%s) = %q, want %q", oid, got, want)
		}
	})

	t.Run("Close is idempotent", func(t *testing.T) {
		r := newRepo(t, 0)
		b, err := git.NewBlobBatch(ctx, r.dir)
		if err != nil {
			t.Fatalf("NewBlobBatch: %v", err)
		}
		if err := b.Close(); err != nil {
			t.Errorf("first Close: %v", err)
		}
		if err := b.Close(); err != nil {
			t.Errorf("second Close = %v, want nil", err)
		}
	})

	t.Run("a batch whose context is already cancelled still closes", func(t *testing.T) {
		// A close path that waited on a child already killed by its context
		// would hang here rather than in production, where it would hang with
		// the terminal restored to the user.
		r := newRepo(t, 0)
		ctx, cancel := context.WithCancel(context.Background())
		b, err := git.NewBlobBatch(ctx, r.dir)
		if err != nil {
			t.Fatalf("NewBlobBatch: %v", err)
		}
		cancel()

		done := make(chan error, 1)
		go func() { done <- b.Close() }()
		select {
		case <-done: // Whatever it reports, it must report it now.
		case <-time.After(5 * time.Second):
			t.Fatal("Close did not return within 5s of the context being cancelled")
		}
	})
}
