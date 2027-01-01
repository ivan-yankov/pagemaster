package resolve

import (
	"fmt"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// headingNumbersOn tells whether headings without {-} have numbers, in the appendix or
// outside it. The setting has no effect in the appendix (INV-NUM-3).
func headingNumbersOn(appendix bool, cfg *config.Resolved) bool {
	return appendix || *cfg.Layout.Numbering.Heading.Enabled // set by the base template
}

// unnumberedHeadings returns the headings without a number: those with {-}, and
// with numbering.heading.enabled false all those outside the appendix (INV-NUM-1,
// INV-NUM-3).
func unnumberedHeadings(doc *ir.Document, cfg *config.Resolved) map[*ir.Heading]bool {
	out := map[*ir.Heading]bool{}
	walkParts(doc, func(n ir.Node, appendix bool) bool {
		if h, ok := n.(*ir.Heading); ok && (h.Attrs.Unnumbered || !headingNumbersOn(appendix, cfg)) {
			out[h] = true
		}
		return true
	})
	return out
}

// checkHeadingLevels reports every numbered heading of a level without a
// pattern (INV-NUM-13). unnumbered are the headings without a number.
func checkHeadingLevels(doc *ir.Document, cfg *config.Resolved, unnumbered map[*ir.Heading]bool) config.Errors {
	var errs config.Errors
	ir.Walk(doc, func(n ir.Node) bool {
		if h, ok := n.(*ir.Heading); ok && !unnumbered[h] && h.Level > len(cfg.Numbering.Headings) {
			errs = append(errs, newError(h.Pos, CodeHeadingLevel,
				fmt.Sprintf("numbered heading of level %d, which has no numbering pattern", h.Level),
				"add a pattern to numbering.heading.levels or mark the heading {-}"))
		}
		return true
	})
	return errs
}
