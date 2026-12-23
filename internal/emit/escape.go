package emit

import (
	"fmt"
	"strings"
	"unicode"
)

// markupChars are the characters that can start or end markup in Typst 0.15.1,
// alone or as the start of a sequence such as "//", "--", "..." or "1.". Each
// one is always escaped, so the result does not depend on its neighbours.
//
// Quotes are not here: Typst must see them to apply text.smart_quotes.
const markupChars = "\\[]#$*_`~<@/-.=+"

// markupSpace are the characters Typst reads as white space in markup. All
// but the first two are line ends for Typst, also when it counts lines.
const markupSpace = " \t\n\r\v\f\u0085\u2028\u2029"

// escape returns markup that Typst prints as s (INV-BE-1). A run of white
// space becomes one line end if it has a "\n", otherwise one space: Typst
// prints it as one space anyway, but would read two line ends as the end of the
// paragraph. White space around s is dropped.
func escape(s string) string {
	var b strings.Builder
	space := "" // the pending run of white space
	for _, r := range strings.Trim(s, markupSpace) {
		if strings.ContainsRune(markupSpace, r) {
			if r == '\n' {
				space = "\n"
			} else if space == "" {
				space = " "
			}
			continue
		}
		b.WriteString(space)
		space = ""
		if strings.ContainsRune(markupChars, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// quote returns s as a Typst string literal.
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case unicode.IsPrint(r):
			b.WriteRune(r)
		default:
			fmt.Fprintf(&b, `\u{%x}`, r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
