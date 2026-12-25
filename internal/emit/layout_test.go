package emit

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 029: page layouts, columns and the lists of figures and tables in
// body.typ. What is printed, and where, is tested in internal/cli (layouts_test.go,
// columns_test.go and lof_test.go).

// layoutConfig is elementsConfig with a layout.yml.
func layoutConfig(t *testing.T, stylesYML, layoutYML string) *config.Resolved {
	t.Helper()
	layer := config.Layer{PGM: &config.PGM{Language: ptr("en")}, Layout: loadLayout(t, layoutYML)}
	if stylesYML != "" {
		layer.Styles = loadStyles(t, stylesYML)
	}
	return resolved(t, layer)
}

// .columns has no style: its paragraphs have the style of the div around it, or body,
// also when there is a user style named columns (doc 04, Markdown element to style).
func TestColumnsParagraphStyle(t *testing.T) {
	const styles = "styles:\n  columns: { based_on: body, italic: true }\n  note: { based_on: body }\n"
	const src = "::: {.columns n=2}\nalfa\n\n::: {.note}\nbravo\n:::\n\ncharlie\n:::\n\n" +
		"::: {.note}\n::: {.columns n=2}\ndelta\n\n{colbreak}\n\necho\n:::\n\nfoxtrot\n:::\n\ngolf\n"
	body := generated(t, emitList(t, elementsConfig(t, styles), src), "body.typ")
	for word, style := range map[string]string{
		"alfa": "body", "bravo": "note", "charlie": "body", "delta": "note", "echo": "note", "foxtrot": "note", "golf": "body",
	} {
		if !regexp.MustCompile(`#pm-p\("` + style + `".*\[` + word + `\]`).MatchString(body) {
			t.Errorf("%s is not a paragraph of style %s:\n%s", word, style, body)
		}
	}
	if strings.Contains(body, `"columns"`) {
		t.Errorf("body.typ uses the style columns:\n%s", body)
	}
}

// An empty .columns div prints nothing: the blocks around it are neighbours (doc 04,
// Spacing model).
func TestEmptyColumns(t *testing.T) {
	const empty = "::: {.columns n=2}\n::: {.abstract}\n:::\n:::\n\n"
	cfg := elementsConfig(t, "")
	want := generated(t, emitList(t, cfg, "alfa\n\nbravo\n"), "body.typ")
	if got := generated(t, emitList(t, cfg, empty+"alfa\n\n"+empty+"bravo\n\n"+empty), "body.typ"); got != want {
		t.Errorf("body.typ with empty columns:\n%s\nwant:\n%s", got, want)
	}
}

// A .columns div without blocks prints nothing, not even its {colbreak}, which would end
// the page (D-55).
func TestColumnsWithoutBlocks(t *testing.T) {
	const only = "::: {.columns n=2}\n{colbreak}\n\n::: {.abstract}\n:::\n\n{colbreak}\n:::\n\n"
	cfg := elementsConfig(t, "")
	want := generated(t, emitList(t, cfg, "alfa\n\nbravo\n"), "body.typ")
	if got := generated(t, emitList(t, cfg, only+"alfa\n\n"+only+"bravo\n\n"+only), "body.typ"); got != want {
		t.Errorf("body.typ with columns without blocks:\n%s\nwant:\n%s", got, want)
	}
}

// The gaps around a .columns div: it has the style of its first block for the block before
// it, and that of its last one in source order for the block after it. Inside there is one
// gap per boundary, none at the start and none directly after {colbreak} (doc 04, Spacing
// model; D-55). How they are printed is in TestIntegrationColumnsSpacing in internal/cli.
func TestINV_BE_3_Columns(t *testing.T) {
	columns := func(s string) string { return "::: {.columns n=2}\n" + s + "\n:::\n\n" }
	note := func(s string) string { return "::: {.note}\n" + s + "\n:::\n\n" }
	const cb = "\n\n{colbreak}\n\n"
	const none = -1 // no gap
	const same = 2 + 1
	words := []string{"[alfa]", "[bravo]", "[charlie]", "[delta]", "[echo]"}
	for _, tc := range []struct {
		name, src string
		want      []float64 // between the words
	}{
		{"paragraphs", "alfa\n\n" + columns("bravo\n\ncharlie") + "delta\n", []float64{same, same, same}},
		{"heading and list", "alfa\n\n" + columns("# bravo {-}\n\ncharlie\n\n- delta") + "echo\n", []float64{4 + 18, 9 + 3, 4 + 3000, 4000 + 3}},
		{"divs", "alfa\n\n" + columns(note("bravo")+note("charlie")) + "delta\n", []float64{4 + 30, 20 + 10, 40 + 3}},
		{"{colbreak}", "alfa\n\n" + columns("bravo"+cb+note("charlie")) + "delta\n", []float64{same, none, 40 + 3}},
		{"{colbreak} at the end", "alfa\n\n" + columns(note("bravo")+cb) + "charlie\n", []float64{4 + 30, 40 + 3}},
		{"{colbreak} at the start", "alfa\n\n" + columns(cb+note("bravo")) + "charlie\n", []float64{4 + 30, 40 + 3}},
		{"empty div first and last", "alfa\n\n" + columns("::: {.note}\n:::\n\nbravo\n\n::: {.note}\n:::") + "charlie\n", []float64{same, same}},
		{"next to each other", columns("alfa\n\n"+note("bravo")) + columns("# charlie {-}\n\ndelta"), []float64{4 + 30, 40 + 18, 9 + 3}},
		{"in each other", "alfa\n\n" + columns(columns(note("bravo"))+columns("# charlie {-}")) + "delta\n",
			[]float64{4 + 30, 40 + 18, 9 + 3}},
		{"in a div", "alfa\n\n" + note(columns("bravo"+cb+"charlie")+"delta") + "echo\n", []float64{4 + 30, none, 20 + 10, 40 + 3}},
		{"a style named columns", "alfa\n\n" + columns("bravo") + "charlie\n", []float64{same, same}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			styles := divGapStyles + "  columns: { based_on: body, spacing: { before_other: 50pt, after_other: 60pt } }\n"
			rest := generated(t, emitList(t, elementsConfig(t, styles), tc.src), "body.typ")
			for i := 0; i <= len(tc.want)+1; i++ {
				between := rest
				if i <= len(tc.want) {
					var ok bool
					if between, rest, ok = strings.Cut(rest, words[i]); !ok {
						t.Fatalf("%s is missing or out of order", words[i])
					}
				}
				want := []string{}
				if i > 0 && i <= len(tc.want) && tc.want[i-1] != none {
					want = append(want, strconv.FormatFloat(tc.want[i-1], 'g', -1, 64))
				}
				got := []string{}
				for _, m := range weakV.FindAllStringSubmatch(between, -1) {
					got = append(got, m[1])
				}
				if len(anyV.FindAllString(between, -1)) != len(got) || !slices.Equal(got, want) {
					t.Errorf("before word %d the gaps are %v, want %v, in\n%s", i+1, got, want, between)
				}
			}
		})
	}
}

// Footnotes in captions are not repeated in the lists, so their numbers do not shift
// (doc 06; D-22). The emitter cannot write footnotes before task 031, so they are put
// into the emitted caption here.
func TestListsKeepFootnoteNumbers(t *testing.T) {
	const src = "{lof}\n\n{lot}\n\nalfa\n\n![bravo](a.png)\n\n| h |\n|---|\n\n: charlie\n\ndelta\n"
	out := emitList(t, elementsConfig(t, ""), src)
	body := generated(t, out, "body.typ")
	// An emitted copy of a caption for the list, if there is one, stays as it is.
	for _, text := range []struct{ word, before string }{
		{"alfa", `#pm-p("body")`}, {"bravo", "caption: "}, {"charlie", "caption: "}, {"delta", `#pm-p("body")`},
	} {
		old := text.before + "[" + text.word + "]"
		if n := strings.Count(body, old); n != 1 {
			t.Fatalf("body.typ has %s %d times, want once:\n%s", old, n, body)
		}
		body = strings.Replace(body, old, text.before+"["+text.word+"#footnote[note "+text.word+"]]", 1)
	}
	// A rectangle replaces the image, because there is no file.
	body = regexp.MustCompile(`image\([^)]*\)`).ReplaceAllString(body, "rect(width: 20pt, height: 10pt)")
	compile(t, typstBin(t), out, map[string]string{"body.typ": body + `
#context {
  let notes = query(footnote)
  assert.eq(notes.map(n => n.body), ([note alfa], [note bravo], [note charlie], [note delta]))
  assert.eq(notes.map(n => counter(footnote).at(n.location()).first()), (1, 2, 3, 4))
}
`})
}

// The calls for page layouts, columns and lists. The golden file is written with -update
// when the feature exists; review it then.
func TestGoldenLayouts(t *testing.T) {
	const src = "{lof}\n\n{lot}\n\nAlfa\n\n{layout wide}\n\nBravo\n\n{colbreak}\n\nCharlie\n\n{layout default}\n\n" +
		"## Delta\n\nEcho\n\n::: {.columns n=3}\nFoxtrot\n\n{colbreak}\n\nGolf\n:::\n\nHotel\n\n" +
		"::: {.titlepage}\nIndia\n:::\n\n{layout wide}\n\n{pages format=roman start=1}\n\nJuliett\n"
	cfg := layoutConfig(t, "", "layout: { page_layouts: { wide: { columns: 2, page: { width: 297mm, height: 210mm } } } }\n")
	out := emitContentFile(t, cfg, "main.md", src)
	goldenFile(t, filepath.Join("..", "..", "testdata", "golden", "emit", "layouts", "body.typ"), generated(t, out, "body.typ"))
}
