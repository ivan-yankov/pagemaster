package emit

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// The overlap tests render a chain of one-line blocks, each with the probe,
// twice: with only the even and only the odd blocks painted. So the ink of two
// neighbours is known separately, as in spike 040.

// allPairs returns a sequence of 0..n-1 in which each ordered pair, also of
// equal numbers, is adjacent exactly once.
func allPairs(n int) []int {
	seen := map[[2]int]bool{}
	path := []int{}
	var visit func(int)
	visit = func(a int) { // Hierholzer: an Euler circuit of the complete graph
		for b := 0; b < n; b++ {
			if edge := [2]int{a, b}; !seen[edge] {
				seen[edge] = true
				visit(b)
			}
		}
		path = append([]int{a}, path...)
	}
	visit(0)
	return path
}

func TestAllPairs(t *testing.T) {
	seen := map[[2]int]int{}
	chain := allPairs(5)
	for i := 1; i < len(chain); i++ {
		seen[[2]int{chain[i-1], chain[i]}]++
	}
	if len(chain) != 26 || len(seen) != 25 {
		t.Errorf("%v has %d different pairs, want 25 pairs once each", chain, len(seen))
	}
}

// Rows of the image per em. One row is 0.0067em: 0.06pt at 9pt, 0.16pt at 24pt.
const rowsPerEm = 150

// tolerance is the one anti-aliased row that both neighbours may share (doc 04,
// evidence of backlog 040).
const tolerance = 1

// distances lays out body, which paints n blocks with #even and #odd in turn,
// and returns the rows between the ink of each block and the next one; a
// negative number is an overlap.
func distances(t *testing.T, out *Output, body string, n int, size float64, fontPaths []string) []int {
	t.Helper()
	bin := typstBin(t)
	paint := func(even, odd string) *image.NRGBA {
		replace := harness(t, out, fmt.Sprintf("width: %gpt, height: auto, margin: %gpt", 40*size, size),
			fmt.Sprintf("#let even = %s\n#let odd = %s\n", even, odd)+body)
		pages := render(t, bin, out, replace, rowsPerEm/size, fontPaths...)
		return pages[0]
	}
	evenInk, oddInk := bands(paint("probe", "hide(probe)"), ink), bands(paint("hide(probe)", "probe"), ink)
	if len(evenInk) != (n+1)/2 || len(oddInk) != n/2 {
		t.Fatalf("found %d even and %d odd lines of ink, want %d blocks in total", len(evenInk), len(oddInk), n)
	}
	at := func(i int) band {
		if i%2 == 0 {
			return evenInk[i/2]
		}
		return oddInk[i/2]
	}
	var rows []int
	for i := 0; i+1 < n; i++ {
		rows = append(rows, at(i+1).first-at(i).last-1)
	}
	return rows
}

// emittedChain returns body.typ of a chain of paragraphs (level 0) and headings.
func emittedChain(t *testing.T, cfg *config.Resolved, levels []int) (*Output, string) {
	t.Helper()
	var blocks []block
	for i, l := range levels {
		blocks = append(blocks, block{l, []string{"evenblock", "oddblock"}[i%2]})
	}
	out := emitBlocks(t, cfg, blocks...)
	return out, emittedWith(t, out, map[string]string{"evenblock": "#even", "oddblock": "#odd"})
}

// at0ptGap fails for every pair that overlaps. The number of rows is rounded up at
// both ends, so the reported overlap can be up to two rows too large.
func at0ptGap(t *testing.T, name string, chain []int, rows []int, size float64) {
	t.Helper()
	for i, d := range rows {
		if d < -tolerance {
			t.Errorf("%s: block %d (style %d) and the next one (style %d) overlap by at most %.2fpt (rows of %.2fpt)",
				name, i+1, chain[i], chain[i+1], float64(-d)*size/rowsPerEm, size/rowsPerEm)
		}
	}
}

var zeroGapSizes = []float64{9, 11, 14, 24}

// Acceptance: no overlap at a 0pt gap in Libertinus Serif and Noto Serif, and for
// the body and code font of the base template, at 9, 11, 14 and 24pt. All
// ordered pairs of a paragraph, a heading in the same font and a heading in the
// code font, as emitted.
func TestNoOverlapAtZeroGap(t *testing.T) {
	for _, font := range []fontCase{libertinus, notoSerif, dejaVuMono} {
		t.Run(font.family, func(t *testing.T) {
			typstBin(t)
			paths := font.paths(t)
			for _, size := range zeroGapSizes {
				t.Run(fmt.Sprintf("%gpt", size), func(t *testing.T) {
					t.Parallel()
					cfg := styled(t, plainStyles(font.family, size, map[string]props{
						"h2": {"font": fmt.Sprintf("{ family: DejaVu Sans Mono, size: %gpt }", size)},
					}))
					chain := allPairs(3)
					out, body := emittedChain(t, cfg, chain)
					at0ptGap(t, "emitted", chain, distances(t, out, body, len(chain), size, paths), size)
				})
			}
		})
	}
}

// The library is called directly, to print the same short texts as the other tests in
// paragraphs of the style code. The border and the padding of the style are 0pt here,
// because the test is about the edges of the text;
// TestIntegrationBoxLook in internal/cli tests those of a box.
func TestNoOverlapAtZeroGapCode(t *testing.T) {
	styles := []string{"body", "code"}
	for _, font := range []fontCase{libertinus, notoSerif} {
		t.Run(font.family, func(t *testing.T) {
			typstBin(t)
			paths := font.paths(t)
			for _, size := range zeroGapSizes {
				t.Run(fmt.Sprintf("%gpt", size), func(t *testing.T) {
					t.Parallel()
					chain := allPairs(len(styles))
					var calls []string
					for i, s := range chain {
						calls = append(calls, fmt.Sprintf("#pm-p(%q, %s)\n", styles[s], []string{"even", "odd"}[i%2]))
					}
					out := emitBlocks(t, styled(t, plainStyles(font.family, size, map[string]props{
						"code": {"border": "{ width: 0pt }", "padding": "0pt"},
					})))
					rows := distances(t, out, strings.Join(calls, "#v(0pt, weak: true)\n"), len(chain), size, paths)
					at0ptGap(t, "code", chain, rows, size)
				})
			}
		})
	}
}

// The same for bold and italic text, which the base template uses in headings.
// Its glyphs are up to 0.038em taller than regular ones, so the edges of a family
// are the maximum over its four variants (doc 04, D-18).
func TestNoOverlapAtZeroGapBoldItalic(t *testing.T) {
	for _, font := range []fontCase{libertinus, notoSerif, dejaVuMono} {
		t.Run(font.family, func(t *testing.T) {
			typstBin(t)
			paths := font.paths(t)
			for _, size := range zeroGapSizes {
				t.Run(fmt.Sprintf("%gpt", size), func(t *testing.T) {
					t.Parallel()
					cfg := styled(t, plainStyles(font.family, size, map[string]props{
						"h1": {"bold": "true"}, "h2": {"italic": "true"}, "h3": {"bold": "true", "italic": "true"},
					}))
					chain := allPairs(4)
					out, body := emittedChain(t, cfg, chain)
					rows := distances(t, out, body, len(chain), size, paths)
					at0ptGap(t, "regular, bold, italic, bold italic", chain, rows, size)
					// In all three fonts regular text reaches the bottom edge and
					// bold italic text the top edge, so this pair must touch:
					// larger edges or hidden space would pass the check above.
					for i, d := range rows {
						if chain[i] == 0 && chain[i+1] == 3 && d > 2 {
							t.Errorf("regular and bold italic text are %.2fpt apart, want 0pt", float64(d)*size/rowsPerEm)
						}
					}
				})
			}
		})
	}
}

// The check finds the overlap that the default text edges of Typst give (backlog
// 039), and that of bold italic text with the edges of regular text, so the tests
// above can fail.
func TestOverlapIsDetected(t *testing.T) {
	const size, n = 11, 4
	for _, tc := range []struct {
		name, edges string
		overlap     bool
	}{
		{"default edges", "", true},
		{"edges of regular text", `weight: "bold", style: "italic", top-edge: 0.82em, bottom-edge: -0.238em, `, true},
		{"edges of the family", `weight: "bold", style: "italic", top-edge: 0.858em, bottom-edge: -0.238em, `, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var body string
			for i := 0; i < n; i++ {
				body += fmt.Sprintf("#block(spacing: 0pt, text(font: \"Libertinus Serif\", size: %dpt, %s%s))\n",
					size, tc.edges, []string{"even", "odd"}[i%2])
			}
			out := emitBlocks(t, resolved(t, config.Layer{}))
			for i, d := range distances(t, out, body, n, size, nil) {
				if got := d < -tolerance; got != tc.overlap {
					t.Errorf("blocks %d and %d: distance %d rows, overlap = %t, want %t", i+1, i+2, d, got, tc.overlap)
				}
			}
		})
	}
}

// Acceptance: at the default configuration no two adjacent blocks touch or
// overlap: there is at least one empty row between the ink of any two.
func TestDefaultConfigurationHasClearance(t *testing.T) {
	for _, tc := range []struct {
		font   fontCase
		styles string
	}{
		{notoSerif, "{}\n"}, // the base template as it is
		{libertinus, "styles: { body: { font: { family: Libertinus Serif } } }\n"},
	} {
		t.Run(tc.font.family, func(t *testing.T) {
			typstBin(t)
			paths := tc.font.paths(t)
			chain := allPairs(7) // body and h1 to h6
			out, body := emittedChain(t, styled(t, tc.styles), chain)
			// 16pt is the largest size, so every line fits on the page.
			for i, d := range distances(t, out, body, len(chain), 16, paths) {
				if d < 1 {
					t.Errorf("block %d (style %d) and the next one (style %d) touch or overlap: %d rows apart",
						i+1, chain[i], chain[i+1], d)
				}
			}
		})
	}
}
