package cli

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 031: footnotes as they are printed (doc 06, Footnotes; D-59). Their places
// near the end of a page, on title pages and in columns are tested in internal/emit, in
// notes_place_test.go. pdftotext gives the number of a note as a part of the word next to
// it: "alfa1" is alfa with the marker 1, and "1Note" the start of the note 1.

// noLeader has a header with {chapter} and a table of contents without dots.
const noLeader = "layout: { header: { left: \"ch: {chapter}\", first_page: same }, footer: { center: \"\" }, toc: { leader: none } }\n"

// noteStyle is the style footnote with a size and a colour that no other text has.
const noteStyle = "  footnote: { font: { size: 8pt, color: \"#ff0000\" } }\n"

// Acceptance: the text of a footnote is at the bottom of the page in the style footnote, below
// the separator of Typst, and the marker is a superscript number after the text.
func TestIntegrationFootnote(t *testing.T) {
	realTypst(t)
	long := strings.Join(captionWords("w", 40), " ")
	dir := elementProject(t, "alfa[^a] bravo[^b].\n\nNote plain\n\n[^b]: "+long+"\n[^a]: Note *plain*\n", noFooter,
		map[string]string{"styles.yml": serif10 + noteStyle})
	lines := printed(t, dir, "document.pdf")
	wantLines(t, lines, "alfa1 bravo2.", "Note plain", "1Note plain")

	const noteLine, between = lineHeight * 0.8, 0.17 * 8 // line_gap
	last := lines[len(lines)-1]
	if b := last[0].bottom; b < pageBottom-4 || b > pageBottom+2 {
		t.Errorf("the last note ends at %.1fpt, want the end of the text area at %.1fpt", b, pageBottom)
	}
	second := findText(t, lines, "2w0001")
	first := findText(t, lines, "1Note plain")
	if d := second[0].bottom - first[0].bottom; math.Abs(d-noteLine-2) > 0.1 {
		t.Errorf("the notes are %.2fpt apart, want %.2fpt", d, noteLine+2)
	}
	if d := last[0].bottom - second[0].bottom; d < noteLine || math.Mod(d+0.1, noteLine+between) > 0.2 {
		t.Errorf("the lines of the second note span %.2fpt, want a multiple of %.2fpt", d, noteLine+between)
	}
	wantPt(t, "start of the other lines of a note", last.from(), pageLeft) // no hanging indent
	wantPt(t, "start of the first note", first.from(), pageLeft)
	body := findText(t, lines, "Note plain")
	if got, want := first[1].to-first[1].from, 0.8*(body[1].to-body[1].from); math.Abs(got-want) > 0.6 { // it is italic
		t.Errorf("the word plain is %.2fpt wide in the note, want about %.2fpt, as in 8pt text", got, want)
	}

	img := renderBuild(t, dir)
	ink := pixelBox(img, isRed)
	if ink.top < first[0].bottom-12 || ink.bottom > pageBottom+0.5 {
		t.Errorf("text in the colour of the notes goes from %.1fpt to %.1fpt, want only the notes", ink.top, ink.bottom)
	}
	separators := rules(img)
	if len(separators) != 1 {
		t.Fatalf("%d lines above the notes, want 1", len(separators))
	}
	s := separators[0]
	wantPixels(t, "start of the separator", s.left, pageLeft)
	wantPixels(t, "length of the separator", s.right-s.left, 0.3*(pageRight-pageLeft))
	wantPixels(t, "thickness of the separator", s.bottom-s.top, 0.5)
	if s.bottom > ink.top {
		t.Errorf("the separator at %.1fpt is not above the notes at %.1fpt", s.bottom, ink.top)
	}
}

// Acceptance: a footnote in a heading, a caption or a repeated table header is printed once,
// on the page of its text, and the numbers do not shift. {toc}, {lof}, {lot} and {chapter}
// show the text without the note; {chapter} has inline code as plain text. The numbers run
// through all content files, which may use the same ids.
func TestIntegrationFootnoteCopies(t *testing.T) {
	realTypst(t)
	const rows = 90
	dir := elementProject(t, "", noLeader, map[string]string{
		"pgm.yml":    "language: en\ncontent: [a.md, b.md]\noutput: { file: document.pdf }\nfonts: { ignore_system: true }\n",
		"styles.yml": serif10 + noteStyle,
		"a.md":       "{toc}\n\n{lof}\n\n{lot}\n\n{pagebreak}\n\nzero[^1] end\n\n# Alfa[^2] `a \"b\"` *it*\n\ntext[^3].\n\n[^1]: Note one\n[^2]: Note two\n[^3]: Note three\n",
		"b.md": "| head[^1] | b |\n|---|---|\n" + strings.Repeat("| x | y |\n", rows) + "\n: Bravo[^2]\n\n![Charlie[^3]](fig.png)\n\n## Delta[^4]\n\nlast[^5]\n\n" +
			"[^2]: Note four\n[^1]: Note five\n[^3]: Note six\n[^4]: Note seven\n[^5]: Note eight\n",
	})
	pages := a4Pages(t, dir)
	for i := range pages {
		pages[i].body = strings.ReplaceAll(pages[i].body, "x y\n", "")
	}
	if len(pages) < 4 {
		t.Fatalf("%d pages, want at least 4, so that the table header is repeated", len(pages))
	}
	last := len(pages)
	want := []string{
		fmt.Sprintf("Contents\n1. Alfa a \"b\" it 2\n1.1. Delta %d\nList of Figures\nFigure 1.1 Charlie %d\nList of Tables\nTable 1.1 Bravo 2", last, last),
		"zero1 end\n1. Alfa2 a \"b\" it\ntext3.\nTable 1.1. Bravo4\nhead5 b\n1Note one\n2Note two\n3Note three\n4Note four\n5Note five",
	}
	for i := 3; i < last; i++ {
		want = append(want, "head5 b")
	}
	want = append(want, "head5 b\nFigure 1.1. Charlie6\n1.1. Delta7\nlast8\n6Note six\n7Note seven\n8Note eight")
	wantPages(t, "text", pages, func(p printedPage) string { return strings.TrimSuffix(p.body, "\nx y") }, want...)

	headers := []string{"ch: Contents"}
	for range pages[1:] {
		headers = append(headers, `ch: Alfa a "b" it`)
	}
	wantPages(t, "header", pages, headerOf, headers...)
}

// Acceptance: footnotes on a title page give no blank page. The title page has neither header
// nor footer, and does not count for the page numbers.
func TestIntegrationTitlePageWithNotes(t *testing.T) {
	realTypst(t)
	for _, valign := range []string{"top", "center", "bottom"} {
		t.Run(valign, func(t *testing.T) {
			dir := elementProject(t, titlePage("title[^a]\n\nauthor[^b]")+"alfa[^c]\n\n[^a]: Note one\n[^b]: Note two\n[^c]: Note three\n",
				smallPage+headerFooter(map[string]string{"left": "header"}, map[string]string{"right": "{page} {pages}"}),
				map[string]string{"styles.yml": serif10 + "  titlepage: { valign: " + valign + " }\n"})
			pages := smallPages(t, dir)
			wantPages(t, "text", pages, bodyOf, "title1\nauthor2\n1Note one\n2Note two", "alfa3\n3Note three")
			wantPages(t, "header", pages, headerOf, "", "header")
			wantPages(t, "footer", pages, footerOf, "", "1 1")
		})
	}
}

// Acceptance: the index prints page numbers in the order of the physical pages, also when a
// long note with a term runs past the page of later text (doc 06, Alphabetical index). The
// term bravo in the note comes before the one in the text, and is printed on a later page.
func TestIntegrationIndexOrderWithNotes(t *testing.T) {
	realTypst(t)
	long := strings.Join(captionWords("w", 300), " ")
	dir := elementProject(t, indexSrc+pageBreak+"[alfa]{.idx}[^n] and [bravo]{.idx}\n\n"+pageBreak+"sierra [bravo]{.idx}\n\n[^n]: "+long+" [bravo]{.idx} omega\n",
		smallPage, map[string]string{"styles.yml": serif10})
	build(t, ExitOK, dir)
	on := map[string]int{}
	for i, lines := range pdfPages(t, filepath.Join(dir, "build", "document.pdf")) {
		for _, word := range []string{"alfa1 and bravo", "omega", "sierra"} {
			if i > 0 && strings.Contains(textOf(lines), word) {
				on[word] = i + 1
			}
		}
	}
	text, note, last := on["alfa1 and bravo"], on["omega"], on["sierra"]
	if text != 2 || note <= text || last < text {
		t.Fatalf("the text is on page %d, the end of the note on page %d and the last text on page %d; want page 2 and later ones", text, note, last)
	}
	numbers := []int{text, note, last}
	slices.Sort(numbers)
	want := "bravo"
	for _, n := range slices.Compact(numbers) {
		want += fmt.Sprintf(", %d", n)
	}
	wantIndex(t, dir, "Index", "alfa, 2", want)
}

// Typst can stop at a very long note in text that is a block (doc 06, Footnotes). pgm reports
// it as an error of Typst, not as an internal error. The fake Typst prints its message.
func TestLongNoteErrorIsReported(t *testing.T) {
	bin := fakeTypst(t, typst.PinnedTypstVersion, `printf 'error: internal error: parent group\n' >&2; exit 1`)
	dir := newProject(t, map[string]string{"pgm.yml": "language: en\ncontent: [main.md]\n", "main.md": "alfa[^a]\n\n[^a]: bravo\n"})
	if stderr := build(t, ExitUser, "--typst-path", bin, dir); !strings.Contains(stderr, "error E-TYPST-COMPILE: ") || !strings.Contains(stderr, "parent group") {
		t.Errorf("stderr = %q, want E-TYPST-COMPILE with the message of Typst", stderr)
	}
}
