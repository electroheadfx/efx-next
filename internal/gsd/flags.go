// This file is the D-13 roll-up: the per-entity flags and the counts they sum
// to. Every number here is a derivation over an already-collected set — the
// decoded plans, the phase's own problems, the classified status — and never a
// re-read of a file, so a displayed count and a counted artifact can never come
// from two decodes (D-01).
//
// Its shape is the log tier's window.Slice (internal/log/window.go:21-38):
// deterministic, table-testable, documented for whether the result is a copy,
// and pure. The counts are plain ints rather than a richer type because their
// only consumer is a render.
package gsd

// Flags is one entity's D-13 counts. The zero value is the honest answer for
// an entity with no plans, no verification, no UAT and no drift: every count is
// "how many of the artifacts that exist say so", never "how many were expected
// to".
type Flags struct {
	// HumanCheckpoints counts plans that declared `autonomous: false`. A plan
	// whose source wrote no `autonomous` key is not a checkpoint: absent is not
	// false (the pointer's whole purpose on Plan.Autonomous).
	HumanCheckpoints int
	// VerificationFailures counts the phase's verification when its raw status
	// is a member of verificationFailureStatus — exactly `gaps_found` and
	// `failed_superseded`. `verified` and an unrecognised status are not
	// failures.
	VerificationFailures int
	// BlockedUAT counts UAT items whose head (resultHead) is `blocked`. A
	// bracket-annotated or `⚠`-prefixed blocked item counts; a
	// `superseded_deferred` item does not.
	BlockedUAT int
	// UnknownValues counts the `vocabulary` problems the phase carries: one per
	// value the classifier did not recognise, which is what makes the drift
	// visible in the envelope as a number and not only as a list.
	UnknownValues int
}

// phaseFlags derives one phase's counts from the phase and the problem list its
// own decode produced. problems is the slice decodePhaseDir accumulated for
// this phase, not the model's whole list: a project-level problem is not a
// phase's drift.
//
// It returns a value, never a pointer, and the phase it is given is not
// modified — Flags is the caller's to place.
func phaseFlags(p Phase, problems []Problem) Flags {
	var flags Flags
	for i := range p.Plans {
		if p.Plans[i].Autonomous != nil && !*p.Plans[i].Autonomous {
			flags.HumanCheckpoints++
		}
	}
	if p.Verification != nil && verificationFailureStatus[normalizedValue(p.Verification.Status)] {
		flags.VerificationFailures++
	}
	if p.UAT != nil {
		for i := range p.UAT.Items {
			if isBlockedResult(resultHead(p.UAT.Items[i].Result)) {
				flags.BlockedUAT++
			}
		}
	}
	for i := range problems {
		if problems[i].Kind == KindVocabulary {
			flags.UnknownValues++
		}
	}
	return flags
}

// projectFlags is the field-wise sum of the phases' flags. It reads the phases'
// stored Flags rather than recomputing them, so the project total and the
// per-phase numbers are the same numbers added up and can never disagree — the
// one-source rule the per-phase counts already hold internally.
//
// It returns a copy: the result shares nothing with the phases it summed.
func projectFlags(phases []Phase) Flags {
	var flags Flags
	for i := range phases {
		flags.HumanCheckpoints += phases[i].Flags.HumanCheckpoints
		flags.VerificationFailures += phases[i].Flags.VerificationFailures
		flags.BlockedUAT += phases[i].Flags.BlockedUAT
		flags.UnknownValues += phases[i].Flags.UnknownValues
	}
	return flags
}

// severityCounts counts a problem list by severity. It is the ladder made
// visible in the envelope: a consumer reads the three numbers instead of
// reducing the list itself, and a rule that starts emitting a new severity
// without being counted here shows up as a total that does not add up.
func severityCounts(problems []Problem) (low, medium, high int) {
	for i := range problems {
		switch problems[i].Severity {
		case SeverityLow:
			low++
		case SeverityMedium:
			medium++
		case SeverityHigh:
			high++
		}
	}
	return low, medium, high
}
