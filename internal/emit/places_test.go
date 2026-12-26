package emit

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// Helpers for task 031: where Typst puts the words of a document. A source has marks, words
// of the form Mk12a, and fillers, paragraphs of the form Fill12.5. The test replaces them in
// body.typ: a mark by an element without size whose place Typst reports, and a filler by a
// block of that height in pt. So a sweep can move a block in steps smaller than a line, and
// the places do not depend on a tool that reads the PDF.

// place is a position in pt from the top left corner of a page; pages count from 1.
type place struct {
	page int
	x, y float64
}

// marks are the places of every mark in the order of printing. A mark that is printed twice
// has two.
type marks map[string][]place

var (
	markWord     = regexp.MustCompile(`\bMk([0-9]+[a-z]+)\b`)
	fillerCall   = regexp.MustCompile(`(?m)^ *#pm-p\([^\n]*\)\[Fill([0-9]+(?:\\?\.[0-9]+)?)\]$`)
	fillerWord   = regexp.MustCompile(`Fill[0-9]`)
	emittedImage = regexp.MustCompile(`image\("[^"]*"\)`)
)

const markPrelude = "#let mk(id) = box(width: 0pt, height: 0pt)[#metadata(id)<mk>]\n"

const markPlaces = `
#context [#metadata(query(<mk>).map(m => {
  let p = m.location().position()
  (m.value, p.page, p.x.pt(), p.y.pt())
}))<places>]
`

// withMarks returns body.typ with the marks and the fillers in place, and with an area of
// 60pt x 40pt for every image. An image named Mk12i.png has the mark Mk12i.
func withMarks(t *testing.T, out *Output) string {
	t.Helper()
	body := generated(t, out, "body.typ")
	body = fillerCall.ReplaceAllStringFunc(body, func(call string) string {
		height := strings.ReplaceAll(fillerCall.FindStringSubmatch(call)[1], `\`, "")
		return "#block(width: 100%, height: " + height + "pt)"
	})
	if fillerWord.MatchString(body) {
		t.Fatalf("a filler is not a paragraph of its own in body.typ:\n%s", body)
	}
	body = emittedImage.ReplaceAllStringFunc(body, func(call string) string {
		if m := markWord.FindStringSubmatch(call); m != nil {
			return `block(width: 60pt, height: 40pt, mk("` + m[1] + `"))`
		}
		return "rect(width: 60pt, height: 40pt)"
	})
	body = markWord.ReplaceAllString(body, `#mk("$1");`)
	return markPrelude + body
}

// typstSlots limits the Typst processes of placesOf, which use several threads each. The tests
// of internal/cli run at the same time, so both packages together keep to half of the cores.
var typstSlots = make(chan struct{}, max(1, runtime.NumCPU()/4))

// placesOf returns the places of all marks. It skips the test without Typst.
func placesOf(t *testing.T, out *Output) marks {
	t.Helper()
	bin := typstBin(t)
	root := writeBuild(t, out, map[string]string{
		"body.typ": withMarks(t, out), "main.typ": generated(t, out, "main.typ") + markPlaces,
	})
	cmd := exec.Command(bin, "--color", "never", "query", "--root", root, "--ignore-system-fonts",
		filepath.Join(root, "build", "main.typ"), "<places>", "--field", "value", "--one")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	typstSlots <- struct{}{}
	defer func() { <-typstSlots }()
	data, err := cmd.Output()
	if err != nil {
		t.Fatalf("Typst rejects the output: %v\n%s", err, stderr.String())
	}
	if strings.Contains(stderr.String(), "did not converge") {
		t.Errorf("the layout does not converge:\n%s", stderr.String())
	}
	var rows [][4]any
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatalf("%v in %s", err, data)
	}
	got := marks{}
	for _, r := range rows {
		id := r[0].(string)
		got[id] = append(got[id], place{int(r[1].(float64)), r[2].(float64), r[3].(float64)})
	}
	return got
}

// one returns the place of a mark that must be printed exactly once.
func (m marks) one(t *testing.T, id string) place {
	t.Helper()
	if n := len(m[id]); n != 1 {
		t.Fatalf("Mk%s is printed %d times, want once", id, n)
	}
	return m[id][0]
}

// part returns the marks of n positions from number from on, numbered from 0. Pages count from
// that of the mark id of the first of them.
func (m marks) part(t *testing.T, from, n int, id string) marks {
	t.Helper()
	first := m.one(t, fmt.Sprint(from)+id).page
	out := marks{}
	for mark, places := range m {
		digits := len(mark) - len(strings.TrimLeft(mark, "0123456789"))
		i, err := strconv.Atoi(mark[:digits])
		if err != nil {
			t.Fatal(err)
		}
		if i < from || i >= from+n {
			continue
		}
		for _, p := range places {
			p.page -= first - 1
			out[fmt.Sprint(i-from)+mark[digits:]] = append(out[fmt.Sprint(i-from)+mark[digits:]], p)
		}
	}
	return out
}

// words returns n words of different lengths that start with word number from.
func words(from, n int) string {
	pool := strings.Fields("lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod tempor incididunt ut labore et " +
		"dolore magna aliqua ut enim ad minim veniam quis nostrud exercitation ullamco laboris nisi")
	out := make([]string, n)
	for i := range out {
		out[i] = pool[(from+i)%len(pool)]
	}
	return strings.Join(out, " ")
}

const (
	// placeStyles is styles.yml with 10pt Libertinus Serif for body. Other styles can follow.
	placeStyles = "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt } }\n"
	// placeLayout is layout.yml with a page of 300pt x 400pt and without a footer. Keys of
	// `layout` can follow.
	placeLayout = "page: { width: 300pt, height: 400pt }\nmargins: { top: 40pt, bottom: 40pt, left: 40pt, right: 40pt }\n" +
		"layout:\n  footer: { center: \"\" }\n  indent_step: 14pt\n"
)

// recordPositions is the variable that makes TestPositionsWithoutNotes write its files. They
// hold what the code printed before task 031, so the flag -update does not change them: a
// moved block must not become the expected one.
const recordPositions = "PGM_RECORD_POSITIONS"

// positionSection has every kind of block that existed before task 031, except for divs. i
// changes the lengths of the texts, so that the blocks meet the end of a page in many ways.
func positionSection(i int) string {
	m := func(s string) string { return fmt.Sprintf("Mk%d%s", i, s) }
	return "# " + m("a") + " " + words(i, i%9+1) + "\n\n" +
		m("b") + " " + words(i, 37) + " " + m("c") + " " + words(2*i, i*3+1) + " " + m("d") + "\n\n" +
		"\t" + m("e") + " " + words(i+5, 20+i) + " " + m("f") + "\n\n" +
		"## " + m("g") + " " + words(i+3, i%14+1) + " " + m("h") + "\n\n" +
		m("i") + " " + words(i+7, 25) + " " + m("j") + "\n\n\t" + m("k") + " " + words(i+9, 21) + " " + m("l") + "\n\n" +
		"1) " + m("m") + " " + words(i+2, 44) + " " + m("n") + "\n2) " + m("o") + "\n\n" +
		"   " + m("p") + " " + words(i+1, 17) + " " + m("q") + "\n\n   \t" + m("r") + " " + words(i+4, 19) + " " + m("s") + "\n\n" +
		"   - " + m("t") + " " + words(i+6, 22) + " " + m("u") + "\n\n" +
		"![" + m("v") + " " + words(i, i%23+1) + " " + m("w") + "](a.png)\n\n" + m("x") + "\n\n![](a.png)\n\n" +
		"### " + m("y") + " {-}\n\n![" + m("z") + "](a.png)\n\n" +
		"| " + m("aa") + " | h |\n|---|---|\n| x | " + m("bb") + " |\n| x | " + m("cc") + " |\n\n: " + m("dd") + " " + words(i, i%17+1) + "\n\n" +
		"$$ a + b $$\n\n" + m("ee") + "\n\n- $$ c $$\n- ![" + m("ff") + "](a.png)\n\n"
}

// positionSteps has the blocks that task 031 draws in another way, at the end of a page and
// in small steps.
func positionSteps(i int) string {
	m := func(s string) string { return fmt.Sprintf("Mk%d%s", i, s) }
	return fmt.Sprintf("Fill%g\n\n", 120+4.3*float64(i)) + m("a") + " " + words(i, 60) + " " + m("b") + "\n\n# " + m("c") + "\n\n" +
		m("d") + " " + words(i, 48) + " " + m("e") + "\n\n![" + m("f") + "](a.png)\n\n- " + m("g") + " " + words(i, 52) + " " + m("h") +
		"\n\n{pagebreak}\n\n"
}

// positionColumns has the blocks of positionSection in a .columns div below some text.
func positionColumns(i int) string {
	return fmt.Sprintf("Mk%dyy %s\n\n::: {.columns n=2}\n", i, words(i, 3*i+2)) + positionSection(i) + ":::\n\n"
}

// positionTall has paragraphs that are higher than a page, or almost.
func positionTall(i int) string {
	m := func(s string) string { return fmt.Sprintf("Mk%d%s", i, s) }
	return m("a") + " " + words(i, 12*i+3) + "\n\n" + m("b") + " " + words(i, 130+9*i) + " " + m("c") + " " + words(i, 60) + " " + m("d") + "\n\n" +
		"- " + m("e") + " " + words(i, 280-7*i) + " " + m("f") + "\n\n"
}

// positionDiv has a div of the style note between paragraphs, and one in a list item.
func positionDiv(i int) string {
	m := func(s string) string { return fmt.Sprintf("Mk%d%s", i, s) }
	return m("a") + " " + words(i, i%29+1) + "\n\n## " + m("b") + "\n\n::: {.note}\n" +
		m("c") + " " + words(i, 13+i) + " " + m("d") + "\n\n\t" + m("e") + " " + words(i+2, 18) + " " + m("f") + "\n\n" +
		"- " + m("g") + " " + words(i+4, 15) + " " + m("h") + "\n\n![" + m("i") + "](a.png)\n:::\n\n" +
		m("j") + " " + words(i, 12) + " " + m("k") + "\n\n::: {.note}\n" + m("l") + "\n:::\n\n" +
		"- ::: {.note}\n  " + m("m") + " " + words(i, 14) + " " + m("n") + "\n  :::\n\n"
}

// positionTitle is a title page with n paragraphs of one line, and an element that Typst
// measures in its own way before the last of them. With few paragraphs all fits on one page.
func positionTitle(id string, n int, element string) string {
	m := func(s string) string { return "Mk" + id + s }
	return "::: {.titlepage}\n" + m("a") + " x\n\n" + strings.Repeat("x\n\n", n-2) + m("b") + " x\n\n" +
		strings.ReplaceAll(element, "MkI", "Mk"+id) + "\n\n" + m("y") + " last\n:::\n\n" + m("z") + " x\n\n"
}

// titleElements are the elements of positionTitle that existed before task 031.
var titleElements = []string{
	"# MkIc Title head",
	"$$ a / b $$",
	"| MkId | h |\n|---|---|\n| x | MkIe |\n\n: MkIf",
	"# MkIc Title head\n\n$$ a $$\n\n| MkId | h |\n|---|---|\n| x | MkIe |\n\nMkIg x\n\n## MkIh Title head",
}

// positionTitles has title pages with first and more paragraphs, up to about two pages.
func positionTitles(first int) func(i int) string {
	return func(i int) string {
		return positionTitle(fmt.Sprint(i), first+i/len(titleElements), titleElements[i%len(titleElements)])
	}
}

// Acceptance (031): the positions of blocks in a document without notes are those from
// before the task, also for figures and for keep_together blocks.
func TestPositionsWithoutNotes(t *testing.T) {
	const (
		keep = "  list_item: { keep_together: true }\n  h2: { keep_together: true }\n  table: { keep_together: true }\n" +
			"  equation: { keep_together: true }\n"
		a4     = "layout: {}\n" // the page, the margins and the footer of the base
		uneven = "page: { width: 300pt, height: 400pt }\nmargins: { top: 41.3pt, bottom: 37.9pt, left: 43.1pt, right: 38.7pt }\n" +
			"layout: { footer: { center: \"\" } }\n"
		small  = "page: { width: 300pt, height: 400pt }\n" // the margins are those of the base
		yellow = "font: { background: \"#ffff00\" }"
		box    = "kind: box, border: { width: 2pt }, padding: 3pt, valign: top"
	)
	body := func(props string) string {
		return strings.Replace(placeStyles, "size: 10pt }", "size: 10pt }, "+props, 1)
	}
	for _, tc := range []struct {
		name, styles, layout string
		section              func(i int) string
		sections             int
		page                 string // layout.yml in place of placeLayout, if any
	}{
		{"base", placeStyles, "", positionSection, 20, ""},
		{"steps", placeStyles, "", positionSteps, 40, ""},
		{"figure-can-break", placeStyles + "  figure: { keep_together: false }\n", "", positionSection, 20, ""},
		{"keep-together", placeStyles + keep, "", positionSection, 20, ""},
		{"keep-together-body", body("keep_together: true") + keep, "", positionSection, 20, ""},
		{"keep-together-steps", body("keep_together: true") + keep, "", positionSteps, 40, ""},
		{"keep-together-tall", body("keep_together: true") + keep, "", positionTall, 16, ""},
		{"keep-with-next", placeStyles + "  list_item: { keep_with_next: true }\n  figure: { keep_with_next: true }\n  table: { keep_with_next: true }\n",
			"", positionSection, 20, ""},
		{"left", body("align: left"), "", positionSection, 20, ""},
		{"center", body("align: center") + "  list_item: { align: right }\n  h2: { align: justify }\n", "", positionSection, 20, ""},
		{"frames", placeStyles + "  list_item: { " + box + " }\n  h2: { " + yellow + " }\n  figure: { " + box + " }\n", "", positionSection, 20, ""},
		{"no-scope-indent", placeStyles, "  scope_indent: false\n", positionSection, 12, ""},
		{"page-columns", placeStyles + keep, "  columns: 2\n", positionSection, 12, ""},
		{"columns", placeStyles + keep, "", positionColumns, 12, ""},
		{"columns-keep-together", body("keep_together: true") + keep, "", positionColumns, 12, ""},
		{"div", placeStyles + "  note: { based_on: body }\n", "", positionDiv, 24, ""},
		{"div-keep-together", placeStyles + "  note: { based_on: body, keep_together: true, " + yellow + " }\n", "", positionDiv, 24, ""},
		{"div-box", placeStyles + "  note: { based_on: body, keep_together: true, " + box + " }\n", "", positionDiv, 24, ""},
		// Title pages: those of the review of task 031 are in titlepage-a4 (50 paragraphs and a
		// heading) and in titlepage-small (18 paragraphs and a heading). On that page the old code
		// printed some title pages with fewer than 11 paragraphs below the text area, so those are
		// only in TestTallTitlePage.
		{"titlepage-a4", "", "", positionTitles(34), 104, a4},
		{"titlepage-small", "", "", positionTitles(11), 92, small},
		{"titlepage-uneven", placeStyles, "", positionTitles(6), 140, uneven},
		{"titlepage-round", placeStyles, "", positionTitles(6), 140, placeLayout},
		{"titlepage-box", placeStyles + "  titlepage: { padding: 3.3pt, border: { width: 0.7pt }, valign: bottom }\n", "", positionTitles(6), 140, uneven},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			layout := placeLayout + tc.layout
			if tc.page != "" {
				layout = tc.page
			}
			var src strings.Builder
			for i := range tc.sections {
				src.WriteString(tc.section(i))
			}
			got := placesOf(t, emitList(t, layoutConfig(t, tc.styles, layout), src.String()))
			path := filepath.Join("testdata", "positions", tc.name+".txt")
			if os.Getenv(recordPositions) == "" {
				comparePlaces(t, got, readTestFile(t, path))
				return
			}
			var b strings.Builder
			for _, m := range markWord.FindAllStringSubmatch(src.String(), -1) {
				for _, p := range got[m[1]] { // a repeated table header has several
					fmt.Fprintf(&b, "%s %d %.2f %.2f\n", m[1], p.page, p.x, p.y)
				}
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// comparePlaces compares the marks with lines of the form "id page x y".
func comparePlaces(t *testing.T, got marks, recorded string) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(recorded), "\n")
	printed, moved := 0, 0
	for _, places := range got {
		printed += len(places)
	}
	if printed != len(lines) {
		t.Errorf("%d marks are printed, were %d", printed, len(lines))
	}
	for _, line := range lines {
		f := strings.Fields(line)
		var n [3]float64
		for i := range n {
			var err error
			if n[i], err = strconv.ParseFloat(f[i+1], 64); err != nil {
				t.Fatal(err)
			}
		}
		if len(got[f[0]]) == 0 {
			t.Fatalf("Mk%s is printed too few times", f[0])
		}
		p := got[f[0]][0]
		got[f[0]] = got[f[0]][1:]
		if p.page != int(n[0]) || math.Abs(p.x-n[1]) > 0.02 || math.Abs(p.y-n[2]) > 0.02 {
			if moved++; moved <= 5 { // the others often follow from the first
				t.Errorf("Mk%s is on page %d at (%.2f, %.2f), was on page %s at (%s, %s)", f[0], p.page, p.x, p.y, f[1], f[2], f[3])
			}
		}
	}
	if moved > 5 {
		t.Errorf("%d of %d marks have moved", moved, len(lines))
	}
}
