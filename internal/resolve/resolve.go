// Package resolve makes the semantic checks on the whole document before
// rendering (doc 01, stage 4): labels and references, citation keys, heading
// levels, the language, the numbering of ordered lists with {continue}, the
// context of directives, the classes and keys of fenced divs, and the languages
// of code blocks. On request it rejects raw Typst blocks. It also numbers the
// index terms and sorts the entries of the index. It reads no files.
package resolve

import (
	"sort"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Codes of the semantic checks (doc 07, Reference and citation codes; doc 05,
// INV-NUM-13, Ordered lists and {continue}; doc 10, Locale error codes; doc 03,
// Block directives, Context checks, Classes and keys, Code blocks, Raw Typst).
const (
	CodeUnknownLabel    = "E-REF-UNKNOWN"
	CodeLabelKind       = "E-REF-KIND"
	CodeUnnumbered      = "E-REF-UNNUMBERED"
	CodeUnknownCitation = "E-CITE-UNKNOWN"
	CodeUnusedEntry     = "W-CITE-UNUSED"
	// CodeNoBibliography: citations in a document without {bibliography}.
	CodeNoBibliography = "E-CITE-NO-BIBLIOGRAPHY"
	CodeContinue       = "E-NUM-CONTINUE"
	CodeHeadingLevel   = "E-NUM-LEVEL"
	// CodeNoLanguage: an element prints a locale label, but language is not set
	// (doc 10). i18n uses the same code for an unknown language.
	CodeNoLanguage = "E-I18N-LANG"
	// CodeDirective: md uses the same code for errors in the directive itself.
	CodeDirective = "E-SRC-DIRECTIVE"
	CodeDivClass  = "E-SRC-DIV-CLASS"
	CodeDivKey    = "E-SRC-DIV-KEY"
	// CodeRawDisabled: a raw Typst block with --no-raw.
	CodeRawDisabled = "E-SRC-RAW-DISABLED"
	// CodeIndexEmpty: {index} in a document without index terms.
	CodeIndexEmpty = "W-SRC-INDEX-EMPTY"
	// CodeUnknownCodeLang: a code block in a language that Typst does not know.
	CodeUnknownCodeLang = "W-SRC-CODE-LANG"
)

// Result is what the later stages need from the checks.
type Result struct {
	// ListStart is the number of the first item of every ordered list.
	ListStart map[*ir.List]int
	// Unnumbered has every heading without a number: with {-}, or outside the
	// appendix when heading numbers are off (doc 05, INV-NUM-1). Attrs.Unnumbered
	// is only the {-} in the source.
	Unnumbered map[*ir.Heading]bool
	// Index has the entries of {index} in their order (doc 06, Alphabetical index).
	Index []IndexEntry
	// TermNumber is the number of every index term, ascending in document order.
	TermNumber map[*ir.IndexTerm]int
	// Warnings never stop a build; their codes start with "W-".
	Warnings config.Errors
}

// IndexEntry is one entry of the alphabetical index.
type IndexEntry struct {
	Text  string
	Terms []int // the numbers of its terms, ascending
}

// Options are the choices of the user that change the checks.
type Options struct {
	NoRaw bool // --no-raw: raw Typst blocks are not allowed (doc 03, Raw Typst)
}

// Check checks the document. Errors are returned as config.Errors in
// document order, together with the result.
func Check(doc *ir.Document, labels *ir.Labels, bib []BibEntry, cfg *config.Resolved, opts Options) (*Result, error) {
	unnumbered := unnumberedHeadings(doc, cfg)
	errs, refs := checkLabels(doc, labels, cfg, unnumbered)
	citeErrs, warnings := checkCitations(doc, bib, cfg)
	errs = append(errs, citeErrs...)
	errs = append(errs, checkBibliographyPlaced(doc, cfg)...)
	starts, listErrs := numberLists(doc)
	errs = append(errs, listErrs...)
	errs = append(errs, checkHeadingLevels(doc, cfg, unnumbered)...)
	errs = append(errs, checkLanguage(doc, cfg, refs, unnumbered)...)
	errs = append(errs, checkContext(doc, cfg)...)
	if opts.NoRaw {
		errs = append(errs, checkRaw(doc)...)
	}

	res := &Result{ListStart: starts, Unnumbered: unnumbered, Warnings: warnings}
	res.TermNumber, res.Index = indexTerms(doc, cfg)
	res.Warnings = append(res.Warnings, checkIndex(doc, res.Index)...)
	res.Warnings = append(res.Warnings, checkCodeLanguages(doc)...)
	if len(errs) > 0 {
		sortByDocument(errs, doc)
		return res, errs
	}
	return res, nil
}

// walkParts visits the nodes of doc like ir.Walk and tells visit whether the
// node is in the appendix. Only an {appendix} at the top level starts it
// (doc 03, Context checks).
func walkParts(doc *ir.Document, visit func(n ir.Node, appendix bool) bool) {
	appendix := false
	for _, block := range doc.Children {
		if d, ok := block.(*ir.Directive); ok && d.Name == "appendix" {
			appendix = true
		}
		ir.Walk(block, func(n ir.Node) bool { return visit(n, appendix) })
	}
}

// sortByDocument orders errs by content file, in the order of the document,
// and by position within a file. Errors at one position keep their order.
func sortByDocument(errs config.Errors, doc *ir.Document) {
	order := map[string]int{}
	ir.Walk(doc, func(n ir.Node) bool {
		f := n.Position().File
		if _, ok := order[f]; !ok {
			order[f] = len(order)
		}
		return true
	})
	sort.SliceStable(errs, func(i, j int) bool {
		a, b := errs[i], errs[j]
		if a.File != b.File {
			return order[a.File] < order[b.File]
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Col < b.Col
	})
}

// newError builds a message at pos.
func newError(pos ir.Pos, code, msg, hint string) *config.Error {
	return &config.Error{File: pos.File, Line: pos.Line, Col: pos.Col, Code: code, Message: msg, Hint: hint}
}
