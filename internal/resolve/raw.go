package resolve

import (
	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// checkRaw reports every raw Typst block, for --no-raw (doc 03, Raw Typst).
func checkRaw(doc *ir.Document) config.Errors {
	var errs config.Errors
	ir.Walk(doc, func(n ir.Node) bool {
		if raw, ok := n.(*ir.RawTypst); ok {
			errs = append(errs, newError(raw.Pos, CodeRawDisabled,
				"raw Typst block is not allowed with --no-raw", "remove the block, or run pgm without --no-raw"))
		}
		return true
	})
	return errs
}
