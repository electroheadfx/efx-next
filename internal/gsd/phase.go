// This file is the per-phase decode: the plan and summary filename predicates
// ported from gsd-core's `plan-scan.cjs`, the canonical-stem pairing that joins
// the two filename conventions, and the derived facts a phase publishes — its
// plans' statuses, its counts and its completion.
//
// The predicates are ports, not invented heuristics (Pitfall 7): each one names
// the upstream rule it reproduces, because the producer's readers are the
// authority on what counts as a plan and what a count means.
package gsd

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/electroheadfx/efx-next/internal/log"
)

// The three derived plan statuses and the four derived phase statuses. They are
// computed here and rendered by Phase 4 — a presenter that re-derived one would
// be the D-01 violation.
const (
	statusSuperseded = "superseded"
	statusBlocked    = "blocked"
	statusHalted     = "halted"

	planStatusComplete = "complete"
	planStatusPlanned  = "planned"

	phaseStatusComplete   = "complete"
	phaseStatusInProgress = "in-progress"
	phaseStatusPlanned    = "planned"
	phaseStatusEmpty      = "empty"
	// phaseStatusVerified is the rung the verification status adds above
	// completion: every plan complete AND the verification report passed. It is
	// the only phase status that reads the verification artifact; completion and
	// verification stay two facts, so Phase.Complete never consults it.
	phaseStatusVerified = "verified"
)

var (
	// planOutlineRe, planPreBounceRe and planReviewRe are the producer's three
	// excluded derivative names. They are consulted before any other predicate,
	// so an outline can never be promoted to a plan by also matching the
	// delimited fallback.
	planOutlineRe   = regexp.MustCompile(`(?i)-OUTLINE\.md$`)
	planPreBounceRe = regexp.MustCompile(`(?i)\.pre-bounce\.md$`)
	planReviewRe    = regexp.MustCompile(`(?i)-PLAN-REVIEW\.md$`)
	// planDelimitedRe is the producer's loose fallback: the PLAN token must be
	// delimited — at the start of the name or after a hyphen — and followed
	// only by an optional `-<digits>…` suffix, which keeps the legacy slug form
	// `3-PLAN-01-setup.md` while excluding a name where PLAN is merely embedded
	// in a larger word (REPLAN, PLANNING) (plan-scan.cjs #3741).
	planDelimitedRe = regexp.MustCompile(`(?i)(^|-)PLAN(-\d+.*)?\.md$`)
	// summaryNumberedRe is the producer's nested summary spelling, where the
	// ordinal follows the marker (`SUMMARY-01-…`, `<x>-SUMMARY-01-…`).
	summaryNumberedRe = regexp.MustCompile(`(?i)^SUMMARY-\d+.*\.md$|-SUMMARY-\d+.*\.md$`)
)

// excludedPlanName reports whether a name is one of the three derivative
// filenames the producer refuses outright (plan-scan.cjs #25-27).
func excludedPlanName(name string) bool {
	return planOutlineRe.MatchString(name) ||
		planPreBounceRe.MatchString(name) ||
		planReviewRe.MatchString(name)
}

// isScopedName reports whether name is the phase's own `<prefix>-<nn>-<marker>.md`
// form: the phase's token, an all-digit ordinal, then the marker.
func isScopedName(name, prefix, marker string) bool {
	suffix := "-" + marker + ".md"
	if len(name) < len(prefix)+1+len(suffix) {
		return false
	}
	if !strings.HasPrefix(name, prefix+"-") || !strings.HasSuffix(name, suffix) {
		return false
	}
	ordinal := name[len(prefix)+1 : len(name)-len(suffix)]
	if ordinal == "" {
		return false
	}
	for i := 0; i < len(ordinal); i++ {
		if ordinal[i] < '0' || ordinal[i] > '9' {
			return false
		}
	}
	return true
}

// isCanonicalPlanFile reports whether a name is one of a phase's plan files:
// the phase-scoped `<prefix>-<nn>-PLAN.md` form the canonical writer emits, or
// the delimited fallback, so a bare `PLAN.md` and a `PLAN-01-something.md` are
// both recognised when the prefix form does not match.
//
// The producer splits this union across `isRootPlanFile`, `isNestedPlanFile`
// and `isCanonicalPlanFile`; the port keeps one name match, scoped to the
// phase's own token, because the caller — not the predicate — owns the
// root/`plans/` split (both directories write the identical basename).
func isCanonicalPlanFile(name, prefix string) bool {
	if excludedPlanName(name) {
		return false
	}
	if isScopedName(name, prefix, "PLAN") {
		return true
	}
	// A summary is never a plan: the legacy `<n>-PLAN-<nn>-SUMMARY.md` carries
	// the PLAN token and would otherwise be counted twice (plan-scan.cjs #500).
	if isRootSummaryFile(name, prefix) || isNestedSummaryFile(name, prefix) {
		return false
	}
	return planDelimitedRe.MatchString(name)
}

// isRootPlanFile reports whether a root-level entry name is one of the phase's
// plan files.
func isRootPlanFile(name, prefix string) bool { return isCanonicalPlanFile(name, prefix) }

// isNestedPlanFile is the same name match for an entry read from the phase's
// `plans/` subdirectory: the nested convention writes the identical
// `<prefix>-<nn>-PLAN.md` basename inside it.
func isNestedPlanFile(name, prefix string) bool { return isCanonicalPlanFile(name, prefix) }

// isRootSummaryFile reports whether a root-level entry name is a summary file.
//
// A summary is never counted on its own — it is matched to a plan by stem — so
// the producer's summary reader is looser than its plan reader, and this port
// keeps it that way: the phase-scoped form, any other `-SUMMARY.md` name, and a
// bare `SUMMARY.md` all count. A name only the loose match recognises can at
// worst become an orphan, never a false completion.
func isRootSummaryFile(name, prefix string) bool {
	if isScopedName(name, prefix, "SUMMARY") {
		return true
	}
	return strings.HasSuffix(name, "-SUMMARY.md") || strings.EqualFold(name, "SUMMARY.md")
}

// isNestedSummaryFile is the summary match for an entry read from `plans/`,
// plus the producer's numbered nested spellings, where the ordinal follows the
// marker rather than the phase token.
func isNestedSummaryFile(name, prefix string) bool {
	return isRootSummaryFile(name, prefix) || summaryNumberedRe.MatchString(name)
}

// planStem is the canonical stem a plan file pairs by: the name with its
// trailing `-PLAN.md` removed, or with the delimited `PLAN…` tail removed.
//
// Stem equality reproduces the producer's marker swap: `01-01-PLAN.md` pairs
// with `01-01-SUMMARY.md`, and `3-PLAN-01-setup.md` pairs with `3-SUMMARY.md`,
// because both sides of each pair reduce to the same stem.
func planStem(name string) string {
	if strings.HasSuffix(name, "-PLAN.md") {
		return name[:len(name)-len("-PLAN.md")]
	}
	if m := planDelimitedRe.FindStringIndex(name); m != nil {
		return strings.TrimSuffix(name[:m[0]], "-")
	}
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// summaryStem is the canonical stem a summary file pairs by: the name with its
// trailing `-SUMMARY.md` (or its numbered nested tail) removed.
func summaryStem(name string) string {
	if strings.HasSuffix(name, "-SUMMARY.md") {
		return name[:len(name)-len("-SUMMARY.md")]
	}
	if strings.EqualFold(name, "SUMMARY.md") {
		return ""
	}
	if m := summaryNumberedRe.FindStringIndex(name); m != nil {
		return strings.TrimSuffix(name[:m[0]], "-")
	}
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// entryBase strips the `plans/` directory component from an inventory spelling,
// so a stem is always computed over the basename.
func entryBase(entry string) string {
	if i := strings.LastIndexByte(entry, '/'); i >= 0 {
		return entry[i+1:]
	}
	return entry
}

// phaseEntry is one recognised artifact in a phase directory: entry is the
// inventory spelling the model carries — the basename, `plans/`-prefixed when
// the file was read from the nested directory, exactly as the producer spells
// its own entries — and path is where to read it.
type phaseEntry struct {
	entry string
	path  string
}

// decodePhaseDir inventories one phase directory: its identity from the
// directory name, its plan and summary files through the predicates above, and
// the pairing, counts and completion the producer's `scanPhasePlans` derives.
//
// Milestone is deliberately not set here: the walk knows which milestone a
// phase directory belongs to and fills it after this call.
func decodePhaseDir(dir string) (Phase, []Problem) {
	problems := make([]Problem, 0)
	name := filepath.Base(dir)
	token, slug := splitPhaseDirName(name)
	phase := Phase{
		Dir:              log.Sanitize(name),
		Num:              log.Sanitize(token),
		ID:               canonicalPhaseKey(token),
		Slug:             log.Sanitize(slug),
		Plans:            make([]Plan, 0),
		Unsummarized:     make([]string, 0),
		OrphanSummaries:  make([]string, 0),
		SuccessCriteria:  []string{},
		RequirementsList: []string{},
	}
	if _, ok := ParsePhaseToken(token); !ok {
		// An unrecognisable directory name is not damage: the whole name keys
		// the phase and serves as its slug, so it stays in the inventory and
		// sorts last rather than vanishing from it.
		phase.ID = canonicalPhaseKey(name)
		phase.Num = log.Sanitize(name)
		phase.Slug = log.Sanitize(name)
		token = name
	}

	plans, summaries, probs := readPhaseEntries(dir, token, "")
	problems = append(problems, probs...)

	// The nested convention is one level deep by construction (T-03-09): a
	// `plans/` subdirectory, read directly, never a recursive walk.
	nested := filepath.Join(dir, "plans")
	switch info, err := os.Lstat(nested); {
	case err == nil && info.Mode()&os.ModeSymlink != 0:
		// A link is refused rather than followed: the tree presented a `plans/`
		// directory the parse will not read, which is damage to report.
		problems = append(problems, refuseName(nested, filepath.Base(nested),
			"is a symlink; refused rather than followed"))
	case err == nil && info.IsDir():
		nestedPlans, nestedSummaries, nprobs := readPhaseEntries(nested, token, "plans/")
		plans = append(plans, nestedPlans...)
		summaries = append(summaries, nestedSummaries...)
		problems = append(problems, nprobs...)
	case err == nil:
		// A `plans` entry that is not a directory is ignored, like any other
		// non-matching name.
	case !errors.Is(err, os.ErrNotExist):
		rel := planningRel(nested)
		problems = append(problems, newProblem(rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err))
	}

	// #2349: a plan whose frontmatter declares `status: superseded` was
	// deliberately reassigned or never executed, so it can never gain a
	// summary. It leaves the plan list entirely — it inflates neither the
	// numerator nor the denominator — and a plan without the marker is counted
	// exactly as before.
	allPlanFiles := len(plans)
	for _, e := range plans {
		plan, probs := decodePlanFile(e.path, e.entry)
		problems = append(problems, probs...)
		if isSupersededStatus(plan.Status) {
			continue
		}
		phase.Plans = append(phase.Plans, plan)
	}

	decoded := make([]Summary, 0, len(summaries))
	for _, e := range summaries {
		summary, probs := decodeSummaryFile(e.path, e.entry)
		problems = append(problems, probs...)
		decoded = append(decoded, summary)
	}
	phase.pairSummaries(decoded)

	// The verification artifact is optional: no VERIFICATION.md is the normal
	// pre-verification state, never a problem. The lookup is the named predicate
	// rather than a glob, so the discovery rule is stated once.
	path, vprobs := findVerificationFile(dir, token)
	problems = append(problems, vprobs...)
	if path != "" {
		verification, dprobs := decodeVerification(path)
		problems = append(problems, dprobs...)
		phase.Verification = &verification
	}

	// The UAT artifact is optional in the same way, and a derivative file such
	// as `01-POST-UAT-PLAN.md` is never it: the filename family's rank function
	// refuses a name outside it.
	path, uprobs := findUAT(dir, token)
	problems = append(problems, uprobs...)
	if path != "" {
		uat, dprobs := decodeUAT(path)
		problems = append(problems, dprobs...)
		phase.UAT = &uat
	}

	for i := range phase.Plans {
		phase.Plans[i].Status = derivePlanStatus(phase.Plans[i].Status, phase.Plans[i].Summary)
	}
	phase.PlanCount = len(phase.Plans)
	// The completion gate is the pre-exclusion file count, not the post-
	// exclusion plan count: a phase whose plans were ALL superseded has no
	// remaining work and must read complete (0 >= 0) rather than being pinned
	// below 100% forever, while a phase with no plan files at all stays
	// incomplete by construction, never vacuously complete (#2349).
	phase.Complete = allPlanFiles > 0 && phase.SummaryCount >= phase.PlanCount
	phase.Status = derivePhaseStatus(phase.Plans, verificationStatusOf(phase.Verification))
	// The roll-up is derived last, from the phase as it now stands and the
	// problems this directory produced: it counts the decoded fields, so it
	// cannot be computed before they are all in place.
	phase.Flags = phaseFlags(phase, problems)
	return phase, problems
}

// verificationStatusOf renders a decoded verification's raw status for the
// status derivation, or "" when the phase has no verification artifact at all —
// the normal pre-verification state, which derives no rung.
func verificationStatusOf(v *Verification) string {
	if v == nil {
		return ""
	}
	return v.Status
}

// readPhaseEntries reads one phase-directory level — the phase directory
// itself, or its `plans/` subdirectory — and returns the plan and summary
// entries the predicates recognise. entryPrefix is "" for the root level and
// "plans/" for the nested one.
//
// The read is one level deep by construction (T-03-09): os.ReadDir on the one
// directory, never a recursive walk, and the regular-file check still gates
// every candidate before it can be opened.
func readPhaseEntries(dir, token, entryPrefix string) (plans, summaries []phaseEntry, problems []Problem) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		rel := planningRel(dir)
		return nil, nil, []Problem{newProblem(rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err)}
	}
	plans = make([]phaseEntry, 0)
	summaries = make([]phaseEntry, 0)
	for _, entry := range entries {
		name := entry.Name()
		if unsafeEntryName(name) || entry.IsDir() {
			// A symlinked entry is not a directory here either: ReadDir reports
			// the link's own type, so the walk never follows one.
			continue
		}
		isPlan, isSummary := isRootPlanFile(name, token), isRootSummaryFile(name, token)
		if entryPrefix != "" {
			isPlan, isSummary = isNestedPlanFile(name, token), isNestedSummaryFile(name, token)
		}
		if !isPlan && !isSummary {
			continue
		}
		path := filepath.Join(dir, name)
		if !underDir(dir, path) {
			problems = append(problems, refuseName(dir, name, "resolves outside this directory; refused"))
			continue
		}
		if !isRegularFile(path) {
			problems = append(problems, refuseName(dir, name, "is not a regular file; refused"))
			continue
		}
		entry := phaseEntry{entry: entryPrefix + name, path: path}
		if isPlan {
			plans = append(plans, entry)
			continue
		}
		summaries = append(summaries, entry)
	}
	return plans, summaries, problems
}

// pairSummaries attaches each plan's summary by canonical stem, records the
// plans with no summary and the summaries with no plan, and derives
// SummaryCount.
//
// A plan is counted as summarized only when its stem has a countable partner,
// which is the producer's rule (#1988): a stray summary — a quick-task or
// cleanup artifact — must never flip a phase to complete while plans are still
// unsummarized. Pairing and counting are separate decisions, so a plan whose
// only summary is `blocked` still pairs with it (a nil Summary is exactly and
// only "no summary file anywhere") while counting as unsummarized.
//
// The counted verdict is published on each plan (SummaryCounted) at the same
// spot SummaryCount is incremented, so a consumer of one plan's coverage
// contribution reads the settled fact instead of re-deriving the countability
// rule the count above already applied.
func (p *Phase) pairSummaries(summaries []Summary) {
	byStem := make(map[string][]*Summary, len(summaries))
	for i := range summaries {
		stem := summaryStem(entryBase(summaries[i].File))
		byStem[stem] = append(byStem[stem], &summaries[i])
	}

	claimed := make(map[*Summary]bool, len(summaries))
	matched := 0
	for i := range p.Plans {
		stem := planStem(entryBase(p.Plans[i].File))
		candidates := byStem[stem]
		if len(candidates) == 0 {
			// A plan without a summary is pre-execution state, not damage.
			p.Unsummarized = append(p.Unsummarized, p.Plans[i].File)
			continue
		}
		p.Plans[i].Summary = candidates[0]
		countable := false
		for _, c := range candidates {
			claimed[c] = true
			if isCountableSummary(c.Status) {
				countable = true
			}
		}
		// The count's per-plan half is published where the count is made, so a
		// consumer renders the settled fact instead of re-deriving the
		// countability rule from the pointer above (D-12).
		p.Plans[i].SummaryCounted = countable
		if countable {
			matched++
		}
	}
	for i := range summaries {
		if !claimed[&summaries[i]] {
			// A summary without a plan is a quick-task or cleanup artifact,
			// not damage.
			p.OrphanSummaries = append(p.OrphanSummaries, summaries[i].File)
		}
	}
	p.SummaryCount = matched
}

// isCountableSummary reports whether a summary takes part in the completion
// count. Everything does except a `blocked` failure record, which is not a
// completion record (#3345); `halted`, `complete` and an absent status are all
// counted, because a designed stop still writes a completion record (#2830)
// and a summary with no status key keeps its pre-#3345 meaning.
func isCountableSummary(status string) bool {
	return !isBlockedStatus(status)
}

// isSupersededStatus ports the producer's superseded marker comparison:
// case-insensitive and trimmed.
func isSupersededStatus(status string) bool { return normalizedStatus(status) == statusSuperseded }

// isBlockedStatus ports `isSummaryFileBlocked`: case-insensitive, trimmed, and
// tolerant of an unquoted trailing YAML comment.
func isBlockedStatus(status string) bool { return normalizedStatus(status) == statusBlocked }

// isHaltedStatus ports `isHaltedStatus`: the same normalisation as blocked.
func isHaltedStatus(status string) bool { return normalizedStatus(status) == statusHalted }

// normalizedStatus lower-cases a decoded status scalar, drops a trailing
// unquoted YAML comment (`status: blocked # waiting on 02-03`) and trims.
func normalizedStatus(status string) string {
	if i := strings.Index(status, " #"); i >= 0 {
		status = status[:i]
	}
	return strings.ToLower(strings.TrimSpace(status))
}

// derivePlanStatus resolves one plan's status from its own frontmatter marker
// and the summary it pairs with: `superseded` when the plan carries that
// marker, `halted` when its summary says so, `complete` when a countable
// summary is attached, and `planned` otherwise.
//
// It is called from exactly one place — decodePhaseDir — so the status a
// consumer renders and the count a phase derives can never come from two
// different decodes.
func derivePlanStatus(planStatus string, summary *Summary) string {
	if isSupersededStatus(planStatus) {
		return statusSuperseded
	}
	if summary == nil {
		return planStatusPlanned
	}
	if isHaltedStatus(summary.Status) {
		return statusHalted
	}
	if isCountableSummary(summary.Status) {
		return planStatusComplete
	}
	return planStatusPlanned
}

// derivePhaseStatus resolves a phase's status from its plan list: `verified`
// when every plan is complete, at least one exists, and the phase's
// verification report passed; `complete` when every plan is complete and at
// least one exists; `in-progress` when at least one is complete; `planned` when
// plans exist and none is complete; and `empty` when the directory holds no
// plan files.
//
// verificationStatus is the phase's decoded verification status, or "" when the
// directory holds no verification artifact. Because it is the RAW status, the
// promotion reads verificationStatusPassed alone: `gaps_found` and an
// unrecognised status both leave the phase at `complete`, which is what the
// plan/summary rule derived — completion and verification are two facts, not
// one, and a failed verification is counted in Flags, not spelled into the
// status.
func derivePhaseStatus(plans []Plan, verificationStatus string) string {
	if len(plans) == 0 {
		return phaseStatusEmpty
	}
	complete := 0
	for i := range plans {
		if plans[i].Status == planStatusComplete {
			complete++
		}
	}
	switch {
	case complete == len(plans) && normalizedValue(verificationStatus) == verificationStatusPassed:
		return phaseStatusVerified
	case complete == len(plans):
		return phaseStatusComplete
	case complete > 0:
		return phaseStatusInProgress
	default:
		return phaseStatusPlanned
	}
}

// decodePlanFile decodes one plan artifact into the model's plan element: the
// frontmatter's structural fields, permissively, from every spelling the
// corpus contains.
//
// It never returns an error: its second return value is the problem list, and a
// decode failure costs the plan its fields, never its identity or its place in
// the phase — RECAP-04's "never blank the output" held at artifact granularity.
// An unknown key is ignored silently, because additive growth is the corpus's
// observed direction and a new key must never be a problem.
func decodePlanFile(path, entry string) (Plan, []Problem) {
	plan := Plan{
		ID:           log.Sanitize(planStem(entryBase(entry))),
		File:         log.Sanitize(entry),
		DependsOn:    []string{},
		Requirements: []string{},
		MustHaves: MustHaves{
			Truths:       []string{},
			Artifacts:    []MustHaveItem{},
			KeyLinks:     []MustHaveItem{},
			Prohibitions: []string{},
		},
	}

	raw, problem, err := artifactFrontmatter(path)
	switch {
	case err != nil:
		rel := planningRel(path)
		return plan, []Problem{newProblem(rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err)}
	case problem != nil:
		// A truncated or undecodable region costs the plan its fields and
		// nothing else: its ID, its File and its place in the phase were set
		// above, which is RECAP-04 at artifact granularity.
		return plan, []Problem{*problem}
	case raw == nil:
		// An artifact with no frontmatter at all is a state, not damage.
		return plan, nil
	}
	fields, err := decodeFrontmatter(raw)
	if err != nil {
		return plan, []Problem{malformedFrontmatterProblem(path)}
	}

	plan.Wave = asIntPtr(fields["wave"])
	plan.Autonomous = asBoolPtr(fields["autonomous"])
	plan.DependsOn = listOrEmpty(asStringList(fields["depends_on"]))
	plan.Requirements = listOrEmpty(asStringList(fields["requirements"]))
	plan.Type = log.Sanitize(scalarString(fields["type"]))
	plan.GapClosure = boolValue(fields["gap_closure"])
	plan.Status = log.Sanitize(scalarString(fields["status"]))
	mustHaves, problems := decodeMustHaves(path, fields["must_haves"])
	plan.MustHaves = mustHaves
	return plan, problems
}

// decodeSummaryFile decodes one SUMMARY artifact at the full recorded V9 shape
// rather than sampling its status (D-02's SUMMARY clause): status, coverage with
// its per-entry verification and human judgment, the actuals counters, the
// key-files lists and requirements-completed.
//
// Like decodePlanFile it never returns an error: a summary whose frontmatter
// will not decode costs the summary its fields and is marked Unread, and it
// keeps its identity and its pairing regardless. A missing key yields that
// field's zero value and no problem; an unrecognised key is ignored silently,
// and an unrecognised `status` value is one low-severity vocabulary problem
// with the value preserved raw (D-06).
//
// StatusClass is filled here, by the same single classifier the verification and
// UAT decoders use: the value the envelope projects at
// `plans[].summary.statusClass` is this one, and a summary whose status is
// outside knownSummaryStatus is `unknown` with exactly one problem.
func decodeSummaryFile(path, entry string) (Summary, []Problem) {
	summary := Summary{
		ID:                    log.Sanitize(summaryStem(entryBase(entry))),
		File:                  log.Sanitize(entry),
		Coverage:              []SummaryCoverage{},
		KeyFiles:              SummaryKeyFiles{Created: []string{}, Modified: []string{}},
		RequirementsCompleted: []string{},
	}
	problems := make([]Problem, 0, 1)

	raw, problem, err := artifactFrontmatter(path)
	switch {
	case err != nil:
		rel := planningRel(path)
		return summary, []Problem{newProblem(rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err)}
	case problem != nil:
		summary.Unread = true
		return summary, []Problem{*problem}
	case raw == nil:
		return summary, problems
	}
	fields, err := decodeFrontmatter(raw)
	if err != nil {
		summary.Unread = true
		return summary, []Problem{malformedFrontmatterProblem(path)}
	}

	summary.Status = log.Sanitize(scalarString(fields["status"]))
	class, classProblems := classifyValue(path, "status", summary.Status, knownSummaryStatus)
	summary.StatusClass = class
	problems = append(problems, classProblems...)
	summary.Coverage = decodeSummaryCoverage(fields["coverage"])
	summary.Actuals = SummaryActuals{
		Tokens:  log.Sanitize(scalarString(nestedField(fields["actuals"], "tokens"))),
		Tasks:   log.Sanitize(scalarString(nestedField(fields["actuals"], "tasks"))),
		Commits: log.Sanitize(scalarString(nestedField(fields["actuals"], "commits"))),
	}
	summary.KeyFiles = SummaryKeyFiles{
		Created:  listOrEmpty(asStringList(nestedField(fields["key-files"], "created"))),
		Modified: listOrEmpty(asStringList(nestedField(fields["key-files"], "modified"))),
	}
	summary.RequirementsCompleted = listOrEmpty(asStringList(fields["requirements-completed"]))
	return summary, problems
}

// nestedField reads one child key of a nested mapping, returning nil when the
// parent is absent or is not a mapping. The actuals and key-files blocks stay
// raw scalars in the model, never typed integers: the same type-drift class V12
// records for current_phase applies here, so a `10` and a `"10"` both read back
// `10`.
func nestedField(parent any, key string) any {
	if m, ok := parent.(map[string]any); ok {
		return m[key]
	}
	return nil
}

// asIntPtr converts a decoded YAML value to *int, accepting an integer or a
// quoted integer string and refusing anything else by leaving the pointer nil:
// "absent in the source" and "a value this model cannot represent" are the same
// answer to a consumer of an optional integer.
func asIntPtr(v any) *int {
	switch t := v.(type) {
	case int:
		return &t
	case int64:
		n := int(t)
		return &n
	case uint64:
		n := int(t)
		return &n
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(t)); err == nil {
			return &n
		}
	}
	return nil
}

// asBoolPtr converts a decoded YAML value to *bool: a boolean, or the strings
// "true"/"false" in any case spelling. Anything else leaves the pointer nil, so
// absent is never flattened into false.
func asBoolPtr(v any) *bool {
	switch t := v.(type) {
	case bool:
		return &t
	case string:
		switch strings.ToLower(strings.TrimSpace(t)) {
		case "true":
			b := true
			return &b
		case "false":
			b := false
			return &b
		}
	}
	return nil
}

// boolValue renders a decoded YAML value as a bool for the non-pointer fields,
// where absent and false are the same published state.
func boolValue(v any) bool {
	if p := asBoolPtr(v); p != nil {
		return *p
	}
	return false
}

// asStringList renders a decoded YAML value as a sanitized string list: a list
// of scalars in any quoting form, a single bare string, or anything else
// rendered as its one string form so nothing is silently dropped. An absent key
// returns nil, which the callers turn into an empty non-nil list.
func asStringList(v any) []string {
	switch t := v.(type) {
	case nil:
		return nil
	case string:
		return []string{log.Sanitize(t)}
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			out = append(out, log.Sanitize(scalarString(item)))
		}
		return out
	case []string:
		out := make([]string, 0, len(t))
		for _, item := range t {
			out = append(out, log.Sanitize(item))
		}
		return out
	default:
		return []string{log.Sanitize(scalarString(v))}
	}
}

// listOrEmpty returns a non-nil list: an absent key and an explicit `[]` are
// the same published `[]`, and only the pointer fields keep an absent/present
// distinction.
func listOrEmpty(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

// decodeMustHaves decodes a plan's must_haves block in either shape the corpus
// carries: a map whose artifacts and key_links items are maps, and the same
// lists whose items are plain strings. Both populate the one MustHaves type and
// neither fails the plan.
//
// A must_haves that is present but not a mapping at all is a vocabulary drift,
// not damage: the set is left empty and one low-severity problem records the
// drift, because the plan itself is intact.
func decodeMustHaves(path string, v any) (MustHaves, []Problem) {
	mustHaves := MustHaves{
		Truths:       []string{},
		Artifacts:    []MustHaveItem{},
		KeyLinks:     []MustHaveItem{},
		Prohibitions: []string{},
	}
	switch t := v.(type) {
	case nil:
		return mustHaves, nil
	case map[string]any:
		// truths is a list of strings in every observed sample; a non-string
		// item is preserved by its string form, because a numeric truth is a
		// drift, not a failure.
		mustHaves.Truths = listOrEmpty(asStringList(t["truths"]))
		mustHaves.Artifacts = decodeMustHaveItems(t["artifacts"])
		mustHaves.KeyLinks = decodeMustHaveItems(t["key_links"])
		mustHaves.Prohibitions = prohibitionStatements(t["prohibitions"])
		return mustHaves, nil
	default:
		rel := planningRel(path)
		return mustHaves, []Problem{newProblem(rel, KindVocabulary, SeverityLow,
			"%s: must_haves is not a mapping; its entries are unavailable and the plan continues", rel)}
	}
}

// mustHaveItemKeys is the union of the key names the two itemed lists carry:
// artifacts spell `path`/`provides`, key links add the `from`/`to`/`via`
// endpoints. One item type covers both lists, so the decode reads the whole
// union and folds any other key into Raw rather than dropping it.
var mustHaveItemKeys = []string{"path", "provides", "from", "to", "via"}

// decodeMustHaveItems decodes an artifacts or key_links list in either observed
// shape into the one item type. A string item becomes an item whose Path and
// Raw both carry the text, so no source text is lost and a consumer can tell
// the shapes apart by reading Raw against the structured fields.
func decodeMustHaveItems(v any) []MustHaveItem {
	switch t := v.(type) {
	case nil:
		return []MustHaveItem{}
	case []any:
		out := make([]MustHaveItem, 0, len(t))
		for _, item := range t {
			out = append(out, decodeMustHaveItem(item))
		}
		return out
	default:
		return []MustHaveItem{decodeMustHaveItem(v)}
	}
}

// decodeMustHaveItem decodes one item. A map item reads the union's scalars
// into their fields and stores every key this model does not name in Raw as
// `key: value` lines, in sorted order so the rendering is deterministic.
func decodeMustHaveItem(v any) MustHaveItem {
	m, ok := v.(map[string]any)
	if !ok {
		s := log.Sanitize(scalarString(v))
		return MustHaveItem{Path: s, Raw: s}
	}
	item := MustHaveItem{
		Path:     log.Sanitize(scalarString(m["path"])),
		Provides: log.Sanitize(scalarString(m["provides"])),
		From:     log.Sanitize(scalarString(m["from"])),
		To:       log.Sanitize(scalarString(m["to"])),
		Via:      log.Sanitize(scalarString(m["via"])),
	}
	keys := make([]string, 0, len(m))
	for key := range m {
		if !knownMustHaveKey(key) {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return item
	}
	sort.Strings(keys)
	raw := make([]string, 0, len(keys))
	for _, key := range keys {
		raw = append(raw, key+": "+log.Sanitize(scalarString(m[key])))
	}
	item.Raw = strings.Join(raw, "\n")
	return item
}

// knownMustHaveKey reports whether a key has a field of its own on MustHaveItem.
func knownMustHaveKey(key string) bool {
	for _, known := range mustHaveItemKeys {
		if key == known {
			return true
		}
	}
	return false
}

// prohibitionStatements decodes a prohibitions list into its statement texts.
// The corpus's entry is a map carrying `statement` beside the producer's own
// `status`/`reason` bookkeeping; those siblings belong to the plan artifact,
// not to the published prohibition, so the statement text is what the model
// keeps.
func prohibitionStatements(v any) []string {
	switch t := v.(type) {
	case nil:
		return []string{}
	case string:
		return []string{log.Sanitize(t)}
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			if m, ok := item.(map[string]any); ok {
				out = append(out, log.Sanitize(scalarString(m["statement"])))
				continue
			}
			out = append(out, log.Sanitize(scalarString(item)))
		}
		return out
	default:
		return []string{log.Sanitize(scalarString(v))}
	}
}

// decodeSummaryCoverage decodes the coverage list: each entry's identity, its
// per-entry verification records, and its human-judgment flag — decoded at the
// position the artifacts put it, per coverage entry — with its rationale. A
// non-map entry keeps its string form as the description rather than
// disappearing.
func decodeSummaryCoverage(v any) []SummaryCoverage {
	list, ok := v.([]any)
	if !ok {
		return []SummaryCoverage{}
	}
	out := make([]SummaryCoverage, 0, len(list))
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			out = append(out, SummaryCoverage{Description: log.Sanitize(scalarString(item))})
			continue
		}
		out = append(out, SummaryCoverage{
			ID:            log.Sanitize(scalarString(m["id"])),
			Description:   log.Sanitize(scalarString(m["description"])),
			Requirement:   log.Sanitize(scalarString(m["requirement"])),
			Verification:  decodeSummaryVerification(m["verification"]),
			HumanJudgment: asBoolPtr(m["human_judgment"]),
			Rationale:     log.Sanitize(scalarString(m["rationale"])),
		})
	}
	return out
}

// decodeSummaryVerification decodes one coverage entry's verification records.
// `status` is the field V9 names; `kind` and `ref` are read beside it because
// every sampled artifact carries them and dropping them would narrow the decode
// for no reason.
func decodeSummaryVerification(v any) []SummaryVerification {
	list, ok := v.([]any)
	if !ok {
		return []SummaryVerification{}
	}
	out := make([]SummaryVerification, 0, len(list))
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			out = append(out, SummaryVerification{Ref: log.Sanitize(scalarString(item))})
			continue
		}
		out = append(out, SummaryVerification{
			Kind:   log.Sanitize(scalarString(m["kind"])),
			Ref:    log.Sanitize(scalarString(m["ref"])),
			Status: log.Sanitize(scalarString(m["status"])),
		})
	}
	return out
}

// artifactFrontmatter reads an artifact's bounded frontmatter region and
// translates the read's state into the exactly-one problem each damage class
// produces.
//
// The state comes from classifyFrontmatterHead (frontmatter.go), which can make
// the distinction SplitFrontmatter cannot: a document that simply has no
// frontmatter is a state and owes nothing, while a fence that opened without
// closing — inside the file (unterminated) or inside the cap (truncated) — is
// damage and produces one problem. An error is a read that produced no bytes at
// all; the caller turns it into an `unreadable` problem, and the callers here
// never see a raw read error from a context where the file was already proven
// regular.
func artifactFrontmatter(path string) (raw []byte, problem *Problem, err error) {
	raw, state, err := readFrontmatter(path)
	if err != nil {
		return nil, nil, err
	}
	switch state {
	case fmRegion:
		return raw, nil, nil
	case fmTruncated:
		p := truncatedFrontmatterProblem(path)
		return nil, &p, nil
	case fmUnterminated:
		p := malformedFrontmatterProblem(path)
		return nil, &p, nil
	}
	return nil, nil, nil
}

// refuseName records the exactly-one problem a refused directory entry produces,
// the entry-level counterpart of treeScan.refuseEntry: the entry is skipped and
// `unreadable` at high severity is reported for it, because the tree presented
// an artifact the parse could not read. The reported path is assembled from the
// directory's own relative spelling and the entry name, so the refusal path
// itself never hands untrusted text to filepath.Join.
func refuseName(dir, name, reason string) Problem {
	rel := planningRel(dir) + "/" + name
	return newProblem(rel, KindUnreadable, SeverityHigh, "%s %s; skipped", rel, reason)
}

// classifyFrontmatterRegion reads an artifact's bounded frontmatter region for a
// reader that does not decode fields through it — ROADMAP.md and STATE.md, the
// two documents whose frontmatter is classified but never interpreted — and
// returns the region plus the exactly-one problem for each damage class: a fence
// that opened without closing, a region that does not decode as YAML, a region
// that outran the read cap, and a read that failed.
//
// A nil region with no problems is a state, never damage: a document with no
// frontmatter at all and an empty file both answer the same way (03-01's LOCK).
// The region is returned so a caller that re-reads its scalars from raw text can
// do so.
func classifyFrontmatterRegion(path string) (raw []byte, problems []Problem) {
	raw, problem, err := artifactFrontmatter(path)
	switch {
	case err != nil:
		rel := planningRel(path)
		return nil, []Problem{newProblem(rel, KindUnreadable, SeverityHigh, "read %s: %v", rel, err)}
	case problem != nil:
		return nil, []Problem{*problem}
	case raw == nil:
		return nil, nil
	}
	if _, derr := decodeFrontmatter(raw); derr != nil {
		return nil, []Problem{malformedFrontmatterProblem(path)}
	}
	return raw, nil
}

// planningRel renders a path relative to the `.planning` directory it lives
// under — the spelling every problem in this package reports — without the
// decoder needing the project root the walk owns.
func planningRel(path string) string {
	slash := filepath.ToSlash(path)
	if i := strings.LastIndex(slash, "/"+relPlanning+"/"); i >= 0 {
		return strings.TrimPrefix(slash[i:], "/")
	}
	return slash
}
