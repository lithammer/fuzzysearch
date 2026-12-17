package fuzzy

import (
	"sort"
	"testing"
)

func FuzzFind(f *testing.F) {
	f.Fuzz(func(t *testing.T, n string, h []byte) {
		s := make([]string, len(h))
		for i, b := range h {
			s[i] = string(b)
		}
		Find(n, s)
		FindFold(n, s)
		FindNormalized(n, s)
		FindNormalizedFold(n, s)
		r := RankFind(n, s)
		sort.Sort(r)
		// No need to sort the other Rank calls;
		// assume first sort can catch any bugs.
		RankFindFold(n, s)
		RankFindNormalized(n, s)
		RankFindNormalizedFold(n, s)
		if len(s) > 0 {
			x := s[0]
			LevenshteinDistance(n, x)
			Match(n, x)
			MatchFold(n, x)
			MatchNormalized(n, x)
			MatchNormalizedFold(n, x)
			RankDistance(n, x)
			RankDistanceFold(n, x)
			RankDistanceNormalized(n, x)
			RankDistanceNormalizedFold(n, x)
		}
	})
}

func FuzzMatchAndRank(f *testing.F) {
	f.Add("", "")
	f.Add("ab", "a界b")
	f.Add("ba", "ab")
	f.Add("\xff", "a\ufffd")
	f.Add("\ufffd", "a\ufffd")
	f.Add("\ufffd", "\xff")

	f.Fuzz(func(t *testing.T, source, target string) {
		sourceRunes, targetRunes := []rune(source), []rune(target)
		matched := 0
		for _, r := range targetRunes {
			if matched < len(sourceRunes) && r == sourceRunes[matched] {
				matched++
			}
		}

		wantMatch := matched == len(sourceRunes)
		wantRank := -1
		if wantMatch {
			wantRank = len(targetRunes) - len(sourceRunes)
		}
		if got := Match(source, target); got != wantMatch {
			t.Errorf("Match(%q, %q) = %t, want %t", source, target, got, wantMatch)
		}
		if got := RankMatch(source, target); got != wantRank {
			t.Errorf("RankMatch(%q, %q) = %d, want %d", source, target, got, wantRank)
		}
	})
}
