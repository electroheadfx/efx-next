---
phase: 01-headless-foundation
reviewed: 2026-09-12T17:44:56Z
depth: standard
files_reviewed: 32
files_reviewed_list:
  - cmd/efx-next/main.go
  - go.mod
  - go.sum
  - internal/follow/follow.go
  - internal/follow/follow_test.go
  - internal/git/discover.go
  - internal/git/env_test.go
  - internal/git/format.go
  - internal/git/log.go
  - internal/git/log_test.go
  - internal/git/refs.go
  - internal/git/refs_test.go
  - internal/log/model.go
  - internal/log/parse.go
  - internal/log/parse_test.go
  - internal/log/sanitize.go
  - internal/log/sanitize_test.go
  - internal/log/window.go
  - internal/log/window_test.go
  - internal/render/color.go
  - internal/render/json.go
  - internal/render/json_test.go
  - internal/render/text.go
  - internal/render/text_test.go
  - internal/watch/watch.go
  - internal/watch/watch_test.go
  - internal/watch/watchset.go
  - test/cli_contract_test.go
  - test/follow_integration_test.go
  - test/harness_test.go
  - test/hostile_test.go
  - test/readonly_test.go
findings:
  critical: 1
  warning: 4
  info: 5
  total: 10
status: issues_found
---

# Phase 1: Code Review Report

**Reviewed:** 2026-09-12T17:44:56Z
**Depth:** standard
**Files Reviewed:** 32
**Status:** issues_found

## Summary

Phase 1 ("Headless Foundation") was reviewed at standard depth, including empirical probes: the built binary was exercised against purpose-built repositories (octopus merge, crafted author strings, `--literally` malformed dates, nested branch/tag namespaces, a live `--follow --json` session) and the fsnotify v1.10.1 kqueue backend source was read to confirm event semantics.

The constitutional invariants themselves are solidly implemented and, unusually, solidly *proven* by the suite: the read-only discipline (GIT_OPTIONAL_LOCKS=0 / GIT_PAGER=cat / GIT_TERMINAL_PROMPT=0), the absence of polling (one event-armed timer, no ticker), sanitization at the parse boundary, shell-out only through one exec site, watch-directory-only registration with the forbidden directories asserted, and the `--limit`/`--skip` commit-counting semantics all check out against the code and the tests. No security vulnerability (injection, traversal, secret handling) was found.

The defects are concentrated in one place each: the follow/watch tier has a proven, silent liveness hole for every ref that lives in a nested namespace or in a linked worktree (CR-01 — this is the gitlglive promise failing, not a cosmetic gap), and the parser has two proven paths that corrupt or blank published data (WR-01, WR-02). Three further warnings and five info items are listed below. A previously documented issue (encoding/json leaves DEL raw) is deliberately not re-reported.

## Critical Issues

### CR-01: --follow goes silently stale for nested ref namespaces, remote-tracking updates, and linked worktrees

**Severity:** BLOCKER (critical)
**Files:** `internal/watch/watchset.go:89-112`, `internal/watch/watchset.go:69-70`, `internal/follow/follow.go:200-223`, `internal/watch/watch.go:136-144`

**Issue:**
The watch set registers `refs`, `refs/heads`, `refs/tags`, `refs/remotes`, `logs` — all directories — but the kqueue backend of fsnotify is non-recursive: adding a directory watches each *direct* child file, and each direct child *directory* only for delete/rename, never for writes beneath it. Nothing re-registers a directory that is created *after* registration, and `onEvent` (follow.go:200-223) has no Create branch at all — a Create event falls through to `arm()`, which refreshes the view but never extends the watch set.

Proven empirically (fsnotify probe plus an end-to-end `efx-next log --follow --json` session):

- `git branch feature/b` (creates `refs/heads/feature/` and the ref inside it): zero filesystem events, no refresh.
- `git tag rel/v2`: zero events, no refresh.
- `git push` creating/updating a remote-tracking ref under `refs/remotes/origin/`: zero events, no refresh — directly contradicting the comment at watchset.go:69-70 ("refs/remotes — same argument for remote-tracking refs, which `--all` also covers"): the entry is only a direct-child watch of a directory that contains namespace directories, not ref files.
- In a linked worktree, `git rev-parse --absolute-git-dir` returns `.git/worktrees/<name>`, whose `refs/` tree is empty; both required ref directories are absent, the refs live in the common dir and are entirely unwatched. Build records a Diagnostic for this (watchset.go:99-102) but nothing ever surfaces it, so the follower runs with no ref coverage and reports healthy.
- Unaffected operations are saved only incidentally: commits and checkouts touch `.git/HEAD`, `.git/logs/HEAD` and flat `refs/heads/<name>` files, which are direct children of watched directories.

Net effect: a user watching a repository does not see a branch/tag/remote ref appear until some unrelated commit or checkout happens to write HEAD/logs. This is exactly the silent stall D-12 forbids, and the suite cannot see it because every integration test uses flat branch and tag names.

**Fix:**
1. Add a Create branch to `onEvent` that treats a newly created directory under the git dir's ref tree as a liveness event, re-adds it, and extends `expected` (note `Watcher.ReAdd`, watch.go:136-144, does **not** append to `expected`, so `Health` would not cover the new path — extend it alongside, or have a `ReAddTracked` variant):

```go
if ev.Op.Has(fsnotify.Create) {
    if f.watchableDir(ev.Name) { // stat-confirmed dir, path under <gitDir>/refs or <gitDir>/logs
        return f.watcher.WatchNewDir(ev.Name) // raw.Add + append to expected
    }
}
```

2. Keep the containment guard: every such path must still pass `unsafeWatchPath`/live under the ref or logs trees, and `objects/`, `hooks/`, `info/`, `worktrees/` must remain unreachable even via a crafted path.
3. Bound the cost: only descend under `refs/` (plus `logs/`), not the whole git dir; depth is naturally bounded by real namespace depth.
4. Surface the absent-required-directory Diagnostic at startup (see IN-01) so a degraded watch set is never silent.

## Warnings

### WR-01: graph alphabet omits `-` and `.`, blanking the lane prefix on merge rows

**Severity:** WARNING
**File:** `internal/log/parse.go:15`

**Issue:**
`const graphAlphabet = `*|\/_ `` omits `-` and `.`, but git's `--graph` renderer draws both: an octopus merge produces rows like `*-----.   `. `validGraphPrefix` (parse.go:97-104) therefore rejects the real prefix and `graphPrefix` returns `""` (parse.go:92). Proven against a real octopus repository: the binary published `graphPrefix: ""` for the row and the text mirror silently lost the lane drawing. The comment at parse.go:11-14 claims the alphabet is "the fixed set of runes git's --graph renderer draws", which is factually wrong.

**Fix:**
```go
const graphAlphabet = `*|\/_-. `
```

### WR-02: surplus-field rejoin assumes only the subject can contain the 0x1F separator — author name can too

**Severity:** WARNING
**File:** `internal/log/parse.go:54-67`

**Issue:**
The format separates nine fields with `0x1F` (format.go), and `ParseWindow` handles a surplus only by re-joining it into field 4 (the subject), on the stated assumption "The subject is the only free-form field in the middle of the row" (parse.go:56-58). `%an` and `%ae` are equally free-form: git accepts any bytes except LF/NUL in the author line. Proven by crafting `--author="$(printf 'ev\x1fil') <real@example.com>"`: git emitted 10 fields; the binary published `subject: "clean subjectev"` and `author.name: "il"` — a silent corruption of the published contract, with the real author name truncated to the fragment after the separator. No error, no dropped row: both JSON and text render the wrong data as if it were real.

**Fix:**
Switch the separator to a byte git cannot place in a commit/author field: NUL. In `internal/git/format.go` use `%x00` between fields and set `const fieldSep = "\x00"`; Go strings, `strings.Split` and `encoding/json` all handle NUL correctly, and a NUL-containing author/committer line is rejected by git's own object parsing, so the surplus case disappears for legitimate repositories. If the 0x1F format is kept for compatibility, anchor the rejoin from the right instead (the last two fields must be RFC3339; anything else means a malformed row that should be dropped, not misattributed).

### WR-03: AuthorDate/CommitterDate bypass Sanitize and are never validated

**Severity:** WARNING
**Files:** `internal/log/parse.go:76-77`, `internal/render/text.go:57`, `internal/render/text.go:84-88`

**Issue:**
Every text field passes through Sanitize at the parse boundary except the two date fields, contradicting the package claim at parse.go:42. Proven with a commit object created via `--literally` (malformed date, reachable in the wild from old or broken history-rewriting tooling and from repository corruption): `%aI` emits the literal string `%aI`, the tool publishes `authorDate: "%aI"` in the JSON contract, and the text mirror renders an empty parenthetical `()` because `relativeAuthorDate` returns `""` for unparseable input — a row that looks broken with no indication why. The same path would carry any byte sequence git chose to emit for the field.

**Fix:**
Validate both fields at the parse boundary, e.g.:

```go
func validDate(s string) string {
    if _, err := time.Parse(time.RFC3339, s); err != nil {
        return ""
    }
    return s
}
// ...
AuthorDate:    validDate(fields[7]),
CommitterDate: validDate(fields[8]),
```

and in the text presenter, omit the parenthetical entirely (or fall back to the raw value) when `relativeAuthorDate` returns `""`, rather than emitting `()`.

### WR-04: Chmod early-return discards co-flagged Remove/Rename/Write bits

**Severity:** WARNING
**File:** `internal/follow/follow.go:206-208`

**Issue:**
`if ev.Op.Has(fsnotify.Chmod) { return nil }` drops the entire event. fsnotify delivers `Op` as a bit set; an event carrying `Chmod` together with `Write` (posix `NOTE_ATTRIB|NOTE_WRITE`, plausible on some filesystems) loses the refresh, and one carrying `Chmod|Remove` or `Chmod|Rename` also skips the `checkHealth` repair — the exact silent stall the health path exists to prevent. Probes on this machine delivered ATTRIB alone, so the likelihood is low, but the failure mode is precisely the one the design forbids, and the correct handling is one line.

**Fix:**
```go
ev.Op &^= fsnotify.Chmod
if ev.Op == 0 {
    return nil
}
```
placed before the Remove/Rename branch, so the remaining bits are still interpreted.

## Info

### IN-01: Dead exports; recorded diagnostics are never surfaced

**Files:** `internal/watch/watch.go:109-113`, `internal/watch/watch.go:149-154`, `internal/watch/watch.go:170-172`, `internal/watch/watchset.go:50-53`

**Issue:** `Watcher.WatchList`, `Watcher.Remove`, `Watcher.Diagnostics` and `Set.ProjectedDescriptors` have no production callers (tests only; `ProjectedDescriptors` is written and never read anywhere). The consequential one is `Diagnostics`: the degraded-watch-set states it records (absent required ref directories — the linked-worktree case in CR-01; optional directory add failures) are invisible at runtime, so the follower reports healthy while watching almost nothing.
**Fix:** At minimum print build/registration diagnostics to stderr once at `follow.New` time (or gate them behind a `--verbose`); delete the other unused exports or wire them into the health path.

### IN-02: Extract-attempt budget duplicated as a literal

**Files:** `cmd/efx-next/main.go:118`, `internal/follow/follow.go:39`

**Issue:** `log.GuardedExtract(4, ...)` mirrors `extractAttempts = 4` in the follow package. Two copies of one policy constant; a change to one silently changes only one path.
**Fix:** Export the constant from one place (e.g. `log.DefaultExtractAttempts`) and use it in both call sites.

### IN-03: Not-a-repository classification depends on an English stderr substring

**File:** `internal/git/discover.go:27`

**Issue:** `strings.Contains(string(stderr), "not a git repository")` fails under a localized git (e.g. `LANG=fr_FR`), so the not-a-repo case falls into the generic error branch. Exit code is 1 either way, so only the message degrades; still, the published message ("not a git repository") is the user-facing contract.
**Fix:** Classify on exit code 128 for `rev-parse --absolute-git-dir` as the primary signal and keep the substring only as a secondary confirmation, or use `git rev-parse --is-inside-work-tree` and treat a 128 exit as not-a-repo.

### IN-04: Trailing positionals are silently ignored

**File:** `cmd/efx-next/main.go:59-63`

**Issue:** `flag.Parse` stops at the first non-flag argument and the code never checks `fs.NArg()`. `efx-next log stray --limit 5` exits 0 having silently ignored everything after `stray`, including a window flag the user believed they set. For a tool consumed by scripts and agents, a silently dropped flag is worse than a rejected one.
**Fix:**
```go
if fs.NArg() > 0 {
    fmt.Fprintf(os.Stderr, "efx-next: unexpected arguments: %v\n", fs.Args())
    return exitFailure
}
```

### IN-05: Sanitize documentation does not match its behaviour for non-control format characters

**File:** `internal/log/sanitize.go:8-22`

**Issue:** The doc frames the filter as "every control rune removed" plus TAB-to-space, but the allowlist `unicode.IsPrint` also drops legitimate non-control characters: NBSP (U+00A0), figure space (U+2007), narrow NBSP (U+202F), ideographic space (U+3000), ZWJ (U+200D), soft hyphen (U+00AD), etc. (verified with a Go program against this Go version). For a project whose stated constraint is that `.planning/` content is displayed as-is in any language, silently deleting a NBSP from a commit subject is a behaviour worth stating; the security-positive part (bidi/format controls such as U+202E are dropped) is also worth documenting on purpose.
**Fix:** Either special-case the space separators (`unicode.Is(unicode.Zs, r)` → write `' '`) and update the comment, or state the actual rule in the doc comment: only print runes survive; non-print spacing and format characters are dropped by design.

---

_Reviewed: 2026-09-12T17:44:56Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
