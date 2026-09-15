package git

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
)

// TrackedBlob is one regular file in a commit's tree: the path exactly as git
// records it, relative to the repository root and slash-separated, and the blob
// object whose contents hold the file.
type TrackedBlob struct {
	Path string
	OID  string
}

// HeadTree calls fn once per regular-file blob in commit's tree, in git's own
// order.
//
// The walk names a commit, so it can only describe that commit. That is not an
// implementation detail but the guarantee: `git ls-files` would read the index,
// which drifts from HEAD the moment anything is staged, edited or reverted, and
// a measurement taken from the index would describe the user's uncommitted
// state instead of the artifact they asked about.
//
// The listing is recursive and NUL-separated, so a path arrives verbatim: no
// quoting, no escaping, and a path holding whitespace, a tab or a newline is
// still exactly one record. Each record is split at its first tab, because the
// metadata before the tab never contains one and the path after it may.
//
// Only regular files are yielded — modes 100644 and 100755. A symlink (120000)
// is a blob whose contents are a path, not a file, and a gitlink (160000, a
// submodule) is a commit; neither is a file this package can read, so neither
// is presented as one. A subtree line cannot appear at all: -r recurses
// through them.
//
// fn's error stops the walk and is returned unchanged; the process is not
// allowed to outlive the walk either way.
func HeadTree(ctx context.Context, dir, commit string, fn func(TrackedBlob) error) error {
	s, err := startGitIn(ctx, dir, "ls-tree", "-r", "-z", commit)
	if err != nil {
		return err
	}
	// ls-tree never reads stdin; closing it now releases the pipe rather than
	// leaving it for Wait to close.
	_ = s.stdin.Close()

	var scanErr error
	rd := bufio.NewReader(s.stdout)
	for {
		rec, readErr := rd.ReadString(0)
		if rec != "" {
			entry := strings.TrimSuffix(rec, "\x00")
			if entry == rec {
				scanErr = fmt.Errorf("%s: truncated listing record %q", s.describe(), rec)
				break
			}
			meta, path, ok := strings.Cut(entry, "\t")
			if !ok {
				scanErr = fmt.Errorf("%s: listing record without a path: %q", s.describe(), entry)
				break
			}
			fields := strings.Fields(meta)
			if len(fields) != 3 {
				scanErr = fmt.Errorf("%s: listing record with %d metadata fields: %q", s.describe(), len(fields), entry)
				break
			}
			mode, kind, oid := fields[0], fields[1], fields[2]
			if kind == "blob" && (mode == "100644" || mode == "100755") {
				if err := fn(TrackedBlob{Path: path, OID: oid}); err != nil {
					scanErr = err
					break
				}
			}
		}
		if readErr != nil {
			if !errors.Is(readErr, io.EOF) {
				scanErr = fmt.Errorf("%s: reading listing: %w", s.describe(), readErr)
			}
			break
		}
	}
	// Wait closes the stdout pipe underneath a reader still holding it, so the
	// reader goes first — which is also what stops git if the walk was
	// abandoned mid-listing.
	_ = s.stdout.Close()
	waitErr := s.wait()
	if scanErr != nil {
		return scanErr
	}
	return waitErr
}
