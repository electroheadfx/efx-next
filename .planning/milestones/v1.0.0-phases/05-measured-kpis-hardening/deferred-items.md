# Deferred Items — Phase 05 (measured-kpis-hardening)

Out-of-scope discoveries logged during execution. Not fixed here.

## Found during 05-01

- **`TestFollowWatcherDeathIsLoud` (`test/follow_integration_test.go:566`) is flaky under full-suite load.** Observed once during 05-01's full-module run (the 3-second output window, 3.16s) and green in isolation (`go test ./test/ -run TestFollowWatcherDeathIsLoud` → ok, 0.74s) and on the `./test/` re-run (69.456s). Pre-existing phase-01 `--follow` timing; no file 05-01 touched. Already recorded in `02-`/`03-`/`04-deferred-items.md`. Not fixed (scope boundary). Possible fix later: widen the 3-second output window or poll instead of sleeping.

- **`.planning/milestone.lock` appears untracked at the repository root of `.planning/`.** A GSD runtime artifact (session id + pid), the same class as `.planning/state.json`. Left uncommitted throughout 05-01; nothing in the plan's tests reads it.
  status: acknowledged

## Found during 05-04

- **`internal/measured/model.go`'s package doc still says "nothing here performs I/O".** It has been false since 05-03 (whose `config.go` calls `os.ReadFile` and whose `runner.go` spawns processes) and is false again for `loc.go`, which runs `git cat-file --batch` and reads a commit's blobs through it. The sentence was written when the package held only value types. Not fixed here: `model.go` is not in 05-04's `files_modified` set and the divergence predates this plan. The doc's other claim — "nothing here is imported by internal/gsd" — is still true, and is the structural one the package exists for. Worth a one-line correction in whichever plan next touches that file; 05-05 adds the model's measured state and is the natural candidate.
  status: acknowledged

## Found during the 05 code review (INFO — no gap plan claims either)

- **IN-01 — `internal/measured/loc.go:157`: `hasOverlongLine`'s parameter `cap` shadows the predeclared builtin.** Nothing is wrong today — the function is short and never calls it — and the `>=` boundary is deliberate and documented (`loc.go:143-156`). Not fixed in the gap-closure round: no gap plan touches `loc.go` and the finding is INFO. Cheap fix when that file is next opened: rename the parameter to `limit` at `loc.go:157` and its call sites `:161`, `:163`, `:191`.

- **IN-02 — a tracked symlink (mode `120000`) or gitlink (mode `160000`, a submodule) leaves the figure with no record, against `LOCResult`'s own exhaustiveness claim.** `git.HeadTree` yields only `100644`/`100755` and documents that choice; the claim on the other side is `loc.go:208-211` ("Every way a file can fall out of the totals is recorded in the result…") and `loc.go:66-70`, where the four lists are presented as the transparency requirement made structural. A submodule path falls out in a fifth way that appears in none of the four lists, so the measured line's `left out:` clause is not the complete account it reads as. The numbers are right — the impact is transparency only, and 05-VERIFICATION row 22 did not falsify on it. Not fixed in the gap-closure round: no gap plan touches `loc.go` or `head_tree.go`. Cheap fix when either file is next opened: widen the `loc.go:208-211` claim (a symlink or gitlink is not a regular file and is not offered as one — see `git.HeadTree`), or record the omission as a fifth value the way the other four are.
  status: acknowledged

## Found during the 05 UI audit (advisory — neither is a gap plan, neither was charged against the phase)

- **UA-01 — the build row is the only measured row without the `counted` provenance marker.** `measuredRunRow` composes its prefix as `render.RecapIndent + kind.label() + ": "` (`recap.go:1764`) while the loc and git rows lead with `measuredMarker` (`recap.go:1643-1644`, `recap.go:1719-1720`); frozen as `  build: 3 errors · generic · 2 minutes ago` in `golden-recap-measured-build-80x24.golden:22`. This contradicts `05-06-SUMMARY.md:253` ("the run's own figure carries the same provenance marker"). The impact is the D-17/KPI-06 provenance rule on one of three rows — a reader whose pane cannot show the `Measured` heading meets no marker on the run row. Cheap fix when `recap.go` is next opened: lead the run prefix with `measuredMarker`, or record a decision that the classification's method value supersedes the marker, and regenerate that golden.

- **UA-02 — the recap body's viewport soft wrap is character-based, so words break mid-word at every narrow width.** `bubbles/v2@v2.2.1`'s viewport computes line height from cell width and cuts at that column, so the frozen frames carry `Att`/`ention` and `state:`/`2/4` (`golden-recap-measured-45x24.golden:14-16, 21-23`), `unr`/`esolved` at 80 (`golden-recap-measured-80x24.golden:19-20`) and `creat`/`e them` (`golden-recap-empty-80x24.golden:3-4`). Every wrapped prose line — including the shortfall clauses and the failure statements phase 5 added — is read mid-word exactly where the pane is narrowest. Cheap fix when `recap.go` is next opened: word-wrap the published lines with `x/ansi`'s `Wordwrap` at the band width before `recapPublish` hands them to the viewport, re-applied on `WindowSizeMsg`, then regenerate the affected goldens. The recap's decision to wrap rather than pan (D-04) is preserved either way.

*The audit's one BLOCKER — the git row unreachable at 45x24 — is `.planning/WINDOWS.md` entry #36, already open and tracked as a Phase 5 UAT call. The audit rediscovered it independently (it was not given WINDOWS.md); it is not a new finding and is deliberately not restated above.*
  status: acknowledged

## Found during the post-gap-closure UI audit (05-11/05-12 re-audit — advisory, no gap plan claims any)

- **W-10 — the fold's column ratio is not a floor, so 60–78 cells reads worse than 59.** `columns.go:61-72` splits `(body-gap)*3/5`, which at the low end of the two-column range gives both columns less than the 42-cell git figure (that figure has zero slack even at 80), and collapses prose into a 22–30-cell ribbon — narrower than the stacked frame the pane one cell below renders. The fold is a cliff for a quality the stacked path never had. Cheap fix when `columns.go` is next opened: make the threshold a *floor* the columns must each clear (raise it until the left column fits the widest figure whole), rather than a fixed boundary the ratio then divides.

- **W-11 — at 45×24 the fold leaves Attention below the band with no affordance.** Measured+Position+Phases now exactly consume the 45×24 band, so Attention is off-frame with no scrollbar and no footer offset to say so, and `j` carries two invisible roles (walk the cursor / scroll the band). Not a reach defect — the walk gate passes — but a reader cannot tell there is more below. Cheap fix: a footer offset field for the recap root (the log view already has one), or a fold/expand affordance.

- **W-12 — folded continuations drop the row's own 2-cell indent.** `columns.go:86-95` continues a wrapped row at the column's left edge instead of under its content, so bullets are ragged (cell 48 against cell 50 at 80 wide). Cheap fix: carry the row's leading indent onto its continuation lines.

- **W-13 — the marker replaces the card's left rail, opening the box on a selected run card.** The rail-aware marker (05-11 Task 1 step 4) swaps the leading two cells, which on a card row *is* the rail — so a selected card loses its left border where the cursor sits. No golden freezes a selected run card, so this is unfrozen and easy to regress. Cheap fix: compose the cue marker *beside* the card rather than over it, or freeze the selected frame as a golden.

- **W-14 — `measuredMarker`'s doc comment and `05-06-SUMMARY.md:253` still contradict the shipped marker-less run row.** This is UA-01 (above) seen from the audit's side: the divergence itself was accepted by UAT test 7 and recorded by 05-11 as a decision, but the two prose statements that assert the opposite were never corrected. Cheap fix when either file is next opened: update the comment and the summary line to state the accepted divergence.
  status: acknowledged
