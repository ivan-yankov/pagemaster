package numbering

import (
	"errors"
	"strings"
	"testing"
)

// Tests for task 019: pattern language of doc 05 (parser and formatter).

// mustParse parses a pattern that the test expects to be valid.
func mustParse(t *testing.T, pattern string) Pattern {
	t.Helper()
	p, err := Parse(pattern)
	if err != nil {
		t.Fatalf("Parse(%q): %v", pattern, err)
	}
	return p
}

// Acceptance: "Patterns from 05-numbering-and-lists.md format correctly:
// 1., 1.1., I., (2.3), appendix numbers". Appendix numbers that depend on
// the counter state are in TestINV_NUM_3.
func TestPatternFormat(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		values  Values
		want    string
	}{
		// Patterns written in doc 05.
		{"level 1", "{h1}.", Values{H: [6]int{1}}, "1."},
		{"level 2", "{h1}.{h2}.", Values{H: [6]int{1, 1}}, "1.1."},
		{"level 3", "{h1}.{h2}.{h3}.", Values{H: [6]int{1, 1, 1}}, "1.1.1."},
		{"flat roman level 1", "{h1:roman}.", Values{H: [6]int{1}}, "I."},
		{"flat roman level 2", "{h2}.", Values{H: [6]int{4, 2}}, "2."},
		{"appendix", "{n}", Values{H: [6]int{2}, N: 2}, "2"},
		{"appendix alpha_upper", "{n:alpha_upper}", Values{H: [6]int{2}, N: 2}, "B"},
		{"equation", "({h1}.{n})", Values{H: [6]int{2}, N: 3}, "(2.3)"},
		{"global equation", "({n})", Values{H: [6]int{2}, N: 7}, "(7)"},
		{"figure", "{h1}.{n}", Values{H: [6]int{1}, N: 2}, "1.2"},
		{"ordered list", "{n})", Values{N: 10}, "10)"},

		// Every heading token reads its own counter.
		{"all levels", "{h1}.{h2}.{h3}.{h4}.{h5}.{h6}",
			Values{H: [6]int{1, 2, 3, 4, 5, 6}, N: 9}, "1.2.3.4.5.6"},
		{"explicit arabic", "{h1:arabic}.{n:arabic}", Values{H: [6]int{3}, N: 12}, "3.12"},
		{"style per token", "{h1:roman}-{h2:alpha}-{n:roman_lower}",
			Values{H: [6]int{2, 3}, N: 4}, "II-c-iv"},
		{"repeated token", "{n}/{n:roman}", Values{N: 5}, "5/V"},

		// "Any other characters are literal". Digits, letters that are Typst
		// numbering symbols, percent signs and multi-byte text included.
		{"brackets and spaces", "[ {n} ]", Values{N: 1}, "[ 1 ]"},
		{"no token", "A1i*", Values{N: 5}, "A1i*"},
		{"letters next to token", "Ia{n}1", Values{N: 5}, "Ia51"},
		{"percent", "%d {n}%", Values{N: 5}, "%d 5%"},
		{"token text without braces", "h1 n:{n}", Values{H: [6]int{7}, N: 5}, "h1 n:5"},
		{"multi-byte", "№ {h1} – {n}°", Values{H: [6]int{1}, N: 2}, "№ 1 – 2°"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := mustParse(t, tc.pattern).Format(tc.values); got != tc.want {
				t.Errorf("Format(%q, %+v) = %q, want %q", tc.pattern, tc.values, got, tc.want)
			}
		})
	}
}

// TestNumberStyles checks the number styles of doc 05 for boundary values.
// Typst draws the final numbers (D-09), so the expected strings are those of
// numbering("1" | "I" | "i" | "a" | "A", n) in the pinned Typst 0.15.1.
func TestNumberStyles(t *testing.T) {
	tests := []struct {
		n                                            int
		arabic, roman, romanLower, alpha, alphaUpper string
	}{
		{1, "1", "I", "i", "a", "A"},
		{4, "4", "IV", "iv", "d", "D"},
		{9, "9", "IX", "ix", "i", "I"},
		{14, "14", "XIV", "xiv", "n", "N"},
		{26, "26", "XXVI", "xxvi", "z", "Z"},
		{27, "27", "XXVII", "xxvii", "aa", "AA"},
		{28, "28", "XXVIII", "xxviii", "ab", "AB"},
		{52, "52", "LII", "lii", "az", "AZ"},
		{53, "53", "LIII", "liii", "ba", "BA"},
		{702, "702", "DCCII", "dccii", "zz", "ZZ"},
		{703, "703", "DCCIII", "dcciii", "aaa", "AAA"},
		{1994, "1994", "MCMXCIV", "mcmxciv", "bxr", "BXR"},
		{3999, "3999", "MMMCMXCIX", "mmmcmxcix", "ewu", "EWU"},
	}
	for _, tc := range tests {
		for _, s := range []struct{ style, want string }{
			{"arabic", tc.arabic}, {"roman", tc.roman}, {"roman_lower", tc.romanLower},
			{"alpha", tc.alpha}, {"alpha_upper", tc.alphaUpper},
		} {
			got := mustParse(t, "{n:"+s.style+"}").Format(Values{N: tc.n})
			if got != s.want {
				t.Errorf("%d as %s = %q, want %q", tc.n, s.style, got, s.want)
			}
		}
	}
}

// TestNumberStylesZero: a counter is 0 when an element or a deeper heading
// comes before the first heading of a level used in its pattern. Doc 05 does
// not define roman and alpha for 0; the expected strings are what the pinned
// Typst 0.15.1 draws, so that Go and the PDF agree and no part is dropped.
func TestNumberStylesZero(t *testing.T) {
	tests := []struct{ pattern, want string }{
		{"({h1}.{n})", "(0.1)"},
		{"({h1:roman}.{n})", "(N.1)"},
		{"({h1:roman_lower}.{n})", "(n.1)"},
		{"({h1:alpha}.{n})", "(0.1)"},
		{"({h1:alpha_upper}.{n})", "(0.1)"},
	}
	for _, tc := range tests {
		if got := mustParse(t, tc.pattern).Format(Values{N: 1}); got != tc.want {
			t.Errorf("Format(%q) with h1 = 0: %q, want %q", tc.pattern, got, tc.want)
		}
	}
}

// Acceptance: "Unknown token is an error with position inside the pattern".
// Col is 1-based and counts characters, not bytes, like the columns of
// config errors. It points at the "{" of the faulty token, or at a "}" that
// closes nothing.
func TestPatternErrors(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		col     int
		mention string // text the message must quote; "" = not checked
	}{
		{"unknown token", "{x}", 1, "x"},
		{"unknown token after literal", "({foo})", 2, "foo"},
		{"unknown token after valid token", "{h1}.{m}.", 6, "m"},
		{"first of two errors", "{h1}{a}{b}", 5, "a"},
		{"level 0", "{h0}", 1, "h0"},
		{"level 7", "{h1}.{h7}", 6, "h7"},
		{"two digits", "{h10}", 1, "h10"},
		{"level missing", "{h}", 1, "h"},
		{"upper case token", "{H1}", 1, "H1"},
		{"space in token", "{ n }", 1, ""},
		{"empty token", "a{}", 2, ""},
		{"unknown style", "{h1}.{n:greek}", 6, "greek"},
		{"upper case style", "{n:Roman}", 1, "Roman"},
		{"empty style", "{n:}", 1, ""},
		{"style without token", "{:roman}", 1, ""},
		{"two styles", "{n:roman:alpha}", 1, ""},
		{"unknown token with valid style", "{x:roman}", 1, "x"},

		{"unclosed at end", "{h1}.{n", 6, ""},
		{"lone open brace", "a {", 3, ""},
		{"unclosed before next token", "({h1.{n})", 2, ""},
		{"doubled open brace", "{{n}", 1, ""},
		{"lone close brace", "{n}}", 4, ""},
		{"close brace only", "a}", 2, ""},

		// Two- and three-byte literals before the error.
		{"after cyrillic", "Гл. {x}", 5, "x"},
		{"after dash", "–{h1}–{h9}", 7, "h9"},
		{"multi-byte token", "№{ф}", 2, "ф"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := Parse(tc.pattern)
			if err == nil {
				t.Fatalf("Parse(%q) = %+v, want an error", tc.pattern, p)
			}
			var perr *PatternError
			if !errors.As(err, &perr) {
				t.Fatalf("Parse(%q): error is %T (%v), want *PatternError", tc.pattern, err, err)
			}
			if perr.Pattern != tc.pattern {
				t.Errorf("Pattern = %q, want %q", perr.Pattern, tc.pattern)
			}
			if perr.Col != tc.col {
				t.Errorf("Parse(%q): Col = %d, want %d (%v)", tc.pattern, perr.Col, tc.col, err)
			}
			if !strings.Contains(err.Error(), tc.mention) {
				t.Errorf("Parse(%q): message %q does not mention %q", tc.pattern, err, tc.mention)
			}
		})
	}
}
