package resolve

import (
	"fmt"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// checkCitations compares the cited keys with the .bib entries (INV-REF-5):
// a missing key is an error, an entry that is neither cited nor reached from a
// cited entry through its parents is a warning. A key repeated within one
// citation is reported once.
func checkCitations(doc *ir.Document, bib []BibEntry, cfg *config.Resolved) (errs, warnings config.Errors) {
	known := map[string]bool{}
	parents := map[string][]string{}
	keys := make([]string, 0, len(bib))
	for _, e := range bib {
		known[e.Key] = true
		parents[e.Key] = append(parents[e.Key], e.Parents...)
		keys = append(keys, e.Key)
	}
	fallback := "add the entry to the .bib file, or correct the key"
	if cfg.PGM == nil || cfg.PGM.Bibliography == nil {
		fallback = "set bibliography in pgm.yml to a .bib file that has the entry"
	}

	var reached []string // cited keys, then also their parents
	ir.Walk(doc, func(n ir.Node) bool {
		c, ok := n.(*ir.Citation)
		if !ok {
			return true
		}
		reported := map[string]bool{}
		for _, key := range c.Keys {
			reached = append(reached, key)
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

	used := map[string]bool{}
	for len(reached) > 0 {
		key := reached[len(reached)-1]
		reached = reached[:len(reached)-1]
		if !used[key] {
			used[key] = true
			reached = append(reached, parents[key]...)
		}
	}
	for _, e := range bib {
		if !used[e.Key] {
			warnings = append(warnings, newError(e.Pos, CodeUnusedEntry,
				fmt.Sprintf("bibliography entry %q is neither cited nor a parent of a cited entry", e.Key),
				"cite the entry, or remove it from the .bib file"))
		}
	}
	return errs, warnings
}
