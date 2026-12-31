package cli

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

// limitWord has no place where Typst breaks by itself.
const limitWord = "measurementresultsofthefirstseries"

// limitCase is the text "x word y" in a place whose line is a bit wider or a bit narrower than
// the word.
type limitCase struct {
	name    string
	sources []string // each with the text once
	marker  string   // before x
	word    float64  // width in pt
	offset  float64  // left edge of the text in the text area
	outside float64  // part of the text area that the line does not have, with offset
	printed string   // the word as printed, "" for limitWord
}

// Acceptance: a word that fits on a line of its own, but not on the rest of the current line,
// moves to the next line whole. A word that is wider than the line starts on the current line
// and breaks. The line is 0.5pt wider or narrower than the word, and the text is aligned left
// and justified.
func TestIntegrationWideWordLimit(t *testing.T) {
	realTypst(t)
	const (
		over = 0.5 // pt
		edge = 30.0
	)
	both := func(text string) []string { return []string{fencedDiv(".left", text), text} }
	cases := []limitCase{
		{"text", both("x " + limitWord + " y"), "", 156.89, 0, 0, ""},
		{"code", both("x `" + limitWord + "` y"), "", 225.17, 0, 0, ""},
		{"emphasis inside", both("x meas**urement**results*ofthe*firstseries y"), "", 160.53, 0, 0, ""},
		{"list item", []string{"- x " + limitWord + " y"}, "● ", 156.89, 16.5, 16.5, ""},
		// table_cell has 10pt. The outside are the padding and half of the line, on both sides.
		{"cell", []string{"| a |\n|---|\n| x " + limitWord + " y |"}, "", 142.63, 5.25, 10.5, ""},
		// The reference and the citation count for the width, and the rest of the word fits.
		{"reference inside", both("x measurement{@eq:a}resultsofthefirstseries y"), "", 176.10, 0, 0, "measurement(0.1)resultsofthefirstseries"},
		{"citation inside", both("x measurement[@alfa]resultsofthefirstseries y"), "", 169.84, 0, 0, "measurement[1]resultsofthefirstseries"},
		{"citation at the end", both("x " + limitWord + "[@alfa] y"), "", 169.84, 0, 0, limitWord + "[1]"},
	}
	var src, layouts strings.Builder
	for i, c := range cases {
		for j, width := range []float64{c.word + over, c.word - over} {
			fmt.Fprintf(&layouts, "    l%d%d: { page: { width: %.2fpt } }\n", i, j, 2*edge+c.outside+width)
			fmt.Fprintf(&src, "{layout l%d%d}\n\n%s\n\n", i, j, strings.Join(c.sources, "\n\n"))
		}
	}
	src.WriteString("{layout default}\n\n$$ x $$ {#eq:a}\n\n{bibliography}\n")
	pages := readBuild(t, bibProject(t, "en", "ieee", src.String(), map[string]string{
		"refs.bib": "@misc{alfa, author = {Alfa, Anna}, title = {First}, year = {2001}}\n",
		"layout.yml": "margins: { left: 30pt, right: 30pt }\n" +
			"layout:\n  footer: { center: \"\" }\n  page_layouts:\n" + layouts.String(),
		"styles.yml": wideStyles + "  left: { based_on: body, align: left }\n",
	}))
	if len(pages) != 2*len(cases)+1 {
		t.Fatalf("%d pages, want %d and one for the formula and the bibliography", len(pages), 2*len(cases))
	}
	for i, c := range cases {
		word := c.printed
		if word == "" {
			word = limitWord
		}
		// lines returns the lines of each source on a page, without the caption and the header
		// of a table.
		lines := func(t *testing.T, page readPage, perSource int) (parts [][]pdfLine) {
			t.Helper()
			var all []pdfLine
			for _, l := range page.lines {
				if text := lineText(l); text != "a" && !strings.HasPrefix(text, "Table") {
					all = append(all, l)
				}
			}
			if len(all) != perSource*len(c.sources) {
				t.Fatalf("%d lines, want %d for each of the %d texts:\n%s", len(all), perSource, len(c.sources), textOf(all))
			}
			for ; len(all) > 0; all = all[perSource:] {
				parts = append(parts, all[:perSource])
			}
			return parts
		}
		t.Run(c.name+", word just under the width", func(t *testing.T) {
			for _, l := range lines(t, pages[2*i], 3) {
				if got, want := textOf(l), c.marker+"x\n"+word+"\ny"; got != want {
					t.Fatalf("the lines are\n%s\nwant\n%s", got, want)
				}
				wantPt(t, "start of the word, below x", l[1].from(), l[0][len(l[0])-1].from)
				// The test means nothing if the widths are not those of the font any more.
				wantPt(t, "width of the word", l[1].to()-l[1].from(), c.word)
			}
		})
		t.Run(c.name+", word just over the width", func(t *testing.T) {
			right := edge + c.offset + c.word - over
			for _, l := range lines(t, pages[2*i+1], 2) {
				first, second := lineText(l[0]), lineText(l[1])
				start := c.marker + "x "
				if !strings.HasPrefix(first, start+"m") || first+second != start+word+" y" {
					t.Errorf("the lines are\n%s\n%s\nwant %q with one break inside the word", first, second, start+word+" y")
				}
				if to := math.Max(l[0].to(), l[1].to()); to > right+0.1 || l[0].to() < right-12 {
					t.Errorf("the lines end at %.1fpt and %.1fpt, want the first one filled and both at most %.1fpt", l[0].to(), l[1].to(), right)
				}
			}
		})
	}
}

// wordOfWidth returns a word that is about width pt wide in regular Libertinus Serif of the
// given size. It has only m, n and i, which have no kerning and no ligatures.
func wordOfWidth(t *testing.T, width, size float64) string {
	t.Helper()
	const m, n, i = 0.790, 0.542, 0.271 // em
	best, off := "", 0.35               // pt
	for a := 1; float64(a)*m*size < width; a++ {
		rest := int(math.Round((width/size - float64(a)*m) / i))
		if d := math.Abs((float64(a)*m+float64(rest)*i)*size - width); d < off {
			best, off = strings.Repeat("m", a)+strings.Repeat("n", rest/2)+strings.Repeat("i", rest%2), d
		}
	}
	if best == "" {
		t.Fatalf("there is no word of %.2fpt", width)
	}
	return best
}

// widthPlace is a place with one word just under the width of its line and one just over it.
type widthPlace struct {
	name   string
	source func(under, over string) string
	areas  []span  // the first one is that of the words
	offset float64 // of the line in the area
	size   float64 // of the text in pt
	layout string  // page layout, "" for the default
}

func widthPlaces() []widthPlace {
	type source = func(under, over string) string
	text := func(under, over string) string { return "x " + under + "\n\nx " + over }
	items := func(under, over string) string { return "- x " + under + "\n- x " + over }
	quote := func(under, over string) string { return "> x " + under + "\n>\n> x " + over }
	figures := func(under, over string) string { return "![x " + under + "](fig.png)\n\n![x " + over + "](fig.png)" }
	caption := func(under, over string) string {
		return "| a |\n|---|\n| b |\n\n: x " + under + "\n\n| a |\n|---|\n| b |\n\n: x " + over
	}
	cells := func(under, over string) string { return "| a | b |\n|---|---|\n| x " + under + " | x " + over + " |" }
	notes := func(under, over string) string {
		return "a[^u] b[^o]\n\n[^u]: x " + under + "\n[^o]: x " + over
	}
	frame := func(s source) source { return func(u, o string) string { return frameDiv(s(u, o)) } }
	columns := func(n int, s source) source { return func(u, o string) string { return columnsDiv(n, s(u, o)) } }
	title := func(s source) source { return func(u, o string) string { return fencedDiv(".titlepage", s(u, o)) } }

	page := span{pageLeft, pageRight}
	one := []span{page}
	two, three := page.columns(2), page.columns(3)
	box := page.inset(wideFrame, wideFrame)
	boxInColumn := two[0].inset(wideFrame, wideFrame)
	const item = 16.5 // from the marker to the text of a list item
	// inCells returns the areas of the text in a table with two equal columns.
	inCells := func(s span) []span {
		const line, padding = 0.5, 5.0
		width := (s.right - s.left - line) / 2
		left := s.left + line/2 + padding
		return []span{{left, left + width - 2*padding}, {left + width, left + 2*width - 2*padding}}
	}
	return []widthPlace{
		{"paragraph", text, one, 0, 11, ""},
		{"list item", items, one, item, 11, ""},
		{"nested list item", func(u, o string) string { return "- a\n  - x " + u + "\n  - x " + o }, one, wideStep + item, 11, ""},
		{"paragraph in a list item", func(u, o string) string { return "- a\n\n  x " + u + "\n\n  x " + o }, one, 0, 11, ""},
		{"quote", quote, []span{page.inset(wideStep, 0)}, 0, 11, ""},
		{"figure caption", figures, one, 0, 10, ""},
		{"table caption", caption, one, 0, 10, ""},
		{"cells", cells, inCells(page), 0, 10, ""},
		{"footnote", notes, one, 0, 9, ""},
		{"box", frame(text), []span{box}, 0, 11, ""},
		{"box, list item", frame(items), []span{box}, item, 11, ""},
		{"box, figure caption", frame(figures), []span{box}, 0, 10, ""},
		{"box, table caption", frame(caption), []span{box}, 0, 10, ""},
		{"box, cells", frame(cells), inCells(box), 0, 10, ""},
		{"box in box", frame(frame(text)), []span{box.inset(wideFrame, wideFrame)}, 0, 11, ""},
		{"columns div", columns(2, text), two, 0, 11, ""},
		{"three columns div", columns(3, text), three, 0, 11, ""},
		{"columns div, list item", columns(2, items), two, item, 11, ""},
		{"columns div, quote", columns(2, quote), []span{two[0].inset(wideStep, 0)}, 0, 11, ""},
		{"columns div, figure caption", columns(2, figures), two, 0, 10, ""},
		{"columns div, table caption", columns(2, caption), two, 0, 10, ""},
		{"columns div, cells", columns(2, cells), inCells(two[0]), 0, 10, ""},
		{"columns div, footnote", func(u, o string) string {
			return columnsDiv(2, "a[^u] b[^o]") + "\n\n[^u]: x " + u + "\n[^o]: x " + o
		}, one, 0, 9, ""},
		{"columns div, box", columns(2, frame(text)), []span{boxInColumn}, 0, 11, ""},
		{"box, columns div", frame(columns(2, text)), box.columns(2), 0, 11, ""},
		{"columns div in columns div", columns(2, columns(2, text)), two[0].columns(2), 0, 11, ""},
		{"columns, box, columns", columns(2, frame(columns(2, text))), boxInColumn.columns(2), 0, 11, ""},
		{"title page", title(text), one, 0, 11, ""},
		{"title page, columns div", title(columns(2, text)), two, 0, 11, ""},
		{"page of two columns", text, two, 0, 11, "two"},
		{"page of two columns, list item", items, two, item, 11, "two"},
		{"page of two columns, cells", cells, inCells(two[0]), 0, 10, "two"},
		{"page of two columns, figure caption", figures, two, 0, 10, "two"},
		{"page of two columns, footnote", notes, two, 0, 9, "two"},
		{"page of two columns, box", frame(text), []span{boxInColumn}, 0, 11, "two"},
		{"page of two columns, columns div", columns(2, text), two[0].columns(2), 0, 11, "two"},
		{"page of another size", text, []span{{30, 290}}, 0, 11, "small"},
		{"page of another size, footnote", notes, []span{{30, 290}}, 0, 9, "small"},
	}
}

// Acceptance: every place uses the real width of its line, column or cell. A word 0.5pt
// narrower than that stays whole, and one 0.5pt wider breaks. With a very long word, as in
// TestIntegrationWideWords, a wrong width would not show, because Typst breaks such a word at
// the real edge.
func TestIntegrationWideWordWidths(t *testing.T) {
	realTypst(t)
	const distance = 0.5 // pt
	places := widthPlaces()
	words := make([][2]string, len(places))
	var src strings.Builder
	layout := ""
	for i, p := range places {
		width := p.areas[0].right - p.areas[0].left - p.offset
		words[i] = [2]string{wordOfWidth(t, width-distance, p.size), wordOfWidth(t, width+distance, p.size)}
		switch {
		case p.layout != "":
			src.WriteString("{layout " + p.layout + "}\n\n")
		case layout != "":
			src.WriteString("{layout default}\n\n")
		case i > 0:
			src.WriteString("{pagebreak}\n\n")
		}
		layout = p.layout
		// The ids of footnotes are those of the whole file.
		text := strings.NewReplacer("[^u]", fmt.Sprintf("[^u%d]", i), "[^o]", fmt.Sprintf("[^o%d]", i)).Replace(p.source(words[i][0], words[i][1]))
		src.WriteString(text + "\n\n")
	}
	pages := readBuild(t, elementProject(t, src.String(), "layout:\n  footer: { center: \"\" }\n  page_layouts:\n    two: { columns: 2 }\n"+
		"    small: { page: { width: 320pt, height: 400pt }, margins: { left: 30pt, right: 30pt } }\n", map[string]string{
		"styles.yml": wideStyles + "  quote: { italic: false }\n", // wordOfWidth is for regular letters
	}))
	if len(pages) != len(places) {
		t.Fatalf("%d pages, want one for each of the %d places", len(pages), len(places))
	}
	for i, p := range places {
		t.Run(p.name, func(t *testing.T) {
			under, over := words[i][0], words[i][1]
			wantWords(t, pages[i], []string{over, under})
			whole, started := false, false
			for _, l := range pages[i].lines {
				for j, w := range l {
					whole = whole || w.text == under
					if w.text == over {
						t.Errorf("the word that is too wide by %gpt does not break: it goes from %.1fpt to %.1fpt", distance, w.from, w.to)
					}
					started = started || j > 0 && strings.HasSuffix(l[j-1].text, "x") && w.text != over && strings.HasPrefix(over, w.text)
				}
			}
			if !whole {
				t.Errorf("the word that fits with %gpt to spare is not in one piece", distance)
			}
			if !started {
				t.Error("the word that is too wide does not start on the line of the text before it")
			}
			// The caption of a table without text is only a number, and centred on the table.
			page := pages[i]
			page.lines = slices.DeleteFunc(slices.Clone(page.lines), func(l pdfLine) bool { return l[0].text == "Table" && len(l) == 2 })
			wantInside(t, page, p.areas)
		})
	}
}
