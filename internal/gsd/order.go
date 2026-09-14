package gsd

import (
	"regexp"
	"strconv"
	"strings"
)

// phaseTokenRe is the pinned phase-number grammar, ported from gsd-core's
// PHASE_NUMBER_TOKEN_SOURCE: an integer part, an optional single-letter variant
// suffix and optional dotted sub-phases (1, 01, 12A, 12.1, 3.2.1). Matching is
// a prefix match, exactly as gsd-core's own scan is, so a token followed by a
// slug tail still yields its leading number.
var phaseTokenRe = regexp.MustCompile(`^\d+[A-Za-z]?(?:\.\d+)*`)

// milestoneTokenRe is the pinned milestone-form grammar, ported from
// comparePhaseNum's `/^(\d+)((?:-\d+)+)([A-Z]?(?:\.\d+)*)$/i`: a leading
// integer and one or more hyphen-separated numeric continuation segments
// ("2-1", "1-2-3"), with the optional letter/dotted tail a plain token carries.
var milestoneTokenRe = regexp.MustCompile(`^(\d+)((?:-\d+)+)([A-Za-z]?(?:\.\d+)*)$`)

// projectCodePrefixRe is gsd-core's OPTIONAL_PROJECT_CODE_PREFIX_SOURCE: a
// leading uppercase token and dash ("CK-01" → "01"), widened to lowercase
// because directory-derived tokens may legitimately carry a lowercase code.
var projectCodePrefixRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*-`)

// PhaseToken is a parsed phase number.
type PhaseToken struct {
	Int      int
	Letter   string
	Decimals []int
}

// ParsePhaseToken parses a phase token, tolerating a project-code prefix
// ("CK-01") and a parenthesised tag ("3 (INSERTED)") before the number.
//
// ok is false when no leading number exists at all ("PROJ-42" minus its code
// prefix leaves "42" and parses; "icebox" does not).
func ParsePhaseToken(s string) (PhaseToken, bool) {
	match := phaseTokenRe.FindString(stripTokenDecorations(s))
	if match == "" {
		return PhaseToken{}, false
	}
	// Integer part: leading digits.
	i := 0
	for i < len(match) && match[i] >= '0' && match[i] <= '9' {
		i++
	}
	n, err := strconv.Atoi(match[:i])
	if err != nil {
		return PhaseToken{}, false
	}
	letter, decimals, ok := parseTail(match, i)
	if !ok {
		return PhaseToken{}, false
	}
	return PhaseToken{Int: n, Letter: letter, Decimals: decimals}, true
}

// stripTokenDecorations removes the two decorations a token may carry before
// its number: a project-code prefix ("CK-01" → "01") and a parenthesised tag
// ("3 (INSERTED)" → "3"). One helper, so the plain and milestone parses
// decorate identically.
func stripTokenDecorations(s string) string {
	t := strings.TrimSpace(s)
	if stripped := projectCodePrefixRe.ReplaceAllString(t, ""); stripped != "" && stripped != t {
		// Only accept the strip when a number follows, so a token that is all
		// prefix ("AUTH-") is not silently emptied.
		if matched := phaseTokenRe.FindString(stripped); matched != "" {
			t = stripped
		}
	}
	// Drop a parenthesised tag wherever it sits before the number's tail.
	if i := strings.IndexByte(t, '('); i >= 0 {
		if j := strings.IndexByte(t, ')'); j > i {
			t = t[:i] + t[j+1:]
		}
	}
	return t
}

// parseTail parses the letter suffix and dotted decimal segments that follow a
// token's leading digits, starting at index i. Both token forms share it so
// their tails cannot diverge.
func parseTail(s string, i int) (letter string, decimals []int, ok bool) {
	if i < len(s) && isLetter(s[i]) {
		letter = strings.ToUpper(s[i : i+1])
		i++
	}
	for i < len(s) && s[i] == '.' {
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == i+1 {
			break
		}
		seg, err := strconv.Atoi(s[i+1 : j])
		if err != nil {
			return "", nil, false
		}
		decimals = append(decimals, seg)
		i = j
	}
	return letter, decimals, true
}

// milestoneToken is a parsed milestone-form token: its hyphen-separated numeric
// segments (the leading integer, then each continuation segment) and the same
// letter/decimal tail a plain token carries.
type milestoneToken struct {
	Segments []int
	Letter   string
	Decimals []int
}

// parseMilestoneToken parses the milestone form ("2-1", "1-2-3") that
// comparePhaseNum resolves before its plain-token path. Decorations are stripped
// first, exactly as in ParsePhaseToken.
func parseMilestoneToken(s string) (milestoneToken, bool) {
	m := milestoneTokenRe.FindStringSubmatch(stripTokenDecorations(s))
	if m == nil {
		return milestoneToken{}, false
	}
	first, err := strconv.Atoi(m[1])
	if err != nil {
		return milestoneToken{}, false
	}
	tok := milestoneToken{Segments: []int{first}}
	for _, seg := range strings.Split(m[2][1:], "-") {
		n, err := strconv.Atoi(seg)
		if err != nil {
			return milestoneToken{}, false
		}
		tok.Segments = append(tok.Segments, n)
	}
	letter, decimals, ok := parseTail(m[3], 0)
	if !ok {
		return milestoneToken{}, false
	}
	tok.Letter, tok.Decimals = letter, decimals
	return tok, true
}

// Compare orders two phase tokens with gsd-core's comparePhaseNum semantics,
// ported in branch order:
//
//  1. the milestone form ("2-1", "1-2-3"): its hyphen-separated numeric
//     segments compared with a missing segment filled with 0, then the shared
//     letter/decimal tail. When only one side is milestone-form the reference
//     falls back to a raw string compare of the two inputs, and so does this
//     port;
//  2. the integer part;
//  3. the letter suffix, with the absent suffix sorting first;
//  4. an integer part with no decimals sorts BEFORE one with decimals — the
//     "2 sorts before 2.1" rule;
//  5. decimal segments as integers, 0-filling a missing segment on either side.
//
// Two spellings of one canonical phase compare equal: "02" equals "2", because
// every component that distinguishes them has already been compared. That is
// the port target's own `return 0`, and the inventory's sort key is the
// canonical ID, which never carries the padding this rule collapses — so no
// raw-string tiebreak follows the tail compare. The one place a tie can still
// occur is two tokens that do not parse, and that branch is broken by raw
// string.
//
// A token that does not parse at all sorts after every token that does,
// ordered by raw string: a phase whose folder name is unrecognisable must land
// in a stable place rather than jump around between runs.
func Compare(a, b string) int {
	ma, okma := parseMilestoneToken(a)
	mb, okmb := parseMilestoneToken(b)
	if okma && okmb {
		n := len(ma.Segments)
		if len(mb.Segments) > n {
			n = len(mb.Segments)
		}
		for i := 0; i < n; i++ {
			var av, bv int
			if i < len(ma.Segments) {
				av = ma.Segments[i]
			}
			if i < len(mb.Segments) {
				bv = mb.Segments[i]
			}
			if av != bv {
				return intCmp(av, bv)
			}
		}
		return compareTails(ma.Letter, ma.Decimals, mb.Letter, mb.Decimals)
	}
	if okma != okmb {
		return strings.Compare(a, b)
	}
	ta, oka := ParsePhaseToken(a)
	tb, okb := ParsePhaseToken(b)
	switch {
	case !oka && !okb:
		return strings.Compare(a, b)
	case !oka:
		return 1
	case !okb:
		return -1
	}
	if ta.Int != tb.Int {
		return intCmp(ta.Int, tb.Int)
	}
	return compareTails(ta.Letter, ta.Decimals, tb.Letter, tb.Decimals)
}

// compareTails orders the tails of two tokens whose leading parts have already
// compared equal — one shared step, so the plain and milestone forms cannot
// drift. The absent letter suffix sorts before any present one; an absent
// decimal run sorts before a present one (the "2 sorts before 2.1" rule); then
// decimal segments compare as integers over the longer run, a missing segment
// on either side filled with 0.
func compareTails(aLetter string, aDecimals []int, bLetter string, bDecimals []int) int {
	if aLetter != bLetter {
		if aLetter == "" {
			return -1
		}
		if bLetter == "" {
			return 1
		}
		return strings.Compare(aLetter, bLetter)
	}
	if len(aDecimals) == 0 && len(bDecimals) > 0 {
		return -1
	}
	if len(bDecimals) == 0 && len(aDecimals) > 0 {
		return 1
	}
	n := len(aDecimals)
	if len(bDecimals) > n {
		n = len(bDecimals)
	}
	for i := 0; i < n; i++ {
		var av, bv int
		if i < len(aDecimals) {
			av = aDecimals[i]
		}
		if i < len(bDecimals) {
			bv = bDecimals[i]
		}
		if av != bv {
			return intCmp(av, bv)
		}
	}
	return 0
}

// canonicalPhaseKey renders a token in its canonical spelling: the integer part
// and every decimal segment stripped of leading zeros, the letter suffix
// uppercased. "03", "3" and a `Phase 3` heading all key to "3"; "02.1" keys to
// "2.1".
//
// This is the single key function every merge uses, so two phases whose tokens
// differ only by zero-padding can never be inventoried twice. A token that does
// not parse keys to its trimmed raw text, which keeps the map total without
// pretending the token means something it does not.
func canonicalPhaseKey(token string) string {
	tok, ok := ParsePhaseToken(token)
	if !ok {
		return strings.TrimSpace(token)
	}
	var b strings.Builder
	b.WriteString(strconv.Itoa(tok.Int))
	b.WriteString(tok.Letter)
	for _, d := range tok.Decimals {
		b.WriteByte('.')
		b.WriteString(strconv.Itoa(d))
	}
	return b.String()
}

func intCmp(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
