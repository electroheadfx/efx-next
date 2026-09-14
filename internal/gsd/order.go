package gsd

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// phaseTokenRe is the pinned phase-number grammar, ported from gsd-core's
// PHASE_NUMBER_TOKEN_SOURCE: an integer part, an optional single-letter variant
// suffix and optional dotted sub-phases (1, 01, 12A, 12.1, 3.2.1). Matching is
// a prefix match, exactly as gsd-core's own scan is, so a token followed by a
// slug tail still yields its leading number.
var phaseTokenRe = regexp.MustCompile(`^\d+[A-Za-z]?(?:\.\d+)*`)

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
	match := phaseTokenRe.FindString(t)
	if match == "" {
		return PhaseToken{}, false
	}
	tok := PhaseToken{}
	// Integer part: leading digits.
	i := 0
	for i < len(match) && match[i] >= '0' && match[i] <= '9' {
		i++
	}
	n, err := strconv.Atoi(match[:i])
	if err != nil {
		return PhaseToken{}, false
	}
	tok.Int = n
	// Optional letter suffix.
	if i < len(match) && isLetter(match[i]) {
		tok.Letter = strings.ToUpper(match[i : i+1])
		i++
	}
	// Dotted decimal segments.
	for i < len(match) && match[i] == '.' {
		j := i + 1
		for j < len(match) && match[j] >= '0' && match[j] <= '9' {
			j++
		}
		if j == i+1 {
			break
		}
		seg, err := strconv.Atoi(match[i+1 : j])
		if err != nil {
			return PhaseToken{}, false
		}
		tok.Decimals = append(tok.Decimals, seg)
		i = j
	}
	return tok, true
}

// Compare orders two phase tokens with gsd-core's comparePhaseNum semantics,
// ported in order:
//
//  1. the integer part;
//  2. the letter suffix, with the absent suffix sorting first;
//  3. an integer part with no decimals sorts BEFORE one with decimals — the
//     "2 sorts before 2.1" rule;
//  4. decimal segments as integers, 0-filling a missing segment on either side.
//
// Two spellings of one canonical phase compare equal: "02" equals "2", because
// every component that distinguishes them has already been compared. The raw
// string is only the tiebreak in the both-unparseable branch, the one place a
// tie can actually occur.
//
// A token that does not parse at all sorts after every token that does,
// ordered by raw string: a phase whose folder name is unrecognisable must land
// in a stable place rather than jump around between runs.
func Compare(a, b string) int {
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
	if ta.Letter != tb.Letter {
		if ta.Letter == "" {
			return -1
		}
		if tb.Letter == "" {
			return 1
		}
		return strings.Compare(ta.Letter, tb.Letter)
	}
	if len(ta.Decimals) == 0 && len(tb.Decimals) > 0 {
		return -1
	}
	if len(tb.Decimals) == 0 && len(ta.Decimals) > 0 {
		return 1
	}
	n := len(ta.Decimals)
	if len(tb.Decimals) > n {
		n = len(tb.Decimals)
	}
	for i := 0; i < n; i++ {
		var av, bv int
		if i < len(ta.Decimals) {
			av = ta.Decimals[i]
		}
		if i < len(tb.Decimals) {
			bv = tb.Decimals[i]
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

// SortPhases orders a phase inventory in canonical order. The sort is stable so
// two phases Compare cannot separate — impossible for distinct canonical keys,
// but possible for two unparseable tokens of equal raw text — keep their
// source order instead of shuffling between runs.
func SortPhases(phases []Phase) {
	sort.SliceStable(phases, func(i, j int) bool {
		return Compare(phases[i].ID, phases[j].ID) < 0
	})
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
