package config

import "unicode/utf8"

// suggest returns the candidate closest to key by edit distance, or "" when
// none is close enough to be a plausible typo (see maxEdits).
func suggest(key string, candidates []string) string {
	best, bestDist := "", -1
	for _, c := range candidates {
		d := editDistance(key, c)
		if bestDist < 0 || d < bestDist {
			best, bestDist = c, d
		}
	}
	if bestDist < 0 || bestDist > maxEdits(key) {
		return ""
	}
	return best
}

// maxEdits is the number of edits at which a candidate still counts as a typo
// of key. It grows with the length of key in characters, not bytes: in a short
// word a few edits replace most of it and would suggest an unrelated name.
func maxEdits(key string) int {
	switch n := utf8.RuneCountInString(key); {
	case n <= 2:
		return 0
	case n <= 5:
		return 1
	case n <= 8:
		return 2
	default:
		return n / 3
	}
}

// editDistance is the optimal string alignment distance: insertions,
// deletions, substitutions and adjacent transpositions each cost 1, so
// "titel" is one edit from "title".
func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev2 := make([]int, len(rb)+1)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				cur[j] = min(cur[j], prev2[j-2]+1)
			}
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[len(rb)]
}

// Suggest returns the candidate closest to key by edit distance, or "" when
// none is close enough to be a plausible typo. The number of edits allowed
// depends on the length of key in characters. It is the did-you-mean logic of
// config errors, exported for other strict loaders (i18n locale files).
func Suggest(key string, candidates []string) string {
	return suggest(key, candidates)
}
