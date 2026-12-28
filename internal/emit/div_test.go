package emit

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 028: fenced divs and title pages in body.typ (D-54; doc 04, Spacing
// model; doc 08, INV-BE-3 and Generated files). What is printed, and where, is tested
// in internal/cli/titlepage_test.go and divs_test.go.

// divGapStyles adds the styles of the divs to gapStyles, with other values for each.
const divGapStyles = gapStyles + `  note: { based_on: body, spacing: { before_same: 10pt, before_other: 30pt, after_same: 20pt, after_other: 40pt } }
  outer: { based_on: body, spacing: { before_same: 100pt, before_other: 300pt, after_same: 200pt, after_other: 400pt } }
  list_item: { spacing: { before_same: 1000pt, before_other: 3000pt, after_same: 2000pt, after_other: 4000pt } }
`

// A paragraph has the style of the class of the innermost div, also a later one of a
// list item. The first one of an item, and a heading, keep their own style (doc 04,
// Markdown element to style).
func TestDivParagraphStyle(t *testing.T) {
	const src = "alfa\n\n::: {.abstract}\nbravo\n\n::: {.note}\ncharlie\n:::\n\ndelta\n\n- echo\n\n  foxtrot\n\n  - golf\n\n    hotel\n\n" +
		"    ::: {.note}\n    india\n    :::\n\n# juliett {-}\n\nkilo\n:::\n\nlima\n\n- mike\n\n  november\n\n::: {.titlepage}\noscar\n:::\n\npapa\n"
	body := generated(t, emitList(t, elementsConfig(t, divGapStyles), src), "body.typ")
	for _, want := range []struct{ word, call string }{
		{"alfa", `#pm-p("body"`}, {"bravo", `#pm-p("abstract"`}, {"charlie", `#pm-p("note"`}, {"delta", `#pm-p("abstract"`},
		{"echo", `#pm-item(`}, {"foxtrot", `#pm-p("abstract"`}, {"golf", `#pm-item(`}, {"hotel", `#pm-p("abstract"`}, {"india", `#pm-p("note"`},
		{"juliett", `#pm-heading(1`}, {"kilo", `#pm-p("abstract"`},
		{"lima", `#pm-p("body"`}, {"mike", `#pm-item(`}, {"november", `#pm-p("body"`}, {"oscar", `#pm-p("titlepage"`}, {"papa", `#pm-p("body"`},
	} {
		if !regexp.MustCompile(`(?m)` + regexp.QuoteMeta(want.call) + `.*\[` + want.word + `\]`).MatchString(body) {
			t.Errorf("%s is not in a call %s:\n%s", want.word, want.call, body)
		}
	}
	for call, want := range map[string]int{`#pm-box("abstract"`: 1, `#pm-box("note"`: 2, "#pm-box(": 3, "#pm-titlepage()": 1} {
		if n := strings.Count(body, call); n != want {
			t.Errorf("%d calls %s, want %d", n, call, want)
		}
	}
}

// For its neighbours a div is one block of its class; inside is a flow of its own,
// with no gap at its start and end. An empty div, or one with only empty divs, prints
// nothing, so the blocks around it are neighbours.
func TestINV_BE_3_Divs(t *testing.T) {
	const empty = "::: {.note}\n:::\n\n::: {.outer}\n::: {.note}\n:::\n\n::: {.note}\n:::\n:::\n\n"
	const src = empty + "alfa\n\n::: {.note}\nbravo\n\ncharlie\n:::\n\ndelta\n\n" + // paragraphs in a div
		"::: {.note}\necho\n:::\n\n::: {.note}\nfoxtrot\n:::\n\n" + // two divs of one class
		"::: {.outer}\n::: {.note}\ngolf\n:::\n\nhotel\n:::\n\nindia\n\n" + // a nested div
		empty + "juliett\n\n" +
		"::: {.note}\n- kilo\n\n  lima\n- mike\n\n# november {-}\n\n" + empty + "oscar\n:::\n\npapa\n\n" + // a list and a heading in a div
		"- quebec\n\n  ::: {.note}\n  romeo\n  :::\n\n  sierra\n\n" + // a div in an item
		empty
	body := generated(t, emitList(t, elementsConfig(t, divGapStyles), src), "body.typ")
	checkGaps(t, body, []string{
		"[alfa]", "[bravo]", "[charlie]", "[delta]", "[echo]", "[foxtrot]", "[golf]", "[hotel]", "[india]", "[juliett]",
		"[kilo]", "[lima]", "[mike]", "[november]", "[oscar]", "[papa]", "[quebec]", "[romeo]", "[sierra]",
	}, []float64{
		4 + 30, 20 + 10, 40 + 3, 4 + 30, 20 + 10, 40 + 300, 40 + 300, 400 + 3, 2 + 1,
		4 + 30, 4000 + 30, 40 + 3000, 4000 + 18, 9 + 30, 40 + 3, 4 + 3000, 4000 + 30, 40 + 3,
	})
}

// Acceptance: the gap after {toc} is that of the last entry (INV-BE-3), also when its
// heading is inside a container (D-54: it has an entry like any other heading).
func TestLastTOCStyleInContainers(t *testing.T) {
	styles := divGapStyles + `  toc_title: { spacing: { after_other: 5pt } }
  toc_1: { spacing: { after_other: 11pt } }
  toc_2: { spacing: { after_other: 13pt } }
  toc_3: { spacing: { after_other: 17pt } }
`
	const toc = "{toc}\n\nlast\n\n"
	for _, tc := range []struct {
		name, src string
		want      float64 // after {toc}
	}{
		{"list item", toc + "# x\n\n- a\n\n  ## x\n", 13 + 3},
		{"div", toc + "# x\n\n::: {.note}\n## x\n:::\n", 13 + 3},
		{"div, not the last heading", toc + "# x\n\n::: {.note}\n## x\n:::\n\n### x\n", 17 + 3},
		{"only heading, unnumbered", toc + "::: {.note}\n### x {-}\n:::\n", 17 + 3},
		{"too deep in the div", toc + "# x\n\n::: {.note}\n#### x {-}\n:::\n", 11 + 3},
		{"nested containers", toc + "# x\n\n::: {.outer}\n- a\n\n  ::: {.note}\n  ## x\n  :::\n:::\n", 13 + 3},
		{"title page", toc + "# x\n\n::: {.titlepage}\n## x\n:::\n", 13 + 3},
		{"quote", toc + "# x\n\n> ## x\n", 13 + 3},
		{"{toc} in a quote", "> {toc}\n>\n> last\n>\n> ## x {-}\n", 13 + 6},
		{"{toc} in a div too", "::: {.note}\n{toc}\n\nlast\n\n## x {-}\n:::\n", 13 + 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := generated(t, emitList(t, elementsConfig(t, styles), tc.src), "body.typ")
			_, after, ok := strings.Cut(body, "#pm-toc()")
			between, _, last := strings.Cut(after, "[last]")
			if !ok || !last {
				t.Fatalf("body.typ has no #pm-toc() before the text:\n%s", body)
			}
			checkGaps(t, "#pm-toc()"+between+"[last]", []string{"#pm-toc()", "[last]"}, []float64{tc.want})
		})
	}
}

// The first and the last line of the call of a div map to its opening fence, and the
// blocks in it to their own lines. The line of a gap stands alone, without an entry.
func TestINV_BE_7_Divs(t *testing.T) {
	out := emitList(t, elementsConfig(t, divGapStyles),
		"alfa\n\n::: {.outer}\nbravo\n\n- charlie\n\n  ::: {.note}\n  delta\n\n  echo\n  :::\n:::\n\nfoxtrot\n\n::: {.titlepage}\n# golf\n\nhotel\n:::\n")
	// The gaps: 2 around the first div, 2 in it, 1 in the nested one, 1 in the title
	// page. There is none next to a title page, which has pages of its own; a weak one
	// there would do nothing (doc 04, INV-STY-5), so it is not counted as wrong.
	checkContainerLines(t, out,
		map[string]int{"alfa": 1, "bravo": 4, "charlie": 6, "delta": 9, "echo": 11, "foxtrot": 15, "golf": 18, "hotel": 20},
		[]fenceLine{{`#pm-box("outer"`, 3}, {`#pm-box("note"`, 8}, {"#pm-titlepage(", 17}}, 6)
}

// fenceLine is the start of the call of a container and its source line.
type fenceLine struct {
	call string
	line int
}

// checkContainerLines checks the source map of a document with containers, which are
// opened in the order of fences: the lines with the words, the first and the last line of
// every container, and at least minGaps lines with a gap, which have no position.
func checkContainerLines(t *testing.T, out *Output, words map[string]int, fences []fenceLine, minGaps int) {
	t.Helper()
	lookup := func(n int, what string, want int) {
		t.Helper()
		if pos, ok := out.SourceMap.Lookup(n); !ok || pos.File != "main.md" || pos.Line != want {
			t.Errorf("line %d of body.typ (%s) maps to %v, %t; want main.md:%d", n, what, pos, ok, want)
		}
	}
	seen, opened, closed, gaps := map[string]bool{}, 0, 0, 0
	var open []int // the source lines of the containers that are not closed yet
	body := generated(t, out, "body.typ")
	for i, line := range strings.Split(body, "\n") {
		for word, source := range words {
			if regexp.MustCompile(`\b` + word + `\b`).MatchString(line) {
				seen[word] = true
				lookup(i+1, word, source)
			}
		}
		if opened < len(fences) && strings.Contains(line, fences[opened].call) {
			f := fences[opened]
			opened++
			open = append(open, f.line)
			lookup(i+1, f.call, f.line)
		}
		switch trimmed := strings.TrimSpace(line); {
		case strings.HasPrefix(trimmed, "]") && len(open) > 0:
			closed++
			lookup(i+1, "end of a container", open[len(open)-1])
			open = open[:len(open)-1]
		case anyV.MatchString(line):
			gaps++
			if !regexp.MustCompile(`^#` + weakV.String() + `$`).MatchString(trimmed) {
				t.Errorf("line %d of body.typ, %q, has more than the gap", i+1, line)
			}
			if pos, ok := out.SourceMap.Lookup(i + 1); ok {
				t.Errorf("line %d of body.typ, %q, maps to %v, want no position", i+1, line, pos)
			}
		}
	}
	if n := len(fences); len(seen) != len(words) || opened != n || closed != n || gaps < minGaps {
		t.Errorf("%d words, %d containers opened, %d closed, %d gaps; want %d, %d, %d and at least %d:\n%s",
			len(seen), opened, closed, gaps, len(words), n, n, minGaps, body)
	}
}

// The calls for divs and title pages, also under a heading and in a list item. The
// golden file is written with -update when the feature exists; review it then.
func TestGoldenDivs(t *testing.T) {
	const src = "::: {.titlepage}\n# Alfa\n\nBravo *b* #x\n:::\n\n" +
		"## Charlie\n\n::: {.abstract}\nDelta\n\n- echo\n\n  foxtrot\n\n### Golf\n\nHotel\n:::\n\nIndia\n\n::: {.note}\n:::\n\nJuliett\n\n" +
		"1) ::: {.note}\n   Kilo\n\n   ::: {.abstract}\n   Lima\n   :::\n   :::\n\n   ::: {.note}\n   Mike\n   :::\n\n" +
		"{pagebreak}\n\n::: {.titlepage}\nNovember\n:::\n\n{pages format=roman start=1}\n\nOscar\n\n::: {.titlepage}\nPapa\n:::\n"
	out := emitContentFile(t, elementsConfig(t, divGapStyles), "main.md", src)
	goldenFile(t, filepath.Join("..", "..", "testdata", "golden", "emit", "divs", "body.typ"), generated(t, out, "body.typ"))
}

func loadLayout(t *testing.T, layoutYML string) *config.Layout {
	t.Helper()
	path := filepath.Join(t.TempDir(), "layout.yml")
	if err := os.WriteFile(path, []byte(layoutYML), 0o644); err != nil {
		t.Fatal(err)
	}
	layout, err := config.LoadLayout(path)
	if err != nil {
		t.Fatal(err)
	}
	return layout
}

// layout.titlepage.counts reaches the library through resolved.typ, the only source of
// configuration (doc 08, Generated files).
func TestTitlePageCountsInResolved(t *testing.T) {
	files := map[bool]string{}
	for _, counts := range []bool{false, true} {
		layout := "layout: { titlepage: { counts: " + map[bool]string{false: "false", true: "true"}[counts] + " } }\n"
		cfg := resolved(t, config.Layer{Layout: loadLayout(t, layout)})
		files[counts] = generated(t, emitList(t, cfg, "alfa\n"), "resolved.typ")
	}
	if files[false] == files[true] {
		t.Error("resolved.typ does not depend on layout.titlepage.counts")
	}
}
