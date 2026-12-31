package cli

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// Tests for task 066: a word that is wider than its line, column or cell breaks and stays
// inside it (doc 03, Words wider than the line; doc 08, section of the same name; D-72).
// Words at the limit are in wide_words_limit_test.go, and what must not change is in
// wide_words_unchanged_test.go. Footnotes near the end of a page are in internal/emit.

// Words that are wider than the text area of an A4 page and have no place where Typst breaks
// by itself, except in the first part of the address. They have no full stop or comma that
// could hang over the right edge at a break, except for the one in wideFile.
var (
	wideWord    = strings.Repeat("measurementresults", 6)
	wideAddress = "https://example.org/" + strings.Repeat("abcdefghijklmnopqrstuvwxyz", 5)
	wideFile    = strings.Repeat("series_results_file", 5) + ".csv"
	wideCode    = "`" + wideFile + "`"
)

const (
	wideStyles = "styles:\n  body: { font: { family: \"Libertinus Serif\" } }\n" +
		"  frame: { based_on: body, kind: box, border: { width: 1pt }, padding: 10pt, valign: top }\n" +
		"  right: { based_on: body, align: right }\n"
	wideFrame = 11.0 // border and padding of the style frame
	wideStep  = 13.2 // layout.indent_step, the offset of a quote
	wideGap   = 16.5 // between columns: 1.5em
)

// span is an area between a left and a right edge in pt.
type span struct{ left, right float64 }

func (s span) inset(left, right float64) span { return span{s.left + left, s.right - right} }

// columns returns the areas of n columns in s.
func (s span) columns(n int) []span {
	width := (s.right - s.left - float64(n-1)*wideGap) / float64(n)
	out := make([]span, n)
	for i := range out {
		left := s.left + float64(i)*(width+wideGap)
		out[i] = span{left, left + width}
	}
	return out
}

// fencedDiv returns a div with a fence that is longer than those in its content.
func fencedDiv(attributes, content string) string {
	fence := ":::"
	for strings.Contains(content, fence) {
		fence += ":"
	}
	return fence + " {" + attributes + "}\n" + content + "\n" + fence
}

func columnsDiv(n int, content string) string {
	return fencedDiv(fmt.Sprintf(".columns n=%d", n), content)
}

func frameDiv(content string) string { return fencedDiv(".frame", content) }

// readPage is a page of a PDF in both forms that the tests need: words with their boxes, and
// the text in the order of the PDF. pdftotext leaves a word that ends outside the page out of
// both.
type readPage struct {
	lines []pdfLine
	raw   string
}

// readPDF returns the pages of a PDF. The test is skipped without pdftotext.
func readPDF(t *testing.T, pdf string) []readPage {
	t.Helper()
	lines := pdfPages(t, pdf)
	out, err := exec.Command("pdftotext", "-raw", "-enc", "UTF-8", pdf, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	texts := strings.Split(strings.TrimSuffix(string(out), "\f"), "\f")
	if len(texts) != len(lines) {
		t.Fatalf("%d pages with text, %d with words", len(texts), len(lines))
	}
	pages := make([]readPage, len(lines))
	for i := range pages {
		pages[i] = readPage{lines[i], texts[i]}
	}
	return pages
}

// readBuild builds a project without messages and reads its PDF.
func readBuild(t *testing.T, dir string) []readPage {
	t.Helper()
	if stderr := build(t, ExitOK, dir); stderr != "" {
		t.Errorf("messages:\n%s", stderr)
	}
	return readPDF(t, filepath.Join(dir, "build", "document.pdf"))
}

// short shortens a long text for a message.
func short(s string) string {
	if r := []rune(s); len(r) > 60 {
		return fmt.Sprintf("%s...%s (%d characters)", string(r[:30]), string(r[len(r)-20:]), len(r))
	}
	return s
}

// wantInside checks that every word on the page is inside one of the areas: that with the
// nearest left edge.
func wantInside(t *testing.T, page readPage, areas []span) {
	t.Helper()
	const tolerance = 0.1
	for _, l := range page.lines {
		for _, w := range l {
			area := areas[0]
			for _, a := range areas[1:] {
				if a.left <= w.from+tolerance {
					area = a
				}
			}
			if w.from < area.left-tolerance || w.to > area.right+tolerance {
				t.Errorf("%q goes from %.1fpt to %.1fpt, outside its area from %.1fpt to %.1fpt",
					short(w.text), w.from, w.to, area.left, area.right)
			}
		}
	}
}

// breakCharacters could be put into a word to break it and would stay in the text of the PDF:
// soft hyphen, zero width space, non-joiner and joiner, word joiner, byte order mark and object
// replacement character.
const breakCharacters = "\u00ad\u200b\u200c\u200d\u2060\ufeff\ufffc"

// wantWords checks that the page has every word in one piece apart from line ends, so nothing
// is missing and a break adds nothing, not even a hyphen or a space.
func wantWords(t *testing.T, page readPage, words []string) {
	t.Helper()
	text := strings.ReplaceAll(page.raw, "\n", "")
	for _, w := range words {
		if !strings.Contains(text, w) {
			t.Errorf("the text of the page does not have the complete word %q:\n%s", short(w), page.raw)
		}
		text = strings.Replace(text, w, " ", 1)
	}
	if i := strings.IndexAny(page.raw, breakCharacters); i >= 0 {
		r, _ := utf8.DecodeRuneInString(page.raw[i:])
		t.Errorf("the text of the page has the character %U, which is not in the source", r)
	}
}

// widePlace is a page with one or more words that are too wide for their place.
type widePlace struct {
	name, source string
	areas        []span
	words        []string // that must be complete, as printed
	whole        []string // references, citations and formulas, as printed, that must not be broken
	layout       string   // page layout, "" for the default
	fills        bool     // each line but the last goes up to the right edge
	check        func(t *testing.T, page readPage)
}

const caseTwoWords = "MeasuredValueMillimetres StandardDeviation InstrumentIdentifier"

func widePlaces() []widePlace {
	page := span{pageLeft, pageRight}
	one := []span{page}
	framed := page.inset(wideFrame, wideFrame)
	two := page.columns(2)
	inBoth := func(left, right float64) []span {
		return []span{two[0].inset(left, right), two[1].inset(left, right)}
	}
	list := func(words ...string) []string { return words }
	table := func(cell string) string { return "| a | " + cell + " |\n|---|---|\n| 1 | 2 |" }
	small := table("b") + "\n\n: x "

	six := strings.Fields(caseTwoWords + " " + caseTwoWords)
	const delimiter, last = "\n|---|---|---|---|---|---|\n", "| 1 | 2 | 3 | 4 | 5 | 6 |"
	header := "| " + strings.Join(six, " | ") + " |" + delimiter + last
	code := "| a | a | a | a | a | a |" + delimiter + "| `" + strings.Join(six, "` | `") + "` |\n" + last

	marked := strings.Repeat("measure**mentres**ults*file*name", 5)
	cyrillic := strings.Repeat("измервателнирезултати", 6)
	combining := strings.Repeat("е\u0301и\u0300o\u0323", 60)
	var notedSource, notes string
	for i := range 12 {
		notedSource += fmt.Sprintf("measurement[^m%d]", i)
		notes += fmt.Sprintf("[^m%d]: remark\n", i)
	}

	// The parts of these words fit on a line of the layout narrow, but the words do not.
	narrow := []span{{30, 176.5}}
	const (
		part    = "measurementresults"
		citable = "measurementresultsoffirstseries" // fits, but not together with a citation
		address = "https://ex.org/abcdefghijklmnopqrst$x$,series"
		cited   = "MeasuredV[@alfa]Value"
		linked  = "MeasuredV{@eq:a}Value"
	)
	printed := strings.NewReplacer("[@alfa]", "[1]", "{@eq:a}", "(0.1)", "$x$", "𝑥").Replace
	fiveCells := func(cell string) string {
		return "|" + strings.Repeat(" "+cell+" |", 5) + "\n|---|---|---|---|---|\n| 1 | 2 | 3 | 4 | 5 |"
	}
	five := func(s string) []string { return []string{s, s, s, s, s} }

	return []widePlace{
		// Cases 1 to 6 of the task.
		{name: "1 paragraph", source: "x " + wideAddress + " end", areas: one, words: list(wideAddress), fills: true},
		{name: "2 table header", source: header, areas: one, check: wantSixCells},
		{name: "3 figure caption", source: "![x " + wideAddress + "](fig.png)", areas: one, words: list(wideAddress)},
		{name: "3 table caption", source: small + wideAddress, areas: one, words: list(wideAddress)},
		{name: "4 footnote", source: "Text[^a].\n\n[^a]: x " + wideAddress, areas: one, words: list(wideAddress)},
		{name: "5 list item", source: "- x " + wideAddress, areas: one, words: list(wideAddress), fills: true},
		{name: "5 list item, first word", source: "- " + wideWord, areas: one, words: list(wideWord)},
		{name: "5 nested list item", source: "1. a\n   1. " + wideWord, areas: one, words: list(wideWord)},
		{name: "6 code in paragraph", source: "x " + wideCode, areas: one, words: list(wideFile), fills: true},
		{name: "6 code in list item", source: "- x " + wideCode, areas: one, words: list(wideFile), fills: true},
		{name: "6 code in figure caption", source: "![x " + wideCode + "](fig.png)", areas: one, words: list(wideFile)},
		{name: "6 code in table caption", source: small + wideCode, areas: one, words: list(wideFile)},
		{name: "6 code in footnote", source: "Text[^b].\n\n[^b]: x " + wideCode, areas: one, words: list(wideFile)},
		{name: "6 code in cells", source: code, areas: one, check: wantSixCells},

		// Columns.
		{name: "columns div, paragraph", areas: two, words: list(wideWord, wideWord), fills: true,
			source: columnsDiv(2, "x "+wideWord+"\n\n{colbreak}\n\nx "+wideWord)},
		{name: "columns div, three columns", source: columnsDiv(3, "x "+wideWord), areas: page.columns(3), words: list(wideWord), fills: true},
		{name: "columns div, list item", source: columnsDiv(2, "- "+wideWord), areas: two, words: list(wideWord)},
		{name: "columns div, figure", source: columnsDiv(2, "![x "+wideWord+"](fig.png)"), areas: two, words: list(wideWord)},
		{name: "columns div, table", source: columnsDiv(2, table(wideWord)+"\n\n: x "+wideAddress), areas: two, words: list(wideWord, wideAddress)},
		{name: "columns div, footnote", source: columnsDiv(2, "Text[^c].") + "\n\n[^c]: x " + wideAddress, areas: one, words: list(wideAddress)},
		{name: "columns div, box", source: columnsDiv(2, frameDiv("x "+wideWord)), areas: inBoth(wideFrame, wideFrame), words: list(wideWord), fills: true},
		{name: "columns div, quote", source: columnsDiv(2, "> x "+wideWord), areas: inBoth(wideStep, 0), words: list(wideWord), fills: true},
		{name: "page of two columns", layout: "two", areas: two, words: list(wideWord, wideFile, wideAddress),
			source: "x " + wideWord + "[^e]\n\n- " + wideCode + "\n\n[^e]: x " + wideAddress},
		{name: "page of two columns, quote and table", layout: "two", areas: two, words: list(wideWord, wideFile, wideAddress),
			source: "> x " + wideWord + "\n\n" + table(wideCode) + "\n\n: x " + wideAddress},
		{name: "page of two columns, box", layout: "two", areas: inBoth(wideFrame, wideFrame), words: list(wideWord), source: frameDiv("x " + wideWord), fills: true},
		{name: "page of two columns, columns div", layout: "two", areas: two[0].columns(2), words: list(wideWord), source: columnsDiv(2, "x "+wideWord), fills: true},
		{name: "page of another size", layout: "small", areas: []span{{30, 290}}, words: list(wideWord, wideAddress),
			source: "x " + wideWord + "[^f]\n\n[^f]: x " + wideAddress},

		// Boxes, quotes, list items and title pages, also nested.
		{name: "box", source: frameDiv("x " + wideWord), areas: []span{framed}, words: list(wideWord), fills: true},
		{name: "box, list item", source: frameDiv("- " + wideWord), areas: []span{framed}, words: list(wideWord)},
		{name: "box, table", source: frameDiv(table(wideWord) + "\n\n: x " + wideAddress), areas: []span{framed}, words: list(wideWord, wideAddress)},
		{name: "box, figure", source: frameDiv("![x " + wideAddress + "](fig.png)"), areas: []span{framed}, words: list(wideAddress)},
		{name: "box in box", source: frameDiv(frameDiv("x " + wideWord)), areas: []span{framed.inset(wideFrame, wideFrame)}, words: list(wideWord), fills: true},
		{name: "box, columns div", source: frameDiv(columnsDiv(2, "x "+wideWord)), areas: framed.columns(2), words: list(wideWord), fills: true},
		{name: "columns div in columns div", source: columnsDiv(2, columnsDiv(2, "x "+wideWord)), areas: two[0].columns(2), words: list(wideWord), fills: true},
		{name: "columns, box, columns", source: columnsDiv(2, frameDiv(columnsDiv(2, "x "+wideWord))),
			areas: two[0].inset(wideFrame, wideFrame).columns(2), words: list(wideWord), fills: true},
		{name: "quote", source: "> x " + wideAddress, areas: []span{page.inset(wideStep, 0)}, words: list(wideAddress), fills: true},
		{name: "quote in quote", source: "> > x " + wideAddress, areas: []span{page.inset(2*wideStep, 0)}, words: list(wideAddress), fills: true},
		{name: "quote, list item", source: "> - " + wideWord, areas: []span{page.inset(wideStep, 0)}, words: list(wideWord)},
		{name: "list item, second paragraph", source: "- a\n  - b\n\n    x " + wideWord, areas: one, words: list(wideWord)},
		{name: "list item, box", source: "- ::: {.frame}\n  x " + wideWord + "\n  :::", areas: []span{page.inset(0, wideFrame)}, words: list(wideWord)},
		{name: "list item, table", areas: one, words: list(wideWord, wideAddress),
			source: "- a\n\n  | a | " + wideWord + " |\n  |---|---|\n  | 1 | 2 |\n\n  : x " + wideAddress},
		{name: "first-line indent", source: "\t" + wideWord, areas: one, words: list(wideWord)},
		{name: "align right", source: fencedDiv(".right", "x "+wideWord), areas: one, words: list(wideWord), fills: true},
		{name: "title page", source: fencedDiv(".titlepage", "x "+wideAddress+"\n\n- "+wideWord), areas: one, words: list(wideAddress, wideWord)},
		{name: "title page, footnote", source: fencedDiv(".titlepage", "x "+wideWord+"[^d]") + "\n\n[^d]: x " + wideAddress, areas: one, words: list(wideWord, wideAddress)},
		{name: "title page, columns div", source: fencedDiv(".titlepage", columnsDiv(2, "x "+wideWord)), areas: two, words: list(wideWord)},

		// What the word is made of and what is next to it.
		{name: "Cyrillic", source: "x " + cyrillic, areas: one, words: list(cyrillic), fills: true},
		{name: "combining marks", areas: one, words: list(combining, combining, combining), check: wantMarksWithLetters,
			source: "x " + combining + "\n\nxi " + combining + "\n\nxm " + combining},
		{name: "emphasis inside", source: "x " + marked, areas: one, words: list(strings.ReplaceAll(marked, "*", "")), fills: true},
		{name: "code joined to text", source: "x " + strings.Repeat("file`name_csv`and", 8), areas: one, words: list(strings.Repeat("filename_csvand", 8)), fills: true},
		{name: "word in quotation marks", source: "x \"" + wideWord + "\" and (\"" + wideWord + "\")", areas: one, words: list(wideWord, wideWord)},
		{name: "quotation marks inside", source: "x " + strings.Repeat("ab\"", 80) + "c", areas: one, check: wantNoBreakAtQuotes},
		{name: "footnote mark after the word", source: "x " + wideWord + "[^g] y\n\n[^g]: z", areas: one, words: list(wideWord)},
		{name: "footnote marks inside", source: "x " + notedSource + "\n\n" + notes, areas: one, check: wantNoMarkAtLineStart},
		{name: "citations next to the word", areas: one, words: list(wideWord, wideWord, wideWord),
			source: "x " + wideWord + "[@alfa]\n\n[@alfa]" + wideWord + "\n\n- x [@alfa] " + wideWord + " y"},
		{name: "citation inside", source: "x " + wideWord + "[@alfa]" + wideWord, areas: one, words: list(wideWord, wideWord)},
		{name: "formula and reference next to the word", areas: one, words: list(wideWord, wideWord),
			source: "x " + wideWord + "$x$\n\nx {@eq:a}" + wideWord + "\n\n$$ x $$ {#eq:a}"},

		// Words that are too wide only as a whole, with a reference, a citation or a formula.
		{name: "reference between parts that fit", layout: "narrow", areas: narrow, fills: true,
			source: "x " + part + "{@eq:a}" + part, words: list(part + "(0.1)" + part), whole: list("(0.1)")},
		{name: "reference in cells", areas: one, check: wantInFiveCells,
			source: fiveCells(linked), words: five(printed(linked)), whole: five("(0.1)")},
		{name: "citation between parts that fit", layout: "narrow", areas: narrow, fills: true,
			source: "x " + part + "[@alfa]" + part, words: list(part + "[1]" + part), whole: list("[1]")},
		{name: "citation in cells", areas: one, check: wantInFiveCells,
			source: fiveCells(cited), words: five(printed(cited)), whole: five("[1]")},
		{name: "word that fits only without its citation", layout: "narrow", areas: narrow,
			source: citable + "[@alfa], y", words: list(citable + "[1],"), whole: list("[1]")},
		{name: "address with a formula, justified", layout: "narrow", areas: narrow,
			source: "- " + address, words: list(printed(address)), whole: list("𝑥")},
		{name: "address with a formula, left", layout: "narrow", areas: narrow,
			source: fencedDiv(".left", "- "+address), words: list(printed(address)), whole: list("𝑥")},
	}
}

// wantInFiveCells checks a table with five equal columns: every word is inside its own cell.
func wantInFiveCells(t *testing.T, page readPage) {
	t.Helper()
	const (
		line, inset = 0.5, 5.0
		pitch       = (pageRight - pageLeft - line) / 5
	)
	cells := make([]span, 5)
	for i := range cells {
		left := pageLeft + line/2 + float64(i)*pitch
		cells[i] = span{left + inset, left + pitch - inset}
	}
	// The caption is only a number, centred on the table.
	page.lines = slices.DeleteFunc(slices.Clone(page.lines), func(l pdfLine) bool { return l[0].text == "Table" })
	wantInside(t, page, cells)
}

// wantWhole checks that the page has each of the texts on one line, as often as it is in the list.
func wantWhole(t *testing.T, page readPage, texts []string) {
	t.Helper()
	text := page.raw
	for _, s := range texts {
		if !strings.Contains(text, s) {
			t.Errorf("%q is broken or missing:\n%s", s, page.raw)
		}
		text = strings.Replace(text, s, " ", 1)
	}
}

// wantSixCells checks a table with six equal columns that has the words of case 2 in one row
// and 1 to 6 in the last one: every word is complete in its own cell.
func wantSixCells(t *testing.T, page readPage) {
	t.Helper()
	const (
		line, inset = 0.5, 5.0
		pitch       = (pageRight - pageLeft - line) / 6
	)
	left := func(column int) float64 { return pageLeft + line/2 + inset + float64(column)*pitch }
	rows := len(page.lines) - 1
	if got := lineText(page.lines[rows]); got != "1 2 3 4 5 6" {
		t.Fatalf("the last row is %q, want 1 to 6", got)
	}
	for i, n := range page.lines[rows] {
		wantPt(t, fmt.Sprintf("start of column %d", i+1), n.from, left(i))
	}
	got := make([]string, 6)
	for _, l := range page.lines[:rows] {
		if l[0].text == "Table" {
			continue // the caption, which is only a number
		}
		for _, w := range l {
			column := min(max(int((w.from-left(0)+0.1)/pitch), 0), 5)
			if end := left(column) + pitch - 2*inset; w.to > end+0.1 {
				t.Errorf("%q in column %d goes to %.1fpt, want at most %.1fpt, the end of the cell", w.text, column+1, w.to, end)
			}
			got[column] += w.text
		}
	}
	for i, word := range strings.Fields(caseTwoWords + " " + caseTwoWords) {
		if text := strings.TrimPrefix(got[i], "a"); text != word { // "a" is the header above the code
			t.Errorf("column %d has the text %q, want %q", i+1, text, word)
		}
	}
}

// wantMarksWithLetters checks that no printed line starts with a combining mark.
func wantMarksWithLetters(t *testing.T, page readPage) {
	t.Helper()
	if len(page.lines) < 6 {
		t.Errorf("%d lines, want at least two for each of the three words", len(page.lines))
	}
	for _, l := range strings.Split(page.raw, "\n") {
		if r, _ := utf8.DecodeRuneInString(l); unicode.Is(unicode.M, r) {
			t.Errorf("a line starts with the combining mark %U, without its letter", r)
		}
	}
}

// quotationMarks are those that Typst can print for ", for use in a regular expression too.
const quotationMarks = "\"\u201c\u201d\u201e"

// wantNoBreakAtQuotes checks the known limit of doc 03 in a word that has a quotation mark
// after every second letter.
func wantNoBreakAtQuotes(t *testing.T, page readPage) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(page.raw), "\n")
	if len(lines) < 2 {
		t.Errorf("%d lines, want at least 2", len(lines))
	}
	for i, l := range lines {
		first, _ := utf8.DecodeRuneInString(l)
		last, _ := utf8.DecodeLastRuneInString(l)
		if strings.ContainsRune(quotationMarks, first) || i < len(lines)-1 && strings.ContainsRune(quotationMarks, last) {
			t.Errorf("line %d breaks next to a quotation mark: %q", i+1, short(l))
		}
	}
	text := regexp.MustCompile("["+quotationMarks+"]").ReplaceAllString(strings.Join(lines, ""), `"`)
	if want := "x " + strings.Repeat("ab\"", 80) + "c"; text != want {
		t.Errorf("the text is %q, want %q", text, want)
	}
}

// wantNoMarkAtLineStart checks a word of letters with marks of footnotes inside: none of them
// starts a line, away from the text that it belongs to. The word has "measurement" and a mark
// 12 times.
func wantNoMarkAtLineStart(t *testing.T, page readPage) {
	t.Helper()
	var word string
	for _, l := range page.lines {
		if strings.Contains(l.text(), "remark") {
			if want := "x" + strings.Repeat("measurement#", 12); word != want {
				t.Errorf("the text is %q, want %q, with a number for each #", word, want)
			}
			return
		}
		if text := l.text(); text[0] >= '0' && text[0] <= '9' && l.from() < pageLeft+1 {
			t.Errorf("a line starts with the mark of a footnote: %q", short(text))
		}
		word += regexp.MustCompile(`[0-9]+`).ReplaceAllString(strings.Join(strings.Fields(l.text()), ""), "#")
	}
	t.Error("the notes are not on the page")
}

// wantFilled checks that every line in an area except the last one goes up to the right edge.
// So the word starts on the line of the text before it. The area must have one block.
func wantFilled(t *testing.T, page readPage, areas []span) {
	t.Helper()
	const most = 12.0 // pt; wider than the widest letter
	for i, a := range areas {
		var lines []pdfLine
		for _, l := range page.lines {
			var part pdfLine
			for _, w := range l {
				if w.from >= a.left-0.1 && (i == len(areas)-1 || w.from < areas[i+1].left-0.1) {
					part = append(part, w)
				}
			}
			if len(part) > 0 {
				lines = append(lines, part)
			}
		}
		for j, l := range lines {
			if j < len(lines)-1 && l.to() < a.right-most {
				t.Errorf("line %d ends at %.1fpt, want it filled up to %.1fpt: %q", j+1, l.to(), a.right, short(l.text()))
			}
		}
	}
}

// Acceptance: in paragraphs, list items, captions, footnotes and table cells, also as inline
// code, every part of a word that is too wide is inside the text area, column or cell, and no
// character is missing or added. The same in columns, boxes, quotes and title pages, and for
// words in Cyrillic and with combining marks, emphasis, code, quotation marks, notes, citations,
// references and formulas. Every place has a page of its own in one document.
func TestIntegrationWideWords(t *testing.T) {
	realTypst(t)
	places := widePlaces()
	var src strings.Builder
	layout := ""
	for i, p := range places {
		switch {
		case p.layout != "":
			src.WriteString("{layout " + p.layout + "}\n\n")
		case layout != "":
			src.WriteString("{layout default}\n\n")
		case i > 0:
			src.WriteString("{pagebreak}\n\n")
		}
		layout = p.layout
		src.WriteString(p.source + "\n\n")
	}
	src.WriteString("{pagebreak}\n\n{bibliography}\n")
	dir := bibProject(t, "en", "ieee", src.String(), map[string]string{
		"refs.bib":   "@misc{alfa, author = {Alfa, Anna}, title = {First}, year = {2001}}\n",
		"styles.yml": wideStyles + "  left: { based_on: body, align: left }\n",
		"layout.yml": "layout:\n  footer: { center: \"\" }\n  page_layouts:\n    two: { columns: 2 }\n" +
			"    small: { page: { width: 320pt, height: 400pt }, margins: { left: 30pt, right: 30pt } }\n" +
			// The wide margin keeps a word that sticks out on the page, where pdftotext sees it.
			"    narrow: { page: { width: 400pt }, margins: { left: 30pt, right: 223.5pt } }\n",
	})
	pages := readBuild(t, dir)
	if len(pages) != len(places)+1 {
		t.Fatalf("%d pages, want one for each of the %d places and the bibliography", len(pages), len(places))
	}
	for i, p := range places {
		t.Run(p.name, func(t *testing.T) {
			wantInside(t, pages[i], p.areas)
			wantWords(t, pages[i], p.words)
			wantWhole(t, pages[i], p.whole)
			if p.fills {
				wantFilled(t, pages[i], p.areas)
			}
			if p.check != nil {
				p.check(t, pages[i])
			}
		})
	}
}
