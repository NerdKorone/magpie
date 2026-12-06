package hoard

import "testing"

func TestScoreMatchesSubsequence(t *testing.T) {
	cases := []struct {
		needle, hay string
		want        bool
	}{
		{"git", "git reset --hard", true},
		{"grh", "git reset --hard", true},
		{"GIT", "git push", true},
		{"xyz", "git reset --hard", false},
		{"", "anything", true},
		{"push", "", false},
		{"đẩy", "git đẩy lên", true},
	}
	for _, c := range cases {
		got := Score(c.needle, c.hay)
		if (got > 0) != c.want {
			t.Errorf("Score(%q, %q) = %d, want match=%v", c.needle, c.hay, got, c.want)
		}
	}
}

func TestScorePrefersTightMatches(t *testing.T) {
	tight := Score("push", "push")
	loose := Score("push", "please push the puffy hot soup")
	if tight <= loose {
		t.Fatalf("exact match scored %d, scattered match scored %d", tight, loose)
	}
}

func TestScorePrefersWordStarts(t *testing.T) {
	wordStart := Score("push", "git push")
	midWord := Score("push", "git apush")
	if wordStart <= midWord {
		t.Fatalf("word start scored %d, mid word scored %d", wordStart, midWord)
	}
}
