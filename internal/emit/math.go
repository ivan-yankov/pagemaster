package emit

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// This file is the only place where the text of formulas is handled (doc 07).

const equationStyle = "equation"

// equation writes a display equation as native Typst math. place is the argument
// for its offset.
func (b *bodyWriter) equation(n *ir.MathDisplay, place string) {
	b.block(equationStyle, n.Pos, "#pm-equation("+displayMath(n.Source)+numberArgs(n.Attrs)+place+b.keepArg(equationStyle)+")")
}

// displayMath returns a block equation. The source is Typst math and is not
// changed. The line end before the closing `$` keeps a comment or a backslash at
// the end of the source from hiding the `$` (doc 08, Emission rules).
func displayMath(source string) string { return "$ " + source + "\n$" }

// inlineMath returns an inline formula. The source is Typst math and is not
// changed. White space after the opening `$` could make it display math, so an
// empty comment stands before it. The line end before the closing `$` is as in
// displayMath, but only where it can be needed: also for a "#", because Typst
// reads the `$` after a final "#" or "#context" as the start of a nested formula
// (doc 08, Emission rules).
func inlineMath(source string) string {
	start, end := "$", "$"
	if first, _ := utf8.DecodeRuneInString(source); unicode.IsSpace(first) {
		start = "$/**/"
	}
	if strings.Contains(source, "//") || strings.Contains(source, "#") || strings.HasSuffix(source, `\`) {
		end = "\n$"
	}
	return start + source + end
}
