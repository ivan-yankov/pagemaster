package resolve

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// checkLabels checks that every reference has a label and that the kind of
// every label fits its element (INV-REF-3). A reference to a label of the
// wrong kind is not a second error, so references are looked up by the label
// as written.
func checkLabels(doc *ir.Document, labels *ir.Labels) config.Errors {
	var errs config.Errors
	known := labels.Names()
	kind := func(pos ir.Pos, label, element string, allowed ...string) {
		if e := kindError(pos, label, element, allowed); e != nil {
			errs = append(errs, e)
		}
	}
	appendix := false
	ir.Walk(doc, func(n ir.Node) bool {
		switch n := n.(type) {
		case *ir.Directive:
			if n.Name == "appendix" {
				appendix = true
			}
		case *ir.Heading:
			if appendix && n.Level == 1 {
				kind(n.Pos, n.Attrs.ID, "an appendix heading", "app")
			} else {
				kind(n.Pos, n.Attrs.ID, "a section heading", "sec")
			}
		case *ir.MathDisplay:
			kind(n.Pos, n.Attrs.ID, "an equation", "eq")
		case *ir.Figure:
			kind(n.Pos, n.Attrs.ID, "a figure", "fig", "sch")
		case *ir.Table:
			kind(n.Pos, n.Attrs.ID, "a table", "tbl")
		case *ir.Ref:
			if _, ok := labels.Lookup(n.Label); !ok {
				hint := "define the label on its element, or correct the reference"
				if s := config.Suggest(n.Label, known); s != "" {
					hint = fmt.Sprintf("did you mean %q?", s)
				}
				errs = append(errs, newError(n.Pos, CodeUnknownLabel,
					fmt.Sprintf("unknown label %q", n.Label), hint))
			}
		}
		return true
	})
	return errs
}

// kindError returns the error for a label whose kind is not in allowed, or
// nil. An empty label is no label.
func kindError(pos ir.Pos, label, element string, allowed []string) *config.Error {
	kind, name, ok := strings.Cut(label, ":")
	if !ok || slices.Contains(allowed, kind) {
		return nil
	}
	quoted := make([]string, len(allowed))
	for i, k := range allowed {
		quoted[i] = fmt.Sprintf("%q", k+":"+name)
	}
	return newError(pos, CodeLabelKind,
		fmt.Sprintf("label %q on %s must have kind %s", label, element, strings.Join(allowed, " or ")),
		"did you mean "+strings.Join(quoted, " or ")+"?")
}
