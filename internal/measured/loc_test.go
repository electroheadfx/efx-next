package measured

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// locTestClock is the fixed seed time for the fixture repository's commits
// (2026-01-01T00:00:00Z). Every helper invocation advances it by one second,
// so commit dates are ordered without a test having to resolve a timestamp tie.
const locTestClock = 1767225600

// locRepo is a scratch repository the counting contract is measured against.
//
// It is a real repository rather than a double of the two traversals, because
// the whole contract is about reading a real commit's real blobs: a double
// would agree with whatever the walk believed it was reading, which is the one
// thing this test cannot check for itself.
type locRepo struct {
	t     *testing.T
	dir   string
	home  string
	clock int64
}

// newLocRepo creates an empty repository on branch `main`, with a HOME of its
// own so the machine's git configuration cannot reach it.
func newLocRepo(t *testing.T) *locRepo {
	t.Helper()
	r := &locRepo{t: t, dir: t.TempDir(), home: t.TempDir(), clock: locTestClock}
	r.git("init", "-q", "-b", "main")
	return r
}

// git runs one git command in the fixture with a fixed identity and an
// advancing clock, and fails the test if it exits non-zero.
func (r *locRepo) git(args ...string) string {
	r.t.Helper()
	r.clock++
	date := time.Unix(r.clock, 0).UTC().Format(time.RFC3339)
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(),
		"HOME="+r.home,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test Author",
		"GIT_AUTHOR_EMAIL=author@example.com",
		"GIT_COMMITTER_NAME=Test Committer",
		"GIT_COMMITTER_EMAIL=committer@example.com",
		"GIT_AUTHOR_DATE="+date,
		"GIT_COMMITTER_DATE="+date,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

// write puts a file in the work tree, creating its parents.
func (r *locRepo) write(rel, content string) {
	r.t.Helper()
	path := filepath.Join(r.dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		r.t.Fatalf("write %s: %v", rel, err)
	}
}

// commit stages everything in the work tree and commits it.
func (r *locRepo) commit(msg string) {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-qm", msg)
}

// head is the fixture's current commit id.
func (r *locRepo) head() string {
	r.t.Helper()
	return strings.TrimSpace(r.git("rev-parse", "HEAD"))
}

// locAt measures the fixture's HEAD with no configuration, and fails the test
// if the walk could not be completed at all.
func locAt(t *testing.T, r *locRepo) LOCResult {
	t.Helper()
	res, err := Loc(context.Background(), r.dir, r.head(), Config{})
	if err != nil {
		t.Fatalf("Loc: %v", err)
	}
	return res
}

// locAtWith measures the fixture's HEAD under a configuration, and fails the
// test if the walk could not be completed at all.
//
// It is a sibling of locAt rather than a parameter on it: every other case in
// this file measures the zero configuration, and threading a configuration
// through locAt would touch all of them to serve the few that need one.
func locAtWith(t *testing.T, r *locRepo, cfg Config) LOCResult {
	t.Helper()
	res, err := Loc(context.Background(), r.dir, r.head(), cfg)
	if err != nil {
		t.Fatalf("Loc: %v", err)
	}
	return res
}

// baselineGo is the fixture's source file, small enough that its three figures
// are counted by hand here rather than taken from a run of the code under test.
// A fixture whose expected counts came from the implementation would agree with
// the implementation whatever it did.
//
// Its shape, line by line:
//
//	1  // Package sample is the fixture's only source file.    comment
//	2  package sample                                           code
//	3                                                           blank
//	4  // Add returns the sum of a and b.                       comment
//	5  func Add(a, b int) int {                                 code
//	6  \treturn a + b                                           code
//	7  }                                                        code
//
// Two comments, one blank, four code.
const baselineGo = "// Package sample is the fixture's only source file.\n" +
	"package sample\n" +
	"\n" +
	"// Add returns the sum of a and b.\n" +
	"func Add(a, b int) int {\n" +
	"\treturn a + b\n" +
	"}\n"

// baselineFigures is baselineGo's hand count, as the fixture's whole tree
// yields it: one file, and the numbers above.
var baselineFigures = figures{Code: 4, Comment: 2, Blank: 1, Files: 1}

// figures is LOCResult's counted part, compared as one value so that a failure
// prints all four numbers rather than only the first that differed.
type figures struct {
	Code    int
	Comment int
	Blank   int
	Files   int
}

func (res LOCResult) totals() figures {
	return figures{Code: res.Code, Comment: res.Comment, Blank: res.Blank, Files: res.Files}
}

// TestLocExclusions walks the four classes of exclusion into one repository,
// one commit at a time, and asserts after every step.
//
// Asserting at each step rather than once at the end is what makes a failure
// say which rule broke: the three figures are the same at every step, so a
// single comparison at the end could only report that something, somewhere,
// had changed them.
func TestLocExclusions(t *testing.T) {
	r := newLocRepo(t)

	t.Run("a tree of ordinary source files counts exactly", func(t *testing.T) {
		r.write("sample.go", baselineGo)
		r.commit("the baseline")

		res := locAt(t, r)
		if got := res.totals(); got != baselineFigures {
			t.Errorf("totals = %+v, want %+v", got, baselineFigures)
		}
		if res.Commit != r.head() {
			t.Errorf("Commit = %q, want the measured commit %q", res.Commit, r.head())
		}
		if res.MeasuredAt.IsZero() {
			t.Error("MeasuredAt is the zero time: the result carries no instant to date the figure by")
		}
		for name, n := range map[string]int{
			"Excluded": len(res.Excluded), "Unresolved": len(res.Unresolved),
			"Failed": len(res.Failed), "Partial": len(res.Partial),
		} {
			if n != 0 {
				t.Errorf("%s holds %d entries, want none: %+v", name, n, res)
			}
		}
	})

	t.Run("a vendored tree is excluded at any depth, and the figure does not move", func(t *testing.T) {
		r.write("vendor/dep/dep.go", "package dep\n\n// Dep does nothing.\nfunc Dep() {}\n")
		r.write("a/b/vendor/nested/nested.go", "package nested\n\nvar X = 1\n")
		r.commit("vendor a dependency")

		res := locAt(t, r)
		if got := res.totals(); got != baselineFigures {
			t.Errorf("totals = %+v, want %+v: the vendored files moved the figure", got, baselineFigures)
		}
		want := []Exclusion{
			{Path: "a/b/vendor/nested/nested.go", Rule: "vendor/"},
			{Path: "vendor/dep/dep.go", Rule: "vendor/"},
		}
		if !reflect.DeepEqual(res.Excluded, want) {
			t.Errorf("Excluded = %+v, want %+v", res.Excluded, want)
		}
	})

	t.Run("a minified file and a generated file are excluded, each by its own rule", func(t *testing.T) {
		r.write("web/app.min.js", "function a(){return 1}\n")
		r.write("internal/gen/zz_generated.go", "// Code generated by stringer -type=Kind. DO NOT EDIT.\n\npackage gen\n\nvar Y = 2\n")
		r.commit("a minified bundle and a generated file")

		res := locAt(t, r)
		if got := res.totals(); got != baselineFigures {
			t.Errorf("totals = %+v, want %+v: the minified or generated file moved the figure", got, baselineFigures)
		}
		want := []Exclusion{
			{Path: "a/b/vendor/nested/nested.go", Rule: "vendor/"},
			{Path: "internal/gen/zz_generated.go", Rule: RuleGeneratedCode},
			{Path: "vendor/dep/dep.go", Rule: "vendor/"},
			{Path: "web/app.min.js", Rule: "*.min.js"},
		}
		if !reflect.DeepEqual(res.Excluded, want) {
			t.Errorf("Excluded = %+v, want %+v", res.Excluded, want)
		}
	})

	t.Run("a file of no resolvable language is named, not counted as zero", func(t *testing.T) {
		r.write("NOTES.qqzz", "This file is of no language the counter knows.\n")
		r.commit("a file whose language nothing resolves")

		res := locAt(t, r)
		if got := res.totals(); got != baselineFigures {
			t.Errorf("totals = %+v, want %+v: the unresolvable file moved the figure", got, baselineFigures)
		}
		if want := []string{"NOTES.qqzz"}; !reflect.DeepEqual(res.Unresolved, want) {
			t.Errorf("Unresolved = %q, want %q", res.Unresolved, want)
		}
		// The file is unresolved, not excluded: it was read perfectly well and
		// there is simply no rule for counting it. Reporting it in the wrong
		// list would tell the user a rule kept it out, which is a different
		// story with a different remedy.
		for _, e := range res.Excluded {
			if e.Path == "NOTES.qqzz" {
				t.Errorf("NOTES.qqzz is listed as excluded by %q; it was admitted and its language could not be resolved", e.Rule)
			}
		}
	})

	t.Run("a file the user's own entry names is left out of the figure, and the figure does not move", func(t *testing.T) {
		// The .gen.go file is a Go file like any other: nothing but the
		// configured entry keeps it out, so if the entry reached the chain and
		// died before the walk, these totals grow.
		r.write("internal/api/x.gen.go", "package api\n\nvar Z = 3\n")
		r.commit("a file the user's own entry names")

		cfg := Config{Exclude: []string{"*.gen.go"}}
		res := locAtWith(t, r, cfg)
		if got := res.totals(); got != baselineFigures {
			t.Errorf("totals = %+v, want %+v: the file the configured entry names was counted", got, baselineFigures)
		}
		want := []Exclusion{
			{Path: "a/b/vendor/nested/nested.go", Rule: "vendor/"},
			{Path: "internal/api/x.gen.go", Rule: "*.gen.go"},
			{Path: "internal/gen/zz_generated.go", Rule: RuleGeneratedCode},
			{Path: "vendor/dep/dep.go", Rule: "vendor/"},
			{Path: "web/app.min.js", Rule: "*.min.js"},
		}
		if !reflect.DeepEqual(res.Excluded, want) {
			t.Errorf("Excluded = %+v, want %+v", res.Excluded, want)
		}

		// And the walk stays a function of the commit: a second run over the
		// same commit, under the same entry, yields the same lists in the same
		// order — the property the caller's cache is built on.
		again := locAtWith(t, r, cfg)
		res.MeasuredAt, again.MeasuredAt = time.Time{}, time.Time{}
		if !reflect.DeepEqual(res, again) {
			t.Errorf("two runs of the configured walk disagree:\nfirst  = %+v\nsecond = %+v", res, again)
		}
	})

	t.Run("an entry that names nothing in the tree excludes nothing and raises nothing", func(t *testing.T) {
		// An entry is a description of a file, not a claim that the file
		// exists: one that matches nothing here is not an error, it is not a
		// rule the figure reports, and it moves no number (A-05-25).
		r := newLocRepo(t)
		r.write("sample.go", baselineGo)
		r.commit("a tree no configured entry names")

		res := locAtWith(t, r, Config{Exclude: []string{"nonexistent.go", "missing/deep.go", "*.zig"}})
		if got := res.totals(); got != baselineFigures {
			t.Errorf("totals = %+v, want %+v: an entry naming nothing moved the figure", got, baselineFigures)
		}
		if len(res.Excluded) != 0 {
			t.Errorf("Excluded = %+v, want none: no entry names the one file in this tree", res.Excluded)
		}
	})

	t.Run("a file the counter cannot scan in full is reported rather than counted short", func(t *testing.T) {
		r := newLocRepo(t)
		r.write("sample.go", baselineGo)
		// One line far past the counter's one-megabyte scanner cap: its scanner
		// stops there, reports no error, and hands back whatever it managed to
		// classify. Neither figure it would report is the file's, so the file
		// must appear in no total at all.
		r.write("huge.go", "package huge\n\nvar blob = \""+strings.Repeat("a", 2<<20)+"\"\n")
		r.commit("a line past the scanner cap")

		res := locAt(t, r)
		if got := res.totals(); got != baselineFigures {
			t.Errorf("totals = %+v, want %+v: a partially scanned file contributed to the figure", got, baselineFigures)
		}
		if want := []string{"huge.go"}; !reflect.DeepEqual(res.Partial, want) {
			t.Errorf("Partial = %q, want %q", res.Partial, want)
		}
	})

	t.Run("a repository of nothing but excluded files returns zeroes that say why", func(t *testing.T) {
		r := newLocRepo(t)
		r.write("vendor/dep.go", "package dep\n\nfunc Dep() {}\n")
		r.write("web/app.min.js", "function a(){}\n")
		r.commit("nothing the chain admits")

		res := locAt(t, r)
		if got := (figures{}); res.totals() != got {
			t.Errorf("totals = %+v, want %+v", res.totals(), got)
		}
		want := []Exclusion{
			{Path: "vendor/dep.go", Rule: "vendor/"},
			{Path: "web/app.min.js", Rule: "*.min.js"},
		}
		if !reflect.DeepEqual(res.Excluded, want) {
			t.Errorf("Excluded = %+v, want %+v: a zero figure with no rules behind it is not an explanation", res.Excluded, want)
		}
		// Nothing was read, so there is nothing else to report: a rule that
		// decided before any blob was needed leaves no room for a failure.
		if len(res.Unresolved) != 0 || len(res.Failed) != 0 || len(res.Partial) != 0 {
			t.Errorf("the walk read a file it had already excluded: %+v", res)
		}
	})
}

// TestLocREADMEExample walks the configuration the README tells a user to write
// — its own `exclude:` line, loaded from a real file the way a user's would be —
// into a real commit, and asserts the outcome the README describes.
//
// It is a sibling of TestExcludeRulesAreStated (exclude_test.go): that test
// pins the built-in rules against the decisions the chain makes with them, and
// this one pins the documented example against the figure it produces.
//
// What it proves: the line the README shows is a line the loader accepts and a
// rule the walk applies, from the file a user writes to the number they read.
// What it does not prove: that the configured entry did the work. The `.pb.go`
// file would be left out by the built-in `*.pb.go` suffix rule with no
// configuration at all — the built-in rules run first, so on that path the two
// rules are indistinguishable. The claim that a configured file-shaped entry is
// honoured rests on TestExcludeChain's `.gen.go` case and on the configured step
// above, where the tail is deliberately one no built-in carries. Documentation
// verified and documentation that merely agrees with itself are different
// things, and this comment is the difference.
func TestLocREADMEExample(t *testing.T) {
	r := newLocRepo(t)
	r.write("sample.go", baselineGo)
	r.write("vendor/dep/dep.go", "package dep\n\n// Dep does nothing.\nfunc Dep() {}\n")
	r.write("api/service.pb.go", "package api\n\n// Service is generated.\nvar Service = 1\n")
	r.commit("a vendored file and a protobuf file")

	// The README's line, written to a real file and loaded through the entry
	// point a user's configuration takes. It is written after the commit so the
	// walk measures exactly the files above, and the configuration is not
	// itself a path in the measured tree.
	r.write(ConfigFileName, "exclude: [\"vendor/\", \"*.pb.go\"]\n")
	cfg, err := Load(r.dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if want := []string{"vendor/", "*.pb.go"}; !reflect.DeepEqual(cfg.Exclude, want) {
		t.Fatalf("Exclude = %q, want the README's own line %q", cfg.Exclude, want)
	}

	res := locAtWith(t, r, cfg)
	if got := res.totals(); got != baselineFigures {
		t.Errorf("totals = %+v, want %+v: a path the documented example names was counted", got, baselineFigures)
	}
	want := []Exclusion{
		{Path: "api/service.pb.go", Rule: "*.pb.go"},
		{Path: "vendor/dep/dep.go", Rule: "vendor/"},
	}
	if !reflect.DeepEqual(res.Excluded, want) {
		t.Errorf("Excluded = %+v, want %+v", res.Excluded, want)
	}
}

// TestLocDeterminism pins the property that makes a cache of this figure
// legitimate rather than merely fast: the result is a function of the commit.
//
// Two things follow from it and both are asserted here. An uncommitted edit
// cannot move the figure, because the blobs come from the commit and not from
// the work tree (D-14). And two runs over one commit produce the same result
// down to the order of every list, because a caller that caches a result which
// varies between identical runs has cached a source of wrongness.
func TestLocDeterminism(t *testing.T) {
	r := newLocRepo(t)
	r.write("sample.go", baselineGo)
	r.write("vendor/dep.go", "package dep\n\nfunc Dep() {}\n")
	r.write("web/app.min.js", "function a(){}\n")
	r.write("NOTES.qqzz", "of no known language\n")
	r.write("docs/notes.md", "# Notes\n\nSome prose.\n")
	r.commit("a tree with one file of every kind in it")
	commit := r.head()

	t.Run("an uncommitted edit to a counted file leaves every figure where it was", func(t *testing.T) {
		before := locAt(t, r)

		r.write("sample.go", "package sample\n\n// rewritten in the editor, never staged\nvar Rewritten = true\n")
		r.write("untracked.go", "package sample\n\nvar Untracked = true\n")

		after := locAt(t, r)
		if got, want := after.totals(), before.totals(); got != want {
			t.Errorf("totals after an uncommitted edit = %+v, want %+v: the walk is reading the work tree, not the commit", got, want)
		}
		if !reflect.DeepEqual(after.Excluded, before.Excluded) {
			t.Errorf("Excluded changed after an uncommitted edit: %+v, then %+v", before.Excluded, after.Excluded)
		}
		if after.Commit != commit {
			t.Errorf("Commit = %q, want %q", after.Commit, commit)
		}
	})

	t.Run("two runs over the same commit produce the same result, every list in order", func(t *testing.T) {
		first := locAt(t, r)
		second := locAt(t, r)

		// MeasuredAt is the one field that must differ: it is the instant of
		// the run, not a property of the commit, and comparing it would only
		// assert that time passes.
		first.MeasuredAt, second.MeasuredAt = time.Time{}, time.Time{}
		if !reflect.DeepEqual(first, second) {
			t.Errorf("two runs over %s disagree:\nfirst  = %+v\nsecond = %+v", commit, first, second)
		}
	})
}

// TestLocFailures pins the one outcome a repository can produce that is neither
// a rule nor a resolution: a path the commit's tree lists whose contents are not
// there to read.
//
// The state is built by deleting the object a committed tree names, which is
// what a shallow or partly fetched clone leaves behind. It is asserted rather
// than assumed because an unreadable file has to be visible: silently counting
// it as nothing would make the figure short with no way for a reader to know.
func TestLocFailures(t *testing.T) {
	r := newLocRepo(t)
	r.write("sample.go", baselineGo)
	r.write("gone.go", "package gone\n\nvar G = 1\n")
	r.commit("a file whose object will be removed")

	unreadable := strings.TrimSpace(r.git("rev-parse", "HEAD:gone.go"))
	// The tree still names the path; the object behind it is gone. Removing the
	// loose object is enough — the fixture wrote no pack.
	if err := os.Remove(filepath.Join(r.dir, ".git", "objects", unreadable[:2], unreadable[2:])); err != nil {
		t.Fatalf("remove the blob's object: %v", err)
	}

	res := locAt(t, r)
	if got := res.totals(); got != baselineFigures {
		t.Errorf("totals = %+v, want %+v: an unreadable file must not be counted, not even as zero", got, baselineFigures)
	}
	want := []Failure{{Path: "gone.go", Reason: ReasonObjectMissing}}
	if !reflect.DeepEqual(res.Failed, want) {
		t.Errorf("Failed = %+v, want %+v", res.Failed, want)
	}
}
