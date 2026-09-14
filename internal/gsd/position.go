package gsd

// derivePosition computes the recap's two derived position pointers over an
// inventory the caller has already ordered canonically (sortPhases).
//
// It is a pure derivation over an already-collected slice — no I/O, no map
// iteration, deterministic — and it is the single implementation of the rule:
// Current is the first phase that is not complete, LastComplete is the last
// phase that is. Phase 4 renders these same two fields off the same model, so
// a second derivation anywhere would be a second answer to one question (D-01).
//
// The walk is order-based, not adjacency-based: a gap in the inventory — an
// early phase incomplete while later ones are complete — leaves Current at that
// early phase rather than clearing it, because the recap reports where the
// project is, not whether its history is contiguous.
//
// Nil is meaningful in all three degenerate cases and is never replaced by a
// placeholder phase: an all-complete inventory has no current phase, an
// inventory with nothing complete has no last-complete phase, and an empty
// inventory has neither. The returned pointers ALIAS the input slice's own
// elements, never copies, so a consumer compares them by pointer identity
// against &phases[i] rather than by re-running the rule.
//
// State.CurrentPhase is deliberately not an input. STATE.md's own claim is kept
// on State beside this derived answer so a divergence stays visible to Phase 4
// as a diagnostic, instead of being resolved silently here.
func derivePosition(phases []Phase) (current, lastComplete *Phase) {
	for i := range phases {
		if phases[i].Complete {
			lastComplete = &phases[i]
			continue
		}
		if current == nil {
			current = &phases[i]
		}
	}
	return current, lastComplete
}
