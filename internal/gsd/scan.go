package gsd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/lmarques/efx-next/internal/log"
)

// errNotRegular reports an artifact path that exists but is not a regular file
// — a symlink, FIFO, socket or device node. Opening one is the /dev/zero DoS
// class, so the walk refuses before any read.
var errNotRegular = errors.New("not a regular file")

// unsafeEntryName reports whether a directory entry's name may be joined onto
// the directory it was listed from.
//
// os.ReadDir never yields `.`, `..` or a name containing a separator, so this
// predicate is a structural guard rather than a live filter: it is applied at
// every listing join so the invariant is visible where the join happens, and a
// later reader adding a join from some other source inherits it instead of
// having to rediscover it (T-03-18's traversal half, PATTERNS Shared Pattern 9).
func unsafeEntryName(name string) bool {
	return name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`)
}

// refusedDirEntry returns the reason an entry occupying a directory position must
// be refused, or "" when the walk may descend into it.
//
// The symlink bit is read off the listing entry before any stat, so no later
// call can follow the link, and os.ReadDir's own lstat fallback for an unknown
// type is still an lstat. A FIFO, socket or device node is refused by the same
// rule the artifact positions apply — the walk reads directories and regular
// files, nothing else. A plain regular file at a directory position is a name
// that does not match the convention, not damage: a stray README under
// `phases/` owes no problem.
func refusedDirEntry(entry os.DirEntry) string {
	switch {
	case entry.Type()&os.ModeSymlink != 0:
		return "is a symlink; refused rather than followed"
	case entry.IsDir():
		return ""
	case entry.Type().IsRegular():
		return ""
	default:
		return "is not a directory; refused"
	}
}

// refuseEntry records the exactly-one problem a refusal produces: the entry is
// skipped and `unreadable` at high severity is reported for it, because the tree
// presented something the parse could not read (never for an absence, which is
// state). The reported path is assembled from the directory's own relative
// spelling and the entry name, so the refusal path itself never hands untrusted
// text to filepath.Join.
func (scan *treeScan) refuseEntry(dir, name, reason string) {
	rel := scan.rel(dir) + "/" + name
	scan.Problems = append(scan.Problems, newProblem(
		rel, KindUnreadable, SeverityHigh, "%s %s; skipped", rel, reason))
}

// planningDir is the one place the `.planning/` directory name is spelled.
func planningDir(root string) string {
	return filepath.Join(root, ".planning")
}

// treeScan is the walk's own output: what exists on disk, before any ROADMAP or
// STATE interpretation.
type treeScan struct {
	root        string
	HasPlanning bool
	Phases      []Phase
	Milestones  []MilestoneRef
	Problems    []Problem
}

// rel renders an absolute path relative to the project root, so a reported path
// never leaks more of the tree than the user already knows.
func (scan *treeScan) rel(path string) string {
	rel, err := filepath.Rel(scan.root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

// scanTree walks the project's `.planning/` tree.
//
// The traversal is bounded by construction: os.ReadDir is called on
// `.planning/`, on `.planning/phases/` and on each
// `.planning/milestones/*-phases/` directory explicitly, so the depth is a
// property of this code rather than of the tree. Nothing is written and no file
// is opened before an os.Lstat proves it is regular (Pattern 6).
//
// No symlink inside the tree is followed. The refusal is a skip plus exactly one
// `unreadable` problem at high severity for the entry refused — never a fatal
// error, and never a problem for a merely absent directory, which is state. The
// one place a link may be followed is `.planning/` itself, and deliberately: the
// root is the caller's own boundary rather than an entry inside the tree, so a
// project that links its planning directory is read rather than refused.
//
// A missing `.planning/` is not an error: an empty project is a valid state and
// the model must say so. An unreadable `.planning/` — permission denied, or the
// path existing as a non-directory — IS the typed input failure D-05 maps to
// exit 1, so it returns an error rather than a degraded model.
func scanTree(root string) (treeScan, error) {
	scan := treeScan{
		root:       root,
		Phases:     make([]Phase, 0),
		Milestones: make([]MilestoneRef, 0),
		Problems:   make([]Problem, 0),
	}
	pd := planningDir(root)

	info, err := os.Stat(pd)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return scan, nil
		}
		return scan, fmt.Errorf("read %s: %w", pd, err)
	}
	if !info.IsDir() {
		return scan, fmt.Errorf("read %s: not a directory", pd)
	}
	if _, err := os.ReadDir(pd); err != nil {
		// The root itself is the typed input failure: everything below it is
		// damage reported as data, but nothing below it is reachable if the
		// root cannot be listed.
		return scan, fmt.Errorf("read %s: %w", pd, err)
	}
	scan.HasPlanning = true

	// Phase directories: the flat root first, then one directory per milestone.
	scan.readPhaseRoot(filepath.Join(pd, "phases"), "")
	scan.readMilestones(filepath.Join(pd, "milestones"))
	return scan, nil
}

// readPhaseRoot reads one directory of phase directories. milestone is the
// per-milestone label, empty for the flat root.
func (scan *treeScan) readPhaseRoot(dir, milestone string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return
		}
		rel := scan.rel(dir)
		scan.Problems = append(scan.Problems, newProblem(
			rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err))
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if unsafeEntryName(name) {
			scan.refuseEntry(dir, name, "names a path component that is not a plain name; refused")
			continue
		}
		if reason := refusedDirEntry(entry); reason != "" {
			scan.refuseEntry(dir, name, reason)
			continue
		}
		if !entry.IsDir() {
			continue
		}
		phaseDir := filepath.Join(dir, name)
		if !underDir(dir, phaseDir) {
			scan.refuseEntry(dir, name, "resolves outside this directory; refused")
			continue
		}
		scan.Phases = append(scan.Phases, scan.phaseFromDir(phaseDir, milestone))
	}
}

// readMilestones reads `.planning/milestones/`, collecting the per-milestone
// ROADMAP files and the per-milestone phase directories. The directory itself
// is optional: a flat project has none.
func (scan *treeScan) readMilestones(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return
		}
		rel := scan.rel(dir)
		scan.Problems = append(scan.Problems, newProblem(
			rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err))
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if unsafeEntryName(name) {
			scan.refuseEntry(dir, name, "names a path component that is not a plain name; refused")
			continue
		}
		switch {
		case strings.HasSuffix(name, "-ROADMAP.md"):
			scan.Milestones = append(scan.Milestones, MilestoneRef{
				Label: milestoneLabel(name),
				File:  log.Sanitize(name),
			})
		case strings.HasSuffix(name, "-phases"):
			if reason := refusedDirEntry(entry); reason != "" {
				scan.refuseEntry(dir, name, reason)
				continue
			}
			if !entry.IsDir() {
				continue
			}
			phaseDir := filepath.Join(dir, name)
			if !underDir(dir, phaseDir) {
				scan.refuseEntry(dir, name, "resolves outside this directory; refused")
				continue
			}
			scan.readPhaseRoot(phaseDir, milestoneLabel(name))
		}
	}
}

// milestoneRead is the per-milestone half of the ROADMAP read: the phase detail
// a milestone-grouped project keeps in `.planning/milestones/*-ROADMAP.md`.
type milestoneRead struct {
	Found    bool
	Phases   []Phase
	Rows     []progressRow
	Problems []Problem
}

// readMilestoneRoadmaps reads every `.planning/milestones/*-ROADMAP.md`.
//
// These files are optional inputs: a flat project has none, and their absence
// is state, not damage. An entry that exists but cannot be read is damage,
// reported the same way an unreadable root ROADMAP is. Each file's phases carry
// the milestone label from its filename stem, so a phase declared only there is
// still attributable to a milestone.
func readMilestoneRoadmaps(root string) milestoneRead {
	out := milestoneRead{
		Phases:   make([]Phase, 0),
		Rows:     make([]progressRow, 0),
		Problems: make([]Problem, 0),
	}
	dir := filepath.Join(planningDir(root), "milestones")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return out
		}
		rel := relTo(root, dir)
		out.Problems = append(out.Problems, newProblem(
			rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err))
		return out
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, "-ROADMAP.md") {
			continue
		}
		out.Found = true
		path := filepath.Join(dir, name)
		if !underDir(dir, path) {
			continue
		}
		data, err := readArtifact(path)
		if err != nil {
			rel := relTo(root, path)
			out.Problems = append(out.Problems, newProblem(
				rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err))
			continue
		}
		label := milestoneLabel(name)
		out.Phases = append(out.Phases, scanRoadmapDocument(data, label)...)
		out.Rows = append(out.Rows, scanProgressTable(splitLines(data))...)
	}
	return out
}

// phaseFromDir builds the directory-sourced half of a phase entry: the phase's
// identity and its full plan/summary inventory, decoded by the predicate and
// pairing port in phase.go. Milestone is filled here because the walk owns
// which milestone a phase directory belongs to; everything else comes from
// decodePhaseDir.
func (scan *treeScan) phaseFromDir(phaseDir, milestone string) Phase {
	phase, problems := decodePhaseDir(phaseDir)
	phase.Milestone = log.Sanitize(milestone)
	scan.Problems = append(scan.Problems, problems...)
	return phase
}

// splitPhaseDirName splits a phase directory name into its leading token and
// its descriptive slug: "03-gsd-parser-headless" → ("03", "gsd-parser-headless").
// A name with no separator is all token ("02" → ("02", "")).
func splitPhaseDirName(dirName string) (token, slug string) {
	if i := strings.IndexByte(dirName, '-'); i >= 0 {
		return dirName[:i], dirName[i+1:]
	}
	return dirName, ""
}

// milestoneLabel extracts the milestone label from a per-milestone file or
// directory name: "v0.1.0-ROADMAP.md" and "v0.1.0-phases" both yield "v0.1.0".
func milestoneLabel(name string) string {
	stem := strings.TrimSuffix(name, "-ROADMAP.md")
	stem = strings.TrimSuffix(stem, "-phases")
	if i := strings.IndexByte(stem, '-'); i >= 0 {
		return stem[:i]
	}
	return stem
}

// readArtifact reads an artifact whole, refusing anything that is not a regular
// file. Missing artifacts are the caller's business (absence is state); this
// helper reports every other error as one.
func readArtifact(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %w", path, errNotRegular)
	}
	return os.ReadFile(path)
}

// isRegularFile reports whether path is a regular file, following no symlink:
// os.Lstat is the check, so a symlink is refused before it can be opened.
func isRegularFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}

// underDir reports whether path stays inside dir, the structural guard for every
// candidate path before it is read (T-03-01, hardened by T-03-18).
//
// The rule is PATTERNS Shared Pattern 9, the same one internal/watch applies to
// repository-derived ref paths: reject a raw `..` component before anything
// else, so the guard never relies on filepath.Rel's cleaning to neutralise a
// traversal spelling; then require the relative spelling to be the directory
// itself or to lie beneath it with a path-separator boundary, so `dir-evil` is
// not read as inside `dir`.
func underDir(dir, path string) bool {
	for _, part := range strings.Split(filepath.ToSlash(path), "/") {
		if part == ".." {
			return false
		}
	}
	rel, err := filepath.Rel(dir, path)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// inodeOf returns a file's inode number, or 0 when the platform's stat
// structure does not carry one.
//
// The inode is what makes a same-size, same-mtime replacement visible to the
// fingerprint: rewriting a file in place keeps its size and can keep a coarse
// mtime, but never its identity. The package is Unix-only already (it shares
// internal/watch's reliance on syscall.EMFILE), so syscall.Stat_t is the
// available structure rather than a portability compromise.
func inodeOf(info os.FileInfo) uint64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Ino)
	}
	return 0
}
