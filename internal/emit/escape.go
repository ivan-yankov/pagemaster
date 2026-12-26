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

// lineEnds are the characters that end a line in Typst. A "\r\n" is one line end.
const lineEnds = "\n\r\v\f\u0085\u2028\u2029"

// markupSpace are the characters Typst reads as white space in markup.
const markupSpace = " \t" + lineEnds

// countLines returns the number of line ends in s as Typst counts them.
func countLines(s string) int {
	n := -strings.Count(s, "\r\n")
	for _, r := range s {
		if strings.ContainsRune(lineEnds, r) {
			n++
		}
	}
	return n
}

// markupWriter writes the inline content of one block as markup (INV-BE-1). A
// run of white space becomes one line end if it has a "\n", otherwise one
// space: Typst prints it as one space anyway, but would read two line ends as
// the end of the paragraph. A run can go on across the edges of calls; it is
// written where it starts. White space at the edges of the block is dropped.
type markupWriter struct {
	b       strings.Builder
	space   string // the pending run of white space
	printed bool   // there is text after the last run
	last    int    // offset of the last written run, 0 if there is none
}

// text writes s so that Typst prints it as s.
func (w *markupWriter) text(s string) {
	for _, r := range s {
		if strings.ContainsRune(markupSpace, r) {
			if r == '\n' {
				w.space = "\n"
			} else if w.space == "" {
				w.space = " "
			}
			continue
		}
		w.endSpace()
		w.printed = true
		if strings.ContainsRune(markupChars, r) {
			w.b.WriteByte('\\')
		}
		w.b.WriteRune(r)
	}
}

// open starts a call with a content block, for example `underline`.
func (w *markupWriter) open(call string) {
	w.endSpace()
	w.b.WriteString("#" + call + "[")
}

// close ends the call. Without the ";" Typst would read text such as "(" as a
// continuation of the call.
func (w *markupWriter) close() {
	w.endSpace()
	w.b.WriteString("];")
}

// call writes a call that prints something but has no content block, for example
// a reference. White space next to it stays.
func (w *markupWriter) call(code string) { w.raw("#" + code + ";") }

// raw writes markup that prints something, such as a formula, without a change.
// White space next to it stays.
func (w *markupWriter) raw(markup string) {
	w.endSpace()
	w.printed = true
	w.b.WriteString(markup)
}

// mark writes a call that prints nothing directly after the text before it. White space
// between them comes after the call, so the mark stays at the last word.
func (w *markupWriter) mark(code string) { w.b.WriteString("#" + code + ";") }

// endSpace writes the pending white space, unless it is at the start of the
// block or continues a run that is already written.
func (w *markupWriter) endSpace() {
	if w.space == "" {
		return
	}
	if w.printed {
		w.last = w.b.Len()
		w.b.WriteString(w.space)
	}
	w.space, w.printed = "", false
}

// String returns the markup without white space at its end, also when that is
// inside a call.
func (w *markupWriter) String() string {
	s := w.b.String()
	if !w.printed && w.last > 0 {
		return s[:w.last] + s[w.last+1:]
	}
	return s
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
