// Fuzzy searching allows for flexibly matching a string with partial input,
// useful for filtering data very quickly based on lightweight user input.
package fuzzy

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Match reports whether the runes in source occur in order in target.
// Match treats each invalid UTF-8 byte as a replacement character (U+FFFD).
func Match(source, target string) bool {
	return match(source, target, plain)
}

// MatchFold is a case-insensitive version of Match.
func MatchFold(source, target string) bool {
	return match(source, target, folded)
}

// MatchNormalized is a unicode-normalized version of Match.
func MatchNormalized(source, target string) bool {
	return match(source, target, normalized)
}

// MatchNormalizedFold is a unicode-normalized and case-insensitive version of Match.
func MatchNormalizedFold(source, target string) bool {
	return match(source, target, normalized|folded)
}

func match(source, target string, mode matchMode) bool {
	return mode.matchesPrepared(mode.prepare(source), mode.prepare(target))
}

// Find will return a list of strings in targets that fuzzy matches source.
func Find(source string, targets []string) []string {
	return find(source, targets, plain)
}

// FindFold is a case-insensitive version of Find.
func FindFold(source string, targets []string) []string {
	return find(source, targets, folded)
}

// FindNormalized is a unicode-normalized version of Find.
func FindNormalized(source string, targets []string) []string {
	return find(source, targets, normalized)
}

// FindNormalizedFold is a unicode-normalized and case-insensitive version of Find.
func FindNormalizedFold(source string, targets []string) []string {
	return find(source, targets, normalized|folded)
}

func find(source string, targets []string, mode matchMode) []string {
	preparedSource := mode.prepare(source)

	var matches []string

	for _, target := range targets {
		if mode.matchesPrepared(preparedSource, mode.prepare(target)) {
			matches = append(matches, target)
		}
	}

	return matches
}

// RankMatch returns the number of runes to remove from target to match source.
// It returns -1 when [Match] reports a miss.
func RankMatch(source, target string) int {
	return rank(source, target, plain)
}

// RankMatchFold is a case-insensitive version of RankMatch.
func RankMatchFold(source, target string) int {
	return rank(source, target, folded)
}

// RankMatchNormalized is a unicode-normalized version of RankMatch.
func RankMatchNormalized(source, target string) int {
	return rank(source, target, normalized)
}

// RankMatchNormalizedFold is a unicode-normalized and case-insensitive version of RankMatch.
func RankMatchNormalizedFold(source, target string) int {
	return rank(source, target, normalized|folded)
}

func rank(source, target string, mode matchMode) int {
	source = mode.prepare(source)
	target = mode.prepare(target)
	if source == target {
		return 0
	}
	if mode.canSearchByte(source) {
		if strings.IndexByte(target, source[0]) < 0 {
			return -1
		}
		return utf8.RuneCountInString(target) - 1
	}
	suffix, skippedRunes := mode.matchPreparedSubsequence(source, target)
	if skippedRunes < 0 {
		return -1
	}
	return skippedRunes + utf8.RuneCountInString(suffix)
}

// RankFind returns matching targets in input order. Each match's Distance is
// the Levenshtein distance between the original source and target.
// Folding and normalization affect only which targets match.
func RankFind(source string, targets []string) Ranks {
	return rankFind(source, targets, plain)
}

// RankFindFold is a case-insensitive version of RankFind.
func RankFindFold(source string, targets []string) Ranks {
	return rankFind(source, targets, folded)
}

// RankFindNormalized is a unicode-normalized version of RankFind.
func RankFindNormalized(source string, targets []string) Ranks {
	return rankFind(source, targets, normalized)
}

// RankFindNormalizedFold is a unicode-normalized and case-insensitive version of RankFind.
func RankFindNormalizedFold(source string, targets []string) Ranks {
	return rankFind(source, targets, normalized|folded)
}

func rankFind(source string, targets []string, mode matchMode) Ranks {
	preparedSource := mode.prepare(source)

	var r Ranks

	for index, target := range targets {
		if mode != plain && !mode.matchesPrepared(preparedSource, mode.prepare(target)) {
			continue
		}
		// Deletions alone give the exact edit distance for a subsequence.
		distance := RankMatch(source, target)
		if distance < 0 {
			if mode == plain {
				continue
			}
			distance = LevenshteinDistance(source, target)
		}
		r = append(r, Rank{source, target, distance, index})
	}
	return r
}

type Rank struct {
	// Source is used as the source for matching.
	Source string

	// Target is the word matched against.
	Target string

	// Distance is the Levenshtein distance between Source and Target.
	Distance int

	// Location of Target in original list
	OriginalIndex int
}

type Ranks []Rank

func (r Ranks) Len() int {
	return len(r)
}

func (r Ranks) Swap(i, j int) {
	r[i], r[j] = r[j], r[i]
}

func (r Ranks) Less(i, j int) bool {
	return r[i].Distance < r[j].Distance
}

type matchMode uint8

const (
	folded matchMode = 1 << iota
	normalized
	plain matchMode = 0
)

func (mode matchMode) prepare(s string) string {
	if mode&normalized == 0 {
		return s
	}
	return normalize(s)
}

func normalize(s string) string {
	if isASCII(s) {
		return s
	}
	return norm.NFC.String(strings.Map(removeMark, norm.NFD.String(s)))
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func removeMark(r rune) rune {
	if unicode.Is(unicode.Mn, r) {
		return -1
	}
	return r
}

func (mode matchMode) canSearchByte(source string) bool {
	return len(source) == 1 && source[0] < utf8.RuneSelf && mode&folded == 0
}

func (mode matchMode) matchesPrepared(source, target string) bool {
	if source == target {
		return true
	}
	if mode.canSearchByte(source) {
		return strings.IndexByte(target, source[0]) >= 0
	}
	_, skipped := mode.matchPreparedSubsequence(source, target)
	return skipped >= 0
}

// On a match, skippedRunes counts the target runes skipped before suffix.
// On a miss, skippedRunes is -1.
func (mode matchMode) matchPreparedSubsequence(source, target string) (suffix string, skippedRunes int) {
	if mode&folded != 0 {
		return matchFoldSubsequence(source, target)
	}

	for _, want := range source {
		for {
			if target == "" {
				return "", -1
			}
			got, width := utf8.DecodeRuneInString(target)
			target = target[width:]
			if got == want {
				break
			}
			skippedRunes++
		}
	}

	return target, skippedRunes
}

func matchFoldSubsequence(source, target string) (suffix string, skippedRunes int) {
	for _, want := range source {
		want = unicode.ToLower(want)
		for {
			if target == "" {
				return "", -1
			}
			got, width := utf8.DecodeRuneInString(target)
			target = target[width:]
			if got == want {
				break
			}
			if got < utf8.RuneSelf {
				if 'A' <= got && got <= 'Z' && got+('a'-'A') == want {
					break
				}
			} else if unicode.ToLower(got) == want {
				break
			}
			skippedRunes++
		}
	}
	return target, skippedRunes
}
