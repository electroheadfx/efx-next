package log

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// makeCommits builds n commits whose hashes make window assertions readable.
func makeCommits(n int) []Commit {
	commits := make([]Commit, 0, n)
	for i := 0; i < n; i++ {
		commits = append(commits, Commit{
			Hash:    fmt.Sprintf("hash-%03d", i),
			Subject: fmt.Sprintf("commit %d", i),
		})
	}
	return commits
}

func TestSlice(t *testing.T) {
	commits := makeCommits(250)
	cases := []struct {
		name        string
		skip, limit int
		wantLen     int
		wantFirst   string
	}{
		{"first window", 0, 100, 100, "hash-000"},
		{"second page", 100, 100, 100, "hash-100"},
		{"tail page", 200, 100, 50, "hash-200"},
		{"short tail page", 240, 100, 10, "hash-240"},
		{"skip at the end", 250, 100, 0, ""},
		{"skip beyond the end", 999, 100, 0, ""},
		{"zero limit", 10, 0, 0, ""},
		{"negative skip clamps to zero", -5, 3, 3, "hash-000"},
		{"negative limit clamps to zero", 0, -1, 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Slice(commits, tc.skip, tc.limit)
			if got == nil {
				t.Fatal("Slice returned nil; an empty window must be an empty non-nil slice")
			}
			if len(got) != tc.wantLen {
				t.Fatalf("Slice(skip=%d, limit=%d) returned %d commits, want %d",
					tc.skip, tc.limit, len(got), tc.wantLen)
			}
			if len(got) > tc.limit && tc.limit >= 0 {
				t.Fatalf("Slice returned %d commits, more than the limit %d", len(got), tc.limit)
			}
			if tc.wantLen > 0 && got[0].Hash != tc.wantFirst {
				t.Fatalf("first commit = %q, want %q", got[0].Hash, tc.wantFirst)
			}
		})
	}
}

func TestSliceDoesNotMutateInput(t *testing.T) {
	commits := makeCommits(12)
	before := make([]Commit, len(commits))
	copy(before, commits)

	got := Slice(commits, 3, 4)
	if len(got) != 4 {
		t.Fatalf("Slice returned %d commits, want 4", len(got))
	}
	// The result is a copy: writing into it must not disturb the input.
	got[0].Subject = "mutated"
	got[0].Raccord = append(got[0].Raccord, "mutated")

	if !reflect.DeepEqual(commits, before) {
		t.Fatalf("Slice mutated or reordered its input:\n got %#v\nwant %#v", commits, before)
	}
}

func TestFingerprint(t *testing.T) {
	head := []byte("ref: refs/heads/main\n")
	refs := []byte("refs/heads/main abc123\nrefs/tags/v1 def456\n")

	fp := Fingerprint(head, refs)
	if got := Fingerprint(head, refs); got != fp {
		t.Fatalf("same inputs produced different fingerprints: %q != %q", got, fp)
	}
	if len(fp) != 64 {
		t.Fatalf("fingerprint = %q (%d chars), want 64 hex chars of SHA-256", fp, len(fp))
	}
	if strings.ToLower(fp) != fp {
		t.Fatalf("fingerprint %q is not lowercase hex", fp)
	}
	if other := Fingerprint([]byte("ref: refs/heads/other\n"), refs); other == fp {
		t.Fatal("a HEAD changed by one byte did not change the fingerprint")
	}
	if other := Fingerprint(head, []byte("refs/heads/main abc124\nrefs/tags/v1 def456\n")); other == fp {
		t.Fatal("a refs listing changed by one byte did not change the fingerprint")
	}
}

func TestGuardedExtract(t *testing.T) {
	t.Run("stable fingerprint extracts exactly once", func(t *testing.T) {
		extracts := 0
		got, err := GuardedExtract(4,
			func() (string, error) { extracts++; return "value", nil },
			func() (string, error) { return "stable", nil })
		if err != nil {
			t.Fatalf("GuardedExtract returned an error: %v", err)
		}
		if got != "value" {
			t.Fatalf("GuardedExtract = %q, want %q", got, "value")
		}
		if extracts != 1 {
			t.Fatalf("extract ran %d times with a stable fingerprint, want 1", extracts)
		}
	})

	t.Run("retries while the fingerprint moves and returns the settled read", func(t *testing.T) {
		fps := []string{"fp1", "fp2", "fp2", "fp2"}
		i := 0
		extracts := 0
		got, err := GuardedExtract(4,
			func() (int, error) { extracts++; return extracts, nil },
			func() (string, error) { v := fps[i]; i++; return v, nil })
		if err != nil {
			t.Fatalf("GuardedExtract returned an error: %v", err)
		}
		if got != 2 {
			t.Fatalf("GuardedExtract returned %d, want 2 (the extraction bracketed by equal fingerprints)", got)
		}
		if extracts != 2 {
			t.Fatalf("extract ran %d times, want 2", extracts)
		}
	})

	t.Run("returns a typed error after exhausting the attempt budget", func(t *testing.T) {
		i := 0
		extracts := 0
		_, err := GuardedExtract(4,
			func() (int, error) { extracts++; return extracts, nil },
			func() (string, error) { i++; return fmt.Sprintf("fp%d", i), nil })
		if !errors.Is(err, ErrTornRead) {
			t.Fatalf("error = %v, want it to wrap ErrTornRead", err)
		}
		if extracts != 4 {
			t.Fatalf("extract ran %d times, want the full budget of 4", extracts)
		}
	})

	t.Run("propagates extraction failures", func(t *testing.T) {
		boom := errors.New("boom")
		_, err := GuardedExtract(4,
			func() (int, error) { return 0, boom },
			func() (string, error) { return "stable", nil })
		if !errors.Is(err, boom) {
			t.Fatalf("error = %v, want %v", err, boom)
		}
	})
}
