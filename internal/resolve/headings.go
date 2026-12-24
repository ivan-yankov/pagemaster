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

// checkLanguage reports every element that prints a locale label when the
// language is not set (D-46).
func checkLanguage(doc *ir.Document, cfg *config.Resolved) config.Errors {
	if cfg.PGM.Language != nil {
		return nil
	}
	var errs config.Errors
	ir.Walk(doc, func(n ir.Node) bool {
		if d, ok := n.(*ir.Directive); ok && d.Name == "toc" {
			errs = append(errs, newError(d.Pos, CodeNoLanguage,
				"{toc} prints a title in the language of the document, but language is not set",
				"set language in pgm.yml, e.g. language: en"))
		}
		return true
	})
	return errs
}
