package cli

import (
	"fmt"
	"image"
	"math"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Tests for task 028: fenced divs and styles of kind box as they are printed (D-54;
// doc 04, Spacing model; doc 05, Layout model).

// renderedPages renders all pages of a project that was built.
func renderedPages(t *testing.T, dir string) []image.Image {
	t.Helper()
	out := t.TempDir()
	cmd := exec.Command("typst", "--color", "never", "compile", "--root", dir, "--ignore-system-fonts",
		"--ppi", fmt.Sprint(72*renderScale), filepath.Join(dir, "build", "main.typ"), filepath.Join(out, "page-{0p}.png"))
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("typst: %v\n%s", err, msg)
	}
	return readPages(t, out)
}

// readPages reads the files page-*.png of a directory in order.
func readPages(t *testing.T, dir string) []image.Image {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "page-*.png"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no pages were rendered (%v)", err)
	}
	var pages []image.Image
	for _, name := range files { // Glob sorts them
		pages = append(pages, decodePNG(t, name))
	}
	return pages
}

func isYellow(r, g, b uint32) bool { return r > 0xd000 && g > 0xd000 && b < 0x3000 }

// pixelBox returns the box of the matching pixels of a page in pt.
func pixelBox(img image.Image, match func(r, g, b uint32) bool) box {
	b := inkBox(img, match, 0, float64(img.Bounds().Dx())/renderScale)
	return box{float64(b.Min.X) / renderScale, float64(b.Max.X) / renderScale, float64(b.Min.Y) / renderScale, float64(b.Max.Y) / renderScale}
}

func wantBox(t *testing.T, what string, got, want box) {
	t.Helper()
	wantPixels(t, "left edge, "+what, got.left, want.left)
	wantPixels(t, "right edge, "+what, got.right, want.right)
	wantPixels(t, "upper edge, "+what, got.top, want.top)
	wantPixels(t, "lower edge, "+what, got.bottom, want.bottom)
}

// rules returns the black horizontal lines of a page that are longer than any text of
// the tests, from top to bottom.
func rules(img image.Image) []box {
	const shortest = 100 * renderScale
	var out []box
	last := -2
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		from, start, to := -1, -1, -1
		for x := img.Bounds().Min.X; x <= img.Bounds().Max.X; x++ {
			dark := false
			if x < img.Bounds().Max.X {
				r, g, b, _ := img.At(x, y).RGBA()
				dark = isDark(r, g, b)
			}
			if dark && start < 0 {
				start = x
			}
			if !dark && start >= 0 {
				if x-start >= shortest && x-start > to-from {
					from, to = start, x
				}
				start = -1
			}
		}
		if to < 0 {
			continue
		}
		b := box{float64(from) / renderScale, float64(to) / renderScale, float64(y) / renderScale, float64(y+1) / renderScale}
		if n := len(out); y == last+1 && math.Abs(out[n-1].left-b.left) < 0.5 && math.Abs(out[n-1].right-b.right) < 0.5 {
			out[n-1].bottom = b.bottom
		} else {
			out = append(out, b)
		}
		last = y
	}
	return out
}

func wantRules(t *testing.T, img image.Image, want []box) {
	t.Helper()
	got := rules(img)
	if len(got) != len(want) {
		t.Fatalf("%d horizontal lines of borders, want %d:\n%v\nwant:\n%v", len(got), len(want), got, want)
	}
	for i := range want {
		wantBox(t, fmt.Sprintf("line %d", i+1), got[i], want[i])
	}
}

// smallRules are lines of the given width over the text area of smallPage, by their
// upper edges.
func smallRules(width float64, tops ...float64) []box {
	var out []box
	for _, y := range tops {
		out = append(out, box{smallLeft, smallRight, y, y + width})
	}
	return out
}

// stripe is a run of pixels of one colour with its length in pt.
type stripe struct {
	color  string
	length float64
}

// strip returns the black, yellow and white stripes along n pixels, without the white at
// the ends.
func strip(n int, at func(i int) (r, g, b, a uint32)) []stripe {
	var out []stripe
	for i := 0; i < n; i++ {
		r, _, b, _ := at(i)
		color := "white"
		if r < 0x8000 {
			color = "black"
		} else if b < 0x8000 {
			color = "yellow"
		}
		if k := len(out); k == 0 || out[k-1].color != color {
			out = append(out, stripe{color: color})
		}
		out[len(out)-1].length += 1.0 / renderScale
	}
	if out[0].color == "white" {
		out = out[1:]
	}
	if n := len(out); n > 0 && out[n-1].color == "white" {
		out = out[:n-1]
	}
	return out
}

// column and row are the strips at x and at y in pt.
func column(img image.Image, x float64) []stripe {
	return strip(img.Bounds().Dy(), func(i int) (r, g, b, a uint32) { return img.At(int(x*renderScale), i).RGBA() })
}

func row(img image.Image, y float64) []stripe {
	return strip(img.Bounds().Dx(), func(i int) (r, g, b, a uint32) { return img.At(i, int(y*renderScale)).RGBA() })
}

func wantStrip(t *testing.T, what string, got, want []stripe) {
	t.Helper()
	ok := len(got) == len(want)
	for i := 0; ok && i < len(want); i++ {
		ok = got[i].color == want[i].color && math.Abs(got[i].length-want[i].length) <= 0.5
	}
	if !ok {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

// Acceptance: border and padding of a box are visible. The border is black and inside
// the frame, the padding starts at its inner edge, and the background fills the box from
// its left edge, also between the paragraphs. All of it applies once to the div, not to
// its paragraphs. border.width: 0pt draws no line.
func TestIntegrationBoxLook(t *testing.T) {
	realTypst(t)
	const padding, gap = 6, 5
	const inner = 2*lineHeight + gap + 2*padding // height and width inside the border
	const paper = smallRight - smallLeft
	for _, border := range []float64{4, 0} {
		t.Run(fmt.Sprintf("border %gpt", border), func(t *testing.T) {
			t.Parallel()
			// Without any gap a line outside of the frame would touch the neighbours.
			dir := elementProject(t, "alfa\n\n::: {.panel}\nbravo\n\ncharlie\n:::\n\ndelta\n", smallPage+headerFooter(nil, nil), map[string]string{
				"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left, " +
					"spacing: { before_same: 0pt, before_other: 0pt, after_same: 0pt, after_other: 0pt } }\n" +
					fmt.Sprintf("  panel: { based_on: body, kind: box, border: { width: %gpt }, padding: %dpt, valign: top, font: { background: \"#ffff00\" }, spacing: { after_same: %dpt } }\n",
						border, padding, gap),
			})
			pages := smallPages(t, dir)
			wantPages(t, "text", pages, bodyOf, "alfa\nbravo\ncharlie\ndelta")
			lines := pages[0].lines
			for i, w := range []struct{ x, y float64 }{
				{0, 0}, {border + padding, lineHeight + border + padding}, {border + padding, lineHeight + gap},
				{0, padding + border + lineHeight},
			} {
				wantPt(t, "start of "+lines[i].text(), lines[i].from(), smallLeft+w.x)
				if i > 0 {
					wantPt(t, "distance of "+lines[i].text()+" from the line before", lines[i][0].bottom-lines[i-1][0].bottom, w.y)
				}
			}

			// The text is at the left, so nothing else is in the column and the row. The
			// row runs through the padding.
			look := func(yellow float64) []stripe {
				if border == 0 {
					return []stripe{{"yellow", yellow}}
				}
				return []stripe{{"black", border}, {"yellow", yellow}, {"black", border}}
			}
			img := renderedPages(t, dir)[0]
			top := smallTop + lineHeight
			wantStrip(t, "column at the right", column(img, 250), look(inner))
			wantStrip(t, "row in the padding", row(img, top+border+padding/2), look(paper-2*border))
			if border > 0 {
				wantRules(t, img, smallRules(border, top, top+border+inner))
			}

			// A line of width 0 is a hairline for a PDF viewer.
			if border == 0 {
				tool, err := exec.LookPath("pdftoppm")
				if err != nil {
					t.Skip("pdftoppm is not installed; the PDF is not checked for hairlines")
				}
				out := t.TempDir()
				cmd := exec.Command(tool, "-png", "-r", fmt.Sprint(72*renderScale), filepath.Join(dir, "build", "document.pdf"), filepath.Join(out, "page"))
				if msg, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("pdftoppm: %v\n%s", err, msg)
				}
				if got := rules(readPages(t, out)[0]); len(got) != 0 {
					t.Errorf("the PDF has the lines %v, want none", got)
				}
			}
		})
	}
}

// A box that is split across pages has a border and padding on every page (doc 04,
// Spacing model).
func TestIntegrationBoxAcrossPages(t *testing.T) {
	realTypst(t)
	const border, padding = 4, 6
	src := "::: {.panel}\n" + strings.Repeat("alfa\n\n", 25) + ":::\n"
	dir := elementProject(t, src, smallPage+headerFooter(nil, nil), map[string]string{"styles.yml": serif10 +
		fmt.Sprintf("  panel: { based_on: body, kind: box, border: { width: %dpt }, padding: %dpt, valign: top, font: { background: \"#ffff00\" } }\n", border, padding)})
	pages := smallPages(t, dir)
	images := renderedPages(t, dir)
	if len(pages) < 3 {
		t.Fatalf("%d pages, the test needs 3", len(pages))
	}
	words := 0
	for i, p := range pages {
		words += len(strings.Fields(p.body))
		got := column(images[i], 250)
		if len(got) != 3 || got[0].color != "black" || got[1].color != "yellow" || got[2].color != "black" {
			t.Fatalf("page %d: the colours in a column are %v, want a border above and below the background", i+1, got)
		}
		lines := rules(images[i])
		if len(lines) != 2 {
			t.Fatalf("page %d: the horizontal lines are %v, want 2", i+1, lines)
		}
		wantPixels(t, fmt.Sprintf("upper border of page %d", i+1), lines[0].top, smallTop)
		if lines[1].bottom > smallBottom+0.5 {
			t.Errorf("page %d: the lower border ends at %.1fpt, below the text area", i+1, lines[1].bottom)
		}
		wantPt(t, fmt.Sprintf("first line of page %d", i+1), p.lines[0][0].bottom, pages[0].lines[0][0].bottom)
		wantPt(t, fmt.Sprintf("start of the lines of page %d", i+1), p.lines[0].from(), smallLeft+border+padding)
		// pdftotext gives the descent of the font, which is a bit less than the edge.
		if end := p.lines[len(p.lines)-1][0].bottom; end > lines[1].top-padding+1 {
			t.Errorf("page %d: the last line ends at %.1fpt, want padding before the border at %.1fpt", i+1, end, lines[1].top)
		}
	}
	if words != 25 {
		t.Errorf("%d paragraphs are printed, want 25", words)
	}
}

// Border and padding apply to every block whose style is a box: paragraphs, headings,
// list items, equations, figures and their captions. The frame starts at the offset of
// the block (doc 04, Spacing model).
func TestIntegrationBoxStyles(t *testing.T) {
	realTypst(t)
	const border, padding, inset = 2, 3, 5
	src := "# alfa\n\nbravo\n\n## charlie {-}\n\ndelta\n\n- echo\n\n  foxtrot\n\n$$ \"golf\" $$\n\n![hotel](fig.png)\n"
	dir := elementProject(t, src, "page: { width: 400pt, height: 600pt }\nmargins: { top: 40pt, bottom: 60pt, left: 50pt, right: 70pt }\n"+
		headerFooter(nil, nil)+"  indent_step: 2em\n", map[string]string{
		// The styles based on body are boxes too, but the header must not be one.
		"styles.yml": fmt.Sprintf("styles:\n  body: { font: { family: \"Libertinus Serif\", size: 10pt }, align: left, kind: box, border: { width: %dpt }, padding: %dpt, valign: top }\n", border, padding) +
			"  header: { kind: paragraph }\n",
	})
	pages := smallPages(t, dir)
	if len(pages) != 1 {
		t.Fatalf("%d pages, want 1", len(pages))
	}
	lines := pages[0].lines
	img := renderedPages(t, dir)[0]
	var got []float64 // left edges
	for _, r := range rules(img) {
		got = append(got, r.left)
		wantPixels(t, "width of a line", r.bottom-r.top, border)
		if right := smallRight; math.Abs(r.right-right) > 0.5 && math.Abs(r.right-(right-inset)) > 0.5 {
			t.Errorf("a line ends at %.2fpt, want the right margin at %.2fpt, or %gpt before it for the caption", r.right, right, float64(inset))
		}
	}
	const base = smallLeft + 20 // under a level-2 heading
	want := []float64{
		smallLeft, smallLeft, smallLeft, smallLeft, // alfa, bravo
		base, base, base, base, base, base, base, base, base, base, // charlie to golf
		base, base + inset, base + inset, base, // the figure with its caption
	}
	if !slices.EqualFunc(got, want, func(a, b float64) bool { return math.Abs(a-b) <= 0.5 }) {
		t.Errorf("the lines of the frames start at %v, want %v", got, want)
	}
	for text, x := range map[string]float64{
		"1. alfa": smallLeft, "bravo": smallLeft, "charlie": base, "delta": base, "● echo": base, "foxtrot": base,
	} {
		wantPt(t, "start of "+text, findText(t, lines, text).from(), x+inset)
	}
	golf := findEquation(t, lines, "golf")
	wantPt(t, "right edge of the number", golf.number.to(), smallRight-inset)
	wantPt(t, "middle of golf", middleOf(golf.formula), (base+smallRight)/2)
	wantPt(t, "middle of the caption", middleOf(findText(t, lines, "Figure 1.1. hotel")), (base+smallRight)/2)
}

// Inside a div the right margin and the text width are those of its content (doc 05,
// Layout model): for text, a nested div, an equation with its number, an image, a table
// and the table of contents. The div itself is between base and the right margin.
func TestIntegrationDivArea(t *testing.T) {
	realTypst(t)
	const styles = serif10 + "  flush: { based_on: body, align: right }\n" +
		"  panel: { based_on: body, kind: box, border: { width: 4pt }, padding: 6pt, valign: top }\n"
	layout := "page: { width: 400pt, height: 600pt }\nmargins: { top: 40pt, bottom: 60pt, left: 50pt, right: 70pt }\n" +
		headerFooter(nil, nil) + "  indent_step: 2em\n  toc: { leader: none }\n"
	project := func(src string) string {
		return elementProject(t, src, layout, map[string]string{"styles.yml": styles, "wide.png": redPNG(t, 40, 10)})
	}
	t.Run("elements", func(t *testing.T) {
		t.Parallel()
		dir := project("## x {-}\n\n::: {.panel}\nalfa\n\n::: {.flush}\nbravo\n:::\n\n::: {.panel}\ncharlie\n\n::: {.flush}\ndelta\n:::\n:::\n\n" +
			"$$ \"echo\" $$\n\n![](wide.png){- width=100%}\n\n| foxtrot |\n|:-:|\n\n: {-}\n\n::: {.flush}\ngolf\n:::\n:::\n\n" +
			"::: {.flush}\nhotel\n:::\n\nindia\n")
		lines := smallPages(t, dir)[0].lines
		const base, inset = smallLeft + 20, 10
		const left, right = base + inset, smallRight - inset // of the content
		at := func(text string) pdfLine { t.Helper(); return findText(t, lines, text) }
		wantPt(t, "start of alfa", at("alfa").from(), left)
		wantPt(t, "end of bravo", at("bravo").to(), right)
		wantPt(t, "start of charlie", at("charlie").from(), left+inset)
		wantPt(t, "end of delta", at("delta").to(), right-inset)
		wantPt(t, "end of golf", at("golf").to(), right)
		wantPt(t, "end of hotel", at("hotel").to(), smallRight)
		wantPt(t, "start of india", at("india").from(), base)
		wantPt(t, "middle of foxtrot", middleOf(at("foxtrot")), (left+right)/2)
		echo := findEquation(t, lines, "echo")
		wantPt(t, "middle of echo", middleOf(echo.formula), (left+right)/2)
		wantPt(t, "end of the number of echo", echo.number.to(), right)

		img := renderedPages(t, dir)[0]
		images := redBoxes(img)
		if len(images) != 1 {
			t.Fatalf("%d images, want 1", len(images))
		}
		wantPixels(t, "left edge of the image", images[0].left, left)
		wantPixels(t, "right edge of the image", images[0].right, right)
		frames := rules(img)
		if len(frames) != 4 {
			t.Fatalf("the lines of the borders are %v, want 4", frames)
		}
		for i, inset := range []float64{0, inset, inset, 0} {
			wantPixels(t, fmt.Sprintf("start of line %d", i+1), frames[i].left, base+inset)
			wantPixels(t, fmt.Sprintf("end of line %d", i+1), frames[i].right, smallRight-inset)
		}
	})
	t.Run("table of contents", func(t *testing.T) {
		t.Parallel()
		lines := smallPages(t, project("::: {.panel}\n{toc}\n:::\n\n# alfa\n\n## bravo\n"))[0].lines
		if len(lines) != 5 {
			t.Fatalf("%d lines, want the title, 2 entries and 2 headings:\n%s", len(lines), textOf(lines))
		}
		for i, x := range []float64{0, 0, 20} {
			wantPt(t, "start of "+lines[i].text(), lines[i].from(), smallLeft+10+x)
			if i > 0 {
				wantPt(t, "end of "+lines[i].text(), lines[i].to(), smallRight-10)
			}
		}
	})
}

// offsetCase is a document and its lines as checkLayout compares them.
type offsetCase struct {
	name, src   string
	scopeIndent bool
	want        string
}

// Acceptance: which base a heading in a div leaves for the text after the div. The base
// is 0 inside every div, counted from the left edge of its content, and lists start at
// level 1 again. After the div, base and list level are those from before it, also with
// a heading in it (doc 05, Layout model and INV-NUM-10).
func TestINV_NUM_10_Divs(t *testing.T) {
	realTypst(t)
	const mixed = "## x {-}\n\nalfa\n\n::: {.plain}\nbravo\n\n### y {-}\n\ncharlie\n\n- delta\n:::\n\necho\n\n- foxtrot\n"
	const quotes = "> alfa\n\n## x {-}\n\n> bravo\n>\n> > charlie\n>\n> delta\n\necho\n"
	for _, tc := range []offsetCase{
		{"heading in a div under a heading", mixed, true,
			"20 x\n20 alfa\n20 bravo\n60 y\n60 charlie\n60 ● delta\n20 echo\n20 ● foxtrot"},
		{"without scope_indent", mixed, false,
			"20 x\n0 alfa\n0 bravo\n40 y\n0 charlie\n0 ● delta\n0 echo\n0 ● foxtrot"},
		{"higher heading in a div", "### x {-}\n\n::: {.plain}\n# y {-}\n\nalfa\n:::\n\nbravo\n", true,
			"40 x\n40 y\n40 alfa\n40 bravo"},
		{"no heading before", "::: {.plain}\n### x {-}\n\nalfa\n:::\n\nbravo\n", true, "40 x\n40 alfa\n0 bravo"},
		{"nested divs", "## x {-}\n\n::: {.panel}\nalfa\n\n## y {-}\n\n::: {.panel}\nbravo\n\n## z {-}\n\ncharlie\n:::\n\ndelta\n:::\n\necho\n", true,
			"20 x\n30 alfa\n50 y\n60 bravo\n80 z\n80 charlie\n50 delta\n20 echo"},
		{"heading in a box in an item", "- alfa\n  - bravo\n\n    ::: {.panel}\n    ### x {-}\n\n    charlie\n    :::\n\n    delta\n\n  echo\n\nfoxtrot\n", true,
			"0 ● alfa\n20 ○ bravo\n70 x\n70 charlie\n20 delta\n0 echo\n0 foxtrot"},

		// A list in a div in an item has offset, pattern and bullet of level 1. The outer
		// lists go on with their level and number.
		{"lists", "- alfa\n  1) bravo\n\n     ::: {.plain}\n     1) charlie\n\n        delta\n\n        - echo\n     :::\n\n     - foxtrot\n  2) golf\n- hotel\n", true,
			"0 ● alfa\n20 a. bravo\n20 1) charlie\n20 delta\n40 ○ echo\n40 – foxtrot\n20 b. golf\n0 ● hotel"},
		// {continue} looks only at the parent (doc 05).
		{"continue", "1) alfa\n\n::: {.plain}\n4) bravo\n\ncharlie\n\n{continue}\n1) delta\n:::\n\n{continue}\n1) echo\n", true,
			"0 1) alfa\n0 4) bravo\n0 charlie\n0 5) delta\n0 2) echo"},

		// A div as the first block of an item stands below the marker, at text_x: 60pt from
		// it. A later one starts at the marker.
		{"first in an item", "1) ::: {.plain}\n   alfa\n\n   - bravo\n\n   ## x {-}\n\n   charlie\n   :::\n\n   delta\n\n   ::: {.panel}\n   echo\n   :::\n2) foxtrot\n", true,
			"0 1)\n60 alfa\n60 ● bravo\n80 x\n80 charlie\n0 delta\n10 echo\n0 2) foxtrot"},
		{"first in a nested item", "- alfa\n  - ::: {.panel}\n    bravo\n    :::\n", true, "0 ● alfa\n20 ○\n90 bravo"},
		{"first in an item, without scope_indent", "- alfa\n  - ::: {.panel}\n    bravo\n    :::\n\n    charlie\n", false, "0 ● alfa\n20 ○\n90 bravo\n0 charlie"},
		{"empty", "alfa\n\n::: {.panel}\n:::\n\n- ::: {.panel}\n  :::\n- bravo\n", true, "0 alfa\n0 ●\n0 ● bravo"},

		// Block quotes: the same rules, and one indent_step more for each quote, also without
		// scope_indent (D-61). A div of class quote has no step.
		{"quotes", quotes, true, "20 alfa\n20 x\n40 bravo\n60 charlie\n40 delta\n20 echo"},
		{"quotes, without scope_indent", quotes, false, "20 alfa\n20 x\n20 bravo\n40 charlie\n20 delta\n0 echo"},
		{"headings and lists in a quote", "> # x {-}\n>\n> alfa\n>\n> ## y {-}\n>\n> bravo\n>\n> - charlie\n>\n>   delta\n>\n>   1) echo\n\nfoxtrot\n", true,
			"20 x\n20 alfa\n40 y\n40 bravo\n40 ● charlie\n40 delta\n60 a. echo\n0 foxtrot"},
		{"quotes in items", "- alfa\n\n  > bravo\n  >\n  > - charlie\n\n  delta\n\n  - echo\n\n    > foxtrot\n" +
			"- > golf\n  >\n  > ## x {-}\n  >\n  > 1) hotel\n\n  india\n- juliett\n", true,
			"0 ● alfa\n20 bravo\n20 ● charlie\n0 delta\n20 ○ echo\n40 foxtrot\n0 ●\n80 golf\n100 x\n100 1) hotel\n0 india\n0 ● juliett"},
		{"quotes and divs", "> ::: {.panel}\n> alfa\n>\n> > bravo\n> :::\n>\n> charlie\n\n::: {.panel}\n> delta\n:::\n\n::: {.quote}\necho\n:::\n", true,
			"30 alfa\n50 bravo\n20 charlie\n30 delta\n0 echo"},
		{"continue in a quote", "1) alfa\n\n> 4) bravo\n>\n> charlie\n>\n> {continue}\n> 1) delta\n\n{continue}\n1) echo\n", true,
			"0 1) alfa\n20 4) bravo\n20 charlie\n20 5) delta\n0 2) echo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := newProject(t, map[string]string{
				"pgm.yml": "language: en\ncontent: [main.md]\nfonts: { ignore_system: true }\n",
				"styles.yml": serif10 + "  plain: { based_on: body }\n" +
					"  panel: { based_on: body, kind: box, border: { width: 4pt }, padding: 6pt, valign: top }\n",
				"layout.yml": fmt.Sprintf("layout: { indent_step: 2em, scope_indent: %t, footer: { center: \"\" } }\n", tc.scopeIndent) +
					"numbering: { list: { ordered: [\"{n})\", \"{n:alpha}.\"], gap: 5pt, marker_min_width: 60pt } }\n",
				"main.md": tc.src,
			})
			checkLayout(t, dir, "document.pdf", tc.want)
		})
	}
}

// Acceptance: the flow in a div and around it, as printed: one style.Gap at each
// boundary, none at the start and the end of a div. The values are different, so a
// wrong pair shows. An empty div, also one with a border, leaves no trace.
func TestINV_STY_5_Divs(t *testing.T) {
	realTypst(t)
	const inset = 10 // border and padding
	const styles = `styles:
  body: { font: { family: "Libertinus Serif", size: 10pt }, align: left, spacing: { before_same: 1pt, before_other: 2pt, after_same: 3pt, after_other: 5pt } }
  note: { based_on: body, spacing: { before_same: 7pt, before_other: 9pt, after_same: 11pt, after_other: 13pt } }
  panel: { based_on: body, kind: box, border: { width: 4pt }, padding: 6pt, valign: top, spacing: { before_same: 14pt, before_other: 16pt, after_same: 18pt, after_other: 21pt } }
`
	const empty = "::: {.panel}\n:::\n\n::: {.panel}\n::: {.note}\n:::\n:::\n\n"
	const src = empty + "alfa\n\n::: {.note}\nbravo\n\ncharlie\n:::\n\ndelta\n\n::: {.panel}\necho\n:::\n\n::: {.panel}\n::: {.note}\nfoxtrot\n:::\n\n" +
		"golf\n\n::: {.note}\nhotel\n:::\n:::\n\nindia\n\n" + empty + "juliett\n\n" + empty
	page := a4Pages(t, elementProject(t, src, headerFooter(nil, nil), map[string]string{"styles.yml": styles}))
	if len(page) != 1 {
		t.Fatalf("%d pages, want 1", len(page))
	}
	lines := page[0].lines
	want := []struct {
		text  string
		space float64 // between the line boxes of this line and the one before
	}{
		{"alfa", 0}, {"bravo", 5 + 9}, {"charlie", 11 + 7}, {"delta", 13 + 2},
		{"echo", 5 + 16 + inset}, {"foxtrot", inset + 18 + 14 + inset}, {"golf", 13 + 16}, {"hotel", 21 + 9},
		{"india", inset + 21 + 2}, {"juliett", 3 + 1},
	}
	if len(lines) != len(want) {
		t.Fatalf("%d lines, want %d:\n%s", len(lines), len(want), textOf(lines))
	}
	for i, w := range want {
		if lines[i].text() != w.text {
			t.Fatalf("line %d is %q, want %q", i+1, lines[i].text(), w.text)
		}
		if i > 0 {
			wantPt(t, "space before "+w.text, lines[i][0].bottom-lines[i-1][0].bottom-lineHeight, w.space)
		}
	}
	// The empty divs at the start leave the first line at the top of the page.
	plain := a4Pages(t, elementProject(t, "alfa\n", headerFooter(nil, nil), map[string]string{"styles.yml": styles}))
	wantPt(t, "first line", lines[0][0].bottom, plain[0].lines[0][0].bottom)
}

// The keep flags of a div apply to the whole div (INV-PAGE-6): with keep_together it
// is on one page, with keep_with_next its end is on the page of the next block. The
// number of lines before the div varies, so that the page ends at each of its lines; the
// cases without a flag show that it does. Typst also moves a sticky block as a whole, so
// nothing is said about page breaks in a div with only keep_with_next. A block quote uses
// the flags of the style quote in the same way.
func TestINV_PAGE_6_Divs(t *testing.T) {
	realTypst(t)
	const first, last = 4, 14 // a page has 11 or 12 lines
	for _, kind := range []string{"paragraph", "box", "quote"} {
		for _, together := range bothCounts {
			for _, next := range bothCounts {
				t.Run(fmt.Sprintf("%s, keep_together %t, keep_with_next %t", kind, together, next), func(t *testing.T) {
					t.Parallel()
					name := "note"
					if kind == "quote" {
						name = "quote"
					}
					style := fmt.Sprintf("  %s: { based_on: body, keep_together: %t, keep_with_next: %t", name, together, next)
					if kind == "box" {
						style += ", kind: box, border: { width: 1pt }, padding: 2pt, valign: top"
					}
					var src strings.Builder
					for n := first; n <= last; n++ {
						if n > first {
							src.WriteString(pageBreak)
						}
						src.WriteString(strings.Repeat("filler\n\n", n))
						content := fmt.Sprintf("d%da\n\nd%db\n\nd%dc", n, n, n)
						if kind == "quote" {
							src.WriteString(quoted(content))
						} else {
							src.WriteString("::: {.note}\n" + content + "\n:::\n")
						}
						fmt.Fprintf(&src, "\nd%dn\n\n", n)
					}
					pages := smallPages(t, elementProject(t, src.String(), smallPage+headerFooter(nil, nil), map[string]string{"styles.yml": serif10 + style + " }\n"}))
					on := map[string]int{}
					for i, p := range pages {
						for _, w := range regexp.MustCompile(`d[0-9]+[a-z]`).FindAllString(p.body, -1) {
							on[w] = i + 1
						}
					}
					split, left := 0, 0
					for n := first; n <= last; n++ {
						at := func(s string) int { return on[fmt.Sprintf("d%d%s", n, s)] }
						if at("a") == 0 || at("b") == 0 || at("c") == 0 || at("n") == 0 {
							t.Fatalf("a paragraph of the div after %d lines is not printed", n)
						}
						if at("a") != at("c") {
							split++
						}
						if at("c") != at("n") {
							left++
						}
					}
					if together != (split == 0) && !(next && !together) {
						t.Errorf("%d divs are split; keep_together is %t", split, together)
					}
					if next != (left == 0) {
						t.Errorf("%d divs are on the page before the next block; keep_with_next is %t", left, next)
					}
				})
			}
		}
	}
}
