package hoard

import "strings"

func isBoundary(r rune) bool {
	switch r {
	case ' ', '\t', '-', '_', '/', '\\', '.', ':', ',', '(', ')', '[', ']', '{', '}', '=', '+', '|', '@', '#', '$':
		return true
	}
	return false
}

// Score rates how well needle matches hay. The needle only has to appear as a
// subsequence, case-insensitively, so "sycgt" finds "git sync". Consecutive
// runs, matches at word starts and short candidates score higher.
// A return value of 0 means "no match"; an empty needle matches everything weakly.
func Score(needle, hay string) int {
	n := []rune(strings.ToLower(strings.TrimSpace(needle)))
	h := []rune(strings.ToLower(hay))
	if len(n) == 0 {
		return 1
	}
	if len(h) == 0 {
		return 0
	}

	score := 0
	at := 0
	for k, want := range n {
		found := -1
		for i := at; i < len(h); i++ {
			if h[i] == want {
				found = i
				break
			}
		}
		if found < 0 {
			return 0
		}
		score += 10
		if k > 0 && found == at {
			score += 15 // landed right after the previous match
		}
		if found == 0 || isBoundary(h[found-1]) {
			score += 20 // start of a word
		}
		at = found + 1
	}

	score += 5
	score = score * 100 / (100 + len(h)/2) // prefer tighter matches
	if score < 1 {
		score = 1
	}
	return score
}
