package tui

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// TestColumnWidths pins the split's arithmetic: the two columns and the gap
// spend the body exactly at every tier above the shared threshold, the left
// column is the floored share of the ratio the band declared, and below the
// threshold there is no split at all — the boundary the help overlay and the
// recap root read as one number.
//
// The ratio is asserted beside the 3/5 the root keeps: 1/2 is the waves page's
// band and both of the plan page's rows, read here off the same helper the
// placement reads rather than off a constant restated per page; the third
// ratio the legs below carry — three quarters — is one no page declares, kept
// so the floor is exercised away from the two the pages actually use.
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

	// The ratio legs: the cells spend the body exactly at every tier and ratio,
	// and the left cell is the floored share of the free cells. The 80-cell row is
	// the frozen pane — 1/2 is the waves page's 39/39 and now both of the plan
	// page's rows — and the other tiers are the odd bodies a floor has to round.
	// The three-quarters legs are a third ratio no page declares, kept so the
	// floor is exercised away from the two the pages actually use.
	for _, leg := range []struct {
		body, num, den int
		left, right    int
	}{
		{80, 3, 5, 46, 32},
		{80, 1, 2, 39, 39},
		{80, 3, 4, 58, 20},
		{60, 1, 2, 29, 29},
		{61, 3, 4, 44, 15},
		{100, 1, 2, 49, 49},
		{45, 1, 2, 21, 22},
	} {
		left, right, ok := columnWidthsRatio(leg.body, columnGap, leg.num, leg.den)
		if !ok {
			t.Fatalf("the %d-cell body did not split at %d/%d, want two cells", leg.body, leg.num, leg.den)
		}
		if spent := left + ansi.StringWidth(columnGap) + right; spent != leg.body {
			t.Errorf("the %d-cell body at %d/%d spends %d cells (%d + %d + %d), want the body exactly",
				leg.body, leg.num, leg.den, spent, left, len(columnGap), right)
		}
		if left != leg.left || right != leg.right {
			t.Errorf("the %d-cell body at %d/%d splits %d/%d, want %d/%d",
				leg.body, leg.num, leg.den, left, right, leg.left, leg.right)
		}
		if want := (leg.body - ansi.StringWidth(columnGap)) * leg.num / leg.den; left != want {
			t.Errorf("the %d-cell body at %d/%d left cell is %d, want the floored share %d",
				leg.body, leg.num, leg.den, left, want)
		}
	}

	// The n-column arm carries the band's ratio through: two columns keep the
	// ratio they are given, three or more keep their equal split.
	for _, leg := range []struct {
		n, num, den int
		want        []int
	}{
		{2, 3, 5, []int{46, 32}},
		{2, 1, 2, []int{39, 39}},
	} {
		got, ok := columnWidthsN(80, columnGap, leg.n, leg.num, leg.den)
		if !ok {
			t.Fatalf("the 80-cell body did not split into %d columns at %d/%d", leg.n, leg.num, leg.den)
		}
		if len(got) != len(leg.want) || got[0] != leg.want[0] || got[1] != leg.want[1] {
			t.Errorf("the 80-cell body splits %v into %d columns at %d/%d, want %v",
				got, leg.n, leg.num, leg.den, leg.want)
		}
	}

	// The degenerate ratios and the no-free-cells bodies answer false rather than
	// a zero cell or a division by zero: the guard is checked before the share is
	// computed, so a page that declares a ratio wrongly stacks instead of panicking.
	for _, leg := range []struct {
		body, num, den int
	}{
		{80, 0, 2},
		{80, 1, 0},
		{80, -1, 2},
		{80, 1, -2},
		{2, 1, 2}, // the body leaves nothing beside the two-cell gap
		{1, 3, 5},
	} {
		if left, right, ok := columnWidthsRatio(leg.body, columnGap, leg.num, leg.den); ok {
			t.Errorf("the %d-cell body at %d/%d split into %d/%d, want the stacked path",
				leg.body, leg.num, leg.den, left, right)
		}
		if widths, ok := columnWidthsN(leg.body, columnGap, 2, leg.num, leg.den); ok {
			t.Errorf("the %d-cell body at %d/%d split into %v through the n-column arm, want the stacked path",
				leg.body, leg.num, leg.den, widths)
		}
	}
}
