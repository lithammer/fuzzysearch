package fuzzy

import "unicode/utf8"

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
	runes := []rune(s)
	column := make([]int, 64)
	if len(runes) < len(column) {
		column = column[:len(runes)+1]
	} else {
		column = make([]int, len(runes)+1)
	}
	for i := range column {
		column[i] = i
	}

	for _, b := range t {
		diagonal := column[0]
		column[0]++
		for i, a := range runes {
			cost := 0
			if a != b {
				cost = 1
			}
			next := min(column[i+1]+1, column[i]+1, diagonal+cost)
			diagonal, column[i+1] = column[i+1], next
		}
	}
	return column[len(runes)]
}
