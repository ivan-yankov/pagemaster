package emit

import (
	"math/rand"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for task 051: hard line breaks in body.typ (doc 08, Emission rules; D-62). What is
// printed is tested in internal/cli/raw_test.go.

// Acceptance: both forms of a break give the same output, in every place. The golden file is
// checked by hand against docs 04, 05 and 08.
func TestGoldenLineBreaks(t *testing.T) {
	const src = "Alfa|bravo *charlie|delta* `echo`|$x$|foxtrot.\n\n- golf|  hotel\n\n> india|> juliett\n\n" +
		"::: {.abstract}\nkilo|lima[^n]\n:::\n\n[mike|november]{.idx} oscar\n\n{index}\n\n[^n]: papa|  quebec\n"
	path := filepath.Join("..", "..", "testdata", "golden", "emit", "line-breaks", "body.typ")
	for _, form := range []struct{ name, end string }{{"spaces", "  \n"}, {"backslash", "\\\n"}} {
		t.Run(form.name, func(t *testing.T) {
			out := emitContentFile(t, elementsConfig(t, ""), "main.md", strings.ReplaceAll(src, "|", form.end))
			goldenFile(t, path, generated(t, out, "body.typ"))
		})
	}
}

// Acceptance: text after a break is text, whatever it starts with.
func TestINV_BE_1_LineBreak(t *testing.T) {
	const br, read = "#linebreak();", "<linebreak>"
	checkMarkup(t, []typstMarkup{
		{"a  \nb", "a" + br + "b", "a" + read + "b"},
		{"a\\\nb", "a" + br + "b", "a" + read + "b"},
		{"a  \n(b)", "a" + br + "(b)", "a" + read + "(b)"},
		{"a  \n[b]", "a" + br + `\[b\]`, "a" + read + "[b]"},
		{"a  \n.b", "a" + br + `\.b`, "a" + read + ".b"},
		{"a  \n;b", "a" + br + ";b", "a" + read + ";b"},
		{"a  \n#b", "a" + br + `\#b`, "a" + read + "#b"},
		{"a  \n= b", "a" + br + `\= b`, "a" + read + "= b"},
		{"a  \n/ b: c", "a" + br + `\/ b: c`, "a" + read + "/ b: c"},
		{"a  \n$b$", "a" + br + "$b$", "a" + read + "<equation>"},
		{"*a  \nb*(c)", `#text(style: "italic")[a` + br + "b];(c)",
			markedText(part{italic, "a" + read + "b"}, plain("(c)"))},
		{"*a*  \n(b)", `#text(style: "italic")[a];` + br + "(b)", markedText(part{italic, "a"}, plain(read+"(b)"))},
	})

	t.Run("random text", func(t *testing.T) {
		rnd := rand.New(rand.NewSource(51))
		doc := &ir.Document{Pos: srcPos("main.md", 1, 1)}
		var want []string
		for i := 0; i < 1000; i++ {
			pos := srcPos("main.md", 1+10*i, 1)
			before, after := randomText(rnd), randomText(rnd)
			doc.Children = append(doc.Children, &ir.Paragraph{Pos: pos, Children: []ir.Node{
				&ir.Text{Pos: pos, Value: before}, &ir.LineBreak{Pos: pos}, &ir.Text{Pos: pos, Value: after},
			}})
			want = append(want, before+read+after)
		}
		checkWithTypst(t, typstBin(t), emitDoc(t, doc, resolved(t, config.Layer{}), &resolve.Result{}), want)
	})
}

// Acceptance: a break in an index term is printed in place, and is one space in the entry.
func TestIndexTermLineBreak(t *testing.T) {
	for _, src := range []string{"[alfa  \nbravo]{.idx} x\n\n{index}\n", "[alfa\\\nbravo]{.idx} x\n\n{index}\n"} {
		body := generated(t, emitList(t, elementsConfig(t, ""), src), "body.typ")
		if want := "[alfa#linebreak();bravo#pm-idx(1); x]"; !strings.Contains(body, want) {
			t.Errorf("%q: body.typ does not contain %s:\n%s", src, want, body)
		}
		if call := indexCall(t, body); !strings.Contains(call, "alfa bravo") || strings.Contains(call, "linebreak") {
			t.Errorf("%q: the entry is not the text \"alfa bravo\": #pm-index(%s", src, call)
		}
	}
}
