package test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The three spellings the real trees use to name a phase outside a directory.
// Each captures only the token: the inventory's statuses and counts are derived
// from artifacts, never from a checkbox or a heading.
var (
	// phaseBulletRe matches this repository's bold `- [x] **Phase 1: Name**` and
	// the predecessor's plain `- [x] Phase 1: Name (4/4 plans) -- completed ...`.
	phaseBulletRe = regexp.MustCompile(`(?m)^- \[[ x]\] \*{0,2}Phase ([0-9][0-9.]*)`)
	// phaseHeadingRe matches the detail-section spelling of a per-milestone
	// ROADMAP file: `### Phase 11: Name`.
	phaseHeadingRe = regexp.MustCompile(`(?m)^### Phase ([0-9][0-9.]*)`)
	// phaseDirRe matches a phase directory's leading token (`01-scaffold...`,
	// `06.1-migrate...`).
	phaseDirRe = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)*)`)
)

// canonToken is the inventory's canonical spelling of a phase token: every
// dotted segment with its leading zeros stripped ("06.1" and "6.1" both key to
// "6.1"), which is the key gsd.Compare orders and the model publishes as ID.
func canonToken(tok string) string {
	parts := strings.Split(tok, ".")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return tok
		}
		out = append(out, strconv.Itoa(n))
	}
	return strings.Join(out, ".")
}

// readPhaseBullets returns the canonical tokens the ROADMAP's checkbox bullets
// declare. The expectation is derived from the same file the model reads, so a
// ROADMAP edit cannot silently invalidate the inventory literal while leaving
// this cross-check green.
func readPhaseBullets(t *testing.T, path string) map[string]bool {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	tokens := map[string]bool{}
	for _, m := range phaseBulletRe.FindAllStringSubmatch(string(data), -1) {
		tokens[canonToken(m[1])] = true
	}
	return tokens
}

// phaseDirTokens reads one phase-directory root and returns its canonical
// tokens plus the number of directories it holds.
func phaseDirTokens(t *testing.T, root string) (map[string]bool, int) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read %s: %v", root, err)
	}
	tokens := map[string]bool{}
	count := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		count++
		m := phaseDirRe.FindString(e.Name())
		if m == "" {
			t.Errorf("phase directory %s carries no leading token", e.Name())
			continue
		}
		tokens[canonToken(m)] = true
	}
	return tokens, count
}

// recapIndex keys the published inventory by the canonical id.
func recapIndex(phases []recapPhase) map[string]recapPhase {
	idx := make(map[string]recapPhase, len(phases))
	for _, p := range phases {
		idx[p.ID] = p
	}
	return idx
}

// liveProblemFile is the one damage entry this repository's own tree publishes:
// a pre-existing malformed frontmatter in a finished phase-2 artifact (its
// frontmatter carries a bare backtick, a reserved YAML token), recorded at
// 03-04 and tracked in .planning/WINDOWS.md. It is the EXPECTED exception to
// "no problems on a clean tree", and it is deliberately not fixed: rewriting a
// phase-2 artifact would perturb phase 2's coverage fingerprint. Its path
// follows the artifact into the v1.0.0 archive.
const liveProblemFile = ".planning/milestones/v1.0.0-phases/02-live-log-view/02-06-SUMMARY.md"

// TestRecapCurrentRepository is criterion 4's unconditional half: this
// repository's own tree, parsed by the built artifact, asserted against
// counted values measured from the tree rather than from the parser. The
// v1.0.0 close-out archived the phase directories under .planning/milestones/,
// so the tree it exercises is the milestone-grouped one.
func TestRecapCurrentRepository(t *testing.T) {
	// The test package's own directory is a child of the repository root.
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve the repository root: %v", err)
	}
	planning := filepath.Join(root, ".planning")
	roadmapPath := filepath.Join(planning, "ROADMAP.md")

	stdout, stderr, code := runEf(t, root, "recap", "--json")
	if code != 0 {
		t.Fatalf("recap --json at the repository root: exit code %d, want 0; stderr: %s", code, stderr)
	}
	if len(stderr) != 0 {
		t.Errorf("recap --json at the repository root wrote to stderr: %q", stderr)
	}
	if n := bytes.Count(stdout, []byte("\n")); n != 1 {
		t.Errorf("output holds %d newlines, want exactly 1 (one JSON object)", n)
	}
	var env recapContractEnvelope
	if err := json.Unmarshal(stdout, &env); err != nil {
		t.Fatalf("stdout does not parse as one JSON object: %v", err)
	}
	if env.SchemaVersion != 1 {
		t.Errorf("schemaVersion = %d, want the published 1", env.SchemaVersion)
	}
	if !env.Project.HasPlanning {
		t.Error("hasPlanning = false for a tree that has a .planning/ directory")
	}
	if env.Project.Layout != "milestone-grouped" {
		t.Errorf("layout = %q, want the milestone-grouped one", env.Project.Layout)
	}

	// The count is a literal measured from the ROADMAP's own checkbox bullets:
	// this repository declares five phases and five phase directories exist.
	// The declared-without-a-directory state is pinned by fixture tests instead
	// of by this tree: internal/gsd/tolerance_test.go
	// (TestDegradedCorpusInventoryIsComplete), internal/gsd/walk_test.go
	// (TestPhaseLookupNeverBuildsAPathFromRoadmapText) and
	// internal/gsd/roadmap_test.go (TestSectionOptionality, its subtest for that
	// state), each asserting the phase is inventoried and owes no problem.
	bullets := readPhaseBullets(t, roadmapPath)
	if len(bullets) != 5 {
		t.Fatalf("the ROADMAP declares %d phase bullets, want the counted 5: %v", len(bullets), bullets)
	}
	if len(env.Phases) != 5 {
		t.Fatalf("recap published %d phases, want the counted 5", len(env.Phases))
	}
	if env.Totals.Phases != len(env.Phases) {
		t.Errorf("totals.phases = %d but the array holds %d", env.Totals.Phases, len(env.Phases))
	}
	idx := recapIndex(env.Phases)
	for token := range bullets {
		if _, ok := idx[token]; !ok {
			t.Errorf("the ROADMAP declares phase %q but the inventory does not carry it", token)
		}
	}
	for _, p := range env.Phases {
		if p.Milestone != "v1.0.0" {
			t.Errorf("phase %s carries milestone %q, want the archived v1.0.0", p.ID, p.Milestone)
		}
	}

	// The directories are a subset of the declared phases, and the phases whose
	// directory is absent are state rather than damage: they are inventoried and
	// they owe no problem entry, as the three fixtures named above pin. The
	// literal was re-measured at the v1.0.0 archive, which moved the five
	// directories under .planning/milestones/v1.0.0-phases/ and left no phase
	// declared without one.
	dirTokens, dirCount := phaseDirTokens(t, filepath.Join(planning, "milestones", "v1.0.0-phases"))
	if dirCount != 5 {
		t.Errorf("the tree holds %d phase directories, want the counted 5", dirCount)
	}
	for token := range dirTokens {
		if _, ok := idx[token]; !ok {
			t.Errorf("phase directory %q was not inventoried", token)
		}
	}
	absent := 0
	for _, p := range env.Phases {
		if p.Dir == "" {
			absent++
		}
	}
	if absent != 0 {
		t.Errorf("%d phases have no directory, want the counted 0", absent)
	}

	// No new damage: every problem the live tree publishes is the one recorded
	// entry above. A torn read is tolerated and logged rather than failed — it
	// describes the model, not an artifact, and a concurrently writing agent is
	// not this plan's subject.
	for _, p := range env.Problems {
		switch {
		case p.Kind == "torn":
			t.Logf("the tree was torn during this run (problem: %s); the artifact inventory below is the last snapshot", p.Message)
		case p.File == liveProblemFile && p.Kind == "malformed-frontmatter" && p.Severity == "high":
			// The recorded exception, verbatim.
		default:
			t.Errorf("the live tree published a problem that is not the recorded one: %+v", p)
		}
	}
	t.Logf("inventory: %d phases, %d plans, %d summaries; problems: %d (%d high, %d medium, %d low)",
		env.Totals.Phases, env.Totals.Plans, env.Totals.Summaries,
		env.Totals.Problems, env.Totals.ProblemsHigh, env.Totals.ProblemsMedium, env.Totals.ProblemsLow)

	// The text arm on the same real data: the three sections, a glyph, and every
	// inventoried phase name present in the report.
	textOut, stderr, code := runEf(t, root, "recap")
	if code != 0 {
		t.Fatalf("recap at the repository root: exit code %d, want 0; stderr: %s", code, stderr)
	}
	if len(stderr) != 0 {
		t.Errorf("recap at the repository root wrote to stderr: %q", stderr)
	}
	text := string(textOut)
	for _, heading := range []string{"Position", "Phases", "Warming"} {
		if !strings.Contains(text, "\n"+heading+"\n") {
			t.Errorf("the report lacks the %s section:\n%s", heading, text)
		}
	}
	if !containsAnyGlyph(text) {
		t.Errorf("the report carries no phase glyph:\n%s", text)
	}
	for _, p := range env.Phases {
		if p.Name != "" && !strings.Contains(text, p.Name) {
			t.Errorf("phase %s's name %q does not appear in the report:\n%s", p.ID, p.Name, text)
		}
	}
}

// TestRecapLiveTree is criterion 4's env-gated half: the efx-mux predecessor's
// milestone-grouped tree, which lives outside this repository and so can never
// be a CI-owned path. When the variable is unset the milestone-grouped shape is
// exercised only by the committed fixture on this run — that is what the skip
// message says, so an externally-unproven run is explicit rather than silently
// green.
func TestRecapLiveTree(t *testing.T) {
	root := os.Getenv("EFX_RECAP_LIVE_TREE")
	if root == "" {
		t.Skip("EFX_RECAP_LIVE_TREE is not set: skipping the milestone-grouped predecessor tree; " +
			"on this run that layout is exercised by the committed fixture and by this repository's own archived tree. " +
			"Run: EFX_RECAP_LIVE_TREE=/path/to/project go test ./test/ -run TestRecapLiveTree -count=1")
	}
	planning := filepath.Join(root, ".planning")
	if _, err := os.Stat(planning); err != nil {
		t.Fatalf("EFX_RECAP_LIVE_TREE=%s: %v", root, err)
	}

	stdout, stderr, code := runEf(t, root, "recap", "--json")
	if code != 0 {
		t.Fatalf("recap --json in %s: exit code %d, want 0; stderr: %s", root, code, stderr)
	}
	if len(stderr) != 0 {
		t.Errorf("recap --json in %s wrote to stderr: %q", root, stderr)
	}
	var env recapContractEnvelope
	if err := json.Unmarshal(stdout, &env); err != nil {
		t.Fatalf("stdout does not parse as one JSON object: %v", err)
	}
	if env.SchemaVersion != 1 {
		t.Errorf("schemaVersion = %d, want the published 1", env.SchemaVersion)
	}
	if !env.Project.HasPlanning {
		t.Fatal("hasPlanning = false for the predecessor tree")
	}
	if env.Project.Layout != "milestone-grouped" {
		t.Errorf("layout = %q, want the milestone-grouped one", env.Project.Layout)
	}
	if len(env.Roadmap.Milestones) == 0 {
		t.Error("no per-milestone ROADMAP file was scanned, so the grouped layout was not read")
	}

	// Counted literals measured from the tree at authoring time: 23 phases, 112
	// plans and 111 summaries. They cannot be satisfied by an empty or partial
	// model, which is the whole point (T-03-27).
	if len(env.Phases) != 23 {
		t.Fatalf("recap published %d phases, want the counted 23", len(env.Phases))
	}
	if env.Totals.Plans != 112 || env.Totals.Summaries != 111 {
		t.Errorf("totals = %d plans / %d summaries, want the counted 112/111",
			env.Totals.Plans, env.Totals.Summaries)
	}
	idx := recapIndex(env.Phases)

	// The inventory spans both phase-directory roots: every directory token of
	// every root must be inventoried, and the count must exceed the number of
	// directories under either root alone — a parser that read one root and
	// stopped could not produce it.
	dirRoots := []string{filepath.Join(planning, "phases")}
	grouped, err := filepath.Glob(filepath.Join(planning, "milestones", "*-phases"))
	if err != nil {
		t.Fatalf("glob the milestone phase-directory roots: %v", err)
	}
	dirRoots = append(dirRoots, grouped...)
	if len(dirRoots) < 2 {
		t.Fatalf("found %d phase-directory root(s), want at least 2: %v", len(dirRoots), dirRoots)
	}
	largestRoot := 0
	for _, dirRoot := range dirRoots {
		tokens, count := phaseDirTokens(t, dirRoot)
		if count > largestRoot {
			largestRoot = count
		}
		for token := range tokens {
			if _, ok := idx[token]; !ok {
				t.Errorf("phase directory %q under %s was not inventoried", token, dirRoot)
			}
		}
		t.Logf("phase-directory root %s holds %d directories", dirRoot, count)
	}
	if len(env.Phases) <= largestRoot {
		t.Errorf("the inventory holds %d phases, not more than the %d directories of the largest root: it does not span both roots",
			len(env.Phases), largestRoot)
	}

	// The decimal phase sits at the position its number implies: between its
	// integer neighbours, not after them.
	decimal, neighbours := "6.1", []string{"6", "7"}
	atDecimal, ok := idx[decimal]
	if !ok {
		t.Fatalf("the decimal phase %q is not in the inventory", decimal)
	}
	at, ok := indexOfPhase(env.Phases, decimal)
	if !ok {
		t.Fatalf("phase %q has no position", decimal)
	}
	lower, ok := indexOfPhase(env.Phases, neighbours[0])
	if !ok {
		t.Fatalf("phase %q is not in the inventory", neighbours[0])
	}
	upper, ok := indexOfPhase(env.Phases, neighbours[1])
	if !ok {
		t.Fatalf("phase %q is not in the inventory", neighbours[1])
	}
	if !(lower < at && at < upper) {
		t.Errorf("phase %q (%s) sits at %d, want between %q (%d) and %q (%d)",
			decimal, atDecimal.Name, at, neighbours[0], lower, neighbours[1], upper)
	}

	// Every phase whose detail heading lives in a per-milestone ROADMAP file is
	// inventoried, and there are as many of them as there are phases: the
	// milestone-grouped layout was read, not merely noticed.
	headings := map[string]bool{}
	files, err := filepath.Glob(filepath.Join(planning, "milestones", "*-ROADMAP.md"))
	if err != nil {
		t.Fatalf("glob the per-milestone ROADMAP files: %v", err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		for _, m := range phaseHeadingRe.FindAllStringSubmatch(string(data), -1) {
			headings[canonToken(m[1])] = true
		}
	}
	if len(headings) != 23 {
		t.Errorf("the per-milestone ROADMAP files declare %d phase detail headings, want the counted 23", len(headings))
	}
	for token := range headings {
		if _, ok := idx[token]; !ok {
			t.Errorf("the detail heading for phase %q was not inventoried", token)
		}
	}

	// A bullet with no directory is state, not damage: the root ROADMAP's
	// declared phases are all inventoried, and the ones whose directory is
	// absent are the counted four.
	bullets := readPhaseBullets(t, filepath.Join(planning, "ROADMAP.md"))
	if len(bullets) != 23 {
		t.Errorf("the root ROADMAP declares %d phase bullets, want the counted 23", len(bullets))
	}
	for token := range bullets {
		if _, ok := idx[token]; !ok {
			t.Errorf("the root ROADMAP declares phase %q but the inventory does not carry it", token)
		}
	}
	absent := 0
	for _, p := range env.Phases {
		if p.Dir == "" {
			absent++
		}
	}
	if absent != 4 {
		t.Errorf("%d phases have no directory, want the counted 4", absent)
	}

	// The inventory itself, so a run against a changed tree is diagnosable from
	// the test output alone.
	for _, p := range env.Phases {
		t.Logf("%-6s %-46s dir=%-34s milestone=%-7s %d/%d plans",
			p.Num, p.Name, p.Dir, p.Milestone, p.SummaryCount, p.PlanCount)
	}
	t.Logf("inventory: %d phases, %d plans, %d summaries, layout %s; problems: %d (%d high, %d medium, %d low)",
		env.Totals.Phases, env.Totals.Plans, env.Totals.Summaries, env.Project.Layout,
		env.Totals.Problems, env.Totals.ProblemsHigh, env.Totals.ProblemsMedium, env.Totals.ProblemsLow)
}

// indexOfPhase returns the position of a phase in the published order, which is
// the canonical order the recap publishes rather than an incidental one.
func indexOfPhase(phases []recapPhase, id string) (int, bool) {
	for i, p := range phases {
		if p.ID == id {
			return i, true
		}
	}
	return 0, false
}
