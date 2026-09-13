package tui

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/render"
)

// raccordWindow is the D-01 fixture: three commits where only the middle one
// carries raccord lines, so commit 1 and commit 2 are two rows apart. A cursor
// derived from any row index would land on a raccord line between them.
func raccordWindow() log.Window {
	return log.Window{
		Commits: []log.Commit{
			{
				Hash:        "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				ShortHash:   "aaa1111",
				Subject:     "merge: wire the follower into the event loop",
				AuthorName:  "Laurent Marques",
				AuthorDate:  at(-2 * time.Hour),
				GraphPrefix: "*   ",
			},
			{
				Hash:        "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
				ShortHash:   "bbb2222",
				Subject:     "feat: fold the two index spaces",
				AuthorName:  "Laurent Marques",
				AuthorDate:  at(-26 * time.Hour),
				GraphPrefix: "| * ",
				Raccord:     []string{"|\\", "| * "},
			},
			{
				Hash:        "cccccccccccccccccccccccccccccccccccccccc",
				ShortHash:   "ccc3333",
				Subject:     "chore: initial commit",
				AuthorName:  "Laurent Marques",
				AuthorDate:  at(-40 * 24 * time.Hour),
				GraphPrefix: "* ",
			},
		},
	}
}

// raccordLabels is the caller-supplied age labels for raccordWindow's commits,
// in the same relative-label form the model computes.
var raccordLabels = []string{"2 hours ago", "1 day ago", "1 month ago"}

// TestBuildRows pins the row model's shape: one row per commit plus one row per
// raccord line, in order, with the commit index recorded on the commit rows.
func TestBuildRows(t *testing.T) {
	plain := render.Profile{}

	t.Run("one row per commit plus one per raccord", func(t *testing.T) {
		rs := buildRows(raccordWindow(), plain, raccordLabels)
		if got, want := len(rs.rows), 5; got != want {
			t.Fatalf("row count = %d, want %d", got, want)
		}
		wantKinds := []rowKind{rowCommit, rowCommit, rowRaccord, rowRaccord, rowCommit}
		wantIdx := []int{0, 1, -1, -1, 2}
		for j, r := range rs.rows {
			if r.kind != wantKinds[j] {
				t.Fatalf("row %d kind = %d, want %d", j, r.kind, wantKinds[j])
			}
			if r.commitIdx != wantIdx[j] {
				t.Fatalf("row %d commitIdx = %d, want %d", j, r.commitIdx, wantIdx[j])
			}
		}
	})

	t.Run("commit rows carry the assembled text", func(t *testing.T) {
		rs := buildRows(raccordWindow(), plain, raccordLabels)
		want := "*   aaa1111 - (2 hours ago) merge: wire the follower into the event loop - Laurent Marques"
		if got := rs.rows[0].text; got != want {
			t.Fatalf("row 0 text = %q, want %q", got, want)
		}
		if got, want := rs.rows[4].text, "* ccc3333 - (1 month ago) chore: initial commit - Laurent Marques"; got != want {
			t.Fatalf("row 4 text = %q, want %q", got, want)
		}
	})

	t.Run("raccord rows render the continuation line verbatim", func(t *testing.T) {
		rs := buildRows(raccordWindow(), plain, raccordLabels)
		if got, want := rs.rows[2].text, "|\\"; got != want {
			t.Fatalf("raccord row = %q, want %q", got, want)
		}
		if got, want := rs.rows[3].text, "| * "; got != want {
			t.Fatalf("raccord row = %q, want %q", got, want)
		}
	})

	t.Run("refs are rendered when present", func(t *testing.T) {
		win := raccordWindow()
		win.Commits[0].Refs = []string{"HEAD -> main", "origin/main"}
		rs := buildRows(win, plain, raccordLabels)
		if !strings.Contains(rs.rows[0].text, " (HEAD -> main, origin/main)") {
			t.Fatalf("refs missing from the commit row: %q", rs.rows[0].text)
		}
		// A commit without refs carries no decoration suffix at all.
		if strings.Contains(rs.rows[4].text, "()") {
			t.Fatalf("an undecorated commit rendered an empty refs suffix: %q", rs.rows[4].text)
		}
	})

	t.Run("an unparseable label renders (?)", func(t *testing.T) {
		rs := buildRows(raccordWindow(), plain, []string{"", "1 day ago", "1 month ago"})
		if !strings.Contains(rs.rows[0].text, "(?)") {
			t.Fatalf("a missing label must render (?) and never (): %q", rs.rows[0].text)
		}
	})

	t.Run("fewer labels than commits is not a panic", func(t *testing.T) {
		rs := buildRows(raccordWindow(), plain, nil)
		if !strings.Contains(rs.rows[0].text, "(?)") {
			t.Fatalf("a label-less build must render (?): %q", rs.rows[0].text)
		}
	})

	t.Run("a leading commit with raccords is still the first row", func(t *testing.T) {
		win := raccordWindow()
		win.Commits[0].Raccord = []string{"|\\", "|/", "| "}
		rs := buildRows(win, plain, raccordLabels)
		if rs.rows[0].kind != rowCommit {
			t.Fatalf("row 0 kind = %d, want rowCommit", rs.rows[0].kind)
		}
		if got, want := len(rs.rows), 8; got != want {
			t.Fatalf("row count = %d, want %d", got, want)
		}
	})

	t.Run("a trailing commit with raccords makes rows exceed commits", func(t *testing.T) {
		win := raccordWindow()
		win.Commits[2].Raccord = []string{"|/"}
		rs := buildRows(win, plain, raccordLabels)
		if rs.commits() != 3 {
			t.Fatalf("commits() = %d, want 3", rs.commits())
		}
		if got, want := len(rs.rows), 6; got != want {
			t.Fatalf("row count = %d, want %d", got, want)
		}
	})

	t.Run("an empty window has no rows", func(t *testing.T) {
		rs := buildRows(log.Window{Commits: []log.Commit{}}, plain, nil)
		if got := len(rs.rows); got != 0 {
			t.Fatalf("row count = %d, want 0", got)
		}
		if rs.commits() != 0 {
			t.Fatalf("commits() = %d, want 0", rs.commits())
		}
	})

	t.Run("hostile fields render inert", func(t *testing.T) {
		// The same fixture shape internal/render/text_test.go uses: a subject
		// carrying ESC, BEL, NEL, an SGR body and a tab. Sanitization happens at
		// the parse boundary, so the row builder can only ever see the sanitized
		// form; this asserts that no control rune reaches the rendered row.
		token := "0123456789abcdef"
		hostile := "evil \x1b[31mred\x1b[0m \x07bell nel 31m\tend"
		fields := []string{
			"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			"aaaaaaa",
			"",
			"",
			hostile,
			hostile,
			"evil@example.com",
			at(-time.Hour),
			at(-time.Hour),
		}
		parsed := log.ParseWindow([]string{"* " + token + strings.Join(fields, "\x1f")}, token)
		if len(parsed.Commits) != 1 {
			t.Fatalf("ParseWindow produced %d commits, want 1", len(parsed.Commits))
		}
		rs := buildRows(parsed, plain, []string{"1 hour ago"})
		for _, r := range rs.rows[0].text {
			if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
				t.Fatalf("control rune %#U survived into the rendered row: %q", r, rs.rows[0].text)
			}
		}
		if !strings.Contains(rs.rows[0].text, "evil [31mred[0m bell nel 31m end") {
			t.Fatalf("sanitized fields did not render as inert text: %q", rs.rows[0].text)
		}
	})

	t.Run("styling follows the profile", func(t *testing.T) {
		flat := buildRows(raccordWindow(), plain, raccordLabels)
		if strings.ContainsRune(flat.rows[0].text, '\x1b') {
			t.Fatalf("colour is disabled but the row carries an ESC byte: %q", flat.rows[0].text)
		}
		coloured := buildRows(raccordWindow(), render.Profile{Enabled: true}, raccordLabels)
		if got := stripSGR(coloured.rows[0].text); got != flat.rows[0].text {
			t.Fatalf("stripping SGR changed the logical content:\n got %q\nwant %q", got, flat.rows[0].text)
		}
		if !strings.ContainsRune(coloured.rows[2].text, '\x1b') {
			t.Fatalf("a raccord row must carry the dim style when colour is on: %q", coloured.rows[2].text)
		}
	})
}

// TestRowMapping pins the two index spaces: both directions agree, and every
// raccord row reports no commit.
func TestRowMapping(t *testing.T) {
	rs := buildRows(raccordWindow(), render.Profile{}, raccordLabels)

	t.Run("rowForCommit", func(t *testing.T) {
		cases := []struct {
			commit int
			want   int
		}{
			{0, 0},
			{1, 1},
			{2, 4},
			{-1, -1},
			{3, -1},
		}
		for _, tc := range cases {
			if got := rs.rowForCommit(tc.commit); got != tc.want {
				t.Fatalf("rowForCommit(%d) = %d, want %d", tc.commit, got, tc.want)
			}
		}
	})

	t.Run("commitAtRow", func(t *testing.T) {
		cases := []struct {
			row       int
			wantIdx   int
			wantFound bool
		}{
			{0, 0, true},
			{1, 1, true},
			{2, 0, false},
			{3, 0, false},
			{4, 2, true},
			{-1, 0, false},
			{5, 0, false},
		}
		for _, tc := range cases {
			idx, ok := rs.commitAtRow(tc.row)
			if ok != tc.wantFound || (ok && idx != tc.wantIdx) {
				t.Fatalf("commitAtRow(%d) = (%d, %v), want (%d, %v)", tc.row, idx, ok, tc.wantIdx, tc.wantFound)
			}
		}
	})

	t.Run("every raccord row is unselectable", func(t *testing.T) {
		for j, r := range rs.rows {
			_, ok := rs.commitAtRow(j)
			if want := r.kind == rowCommit; ok != want {
				t.Fatalf("row %d selectable = %v, want %v", j, ok, want)
			}
		}
	})

	t.Run("mapping is total on an empty set", func(t *testing.T) {
		empty := buildRows(log.Window{Commits: []log.Commit{}}, render.Profile{}, nil)
		if got := empty.rowForCommit(0); got != -1 {
			t.Fatalf("rowForCommit(0) on an empty set = %d, want -1", got)
		}
		if _, ok := empty.commitAtRow(0); ok {
			t.Fatal("commitAtRow(0) on an empty set reported a commit")
		}
	})
}

// TestMoveCursor is LOG-04's core assertion: one step crosses any number of
// raccord rows, and the result is always a valid commit index.
func TestMoveCursor(t *testing.T) {
	rs := buildRows(raccordWindow(), render.Profile{}, raccordLabels)
	n := rs.commits()

	t.Run("one step down crosses two raccord rows", func(t *testing.T) {
		next := rs.moveCursor(1, +1, n)
		if next != 2 {
			t.Fatalf("moveCursor(1, +1, 3) = %d, want 2", next)
		}
		// The landed row is commit 2's row, two rows below the next commit row
		// in index terms — which is the whole point of the commit cursor.
		if got := rs.rowForCommit(next); got != 4 {
			t.Fatalf("rowForCommit(moveCursor(1, +1, 3)) = %d, want 4", got)
		}
	})

	t.Run("one step up crosses them back", func(t *testing.T) {
		if got := rs.moveCursor(2, -1, n); got != 1 {
			t.Fatalf("moveCursor(2, -1, 3) = %d, want 1", got)
		}
	})

	t.Run("clamps at both ends", func(t *testing.T) {
		cases := []struct {
			cur, delta, want int
		}{
			{0, -1, 0},
			{0, -10, 0},
			{2, +1, 2},
			{2, +10, 2},
			{1, +1, 2},
			{1, -1, 0},
			{-5, +1, 0},
			{99, -1, 2},
			{0, 0, 0},
			{2, 0, 2},
		}
		for _, tc := range cases {
			if got := rs.moveCursor(tc.cur, tc.delta, n); got != tc.want {
				t.Fatalf("moveCursor(%d, %d, %d) = %d, want %d", tc.cur, tc.delta, n, got, tc.want)
			}
		}
	})

	t.Run("an empty set stays at zero", func(t *testing.T) {
		empty := buildRows(log.Window{Commits: []log.Commit{}}, render.Profile{}, nil)
		for _, delta := range []int{-1, 0, 1, 10} {
			if got := empty.moveCursor(0, delta, empty.commits()); got != 0 {
				t.Fatalf("moveCursor(0, %d, 0) = %d, want 0", delta, got)
			}
		}
	})

	t.Run("clampCommit is total", func(t *testing.T) {
		cases := []struct {
			i, commits, want int
		}{
			{-1, 3, 0},
			{0, 3, 0},
			{2, 3, 2},
			{3, 3, 2},
			{5, 0, 0},
			{0, 0, 0},
		}
		for _, tc := range cases {
			if got := rs.clampCommit(tc.i, tc.commits); got != tc.want {
				t.Fatalf("clampCommit(%d, %d) = %d, want %d", tc.i, tc.commits, got, tc.want)
			}
		}
	})
}

// TestPageSize pins the commit-aware page: the band counts commit rows only, so
// three raccord rows on screen do not shorten a page.
func TestPageSize(t *testing.T) {
	rs := buildRows(raccordWindow(), render.Profile{}, raccordLabels)

	cases := []struct {
		name        string
		top, bottom int
		want        int
	}{
		{"the whole region", 0, 5, 3},
		{"a band holding only raccords", 2, 4, 0},
		{"a band holding one commit and a raccord", 3, 5, 1},
		{"a band starting at commit 1", 1, 5, 2},
		{"an empty band", 3, 3, 0},
		{"an inverted band", 4, 2, 0},
		{"past the last row", 0, 99, 3},
		{"a negative top", -3, 2, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rs.pageSize(0, tc.top, tc.bottom); got != tc.want {
				t.Fatalf("pageSize(0, %d, %d) = %d, want %d", tc.top, tc.bottom, got, tc.want)
			}
		})
	}
}

// TestRowSetEmpty pins the zero values: an empty window yields empty non-nil
// slices and no accessor panics (Slice's defensive house style).
func TestRowSetEmpty(t *testing.T) {
	rs := buildRows(log.Window{Commits: []log.Commit{}}, render.Profile{}, nil)

	if rs.rows == nil {
		t.Fatal("rows is nil; it must be a non-nil empty slice")
	}
	if rs.rowOfCommit == nil {
		t.Fatal("rowOfCommit is nil; it must be a non-nil empty slice")
	}
	if rs.commitOfRow == nil {
		t.Fatal("commitOfRow is nil; it must be a non-nil empty slice")
	}
	if len(rs.rows) != 0 || len(rs.rowOfCommit) != 0 || len(rs.commitOfRow) != 0 {
		t.Fatalf("an empty window produced rows=%d rowOfCommit=%d commitOfRow=%d, want 0/0/0",
			len(rs.rows), len(rs.rowOfCommit), len(rs.commitOfRow))
	}

	// Every accessor is total: hostile indices return zero values, not panics.
	for _, j := range []int{-1, 0, 1, 1 << 20} {
		if got := rs.rowForCommit(j); got != -1 {
			t.Fatalf("rowForCommit(%d) = %d, want -1", j, got)
		}
		if _, ok := rs.commitAtRow(j); ok {
			t.Fatalf("commitAtRow(%d) reported a commit", j)
		}
	}
	if got := rs.moveCursor(0, 1, 0); got != 0 {
		t.Fatalf("moveCursor on an empty set = %d, want 0", got)
	}
	if got := rs.pageSize(0, -1, 1<<20); got != 0 {
		t.Fatalf("pageSize on an empty set = %d, want 0", got)
	}
}

// TestRowModelImports guards the row model's purity: it must not import
// bubbletea (no message type may enter the row arithmetic) and must not import
// time (the labels are supplied by the caller, so no per-frame clock read is
// possible here). Asserted against the parsed imports, not the file's text.
func TestRowModelImports(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "row.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse row.go: %v", err)
	}
	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		switch {
		case path == "time":
			t.Fatal("row.go imports time; the row model must never read a clock")
		case strings.Contains(path, "bubbletea"):
			t.Fatalf("row.go imports %q; the row model must stay free of the tea runtime", path)
		}
	}
}
