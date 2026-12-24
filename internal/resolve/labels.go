package resolve

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// checkLabels checks that every reference has a label, that the kind of every
// label fits its element, and that no reference is to an unnumbered heading or
// equation (INV-REF-3). A reference to a label of the wrong kind is not a
// second error, so references are looked up by the label as written. The
// errors are not in document order; Check sorts them.
func checkLabels(doc *ir.Document, labels *ir.Labels) config.Errors {
	var errs config.Errors
	known := labels.Names()
	kind := func(pos ir.Pos, label, element string, allowed ...string) bool {
		e := kindError(pos, label, element, allowed)
		if e != nil {
			errs = append(errs, e)
		}
		return e == nil
	}
	// A reference can come before its element, so the references are compared
	// with the unnumbered elements after the walk.
	var refs []*ir.Ref
	unnumbered := map[string]string{} // label -> "heading" or "equation"
	appendix := false
	visit := func(n ir.Node) bool {
		switch n := n.(type) {
		case *ir.Heading:
			element, allowed := "a section heading", "sec"
			if appendix && n.Level == 1 {
				element, allowed = "an appendix heading", "app"
			}
			if kind(n.Pos, n.Attrs.ID, element, allowed) && n.Attrs.Unnumbered {
				unnumbered[n.Attrs.ID] = "heading"
			}
		case *ir.MathDisplay:
			if kind(n.Pos, n.Attrs.ID, "an equation", "eq") && n.Attrs.Unnumbered {
				unnumbered[n.Attrs.ID] = "equation"
			}
		// Figures and tables can be unnumbered too, but doc 07 does not define
		// a reference to such an element yet, so it is not checked here.
		case *ir.Figure:
			kind(n.Pos, n.Attrs.ID, "a figure", "fig", "sch")
		case *ir.Table:
			kind(n.Pos, n.Attrs.ID, "a table", "tbl")
		case *ir.Ref:
			refs = append(refs, n)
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
	}
	for _, block := range doc.Children {
		// Only an {appendix} at the top level starts the appendix (doc 03,
		// Context checks).
		if d, ok := block.(*ir.Directive); ok && d.Name == "appendix" {
			appendix = true
		}
		ir.Walk(block, visit)
	}
	for _, r := range refs {
		if element, ok := unnumbered[r.Label]; ok {
			errs = append(errs, newError(r.Pos, CodeUnnumbered,
				fmt.Sprintf("reference to unnumbered %s %q", element, r.Label),
				fmt.Sprintf("remove \"-\" from the attributes of the %s, or replace the reference with text", element)))
		}
	}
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
