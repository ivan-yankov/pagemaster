package resolve

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// codeLanguages has the names of code languages that Typst 0.15.1, the pinned version,
// knows: one on a line, in lower case. To make it again for another version, run
// spike/031-footnotes-code/run.sh 5 and copy out/languages.txt over code_languages.txt.
//
//go:embed code_languages.txt
var codeLanguages string

// KnownCodeLanguage reports whether Typst knows the language of a code block. Case does
// not matter (doc 03, Code blocks).
func KnownCodeLanguage(lang string) bool {
	return lang != "" && strings.Contains("\n"+codeLanguages, "\n"+strings.ToLower(lang)+"\n")
}

// checkCodeLanguages warns about every code block in a language that Typst does not know.
func checkCodeLanguages(doc *ir.Document) config.Errors {
	var warnings config.Errors
	ir.Walk(doc, func(n ir.Node) bool {
		b, ok := n.(*ir.CodeBlock)
		// An info string that starts with { is already the error E-SRC-RAW.
		if ok && b.Lang != "" && !strings.HasPrefix(b.Lang, "{") && !KnownCodeLanguage(b.Lang) {
			warnings = append(warnings, newError(b.Pos, CodeUnknownCodeLang,
				fmt.Sprintf("unknown code language %q; the block is printed as plain text", b.Lang),
				`use a language name that Typst knows, such as "python", or remove the name`))
		}
		return true
	})
	return warnings
}
