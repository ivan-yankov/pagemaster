package resolve

import (
	"fmt"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// checkHeadingLevels reports every numbered heading of a level without a
// pattern (INV-NUM-13).
func checkHeadingLevels(doc *ir.Document, cfg *config.Resolved) config.Errors {
	var errs config.Errors
	ir.Walk(doc, func(n ir.Node) bool {
		if h, ok := n.(*ir.Heading); ok && !h.Attrs.Unnumbered && h.Level > len(cfg.Numbering.Headings) {
			errs = append(errs, newError(h.Pos, CodeHeadingLevel,
				fmt.Sprintf("numbered heading of level %d, which has no numbering pattern", h.Level),
				"add a pattern to numbering.heading.levels or mark the heading {-}"))
		}
		return true
	})
	return errs
}
