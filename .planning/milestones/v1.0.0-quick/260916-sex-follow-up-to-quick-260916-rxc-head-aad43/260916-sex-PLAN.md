---
phase: quick-260916-sex
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/tui/recap.go
  - internal/tui/recap_test.go
  - internal/tui/recap_layout.go
  - internal/tui/columns.go
  - internal/tui/columns_test.go
  - internal/tui/testdata/golden-recap-plan-80x24.golden
  - internal/tui/testdata/golden-recap-plan-112x18.golden
autonomous: true
requirements: [RECAP-02]
estimate:
  tokens: 40000
  raw_tokens: 40000
  tasks: 2
  confidence: low
must_haves:
  truths:
    - "The plan page's first band is 1/2, not 3/4: at 112x18 and 80x24 the Execution box and the Status box are the same width — 55 and 39 cells of drawn box (interiors 53 and 37), the same widths the must-haves and the summary already take one band down."
    - "The band row allocation is untouched: the weights stay 2:3, so the minimum-seating arithmetic and the degrade boundary 260916-rxc established are the size they are — 112x18 seats [6 8] with four blocks, 112x16 still draws at [6 6], 112x15 still degrades to the focused block alone."
    - "The one consequence is stated rather than silently accepted: at 80x24 the Execution pair no longer seats — the box's content column is 35 cells and the pair (24 + 1 + 15 = 40) does not fit, so the block draws one fact per line — while at 112x18 it still seats on one line in the grid's 30/20 cells. Both readings are asserted, and the 80-cell trade is recorded as a finding in the SUMMARY."
    - "No page other than the plan page moves: the two plan goldens are the only testdata changes and each of their digests is re-recorded beside its reason (the 80x24 entry sits in two tables), while the phase, KPI, measured, build-output and log digests stand exactly as they are."
    - "The frames record the change rather than being regenerated blind: both bands now split at the same x, so the placed-column pins read 2 (origins 0 and 41 at 80 cells, 0 and 57 at 112), the ratio prose names 1/2, and `internal/render`'s bytes are untouched."
    - "The live pane confirms the halves: the pty probe at 112x18 against the rebuilt binary draws the Execution and Status boxes at equal width across the two-cell gap."
  artifacts:
    - "internal/tui/recap.go — the plan page's first band at {weight: 2, num: 1, den: 2}, its doc comment naming the page's column shape"
    - "internal/tui/recap_test.go — the re-aimed pins and legs (the two placed-column pins, the two-across leg at the size where the pair seats, the cannot-seat leg's arithmetic, the absent pair at 80, the hostile row read where it is drawn whole), the frozen 80x24 trade stated in a leg, and the three re-recorded digest literals"
    - "internal/tui/testdata/golden-recap-plan-80x24.golden and golden-recap-plan-112x18.golden — the two frames the ratio moves, band 0 only"
    - "internal/tui/recap_layout.go, internal/tui/columns.go, internal/tui/columns_test.go — the prose that cited the old geometry re-aimed to the geometry that holds"
  key_links:
    - "recapPlanPage's bands (recap.go:1723-1726) -> recapBandLayouts -> recapColumns -> columnWidthsN(band width, columnGap, num, den): the band's ratio is the only column input, so this one literal is the whole of the column change"
    - "the column width -> recapPlaceBlock (:683, interior = w - render.BoxInset) -> recapBlockContent's pair decision (:729, columnWidthsSplit(interior, recapFactGap)): the 1/2 column is what makes the Execution pair's 40 cells miss at 80 and fit at 112"
    - "golden-recap-plan-80x24.golden <- the writer in TestRecapPlanPage (:5913) <- the digest tables (:1675 and :3314): the frame is re-recorded, the digest is asserted, and a later regeneration that moved anything else fails both"
    - "the pty probe <- the rebuilt binary: the one reading that comes from a real pane rather than from a test seam"
---

<objective>
Make the plan page's first band split in half: Execution (1/2) beside Status (1/2), the request this quick is. HEAD aad4310 draws band 0 at 3/4 — `recapPlanPage`'s bands are `{weight: 2, num: 3, den: 4}` and `{weight: 3, num: 1, den: 2}` (internal/tui/recap.go:1723-1726) — so the Execution box is 58 cells wide at 80 and 82 at 112 while the Status box beside it is 20 and 28. Band 1 (`Must haves | Summary`) already splits at 1/2 and is the shape band 0 is being brought to.

**The change is one ratio.** `recapPlanPage`'s band 0 becomes `{weight: 2, num: 1, den: 2}`; the weights (2 and 3) and band 1 are untouched, so the band-row allocation cannot move — the minimum-seating arithmetic from 260916-rxc reads the weights alone, and the column split is the band's own `num/den`.

**One consequence, measured and surfaced rather than silently accepted.** The facts grid inside the Execution box splits its content column three fifths/two fifths (`columnWidthsSplit` -> `columnWidthsRatio(interior, recapFactGap, 3, 5)`) and the fixture's pair — `Depends on: 01-01, 01-02` at 24 cells beside `status: planned` at 15 — needs 24 + 1 + 15 = 40 cells of interior. At 112 the 1/2 column is 55 cells wide, its content column 51, the split's cells 30 and 20: the pair seats on one line, exactly as it does today. At 80 the column is 39 cells, the content column 35, the split's cells 20 and 14: the pair does NOT seat (24 > 20), so the block draws one fact per line instead of one line. No ratio could seat it there — the two facts need 40 cells and the box has 35 — and the 80x24 frame is frozen, so the trade is asserted in a leg and written into the SUMMARY as a finding. This is the acceptance's own instruction: surface it, do not fix it by inventing scope (a shorter label or a different grid ratio are product decisions this quick does not take).

Purpose: the user asked for equal halves on the plan page's first row; the plan page is where a plan's dependencies and its status are read, and the two boxes are peers — the status block is not a quarter-width footnote beside the execution facts.
Output: the ratio at `internal/tui/recap.go:1724`; the re-aimed pins, legs and digest literals in `internal/tui/recap_test.go`; the two moved goldens; the prose in `internal/tui/recap_layout.go`, `columns.go` and `columns_test.go` re-aimed to the geometry that holds; `go test ./... -count=1` green.

Deliberately NOT in scope (do not "fix" while here): the pair grid's 3/5 (`columnWidthsSplit`, which the Execution grid and no other surface reads) and its one-cell `recapFactGap`; the two bands' weights and therefore the minimum-seating allocation and the single-block degrade law; the root's 3/5 budget, `internal/render`'s builders, the text mode, and every page that is not the plan page. A follow-up that wants the pair to seat at 80 cells must narrow the facts themselves (the grid's cells are 20 and 14 there) — a product decision, routed as the finding this plan records.
</objective>

<execution_context>
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/workflows/execute-plan.md
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/STATE.md
@.claude/CLAUDE.md
@internal/tui/recap.go
@internal/tui/recap_test.go
@internal/tui/recap_layout.go

Read these regions rather than whole files; the anchors below were measured against the live tree at HEAD aad4310.

**The ratio and the page (task 1):**
- `internal/tui/recap.go:1714-1721` — `recapPlanPage`'s doc comment (the head, the two bands and the four blocks); `:1723-1726` — the bands: `{weight: 2, num: 3, den: 4}` at :1724 (band 0) and `{weight: 3, num: 1, den: 2}` at :1725 (band 1); `:1727-1774` — the four blocks (Execution `band: 0, column: 0, primary, pair`; Status `band: 0, column: 1`; Must haves `band: 1, column: 0`; Summary `band: 1, column: 1`).
- `internal/tui/recap.go:1822-1830` — `recapPlanExecution`, the two rows the pair is: `Depends on:` + the joined list, and `status:` + the figure.
- `grep -n 'bands:' internal/tui/recap.go` returns :1723 alone: the plan page is the only page declaring bands, so no other page reads a ratio from this literal.

**The column arithmetic the ratio feeds (task 1):**
- `internal/tui/recap_layout.go:408-428` — `recapBandLayouts` calls `recapColumns(grouped[i], width, bands[i].num, bands[i].den)`; `:437-470` — `recapColumns` folds to one column below `twoColumnWidth` and otherwise opens one column per `spec.column`, splitting two of them through `columnWidthsN`.
- `internal/tui/columns.go:99-140` — `columnWidthsN`: the two-column arm is `columnWidthsRatio(body, gap, num, den)`; `:73-84` — `columnWidthsRatio`: `left = (body - gapCells) * num / den` floored, `right` the rest. `internal/tui/view.go:84` — `columnGap = "  "` (two cells).
- `internal/tui/recap_layout.go:679-690` — `recapPlaceBlock`: `interior := max(1, w-render.BoxInset)` (:683); `internal/render/box.go:50` — `BoxInset = 4` (two rails, two cells of padding each side); `:45` — `BoxRail`.
- `internal/tui/recap_layout.go:703-750` — `recapBlockContent`: `left, right, ok := columnWidthsSplit(interior, recapFactGap)` (:729) and the pair's rule — both texts must fit their cells or the pair stays two lines, each wrapped to the interior (:733-742). `recapFactGap` is the one-cell constant at :114 (its comment at :105-113).

**The measured arithmetic (the numbers the legs and the fidelity check assert):**
| pane | band-0 columns | box | content column | grid cells | the fixture's pair (24 + 1 + 15) |
|---|---|---|---|---|---|
| 80x24, today (3/4) | 58 / 20 | 58 | 54 | 31 / 22 | seats -> one line |
| 80x24, after (1/2) | 39 / 39 | 39 | 35 | 20 / 14 | does not seat (24 > 20) -> two lines |
| 112x18, today (3/4) | 82 / 28 | 82 | 78 | 46 / 31 | seats -> one line |
| 112x18, after (1/2) | 55 / 55 | 55 | 51 | 30 / 20 | seats (24 <= 30, 15 <= 20) -> one line |
| 61x24, after (1/2) | 29 / 30 | 29 | 25 | 14 / 10 | does not seat -> two lines (today's 44-wide box: content 40, cells 23/16 — also two lines) |

The pair's seating law, stated once: it needs 40 cells of content column, and the 3/5 grid needs 41 of them (3/5 of 40 floors to 23, one short of the 24-cell dependency fact) — so a 1/2 column reaches it at 45 cells of box, a frame 92 cells or wider. At 80 the box has 35 and no ratio seats it.
The band heights do not move: at 112x18 the leftover is 14 and the bands seat [6 8]; at 80x24 the leftover is 20 and they seat [8 12] (both above the minimums, so the weight split's own output).

**The test surfaces the ratio moves (task 1):**
- `internal/tui/recap_test.go:5908-5950` — "the plan frame is frozen at 80x24": the writer at :5913 (`goldenBytes(t, "golden-recap-plan-80x24", got, render.Profile{})`), the frame substrings at :5915-5941 (the `Depends on:` comment at :5929-5930), and the placed-column pin at :5944-5948 (`placedColumnCount ... != 3`, its comment naming origins 0, 60 and 41).
- `:5952-6030` — "a short pane draws the whole plan page": the writer at :5962 (`golden-recap-plan-112x18`), the four-block and band assertions (unchanged), and the placed-column pin at :5995-5999 (`!= 3`).
- `:6043-6068` — "the execution facts lay two across the box" (renders 80x24 at :6046, asserts one drawn line and the right fact at cell `31 + recapFactGap`).
- `:6070-6098` — "a pair the cells cannot seat draws one fact per line" (renders 61x24 at :6080, asserts two drawn lines and the second fact at the interior's first cell; its comment carries the stale 3/4 arithmetic at :6071-6077).
- `:6192-6248` — "an absent wave and autonomy read as absent, not as defaults": renders 80x24 at :6223, asserts the Execution pair's ONE line at :6219-6233 (the absent pair is `Depends on: none` at 16 and `status: not declared` at 20) and reads the Status box's wrapped facts at :6234-6242.
- `:6250-6289` — "hostile frontmatter reaches the page sanitized": sets the model to 80x24 at :6261 and reads the joined dependency row (44 cells) out of the Execution block's content at :6285-6288.
- Helpers the legs read: `placedColumnCount` (:1179), `drawnBlockLines` (:5766, which cuts the box's rails away — its cells are the content column's), `drawnCellColumn` (:5795), `placedBlock` (:1148), `renderRecapFrame` (:600), `goldenBytes` (`internal/tui/golden_test.go:143-172`, `-update` at :26).

**The digest tables (task 1):** there are three, and the plan page's bytes are recorded in two of them.
- `:1335` — `TestJoinedFrameIntegrity`, its frozen map at :1656: `"golden-recap-plan-80x24.golden"` at :1675 (`9f3dda28...`) and `"golden-recap-plan-112x18.golden"` at :1682 (`d083da90...`).
- `:1727` — `TestRecapFoldBoundary`: its table (:1786) carries the 45x24 and 30x10 frames and NOTHING of the plan page — it must stay untouched.
- `:3059` — `TestRecapKPIRules`, its "the frames this plan did not move are byte-identical" subtest at :3282 and its map at :3290: the plan page is its documented exception, `"golden-recap-plan-80x24.golden"` at :3314 (`9f3dda28...`) — the SAME 80x24 literal as :1675, which is why the 80-cell frame's re-record is two edits and not one.

**The prose that cites the old geometry (task 2):**
- `internal/tui/recap_layout.go:105-113` — `recapFactGap`'s comment: "its interior is 54 cells at the 80-cell layout, splitting 31 and 22 ... the fixture's joined dependencies at 24 cells and its status at 15". Keep its `Do not "fix" it to columnGap.` sentence.
- `internal/tui/columns.go:15-19` — the ratio paragraph: "the waves page splits its two boxes evenly, and the plan page's two rows split at three quarters and one half".
- `internal/tui/columns_test.go:15-17` and `:44-59` — the prose ("1/2 is the waves page's band and 3/4 the plan page's first row", "1/2 is the waves page's 39/39 and 3/4 the plan page's first row's 58/20") and the ratio legs table (`{80, 3, 4, 58, 20}` and `{61, 3, 4, 44, 15}` are pure arithmetic — the numbers are right, only the claim that a page declares 3/4 is gone).

**The verification tooling (task 2's live check):** `/tmp/ptyenv/bin/python3 /tmp/efx_probe.py <cols> <rows> "<key steps>"` drives the real binary in a pty under pyte and prints the screen as `NN|line` rows (`rstrip`ed, one character per cell). Keys: Tab enters the recap from the log view, j/k move, Enter descends, tab cycles blocks, Esc up. Plan 04-01 of this repository's live tree is reached with `\t:2.5;j:0.4;j:0.4;j:0.4;\r:2.5;j:0.4;\r:2.5`. Rebuild first: `go build -o /tmp/efx-next-bin ./cmd/efx-next`.
</context>

<tasks>

<task type="auto">
  <name>Task 1: The plan page's first band is 1/2 — the ratio, the frames it moves, and the digests that record them</name>
  <files>internal/tui/recap.go, internal/tui/recap_test.go, internal/tui/testdata/golden-recap-plan-80x24.golden, internal/tui/testdata/golden-recap-plan-112x18.golden</files>
  <action>
(1) `internal/tui/recap.go` — the one ratio, and the doc sentence that names the page's shape.
   - `:1724`: `{weight: 2, num: 3, den: 4}` becomes `{weight: 2, num: 1, den: 2}`. Change nothing else in the slice: band 1 keeps `{weight: 3, num: 1, den: 2}`, and the weights 2 and 3 are what the row allocation reads, so no band height anywhere can move.
   - `recapPlanPage`'s doc comment (:1714-1721) gains one sentence stating the page's column shape now that both rows are halves: the Execution box is as wide as the Status box beside it, as the must-haves are as wide as the summary. Do not restate the arithmetic there — the band literal carries it.

(2) `internal/tui/recap_test.go` — re-aim every pin whose number or claim follows from the ratio, and none whose claim does not.
   - `:5944-5948` (the frozen 80x24 leg): the pin becomes `placedColumnCount ... != 2`, with the comment rewritten: both bands split at the same ratio now, so the page's drawn blocks start at two distinct cells — 0 and 41 (a 39-cell box plus the two-cell gap) — where the 3/4 band used to put a third origin at 60. Keep the surrounding leg (the substrings, `assertRecapFits`) as it is.
   - `:5995-5999` (the short-pane 112x18 leg): the same pin becomes `!= 2` with the same reading — origins 0 and 57 (55-cell boxes).
   - `:6043-6068` ("the execution facts lay two across the box"): render at 112x24 instead of 80x24 (`renderRecapFrame(t, m, 112, 24)`) — the size where the pair seats — and re-aim the comment to the arithmetic that holds: the Execution box is 55 cells, its content column 51, the grid's cells 30 and 20, and the fixture's two facts (24 and 15) both seat, so the pair is one drawn line. The right-fact assertion becomes `30 + ansi.StringWidth(recapFactGap)` — the same shape, the left cell's own width. State in the comment why the leg is no longer at 80: the pair needs 40 cells of content column and the 1/2 box gives 35 there.
   - `:6070-6098` ("a pair the cells cannot seat draws one fact per line"): keep the frame at 61x24 and its assertions (two lines, the second fact at the interior's first cell) — they hold — and rewrite the comment's arithmetic to the 1/2 ratio: the box is 29 cells, its content column 25, the grid's cells 14 and 10, so the 24-cell dependency fact does not seat. Drop the stale "64 is no longer this tier" comparison and replace it with the law the numbers obey: the pair needs 40 cells of content column, so no frame narrower than 92 cells seats it at 1/2 — this tier and the 80-cell tier are both under it.
   - `:6219-6233` ("an absent wave and autonomy..."): the absent pair is 16 and 20 cells and the 80-cell box's content column is 35, so the grid's right cell (14) no longer takes `status: not declared`. Rewrite the comment to that arithmetic and change the Execution assertion from one drawn line to two — `Depends on: none` on the first and `status: not declared` on the second, the same spellings read off the drawn lines. Then re-aim the Status-box sentence at `:6234-6237`: its content column at 80 cells is 35 now and its three facts fit whole, so the clause about facts wider than a 16-cell interior is gone; keep the reading itself (`strings.Fields(stripSGR(...))`), which is harmless on unwrapped content and still the right way to read the block's bytes.
   - `:6250-6289` ("hostile frontmatter reaches the page sanitized"): set the model to 112 cells (`m.width, m.height = 112, 24` at :6261) so the 44-cell joined dependency row is drawn whole inside the block's 51-cell content column, and say why in the comment: at 80 the 1/2 box's 35-cell column wraps that row and the fragment the leg reads is its prefix, so the leg reads it where the row reaches the frame intact. Its assertions stand unchanged.
   - `:5929-5931` (the frozen leg's `Depends on:` comment): re-aim the clause — the joined row is still the prefix the frame carries, but at 80 cells it is now read on the pair's first line rather than beside the status fact.
   - Add the trade to the frozen 80x24 leg so it is stated rather than inferred from the diff: assert that the Execution block's drawn content is TWO lines at 80x24 (via `drawnBlockLines`, the helper the other legs use) and put the arithmetic in the comment — the pair needs 24 + 1 + 15 = 40 cells of content column, the 1/2 box gives 35, so the grid's right cell (14) cannot take the 15-cell status fact. This is the leg that makes the consequence a recorded fact of the codebase; the SUMMARY records it as a finding.

(3) Regenerate the two frames with the package's own writer: `go test ./internal/tui/ -run 'TestRecapPlanPage' -update`. Then audit before going on, both audits on the working tree:
   - `git status --porcelain -- internal/tui/testdata/` names exactly the two plan goldens (` M internal/tui/testdata/golden-recap-plan-80x24.golden`, ` M internal/tui/testdata/golden-recap-plan-112x18.golden`) and nothing else. Any third path — a phase/KPI/measured/log frame, or a new file — is a defect to find, never a file to accept.
   - Band 0 only: `git diff -U0 -- internal/tui/testdata/golden-recap-plan-80x24.golden` is one hunk headed `@@ -4,8 +4,8 @@` (rows 4-11 are the band, rows 12-23 the must-haves/summary and rows 1-3 the head), and `git diff -U0 -- internal/tui/testdata/golden-recap-plan-112x18.golden` is one hunk headed `@@ -4,6 +4,6 @@` (rows 4-9 the band, rows 10-17 the second band). A hunk reaching row 12 (or row 10) means something outside band 0 moved; find the cause rather than re-recording.
   - Read the two diffs once by eye and confirm the reading: the Execution box is as wide as the Status box, and at 80 the facts stand one per line.

(4) Re-record the three digest literals from `shasum -a 256`, each with its reason clause extended in the house style (the new clause names this ratio change, what it moved and why):
   - `:1675` and `:3314` — `"golden-recap-plan-80x24.golden"`, the same new digest in both tables (a seventh reason at :1675: the first band now splits in half like the second; a further clause at :3314 for the same move). Leaving either at `9f3dda28...` fails the suite, which is the point of the pair.
   - `:1682` — `"golden-recap-plan-112x18.golden"` with its own clause (its second reason: the first band's 3/4 became 1/2, so the Execution box matches the Status box and the frame's band-0 rows moved).
   - `TestRecapFoldBoundary`'s table (:1786) is not edited: it carries no plan-page frame, and a plan-page digest appearing there would be the drift this note prevents.
  </action>
  <verify>
    <automated>go build ./...</automated>
    <automated>go test ./internal/tui/ -run 'TestRecapPlanPage|TestJoinedFrameIntegrity|TestRecapKPIRules' -count=1</automated>
    <automated>go test ./... -count=1</automated>
    <automated>S=$(git status --porcelain -- internal/tui/testdata/) && test "$(printf '%s\n' "$S" | sed -n '/./p' | wc -l)" -eq 2 && test -z "$(printf '%s\n' "$S" | grep -vE 'golden-recap-plan-(80x24|112x18)\.golden$')"</automated>
    <automated>D=$(git diff -U0 -- internal/tui/testdata/golden-recap-plan-80x24.golden) && test "$(printf '%s\n' "$D" | sed -n '/^@@/p' | wc -l)" -eq 1 && printf '%s\n' "$D" | grep -q '^@@ -4,8 +4,8 @@'</automated>
    <automated>D=$(git diff -U0 -- internal/tui/testdata/golden-recap-plan-112x18.golden) && test "$(printf '%s\n' "$D" | sed -n '/^@@/p' | wc -l)" -eq 1 && printf '%s\n' "$D" | grep -q '^@@ -4,6 +4,6 @@'</automated>
    <automated>D=$(git diff --name-only -- internal/render/) && test -z "$D"</automated>
    <automated>grep -q 'num: 1, den: 2' internal/tui/recap.go && ! grep -q 'num: 3, den: 4' internal/tui/recap.go</automated>
    <automated>test -z "$(gofmt -l internal/tui/recap.go internal/tui/recap_test.go)"</automated>
  </verify>
  <done>At 112x18 and 80x24 the plan page draws the Execution box and the Status box at the same width — 55 and 39 cells — with the must-haves | summary band exactly where it was; no band height moved, so 112x18 still seats [6 8], 112x16 still draws at [6 6] and 112x15 still degrades to the focused block alone. The two plan goldens are regenerated by the package's own writer and audited to be the only testdata changes, each in band 0's rows alone. The three digest literals are re-recorded with their reasons (the 80-cell frame's digest in both tables that carry it) and `TestRecapFoldBoundary` is untouched. The pair's seating is asserted where it holds (112) and its loss at 80 is asserted as the two lines the frozen frame draws, with the arithmetic in the comment. `go test ./... -count=1` is green, `internal/render` is untouched, and no dependency moved.</done>
</task>

<task type="auto" tdd="false">
  <name>Task 2: The prose that cited the 3/4 geometry is re-aimed, and the trade is read in a live pane</name>
  <files>internal/tui/recap_layout.go, internal/tui/columns.go, internal/tui/columns_test.go</files>
  <action>
(1) `internal/tui/recap_layout.go:105-113` — `recapFactGap`'s comment cites an interior that no longer exists ("54 cells at the 80-cell layout, splitting 31 and 22"). Re-aim it to the numbers that hold and to the fact that makes the constant's job harder now: the grid's content column is 51 cells at the 112-cell layout (splitting 30 and 20, where the fixture's 24-cell and 15-cell facts seat) and 35 at the 80-cell layout, where the pair's 40 cells do not fit and the block draws one fact per line — which is why the grid's ratio and this one-cell gap are worth their keep even when a narrow tier cannot seat a pair. Keep the `Do not "fix" it to columnGap.` sentence and the reason the cells are a table rather than the page's columns.

(2) `internal/tui/columns.go:15-19` — the header's ratio paragraph still names the plan page's two rows as "three quarters and one half". Re-word it: the waves page splits its two boxes evenly and the plan page's two rows now both split in half; the ratio stays a parameter because it is the band's property, and the paragraph is what states that. Do not change `columnWidthsSplit`'s three fifths (:59-61) or any arithmetic in this file.

(3) `internal/tui/columns_test.go` — the prose legs, not the arithmetic ones:
   - `:15-17`: "1/2 is the waves page's band and 3/4 the plan page's first row" — re-word so the plan page is named at the ratio it now declares (both its rows split in half).
   - `:44-59`: the same claim in the table's comment ("1/2 is the waves page's 39/39 and 3/4 the plan page's first row's 58/20") — re-word it and label the 3/4 legs honestly: they are a third ratio no page declares, kept so the floor is exercised away from the two the pages use. The legs' numbers (`{80, 3, 4, 58, 20}`, `{61, 3, 4, 44, 15}`) are correct arithmetic and stay; `{80, 1, 2, 39, 39}` is now both pages' leg and stays as it is.

(4) The live reading, against the real binary rather than the fixture: `go build -o /tmp/efx-next-bin ./cmd/efx-next`, then drive the probe at 112x18 —
`/tmp/ptyenv/bin/python3 /tmp/efx_probe.py 112 18 "\t:2.5;j:0.4;j:0.4;j:0.4;\r:2.5;j:0.4;\r:2.5"` — and confirm the band-0 rule row draws two equal-width boxes: the run below is the check (it reads the rule row pyte prints, one character per cell, and compares the two boxes' widths and the two-cell gap between them). If the tooling is absent the check is skipped, but its result belongs in the SUMMARY either way: it is the one reading that comes from a real pane, and it is the acceptance's own repro.

(5) Record the finding in the SUMMARY, stated so it can be routed: at 80x24 the Execution box's content column is 35 cells and the facts grid's cells are 20 and 14, so the pair (24 + 1 + 15 = 40) draws one fact per line where it drew one line before this quick; at 112x18 and wider it still seats. Note the two facts must narrow to fit 20 and 14 for the pair to seat at 80 (the status fact alone is 15, one over) — a labelling decision, not a ratio one, and not this quick's to take.
  </action>
  <verify>
    <automated>go test ./internal/tui/ -count=1</automated>
    <automated>go test ./... -count=1</automated>
    <automated>D=$(git diff --name-only -- internal/render/ internal/tui/testdata/) && test -z "$D"</automated>
    <automated>grep -rq '3/4' internal/tui/recap_layout.go internal/tui/columns.go internal/tui/columns_test.go && echo "stale 3/4 claim survives" && exit 1 || exit 0</automated>
    <automated>test -z "$(gofmt -l internal/tui/recap_layout.go internal/tui/columns.go internal/tui/columns_test.go)"</automated>
    <automated>_p=/tmp/efx_probe.py; if [ -x /tmp/ptyenv/bin/python3 ] && [ -f "$_p" ]; then go build -o /tmp/efx-next-bin ./cmd/efx-next && _f=$(/tmp/ptyenv/bin/python3 "$_p" 112 18 "\t:2.5;j:0.4;j:0.4;j:0.4;\r:2.5;j:0.4;\r:2.5" 2>/dev/null) && printf '%s' "$_f" | /tmp/ptyenv/bin/python3 -c 'import re,sys
rows=[m.group(2) for m in (re.match(r"\s*\d+\|(.*)", l) for l in sys.stdin) if m and m.group(2).startswith("┌") and "Execution" in m.group(2) and "Status" in m.group(2)]
assert rows, "the 112x18 frame carries no band-0 rule row"
r=rows[0]
j1=r.index("┐"); i2=r.index("┌", j1); j2=r.index("┐", j1)
assert j1 == j2-i2, ("the two band-0 boxes are not equal width", r)
assert i2 == j1+2, ("the boxes do not abut across the two-cell gap", r)
print("band 0 draws two equal boxes")'; fi</automated>
  </verify>
  <done>No prose in `internal/tui` claims the plan page splits at 3/4: `recapFactGap`'s comment carries the grid's cells as they are now (51/30/20 at 112, 35 at 80), `columns.go`'s header and `columns_test.go`'s ratio legs name the pages at the ratios they declare, and the 3/4 legs remain as arithmetic no page declares. The rebuilt binary in a real 112x18 pty draws the Execution and Status boxes at equal width across the two-cell gap, and the SUMMARY records the 80-cell trade (the pair draws one fact per line, with the two facts needing 20- and 14-cell columns to seat) as a finding. `go test ./... -count=1` is green, no testdata file moved in this task, and `internal/render` is untouched.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| a page's band ratio -> the frame's geometry | `num/den` is the band's only column input; a wrong literal silently re-cuts every block of the band, at every size, with no compile error to say so. |
| golden fixtures <-> digest tables | The two plan frames must move (band 0) and nothing else may; a regeneration wider than this quick's intent would re-freeze frames it did not mean to move, and the tables are the record that catches it. |
| re-aimed pins -> the claims they assert | A leg moved to a size where the old assertion passes for a new reason, or a comment left citing the old geometry, is drift the suite cannot see. |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|-----------|-----------|----------|-------------|-----------------|
| T-260916sex-01 | Tampering | the ratio literal (`recap.go:1724`) | low | mitigate | One literal, one band; the weights are untouched so the row allocation and the degrade boundary are provably unmoved (112x18 [6 8], 112x16 [6 6], 112x15 single-block all still asserted), and the placed-column pins read 2 with their origins named. |
| T-260916sex-02 | Tampering | the two plan goldens and the three digest literals | medium | mitigate | The `-update` run is scoped to `TestRecapPlanPage`; the audit requires exactly two changed paths and a single band-0 hunk in each; the digests are re-recorded with reasons (the 80-cell literal in both tables that carry it) and `TestRecapFoldBoundary` is left as a canary. A moved frame outside band 0 is a defect to find, never a value to re-record. |
| T-260916sex-03 | Tampering | re-aimed pins and comments (a leg that no longer asserts what its name says) | low | mitigate | Every re-aimed leg keeps its subject and gains the arithmetic it now asserts (the 112-cell grid's 30/20 cells, the 61-cell tier's 14/10, the 80-cell pair's 40 > 35); the prose re-aim is checked by a grep that refuses a surviving 3/4 claim in the three files it touches. |
| T-260916sex-04 | Repudiation | the 80-cell pair losing its one-line form | low | mitigate | Stated twice: asserted as two drawn lines in the frozen 80x24 leg with the arithmetic in the comment, and recorded in the SUMMARY as a finding with the cells the facts would have to fit to seat — surfaced, not silently accepted. |
| T-260916sex-05 | Denial of service | the pty confirmation (a probe sequence that no longer lands on the plan page) | low | accept | The probe is a supplementary reading, guarded on its tooling's presence, and its failure names a navigation drift rather than a layout defect — the Go legs are the durable proof. |
| T-260916sex-SC | Tampering | package installs | low | accept | No package-manager install in this quick: the work is one literal, comment prose and test pins inside `internal/tui`, and no dependency or `go.mod` line changes. |

No threat in this plan reaches the configured blocking threshold (`security_block_on=high`); none is rated high.
</threat_model>

<verification>
- `go build ./...` and `go test ./... -count=1` pass after each task; the package, the tree tests and the two plan frames are the same run's output.
- The two plan goldens are the ONLY testdata paths `git status --porcelain -- internal/tui/testdata/` names, and each moved inside band 0's rows alone (one hunk, `@@ -4,8 +4,8 @@` at 80x24 and `@@ -4,6 +4,6 @@` at 112x18) — band 1, the head and the footer are byte-identical.
- The three digest tables carry exactly the changes this quick intends: the 80x24 literal in both tables that hold it (`:1675`, `:3314`) and the 112x18 literal at `:1682`, each with a reason clause; `TestRecapFoldBoundary`'s table is untouched and every phase/KPI/measured/build-output/log digest stands.
- The band heights are unmoved by construction (the weights are) and by assertion (112x18's four blocks at [6 8], the 112x16 exact-fit boundary, the 112x15 single-block case), so this quick cannot reopen 260916-rxc's law.
- The pair's seating is asserted on both sides of the line: one drawn line at 112x24 with the right fact at the split's 31st cell (30 + the one-cell gap), and two drawn lines at 80x24 in the frozen leg, with the arithmetic that explains both.
- The live reading: the pty probe at 112x18 against the rebuilt binary draws the two band-0 boxes at equal width with a two-cell gap (skipped only when `/tmp/ptyenv/bin/python3` or `/tmp/efx_probe.py` is absent).
- `internal/render`'s bytes are not this quick's to move, and the text mode is therefore untouched; no `go.mod` line changes.
</verification>

<success_criteria>
- The plan page's first band is 1/2: at 112x18 the Execution and Status boxes are each 55 cells (interiors 53) and at 80x24 each 39 (interiors 37), with Must haves | Summary exactly as it renders today.
- The band-row allocation is untouched: the weights 2:3 stand and 112x18/112x16/112x15 behave as 260916-rxc left them.
- The one consequence is surfaced and recorded, not silently accepted: at 80x24 the Execution pair draws one fact per line (its 40 cells against the box's 35) and the SUMMARY carries it as a finding with the numbers; at 112x18 the pair still seats on one line.
- Only the two plan goldens moved, band 0 only, and their digests are re-recorded — the 80-cell one in both tables that carry it — with reasons naming this ratio change.
- The prose that cited the 3/4 geometry is re-aimed in the three files that held it, and `internal/render` is untouched.
- The live 112x18 pane shows two equal halves, and `go test ./... -count=1` is green.
</success_criteria>

<output>
Create `.planning/quick/260916-sex-follow-up-to-quick-260916-rxc-head-aad43/260916-sex-SUMMARY.md` when done.
</output>
