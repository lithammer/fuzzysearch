package fuzzy

import (
	"strings"
	"testing"
)

var levenshteinDistanceTests = []struct {
	s, t   string
	wanted int
}{
	{"zazz", deBelloGallico + " zazz", 1544},
	{"zazz", "zazz " + deBelloGallico, 1544},
	{"a", "a", 0},
	{"ab", "ab", 0},
	{"ab", "aa", 1},
	{"ab", "aaa", 2},
	{"bbb", "a", 3},
	{"kitten", "sitting", 3},
	{"ёлка", "ёлочка", 2},
	{"ветер", "ёлочка", 6},
	{"中国", "中华人民共和国", 5},
	{"日本", "中华人民共和国", 7},
	{"abcd", "zabc", 2},
	{"x" + strings.Repeat("a", 63), strings.Repeat("a", 63) + "y", 2},
	{"\uFFFDx\uFFFD", "\xffabcde\xff", 5},
}

func TestLevenshtein(t *testing.T) {
	for _, test := range levenshteinDistanceTests {
		distance := LevenshteinDistance(test.s, test.t)
		if distance != test.wanted {
			t.Errorf("LevenshteinDistance(%q, %q) = %d, want %d",
				test.s, test.t, distance, test.wanted)
		}
	}
}

func BenchmarkLevenshteinDistance(b *testing.B) {
	ldt := levenshteinDistanceTests[2]
	ldt2 := levenshteinDistanceTests[5]
	for b.Loop() {
		LevenshteinDistance(ldt.s, ldt.t)
		LevenshteinDistance(ldt2.s, ldt2.t)
	}
}

func BenchmarkLevenshteinDistanceBigLate(b *testing.B) {
	ldt := levenshteinDistanceTests[0]
	for b.Loop() {
		LevenshteinDistance(ldt.s, ldt.t)
	}
}

func BenchmarkLevenshteinDistanceBigEarly(b *testing.B) {
	ldt := levenshteinDistanceTests[1]
	for b.Loop() {
		LevenshteinDistance(ldt.s, ldt.t)
	}
}
