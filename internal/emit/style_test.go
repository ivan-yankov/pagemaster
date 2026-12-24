package emit

import (
	"fmt"
	"image"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// sampleStyle has a value of its own for every property of a paragraph style.
const sampleStyle = `styles:
  body:
    font: { family: "Libertinus Serif", size: 11pt }
  sample:
    based_on: body
    font: { family: "New Computer Modern", size: 13pt, color: "#123456", background: "#ffeecc" }
    bold: true
    italic: true
    underline: true
    align: right
    spacing: { before_same: 1pt, before_other: 2pt, after_same: 3pt, after_other: 4pt }
    line_gap: 5pt
    tab_size: 20pt
    keep_with_next: true
    keep_together: true
`

// Acceptance: every property of a sample style is in the generated output. That
// the library applies them is tested by TestStyleApplied.
func TestStyleInGeneratedOutput(t *testing.T) {
	compile(t, typstBin(t), emitBlocks(t, styled(t, sampleStyle)), map[string]string{"main.typ": `
#import "resolved.typ": resolved
#assert.eq(resolved.styles.sample, (
  kind: "paragraph",
  font: (family: "New Computer Modern", size: 13pt, color: rgb("#123456"), background: rgb("#ffeecc")),
  bold: true, italic: true, underline: true, align: "right",
  spacing: (before_same: 1pt, before_other: 2pt, after_same: 3pt, after_other: 4pt),
  line_gap: 5pt, tab_size: 20pt, keep_with_next: true, keep_together: true,
))
`})
}

// sampleWith is a style "sample" that differs from body in one property.
func sampleWith(property string) string {
	return `styles:
  body:
    font: { family: "Libertinus Serif", size: 12pt }
    align: left
  sample:
    based_on: body
    ` + property + "\n"
}

// Acceptance: the library applies every property. Each one is seen in the layout,
// not in the source of the library, so any correct way to set it passes.
func TestStyleApplied(t *testing.T) {
	bin := typstBin(t)
	const page = "width: 300pt, height: auto, margin: 20pt"

	// The width of a text shows family, size, weight and slant.
	const sameWidth = `
#let word = [Hamburgefonstiv 123]
#context {
  let want = measure(text(%s, word)).width
  let base = measure(text(font: "Libertinus Serif", size: 12pt, word)).width
  assert(want != base, message: "the test does not tell the property from the default")
  pm-p("sample", context near("width of the text", measure(word).width, want))
}
`
	// The positions of the ends of the words.
	const wordEnds = `
#pm-p("sample")[#metadata(none)<start>#for w in lorem(30).split(" ") [#w#metadata(none)<end> ]]
#context {
  let start = query(<start>).first().location().position().x
  let ends = query(<end>).map(e => e.location().position().x)
  let right = calc.max(..ends)
  %s
}
`
	const lines = `
#context {
  let one = height(pm-p("sample")[x])
  let three = height(pm-p("sample")[x#linebreak()x#linebreak()x])
  near("line gap", (three - 3 * one) / 2, %s)
}
`
	for _, tc := range []struct{ name, property, body string }{
		{"family", `font: { family: "New Computer Modern" }`,
			fmt.Sprintf(sameWidth, `font: "New Computer Modern", size: 12pt`)},
		{"size", "font: { size: 17pt }", fmt.Sprintf(sameWidth, `font: "Libertinus Serif", size: 17pt`)},
		{"bold", "bold: true", fmt.Sprintf(sameWidth, `font: "Libertinus Serif", size: 12pt, weight: "bold"`)},
		{"italic", "italic: true", fmt.Sprintf(sameWidth, `font: "Libertinus Serif", size: 12pt, style: "italic"`)},
		{"colour", `font: { color: "#123456" }`, `
#pm-p("sample", context assert.eq(text.fill, rgb("#123456")))
`},
		{"align left", "align: left", fmt.Sprintf(wordEnds, `near("start", start, 20pt)
  assert(right < 279pt, message: "a left-aligned paragraph is justified")`)},
		{"align right", "align: right", `
#pm-p("sample")[word#metadata(none)<end>]
#context near("end", query(<end>).first().location().position().x, 280pt)
`},
		{"align center", "align: center", `
#pm-p("sample")[#metadata(none)<start>word#metadata(none)<end>]
#context {
  let x(l) = query(l).first().location().position().x
  assert(x(<start>) > 100pt, message: "the text is not centred")
  near("middle", (x(<start>) + x(<end>)) / 2, 150pt)
}
`},
		{"align justify", "align: justify", fmt.Sprintf(wordEnds, `near("start", start, 20pt)
  near("end of a full line", right, 280pt)`)},
		{"line_gap", "line_gap: 7pt", fmt.Sprintf(lines, "7pt")},
		{"line_gap of 0pt", "line_gap: 0pt", fmt.Sprintf(lines, "0pt")},
		// Doc 05, INV-NUM-9: only a paragraph with a leading TAB is indented.
		{"tab_size without a TAB", "tab_size: 25pt", `
#pm-p("sample")[#metadata(none)<start>word]
#context near("start", query(<start>).first().location().position().x, 20pt)
`},
		// The emitter uses the parameter from backlog 025 on.
		{"tab_size with a TAB", "tab_size: 25pt", `
#pm-p("sample", indent: true)[#metadata(none)<start>word]
#context near("start", query(<start>).first().location().position().x, 45pt)
`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := emitBlocks(t, styled(t, sampleWith(tc.property)))
			compile(t, bin, out, harness(t, out, page, tc.body))
		})
	}

	// 120pt of the 200pt page body are used before the blocks.
	const keepPage = "width: 300pt, height: 240pt, margin: 20pt"
	const keepBody = `
#block(height: 160pt, spacing: 0pt)
#pm-p("sample")[%s]
#v(6pt, weak: true)
#pm-p("body")[#metadata(none)<next>next]
#context {
  let page(l) = query(l).first().location().page()
  assert.eq((page(<first>), page(<last>), page(<next>)), %s)
}
`
	const oneLine = `#metadata(none)<first>x#metadata(none)<last>`
	const fourLines = `#metadata(none)<first>x#for _ in range(3) [#linebreak()x]#metadata(none)<last>`
	for _, tc := range []struct{ name, property, text, pages string }{
		{"keep_together", "keep_together: true", fourLines, "(2, 2, 2)"},
		{"no keep_together", "keep_together: false", fourLines, "(1, 2, 2)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := emitBlocks(t, styled(t, sampleWith(tc.property)))
			compile(t, bin, out, harness(t, out, keepPage, fmt.Sprintf(keepBody, tc.text, tc.pages)))
		})
	}
	for _, tc := range []struct{ name, property, pages string }{
		{"keep_with_next", "keep_with_next: true", "(2, 2, 2)"},
		{"no keep_with_next", "keep_with_next: false", "(1, 1, 2)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := emitBlocks(t, styled(t, sampleWith(tc.property)))
			body := strings.Replace(keepBody, "160pt", "180pt", 1)
			compile(t, bin, out, harness(t, out, keepPage, fmt.Sprintf(body, oneLine, tc.pages)))
		})
	}

	const scale, margin = 8, 20
	draw := func(t *testing.T, property, body string) *image.NRGBA {
		t.Helper()
		out := emitBlocks(t, styled(t, sampleWith(property)))
		return render(t, bin, out, harness(t, out, page, body), scale)[0]
	}
	t.Run("underline", func(t *testing.T) {
		const text = `#pm-p("sample")[nnnn]`
		plain := bands(draw(t, "underline: false", text), ink)
		lined := bands(draw(t, "underline: true", text), ink)
		if len(plain) != 1 || len(lined) != 2 || lined[0] != plain[0] {
			t.Errorf("rows with ink: %v without and %v with underline, want one more run below the letters", plain, lined)
		}
	})

	// The background fills the frame of the block: full width, all lines and the
	// line_gap between them, no padding, and not the gap to a neighbour (doc 04).
	magenta := func(r, g, b uint8) bool { return r > 250 && g < 10 && b > 250 }
	const line = (serifTop + serifBottom) * 12
	for _, tc := range []struct {
		name, property, body string
		want                 [][2]float64 // top and bottom of each filled area in pt
	}{
		{"no background", "bold: false", `#pm-p("sample", probe)`, nil},
		{"background of one line", `font: { background: "#ff00ff" }`, `#pm-p("sample")[#h(9pt)x]`,
			[][2]float64{{margin, margin + line}}},
		{"background of two lines", "font: { background: \"#ff00ff\" }\n    line_gap: 7pt", `#pm-p("sample")[#h(9pt)x#linebreak()#h(9pt)x]`,
			[][2]float64{{margin, margin + 2*line + 7}}},
		{"background and gap", `font: { background: "#ff00ff" }`,
			`#pm-p("sample")[#h(9pt)x]` + "\n#v(10pt, weak: true)\n" + `#pm-p("sample")[#h(9pt)x]`,
			[][2]float64{{margin, margin + line}, {margin + line + 10, margin + 2*line + 10}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img := draw(t, tc.property, tc.body)
			found := bands(img, magenta)
			if len(found) != len(tc.want) {
				t.Fatalf("rows with the background colour: %v, want %d areas", found, len(tc.want))
			}
			for i, b := range found {
				top, bottom := float64(b.first)/scale, float64(b.last+1)/scale
				if math.Abs(top-tc.want[i][0]) > 0.2 || math.Abs(bottom-tc.want[i][1]) > 0.2 {
					t.Errorf("the background is from %gpt to %gpt, want %v", top, bottom, tc.want[i])
				}
				for y := b.first; y <= b.last; y++ {
					// The page is 300pt wide; the text is not at its margins.
					for _, x := range []int{margin*scale + 1, (300-margin)*scale - 2} {
						if c := img.NRGBAAt(x, y); !magenta(c.R, c.G, c.B) {
							t.Fatalf("the background does not reach x = %gpt at y = %gpt", float64(x)/scale, float64(y)/scale)
						}
					}
					for _, x := range []int{margin*scale - 2, (300-margin)*scale + 1} {
						if c := img.NRGBAAt(x, y); magenta(c.R, c.G, c.B) {
							t.Fatalf("the background is outside the block at x = %gpt", float64(x)/scale)
						}
					}
				}
			}
			if tc.want != nil && len(bands(img, ink)) == 0 {
				t.Error("the text is not visible on the background")
			}
		})
	}
}

// The base template has the line gap of doc 04.
func TestBaseLineGap(t *testing.T) {
	gap := resolved(t, config.Layer{}).Styles["body"].LineGap
	if got := length(*gap); got != "1.87pt" {
		t.Errorf("line_gap of body = %s, want 0.17em of 11pt = 1.87pt", got)
	}
}

// Each block is emitted with its style name, the library applies that style, and
// nothing native adds space. The text edges are tested in edges_test.go.
func TestINV_BE_2(t *testing.T) {
	t.Run("style name of a paragraph", func(t *testing.T) {
		body := generated(t, emitBlocks(t, resolved(t, config.Layer{}), block{0, "alfa"}), "body.typ")
		if !strings.Contains(body, `#pm-p("body")[alfa]`) {
			t.Errorf("no paragraph of the style body in\n%s", body)
		}
	})

	// Headings are native, so that the outline can use them. These are
	// unnumbered; TestINV_BE_4 tests the numbers.
	t.Run("headings", func(t *testing.T) {
		change := map[string]props{}
		var blocks []block
		words := map[string]string{}
		for level := 1; level <= 6; level++ {
			size := 10 + level
			change[fmt.Sprintf("h%d", level)] = props{"font": fmt.Sprintf("{ family: Libertinus Serif, size: %dpt }", size)}
			word := fmt.Sprintf("probe%dblock", level)
			blocks = append(blocks, block{level, word})
			words[word] = fmt.Sprintf(`#context { near("size of h%d", text.size, %dpt); assert.eq(text.weight, "regular") }x`, level, size)
		}
		out := emitBlocks(t, styled(t, plainStyles(libertinus.family, 10, change)), blocks...)
		replace := harness(t, out, "", "")
		replace["body.typ"] = harnessPrelude + emittedWith(t, out, words) + `
#context {
  let found = query(heading)
  assert.eq(found.map(h => h.level), (1, 2, 3, 4, 5, 6))
  for h in found { assert.eq(h.numbering, none) }
}
`
		compile(t, typstBin(t), out, replace)
	})

	// A label prints nothing. That it is on the heading is tested by
	// TestINV_BE_4_Labels, {-} by TestUnnumberedHeading.
	t.Run("label of a heading", func(t *testing.T) {
		pages := func(src string) []*image.NRGBA {
			cfg := styled(t, plainStyles(libertinus.family, 10, nil))
			return render(t, typstBin(t), emitFilesWith(t, cfg, md.File{Name: "main.md", Src: []byte(src)}), nil, 2)
		}
		plain := pages("# alfa\n\n## bravo {-}\n\n# charlie\n")
		if got := pages("# alfa {#sec:intro}\n\n## bravo {#sec:mid -}\n\n# charlie {#sec:end}\n"); !reflect.DeepEqual(got, plain) {
			t.Error("the pages with labels differ from those without")
		}
	})

	t.Run("native spacing is zero", func(t *testing.T) {
		out := emitBlocks(t, styled(t, plainStyles(libertinus.family, 10, nil)))
		compile(t, typstBin(t), out, harness(t, out, "", `
#context for (name, element) in (
  par: par[x], block: block[x], heading: heading(level: 1)[x], quote: quote(block: true)[x],
) {
  near("two times " + name, height(element + element), 2 * height(element))
}
`))
	})
}
