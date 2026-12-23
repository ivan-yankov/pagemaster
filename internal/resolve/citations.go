package resolve

import (
	"fmt"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// checkCitations compares the cited keys with the .bib entries (INV-REF-5):
// a missing key is an error, an entry that is never cited is a warning. A
// key repeated within one citation is reported once.
func checkCitations(doc *ir.Document, bib []BibEntry, cfg *config.Resolved) (errs, warnings config.Errors) {
	known := map[string]bool{}
	keys := make([]string, 0, len(bib))
	for _, e := range bib {
		known[e.Key] = true
		keys = append(keys, e.Key)
	}
	fallback := "add the entry to the .bib file, or correct the key"
	if cfg.PGM == nil || cfg.PGM.Bibliography == nil {
		fallback = "set bibliography in pgm.yml to a .bib file that has the entry"
	}

	cited := map[string]bool{}
	ir.Walk(doc, func(n ir.Node) bool {
		c, ok := n.(*ir.Citation)
		if !ok {
			return true
		}
		reported := map[string]bool{}
		for _, key := range c.Keys {
			cited[key] = true
			if known[key] || reported[key] {
				continue
			}
			reported[key] = true
			hint := fallback
			if s := config.Suggest(key, keys); s != "" {
				hint = fmt.Sprintf("did you mean %q?", s)
			}
			errs = append(errs, newError(c.Pos, CodeUnknownCitation,
				fmt.Sprintf("unknown citation key %q", key), hint))
		}
		return true
	})

	for _, e := range bib {
		if !cited[e.Key] {
			warnings = append(warnings, newError(e.Pos, CodeUnusedEntry,
				fmt.Sprintf("bibliography entry %q is never cited", e.Key),
				"cite the entry, or remove it from the .bib file"))
		}
	}
	return errs, warnings
}
