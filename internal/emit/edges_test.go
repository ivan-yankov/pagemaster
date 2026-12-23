package emit

import (
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/assets"
	"github.com/ivan-yankov/pagemaster/internal/config"
)

// checkEdges asserts the text edges in effect in a paragraph of a style: the
// ratios to the font size of the line above and below the baseline. Each is
// measured with the other one set to the baseline.
const checkEdges = `
#let check-edges(style, top, bottom) = pm-p(style, context {
  near(style + ": top edge", measure(text(size: 100pt, bottom-edge: "baseline")[x]).height, top * 100pt)
  near(style + ": bottom edge", measure(text(size: 100pt, top-edge: "baseline")[x]).height, bottom * 100pt)
})
`

// Acceptance: the edges are measured per font family, as the maximum over its four
// variants, from the built-in probe and text.edge_probe_extra (INV-BE-2, D-18).
// The numbers are those of doc 04, Text edges. Noto Serif is measured instead,
// because the version of an installed font is not fixed.
func TestMeasuredEdges(t *testing.T) {
	const (
		serif = "0.858, 0.238"
		mono  = "0.99902, 0.21484"
	)
	twoFonts := plainStyles(libertinus.family, 11, map[string]props{
		"h1": {"font": "{ family: DejaVu Sans Mono, size: 16pt }"},
		"h2": {"bold": "true"}, "h3": {"italic": "true"}, "h4": {"bold": "true", "italic": "true"},
	}) + "  note: { based_on: body, font: { size: 20pt } }\n"

	for _, tc := range []struct {
		name  string
		font  fontCase
		style string
		extra string
		body  string
	}{
		{"each family has its own edges", libertinus, twoFonts, "", `
#check-edges("body", ` + serif + `)
#check-edges("note", ` + serif + `)
#check-edges("h1", ` + mono + `)
#check-edges("code", ` + mono + `)
`},
		{"body in Noto Serif, code in its own font", notoSerif, plainStyles(notoSerif.family, 11, nil), "", `
#context check-edges("body", ..reference("Noto Serif", probe))
#check-edges("code", ` + mono + `)
`},
		{"the variant of the style does not matter", libertinus, twoFonts, "", `
#for style in ("body", "h2", "h3", "h4") { check-edges(style, ` + serif + `) }
`},
		// The reference is larger than the built-in edges, so the extra counts.
		{"extra characters", libertinus, plainStyles(libertinus.family, 11, nil), "Ẩ█", `
#context for (style, family) in (body: "Libertinus Serif", code: "DejaVu Sans Mono") {
  let (top, bottom) = reference(family, probe + "Ẩ█")
  assert(top + bottom > reference(family, probe).sum(), message: "the extra characters do not count for " + family)
  check-edges(style, top, bottom)
}
`},
		{"extra characters never replace the built-in probe", libertinus, plainStyles(libertinus.family, 11, nil), "x", `
#check-edges("body", ` + serif + `)
#check-edges("code", ` + mono + `)
`},
		{"white space in the extra characters is ignored", libertinus, plainStyles(libertinus.family, 11, nil), " \n\tx\n\n ", `
#check-edges("body", ` + serif + `)
#check-edges("code", ` + mono + `)
`},
		{"markup in the extra characters is text", libertinus, plainStyles(libertinus.family, 11, nil), `"#\n]`, `
#context check-edges("body", ..reference("Libertinus Serif", probe + "\"#\\n]"))
`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bin := typstBin(t)
			out := emitBlocks(t, styledText(t, tc.style, &config.Text{EdgeProbeExtra: &tc.extra}))
			compile(t, bin, out, harness(t, out, "", checkEdges+tc.body), tc.font.paths(t)...)
		})
	}

	t.Run("built-in probe", func(t *testing.T) {
		library, err := fs.ReadFile(assets.FS, "typst/pgm.typ")
		if err != nil {
			t.Fatal(err)
		}
		compact := func(s string) string { return strings.Join(strings.Fields(s), "") }
		if !strings.Contains(compact(string(library)), compact(builtinProbe)) {
			t.Errorf("pgm.typ does not contain the probe of doc 04, %s", builtinProbe)
		}
	})
}

// Acceptance: a line has the same height whatever its glyphs are, also with
// glyphs outside the probe or from a fallback font, and with inline bold and italic.
func TestLineHeightIsConstant(t *testing.T) {
	for _, font := range []fontCase{libertinus, notoSerif, dejaVuMono} {
		t.Run(font.family, func(t *testing.T) {
			bin := typstBin(t)
			for _, size := range []float64{9, 11, 14, 24} {
				out := emitBlocks(t, styled(t, plainStyles(font.family, size, map[string]props{"body": {"line_gap": "3pt"}})))
				compile(t, bin, out, harness(t, out, "", fmt.Sprintf(`
#context {
  let line = reference(%q, probe).sum() * %gpt
  for low in ([x], [xно], [.]) { near("low line", height(pm-p("body", low)), line) }
  for tall in ([É], [Йg], [()], [ΐф], [Ẩ], [xẨ中],
    text(weight: "bold")[ÉЙф], text(style: "italic")[ÉЙф], [x#text(weight: "bold", style: "italic")[ÉЙф]x]) {
    near("tall line", height(pm-p("body", tall)), line)
    near("tall line between low lines",
      height(pm-p("body", [x#linebreak()] + tall + [#linebreak()x])), 3 * line + 6pt)
  }
}
`, font.family, size)), font.paths(t)...)
			}
		})
	}
}
