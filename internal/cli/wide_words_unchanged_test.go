package cli

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// recordWideWords is the variable that makes the tests below write their files. They hold what
// the code printed before task 066, so the flag -update does not change them: a moved word must
// not become the expected one.
const recordWideWords = "PGM_RECORD_WIDE_WORDS"

// positions returns a line of text for every printed line: the page from 1, the bottom edge, the
// left edge of every word and the right edge of the last one in pt, then the words.
func positions(pages []readPage) []string {
	var out []string
	for i, p := range pages {
		for _, l := range p.lines {
			row := fmt.Sprintf("%d %.2f", i+1, l[0].bottom)
			for _, w := range l {
				row += fmt.Sprintf(" %.2f", w.from)
			}
			out = append(out, fmt.Sprintf("%s %.2f | %s", row, l.to(), l.text()))
		}
	}
	return out
}

// samePositions compares two lines of positions. Numbers can differ by rounding.
func samePositions(a, b string) bool {
	placeA, textA, _ := strings.Cut(a, " | ")
	placeB, textB, _ := strings.Cut(b, " | ")
	numbersA, numbersB := strings.Fields(placeA), strings.Fields(placeB)
	if textA != textB || len(numbersA) != len(numbersB) {
		return false
	}
	for i := range numbersA {
		x, errX := strconv.ParseFloat(numbersA[i], 64)
		y, errY := strconv.ParseFloat(numbersB[i], 64)
		if errX != nil || errY != nil || math.Abs(x-y) > 0.02 {
			return false
		}
	}
	return true
}

// wantRecorded compares the positions of all words with those in testdata/wide-words.
func wantRecorded(t *testing.T, name string, pages []readPage) {
	t.Helper()
	got := positions(pages)
	path := filepath.Join("testdata", "wide-words", name+".txt")
	if os.Getenv(recordWideWords) != "" {
		writeFile(t, path, strings.Join(got, "\n")+"\n")
		return
	}
	want := strings.Split(strings.TrimSuffix(readFile(t, path), "\n"), "\n")
	if len(got) != len(want) {
		t.Errorf("%d lines are printed, were %d", len(got), len(want))
	}
	moved := 0
	for i := range min(len(got), len(want)) {
		if !samePositions(got[i], want[i]) {
			if moved++; moved <= 3 { // the others often follow from the first
				t.Errorf("a line has changed (page, bottom, left edges and right edge | text), is\n%s\nwas\n%s", got[i], want[i])
			}
		}
	}
	if moved > 3 {
		t.Errorf("%d of %d lines have changed", moved, len(want))
	}
}

// tableWords returns n words of different lengths, some with markup, that start with word
// number from. All of them fit in a sixth of the text area.
func tableWords(from, n int) string {
	pool := strings.Fields("a of the in and series value measured result table instrument reading average deviation " +
		"12.5 (left) well-known a/b **bold** *slanted* `code` $x^2$")
	out := make([]string, n)
	for i := range out {
		out[i] = pool[(from+i*(1+from%3))%len(pool)]
	}
	return strings.Join(out, " ")
}

// fittingTables is a document with tables in which every word fits its cell. In some of them a
// word fits only because the other columns are narrow, and some have notes and cross a page end.
func fittingTables() string {
	var tables []string
	aligns := []string{":--", "--:", ":-:", "---"}
	row := func(cells ...string) string { return "| " + strings.Join(cells, " | ") + " |\n" }
	for i := range 24 {
		columns := i%6 + 1
		if i%8 == 3 {
			columns = 2 // the table is in a narrow column
		}
		var header, delimiter, first, second []string
		for c := range columns {
			header = append(header, tableWords(i+c, 1+(i+c)%2))
			delimiter = append(delimiter, aligns[(i+c)%len(aligns)])
			first = append(first, tableWords(3*i+c, (5*i+3*c)%[]int{4, 13, 30}[i%3]))
			second = append(second, tableWords(7*i+c, 1))
		}
		table := row(header...) + row(delimiter...) + row(first...) + row(second...) + "\n: " + tableWords(i, 5)
		switch i % 8 {
		case 3:
			table = columnsDiv(2, table)
		case 5:
			table = frameDiv(table)
		case 7:
			table = "- item\n\n  " + strings.ReplaceAll(table, "\n", "\n  ")
		}
		tables = append(tables, table)
	}
	wide := strings.Repeat("measurementresult", 2)
	for i := range 8 {
		tables = append(tables, row("a", tableWords(i, 1), "c", "d")+row(aligns[i%4], aligns[(i+1)%4], "---", "---")+
			row(tableWords(i, 1), wide, tableWords(i+5, 2), "1")+row("1", "x "+wide+" "+tableWords(i, 3), "2", "`"+tableWords(i, 1)[:1]+"`"))
	}
	for i := range 6 {
		tables = append(tables, "{pagebreak}\n\n"+strings.Repeat("Line.\n\n", 26+3*i)+
			row("a", "b[^h"+strconv.Itoa(i)+"]")+row("---", "---")+
			row(tableWords(i, 60)+fmt.Sprintf("[^a%d] ", i)+tableWords(i, 60), tableWords(i, 25)+fmt.Sprintf("[^b%d]", i))+
			row("a", wide)+
			fmt.Sprintf("\n[^h%d]: %s\n\n[^a%d]: %s\n\n[^b%d]: %s", i, tableWords(i, 4), i, tableWords(i, 20), i, tableWords(i, 20)))
	}
	return strings.Join(tables, "\n\n") + "\n"
}

// Acceptance: a table in which every word fits has the same column widths as before. All words
// are at the same places.
func TestIntegrationFittingTablesUnchanged(t *testing.T) {
	realTypst(t)
	dir := elementProject(t, fittingTables(), noFooter, map[string]string{"styles.yml": wideStyles})
	wantRecorded(t, "tables", readBuild(t, dir))
}

// recordedNotoSerif is the font file with which the examples were recorded.
const recordedNotoSerif = "9d7583b7dc9e812afd32a14280c5cac3160012efe50c8d08938f4fea266ff67f"

// Acceptance: both examples have the same words at the same places as before. With their own
// font this is checked only where it is the recorded version of Noto Serif. With a font that is
// embedded in Typst it is checked everywhere. examples/presentation is newer than the recording.
func TestIntegrationExamplesUnchanged(t *testing.T) {
	realTypst(t)
	for _, ex := range examples {
		if ex.name == "presentation" {
			continue
		}
		t.Run(ex.name, func(t *testing.T) {
			t.Parallel()
			if sum := fmt.Sprintf("%x", sha256.Sum256([]byte(notoSerifRegular(t)))); sum != recordedNotoSerif {
				t.Skip("Noto Serif is not the version with which the places were recorded; they are checked with the embedded font only")
			}
			wantRecorded(t, ex.name, readPDF(t, buildExample(t, copyExample(t, ex.name))))
		})
		t.Run(ex.name+" with an embedded font", func(t *testing.T) {
			t.Parallel()
			dir := copyExample(t, ex.name)
			for name, change := range map[string][2]string{
				"pgm.yml":    {"fonts: { paths: [fonts] }", "fonts: { ignore_system: true }"},
				"styles.yml": {`"Noto Serif"`, `"Libertinus Serif"`},
			} {
				path := filepath.Join(dir, name)
				text := readFile(t, path)
				if strings.Count(text, change[0]) != 1 {
					t.Fatalf("%s does not have %q once", name, change[0])
				}
				writeFile(t, path, strings.Replace(text, change[0], change[1], 1))
			}
			wantRecorded(t, ex.name+"-embedded-font", readPDF(t, buildExample(t, dir)))
		})
	}
}

// Acceptance: the places that are not in scope print as before: headings, the table of
// contents, the lists of figures and tables, the index, the bibliography, a header with
// {chapter} and code blocks (doc 03, Words wider than the line, Known limits). So do formulas,
// which are never broken. Every place has a word that is too wide. The page has a wide right
// margin, because pdftotext leaves out a word that ends outside the page.
func TestIntegrationWideWordsNotCovered(t *testing.T) {
	realTypst(t)
	const captions = "captions and index term" // change with the task, so they are not compared
	places := []struct{ name, source string }{
		{"contents", "{toc}"},
		{"list of figures", "{lof}"},
		{"list of tables", "{lot}"},
		{"heading", "# x " + wideWord},
		{"header", "text"},
		{"heading of level 2 with code", "## x " + wideCode},
		{"code block", "```\nx " + wideFile + "\n```"},
		{"code block in a list item", "- a\n\n  ```\n  x " + wideFile + "\n  ```"},
		{"formula", "x $\"" + wideWord + "\"$ y\n\n$$ \"" + wideWord + "\" $$"},
		{captions, "![x " + wideWord + "](fig.png)\n\n| a |\n|---|\n| b |\n\n: x " + wideWord + "\n\n[" + wideWord + "]{.idx} [@a]"},
		{"index", "{index}"},
		{"bibliography", "{bibliography}"},
	}
	var src []string
	for _, p := range places {
		src = append(src, p.source)
	}
	// All text has the same size, so that wideWord is too wide in every place.
	styles := "styles:\n"
	for _, name := range []string{"body", "h1", "h2", "toc_1", "toc_2", "bibliography", "header"} {
		styles += "  " + name + ": { bold: false, align: left, font: { family: \"Libertinus Serif\", size: 11pt } }\n"
	}
	dir := bibProject(t, "en", "ieee", strings.Join(src, "\n\n{pagebreak}\n\n")+"\n", map[string]string{
		"refs.bib":   "@misc{a, author = {Alfa, Anna}, title = {First}, year = {2001}, url = {" + wideAddress + "}}\n",
		"styles.yml": styles,
		"layout.yml": fmt.Sprintf("page: { width: 1000pt, height: 842pt }\nmargins: { right: %.2fpt }\n", 1000-pageRight) +
			"layout:\n  footer: { center: \"\" }\n  header: { left: \"{chapter}\", first_page: same }\n",
	})
	pages := readBuild(t, dir)
	if len(pages) != len(places) {
		t.Fatalf("%d pages, want one for each of the %d places", len(pages), len(places))
	}
	for i, p := range places {
		if p.name == captions {
			pages[i].lines = nil
			continue
		}
		outside := false
		for _, l := range pages[i].lines {
			inHeader := l[0].bottom < pageTop
			outside = outside || l.to() > pageRight+5 && inHeader == (p.name == "header")
		}
		if !outside {
			t.Errorf("%s: no word goes past the right edge, as the known limit says:\n%s", p.name, textOf(pages[i].lines))
		}
	}
	wantRecorded(t, "not-covered", pages)
}
