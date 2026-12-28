package emit

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// Tests for task 031: footnotes at the end of a page, on title pages, in columns and in
// captions (doc 06, Footnotes and Title page; doc 08, How blocks are drawn; D-59). Where a
// note may be on another page than its marker, the known limits of doc 06 apply, and no test
// says where the note is.

// The text area of placeLayout.
const (
	areaLeft, areaTop     = 40.0, 40.0
	areaWidth, areaHeight = 220.0, 320.0
	areaRight, areaBottom = areaLeft + areaWidth, areaTop + areaHeight
	placeColumnGap        = 15.0 // 1.5em (INV-PAGE-7)
	placeColumn           = (areaWidth - placeColumnGap) / 2
	serifLine             = serifTop + serifBottom // height of a line of Libertinus Serif in em
	noteSize              = 9.0                    // font.size of the style footnote
)

// columnOf returns the number of the column of p, from 0, on a page with two columns.
func columnOf(p place) int {
	if p.x > areaLeft+placeColumn+placeColumnGap-1 {
		return 1
	}
	return 0
}

// bodyWith returns placeStyles with more properties for body.
func bodyWith(props string) string {
	return strings.Replace(placeStyles, "size: 10pt }", "size: 10pt }, "+props, 1)
}

// sweep is a block at many places near the end of a page. In block and next, MkI is the start
// of a mark of the position, and NOTE is the mark MkIm with the marker of the note after it.
// The note starts with MkIn, and ends with MkIo.
type sweep struct {
	name        string
	styles      string // "" for placeStyles
	layout      string // keys of `layout`
	block, next string // next "" is a paragraph of three lines
	height      float64
}

// noteLengths are the lengths of the notes in words: one line, four lines and about eight.
var noteLengths = []int{3, 32, 70}

// sweepStep is less than the narrowest range of wrong places in
// spike/031-footnotes-code/out, which is 2pt; most are 14pt to 18pt.
const sweepStep = 1.0

// run prints the block at every position. The sweep starts where the block, about height
// high, its note and the next block fit on the page, and ends where not even a line does.
func (s sweep) run(t *testing.T, noteWords int) (places marks, positions int) {
	t.Helper()
	styles := s.styles
	if styles == "" {
		styles = placeStyles
	}
	src, positions := s.source(0, noteWords)
	return placesOf(t, emitList(t, layoutConfig(t, styles, placeLayout+s.layout), src)), positions
}

// source returns the source of the sweep and the number of its positions, which are numbered
// from first on.
func (s sweep) source(first, noteWords int) (source string, positions int) {
	next := s.next
	if next == "" {
		next = "MkIx " + words(3, 24)
	}
	noteHeight := math.Ceil(float64(noteWords)/7) * (serifLine*noteSize + 2)
	var src strings.Builder
	for h := math.Max(1, areaHeight-s.height-noteHeight-50); h < areaHeight; h += sweepStep {
		text := s.block + "\n\n" + next + "\n\n[^nI]: MkIn " + words(5, noteWords) + " MkIo\n\n{pagebreak}\n\n"
		text = strings.ReplaceAll(text, "NOTE", "MkIm[^nI]")
		text = strings.ReplaceAll(text, "MkI", fmt.Sprintf("Mk%d", first+positions))
		text = strings.ReplaceAll(text, "[^nI]", fmt.Sprintf("[^n%d]", first+positions))
		fmt.Fprintf(&src, "Fill%g\n\n%s", h, text)
		positions++
	}
	return src.String(), positions
}

// wantTogether checks that the marks a and b of every position are on one page, or in one
// column of it.
func wantTogether(t *testing.T, places marks, positions int, a, b, problem string, columns bool) {
	t.Helper()
	var wrong []int
	for i := range positions {
		p, q := places.one(t, fmt.Sprint(i)+a), places.one(t, fmt.Sprint(i)+b)
		if p.page != q.page || columns && columnOf(p) != columnOf(q) {
			wrong = append(wrong, i)
		}
	}
	if len(wrong) > 0 {
		t.Errorf("%s at %d of %d places %gpt apart, the first is number %d and the last %d",
			problem, len(wrong), positions, sweepStep, wrong[0], wrong[len(wrong)-1])
	}
}

// wantSweep checks that the test means something: the marks id are below the filler at the
// first position, and at the top of the next page or column at the last one.
func wantSweep(t *testing.T, places marks, positions int, id string) {
	t.Helper()
	first, last := places.one(t, "0"+id), places.one(t, fmt.Sprint(positions-1)+id)
	if first.page != 1 || first.y < areaTop+30 || last.y > first.y {
		t.Fatalf("the sweep does not reach both sides of the page end: Mk0%s is at %+v and the last one at %+v", id, first, last)
	}
}

const (
	figureCanBreak = placeStyles + "  figure: { keep_together: false }\n"
	keepItems      = placeStyles + "  list_item: { keep_together: true }\n"
)

// Acceptance: near the end of a page a note in a later line of a paragraph or in a list item
// is on the page of its marker. So is every other note that is not a known limit of doc 06.
func TestNoteOnPageOfMarker(t *testing.T) {
	line := func(n int) string { return words(1, 8*n) + " " } // n lines, or a little more
	for _, s := range []sweep{
		{name: "last line of a paragraph", block: line(4) + "NOTE", height: 60},
		{name: "middle line of a paragraph", block: line(3) + "NOTE " + line(4), height: 100},
		{name: "one line", block: "alfa NOTE", height: 14},
		{name: "scope and first-line indent", block: "## x {-}\n\nbravo\n\n\t" + line(3) + "NOTE", height: 90},
		{name: "last line of a list item", block: "- " + line(4) + "NOTE", height: 60},
		{name: "last line of a nested item", block: "1) alfa\n   - " + line(3) + "NOTE", height: 70},
		{name: "paragraph in a list item", block: "- alfa\n\n  " + line(3) + "NOTE", height: 70},
		{name: "list item of one line", block: "- alfa NOTE", height: 14},
		{name: "heading", block: "# Alfa NOTE", height: 90},
		{name: "heading before a list", block: "## Alfa NOTE {-}", next: "- MkIx " + words(3, 30), height: 90},
		{name: "keep_together paragraph", styles: bodyWith("keep_together: true"), block: line(3) + "NOTE " + line(1), height: 70},
		{name: "keep_together list item", styles: keepItems, block: "- " + line(3) + "NOTE " + line(1), height: 70},
		{name: "figure", block: "![alfa NOTE](a.png)", height: 70},
		{name: "figure without keep_together", styles: figureCanBreak, block: "![" + line(2) + "NOTE](a.png)", height: 90},
		{name: "page columns, last line", layout: "  columns: 2\n", block: line(2) + "NOTE", next: "MkIx x", height: 70},
		{name: "page columns, heading", layout: "  columns: 2\n", block: "# Alfa NOTE", next: "MkIx " + words(3, 12), height: 90},
	} {
		for _, n := range noteLengths {
			columns := s.layout != ""
			if columns && n > 32 {
				continue // longer than what a column has room for next to the blocks
			}
			t.Run(fmt.Sprintf("%s, note of %d words", s.name, n), func(t *testing.T) {
				t.Parallel()
				places, positions := s.run(t, n)
				wantSweep(t, places, positions, "m")
				wantTogether(t, places, positions, "m", "n", "the note does not start on the page of its marker", columns)
			})
		}
	}
}

// Acceptance: the same for every line of paragraphs and list items of 3 to 7 lines, with a note
// of one line, and for 3 and 5 lines also one of four. The first line of a paragraph of several lines is a known limit
// (doc 06, Footnotes), so it is left out; that of a list item is not. All sweeps of a block
// are in one document. Each line has its own subtest.
func TestNoteOnPageOfMarkerInEveryLine(t *testing.T) {
	const pitch = 12.66 // of the lines of body: line_gap is 0.17em
	// Every word is 39pt wide, so there is room for a marker of four digits, and not for one
	// more word.
	const word = "elephants "
	for _, tc := range []struct {
		name, marker string
		first        int // line
		perLine      int // words
	}{{"paragraph", "", 2, 5}, {"list item", "- ", 1, 4}} {
		for lines := 3; lines <= 7; lines++ {
			for _, noteWords := range noteLengths[:2] {
				if noteWords > noteLengths[0] && lines != 3 && lines != 5 {
					continue // the length of the block changes little, and the test takes long
				}
				t.Run(fmt.Sprintf("%s of %d lines, note of %d words", tc.name, lines, noteWords), func(t *testing.T) {
					t.Parallel()
					var src strings.Builder
					start := map[int]int{} // number of the first position by the line of the note
					n, positions := 0, 0
					for line := tc.first; line <= lines; line++ {
						at := (line-1)*tc.perLine + 2 // words before the marker
						block := tc.marker + "MkIa " + strings.Repeat(word, at-1) + "elephant NOTE " +
							strings.Repeat(word, lines*tc.perLine-at-1) + "MkIz elephants"
						var text string
						text, positions = sweep{block: block, height: float64(lines) * pitch}.source(n, noteWords)
						src.WriteString(text)
						start[line] = n
						n += positions
					}
					all := placesOf(t, emitList(t, layoutConfig(t, bodyWith("align: left"), placeLayout), src.String()))
					for line := tc.first; line <= lines; line++ {
						t.Run(fmt.Sprintf("note in line %d", line), func(t *testing.T) {
							places := all.part(t, start[line], positions, "a")
							a, m, z := places.one(t, "0a"), places.one(t, "0m"), places.one(t, "0z")
							if math.Abs(m.y-a.y-float64(line-1)*pitch) > 1 || math.Abs(z.y-a.y-float64(lines-1)*pitch) > 1 {
								t.Fatalf("the lines are not as the test needs them: the text starts at %+v, the marker is at %+v and the end at %+v", a, m, z)
							}
							wantSweep(t, places, positions, "m")
							wantTogether(t, places, positions, "m", "n", "the note does not start on the page of its marker", false)
						})
					}
				})
			}
		}
	}
}

// Acceptance: a block with a note in its first line directly after a heading never leaves the
// heading alone at the end of a page. A figure with a note in its caption keeps the drawing
// it had before task 031 there, for the same reason. The note may be on another page (doc 06,
// known limits), but it is printed once.
func TestHeadingNotAloneBeforeNote(t *testing.T) {
	for _, s := range []sweep{
		{name: "paragraph of one line", block: "# MkIh", next: "MkIw NOTE"},
		{name: "paragraph of four lines", block: "# MkIh", next: "MkIw NOTE " + words(3, 30)},
		{name: "level 3", block: "### MkIh", next: "MkIw NOTE " + words(3, 30)},
		{name: "indented paragraph", block: "## MkIh", next: "\tMkIw NOTE " + words(3, 30)},
		{name: "list item of one line", block: "# MkIh", next: "- MkIw NOTE"},
		{name: "list item of four lines", block: "## MkIh", next: "- MkIw NOTE " + words(3, 30)},
		{name: "two headings", block: "# MkIh\n\n## MkIg", next: "MkIw NOTE " + words(3, 30)},
		{name: "figure", block: "# MkIh", next: "![MkIw NOTE](MkIi.png)"},
		{name: "figure without keep_together", styles: figureCanBreak, block: "# MkIh", next: "![MkIw NOTE](MkIi.png)"},
	} {
		s.height = 90
		for _, n := range noteLengths[:2] {
			t.Run(fmt.Sprintf("%s, note of %d words", s.name, n), func(t *testing.T) {
				t.Parallel()
				places, positions := s.run(t, n)
				wantSweep(t, places, positions, "h")
				next := "w"
				if strings.Contains(s.next, "MkIi") {
					next = "i" // the image is the first part of a figure
				}
				wantTogether(t, places, positions, "h", next, "the heading is alone at the end of its page", false)
				for i := range positions {
					places.one(t, fmt.Sprint(i)+"n")
				}
			})
		}
	}
}

// A figure with a note in its caption is in one piece, also when its style does not set
// keep_together. The same figure without a note can break: keep_together works as before.
func TestFigureWithNoteInOnePiece(t *testing.T) {
	caption := "MkIw " + words(1, 24) + " "
	const styles = figureCanBreak + "  caption: { keep_with_next: false }\n"
	places, positions := sweep{styles: styles, block: "![" + caption + "NOTE](MkIi.png)", height: 100}.run(t, 3)
	wantSweep(t, places, positions, "i")
	for _, mark := range []string{"w", "m", "n"} {
		wantTogether(t, places, positions, "i", mark, "Mk"+mark+" is not on the page of the image", false)
	}

	places, positions = sweep{styles: styles, block: "![" + caption + "MkIe](MkIi.png)\n\nalfa NOTE", height: 100}.run(t, 3)
	broken := 0
	for i := range positions {
		if places.one(t, fmt.Sprint(i)+"i").page != places.one(t, fmt.Sprint(i)+"e").page {
			broken++
		}
	}
	if broken == 0 {
		t.Error("a figure without a note and without keep_together never breaks")
	}
}

// A caption that takes half a page or more can break, also with a note (doc 08, How blocks are
// drawn): nothing of it is lost.
func TestLongCaptionWithNote(t *testing.T) {
	for _, n := range []int{160, 420} { // more than half a page, and more than a page
		t.Run(fmt.Sprintf("%d words", n), func(t *testing.T) {
			src := "![Mk0a " + words(1, n/2) + " Mk0b[^n] " + words(3, n/2) + " Mk0c](Mk0i.png)\n\nMk0d x\n\n[^n]: Mk0n x\n"
			places := placesOf(t, emitList(t, layoutConfig(t, placeStyles, placeLayout), src))
			last := place{}
			for _, id := range []string{"0i", "0a", "0b", "0c", "0d"} {
				p := places.one(t, id)
				if p.page < last.page || p.page == last.page && p.y <= last.y || p.y > areaBottom {
					t.Errorf("Mk%s is at %+v, want it on the page and below %+v", id, p, last)
				}
				last = p
			}
			places.one(t, "0n")
		})
	}
}

// A heading with a note takes back the space that it reserves (doc 08, How blocks are drawn):
// in the middle of a page a note moves no text.
func TestNoteMovesNoText(t *testing.T) {
	const src = "Mk0a x\n\n# Mk0b x NOTE\n\nMk0c x NOTE\n\n## Mk0d x NOTE\n\n- Mk0e x NOTE\n\n### Mk0f x NOTE\n\n![Mk0g x NOTE](Mk0i.png)\n\nMk0h x\n"
	cfg := layoutConfig(t, placeStyles, strings.Replace(placeLayout, "height: 400pt", "height: 600pt", 1))
	want := placesOf(t, emitList(t, cfg, strings.ReplaceAll(src, " NOTE", "")))
	withNotes, notes := src, ""
	for i := 0; strings.Contains(withNotes, " NOTE"); i++ {
		withNotes = strings.Replace(withNotes, " NOTE", fmt.Sprintf("[^n%d]", i), 1)
		notes += fmt.Sprintf("\n[^n%d]: x\n", i)
	}
	got := placesOf(t, emitList(t, cfg, withNotes+notes))
	for _, id := range strings.Split("abcdefhi", "") { // g is in a centred line
		p, q := got.one(t, "0"+id), want.one(t, "0"+id)
		if p.page != q.page || math.Abs(p.x-q.x) > 0.02 || math.Abs(p.y-q.y) > 0.02 {
			t.Errorf("Mk0%s is at %+v, without notes at %+v", id, p, q)
		}
	}
}

// INV-BE-3: the gaps of the footnotes come from style.Gap: Gap(body, footnote) above the
// separator, and Gap(footnote, footnote) below it and between two notes.
func TestINV_BE_3_Footnotes(t *testing.T) {
	for _, tc := range []struct {
		name, spacing string
		above, notes  float64 // the two gaps
	}{
		{"base", "", 6, 2},
		{"own spacing", "  footnote: { spacing: { before_same: 3pt, before_other: 11pt, after_same: 5pt, after_other: 40pt } }\n", 17, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := layoutConfig(t, placeStyles+tc.spacing, placeLayout)
			const line, noteLine = serifLine * 10, serifLine * noteSize
			places := placesOf(t, emitList(t, cfg, "a[^a] b[^b] c[^c]\n\n[^a]: Mk0a x\n[^b]: Mk0b x\n[^c]: Mk0c x\n"))
			a, b, c := places.one(t, "0a"), places.one(t, "0b"), places.one(t, "0c")
			for _, between := range []float64{b.y - a.y, c.y - b.y} {
				if math.Abs(between-noteLine-tc.notes) > 0.05 {
					t.Errorf("the lines of two notes are %.2fpt apart, want %.2fpt", between, noteLine+tc.notes)
				}
			}
			// A line with a note fits exactly when the filler, the gap below it (6pt), the line,
			// both gaps around the separator, which has no height, and the note fit.
			limit := areaHeight - 6 - line - tc.above - tc.notes - noteLine
			for _, step := range []float64{-0.5, 0.5} {
				src := fmt.Sprintf("Fill%.2f\n\nMk0m x[^n]\n\n[^n]: Mk0n x\n", limit+step)
				places := placesOf(t, emitList(t, cfg, src))
				want := 1
				if step > 0 {
					want = 2
				}
				if m, n := places.one(t, "0m"), places.one(t, "0n"); m.page != want || n.page != want {
					t.Errorf("%+.1fpt from the limit the line is on page %d and its note on page %d, want %d", step, m.page, n.page, want)
				}
			}
		})
	}
}

// titleCase is a title page of paragraphs with one word each and a note.
type titleCase struct{ paragraphs, noteWords int }

// titleSource returns the source of title page i and of the page after it. The marks are
// Mk<i>a at the start, Mk<i>m at the marker, Mk<i>z at the end, Mk<i>n and Mk<i>o at the ends
// of the note, Mk<i>x on the next page, and Mk<i>t... for the other paragraphs.
func titleSource(i int, c titleCase) string {
	var b strings.Builder
	fmt.Fprintf(&b, "::: {.titlepage}\nMk%da x\n\n", i)
	for j := range c.paragraphs {
		fmt.Fprintf(&b, "Mk%dt%c%c x\n\n", i, 'a'+j/26, 'a'+j%26)
	}
	fmt.Fprintf(&b, "Mk%dm x[^n%d]\n\nMk%dz x\n:::\n\nMk%dx x\n\n[^n%d]: Mk%dn %s Mk%do\n\n", i, i, i, i, i, i, words(i, c.noteWords), i)
	return b.String()
}

// Acceptance: footnotes on a title page give no blank page, whatever the lengths of the text
// and of the notes are. Text and notes that fit are on one page, with the text placed by
// valign in the space above the notes; otherwise nothing is lost.
func TestTitlePageWithNotes(t *testing.T) {
	const paragraph = serifLine*10 + 6 // with the gap after it
	var cases []titleCase
	for paragraphs := 0; paragraphs <= 24; paragraphs += 3 {
		for noteWords := 1; noteWords <= 331; noteWords += 22 {
			cases = append(cases, titleCase{paragraphs, noteWords})
		}
	}
	for _, valign := range []string{"top", "center", "bottom"} {
		t.Run(valign, func(t *testing.T) {
			t.Parallel()
			var src strings.Builder
			for i, c := range cases {
				if i > 0 {
					src.WriteString("{pagebreak}\n\n")
				}
				src.WriteString(titleSource(i, c))
			}
			styles := placeStyles + "  titlepage: { align: left, valign: " + valign + " }\n"
			places := placesOf(t, emitList(t, layoutConfig(t, styles, placeLayout), src.String()))

			start, onePage, more := 1, 0, 0
			var ends [2]float64 // of the space above and below the text on the first single page
			for i, c := range cases {
				at := func(id string) place { return places.one(t, fmt.Sprintf("%d%s", i, id)) }
				name := fmt.Sprintf("%d paragraphs, note of %d words", c.paragraphs+3, c.noteWords)
				first, last, note, noteEnd, next := at("a"), at("z"), at("n"), at("o"), at("x")
				if first.page != start {
					t.Fatalf("%s: the title page starts on page %d, want %d", name, first.page, start)
				}
				end := max(last.page, noteEnd.page)
				if next.page != end+1 {
					t.Errorf("%s: the text after the title page is on page %d, want %d", name, next.page, end+1)
				}
				start = next.page + 1

				before := first
				ids := []string{}
				for j := range c.paragraphs {
					ids = append(ids, fmt.Sprintf("t%c%c", 'a'+j/26, 'a'+j%26))
				}
				for _, id := range append(ids, "m", "z") {
					p := at(id)
					if p.page < before.page || p.page == before.page && p.y < before.y+paragraph-0.1 || p.y > areaBottom {
						t.Fatalf("%s: %s is at %+v, want it on the page and below %+v", name, id, p, before)
					}
					before = p
				}
				if note.page == last.page && note.y < last.y+serifLine*noteSize {
					t.Errorf("%s: the note at %+v overlaps the text at %+v", name, note, last)
				}

				if end > first.page {
					more++
					continue
				}
				onePage++
				above, below := first.y-areaTop, note.y-last.y
				if onePage == 1 {
					ends = [2]float64{above, below}
				}
				var got, want float64
				switch valign {
				case "top":
					got, want = above, ends[0]
				case "bottom":
					got, want = below, ends[1]
				default:
					got, want = above-below, ends[0]-ends[1]
				}
				if math.Abs(got-want) > 0.05 {
					t.Errorf("%s: valign %s gives %.2fpt above and %.2fpt below the text, on the first page %.2fpt and %.2fpt",
						name, valign, above, below, ends[0], ends[1])
				}
			}
			if onePage < 20 || more < 20 {
				t.Errorf("%d title pages have one page and %d more; the test needs both", onePage, more)
			}
		})
	}
}

// A title page without notes that is too tall for one page continues on the next pages (doc 06,
// Title page), whatever it holds: nothing overlaps, nothing is below the text area, and the
// next text starts a new page. Its content grows from about half a page to two pages.
func TestTallTitlePage(t *testing.T) {
	const codeLines = 6
	code := "```\n" + strings.Repeat("x\n", codeLines) + "```"
	elements := append([]string{code, "MkIc x\n\n" + code + "\n\n# MkIg Title head"}, titleElements...)
	for _, tc := range []struct {
		name, styles, layout string
		bottom               float64 // of the text area
		paragraphs           int     // of the first title page
	}{
		{"base margins", "", "page: { width: 300pt, height: 400pt }\n", 400 - 72/2.54*2.5, 2},
		{"uneven margins", placeStyles, "page: { width: 300pt, height: 400pt }\nmargins: { top: 41.3pt, bottom: 37.9pt, left: 43.1pt, right: 38.7pt }\n" +
			"layout: { footer: { center: \"\" } }\n", 400 - 37.9, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var src strings.Builder
			const lengths = 30
			for i := range lengths * len(elements) {
				src.WriteString(positionTitle(fmt.Sprint(i), tc.paragraphs+i/len(elements), elements[i%len(elements)]))
			}
			places := placesOf(t, emitList(t, layoutConfig(t, tc.styles, tc.layout), src.String()))
			for e, element := range elements {
				t.Run(strings.ReplaceAll(element, "\n", " "), func(t *testing.T) {
					onePage, more, wrong := 0, 0, 0
					for n := range lengths {
						id := fmt.Sprint(n*len(elements) + e)
						problem := ""
						last := places.one(t, id+"a")
						first := last.page
						for _, mark := range []string{"b", "c", "d", "e", "g", "h", "y"} {
							if len(places[id+mark]) == 0 {
								continue // not in this element
							}
							p := places.one(t, id+mark)
							least := 8.0 // less than any line, and than a row of the table
							if mark == "y" && e == 0 {
								least = codeLines * 9 // Mkb and Mky are around the code
							}
							// Typst puts a cell of a table higher than its text.
							if p.page < last.page || p.page == last.page && p.y < last.y+least {
								problem += fmt.Sprintf(" Mk%s at %+v is not below the text before it at %+v;", mark, p, last)
							}
							if p.y > tc.bottom+0.1 {
								problem += fmt.Sprintf(" Mk%s at %+v is below the text area, which ends at %.1fpt;", mark, p, tc.bottom)
							}
							last = p
						}
						if next := places.one(t, id+"z"); next.page != last.page+1 {
							problem += fmt.Sprintf(" the next text is on page %d, want page %d;", next.page, last.page+1)
						}
						if last.page == first {
							onePage++
						} else {
							more++
						}
						if problem != "" {
							if wrong++; wrong <= 2 {
								t.Errorf("%d paragraphs:%s", tc.paragraphs+n, problem)
							}
						}
					}
					if wrong > 2 {
						t.Errorf("%d of %d title pages are wrong", wrong, lengths)
					}
					if onePage == 0 || more == 0 {
						t.Errorf("%d title pages have one page and %d more; the test needs both", onePage, more)
					}
				})
			}
		})
	}
}

// The box of a title page with a note, here with a border and a padding, is drawn exactly
// when box and note fit on one page. Otherwise the text has the whole width and height of the
// text area, and continues on the next page if it needs more (doc 06, Title page).
func TestTitlePageBoxWithNote(t *testing.T) {
	const styles = placeStyles + "  titlepage: { align: left, valign: top, border: { width: 2pt }, padding: 5pt }\n"
	const frame = 2 + 5
	const paragraphs = 10
	// The filler and the paragraphs, each with a gap of 6pt after it, and a last paragraph.
	const text = 6 + paragraphs*(serifLine*10+6) + serifLine*10
	const limit = areaHeight - 2*frame - text - 6 - 2 - serifLine*noteSize
	for _, tc := range []struct {
		step float64 // from the limit to the height of the filler
		left float64 // of the text
		last int     // page of the end of the text
	}{
		{-0.5, areaLeft + frame, 1},
		{0.5, areaLeft, 1},
		{2*frame + 1, areaLeft, 2},
	} {
		src := fmt.Sprintf("::: {.titlepage}\nFill%.2f\n\nMk0a x\n\n", limit+tc.step) + strings.Repeat("x\n\n", paragraphs-1) +
			"Mk0z x[^n]\n:::\n\nMk0x x\n\n[^n]: Mk0n x\n"
		places := placesOf(t, emitList(t, layoutConfig(t, styles, placeLayout), src))
		if a := places.one(t, "0a"); a.page != 1 || math.Abs(a.x-tc.left) > 0.05 {
			t.Errorf("%+gpt from the limit: the text starts at %+v, want x = %gpt on page 1", tc.step, a, tc.left)
		}
		if z, n, x := places.one(t, "0z"), places.one(t, "0n"), places.one(t, "0x"); z.page != tc.last || n.page != tc.last || x.page != tc.last+1 {
			t.Errorf("%+gpt from the limit: the text ends on page %d, the note is on page %d and the next text on page %d; want %d, %d and %d",
				tc.step, z.page, n.page, x.page, tc.last, tc.last, tc.last+1)
		}
	}
}

// Acceptance: in a page layout with columns a note is at the bottom of its own column, at
// column width. A note in a .columns div is at the bottom of the page at full text width, or
// at the bottom of the page column that holds the div.
func TestNotesInColumns(t *testing.T) {
	// The page is 30pt wider than that of placeLayout, so that two columns of 5em fit in a page
	// column (D-64).
	const width = areaWidth + 30
	const column = (width - placeColumnGap) / 2
	layout := strings.Replace(placeLayout, "width: 300pt", "width: 330pt", 1)
	// A note of 7 words is wider than a column, and fits on one line of the page.
	note := func(id string) string {
		return "[^" + id + "]: Mk0" + id + " " + words(4, 7) + " Mk0" + id + "e\n"
	}
	const div = "::: {.columns n=2}\nMk0ma[^a]\n\n{colbreak}\n\nMk0mb[^b]\n:::\n\n"
	for _, tc := range []struct {
		name, layout, src string
		left              map[string]float64 // left edge of the note
		width             float64
		oneLine           bool
	}{
		{"page columns", "  columns: 2\n", "Mk0ma[^a]\n\n{colbreak}\n\nMk0mb[^b]\n\n",
			map[string]float64{"a": areaLeft, "b": areaLeft + column + placeColumnGap}, column, false},
		{"div", "", "x\n\n" + div + "y\n\n", map[string]float64{"a": areaLeft, "b": areaLeft}, width, true},
		{"div in page columns", "  columns: 2\n", div, map[string]float64{"a": areaLeft, "b": areaLeft}, column, false},
		{"div in the second page column", "  columns: 2\n", "x\n\n{colbreak}\n\n" + div, map[string]float64{
			"a": areaLeft + column + placeColumnGap, "b": areaLeft + column + placeColumnGap}, column, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			places := placesOf(t, emitList(t, layoutConfig(t, placeStyles, layout+tc.layout), tc.src+note("a")+note("b")))
			lowest := map[float64]float64{} // by the left edge
			for id, left := range tc.left {
				start, end := places.one(t, "0"+id), places.one(t, "0"+id+"e")
				if places.one(t, "0m"+id).page != 1 || start.page != 1 || end.page != 1 {
					t.Fatalf("note %s and its marker are not all on page 1: %+v, %+v", id, start, end)
				}
				if start.x < left || start.x > left+6 { // after the number
					t.Errorf("note %s starts at x = %.1fpt, want its number at %.1fpt", id, start.x, left)
				}
				if end.x > left+tc.width+0.1 || (end.y-start.y < 1) != tc.oneLine {
					t.Errorf("note %s goes from %+v to %+v, want a width of %.1fpt", id, start, end, tc.width)
				}
				lowest[left] = max(lowest[left], end.y)
			}
			// A mark is on the baseline or at the bottom edge of its line.
			for left, y := range lowest {
				if y < areaBottom-serifBottom*noteSize-0.1 || y > areaBottom+0.1 {
					t.Errorf("the last note at x = %.1fpt ends at y = %.1fpt, want the end of the page at %.1fpt", left, y, areaBottom)
				}
			}
		})
	}
}

// In an ordinary paragraph a long note never stops Typst, wherever its marker is (doc 06, known
// limit for very long notes): the text of the paragraph and the note is complete.
func TestLongNoteInParagraph(t *testing.T) {
	var src strings.Builder
	n := 0
	for before := 5; before <= 365; before += 40 {
		for noteWords := 100; noteWords <= 480; noteWords += 38 {
			fmt.Fprintf(&src, "Mk%da %s Mk%dm[^n%d] %s Mk%db\n\n[^n%d]: Mk%dn %s Mk%do\n\n{pagebreak}\n\n",
				n, words(n, before), n, n, words(n+3, 370-before), n, n, n, words(n, noteWords), n)
			n++
		}
	}
	places := placesOf(t, emitList(t, layoutConfig(t, placeStyles, placeLayout), src.String()))
	for i := range n {
		for _, id := range []string{"a", "m", "b", "n", "o"} {
			places.one(t, fmt.Sprint(i)+id)
		}
	}
}

// Acceptance: a footnote in a table header that is repeated on a later page is printed once,
// and the note after it has the next number.
func TestNoteInRepeatedTableHeader(t *testing.T) {
	src := "| Mk0h[^h] | b |\n|---|---|\n" + strings.Repeat("| x | y |\n", 60) + "\n: Mk0c[^c]\n\nMk0t x[^t]\n\n" +
		"[^h]: Mk0n\n[^c]: Mk0o\n[^t]: Mk0p\n"
	places := placesOf(t, emitList(t, layoutConfig(t, placeStyles, placeLayout), src))
	if n := len(places["0h"]); n < 3 {
		t.Fatalf("the header is printed %d times, want it on at least three pages", n)
	}
	for _, id := range []string{"0n", "0o", "0p"} {
		places.one(t, id)
	}
	if h, n := places["0h"][0], places.one(t, "0n"); h.page != n.page {
		t.Errorf("the note of the header is on page %d, the first header on page %d", n.page, h.page)
	}
}
