package emit

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for task 069: heading numbers off and headings that start a page, in body.typ (doc 08,
// Emission rules; D-75, D-76), and footnotes next to a page start. What is printed is tested in
// internal/cli/heading_settings_test.go.

// headingNote is a style for the fenced divs of the sources.
const headingNote = "styles:\n  note: { based_on: body }\n"

// emittedFor returns a generated file for a source with this layout.yml.
func emittedFor(t *testing.T, name, layoutYML, src string) string {
	t.Helper()
	return generated(t, emitList(t, layoutConfig(t, headingNote, layoutYML), src), name)
}

// TestINV_NUM_1_NumbersOff: with numbers off every heading outside the appendix is emitted
// exactly as with {-}, in every container, and the headings in the appendix as with numbers on.
// In the source, @ is the place of {-}.
func TestINV_NUM_1_NumbersOff(t *testing.T) {
	const src = "# Alfa@\n\n## Bravo@\n\nx\n\n###### Charlie@\n\n- # Delta@\n\n> ## Echo@\n\n::: {.note}\n### Foxtrot@\n:::\n\n" +
		"::: {.columns n=2}\n# Golf@\n:::\n\n::: {.titlepage}\n# Hotel@\n:::\n\n" +
		"{appendix}\n\n# India\n\n## Juliett\n\n### Kilo {-}\n\n> ## Lima\n\n# Mike\n"
	const main, appendix = 8, 5
	const off = "numbering: { heading: { enabled: false } }\n"
	plain, marked := strings.ReplaceAll(src, "@", ""), strings.ReplaceAll(src, "@", " {-}")
	want := emittedFor(t, "body.typ", "", marked)
	if n, m := strings.Count(want, "#pm-heading("), strings.Count(want, "numbered: false"); n != main+appendix || m != main+1 {
		t.Fatalf("%d headings and %d of them without a number; the test needs %d and %d", n, m, main+appendix, main+1)
	}
	for name, src := range map[string]string{"without {-}": plain, "with {-}": marked} {
		t.Run(name, func(t *testing.T) {
			if got := emittedFor(t, "body.typ", off, src); got != want {
				t.Errorf("body.typ:\n%s\nwant that of {-}:\n%s", got, want)
			}
		})
	}

	t.Run("appendix in the next file", func(t *testing.T) {
		c, err := md.ParseFiles([]md.File{{Name: "a.md", Src: []byte("# Alfa\n\n{appendix}\n")}, {Name: "b.md", Src: []byte("# Bravo\n\n## Charlie\n")}})
		if err != nil {
			t.Fatal(err)
		}
		cfg := layoutConfig(t, "", off)
		res, err := resolve.Check(c.Doc, c.Labels, nil, cfg, resolve.Options{})
		if err != nil {
			t.Fatal(err)
		}
		body := generated(t, emitDoc(t, c.Doc, cfg, res), "body.typ")
		for _, want := range []string{"#pm-heading(1, numbered: false)[Alfa]", "#pm-heading(1)[Bravo]", "#pm-heading(2)[Charlie]"} {
			if !strings.Contains(body, want) {
				t.Errorf("body.typ does not contain %s:\n%s", want, body)
			}
		}
	})
}

// Go applies both settings when it writes the headings: resolved.typ does not depend on them,
// so the patterns of levels are still there for the appendix (doc 08).
func TestHeadingSettingsNotInResolved(t *testing.T) {
	const src = "# Alfa\n\n# Bravo\n"
	want := emittedFor(t, "resolved.typ", "", src)
	for _, layout := range []string{"numbering: { heading: { enabled: false } }\n", "layout: { page_start_levels: [1, 2] }\n"} {
		if got := emittedFor(t, "resolved.typ", layout, src); got != want {
			t.Errorf("resolved.typ depends on %s", layout)
		}
	}
}

// TestINV_PAGE_8_Emit: a heading that starts a page is emitted as if {pagebreak} stood before
// it, so the break takes the place of the gap, and only when the page is not empty. In the
// source, @ is the place of every expected break; no other heading has one.
func TestINV_PAGE_8_Emit(t *testing.T) {
	const two, single = "  columns: 2\n", "  page_layouts:\n    two: { columns: 2 }\n    wide: { page: { width: 300mm } }\n"
	const raw = "```{=typst}\n```\n\n"
	for _, tc := range []struct {
		name, levels, layout, src string
	}{
		{"chosen level", "[1]", "", "alfa\n\n@# bravo\n\ncharlie\n\n## delta\n\n### echo\n\n@# foxtrot\n\n- golf\n\n@# hotel\n"},
		{"deeper level only", "[2]", "", "# alfa\n\n@## bravo\n\n### charlie\n\n# delta\n\n@## echo\n"},
		{"two in a row", "[2, 1]", "", "# alfa\n\n@## bravo\n\n@## charlie\n\n@# delta\n\ngolf\n"},
		{"level 6, unnumbered", "[6]", "", "##### alfa {-}\n\n@###### bravo {-}\n"},
		{"in the appendix", "[1]", "", "# alfa\n\n{appendix}\n\n@# bravo\n\n@# charlie {-}\n\n## delta\n"},
		{"after every kind of block", "[1]", "", "{toc}\n\n@# a\n\n$$ x $$\n\n@# b\n\n![c](c.png)\n\n@# d\n\n```\ncode\n```\n\n@# e\n\n" +
			"> quote\n\n@# f\n\n::: {.note}\nnote\n:::\n\n@# g\n\n::: {.columns n=2}\ncolumns\n:::\n\n@# h\n\n| t |\n|---|\n\n@# i\n"},

		{"start of the document", "[1]", "", "# alfa\n"},
		{"after blocks that print nothing", "[1]", "", "{appendix}\n\n::: {.note}\n:::\n\n> ::: {.note}\n> :::\n\n# alfa\n"},
		{"after {pagebreak}", "[1]", "", "alfa\n\n{pagebreak}\n\n# bravo\n\n{pagebreak}\n\n{pagebreak}\n\n# charlie\n\n{pagebreak}\n\n{appendix}\n\n# delta\n"},
		{"after {pages}", "[1]", "", "alfa\n\n{pages format=roman start=1}\n\n# bravo\n"},
		{"after {layout}", "[1]", single, "alfa\n\n{layout wide}\n\n# bravo\n\n{layout default}\n\n{pages format=roman start=1}\n\n# charlie\n"},
		{"after a title page", "[1]", "", "::: {.titlepage}\nalfa\n:::\n\n# bravo\n\n::: {.titlepage}\ncharlie\n:::\n\n{pagebreak}\n\n# delta\n"},
		{"after a raw block that prints nothing", "[1]", "", raw + "@# alfa\n\n{pagebreak}\n\n" + raw + "@# bravo\n"},

		{"in containers", "[1, 2]", "", "alfa\n\n::: {.note}\n# bravo\n\ncharlie\n\n## delta\n\n> # echo\n:::\n\n> # foxtrot\n>\n> golf\n\n" +
			"- # hotel\n\n- india\n\n  # juliett\n\n::: {.columns n=2}\n# kilo\n\n## lima\n:::\n\n@# mike\n"},
		{"in a title page", "[1]", "", "alfa\n\n::: {.titlepage}\nbravo\n\n# charlie\n:::\n\n# delta\n"},
		{"columns of the document", "[1]", two, "alfa\n\n# bravo\n\n# charlie\n\n{colbreak}\n\n# delta\n"},
		{"columns of a page layout", "[1]", single, "alfa\n\n@# bravo\n\n{layout two}\n\n# charlie\n\ndelta\n\n# echo\n\n" +
			"{layout wide}\n\n# foxtrot\n\n@# golf\n\n{layout two}\n\nhotel\n\n{layout default}\n\nindia\n\n@# juliett\n"},
		{"page layout with one column in a document with two", "[1]", two + "  page_layouts:\n    one: { columns: 1 }\n",
			"alfa\n\n# bravo\n\n{layout one}\n\ncharlie\n\n@# delta\n\n{layout default}\n\necho\n\n# foxtrot\n"},
		{"title page in a document with two columns", "[1]", two, "::: {.titlepage}\nalfa\n:::\n\n# bravo\n\n# charlie\n"},

		{"empty list", "[]", "", "alfa\n\n# bravo\n\n## charlie\n"},
		{"level without a heading", "[3]", "", "alfa\n\n# bravo\n\n## charlie\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			layout := "numbering: { heading: { levels: [\"{n}\", \"{n}\", \"{n}\"] } }\nlayout:\n" + tc.layout
			want := emittedFor(t, "body.typ", layout+"  toc: { depth: 3 }\n", strings.ReplaceAll(tc.src, "@", "{pagebreak}\n\n"))
			got := emittedFor(t, "body.typ", layout+"  page_start_levels: "+tc.levels+"\n", strings.ReplaceAll(tc.src, "@", ""))
			if got != want {
				t.Errorf("body.typ:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// The break has no entry in the source map, and the heading after it keeps its own (doc 08,
// INV-BE-7).
func TestPageStartSourceMap(t *testing.T) {
	out := emitList(t, layoutConfig(t, "", "layout: { page_start_levels: [1] }\n"), "alfa\n\n# bravo\n\ncharlie\n\n# delta\n")
	want := map[string]int{"[alfa]": 1, "[bravo]": 3, "[charlie]": 5, "[delta]": 7}
	breaks := 0
	for i, line := range strings.Split(generated(t, out, "body.typ"), "\n") {
		pos, ok := out.SourceMap.Lookup(i + 1)
		if line == "#pagebreak()" {
			breaks++
			if ok {
				t.Errorf("line %d, the page break, maps to line %d", i+1, pos.Line)
			}
		}
		for text, source := range want {
			if strings.HasPrefix(line, "#pm-") && strings.HasSuffix(line, text) && (!ok || pos.Line != source) {
				t.Errorf("line %d, %q, maps to line %d, want %d", i+1, line, pos.Line, source)
			}
		}
	}
	if breaks != 2 {
		t.Errorf("%d page breaks, want 2", breaks)
	}
}

// fillHeight is the height of the filler of copy i of n in startSweep.
func fillHeight(i, n int) float64 { return areaHeight - 80 + float64(i)*80/float64(n-1) }

// startSweep writes n copies of block after a filler that grows from copy to copy, so that the
// end of the filler comes near the end of the page and past it. In block, MkI is the start of
// a mark of the copy, and NOTE is a mark MkIm with a note. The text before the block ends with
// the mark MkIe, and the note goes from MkIn to MkIo.
func startSweep(block string, n, noteWords int) string {
	var src strings.Builder
	for i := range n {
		text := fmt.Sprintf("Fill%.2f\n\nMkIe x\n\n", fillHeight(i, n)) + block + "\n\n[^nI]: MkIn " + words(i, noteWords) + " MkIo\n\n{pagebreak}\n\n"
		text = strings.ReplaceAll(text, "NOTE", "MkIm[^nI]")
		text = strings.ReplaceAll(text, "MkI", fmt.Sprintf("Mk%d", i))
		src.WriteString(strings.ReplaceAll(text, "[^nI]", fmt.Sprintf("[^n%d]", i)))
	}
	return src.String()
}

// Acceptance: a heading that starts a page and has a footnote keeps the note on its page. This
// holds wherever the text before it ends, and also when a heading with a note stands directly
// before the page start, where the space that the library reserves for the note (doc 08, How
// blocks are drawn) is followed by the break. No page is blank.
func TestPageStartWithFootnote(t *testing.T) {
	const copies = 41 // 2pt apart
	for _, tc := range []struct {
		name, levels, block string
		starts              []string // marks that are first on a page, in order
		last                string   // mark of the last text of a copy, on the page of the last start
	}{
		{"note in the heading", "[1]", "# MkIa x NOTE {-}\n\nMkIz x", []string{"a"}, "z"},
		{"nothing after the heading", "[1]", "# MkIa x NOTE {-}", []string{"a"}, "m"},
		{"two in a row, note in the first", "[1]", "# MkIa x NOTE {-}\n\n# MkIb x {-}\n\nMkIz x", []string{"a", "b"}, "z"},
		{"two in a row, note in the second", "[1]", "# MkIa x {-}\n\n# MkIb x NOTE {-}\n\nMkIz x", []string{"a", "b"}, "z"},
		{"note in the heading of another level before it", "[1]", "## MkIh x NOTE {-}\n\n# MkIa x {-}\n\nMkIz x", []string{"a"}, "z"},
		{"heading with a note in a list item before it", "[1]", "- MkIk x\n\n  ## MkIh x NOTE {-}\n\n# MkIa x {-}\n\nMkIz x", []string{"a"}, "z"},
	} {
		for _, noteWords := range noteLengths {
			t.Run(fmt.Sprintf("%s, %d words", tc.name, noteWords), func(t *testing.T) {
				t.Parallel()
				cfg := layoutConfig(t, placeStyles, placeLayout+"  page_start_levels: "+tc.levels+"\n")
				places := placesOf(t, emitList(t, cfg, startSweep(tc.block, copies, noteWords)))
				moved := false
				for i := range copies {
					one := func(mark string) place { return places.one(t, fmt.Sprint(i)+mark) }
					before := one("e").page
					if h := places[fmt.Sprint(i)+"h"]; len(h) > 0 {
						moved = moved || h[0].page > before
						before = h[0].page
					}
					for _, mark := range tc.starts {
						p := one(mark)
						if p.page != before+1 {
							t.Errorf("copy %d: Mk%s is on page %d, want the page after %d", i, mark, p.page, before)
						}
						if top := places.one(t, "0"+mark).y; math.Abs(p.y-top) > 0.05 || p.y > areaTop+30 {
							t.Errorf("copy %d: Mk%s is at y = %.1fpt, want the top of the page, at %.1fpt", i, mark, p.y, top)
						}
						before = p.page
					}
					marker, note, end, last := one("m"), one("n"), one("o"), one(tc.last)
					if note.page != marker.page || end.page != marker.page {
						t.Errorf("copy %d: the marker is on page %d, the note on pages %d to %d", i, marker.page, note.page, end.page)
					}
					if last.page != before {
						t.Errorf("copy %d: the last text is on page %d, want page %d", i, last.page, before)
					}
					// The next copy is after one {pagebreak}. Its first text is below the filler, or on
					// the page after it when it does not fit there.
					if i+1 < copies {
						next := places.one(t, fmt.Sprint(i+1)+"e").page
						if fits := fillHeight(i+1, copies) < areaHeight-30; next != before+1 && (fits || next != before+2) {
							t.Errorf("copy %d ends on page %d and the next one starts on page %d; there is a blank page", i, before, next)
						}
					}
				}
				if strings.Contains(tc.block, "MkIh") && !moved {
					t.Error("no heading with a note moves to the next page; the test needs some")
				}
			})
		}
	}
}
