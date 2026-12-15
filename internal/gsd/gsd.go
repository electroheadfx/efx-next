// Package gsd is the recap's domain tier: the only package in the binary that
// reads `.planning/`, strictly read-only, and the only place a GSD artifact is
// interpreted.
//
// Three invariants hold for everything in this package:
//
//   - It never calls os.Getwd. The project root is derived once, from the
//     discovered git directory, and passed in (D-10).
//   - It never writes. No file is opened for writing, no directory is created,
//     and the tree is only ever stat'd or read.
//   - It sanitizes every string at model entry, through the same parse-boundary
//     filter the log model uses, so no presenter inherits the obligation.
package gsd

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"sort"

	"github.com/electroheadfx/efx-next/internal/log"
)

// relPlanning is the sanitized-relative spelling the torn problem reports.
const relPlanning = ".planning"

// fingerprintMaxDepth bounds the stat walk. The read walk never descends past
// `.planning/milestones/<label>-phases/<phase>/<file>`, so this is comfortably
// deeper than anything the model can contain; it exists so a hostile tree
// cannot drive an unbounded recursion.
const fingerprintMaxDepth = 8

// fingerprintFn is the seam the torn-read test swaps for a fingerprint that
// never settles. The production call site stays a direct call, so the
// indirection costs one package variable and nothing else.
var fingerprintFn = fingerprintTree

// Parse reads a project's `.planning/` tree into a Model. root is the absolute
// working-tree root.
//
// The whole scan runs inside log.GuardedExtract, so a tree that changes between
// the before and after fingerprints is discarded and retried rather than
// published mid-write. Exhausting the retry budget is where the recap diverges
// from the log's contract: instead of failing, the last snapshot is parsed once
// more and published with a `torn` problem at high severity, because D-05
// forbids a degraded read from changing the exit code.
//
// Only two failures are errors: an unreadable `.planning/` root and a scan that
// cannot be performed at all. Every artifact-level failure is data — a problem
// entry — and the parse continues.
func Parse(root string) (Model, error) {
	m, err := log.GuardedExtract(4,
		func() (Model, error) { return parseTree(root) },
		func() (string, error) { return fingerprintFn(root) })
	if err == nil {
		return m, nil
	}
	if !errors.Is(err, log.ErrTornRead) {
		return Model{}, err
	}
	// A torn tree is reported, never fatal: re-parse the last snapshot and
	// publish it with the problem attached.
	last, perr := parseTree(root)
	if perr != nil {
		return Model{}, perr
	}
	last.Project.Torn = true
	last.AddProblem(newProblem(relPlanning, KindTorn, SeverityHigh, "%v", err))
	last.RecomputeTotals()
	return last, nil
}

// parseTree performs one full scan. It is called by Parse only, so the
// guarded-extract contract is impossible to bypass.
func parseTree(root string) (Model, error) {
	scan, err := scanTree(root)
	if err != nil {
		return Model{}, err
	}
	m := Model{
		Project: Project{
			Root:        root,
			HasPlanning: scan.HasPlanning,
			Layout:      LayoutFlat,
		},
		State: State{
			Blockers:     []string{},
			PendingTodos: []string{},
		},
		Roadmap: Roadmap{
			Layout:     LayoutFlat,
			PhaseIDs:   []string{},
			Milestones: scan.Milestones,
		},
		Phases:   make([]Phase, 0),
		Problems: make([]Problem, 0),
	}
	for _, p := range scan.Problems {
		m.AddProblem(p)
	}

	state, milestone, stateProblems := readState(root)
	m.State = state
	m.Project.Milestone = milestone
	for _, p := range stateProblems {
		m.AddProblem(p)
	}

	// STATE.md's declared counters are parsed exactly once, here: the raw
	// strings keep their place on State.Progress and the parsed form is
	// published beside them for the divergence rule to compare against. This is
	// the only call site in the package, which is what keeps a torn tree — whose
	// parse runs twice — from reporting the same vocabulary problem twice.
	declared, declaredProblems := parseDeclaredProgress(state, filepath.Join(planningDir(root), stateFile))
	m.State.DeclaredProgress = declared
	for _, p := range declaredProblems {
		m.AddProblem(p)
	}

	rm := readRoadmap(root)
	m.Roadmap.Layout = rm.Layout
	m.Roadmap.PhaseIDs = rm.PhaseIDs
	for _, p := range rm.Problems {
		m.AddProblem(p)
	}
	m.Project.Layout = rm.Layout

	// The merge is keyed by the canonical token, so a phase the ROADMAP and a
	// phase directory both name is inventoried once. Absence on either side is
	// state, not damage: this repository declares five phases and has three
	// directories, and the predecessor declares four whose directories were
	// archived away.
	m.Phases = applyProgress(mergeInventory(scan.Phases, rm.Phases), rm.Rows)
	sortPhases(m.Phases)
	// The derived position is computed here, once, after the canonical order is
	// final: every consumer — the text mirror, the JSON envelope, Phase 4's view
	// — reads these two pointers rather than rederiving them from the inventory.
	m.Project.Current, m.Project.LastComplete = derivePosition(m.Phases)
	m.RecomputeTotals()
	return m, nil
}

// sortPhases orders the assembled inventory in canonical phase order. It is the
// single sort call site over []Phase: the text mirror, the JSON envelope and
// Phase 4's view all read this one order, and that order is published, not
// incidental — the adjacency of `02.1` between `02` and `02.2` is part of the
// recap's contract, not a by-product of map iteration.
//
// The sort is stable so two phases Compare cannot separate — impossible for
// distinct canonical keys — keep their source order instead of shuffling
// between runs.
func sortPhases(phases []Phase) {
	sort.SliceStable(phases, func(i, j int) bool {
		return Compare(phases[i].ID, phases[j].ID) < 0
	})
}

// roadmapRead is one ROADMAP read: the phases and progress rows the document
// declares, its layout, and any damage.
type roadmapRead struct {
	Phases   []Phase
	Rows     []progressRow
	Layout   string
	PhaseIDs []string
	Problems []Problem
}

// readRoadmap reads the root ROADMAP.md and every per-milestone ROADMAP file.
//
// A missing ROADMAP is a state, not damage: a project with phase directories
// but no roadmap still inventories its phases. The per-milestone files are
// archived history: a phase the root document declares keeps its display
// fields from the root, and a milestone file may only fill phases the root does
// not declare and fields the root leaves empty. mergeInventory takes display
// fields from the last source, so the root document's phases and rows are
// appended after the per-milestone ones.
func readRoadmap(root string) roadmapRead {
	out := roadmapRead{
		Phases:   make([]Phase, 0),
		Rows:     make([]progressRow, 0),
		Layout:   LayoutFlat,
		PhaseIDs: []string{},
		Problems: make([]Problem, 0),
	}
	path := filepath.Join(planningDir(root), "ROADMAP.md")
	data, err := readArtifact(path)
	switch {
	case err == nil:
		// The ROADMAP's frontmatter is classified even though no field of it is
		// read: malformed or truncated frontmatter is damage to report, and the
		// bullets and detail sections below the region still scan (RECAP-04).
		_, fmProblems := classifyFrontmatterRegion(path)
		out.Problems = append(out.Problems, fmProblems...)
		out.Layout = roadmapLayout(data)
		out.Phases = scanRoadmapDocument(data, "")
		out.Rows = scanProgressTable(splitLines(data))
	case errors.Is(err, os.ErrNotExist):
		// Absence is state: no ROADMAP still yields the directory inventory.
	default:
		out.Problems = append(out.Problems, newProblem(
			relTo(root, path), KindUnreadable, SeverityHigh, "read %s: %v", relTo(root, path), err))
	}

	ms := readMilestoneRoadmaps(root)
	if ms.Found {
		// Per-milestone ROADMAP files are what makes a project
		// milestone-grouped, whatever the root document looks like.
		out.Layout = LayoutMilestoneGrouped
	}
	// The per-milestone files are archived history merged ahead of the root
	// document: mergeInventory takes display fields from the last source, so
	// appending the root's entries last lets a root declaration win while an
	// archived file only fills phases and fields the root leaves empty.
	out.Phases = append(ms.Phases, out.Phases...)
	out.Rows = append(ms.Rows, out.Rows...)
	out.Problems = append(out.Problems, ms.Problems...)

	seen := make(map[string]bool, len(out.Phases))
	for _, p := range out.Phases {
		if seen[p.ID] {
			continue
		}
		seen[p.ID] = true
		out.PhaseIDs = append(out.PhaseIDs, p.ID)
	}
	return out
}

// fingerprintTree is the recap's double-read fingerprint: a stat-only walk of
// `.planning/` hashing each entry's relative path, size, mtime in nanoseconds
// and inode.
//
// It reads no file contents — a fingerprint that read them would double the
// work of every attempt and would itself be torn by a mid-write file. A missing
// `.planning/` hashes the empty set rather than failing: the two reads must not
// disagree about whether the tree exists, and the empty model is a success.
func fingerprintTree(root string) (string, error) {
	h := sha256.New()
	if err := hashTree(h, planningDir(root), "", 0); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// hashTree is the recursive half of fingerprintTree. Entries are visited in
// os.ReadDir's sorted order, so the digest is deterministic. A symlink
// contributes its own link metadata and is never followed: os.Lstat is the
// stat, and a link's IsDir is false.
func hashTree(h hash.Hash, dir, prefix string, depth int) error {
	if depth > fingerprintMaxDepth {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == "." || name == ".." {
			continue
		}
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				// The entry vanished between ReadDir and Lstat: a later attempt
				// will see it, and the fingerprint difference will be caught.
				continue
			}
			return err
		}
		rel := prefix + name
		fmt.Fprintf(h, "%s\x00%d\x00%d\x00%d\n", rel, info.Size(), info.ModTime().UnixNano(), inodeOf(info))
		if info.IsDir() {
			if err := hashTree(h, path, rel+"/", depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}

// relTo renders path relative to root, for problem reporting.
func relTo(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}
