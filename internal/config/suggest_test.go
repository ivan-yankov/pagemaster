package config

import (
	"fmt"
	"testing"
)

// Tests for the did-you-mean hint of INV-CFG-1 (doc 04). How many edits are
// allowed depends on the length of the unknown word in characters.

// Each word is compared with a candidate of the same length whose last
// characters are replaced, so the number of edits is known exactly.
func TestSuggestLimit(t *testing.T) {
	alphabets := []struct {
		name           string
		letters, other []rune
	}{
		{"latin", []rune("abcdefghijklmno"), []rune("123456")},
		// Two bytes per character: counting bytes would double the length.
		{"cyrillic", []rune("абвгдежзийклмно"), []rune("ъыьэюя")},
	}
	limits := []struct{ length, edits int }{
		{1, 0}, {2, 0}, {3, 1}, {4, 1}, {5, 1}, {6, 2}, {7, 2}, {8, 2},
		{9, 3}, {11, 3}, {12, 4}, {14, 4}, {15, 5},
	}
	for _, a := range alphabets {
		for _, l := range limits {
			t.Run(fmt.Sprintf("%s/%d", a.name, l.length), func(t *testing.T) {
				word := string(a.letters[:l.length])
				edited := func(n int) string {
					return string(a.letters[:l.length-n]) + string(a.other[:n])
				}
				if l.edits > 0 {
					c := edited(l.edits)
					if got := Suggest(word, []string{c}); got != c {
						t.Errorf("Suggest(%q, %q) = %q, want the candidate (%d edits)", word, c, got, l.edits)
					}
				}
				c := edited(l.edits + 1)
				if got := Suggest(word, []string{c}); got != "" {
					t.Errorf("Suggest(%q, %q) = %q, want none (%d edits)", word, c, got, l.edits+1)
				}
			})
		}
	}
}

func TestSuggest(t *testing.T) {
	tests := []struct {
		name, word string
		candidates []string
		want       string
	}{
		{"short word", "no", []string{"p"}, ""},
		{"short word, swapped letters", "no", []string{"on"}, ""},
		{"swapped letters", "titel", []string{"subtitle", "title", "date"}, "title"},
		{"swapped cyrillic letters", "титлу", []string{"титул"}, "титул"},
		{"one cyrillic letter", "дота", []string{"дата"}, "дата"},
		{"closest candidate", "abcdef", []string{"abcdxy", "abcdeg"}, "abcdeg"},
		// The length of the unknown word counts, not of the candidate.
		{"longer candidate, one edit", "ab", []string{"abc"}, ""},
		{"shorter candidate, one edit", "abc", []string{"ab"}, "ab"},
		{"longer candidate, two edits", "abcde", []string{"abcdefg"}, ""},
		{"shorter candidate, two edits", "abcdef", []string{"abcd"}, "abcd"},
		{"no candidates", "title", nil, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Suggest(tc.word, tc.candidates); got != tc.want {
				t.Errorf("Suggest(%q, %q) = %q, want %q", tc.word, tc.candidates, got, tc.want)
			}
		})
	}
}
