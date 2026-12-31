package emit

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 031: inline code and code blocks (doc 03, Code blocks; doc 04, Markdown
// element to style; D-59). What is printed, and where, is tested in internal/cli/code_test.go.

// rawTexts lets Typst list the text of every raw element of body.typ, in the order of
// printing, with "block " before that of a block. Typst does not print one line end at the end
// of a block (TestCodeBlockHeight), so it is left out here.
func rawTexts(t *testing.T, out *Output) []string {
	t.Helper()
	const collect = "#show raw: it => { [#metadata((if it.block { \"block \" } else { \"\" }) + it.text)<raw-text>]; it }\n"
	texts := queryStrings(t, out, collect+generated(t, out, "body.typ"), "query(<raw-text>).map(m => m.value)")
	for i, text := range texts {
		if strings.HasPrefix(text, "block ") {
			texts[i] = strings.TrimSuffix(text, "\n")
		}
	}
	return texts
}

// queryStrings compiles body in place of body.typ and returns an array of strings, the value
// of a Typst expression at the end of the document.
func queryStrings(t *testing.T, out *Output, body, expression string) []string {
	t.Helper()
	root := writeBuild(t, out, map[string]string{
		"body.typ": body, "main.typ": generated(t, out, "main.typ") + "\n#context [#metadata(" + expression + ")<strings>]\n",
	})
	cmd := exec.Command(typstBin(t), "--color", "never", "query", "--root", root, "--ignore-system-fonts",
		filepath.Join(root, "build", "main.typ"), "<strings>", "--field", "value", "--one")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		t.Fatalf("Typst rejects the output: %v\n%s", err, stderr.String())
	}
	var got []string
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("%v in %s", err, data)
	}
	return got
}

func wantStrings(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d texts %q, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("text %d is\n%q, want\n%q", i+1, got[i], want[i])
		}
	}
}

// INV-BE-1: code is a string literal, so no character of it is markup, and none is changed.
func TestINV_BE_1_Code(t *testing.T) {
	const hostile = `#x $y$ *b* _i_ \ \n "q" 'q' // <l> @a [ ] { } #"; ] -- ... = ~`
	src := "alfa `" + hostile + "`.(x) `  a  b `[y]\n\n```\n= " + hostile + "\n`` ` <!-- x -->\n```\n"
	out := emitList(t, resolved(t, config.Layer{}), src)
	if want := "#raw(" + quote(hostile) + ");"; !strings.Contains(generated(t, out, "body.typ"), want) {
		t.Errorf("body.typ has no %s:\n%s", want, generated(t, out, "body.typ"))
	}
	inline := " a  b" // as doc 03 reads it
	got := rawTexts(t, out)
	if len(got) == 3 && strings.TrimSpace(got[1]) == strings.TrimSpace(inline) {
		inline = got[1] // the spaces at the edges are not a matter of this task
	}
	wantStrings(t, got, hostile, inline, "block = "+hostile+"\n`` ` <!-- x -->")
}

// Tabs become spaces up to the next tab stop, every 4 columns; blank lines are kept, and only
// the final line end is removed (doc 03, Code blocks).
func TestCodeBlockText(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"tab stops", "\ta\nb\tc\nde\tf\nghi\tj\nklmn\to\n", "    a\nb   c\nde  f\nghi j\nklmn    o"},
		{"several tabs", "\t\ta\n \tb\nc\t\td\n", "        a\n    b\nc       d"},
		{"a character is one column", "я\tb\nяя\tb\n", "я   b\nяя  b"},
		{"blank lines", "\n\na\n\n\nb\n\n\n", "\n\na\n\n\nb\n\n"},
		{"spaces at the line end", "a  \n  \nb\n", "a  \n  \nb"},
		{"empty", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := emitList(t, resolved(t, config.Layer{}), "```\n"+tc.src+"```\n\nend\n")
			// The string can have one more line end, which Typst does not print.
			if body := generated(t, out, "body.typ"); !strings.Contains(body, "#pm-code("+strings.TrimSuffix(quote(tc.want), `"`)) {
				t.Errorf("body.typ has no string %s:\n%s", quote(tc.want), body)
			}
			if tc.want != "" {
				wantStrings(t, rawTexts(t, out), "block "+tc.want)
			}
		})
	}
}

// codeHeights returns the distance between the paragraphs before and after each code block.
// The parts of the blocks are not indented; info is the language.
func codeHeights(t *testing.T, info string, codes []string) []float64 {
	t.Helper()
	var src strings.Builder
	for i, code := range codes {
		fmt.Fprintf(&src, "Mk%da x\n\n```%s\n%s```\n\nMk%db x\n\n{pagebreak}\n\n", i, info, code, i)
	}
	places := placesOf(t, emitList(t, layoutConfig(t, placeStyles, placeLayout), src.String()))
	heights := make([]float64, len(codes))
	for i := range codes {
		a, b := places.one(t, fmt.Sprint(i)+"a"), places.one(t, fmt.Sprint(i)+"b")
		if a.page != b.page {
			t.Fatalf("block %d breaks across pages", i+1)
		}
		heights[i] = b.y - a.y
	}
	return heights
}

// Every blank line of a code block is printed, also at its start and at its end (doc 03, Code
// blocks): a block is as high as one with the same number of lines with text.
func TestCodeBlockHeight(t *testing.T) {
	blocks := []struct {
		name, code string
		lines      int
	}{
		{"no blank line at the end", "a\nb\n", 2},
		{"one blank line at the end", "a\nb\n\n", 3},
		{"two blank lines at the end", "a\nb\n\n\n", 4},
		{"three blank lines at the end", "a\nb\n\n\n\n", 5},
		{"spaces in the last line", "a\nb\n  \n", 3},
		{"tab in the last line", "a\nb\n\t\n", 3},
		{"blank lines at the start", "\n\na\n", 3},
		{"blank lines inside", "a\n\n\nb\n", 4},
		{"blank lines everywhere", "\na\n\nb\n\n", 5},
		{"only one blank line", "\n", 1},
		{"only two blank lines", "\n\n", 2},
	}
	for _, info := range []string{"", "python"} {
		t.Run("language "+info, func(t *testing.T) {
			var codes []string
			for _, b := range blocks {
				codes = append(codes, b.code)
			}
			for n := 1; n <= 5; n++ {
				codes = append(codes, strings.Repeat("x\n", n))
			}
			heights := codeHeights(t, info, codes)
			full := heights[len(blocks):] // of blocks with n+1 lines with text
			if step := full[1] - full[0]; step < 9 || step > 15 {
				t.Fatalf("a line of code is %.2fpt high", step)
			}
			for i, b := range blocks {
				t.Run(b.name, func(t *testing.T) {
					if got, want := heights[i], full[b.lines-1]; got < want-0.02 || got > want+0.02 {
						t.Errorf("%q takes %.2fpt, want %.2fpt as for %d lines with text", b.code, got, want, b.lines)
					}
				})
			}
		})
	}
}

// A code block in a file with CRLF line ends gives the same body.typ, and prints at the same
// places, as in its copy with LF.
func TestCodeBlockCRLF(t *testing.T) {
	blocks := []struct{ name, src string }{
		{"plain", "```\na\nb\n```\n"},
		{"language", "```python\nif a:\n\tb\n```\n"},
		{"blank lines inside", "```\na\n\n\nb\n```\n"},
		{"one blank line at the end", "```\na\n\n```\n"},
		{"two blank lines at the end", "```\na\n\n\n```\n"},
		{"spaces and tabs at line ends", "```\na  \n\tb\t\n  \n```\n"},
		{"only a blank line", "```\n\n```\n"},
		{"empty", "```\n```\n"},
		{"tildes", "~~~\na\n\n~~~\n"},
		{"list item", "- ```\n  a\n\n  b\n\n  ```\n"},
		{"columns", "::: {.columns n=2}\n```\na\n\nb\n\n```\n:::\n"},
	}
	cfg := layoutConfig(t, placeStyles, placeLayout)
	crlf := func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }
	var all strings.Builder
	for i, b := range blocks {
		fmt.Fprintf(&all, "Mk%da x\n\n%s\nMk%db x\n\n", i, b.src, i)
		t.Run(b.name, func(t *testing.T) {
			got, want := generated(t, emitList(t, cfg, crlf(b.src)), "body.typ"), generated(t, emitList(t, cfg, b.src), "body.typ")
			if got != want {
				t.Errorf("body.typ of the file with CRLF is\n%s\nwant, as with LF,\n%s", got, want)
			}
		})
	}
	t.Run("positions", func(t *testing.T) {
		got, want := placesOf(t, emitList(t, cfg, crlf(all.String()))), placesOf(t, emitList(t, cfg, all.String()))
		for i, b := range blocks {
			height := func(m marks) float64 { return m.one(t, fmt.Sprint(i)+"b").y - m.one(t, fmt.Sprint(i)+"a").y }
			if g, w := height(got), height(want); g < w-0.02 || g > w+0.02 {
				t.Errorf("%s: the paragraphs around the block are %.2fpt apart with CRLF, want %.2fpt as with LF", b.name, g, w)
			}
		}
	})
}

// A language that is not in the list is not passed to Typst. The names are compared without
// case (doc 03, Code blocks; doc 08, Emission rules).
func TestCodeBlockLanguage(t *testing.T) {
	for _, tc := range []struct {
		info  string
		known bool
	}{
		{"python", true}, {"Python", true}, {"c++", true}, {" python ", true},
		{"nolang", false}, {"golang", false}, {"text", false}, {"", false},
	} {
		t.Run(tc.info, func(t *testing.T) {
			out := emitList(t, resolved(t, config.Layer{}), "```"+tc.info+"\nx = 1\n```\n")
			const show = "#show raw: it => [#metadata(if it.lang == none { \"none\" } else { it.lang })<lang>]\n"
			got := queryStrings(t, out, show+generated(t, out, "body.typ"), "query(<lang>).map(m => m.value)")
			want := "none"
			if tc.known {
				want, _, _ = strings.Cut(strings.ToLower(strings.TrimSpace(tc.info)), " ")
			}
			if len(got) != 1 || strings.ToLower(got[0]) != want {
				t.Errorf("the language is %q, want %s", got, want)
			}
		})
	}
}

// Code maps to its first source line, and so do all lines of its call (INV-BE-7).
func TestINV_BE_7_Code(t *testing.T) {
	out := emitList(t, resolved(t, config.Layer{}), "alfa\n\n```\nbravo\n\ncharlie\n```\n\n- ```\n  delta\n  ```\n\necho `foxtrot`\n")
	want := map[string]int{"alfa": 1, "bravo": 3, "charlie": 3, "delta": 9, "echo": 13, "foxtrot": 13}
	for i, line := range strings.Split(generated(t, out, "body.typ"), "\n") {
		for word, source := range want {
			if !strings.Contains(line, word) {
				continue
			}
			delete(want, word)
			if pos, ok := out.SourceMap.Lookup(i + 1); !ok || pos.Line != source {
				t.Errorf("line %d of body.typ (%s) maps to %v, %t; want main.md:%d", i+1, word, pos, ok, source)
			}
		}
	}
	if len(want) > 0 {
		t.Errorf("body.typ has no line with %v", want)
	}
}

// The gaps around a code block are those of the style code (INV-BE-3).
func TestINV_BE_3_Code(t *testing.T) {
	cfg := elementsConfig(t, placeStyles+"  code: { spacing: { before_same: 100pt, before_other: 200pt, after_same: 1000pt, after_other: 2000pt } }\n")
	body := generated(t, emitList(t, cfg, "a\n\n```\nb\n```\n\n```\nc\n```\n\nd\n"), "body.typ")
	var got []string
	for _, m := range weakV.FindAllStringSubmatch(body, -1) {
		got = append(got, m[1])
	}
	if want := "206 1100 2000"; strings.Join(got, " ") != want || len(anyV.FindAllString(body, -1)) != 3 {
		t.Errorf("the gaps are %v, want %s:\n%s", got, want, body)
	}
}

// Acceptance: inline code has the font family of code, and the size, colour, weight and italic
// of the text around it, everywhere (doc 04, Markdown element to style). The styles differ
// from each other and from code in all of them.
func TestInlineCodeStyle(t *testing.T) {
	const styles = `styles:
  body: { font: { family: "Libertinus Serif", size: 10pt, color: "#000001" }, align: left }
  h1: { font: { size: 21pt, color: "#000002" }, bold: true, italic: false }
  h2: { font: { size: 17pt, color: "#000003" }, bold: false, italic: true }
  caption: { font: { size: 13pt, color: "#000004" }, bold: true, italic: true }
  table_cell: { font: { size: 8pt, color: "#000005" } }
  table_header: { font: { size: 12pt, color: "#000006" }, bold: true }
  list_item: { font: { size: 14pt, color: "#000007" }, italic: true }
  footnote: { font: { size: 7pt, color: "#000008" }, bold: true }
  toc_1: { font: { size: 15pt, color: "#000009" }, bold: false }
  toc_2: { font: { size: 16pt, color: "#00000a" }, bold: true, italic: true }
  code: { font: { family: "DejaVu Sans Mono", size: 30pt, color: "#ff0000", background: "#00ff00" }, bold: true, italic: true, padding: 9pt }
`
	const src = "{toc}\n\n{lof}\n\n# x `zua`\n\n## x `zub` {-}\n\ny `zuc` *`zud`* **`zue`** ***`zuf`*** __`zug`__[^n]\n\n" +
		"![x `zuh`](a.png)\n\n| `zui` |\n|---|\n| `zuj` |\n\n: x `zuk`\n\n- `zul`\n\n[^n]: x `zum`\n"
	// The name of the font, the size, the colour, the weight and the style, in order of printing.
	want := []string{
		"zua 15 #000009 regular normal", // {toc}
		"zub 16 #00000a bold italic",
		"zuh 16 #00000a bold italic", // {lof}
		"zua 21 #000002 bold normal",
		"zub 17 #000003 regular italic",
		"zuc 10 #000001 regular normal",
		"zud 10 #000001 regular italic",
		"zue 10 #000001 bold normal",
		"zuf 10 #000001 bold italic",
		"zug 10 #000001 regular normal",
		"zuh 13 #000004 bold italic",
		"zuk 13 #000004 bold italic",
		"zui 12 #000006 bold normal",
		"zuj 8 #000005 regular normal",
		"zul 14 #000007 regular italic",
		"zum 7 #000008 bold normal",
	}
	cfg := elementsConfig(t, styles)
	out := emitList(t, cfg, src)
	const probe = `#show regex("zu[a-m]"): it => context {
  let weight = if text.weight in ("bold", 700) { "bold" } else if text.weight in ("regular", 400) { "regular" } else { repr(text.weight) }
  let family = if type(text.font) == array { text.font.first() } else { text.font }
  [#metadata((it.text, calc.round(text.size.pt(), digits: 3), text.fill.to-hex(), weight, text.style).map(x => if type(x) == str { x } else { str(x) }).join(" ")
    + if lower(family) != "dejavu sans mono" { " in the font " + family })<probe>]
  it
}
`
	body := emittedImage.ReplaceAllString(generated(t, out, "body.typ"), "rect()")
	got := queryStrings(t, out, probe+body, "query(<probe>).map(m => m.value)")
	left := map[string]int{}
	for _, w := range want {
		left[w]++
	}
	for _, g := range got {
		if left[g]--; left[g] < 0 {
			t.Errorf("unexpected or too often: %s", g)
		}
	}
	for w, n := range left {
		if n > 0 {
			t.Errorf("not printed: %s", w)
		}
	}
	// Nothing of the frame of code is around it.
	if m := regexp.MustCompile(`#pm-code\(`).FindString(body); m != "" {
		t.Error("inline code is emitted as a code block")
	}
}

// Inline code has the text edges of the font of code (doc 04, Markdown element to style): a
// line with it is as high as a line of that font needs, and one without it is not changed.
func TestInlineCodeTextEdges(t *testing.T) {
	const src = "Mk0a x\n\nMk0b x\n\nMk0c x `code`\n\nMk0d x\n\nMk0e x\n"
	places := placesOf(t, emitList(t, layoutConfig(t, placeStyles+"  code: { font: { size: 9pt } }\n", placeLayout), src))
	y := func(id string) float64 { return places.one(t, id).y }
	plain, before, after := y("0b")-y("0a"), y("0c")-y("0b"), y("0e")-y("0d")
	total := y("0d") - y("0b")
	if diff := after - plain; diff > 0.01 || diff < -0.01 {
		t.Errorf("lines without code are %.2fpt and %.2fpt apart", plain, after)
	}
	// DejaVu Sans Mono needs more than Libertinus Serif, but not a line more.
	if total <= 2*plain+0.1 || total > 2*plain+4 || before < plain-0.01 {
		t.Errorf("%s", fmt.Sprintf("the lines around the code are %.2fpt apart, two plain ones %.2fpt", total, 2*plain))
	}
}
