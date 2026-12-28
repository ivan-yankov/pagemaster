package emit

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for task 051: raw Typst blocks in body.typ (doc 03, Raw Typst; doc 04, Spacing model;
// doc 08, Generated files and Emission rules; D-63). What is printed, and Typst errors in a
// block, are tested in internal/cli/raw_test.go.

// rawFence is the source of a raw block with the given lines, all behind a prefix.
func rawFence(prefix, text string) string {
	return prefix + "```{=typst}\n" + text + prefix + "```\n"
}

// Acceptance: the text of a raw block is unchanged at the top level, in a list item, a block
// quote and a div, the text around it is still escaped, and an empty block is valid. The golden
// file is checked by hand against docs 04, 05 and 08.
func TestGoldenRawTypst(t *testing.T) {
	const src = "Alfa #x\n\n```{=typst}\n#set text(red)\n*bravo* $x$ \\ \"c\" &amp;\n\n  #let d = [e] // comment\n```\n\nCharlie [y]\n\n" +
		"## Delta\n\n```{=typst}\n```\n\n" +
		"- echo #x\n\n  ```{=typst}\n  #line()\n    foxtrot\n  ```\n\n- ```{=typst}\n  golf\n  ```\n\n" +
		"> hotel #x\n>\n> ```{=typst}\n> india\n>\n>   #v(1pt)\n> ```\n\n" +
		"::: {.abstract}\n```{=typst}\n#juliett\n```\n\nkilo #x\n:::\n"
	out := emitContentFile(t, elementsConfig(t, ""), "main.md", src)
	goldenFile(t, filepath.Join("..", "..", "testdata", "golden", "emit", "raw-typst", "body.typ"), generated(t, out, "body.typ"))
}

// The block is `#[`, a line end, the text, a line end where one is missing, and `]`. No
// character of the text is changed, also none that is escaped elsewhere.
func TestRawTypstForm(t *testing.T) {
	for _, tc := range []struct{ name, text, want string }{
		{"empty", "", "#[\n]"},
		{"blank line", "\n", "#[\n\n]"},
		{"one line", "a\n", "#[\na\n]"},
		{"without a line end", "a", "#[\na\n]"},
		{"trailing comment", "a // b\n", "#[\na // b\n]"},
		{"trailing comment without a line end", "a // b", "#[\na // b\n]"},
		{"blank lines and spaces at the ends", "\n  a  \n\n", "#[\n\n  a  \n\n]"},
		{"markup", hostileText + "\n", "#[\n" + hostileText + "\n]"},
		{"CRLF", "a\r\n\r\nb\r\n", "#[\na\r\n\r\nb\r\n]"},
		{"other characters", "\ta\u00a0b\u2028c\vd \x01\n", "#[\n\ta\u00a0b\u2028c\vd \x01\n]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := &ir.Document{Children: []ir.Node{&ir.RawTypst{Pos: srcPos("main.md", 1, 1), Text: tc.text}}}
			body := generated(t, emitDoc(t, doc, resolved(t, config.Layer{}), &resolve.Result{}), "body.typ")
			if got, want := libraryImport.ReplaceAllString(body, ""), "\n\n"+tc.want+"\n"; got != want {
				t.Errorf("body.typ after the import is\n%q\nwant\n%q", got, want)
			}
		})
	}
}

// Acceptance: only the raw block reaches Typst unescaped, not the text next to it.
func TestINV_SRC_5_RawTypst(t *testing.T) {
	raw := rawFence("", "#let x = [raw]\n#x // [\n")
	out := emitList(t, resolved(t, config.Layer{}), hostileSrc+"\n\n"+raw+"\n"+hostileSrc+"\n\n- "+hostileSrc+"\n"+raw+hostileSrc+"\n")
	checkRoundTrip(t, out, []string{hostileText, hostileText, hostileText, hostileText})
}

// Acceptance: the rules and names of a raw block end with it, wherever it stands. The second
// block of each pair, and the text after it, panic or fail an assertion if one gets out.
func TestRawTypstScope(t *testing.T) {
	const rules = "#set text(size: 77pt)\n#set par(leading: 77pt)\n#show \"bravo\": it => panic(\"a show rule gets out\")\n" +
		"#let pm-p(..args) = panic(\"a name gets out\")\n#let pm-item = pm-p\n#import calc: max as pm-box\n#context assert.eq(text.size, 77pt) // comment\n"
	const check = "#context assert(text.size != 77pt, message: \"a set rule gets out\")\n#context assert(par.leading != 77pt)\n"
	pair := rawFence("", rules) + "\n" + rawFence("", check) + "\nbravo\n\n- bravo\n\n::: {.note}\nbravo\n:::\n"
	indent := func(prefix string) string {
		return strings.TrimSuffix(prefix+strings.ReplaceAll(pair, "\n", "\n"+prefix), prefix)
	}
	for _, tc := range []struct{ name, src string }{
		{"top level", pair},
		{"list item", "- alfa\n\n" + indent("  ") + "\nbravo\n"},
		{"first in a list item", "- " + strings.TrimPrefix(indent("  "), "  ") + "\nbravo\n"},
		{"quote", indent("> ") + "\nbravo\n"},
		{"div", "::: {.abstract}\n" + pair + ":::\n\nbravo\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := emitList(t, elementsConfig(t, "styles:\n  note: { based_on: body }\n"), tc.src)
			compile(t, typstBin(t), out, nil)
		})
	}
}

// Acceptance: a raw block counts as style body on both sides, in every flow and next to
// another one, also when it is empty (doc 04, Spacing model; D-63).
func TestINV_BE_3_RawTypst(t *testing.T) {
	const h1Body, bodyH1 = 9 + 3, 4 + 18
	for _, tc := range []struct {
		name, src string
		words     []string
		want      []float64
	}{
		{"paragraphs", "alfa\n\n" + rawFence("", "bravo\n") + "\ncharlie\n", []string{"alfa", "bravo", "charlie"}, []float64{2 + 1, 2 + 1}},
		{"two blocks", rawFence("", "alfa\n") + rawFence("", "bravo\n"), []string{"alfa", "bravo"}, []float64{2 + 1}},
		{"headings", "# alfa {-}\n\n" + rawFence("", "bravo\n") + "\n# charlie {-}\n", []string{"[alfa]", "\nbravo", "[charlie]"}, []float64{h1Body, bodyH1}},
		{"empty", "alfa\n\n" + rawFence("", "") + "\nbravo\n", []string{"alfa", "#[\n]", "bravo"}, []float64{2 + 1, 2 + 1}},
		{"prints nothing", "alfa\n\n" + rawFence("", "#let x = 1\n") + "\nbravo\n", []string{"alfa", "#let", "bravo"}, []float64{2 + 1, 2 + 1}},
		{"in a div", "alfa\n\n::: {.note}\n" + rawFence("", "bravo\n") + "\ncharlie\n\n" + rawFence("", "delta\n") + ":::\n\necho\n",
			[]string{"alfa", "bravo", "charlie", "delta", "echo"}, []float64{4 + 30, 4 + 30, 40 + 3, 40 + 3}},
		{"alone in a div", "alfa\n\n::: {.note}\n" + rawFence("", "") + ":::\n\nbravo\n",
			[]string{"alfa", "#[\n]", "bravo"}, []float64{4 + 30, 40 + 3}},
		{"in a quote", "alfa\n\n> bravo\n>\n" + rawFence("> ", "> charlie\n") + "\ndelta\n",
			[]string{"alfa", "bravo", "charlie", "delta"}, []float64{4 + 30000, 40000 + 3, 40000 + 3}},
		{"alone in a quote", "alfa\n\n" + rawFence("> ", "") + "\nbravo\n",
			[]string{"alfa", "#[\n]", "bravo"}, []float64{4 + 30000, 40000 + 3}},
		{"in a list item", "- alfa\n\n" + rawFence("  ", "  bravo\n") + "- charlie\n",
			[]string{"alfa", "bravo", "charlie"}, []float64{4000 + 3, 4 + 3000}},
		{"at both ends of .columns", "# alfa {-}\n\n::: {.columns n=2}\n" + rawFence("", "bravo\n") + "\ncharlie\n\n" + rawFence("", "delta\n") + ":::\n\n# echo {-}\n",
			[]string{"[alfa]", "\nbravo", "charlie", "delta", "[echo]"}, []float64{h1Body, 2 + 1, 2 + 1, bodyH1}},
		// The paragraphs are of style note there, the raw block is not.
		{"at both ends of .columns in a div", "::: {.note}\nalfa\n\n::: {.columns n=2}\n" + rawFence("", "bravo\n") + "\ncharlie\n\n" + rawFence("", "delta\n") + ":::\n\necho\n:::\n",
			[]string{"alfa", "bravo", "charlie", "delta", "echo"}, []float64{40 + 3, 4 + 30, 40 + 3, 4 + 30}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := generated(t, emitList(t, elementsConfig(t, quoteGapStyles), tc.src), "body.typ")
			// The text of a heading is also the metadata for {chapter}.
			checkGaps(t, chapterMetadata.ReplaceAllString(body, ""), tc.words, tc.want)
		})
	}
}

// Acceptance: as the first block of an item, a raw block stands below the marker, which is
// alone on its line, and gets no offset (doc 05, Layout model).
func TestRawTypstFirstInItem(t *testing.T) {
	body := generated(t, emitList(t, elementsConfig(t, quoteGapStyles), "1) "+strings.TrimPrefix(rawFence("   ", "   alfa\n"), "   ")), "body.typ")
	const want = "\n\n#pm-item(\"1)\", (\"1)\",), 0pt)[]\n\n#v(4003pt, weak: true)\n\n#[\nalfa\n]\n"
	if got := libraryImport.ReplaceAllString(body, ""); got != want {
		t.Errorf("body.typ after the import is\n%s\nwant\n%s", got, want)
	}
}

// A raw block always counts as content of the page, also when it prints nothing, because only
// Typst knows what it prints. So {pages} and {layout} directly after one at the start of the
// document start a new page. Without the block they use the empty first page (doc 06).
func TestINV_PAGE_3_RawTypst(t *testing.T) {
	cfg := layoutConfig(t, "", "layout: { page_layouts: { wide: { page: { width: 297mm, height: 210mm } } } }\n")
	for _, d := range []struct{ name, src, code string }{
		{"pages", "{pages format=arabic start=1}\n", "#pm-pages(\"1\", 1)\n"},
		{"layout", "{layout wide}\n", "#set page(..pm-page-layout(\"wide\"))\n"},
	} {
		for _, tc := range []struct {
			name, raw, before string // before: what body.typ has in front of the directive
			page              int    // the page of the text after the directive
		}{
			{"no raw block", "", "", 1},
			{"empty", rawFence("", ""), "#[\n]\n\n#pagebreak()\n\n", 2},
			{"prints nothing", rawFence("", "#counter(page).update(1)\n"), "#[\n#counter(page).update(1)\n]\n\n#pagebreak()\n\n", 2},
			{"prints text", rawFence("", "alfa\n"), "#[\nalfa\n]\n\n#pagebreak()\n\n", 2},
		} {
			t.Run(d.name+"/"+tc.name, func(t *testing.T) {
				out := emitList(t, cfg, tc.raw+"\n"+d.src+"\nbravo\n")
				body := generated(t, out, "body.typ")
				want := "\n\n" + tc.before + d.code + "\n#pm-p(\"body\")[bravo]\n"
				if got := libraryImport.ReplaceAllString(body, ""); got != want {
					t.Errorf("body.typ after the import is\n%s\nwant\n%s", got, want)
				}
				// The physical page, which counter(page) does not change.
				compile(t, typstBin(t), out, map[string]string{
					"body.typ": body + fmt.Sprintf("\n#context assert.eq(here().page(), %d)\n", tc.page),
				})
			})
		}
	}
}

// rawLines returns the source lines of the lines of body.typ from the first `#[` on, 0 for one
// without a position. The lines are those of Typst.
func rawLines(t *testing.T, out *Output) []int {
	t.Helper()
	body := typstLineEnd.Split(generated(t, out, "body.typ"), -1)
	start := slices.Index(body, "#[")
	if start < 0 {
		t.Fatalf("body.typ has no line #[:\n%s", strings.Join(body, "\n"))
	}
	var got []int
	for i := start; i < len(body); i++ {
		pos, _ := out.SourceMap.Lookup(i + 1)
		got = append(got, pos.Line)
	}
	return got
}

// Acceptance: every line of a raw block, also a blank one, maps to its own source line, and the
// lines around the text map to the opening fence. The blocks after it are not moved.
func TestINV_BE_7_RawTypst(t *testing.T) {
	const note = "styles:\n  note: { based_on: body }\n"
	for _, tc := range []struct {
		name, src string
		want      []int // from the line `#[` on; 0 is no position
	}{
		// After a block: a blank line, the gap, a blank line, the next block, and the last line end.
		{"paragraphs", "a\n\n```{=typst}\nx\n\ny\n```\n\nb\n", []int{3, 4, 5, 6, 3, 0, 0, 0, 9, 0}},
		{"empty", "a\n\n```{=typst}\n```\nb\n", []int{3, 3, 0, 0, 0, 5, 0}},
		{"two blocks", "```{=typst}\nx\n```\n```{=typst}\ny\n```\n", []int{1, 2, 1, 0, 0, 0, 4, 5, 4, 0}},
		{"list item", "- a\n\n  ```{=typst}\n  x\n\n    y\n  ```\n- b\n", []int{3, 4, 5, 6, 3, 0, 0, 0, 8, 0}},
		{"first in a list item", "- ```{=typst}\n  x\n  y\n  ```\n", []int{1, 2, 3, 1, 0}},
		{"quote", "a\n\n> ```{=typst}\n> x\n>\n> y\n> ```\n", []int{3, 4, 5, 6, 3, 3, 0}},
		{"div", "::: {.note}\na\n\n~~~{=typst}\nx\ny\n~~~\n:::\n", []int{4, 5, 6, 4, 1, 0}},
		{"in all of them", "::: {.note}\n> - a\n>\n>   ```{=typst}\n>   x\n>   y\n>   ```\n:::\n", []int{4, 5, 6, 4, 2, 1, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := rawLines(t, emitList(t, elementsConfig(t, note), tc.src)); !slices.Equal(got, tc.want) {
				t.Errorf("the lines map to %v, want %v", got, tc.want)
			}
		})
	}

	t.Run("file", func(t *testing.T) {
		out := emitContentFile(t, resolved(t, config.Layer{}), "chapters/02.md", "a\n\n"+rawFence("", "x\n"))
		for i, line := range typstLineEnd.Split(generated(t, out, "body.typ"), -1) {
			if pos, ok := out.SourceMap.Lookup(i + 1); line == "x" && (!ok || pos != srcPos("chapters/02.md", 4, 0)) {
				t.Errorf("x maps to %v, %t; want chapters/02.md:4", pos, ok)
			}
		}
	})
}

// Acceptance: in the text of a raw block, Typst ends lines also where Markdown does not. All
// lines of Typst that come from one source line map to it.
func TestINV_BE_7_RawTypstLineEnds(t *testing.T) {
	for _, tc := range []struct {
		name, end string
		lines     []int // of the text `x`, `y` and `z`, which starts on source line 4
		after     int   // the source line of the next block
	}{
		{"LF", "\n", []int{4, 5, 6}, 9}, {"CRLF", "\r\n", []int{4, 5, 6}, 9}, {"CR", "\r", []int{4, 4, 4}, 7},
		{"U+000B", "\v", []int{4, 4, 4}, 7}, {"U+000C", "\f", []int{4, 4, 4}, 7}, {"U+0085", "\u0085", []int{4, 4, 4}, 7},
		{"U+2028", "\u2028", []int{4, 4, 4}, 7}, {"U+2029", "\u2029", []int{4, 4, 4}, 7},
		{"CR before CRLF", "\r\r\n", []int{4, 4, 5, 5, 6}, 9},
		{"U+2028 before LF", "\u2028\n", []int{4, 4, 5, 5, 6}, 9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := strings.Join([]string{"x", "y", "z"}, tc.end) + "\n"
			out := emitList(t, resolved(t, config.Layer{}), "a\n\n"+rawFence("", text)+"\nb\n")
			if body := generated(t, out, "body.typ"); !strings.Contains(body, "#[\n"+text+"]\n") {
				t.Fatalf("the text of the block is changed:\n%q", body)
			}
			want := append(append([]int{3}, tc.lines...), 3, 0, 0, 0, tc.after, 0)
			if got := rawLines(t, out); !slices.Equal(got, want) {
				t.Errorf("the lines map to %v, want %v", got, want)
			}
		})
	}
}
