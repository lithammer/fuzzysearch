package fuzzy

import (
	"slices"
	"testing"
)

func TestRankFindFunc(t *testing.T) {
	source := "131"
	targets := []string{"121", "abc", "131", "1311", "121"}
	var checked []string
	got := RankFindFunc(source, targets, func(s, target string) bool {
		if s != source {
			t.Errorf("source = %q, want %q", s, source)
		}
		checked = append(checked, target)
		return LevenshteinDistance(s, target) <= 1
	})
	want := Ranks{
		{source, "121", 1, 0},
		{source, "131", 0, 2},
		{source, "1311", 1, 3},
		{source, "121", 1, 4},
	}
	if !slices.Equal(got, want) {
		t.Errorf("RankFindFunc = %+v, want %+v", got, want)
	}
	if !slices.Equal(checked, targets) {
		t.Errorf("predicate calls = %v, want %v", checked, targets)
	}

	if got := RankFindFunc(source, targets, func(string, string) bool { return false }); len(got) != 0 {
		t.Errorf("RankFindFunc = %+v, want no matches", got)
	}
	rejectEmptyTargets := func(string, string) bool {
		t.Fatal("called for empty targets")
		return false
	}
	if got := RankFindFunc(source, nil, rejectEmptyTargets); len(got) != 0 {
		t.Errorf("RankFindFunc = %+v, want no matches", got)
	}
}
