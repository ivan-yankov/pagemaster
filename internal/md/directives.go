package md

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// CodeDirective is the error code of an unknown directive or an invalid
// directive argument (doc 03, Block directives).
const CodeDirective = "E-SRC-DIRECTIVE"

var kindDirective = ast.NewNodeKind("BlockDirective")

// directiveNode is a directive line in the goldmark tree.
type directiveNode struct {
	ast.BaseBlock
	name string
	args []string
}

func (n *directiveNode) Kind() ast.NodeKind { return kindDirective }

func (n *directiveNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{
		"Name": n.name, "Args": strings.Join(n.args, " ")}, nil)
}

// directiveParser is the block parser of directive lines. It decides by
// syntax only, so an unknown name is still a directive and is reported at
// conversion instead of becoming text.
type directiveParser struct{}

func (directiveParser) Trigger() []byte { return []byte{'{'} }

func (directiveParser) Open(_ ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, _ := reader.PeekLine()
	pos := pc.BlockOffset()
	if pos < 0 {
		return nil, parser.NoChildren
	}
	name, args, ok := splitDirective(strings.TrimRight(string(line[pos:]), " \t\r\n"))
	if !ok {
		return nil, parser.NoChildren
	}
	return &directiveNode{name: name, args: args}, parser.NoChildren
}

func (directiveParser) Continue(ast.Node, text.Reader, parser.Context) parser.State {
	return parser.Close
}

func (directiveParser) Close(ast.Node, text.Reader, parser.Context) {}

func (directiveParser) CanInterruptParagraph() bool { return true }

func (directiveParser) CanAcceptIndentedLine() bool { return true }

// splitDirective splits `{name args}` into its items. ok is false when s is
// not a directive: its opening brace must be matched by its last character.
// No attribute set is one: none of the item forms `#id`, `.class`,
// `key=value` and `-` is a directive name (doc 03, Attributes).
func splitDirective(s string) (name string, args []string, ok bool) {
	if !bracesMatch(s) {
		return "", nil, false
	}
	inner := s[1 : len(s)-1]
	items := strings.FieldsFunc(inner, func(r rune) bool { return r == ' ' || r == '\t' })
	if len(items) == 0 || !isDirectiveName(items[0]) {
		return "", nil, false
	}
	return items[0], items[1:], true
}

// bracesMatch reports whether s starts with `{` and the `}` that matches it
// is the last character of s. A backslash has no special meaning.
func bracesMatch(s string) bool {
	if s == "" || s[0] != '{' {
		return false
	}
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
		}
		if depth == 0 {
			return i == len(s)-1
		}
	}
	return false
}

// isDirectiveName reports whether s is a letter followed by letters,
// digits, `-` or `_`. Any Unicode letter counts, so that a name typed with
// look-alike letters is reported and not printed as text.
func isDirectiveName(s string) bool {
	for i, r := range s {
		if unicode.IsLetter(r) || i > 0 && (unicode.IsDigit(r) || r == '-' || r == '_') {
			continue
		}
		return false
	}
	return s != ""
}

// directiveSpec is a registry entry. check validates the arguments; msg is
// empty when they are valid.
type directiveSpec struct {
	name  string
	check func(name string, args []string) (msg, hint string)
}

// directiveRegistry returns the known directives (doc 03, Block directives).
func directiveRegistry() []directiveSpec {
	return []directiveSpec{
		{"pagebreak", checkPagebreak},
		{"continue", checkNoArgs},
		{"toc", checkNoArgs},
		{"lof", checkNoArgs},
		{"lot", checkNoArgs},
		{"bibliography", checkNoArgs},
		{"index", checkNoArgs},
		{"appendix", checkNoArgs},
		{"pages", checkPages},
		{"layout", checkLayout},
		{"colbreak", checkNoArgs},
	}
}

// directive converts a directive line and reports its error, if any.
func (c *converter) directive(n *directiveNode) ir.Node {
	d := &ir.Directive{Pos: c.pos(c.blockPos(n)), Name: n.name, Args: n.args}
	if msg, hint := checkDirective(d.Name, d.Args); msg != "" {
		c.addError(d.Pos, CodeDirective, msg, hint)
	}
	return d
}

// checkDirective validates a directive against the registry. Checks that
// need configuration or context belong to resolve.Check.
func checkDirective(name string, args []string) (msg, hint string) {
	var known []string
	for _, spec := range directiveRegistry() {
		if spec.name == name {
			return spec.check(name, args)
		}
		known = append(known, spec.name)
	}
	hint = "use one of: " + strings.Join(known, ", ")
	if strings.IndexFunc(name, func(r rune) bool { return r > unicode.MaxASCII }) >= 0 {
		// A look-alike name reads exactly like a known one.
		hint = "the name has non-ASCII characters; " + hint
	}
	return fmt.Sprintf("unknown directive %q", name), hint
}

func checkNoArgs(name string, args []string) (msg, hint string) {
	if len(args) == 0 {
		return "", ""
	}
	return fmt.Sprintf("directive %q takes no arguments, got %q", name, args[0]),
		fmt.Sprintf("write {%s}", name)
}

func checkPagebreak(name string, args []string) (msg, hint string) {
	if len(args) == 1 && args[0] == "odd" {
		return fmt.Sprintf(`argument "odd" of directive %q is reserved for future use`, name),
			"write {pagebreak}"
	}
	return checkNoArgs(name, args)
}

func checkLayout(name string, args []string) (msg, hint string) {
	hint = "write {layout name} with the name of one page layout"
	if len(args) == 0 {
		return fmt.Sprintf("directive %q needs a layout name", name), hint
	}
	if a := args[0]; a == "-" || a[0] == '#' || a[0] == '.' || strings.ContainsAny(a, "={}") {
		return fmt.Sprintf("argument %q of directive %q is not a layout name", a, name), hint
	}
	if len(args) > 1 {
		return fmt.Sprintf("directive %q takes one layout name, got extra argument %q", name, args[1]), hint
	}
	return "", ""
}

// checkPages reports the first fault in source order, then a missing
// argument.
func checkPages(name string, args []string) (msg, hint string) {
	hint = "write for example {pages format=roman start=1}"
	seen := map[string]bool{}
	for _, a := range args {
		key, value, isPair := strings.Cut(a, "=")
		if !isPair || key != "format" && key != "start" {
			return fmt.Sprintf("unknown argument %q of directive %q", a, name), hint
		}
		if seen[key] {
			return fmt.Sprintf("argument %q of directive %q is repeated", key, name),
				fmt.Sprintf("keep one %s=...", key)
		}
		seen[key] = true
		if key == "format" && value != "arabic" && value != "roman" {
			return fmt.Sprintf("invalid format %q of directive %q", value, name),
				"use format=arabic or format=roman"
		}
		if key == "start" && !isPageNumber(value) {
			return fmt.Sprintf("invalid start %q of directive %q", value, name),
				fmt.Sprintf("use a whole number from 1 to %d, digits only, for example start=1", config.MaxPageStart)
		}
	}
	for _, key := range []string{"format", "start"} {
		if !seen[key] {
			return fmt.Sprintf("directive %q needs the argument %q", name, key), hint
		}
	}
	return "", ""
}

// isPageNumber reports whether s is digits only and from 1 to
// config.MaxPageStart. Atoi alone would accept a sign.
func isPageNumber(s string) bool {
	if strings.Trim(s, "0123456789") != "" {
		return false
	}
	n, err := strconv.Atoi(s)
	return err == nil && n >= 1 && n <= config.MaxPageStart
}
