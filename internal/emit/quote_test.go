package emit

import (
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 057: block quotes in body.typ. A quote counts as a fenced div of class
// `quote` with one indent_step more, which the library adds (D-61; doc 05, Layout model;
// doc 08, pm-quote). Rows for quotes are also in TestLastTOCStyleInContainers,
// TestNeighbourArguments and TestNotEmittedYet. What is printed, and where, is tested in
// internal/cli/quotes_test.go and in the rows for quotes of divs_test.go.

// quoteGapStyles adds the style quote to divGapStyles, with other values.
const quoteGapStyles = divGapStyles +
	"  quote: { spacing: { before_same: 10000pt, before_other: 30000pt, after_same: 20000pt, after_other: 40000pt } }\n"

// Acceptance: a quote is a call of pm-quote around its blocks, not an error.
func TestQuoteForm(t *testing.T) {
	body := generated(t, emitList(t, elementsConfig(t, ""), "> A quote.\n"), "body.typ")
	const want = "\n#pm-quote()[\n\n#pm-p(\"quote\")[A quote\\.]\n]\n"
	if got := libraryImport.ReplaceAllString(body, ""); got != "\n"+want {
		t.Errorf("body.typ after the import is\n%s\nwant\n%s", got, want)
	}
}

// The arguments of pm-quote are those of pm-box without the style (doc 08): the offset of
// the scope, the markers for the first block of an item, and cell. Acceptance: an empty
// quote prints nothing, also in a div and with only empty divs in it (doc 04).
func TestQuoteArguments(t *testing.T) {
	const layout = placeLayout // indent_step is 14pt
	const keep = "  quote: { keep_together: true }\n"
	for _, tc := range []struct {
		name, styles, layout, src string
		want                      []string // the lines that open a quote or a div
	}{
		{"under a heading", "", "", "## a\n\n> b\n", []string{"#pm-quote(base: 14pt)["}},
		{"without scope_indent", "", "  scope_indent: false\n", "## a\n\n> b\n", []string{"#pm-quote()["}},
		{"nested", "", "", "## a\n\n> > b\n", []string{"#pm-quote(base: 14pt)[", "#pm-quote()["}},
		{"under a heading in a quote", "", "", "> ## a\n>\n> > b\n\n> c\n", []string{"#pm-quote()[", "#pm-quote(base: 14pt)[", "#pm-quote()["}},
		{"later in an item", "", "", "- a\n  - b\n\n    > c\n", []string{"#pm-quote(base: 14pt)["}},
		{"first in an item", "", "", "1) > a\n2) b\n", []string{`#pm-quote(base: 0pt, markers: ("1)", "2)"))[`}},
		{"first in a nested item", "", "", "- a\n  - > b\n", []string{`#pm-quote(base: 14pt, markers: ("○",))[`}},
		{"after an empty quote in an item", "", "", "- >\n\n  > a\n", []string{`#pm-quote(base: 0pt, markers: ("●",))[`}},
		{"in a div", "", "", "## a\n\n::: {.abstract}\n> b\n:::\n", []string{`#pm-box("abstract", base: 14pt)[`, "#pm-quote()["}},
		{"around a div", "", "", "## a\n\n> ::: {.abstract}\n> b\n> :::\n", []string{"#pm-quote(base: 14pt)[", `#pm-box("abstract")[`}},
		{"a div of class quote", "", "", "::: {.quote}\na\n:::\n", []string{`#pm-box("quote")[`}},

		{"keep_together in the page flow", keep, "", "a\n\n> b\n", []string{"#pm-quote()["}},
		{"keep_together after a heading", keep, "", "# a\n\n> b\n", []string{"#pm-quote(cell: true)["}},
		{"keep_together after a heading, base", keep, "", "## a\n\n> b\n", []string{"#pm-quote(base: 14pt, cell: true)["}},
		{"keep_together in .columns", keep, "", "::: {.columns n=2}\na\n\n- > b\n:::\n", []string{`#pm-quote(base: 0pt, markers: ("●",), cell: true)[`}},

		{"empty", "", "", "a\n\n>\n\nb\n", nil},
		{"empty, nested", "", "", "> >\n", nil},
		{"empty in an item", "", "", "- >\n", nil},
		{"only an empty quote in a div", "", "", "::: {.abstract}\n>\n:::\n", nil},
		{"only an empty quote in a title page", "", "", "a\n\n::: {.titlepage}\n>\n:::\n", nil},
		{"only an empty quote in .columns", "", "", "a\n\n::: {.columns n=2}\n>\n\n{colbreak}\n:::\n", nil},
		{"only an empty div in a quote", "", "", "> ::: {.abstract}\n> :::\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := generated(t, emitList(t, layoutConfig(t, placeStyles+tc.styles, layout+tc.layout), tc.src), "body.typ")
			got := regexp.MustCompile(`(?m)^#(?:pm-quote|pm-box|pm-titlepage|columns)\(.*$`).FindAllString(body, -1)
			if tc.name == "keep_together in .columns" && len(got) > 0 {
				got = got[1:] // the .columns div
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("the calls are %q, want %q:\n%s", got, tc.want, body)
			}
		})
	}
}

// Acceptance: a paragraph has the style of the innermost quote or div around it, also a
// later one of a list item (doc 04, Markdown element to style; INV-STY-6). The other blocks
// keep their own style.
func TestQuoteParagraphStyle(t *testing.T) {
	const src = "alfa\n\n> bravo\n>\n> > charlie\n>\n> - delta\n>\n>   echo\n>\n> ::: {.note}\n> foxtrot\n>\n> > golf\n>\n> hotel\n> :::\n>\n> india\n\njuliett\n\n" +
		"::: {.note}\nkilo\n\n> lima\n\nmike\n:::\n\n- november\n\n  > oscar\n\n  papa\n"
	body := generated(t, emitList(t, elementsConfig(t, divGapStyles), src), "body.typ")
	for _, want := range []struct{ word, call string }{
		{"alfa", `#pm-p("body"`}, {"bravo", `#pm-p("quote"`}, {"charlie", `#pm-p("quote"`}, {"delta", `#pm-item(`}, {"echo", `#pm-p("quote"`},
		{"foxtrot", `#pm-p("note"`}, {"golf", `#pm-p("quote"`}, {"hotel", `#pm-p("note"`}, {"india", `#pm-p("quote"`}, {"juliett", `#pm-p("body"`},
		{"kilo", `#pm-p("note"`}, {"lima", `#pm-p("quote"`}, {"mike", `#pm-p("note"`},
		{"november", `#pm-item(`}, {"oscar", `#pm-p("quote"`}, {"papa", `#pm-p("body"`},
	} {
		if !regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(want.call) + `.*\[` + want.word + `\]`).MatchString(body) {
			t.Errorf("%s is not in a call %s:\n%s", want.word, want.call, body)
		}
	}
}

// Acceptance: a leading TAB in a quote adds the first-line indent, but not in the first
// paragraph of a list item. TestIntegrationQuoteElements checks its length.
func TestINV_SRC_2_Quotes(t *testing.T) {
	body := generated(t, emitList(t, elementsConfig(t, ""), "> \talfa\n>\n> bravo\n>\n> -\tcharlie\n>\n>   \tdelta\n"), "body.typ")
	for word, want := range map[string]bool{"alfa": true, "bravo": false, "charlie": false, "delta": true} {
		m := regexp.MustCompile(`(?m)^#pm-(?:p|item)\((.*)\)\[` + word + `\]$`).FindStringSubmatch(body)
		if m == nil {
			t.Fatalf("%s is not a block of its own:\n%s", word, body)
		}
		if got := regexp.MustCompile(`\bindent: true\b`).MatchString(m[1]); got != want {
			t.Errorf("%s: a first-line indent is %t, want %t: %s", word, got, want, m[0])
		}
	}
}

// Acceptance: for its neighbours a quote is one block of style quote; inside is a flow of
// its own, with no gap at its start and end (INV-STY-5). Empty quotes leave no trace.
func TestINV_BE_3_Quotes(t *testing.T) {
	const empty = ">\n\n> >\n\n::: {.note}\n>\n:::\n\n> ::: {.note}\n> :::\n\n"
	const src = empty + "alfa\n\n> bravo\n>\n> charlie\n\ndelta\n\n" + // paragraphs in a quote
		"> echo\n\n> foxtrot\n\n" + // two quotes in a row
		"> > golf\n>\n> hotel\n\nindia\n\n" + // a nested quote
		empty + "juliett\n\n" +
		"> ::: {.note}\n> kilo\n> :::\n>\n> lima\n\n" + // a div in a quote
		"::: {.note}\n> mike\n\nnovember\n:::\n\n" + // a quote in a div
		"> oscar\n\n::: {.quote}\npapa\n:::\n\n" + // a div of the same style
		"- quebec\n\n  > romeo\n\n  sierra\n\n" + // a quote in an item
		"::: {.columns n=2}\n>\n\n> tango\n\nuniform\n\n> victor\n:::\n\nwhiskey\n\n" + // at both ends of .columns
		empty
	body := generated(t, emitList(t, elementsConfig(t, quoteGapStyles), src), "body.typ")
	checkGaps(t, body, []string{
		"[alfa]", "[bravo]", "[charlie]", "[delta]", "[echo]", "[foxtrot]", "[golf]", "[hotel]", "[india]", "[juliett]",
		"[kilo]", "[lima]", "[mike]", "[november]", "[oscar]", "[papa]", "[quebec]", "[romeo]", "[sierra]",
		"[tango]", "[uniform]", "[victor]", "[whiskey]",
	}, []float64{
		4 + 30000, 20000 + 10000, 40000 + 3, 4 + 30000, 20000 + 10000, 20000 + 10000, 20000 + 10000, 40000 + 3, 2 + 1,
		4 + 30000, 40 + 30000, 40000 + 30, 40000 + 30, 40 + 30000, 20000 + 10000, 40000 + 3000, 4000 + 30000, 40000 + 3,
		4 + 30000, 40000 + 3, 4 + 30000, 40000 + 3,
	})
}

// Acceptance: the lines of a nested block map to the first line of that block, and the
// opening and closing lines of a quote to its first line.
func TestINV_BE_7_Quotes(t *testing.T) {
	out := emitList(t, elementsConfig(t, quoteGapStyles),
		"alfa\n\n> bravo\n> x\n>\n> $$\n> \"charlie\"\n> \"delta\"\n> $$\n>\n> > echo\n> >\n> > foxtrot\n>\n> golf\n\nhotel\n")
	checkContainerLines(t, out,
		map[string]int{"alfa": 1, "bravo": 3, "charlie": 6, "delta": 6, "echo": 11, "foxtrot": 13, "golf": 15, "hotel": 17},
		[]fenceLine{{"#pm-quote(", 3}, {"#pm-quote(", 11}}, 6)
}

// Acceptance: a node that cannot be emitted is reported at its own position, also in a
// nested quote, and the quotes are not. Several are in document order.
func TestINV_BE_8_Quotes(t *testing.T) {
	first, second, third, last := srcPos("z.md", 2, 3), srcPos("z.md", 4, 9), srcPos("z.md", 6, 5), srcPos("a.md", 1, 3)
	wantUnsupported(t, []ir.Node{
		&ir.Blockquote{Pos: srcPos("z.md", 1, 1), Children: []ir.Node{
			unknownNode{first},
			&ir.Paragraph{Pos: srcPos("z.md", 4, 3), Children: []ir.Node{textNode(srcPos("z.md", 4, 3)), unknownNode{second}}},
			&ir.Blockquote{Pos: srcPos("z.md", 6, 3), Children: []ir.Node{unknownNode{third}}},
		}},
		&ir.Blockquote{Pos: srcPos("a.md", 1, 1), Children: []ir.Node{unknownNode{last}}},
	}, first, second, third, last)
}

// Acceptance: a quote with every kind of block in it. The golden file is written by hand
// from docs 04, 05 and 08.
func TestGoldenQuotes(t *testing.T) {
	const src = "Alfa\n\n> Bravo *b* #x $a^2$\n>\n> Charlie\n>\n> ## Delta\n>\n> Echo\n>\n> 1) foxtrot\n> 2) golf\n>\n> - hotel\n>\n" +
		"> $$ x $$\n>\n> ![India](a.png)\n>\n> | Juliett |\n> |---|\n> | kilo |\n>\n> > Lima\n>\n> ```\n> mike\n> ```\n>\n> November[^n]\n\n" +
		"Oscar\n\n- > Quebec\n\n[^n]: Papa\n"
	out := emitContentFile(t, elementsConfig(t, ""), "main.md", src)
	goldenFile(t, filepath.Join("..", "..", "testdata", "golden", "emit", "quotes", "body.typ"), generated(t, out, "body.typ"))
}
