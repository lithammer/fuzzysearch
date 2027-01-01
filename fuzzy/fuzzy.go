// Fuzzy searching allows for flexibly matching a string with partial input,
// useful for filtering data very quickly based on lightweight user input.
package fuzzy

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Match reports whether the runes in source occur in order in target.
// Match treats each invalid UTF-8 byte as a replacement character (U+FFFD).
func Match(source, target string) bool {
	return plain.query(source).matches(target)
}

// MatchFold is a case-insensitive version of Match.
func MatchFold(source, target string) bool {
	return folded.query(source).matches(target)
}

// MatchNormalized is a unicode-normalized version of Match.
func MatchNormalized(source, target string) bool {
	return normalized.query(source).matches(target)
}

// MatchNormalizedFold is a unicode-normalized and case-insensitive version of Match.
func MatchNormalizedFold(source, target string) bool {
	return (normalized | folded).query(source).matches(target)
}

// MatchIndices returns a slice of target rune indices that match source sequentially,
// or nil if no match.
func MatchIndices(source, target string) []int {
	return matchIndices(source, target, plain)
}

// MatchIndicesFold is a case-insensitive version of MatchIndices.
func MatchIndicesFold(source, target string) []int {
	return matchIndices(source, target, folded)
}

// MatchIndicesNormalized is a unicode-normalized version of MatchIndices.
func MatchIndicesNormalized(source, target string) []int {
	return matchIndices(source, target, normalized)
}

// MatchIndicesNormalizedFold is a unicode-normalized and case-insensitive version of MatchIndices.
func MatchIndicesNormalizedFold(source, target string) []int {
	return matchIndices(source, target, normalized|folded)
}

func matchIndices(source, target string, mode matchMode) []int {
	if source == "" {
		return []int{}
	}
	if target == "" {
		return nil
	}

	preparedSource := mode.prepare(source)
	if preparedSource == "" {
		return []int{}
	}
	preparedTarget := mode.prepare(target)
	if preparedTarget == "" {
		return nil
	}

	indices := make([]int, 0, utf8.RuneCountInString(preparedSource))
	fold := mode&folded != 0
	targetRuneIdx := 0

	for _, want := range preparedSource {
		if fold {
			want = unicode.ToLower(want)
		}
		matched := false
		for preparedTarget != "" {
			got, width := utf8.DecodeRuneInString(preparedTarget)
			preparedTarget = preparedTarget[width:]
			if got == want || (fold && unicode.ToLower(got) == want) {
				indices = append(indices, targetRuneIdx)
				targetRuneIdx++
				matched = true
				break
			}
			targetRuneIdx++
		}
		if !matched {
			return nil
		}
	}

	if mode&normalized != 0 {
		origRuneCount := utf8.RuneCountInString(target)
		prepRuneCount := utf8.RuneCountInString(mode.prepare(target))
		if origRuneCount != prepRuneCount {
			origIndices := make([]int, 0, prepRuneCount)
			origRuneIdx := 0
			for _, r := range target {
				if !unicode.Is(unicode.Mn, r) {
					origIndices = append(origIndices, origRuneIdx)
				}
				origRuneIdx++
			}
			for k, idx := range indices {
				if idx < len(origIndices) {
					indices[k] = origIndices[idx]
				}
			}
		}
	}

	return indices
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
	q := mode.query(source)

	var matches []string

	for _, target := range targets {
		if q.matches(target) {
			matches = append(matches, target)
		}
	}

	return matches
}

// RankMatch returns the number of runes to remove from target to match source.
// It returns -1 when [Match] reports a miss.
func RankMatch(source, target string) int {
	return plain.query(source).rank(target)
}

// RankMatchFold is a case-insensitive version of RankMatch.
func RankMatchFold(source, target string) int {
	return folded.query(source).rank(target)
}

// RankMatchNormalized is a unicode-normalized version of RankMatch.
func RankMatchNormalized(source, target string) int {
	return normalized.query(source).rank(target)
}

// RankMatchNormalizedFold is a unicode-normalized and case-insensitive version of RankMatch.
func RankMatchNormalizedFold(source, target string) int {
	return (normalized | folded).query(source).rank(target)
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
	q := mode.query(source)

	var r Ranks

	for index, target := range targets {
		if mode != plain && !q.matches(target) {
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

type query struct {
	preparedSource string
	mode           matchMode
}

func (mode matchMode) query(source string) query {
	return query{preparedSource: mode.prepare(source), mode: mode}
}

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

func (q query) canSearchByte() bool {
	return len(q.preparedSource) == 1 && q.preparedSource[0] < utf8.RuneSelf && q.mode&folded == 0
}

func (q query) matches(target string) bool {
	preparedTarget := q.mode.prepare(target)
	if q.preparedSource == preparedTarget {
		return true
	}
	if q.mode&folded == 0 && isASCII(q.preparedSource) {
		// ASCII bytes cannot occur inside a multibyte rune. A boolean match
		// doesn't need to count the runes skipped between hits.
		for i := 0; i < len(q.preparedSource); i++ {
			if len(preparedTarget) > 0 && preparedTarget[0] == q.preparedSource[i] {
				preparedTarget = preparedTarget[1:]
				continue
			}
			j := strings.IndexByte(preparedTarget, q.preparedSource[i])
			if j < 0 {
				return false
			}
			preparedTarget = preparedTarget[j+1:]
		}
		return true
	}
	_, skipped := q.matchPreparedSubsequence(preparedTarget)
	return skipped >= 0
}

func (q query) rank(target string) int {
	preparedTarget := q.mode.prepare(target)
	if q.preparedSource == preparedTarget {
		return 0
	}
	if q.canSearchByte() {
		if strings.IndexByte(preparedTarget, q.preparedSource[0]) < 0 {
			return -1
		}
		return utf8.RuneCountInString(preparedTarget) - 1
	}
	suffix, skippedRunes := q.matchPreparedSubsequence(preparedTarget)
	if skippedRunes < 0 {
		return -1
	}
	return skippedRunes + utf8.RuneCountInString(suffix)
}

// On a match, skippedRunes counts the target runes skipped before suffix.
// On a miss, skippedRunes is -1.
func (q query) matchPreparedSubsequence(preparedTarget string) (suffix string, skippedRunes int) {
	if q.mode&folded != 0 {
		return matchFoldSubsequence(q.preparedSource, preparedTarget)
	}

	for _, want := range q.preparedSource {
		for {
			if preparedTarget == "" {
				return "", -1
			}
			got, width := utf8.DecodeRuneInString(preparedTarget)
			preparedTarget = preparedTarget[width:]
			if got == want {
				break
			}
			skippedRunes++
		}
	}

	return preparedTarget, skippedRunes
}

func matchFoldSubsequence(source, target string) (suffix string, skippedRunes int) {
	var buf [3]rune
	for _, want := range source {
		want = unicode.ToLower(want)
		// After ToLower, only long s still needs an ASCII equivalent.
		if want == 'ſ' {
			want = 's'
		}
		// Only nil means unchecked. A rune may have no non-ASCII alternatives.
		var alternatives []rune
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
			} else {
				if alternatives == nil {
					alternatives = appendFoldAlternatives(buf[:0], want)
				}
				if slices.Contains(alternatives, got) {
					break
				}
			}
			skippedRunes++
		}
	}
	return target, skippedRunes
}

// appendFoldAlternatives skips want and ASCII runes because the scan checks them directly.
func appendFoldAlternatives(dst []rune, want rune) []rune {
	for r := unicode.SimpleFold(want); r != want; r = unicode.SimpleFold(r) {
		if r >= utf8.RuneSelf {
			dst = append(dst, r)
		}
	}
	// ToLower maps İ to i, but SimpleFold keeps them apart.
	if want == 'i' {
		dst = append(dst, 'İ')
	}
	return dst
}
