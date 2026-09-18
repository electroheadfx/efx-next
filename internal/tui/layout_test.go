package tui

import (
	"testing"

	"github.com/electroheadfx/efx-next/internal/log"
)

// hashCommits builds a region fixture from bare hashes: the region arithmetic
// only ever compares Hash values, so nothing else needs to be populated.
func hashCommits(hashes ...string) []log.Commit {
	out := make([]log.Commit, len(hashes))
	for i, h := range hashes {
		out[i] = log.Commit{Hash: h}
	}
	return out
}

// TestPaneRows pins the UI-SPEC's Layout grid: the body band is H − 1 −
// (banner ? 1 : 0), and it is never zero or negative, so the below-floor guard's
// H = 0 cannot produce an empty body.
func TestPaneRows(t *testing.T) {
	cases := []struct {
		name   string
		height int
		banner bool
		want   int
	}{
		{"24 rows", 24, false, 23},
		{"4 rows, the hard floor", 4, false, 3},
		{"24 rows with the banner", 24, true, 22},
		{"4 rows with the banner", 4, true, 2},
		{"zero height clamps to one", 0, false, 1},
		{"zero height with the banner", 0, true, 1},
		{"negative height clamps to one", -5, false, 1},
		{"height one clamps to one", 1, false, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := paneRows(tc.height, tc.banner); got != tc.want {
				t.Fatalf("paneRows(%d, %v) = %d, want %d", tc.height, tc.banner, got, tc.want)
			}
		})
	}

	t.Run("never below one", func(t *testing.T) {
		for h := -40; h <= 40; h++ {
			for _, banner := range []bool{false, true} {
				if got := paneRows(h, banner); got < 1 {
					t.Fatalf("paneRows(%d, %v) = %d, want >= 1", h, banner, got)
				}
			}
		}
	})
}

// TestInitialBudget pins D-08's estimate: half again the body band, because the
// raccord rows a region will draw are unknown before its first extraction.
func TestInitialBudget(t *testing.T) {
	cases := []struct {
		paneRows int
		want     int
	}{
		{1, 1},
		{3, 4},
		{4, 6},
		{23, 34},
		{0, 1},
		{-5, 1},
	}
	for _, tc := range cases {
		if got := initialBudget(tc.paneRows); got != tc.want {
			t.Fatalf("initialBudget(%d) = %d, want %d", tc.paneRows, got, tc.want)
		}
	}

	t.Run("at least the pane and strictly growing", func(t *testing.T) {
		prev := 0
		for n := 1; n <= 40; n++ {
			got := initialBudget(n)
			if got < n {
				t.Fatalf("initialBudget(%d) = %d, want >= %d", n, got, n)
			}
			if got <= prev {
				t.Fatalf("initialBudget(%d) = %d did not grow past initialBudget(%d) = %d", n, got, n-1, prev)
			}
			prev = got
		}
	})

	t.Run("distinct heights below 8 rows", func(t *testing.T) {
		seen := make(map[int]int, 8)
		for n := 1; n < 8; n++ {
			got := initialBudget(n)
			if other, dup := seen[got]; dup {
				t.Fatalf("initialBudget(%d) and initialBudget(%d) both = %d", n, other, got)
			}
			seen[got] = n
		}
	})

	t.Run("never zero", func(t *testing.T) {
		// --max-count=0 would silently empty the log, so the estimate has a
		// floor even when the pane height is nonsense (T-02-14).
		for n := -10; n <= 10; n++ {
			if got := initialBudget(n); got < 1 {
				t.Fatalf("initialBudget(%d) = %d, want >= 1", n, got)
			}
		}
	})
}

// TestGrownBudget pins the fill growth: strictly greater than its input for
// every input, so a fill request can never shrink the region.
func TestGrownBudget(t *testing.T) {
	for n := -10; n <= 64; n++ {
		got := grownBudget(n)
		if got <= n {
			t.Fatalf("grownBudget(%d) = %d, want > %d", n, got, n)
		}
		if got < 1 {
			t.Fatalf("grownBudget(%d) = %d, want >= 1", n, got)
		}
	}
	if got := grownBudget(34); got != 68 {
		t.Fatalf("grownBudget(34) = %d, want 68", got)
	}
	if got := grownBudget(0); got != 1 {
		t.Fatalf("grownBudget(0) = %d, want 1", got)
	}
}

// TestNeedsFilling pins the single load decision (T-02-12): underfilled, and
// history continues, and nothing is in flight, and the attempt cap has room.
func TestNeedsFilling(t *testing.T) {
	base := struct {
		loadedRows, paneRows int
		rootReached, loading bool
		attempts             int
	}{loadedRows: 5, paneRows: 23, rootReached: false, loading: false, attempts: 0}

	if !needsFilling(base.loadedRows, base.paneRows, base.rootReached, base.loading, base.attempts) {
		t.Fatal("the base case must request a fill")
	}

	t.Run("false when the pane is full", func(t *testing.T) {
		if needsFilling(23, 23, false, false, 0) {
			t.Fatal("a full pane requested a fill")
		}
		if needsFilling(30, 23, false, false, 0) {
			t.Fatal("an overfull pane requested a fill")
		}
	})

	t.Run("false once the root is loaded", func(t *testing.T) {
		if needsFilling(5, 23, true, false, 0) {
			t.Fatal("a root-reached region requested a fill")
		}
	})

	t.Run("false while a load is in flight", func(t *testing.T) {
		if needsFilling(5, 23, false, true, 0) {
			t.Fatal("a load in flight requested a second one")
		}
	})

	t.Run("false once the attempt cap is reached", func(t *testing.T) {
		if needsFilling(5, 23, false, false, maxFillAttempts) {
			t.Fatal("the attempt cap did not stop the fill loop")
		}
		if needsFilling(5, 23, false, false, maxFillAttempts+1) {
			t.Fatal("an exhausted attempt counter did not stop the fill loop")
		}
		if !needsFilling(5, 23, false, false, maxFillAttempts-1) {
			t.Fatal("the last attempt below the cap must still be allowed")
		}
	})
}

// TestPrepended is D-10's arithmetic: how many commits arrived at the front of
// the region since the previous arrival.
func TestPrepended(t *testing.T) {
	cases := []struct {
		name string
		prev []log.Commit
		next []log.Commit
		want int
	}{
		{"identical windows", hashCommits("a", "b", "c"), hashCommits("a", "b", "c"), 0},
		{"two new leading commits", hashCommits("b", "c"), hashCommits("x", "y", "b", "c"), 2},
		{"one new leading commit", hashCommits("b", "c"), hashCommits("x", "b", "c"), 1},
		{"head changed and the length shrank", hashCommits("b", "c"), hashCommits("x"), 0},
		{"an unrelated rewrite", hashCommits("b", "c"), hashCommits("x", "y"), 0},
		{"shorter but same head", hashCommits("b", "c"), hashCommits("b"), 0},
		{"empty previous region", nil, hashCommits("x", "b"), 0},
		{"empty next region", hashCommits("b"), nil, 0},
		{"both empty", nil, nil, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := prepended(tc.prev, tc.next); got != tc.want {
				t.Fatalf("prepended(%v, %v) = %d, want %d", tc.prev, tc.next, got, tc.want)
			}
		})
	}
}

// TestGrownForPrepends pins D-09/D-10: the region only ever grows, so a prepend
// can never silently drop the bottom-most loaded commit.
func TestGrownForPrepends(t *testing.T) {
	cases := []struct {
		budget, prepended, want int
	}{
		{34, 0, 34},
		{34, 2, 36},
		{34, -1, 34},
		{100, 5, 105},
		{1, 0, 1},
	}
	for _, tc := range cases {
		if got := grownForPrepends(tc.budget, tc.prepended); got != tc.want {
			t.Fatalf("grownForPrepends(%d, %d) = %d, want %d", tc.budget, tc.prepended, got, tc.want)
		}
	}

	t.Run("never smaller than its input", func(t *testing.T) {
		for budget := 0; budget <= 40; budget++ {
			for p := -3; p <= 5; p++ {
				if got := grownForPrepends(budget, p); got < budget {
					t.Fatalf("grownForPrepends(%d, %d) = %d, want >= %d", budget, p, got, budget)
				}
			}
		}
	})
}

// TestReanchor pins D-10's identity anchor: the cursor survives a window
// replacement by hash, and a hash that genuinely left the region reports
// not-found so the caller clamps rather than jumps.
func TestReanchor(t *testing.T) {
	region := hashCommits("aaa", "bbb", "ccc")

	t.Run("present", func(t *testing.T) {
		for want, hash := range map[int]string{0: "aaa", 1: "bbb", 2: "ccc"} {
			got, ok := reanchor(hash, region)
			if !ok || got != want {
				t.Fatalf("reanchor(%q, region) = (%d, %v), want (%d, true)", hash, got, ok, want)
			}
		}
	})

	t.Run("absent", func(t *testing.T) {
		got, ok := reanchor("ddd", region)
		if ok || got != -1 {
			t.Fatalf("reanchor on a missing hash = (%d, %v), want (-1, false)", got, ok)
		}
	})

	t.Run("empty region and empty hash", func(t *testing.T) {
		if got, ok := reanchor("aaa", nil); ok || got != -1 {
			t.Fatalf("reanchor on an empty region = (%d, %v), want (-1, false)", got, ok)
		}
		if got, ok := reanchor("", region); ok || got != -1 {
			t.Fatalf("reanchor(\"\") = (%d, %v), want (-1, false)", got, ok)
		}
	})

	t.Run("a re-extraction keeps the anchor", func(t *testing.T) {
		// The region grew by two commits at the front: the anchored commit's
		// index moved, and that new index is what the cursor takes.
		grown := hashCommits("xxx", "yyy", "aaa", "bbb", "ccc")
		got, ok := reanchor("bbb", grown)
		if !ok || got != 3 {
			t.Fatalf("reanchor after a prepend = (%d, %v), want (3, true)", got, ok)
		}
	})
}
