package emit

import (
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
