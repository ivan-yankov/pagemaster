package resolve

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// columnsClass is the only div class that is not a style (doc 03, Classes and
// keys). A user style with this name has no effect on it.
const columnsClass = "columns"

// titlePageClass is the only div class that is limited to the top level (doc 03,
// Classes and keys).
const titlePageClass = "titlepage"

// moveToTopHint is the fix for everything that is allowed only at the top level.
const moveToTopHint = "move it to the top level, outside every list item, blockquote and div"

// checkContext checks the directives in their context (doc 03, Context checks)
// and the classes and keys of fenced divs (doc 03, Classes and keys).
func checkContext(doc *ir.Document, cfg *config.Resolved) config.Errors {
	c := &contextChecker{cfg: cfg, columns: *cfg.Layout.Layout.Columns}
	c.blocks(doc.Children, scope{})
	return c.errs
}

type contextChecker struct {
	cfg *config.Resolved
	// columns is the number of columns of the active page layout, or 0 when
	// the layout is unknown after a wrong {layout}.
	columns      int
	appendix     *ir.Directive // the first one at the top level
	bibliography *ir.Directive // the first one, also in a container
	errs         config.Errors
}

// scope describes the containers around a block. The zero value is the top
// level.
type scope struct {
	container string // the innermost container, "" at the top level
	// columns: a .columns div is around the block, or a div with a wrong fence
	// that may have been meant as one.
	columns bool
	keep    string // style of the innermost keep_together block, "" for none
}

// enter returns the scope inside a container with the given style.
func (c *contextChecker) enter(s scope, container, style string) scope {
	s.container = container
	if *c.cfg.Styles[style].KeepTogether {
		s.keep = style
	}
	return s
}

func (c *contextChecker) add(pos ir.Pos, code, msg, hint string) {
	c.errs = append(c.errs, newError(pos, code, msg, hint))
}

func (c *contextChecker) blocks(blocks []ir.Node, s scope) {
	for _, b := range blocks {
		switch b := b.(type) {
		case *ir.Directive:
			c.directive(b, s)
		case *ir.Div:
			c.blocks(b.Children, c.div(b, s))
		case *ir.Blockquote:
			c.blocks(b.Children, c.enter(s, "blockquote", "quote"))
		case *ir.List:
			for _, item := range b.Children {
				if li, ok := item.(*ir.ListItem); ok {
					c.blocks(li.Children, c.enter(s, "list item", "list_item"))
				}
			}
		}
	}
}

func (c *contextChecker) directive(d *ir.Directive, s scope) {
	switch d.Name {
	case "pagebreak", "pages", "layout", "appendix":
		if s.container != "" {
			c.add(d.Pos, CodeDirective,
				fmt.Sprintf("{%s} is not allowed in a %s", d.Name, s.container),
				moveToTopHint)
			return
		}
	}
	switch d.Name {
	case "layout":
		c.layout(d)
	case "appendix":
		if c.appendix == nil {
			c.appendix = d
			return
		}
		c.add(d.Pos, CodeDirective,
			fmt.Sprintf("second {appendix}, the first is at %s", c.appendix.Pos),
			"remove it; every level-1 heading after the first {appendix} is an appendix")
	case "bibliography":
		if c.bibliography != nil {
			c.add(d.Pos, CodeDirective,
				fmt.Sprintf("second {bibliography}, the first is at %s", c.bibliography.Pos),
				"remove it; a document has one bibliography")
			return
		}
		c.bibliography = d
		if !hasBibliography(c.cfg) {
			c.add(d.Pos, CodeDirective,
				"{bibliography} needs a .bib file, but bibliography is not set",
				"set bibliography in pgm.yml, e.g. bibliography: refs.bib, or remove the directive")
		}
	case "colbreak":
		switch {
		case s.keep != "":
			c.add(d.Pos, CodeDirective,
				fmt.Sprintf("{colbreak} is inside a keep_together block (style %q)", s.keep),
				"move it out of the block, or use a style without keep_together")
		case !s.columns && c.columns == 1:
			c.add(d.Pos, CodeDirective,
				"{colbreak} needs more than one column",
				`put it inside a "::: {.columns n=2}" div, or use a page layout with more than one column`)
		}
	}
}

// layout makes the page layout named by d the active one.
func (c *contextChecker) layout(d *ir.Directive) {
	own := c.cfg.Layout.Layout
	c.columns = 0
	if len(d.Args) != 1 || !isLayoutName(d.Args[0]) {
		return // reported by md
	}
	name := d.Args[0]
	if name == config.DefaultPageLayout {
		c.columns = *own.Columns
		return
	}
	if l := own.PageLayouts[name]; l != nil {
		c.columns = *l.Columns
		return
	}
	hint := "add it to layout.page_layouts in layout.yml, or use {layout default}"
	if s := config.Suggest(name, append(sortedKeys(own.PageLayouts), config.DefaultPageLayout)); s != "" {
		hint = fmt.Sprintf("did you mean %q?", s)
	}
	c.add(d.Pos, CodeDirective, fmt.Sprintf("unknown page layout %q", name), hint)
}

// isLayoutName reports whether md accepts a as the argument of {layout}.
func isLayoutName(a string) bool {
	return a != "-" && a[0] != '#' && a[0] != '.' && !strings.ContainsAny(a, "={}")
}

// div checks the attributes of d, the class before the keys, and returns the
// scope of its content.
func (c *contextChecker) div(d *ir.Div, s scope) scope {
	outer := s.container
	s.container = "fenced div"
	if len(d.Attrs.Classes) == 0 && len(d.Attrs.Pairs) == 0 {
		// An attribute set is never empty, so md has rejected the fence.
		s.columns = true
		return s
	}
	msg, hint := c.checkClass(d.Attrs.Classes)
	if msg != "" {
		c.add(d.Pos, CodeDivClass, msg, hint)
		c.divKeys(d, "")
		s.columns = true
		return s
	}
	class := d.Attrs.Classes[0]
	if class == titlePageClass && outer != "" {
		// The class is known, so the other checks run as at the top level.
		c.add(d.Pos, CodeDivClass, fmt.Sprintf("class %q is not allowed in a %s", class, outer), moveToTopHint)
	}
	c.divKeys(d, class)
	if class == columnsClass {
		s.columns = true
		return s
	}
	return c.enter(s, s.container, class)
}

// checkClass checks that a div has exactly one known class. msg is empty when
// it has.
func (c *contextChecker) checkClass(classes []string) (msg, hint string) {
	switch distinct := slices.Compact(slices.Clone(classes)); {
	case len(classes) == 0:
		return "fenced div without a class", `add one class, for example "::: {.abstract}"`
	case len(distinct) > 1:
		return fmt.Sprintf("fenced div with more than one class: .%s", strings.Join(classes, ", .")),
			"keep one class; to combine styles, define a style with based_on in styles.yml"
	case len(classes) > 1:
		return fmt.Sprintf("class %q of the fenced div is repeated", classes[0]),
			fmt.Sprintf("keep one .%s", classes[0])
	}
	class := classes[0]
	if class == columnsClass || c.cfg.Styles[class] != nil {
		return "", ""
	}
	hint = "define a style with this name in styles.yml, or use a built-in class such as abstract or columns"
	if s := config.Suggest(class, append(sortedKeys(c.cfg.Styles), columnsClass)); s != "" {
		hint = fmt.Sprintf("did you mean %q?", s)
	}
	return fmt.Sprintf("unknown class %q: it is not a style", class), hint
}

// divKeys reports one error for each wrong key name of d, in source order, and
// then a missing n. class is "" when the class is in error; then only repeated
// keys are checked, because the class decides which keys are allowed.
func (c *contextChecker) divKeys(d *ir.Div, class string) {
	count := map[string]int{}
	for _, p := range d.Attrs.Pairs {
		count[p.Key]++
	}
	seen := map[string]bool{}
	for _, p := range d.Attrs.Pairs {
		if seen[p.Key] {
			continue
		}
		seen[p.Key] = true
		switch {
		case count[p.Key] > 1:
			c.add(d.Pos, CodeDivKey, fmt.Sprintf("key %q of the fenced div is repeated", p.Key),
				fmt.Sprintf("keep one %s=...", p.Key))
		case class == "":
		case class != columnsClass:
			c.add(d.Pos, CodeDivKey, fmt.Sprintf("class %q takes no keys, found %q", class, p.Key),
				fmt.Sprintf("remove %s=...", p.Key))
		case p.Key != "n":
			c.add(d.Pos, CodeDivKey, fmt.Sprintf("class %q has no key %q", class, p.Key),
				fmt.Sprintf("remove %s=...; the only key is n, the number of columns", p.Key))
		default:
			if hint := checkColumnCount(p.Value); hint != "" {
				c.add(d.Pos, CodeDivKey, fmt.Sprintf("invalid number of columns n=%q", p.Value), hint)
			}
		}
	}
	if class == columnsClass && !seen["n"] {
		c.add(d.Pos, CodeDivKey, fmt.Sprintf("class %q needs the key n, the number of columns", class),
			`write for example "::: {.columns n=2}"`)
	}
}

// checkColumnCount returns the fix hint when s is not digits only, below 2, or
// too large for a 64-bit integer, and "" when it is valid. ParseInt alone would
// accept a sign.
func checkColumnCount(s string) (hint string) {
	hint = "use a whole number, 2 or more, written with digits only, for example n=2"
	if strings.Trim(s, "0123456789") != "" {
		return hint
	}
	n, err := strconv.ParseInt(s, 10, 64)
	switch {
	case errors.Is(err, strconv.ErrRange):
		return "the number is too large; use for example n=2"
	case err != nil || n < 2:
		return hint
	}
	return ""
}

// sortedKeys returns the keys of m in a stable order, so that a suggestion
// never depends on map order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m)+1)
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
