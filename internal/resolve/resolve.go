// Package resolve makes the semantic checks on the whole document before
// rendering (doc 01, stage 4): labels and references, citation keys, and the
// numbering of ordered lists with {continue}. It reads no files.
package resolve

import (
	"sort"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Codes of the semantic checks (doc 07, Reference and citation codes; doc 05,
// Ordered lists and {continue}).
const (
	CodeUnknownLabel    = "E-REF-UNKNOWN"
	CodeLabelKind       = "E-REF-KIND"
	CodeUnnumbered      = "E-REF-UNNUMBERED"
	CodeUnknownCitation = "E-CITE-UNKNOWN"
	CodeUnusedEntry     = "W-CITE-UNUSED"
	CodeContinue        = "E-NUM-CONTINUE"
)

// Result is what the later stages need from the checks.
type Result struct {
	// ListStart is the number of the first item of every ordered list.
	ListStart map[*ir.List]int
	// Warnings never stop a build; their codes start with "W-".
	Warnings config.Errors
}

// Check checks the document. Errors are returned as config.Errors in
// document order, together with the result.
func Check(doc *ir.Document, labels *ir.Labels, bib []BibEntry, cfg *config.Resolved) (*Result, error) {
	errs := checkLabels(doc, labels)
	citeErrs, warnings := checkCitations(doc, bib, cfg)
	errs = append(errs, citeErrs...)
	starts, listErrs := numberLists(doc)
	errs = append(errs, listErrs...)

	res := &Result{ListStart: starts, Warnings: warnings}
	if len(errs) > 0 {
		sortByDocument(errs, doc)
		return res, errs
	}
	return res, nil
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
