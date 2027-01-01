package resolve

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// checkLabels checks that every reference has a label, that the kind of every
// label fits its element, and that no reference is to an unnumbered element
// (INV-REF-3). It also returns the references that have no error. A reference to a label of the wrong kind is not a
// second error, so references are looked up by the label as written.
// unnumberedHeadings are the headings without a number. The errors are not in
// document order; Check sorts them.
func checkLabels(doc *ir.Document, labels *ir.Labels, cfg *config.Resolved, unnumberedHeadings map[*ir.Heading]bool) (config.Errors, []*ir.Ref) {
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
	type element struct{ name, hint string }
	unnumbered := map[string]element{} // by label
	marked := func(name string) element { return element{name, markedHint(name)} }
	walkParts(doc, func(n ir.Node, appendix bool) bool {
		switch n := n.(type) {
		case *ir.Heading:
			what, allowed := "a section heading", "sec"
			if appendix && n.Level == 1 {
				what, allowed = "an appendix heading", "app"
			}
			if kind(n.Pos, n.Attrs.ID, what, allowed) && unnumberedHeadings[n] {
				unnumbered[n.Attrs.ID] = element{"heading", unnumberedHeadingHint(n, appendix, cfg)}
			}
		case *ir.MathDisplay:
			if kind(n.Pos, n.Attrs.ID, "an equation", "eq") && n.Attrs.Unnumbered {
				unnumbered[n.Attrs.ID] = marked("equation")
			}
		case *ir.Figure:
			if kind(n.Pos, n.Attrs.ID, "a figure", "fig", "sch") && n.Attrs.Unnumbered {
				unnumbered[n.Attrs.ID] = marked(n.Kind())
			}
		case *ir.Table:
			if kind(n.Pos, n.Attrs.ID, "a table", "tbl") && n.Attrs.Unnumbered {
				unnumbered[n.Attrs.ID] = marked("table")
			}
		case *ir.Ref:
			if _, ok := labels.Lookup(n.Label); !ok {
				hint := "define the label on its element, or correct the reference"
				if s := config.Suggest(n.Label, known); s != "" {
					hint = fmt.Sprintf("did you mean %q?", s)
				}
				errs = append(errs, newError(n.Pos, CodeUnknownLabel,
					fmt.Sprintf("unknown label %q", n.Label), hint))
			} else {
				refs = append(refs, n)
			}
		}
		return true
	})
	var valid []*ir.Ref
	for _, r := range refs {
		if e, ok := unnumbered[r.Label]; ok {
			errs = append(errs, newError(r.Pos, CodeUnnumbered,
				fmt.Sprintf("reference to unnumbered %s %q", e.name, r.Label), e.hint))
		} else {
			valid = append(valid, r)
		}
	}
	return errs, valid
}

// markedHint is the hint for a reference to an element marked {-}. element is its name.
func markedHint(element string) string {
	return fmt.Sprintf("remove \"-\" from the attributes of the %s, or replace the reference with text", element)
}

// unnumberedHeadingHint is the hint for a reference to the unnumbered heading h. Where
// heading numbers are off, removing {-} alone does not give it a number.
func unnumberedHeadingHint(h *ir.Heading, appendix bool, cfg *config.Resolved) string {
	if headingNumbersOn(appendix, cfg) {
		return markedHint("heading")
	}
	alsoMarked := ""
	if h.Attrs.Unnumbered {
		alsoMarked = ` and remove "-" from the attributes of the heading`
	}
	return "replace the reference with text, or set numbering.heading.enabled to true in layout.yml" + alsoMarked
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
