package md

import (
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 017: citations and cross-references (doc 03, Citations and
// Cross-references).

// cite is a citation node with its keys.
func cite(keys ...string) []string {
	return node(`Citation ["` + strings.Join(keys, `" "`) + `"]`)
}

// Acceptance: a citation list with several keys.
func TestCitation(t *testing.T) {
	ab := docOf(pOf(cite("a", "b")))
	checkDivs(t, []divCase{
		{"one key", "x [@key] y", docOf(pOf(txt("x "), cite("key"), txt(" y")))},
		{"two keys", "[@a; @b]", ab},
		{"three keys", "[@c; @a; @b]", docOf(pOf(cite("c", "a", "b")))},
		{"no spaces", "[@a;@b]", ab},
		{"spaces and tabs", "[@a \t; \t@b ]", ab},
		{"repeated key is kept", "[@a; @a]", docOf(pOf(cite("a", "a")))},
		{"key characters", "[@Smith_2020-a:b.c+d/e]", docOf(pOf(cite("Smith_2020-a:b.c+d/e")))},
		{"non-ASCII key", "[@иванов2020; @müller]", docOf(pOf(cite("иванов2020", "müller")))},
		{"break after semicolon", "[@a;\n@b]", ab},
		{"break before semicolon", "[@a\n; @b]", ab},
		{"break before bracket", "[@a; @b\n]", ab},
		{"break with indentation", "[@a;  \n    @b]", ab},
		{"break in quote", "> [@a;\n> @b]", docOf(node("Blockquote", pOf(cite("a", "b"))))},
		{"break in item", "- [@a;\n  @b]", docOf(item(pOf(cite("a", "b"))))},
		{"adjacent", "[@a][@b]", docOf(pOf(cite("a"), cite("b")))},
		{"not a link", "[@a](b)", docOf(pOf(cite("a"), txt("(b)")))},
		{"not a definition", "[@a]: b", docOf(pOf(cite("a"), txt(": b")))},
		{"in heading", "# H [@a] {#sec:x}", docOf(node("Heading level=1", txt("H "), cite("a")))},
		{"in brackets", "[see [@a]]", docOf(pOf(txt("[see "), cite("a"), txt("]")))},

		{"text before the key", "[see @a]", docOf(pText("[see @a]"))},
		{"at sign in text", "a@b.org [a@b]", docOf(pText("a@b.org [a@b]"))},
		{"space before the at sign", "[ @a]", docOf(pText("[ @a]"))},
		{"escaped bracket", `\[@a]`, docOf(pText("[@a]"))},
		{"escaped at sign", `[\@a]`, docOf(pText("[@a]"))},
	})
}

// Anything else after `[@` is an error at the `[`; the text stays and
// reading continues after the marker.
func TestCitationInvalid(t *testing.T) {
	for _, src := range []string{
		"[@]", "[@", "[@ a]", "[@a", "[@a, p. 5]", "[@a p. 5]", "[@a @b]", "[@a; b]", "[@a;]", "[@a;; @b]",
		"[@a; @]", "[@a;\n@b", "[@a!]", "[@a, @b]", "[@@a]",
	} {
		t.Run(src, func(t *testing.T) {
			checkMathErrors(t, []mathErrCase{{"tree", "x " + src, docOf(pText("x " + src)), at(codeCitation, "1:3")}})
		})
	}
	checkMathErrors(t, []mathErrCase{
		{"at line start", "x\n[@]", docOf(pText("x\n[@]")), at(codeCitation, "2:1")},
		{"over a blank line", "[@a;\n\n@b]", docOf(pText("[@a;"), pText("@b]")), at(codeCitation, "1:1")},
		{"over a block", "[@a;\n![](p)", docOf(pText("[@a;"), node(`Figure "p" {}`)), at(codeCitation, "1:1")},
		{"reading continues", "[@a, *b* [@c]]", docOf(pOf(txt("[@a, "), node("Emphasis", txt("b")), txt(" "), cite("c"), txt("]"))), at(codeCitation, "1:1")},
		{"each is reported", "[@] [@]", docOf(pText("[@] [@]")), []string{codeCitation + "@1:1", codeCitation + "@1:5"}},
	})
}

// Acceptance: `{@eq:energy}` is a reference node, not text.
func TestRef(t *testing.T) {
	ref := func(l string) []string { return node(`Ref "` + l + `"`) }
	tests := []divCase{
		{"in text", "see {@eq:energy}.", docOf(pOf(txt("see "), ref("eq:energy"), txt(".")))},
		{"on its own line", "x\n\n{@eq:energy}\n\ny", docOf(pText("x"), pOf(ref("eq:energy")), pText("y"))},
		{"own line in a paragraph", "x\n{@eq:e}\ny", docOf(pOf(txt("x\n"), ref("eq:e"), txt("\ny")))},
		{"joined to text", "a{@eq:x}b", docOf(pOf(txt("a"), ref("eq:x"), txt("b")))},
		{"same label twice", "{@eq:x}{@eq:x}", docOf(pOf(ref("eq:x"), ref("eq:x")))},
		{"underscores", "{@eq:a_b} {@eq:c_d}", docOf(pOf(ref("eq:a_b"), txt(" "), ref("eq:c_d")))},
		{"in emphasis", "*{@eq:x}*", docOf(pOf(node("Emphasis", ref("eq:x"))))},
		{"ends a heading", "# Title {@sec:x}", docOf(node("Heading level=1", txt("Title "), ref("sec:x")))},
		{"before a set", "# T {@sec:x} {#sec:y}", docOf(node("Heading level=1", txt("T "), ref("sec:x")))},

		{"escaped brace", `x \{@eq:a}`, docOf(pText("x {@eq:a}"))},
		{"escaped at sign", `x {\@eq:a}`, docOf(pText("x {@eq:a}"))},
		{"space before the at sign", "x { @eq:a}", docOf(pText("x { @eq:a}"))},
		{"set with an at sign item", "# T {#sec:a @k=v}", docOf(node("Heading level=1", txt("T {#sec:a @k=v}")))},
	}
	for _, kind := range ir.LabelKinds() {
		tests = append(tests, divCase{"kind " + kind, "{@" + kind + ":a-1_b}", docOf(pOf(ref(kind + ":a-1_b")))})
	}
	checkDivs(t, tests)

	// A reference defines nothing, and a heading keeps its own set.
	doc, labels, errs := parseLabels(t, "# T {@sec:x} {#sec:y}\n", "t.md")
	if len(errs) != 0 {
		t.Errorf("unexpected errors: %v", errs)
	}
	if _, ok := labels.Lookup("sec:x"); ok {
		t.Error("a reference registered a label")
	}
	if hs := headings(doc); len(hs) != 1 || hs[0].Attrs.ID != "sec:y" {
		t.Errorf("heading lost its label:\n%s", dump(doc, false))
	}
}

// An invalid reference is E-SRC-LABEL-SYNTAX at the `{`; the text stays and
// reading continues after the marker.
func TestRefInvalid(t *testing.T) {
	for _, src := range []string{
		"{@}", "{@", "{@eq}", "{@eq:}", "{@:a}", "{@foo:a}", "{@eq:A}", "{@eq:a.b}", "{@eq:a:b}", "{@EQ:a}",
		"{@ eq:a}", "{@eq:a }", "{@eq: a}", "{@sec:x page}", "{@eq:a; @eq:b}", "{@eq:a", "{@eq:a\n}", "{@k=v}", "{@eq:a=b}",
	} {
		t.Run(src, func(t *testing.T) {
			checkMathErrors(t, []mathErrCase{
				{"in text", "x " + src, docOf(pText("x " + src)), at(ir.CodeLabelSyntax, "1:3")},
				{"own line", src, docOf(pText(src)), at(ir.CodeLabelSyntax, "1:1")},
			})
		})
	}
	checkMathErrors(t, []mathErrCase{
		// `@k=v` has the form of a pair, but is not an attribute.
		{"pair after heading", "# T {@k=v}", docOf(node("Heading level=1", txt("T {@k=v}"))), at(ir.CodeLabelSyntax, "1:5")},
		{"reading continues", "{@eq *b* {@eq:c}}", docOf(pOf(txt("{@eq "), node("Emphasis", txt("b")), txt(" "), node(`Ref "eq:c"`), txt("}"))), at(ir.CodeLabelSyntax, "1:1")},
		// Where only an attribute set may stand, the element reports it.
		{"after display math", "$$ x $$ {@eq:a}", docOf(node(`MathDisplay {} "x"`)), at(codeMathSyntax, "1:1")},
		{"on a div fence", "::: {@k=v}\n:::", docOf(node("Div {}")), at(codeDivSyntax, "1:1")},
	})
}
