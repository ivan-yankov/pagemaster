package resolve

import (
	"fmt"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// checkLanguage reports every element that prints a locale label when the
// language is not set (doc 10, Locale error codes; D-46). refs are the
// references without another error, unnumbered the headings without a number.
func checkLanguage(doc *ir.Document, cfg *config.Resolved, refs []*ir.Ref, unnumbered map[*ir.Heading]bool) config.Errors {
	if cfg.PGM.Language != nil {
		return nil
	}
	var errs config.Errors
	report := func(pos ir.Pos, what string) {
		errs = append(errs, newError(pos, CodeNoLanguage,
			what+" in the language of the document, but language is not set",
			"set language in pgm.yml, e.g. language: en"))
	}
	walkParts(doc, func(n ir.Node, appendix bool) bool {
		switch n := n.(type) {
		case *ir.Directive:
			switch n.Name {
			case "toc", "lof", "lot", "index", "bibliography":
				report(n.Pos, fmt.Sprintf("{%s} prints a title", n.Name))
			}
		case *ir.Heading:
			if appendix && n.Level == 1 && !unnumbered[n] {
				report(n.Pos, "a numbered appendix heading prints a word")
			}
		case *ir.Figure:
			if !n.Attrs.Unnumbered {
				report(n.Pos, fmt.Sprintf("a numbered %s prints a word", n.Kind()))
			}
		case *ir.Table:
			if !n.Attrs.Unnumbered {
				report(n.Pos, "a numbered table prints a word")
			}
		}
		return true
	})
	for _, r := range refs {
		labelKind, _, _ := strings.Cut(r.Label, ":")
		if kind := config.RefKind(labelKind); cfg.Refs[kind].HasName() {
			report(r.Pos, fmt.Sprintf("the reference format refs.%s prints a word", kind))
		}
	}
	return errs
}
