package measured

import (
	"strings"
	"testing"
)

// chainCase is one file put to the chain: its repository-relative path, the
// head of its contents, and what the chain owes the user for it.
//
// head is a string rather than a []byte so a case reads as the file it is; the
// content stage takes bytes because that is what a blob read yields.
type chainCase struct {
	path string
	head string

	wantExcluded bool

	// wantRule is the rule the decision must name, for an excluded file. It is
	// asserted for every excluded case and not only for the interesting ones:
	// KPI-02's transparency promise is that an omission is explained, so an
	// exclusion with the wrong rule — or none — is a failure in its own right.
	wantRule string
}

// decide runs the chain the way the walk runs it: the path stage first, and the
// content stage only for a path the first stage admitted.
//
// The order is part of the contract, so this helper does not skip to Content
// for a path the path stage would have caught — a test that did would pass
// while the walk read a blob it never needed.
func decide(e *Excluder, c chainCase) Decision {
	if d := e.Path(c.path); d.Excluded {
		return d
	}
	return e.Content([]byte(c.head))
}

// runChain puts every case to the chain and reports what diverged.
func runChain(t *testing.T, e *Excluder, cases []chainCase) {
	t.Helper()
	for _, c := range cases {
		got := decide(e, c)
		switch {
		case got.Excluded != c.wantExcluded:
			t.Errorf("%s: excluded = %v (rule %q), want %v", c.path, got.Excluded, got.Rule, c.wantExcluded)
		case c.wantExcluded && got.Rule != c.wantRule:
			t.Errorf("%s: rule = %q, want %q", c.path, got.Rule, c.wantRule)
		case !c.wantExcluded && got.Rule != "":
			t.Errorf("%s: admitted but the decision carries rule %q; an admitted file has no rule to report", c.path, got.Rule)
		}
	}
}

// TestExcludeChain pins D-16's four exclusion classes and, more importantly,
// the files they must NOT catch.
//
// The positive cases pass under almost any implementation of these rules, so
// they are the cheap half of the contract. The near-misses — a directory whose
// name merely starts like a vendored one, a file that merely contains the word
// minified, a file that merely discusses the generated convention — are what
// makes the chain trustworthy, and each has its own named subtest so a failure
// names the false positive rather than a count.
func TestExcludeChain(t *testing.T) {
	builtIn := NewExcluder(Config{})

	t.Run("a vendored path is excluded at any depth, attributed to the directory rule", func(t *testing.T) {
		runChain(t, builtIn, []chainCase{
			{path: "vendor/x.go", wantExcluded: true, wantRule: "vendor/"},
			{path: "./vendor/x.go", wantExcluded: true, wantRule: "vendor/"},
			{path: "a/vendor/x.go", wantExcluded: true, wantRule: "vendor/"},
			{path: "a/b/vendor/deep/x.go", wantExcluded: true, wantRule: "vendor/"},
			{path: "node_modules/left-pad/index.js", wantExcluded: true, wantRule: "node_modules/"},
			{path: "third_party/zlib/zlib.go", wantExcluded: true, wantRule: "third_party/"},
			{path: "dist/bundle.js", wantExcluded: true, wantRule: "dist/"},
		})
	})

	t.Run("vendorish is not a vendor directory", func(t *testing.T) {
		// The rule matches a run of whole path components. A comparison that
		// looked at the beginning of the string would exclude every one of
		// these, and the figure they were counted into would be quietly short.
		runChain(t, builtIn, []chainCase{
			{path: "vendorish/x.go"},
			{path: "a/vendorish/x.go"},
			{path: "mynode_modules/x.go"},
			{path: "disturbed/x.go"},
			{path: "distribution/x.go"},
			// A file named like the directory is a file: the last component is
			// the file's own name, and only the components before it are
			// directories.
			{path: "vendor"},
			{path: "dist"},
		})
	})

	t.Run("a .js file that is not minified is admitted", func(t *testing.T) {
		runChain(t, builtIn, []chainCase{
			{path: "web/app.min.js", wantExcluded: true, wantRule: "*.min.js"},
			{path: "web/app.min.css", wantExcluded: true, wantRule: "*.min.css"},
			{path: "web/app.js"},
			{path: "web/minified.js"},
			{path: "web/min.js"},
			// The rule is the suffix D-16 names, matched case-sensitively and
			// no further: a source map beside a minified file is not itself
			// minified, and a file spelled in capitals is not the artifact the
			// rule is for.
			{path: "web/app.min.js.map"},
			{path: "web/app.MIN.JS"},
		})
	})

	t.Run("an ordinary .go file is not excluded by the protobuf suffix", func(t *testing.T) {
		runChain(t, builtIn, []chainCase{
			{path: "api/service.pb.go", wantExcluded: true, wantRule: "*.pb.go"},
			{path: "api/service.go"},
			{path: "api/pb.go"},
			{path: "api/service_pb.go"},
			{path: "api/service.pb.cc"},
		})
	})

	t.Run("a file whose leading content declares it generated is excluded by its contents", func(t *testing.T) {
		runChain(t, builtIn, []chainCase{
			{
				path:         "internal/api/zz_generated.go",
				head:         "// Code generated by stringer -type=Kind. DO NOT EDIT.\n\npackage api\n",
				wantExcluded: true,
				wantRule:     RuleGeneratedCode,
			},
			{
				path:         "web/types.ts",
				head:         "/* @generated by openapi-generator. Do not edit. */\nexport type Kind = string;\n",
				wantExcluded: true,
				wantRule:     RuleGeneratedAt,
			},
		})
	})

	t.Run("a marker mentioned in prose below the leading region does not exclude the file", func(t *testing.T) {
		// The chain inspects the head of a file, not the whole of it, because
		// these markers are a claim a generator makes in a file's opening
		// lines. A whole-file scan would exclude the tests that prove this
		// rule works — this one included — since they quote the markers.
		marker := "// Code generated by hand. DO NOT EDIT.\n"
		filler := strings.Repeat("// ordinary commentary\n", contentMarkerRegion/21+1)
		if len(filler) <= contentMarkerRegion {
			t.Fatalf("the fixture's filler is %d bytes, which does not push the marker past the %d-byte region", len(filler), contentMarkerRegion)
		}

		runChain(t, builtIn, []chainCase{
			{path: "internal/measured/prose.go", head: filler + marker + "package prose\n"},
			// And the conjunction itself: the tooling's marker needs both
			// phrases on one line, so a line carrying only the first — which is
			// how a file discusses the convention — decides nothing.
			{path: "internal/measured/discussion.go", head: "// Code generated output is what this comment describes.\npackage discussion\n"},
		})
	})

	t.Run("a configured entry excludes exactly what it names and nothing else", func(t *testing.T) {
		e := NewExcluder(Config{Exclude: []string{"spikes/", "tools/fixtures/"}})

		runChain(t, e, []chainCase{
			{path: "spikes/probe.go", wantExcluded: true, wantRule: "spikes/"},
			{path: "a/spikes/probe.go", wantExcluded: true, wantRule: "spikes/"},
			{path: "tools/fixtures/data.json", wantExcluded: true, wantRule: "tools/fixtures/"},
			{path: "x/tools/fixtures/data.json", wantExcluded: true, wantRule: "tools/fixtures/"},

			// The entry names a run of components, so a directory that is only
			// part of that run is not what it names.
			{path: "fixtures/data.json"},
			{path: "tools/data.json"},
			{path: "tools/fixtures"},
			{path: "spikes"},
			// Nor is a directory whose name merely starts the same way.
			{path: "spikes-old/probe.go"},
			{path: "other/x.go"},
		})
	})

	t.Run("a configured entry beginning with * leaves out files by their name, at any depth", func(t *testing.T) {
		// The tail is `.gen.go`, deliberately not `.pb.go`. The built-in
		// DefaultExcludeSuffixes carries `*.pb.go` and the built-in rules run
		// first, so on a path both rules match the two are indistinguishable —
		// a case written with it would pass whether or not this configured
		// entry worked at all. That masking is exactly how the defect this case
		// repairs survived 05-04: the built-in happened to spell the README's
		// own example, so `*.pb.go` looked like it worked while every other
		// file-shaped entry a user could write was inert.
		e := NewExcluder(Config{Exclude: []string{"*.gen.go"}})

		runChain(t, e, []chainCase{
			{path: "api/x.gen.go", wantExcluded: true, wantRule: "*.gen.go"},
			{path: "a/b/x.gen.go", wantExcluded: true, wantRule: "*.gen.go"},

			// The entry names a suffix, not a substring and not a stem: a file
			// that merely contains the tail is a file the user did not name.
			{path: "xgen.go"},
			{path: "x.gen.gold"},
		})
	})

	t.Run("a configured entry naming a file excludes exactly that file, and nothing beside it", func(t *testing.T) {
		// The admits and the rejects sit in one case so the boundary is read
		// rather than inferred. The entry names a bare filename, which is a
		// file under any directory; what it does NOT name is every name that
		// merely resembles it.
		e := NewExcluder(Config{Exclude: []string{"main.go"}})

		runChain(t, e, []chainCase{
			{path: "main.go", wantExcluded: true, wantRule: "main.go"},
			{path: "cmd/efx-next/main.go", wantExcluded: true, wantRule: "main.go"},

			// The name is compared whole and by bytes, exactly as the built-in
			// suffix rules compare theirs: not a prefix, not a stem, not a
			// tail, and not case-folded. `main.go.bak` is the near-miss a
			// suffix comparison would swallow, and `MAIN.GO` the one a
			// case-folding comparison would.
			{path: "main_test.go"},
			{path: "domain.go"},
			{path: "main.go.bak"},
			{path: "MAIN.GO"},
			{path: "cmd/main.go.bak"},
		})
	})

	t.Run("a path-qualified entry anchors its file under the directory it names", func(t *testing.T) {
		// The components before the last name the directory the file sits
		// under, and that run ends at the file's own directory. So `gen` is
		// named wherever it sits, and a deeper path is a different file.
		e := NewExcluder(Config{Exclude: []string{"gen/main.go"}})

		runChain(t, e, []chainCase{
			{path: "gen/main.go", wantExcluded: true, wantRule: "gen/main.go"},
			{path: "a/gen/main.go", wantExcluded: true, wantRule: "gen/main.go"},

			// The three ways to be beside the entry rather than inside it: a
			// file whose name the entry does not carry, a file under a deeper
			// directory than it names — where the run in the segments is still
			// found, which is why the file reading anchors instead of
			// searching — and a file merely ending the same way.
			{path: "other/main.go"},
			{path: "gen/deep/main.go"},
			{path: "gen/main.go.bak"},
		})
	})

	t.Run("a leading ./ is the root, not a directory component", func(t *testing.T) {
		// Both readings reduce through one split, so `./main.go` is `main.go`:
		// the file reading does not carry the `.` as a directory the file would
		// have to sit under, which no git tree could satisfy.
		e := NewExcluder(Config{Exclude: []string{"./main.go"}})

		runChain(t, e, []chainCase{
			{path: "main.go", wantExcluded: true, wantRule: "./main.go"},
			{path: "cmd/efx-next/main.go", wantExcluded: true, wantRule: "./main.go"},
			{path: "main_test.go"},
		})
	})

	t.Run("a configured entry is outranked by the built-in rule that also matches", func(t *testing.T) {
		// The chain's order is contractual, and this is where it is observable:
		// the configured `app.min.js` names the very file the built-in suffix
		// rule names, and the user's spelling never appears in the reported
		// rule — which is what "the built-in decides first" means to a reader.
		// The configured `vendor/` is the directory-shaped twin of the same
		// fact.
		e := NewExcluder(Config{Exclude: []string{"vendor/", "app.min.js", "probe.go"}})

		runChain(t, e, []chainCase{
			{path: "web/app.min.js", wantExcluded: true, wantRule: "*.min.js"},
			{path: "vendor/dep/dep.go", wantExcluded: true, wantRule: "vendor/"},

			// Ordering is not dropping: where no built-in fires, the user's own
			// entry is the rule that decides and the rule that is reported.
			{path: "spikes/probe.go", wantExcluded: true, wantRule: "probe.go"},
		})
	})

	t.Run("an entry naming nothing in the tree is silent and harmless", func(t *testing.T) {
		// A-05-25: an entry naming a file that is not there is a legitimate
		// entry — it describes a file that would be excluded if it existed —
		// so it excludes nothing, reports nothing and raises nothing.
		e := NewExcluder(Config{Exclude: []string{"nonexistent.go", "missing/deep.go", "*.zig"}})

		runChain(t, e, []chainCase{
			{path: "main.go"},
			{path: "cmd/efx-next/main.go"},
			{path: "README.md"},
		})
	})

	t.Run("a degenerate entry keeps no file reading, so nothing is silently left out", func(t *testing.T) {
		// `*` is the case that matters. A suffix match on the empty string
		// matches every basename there is, so an entry that is nothing but the
		// wildcard would leave the whole repository out of the figure — and the
		// figure would read zero under a rule that looked deliberate. `*` goes
		// on naming a directory literally called `*`, which no git tree has.
		bare := NewExcluder(Config{Exclude: []string{"*"}})
		runChain(t, bare, []chainCase{
			{path: "main.go"},
			{path: "cmd/efx-next/main.go"},
			{path: "README.md"},
		})

		// A trailing slash names a directory. Read as a file as well, the entry
		// would claim a file spelled like the directory — left out of the
		// figure under a rule that reads like the directory rule it is not.
		trailing := NewExcluder(Config{Exclude: []string{"spikes/"}})
		runChain(t, trailing, []chainCase{
			{path: "spikes/probe.go", wantExcluded: true, wantRule: "spikes/"},
			{path: "a/spikes/probe.go", wantExcluded: true, wantRule: "spikes/"},
			{path: "spikes"},
			{path: "a/spikes"},
		})
	})

	t.Run("an entry that names no path component is dropped rather than excluding everything", func(t *testing.T) {
		// An empty run of components is contained in every path, so keeping
		// such an entry would have the tool measure nothing at all. Dropping it
		// costs the user a rule that does nothing, which is the harmless
		// reading of a spelling nobody means.
		e := NewExcluder(Config{Exclude: []string{"", "/", "./", "."}})
		runChain(t, e, []chainCase{
			{path: "main.go"},
			{path: "a/b/c.go"},
		})
	})

	t.Run("the first rule to match is the one reported", func(t *testing.T) {
		e := NewExcluder(Config{Exclude: []string{"vendor/", "tool/fixtures/"}})

		runChain(t, e, []chainCase{
			// Vendored and minified: the directory rules run before the suffix
			// rules, so the more specific story is the one told.
			{path: "vendor/app.min.js", wantExcluded: true, wantRule: "vendor/"},

			// Vendored and self-declaring generated: the path stage decides
			// before the content stage, so no blob is read for this file.
			{
				path:         "vendor/zz_generated.go",
				head:         "// Code generated by stringer. DO NOT EDIT.\n",
				wantExcluded: true,
				wantRule:     "vendor/",
			},

			// Minified and configured: the built-in suffix rules run before the
			// user's entries.
			{path: "tool/fixtures/app.min.js", wantExcluded: true, wantRule: "*.min.js"},
		})
	})

	t.Run("a file no rule names is admitted", func(t *testing.T) {
		runChain(t, builtIn, []chainCase{
			{path: "cmd/efx-next/main.go"},
			{path: "README.md"},
			{path: "internal/measured/loc.go"},
			{path: "go.mod"},
		})
	})
}

// TestExcludeRulesAreStated pins the exported lists against the decisions the
// chain makes with them.
//
// The lists are exported so a surface can state the rules without restating
// them; that is only worth anything if an element of a list is exactly what a
// file excluded by that rule is told. A list that had drifted from the matcher
// would have the tool explain itself with a rule it does not apply.
func TestExcludeRulesAreStated(t *testing.T) {
	e := NewExcluder(Config{})

	for _, dir := range DefaultExcludeDirs {
		path := strings.TrimSuffix(dir, "/") + "/file.go"
		if got := e.Path(path); got.Rule != dir {
			t.Errorf("Path(%q) reported rule %q, want the stated rule %q", path, got.Rule, dir)
		}
	}

	for _, suffix := range DefaultExcludeSuffixes {
		path := "a/file" + strings.TrimPrefix(suffix, "*")
		if got := e.Path(path); got.Rule != suffix {
			t.Errorf("Path(%q) reported rule %q, want the stated suffix %q", path, got.Rule, suffix)
		}
	}
}
