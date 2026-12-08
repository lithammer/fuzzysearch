package fuzzy

import (
	"strings"
	"unicode/utf8"
)

// LevenshteinDistance returns the fewest rune insertions, deletions, or
// substitutions needed to change s into t. Scratch space grows at most
// linearly with the byte length of the shorter input.
func LevenshteinDistance(s, t string) int {
	if s == t {
		return 0
	}
	for len(s) > 0 && len(t) > 0 {
		a, n := utf8.DecodeRuneInString(s)
		b, m := utf8.DecodeRuneInString(t)
		if a != b {
			break
		}
		s, t = s[n:], t[m:]
	}
	for len(s) > 0 && len(t) > 0 {
		a, n := utf8.DecodeLastRuneInString(s)
		b, m := utf8.DecodeLastRuneInString(t)
		if a != b {
			break
		}
		s, t = s[:len(s)-n], t[:len(t)-m]
	}
	if len(s) == 0 || len(t) == 0 {
		return utf8.RuneCountInString(s) + utf8.RuneCountInString(t)
	}

	if len(s) > len(t) {
		s, t = t, s
	}
	if isASCII(s) {
		return editDistance([]byte(s), t)
	}
	return editDistance([]rune(s), t)
}

// Both inputs must be nonempty. A byte source must be ASCII.
func editDistance[T byte | rune](source []T, target string) int {
	if len(source) == 1 {
		// Insert all but one target rune. If none matches, also substitute the source rune.
		distance := utf8.RuneCountInString(target)
		if strings.ContainsRune(target, rune(source[0])) {
			distance--
		}
		return distance
	}

	row := make([]int, 64)
	if len(source) <= len(row) {
		row = row[:len(source)]
	} else {
		row = make([]int, len(source))
	}
	for i := range row {
		row[i] = i + 1
	}

	targetRunes := 0
	for _, b := range target {
		// At row entry, row[i] is the distance from source[:i+1] to the prefix before b.
		diagonal := targetRunes
		targetRunes++
		left := targetRunes
		for i, a := range source {
			above := row[i]
			if rune(a) == b {
				left = diagonal
			} else {
				left = min(left, above, diagonal) + 1
			}
			row[i] = left
			diagonal = above
		}
	}
	return row[len(row)-1]
}
