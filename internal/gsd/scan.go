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

// frontmatterReadCap bounds the frontmatter region read, the same 64 KB cap
// gsd-core's plan scanner uses. It is a DoS guard, not a parse failure, and it
// bounds the frontmatter region only: a body larger than the cap is unaffected
// because the body is read whole.
const frontmatterReadCap = 64 * 1024

// ErrFrontmatterUnclosed reports a frontmatter region that opened but did not
// close inside frontmatterReadCap bytes. It is damage, and 03-04 owns turning
// it into a `malformed-frontmatter` problem at high severity; this phase
// surfaces no problem of its own for it and never silently publishes an empty
// decode as if the file had no frontmatter.
var ErrFrontmatterUnclosed = errors.New("frontmatter region did not close within the read cap")

// errNotRegular reports an artifact path that exists but is not a regular file
// — a symlink, FIFO, socket or device node. Opening one is the /dev/zero DoS
// class, so the walk refuses before any read.
var errNotRegular = errors.New("not a regular file")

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
// property of this code rather than of the tree, and no directory symlink is
// ever followed. Nothing is written and no file is opened before an os.Lstat
// proves it is regular (Pattern 6).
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
		if name == "." || name == ".." || !entry.IsDir() {
			// A symlinked phase directory lands here too: ReadDir reports the
			// link's own type, so the walk never follows one.
			continue
		}
		phaseDir := filepath.Join(dir, name)
		if !underDir(dir, phaseDir) {
			continue
		}
		scan.Phases = append(scan.Phases, scan.phaseFromDir(phaseDir, name, milestone))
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
		if name == "." || name == ".." {
			continue
		}
		switch {
		case strings.HasSuffix(name, "-ROADMAP.md"):
			scan.Milestones = append(scan.Milestones, MilestoneRef{
				Label: milestoneLabel(name),
				File:  log.Sanitize(name),
			})
		case strings.HasSuffix(name, "-phases") && entry.IsDir():
			scan.readPhaseRoot(filepath.Join(dir, name), milestoneLabel(name))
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

// phaseFromDir builds the directory-sourced half of a phase entry: identity
// from the directory name, and the shallow plan/summary counts this plan owns.
// 03-02 replaces the counts with the plan-scan predicate port and deepens the
// []Plan element in place.
func (scan *treeScan) phaseFromDir(phaseDir, dirName, milestone string) Phase {
	phase := Phase{
		Dir:       log.Sanitize(dirName),
		Milestone: log.Sanitize(milestone),
		Plans:     make([]Plan, 0),
	}

	// Identity: the directory name's leading token, spelled as the directory
	// spells it. An unrecognisable directory name is not damage — it is
	// inventoried under its own name so it lands somewhere stable in the sort
	// rather than vanishing from the inventory.
	token, slug := splitPhaseDirName(dirName)
	phase.Num = log.Sanitize(token)
	phase.ID = canonicalPhaseKey(token)
	phase.Slug = log.Sanitize(slug)

	entries, err := os.ReadDir(phaseDir)
	if err != nil {
		rel := scan.rel(phaseDir)
		scan.Problems = append(scan.Problems, newProblem(
			rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err))
		return phase
	}
	// Shallow file discovery: names carrying the directory's own token prefix.
	prefix := token + "-"
	for _, entry := range entries {
		name := entry.Name()
		if name == "." || name == ".." || !strings.HasPrefix(name, prefix) {
			continue
		}
		if !strings.HasSuffix(name, "-PLAN.md") && !strings.HasSuffix(name, "-SUMMARY.md") {
			continue
		}
		path := filepath.Join(phaseDir, name)
		if !underDir(phaseDir, path) {
			continue
		}
		if !isRegularFile(path) {
			rel := scan.rel(path)
			scan.Problems = append(scan.Problems, newProblem(
				rel, KindUnreadable, SeverityHigh, "%s is not a regular file; skipped", rel))
			continue
		}
		if strings.HasSuffix(name, "-PLAN.md") {
			phase.Plans = append(phase.Plans, Plan{
				ID:   log.Sanitize(strings.TrimSuffix(name, "-PLAN.md")),
				File: log.Sanitize(name),
			})
		} else {
			phase.SummaryCount++
		}
	}
	phase.PlanCount = len(phase.Plans)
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

// readFrontmatter reads at most frontmatterReadCap bytes of an artifact and
// returns its frontmatter region.
//
// A region that does not close inside the cap returns ErrFrontmatterUnclosed:
// the caller learns the read was truncated rather than receiving a silently
// empty region. An artifact with no frontmatter at all returns a nil region and
// a nil error, which is a state, not damage.
func readFrontmatter(file string) ([]byte, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	head := make([]byte, frontmatterReadCap)
	n, err := f.Read(head)
	if err != nil && n == 0 {
		return nil, err
	}
	raw, _, ok := SplitFrontmatter(head[:n])
	if !ok {
		if n == frontmatterReadCap {
			return nil, ErrFrontmatterUnclosed
		}
		return nil, nil
	}
	return raw, nil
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

// underDir reports whether path stays inside dir, the structural guard for
// every candidate path before it is read (T-03-01).
func underDir(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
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
