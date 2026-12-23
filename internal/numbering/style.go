package numbering

import (
	"strconv"
	"strings"
)

// style is a number style as written in a token ({x:style}).
type style string

const (
	styleArabic     style = "arabic"
	styleRoman      style = "roman"
	styleRomanLower style = "roman_lower"
	styleAlpha      style = "alpha"
	styleAlphaUpper style = "alpha_upper"
)

func parseStyle(name string) (style, bool) {
	switch s := style(name); s {
	case styleArabic, styleRoman, styleRomanLower, styleAlpha, styleAlphaUpper:
		return s, true
	}
	return "", false
}

// format writes the counter value n >= 0 as Typst's numbering() does, so
// that numbers known in Go equal those in the PDF.
func (s style) format(n int) string {
	switch s {
	case styleRoman:
		return roman(n)
	case styleRomanLower:
		return strings.ToLower(roman(n))
	case styleAlpha:
		return alpha(n)
	case styleAlphaUpper:
		return strings.ToUpper(alpha(n))
	default:
		return strconv.Itoa(n)
	}
}

// roman returns the upper-case roman numeral of n. Zero is "N" (nulla), as
// in Typst. From 4000 on Typst draws overlined letters; this repeats M.
func roman(n int) string {
	if n == 0 {
		return "N"
	}
	var b strings.Builder
	for _, d := range []struct {
		value  int
		symbol string
	}{
		{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
		{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
		{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
	} {
		for ; n >= d.value; n -= d.value {
			b.WriteString(d.symbol)
		}
	}
	return b.String()
}

// alpha returns a..z, aa, ab, .. for n >= 1. There is no letter for zero, so
// it is "0", as in Typst.
func alpha(n int) string {
	if n == 0 {
		return "0"
	}
	var s string
	for ; n > 0; n = (n - 1) / 26 {
		s = string(rune('a'+(n-1)%26)) + s
	}
	return s
}
