# locfix

This directory holds no fixture files. The lines-of-code contract's fixture is a
*temporary* repository, built from nothing by `TestLocExclusions`,
`TestLocDeterminism` and `TestLocFailures` in `../../loc_test.go`, and thrown
away when the test ends.

That is deliberate, and it is the shape `05-VALIDATION.md` fixes for this
contract: `TestLocExclusions` is a temp-repo fixture with a HEAD-blob walk.

The reason the fixture is not checked in here is that the thing under test is
the reading of a *real commit's real blobs*. A fixture of committed files would
have to be a repository inside this package's test data — its own `.git`
directory, its own history — which is a maintenance burden and a thing git
handles awkwardly. Building the repository in `t.TempDir()` gives the same
guarantee with none of that, and gives each test a repository whose every commit
it wrote itself.

This directory exists only to say so. It is the convention the package's other
fixtures follow: a checked-in `testdata/` directory whose README states what it
is for, so that a reader who finds an empty-looking fixture directory does not
conclude that something is missing.

## What the fixture builds

`TestLocExclusions` adds one class of thing per commit and asserts the three
figures after each — the figures stay the same from the second commit on, which
is the point, and asserting at each step is what makes a failure name the rule
that broke rather than only that a total moved.

1. A hand-counted Go file: the baseline, four code, two comment, one blank.
2. A vendored tree at two depths — `vendor/dep/dep.go` and
   `a/b/vendor/nested/nested.go` — both excluded by the segment rule.
3. A minified bundle and a generated file, each excluded by a different rule.
4. A file of an extension no language resolves, which is named as unresolved
   rather than counted as zero.

`TestLocDeterminism` measures one tree twice, with an uncommitted edit made in
between, and asserts the result is a function of the commit alone.

`TestLocFailures` deletes a committed blob's object and asserts the path is
reported as unreadable rather than silently left out of the totals.
