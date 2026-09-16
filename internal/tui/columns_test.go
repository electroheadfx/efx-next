package tui

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// TestColumnWidths pins the split's arithmetic: the two columns and the gap
// spend the body exactly at every tier above the shared threshold, the left
// column is the wider one, and below the threshold there is no split at all —
// the boundary the help overlay and the recap root read as one number.
func TestColumnWidths(t *testing.T) {
	for _, body := range []int{60, 61, 79, 80, 100, 200} {
		left, right, ok := columnWidths(body, columnGap)
		if !ok {
			t.Fatalf("the %d-cell body did not split, want two columns at or above the %d-cell threshold", body, twoColumnWidth)
		}
		if spent := left + ansi.StringWidth(columnGap) + right; spent != body {
			t.Errorf("the %d-cell body spends %d cells (%d + %d + %d), want the body exactly",
				body, spent, left, len(columnGap), right)
		}
		if left <= right {
			t.Errorf("the %d-cell body splits %d/%d, want the left column the wider one", body, left, right)
		}
	}
	// The 80-cell pane the goldens are frozen at: 46 cells of left column is what
	// carries the measured cards' 42-cell figures whole.
	if left, right, ok := columnWidths(80, columnGap); !ok || left != 46 || right != 32 {
		t.Errorf("the 80-cell body splits %d/%d (ok=%v), want 46/32", left, right, ok)
	}
	for _, body := range []int{0, 1, 44, 45, 59} {
		if left, right, ok := columnWidths(body, columnGap); ok {
			t.Errorf("the %d-cell body split into %d/%d, want the stacked path below the %d-cell threshold",
				body, left, right, twoColumnWidth)
		}
	}
}
