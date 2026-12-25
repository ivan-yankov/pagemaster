package cli

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// endsWithPage matches the text of the last line of an entry.
var endsWithPage = regexp.MustCompile(`[0-9]$`)

// The keep rules of the table (INV-PAGE-6): a title or an entry with
// keep_with_next is never the last line of a page. The number of lines before
// the table varies, so that the first page ends at each line of the table in
// turn; the styles without the rule show that it does.
func TestINV_PAGE_6_TOC(t *testing.T) {
	realTypst(t)
	const from, to = 32, 38 // a page has 37 lines of a paragraph each
	for _, tc := range []struct {
		name                 string
		keepTitle, keepEntry bool
	}{
		{"nothing is kept", false, false},
		{"title is kept", true, false},
		{"title and entries are kept", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var titles, entries []int // the numbers of lines with which they end the page
			dir := tocProject(t, "en", "", map[string]string{
				"layout.yml": noFooter,
				"styles.yml": serifStyles + fmt.Sprintf("  toc_title: { keep_with_next: %t }\n  toc_1: { keep_with_next: %t }\n",
					tc.keepTitle, tc.keepEntry),
			})
			for n := from; n <= to; n++ {
				writeFile(t, filepath.Join(dir, "main.md"),
					strings.Repeat("filler\n\n", n)+"{toc}\n\n"+afterTOC+"\n\n# Alfa\n\n# Bravo\n")
				build(t, ExitOK, dir)
				page := pdfLines(t, filepath.Join(dir, "build", "document.pdf"))
				switch last := page[len(page)-1].text(); {
				case last == "Contents":
					titles = append(titles, n)
				case endsWithPage.MatchString(last):
					entries = append(entries, n)
				}
			}
			for _, c := range []struct {
				what string
				keep bool
				at   []int
			}{{"the title", tc.keepTitle, titles}, {"an entry", tc.keepEntry, entries}} {
				if c.keep && len(c.at) > 0 {
					t.Errorf("%s with keep_with_next is the last line of the page after %v lines", c.what, c.at)
				}
				if !c.keep && len(c.at) == 0 {
					t.Errorf("%s without keep_with_next never ends the page, so the test shows nothing", c.what)
				}
			}
		})
	}
}

// Every entry links to its heading. Typst writes the link annotations and their
// destinations uncompressed.
func TestIntegrationTOCLinks(t *testing.T) {
	realTypst(t)
	const pageHeight = 297 / 25.4 * 72
	dir := tocProject(t, "en", "# Alfa\n\ntext\n\n## Bravo {-}\n\ntext\n\n### Charlie\n\ntext\n\n# Delta\n", nil)
	build(t, ExitOK, dir)
	path := filepath.Join(dir, "build", "document.pdf")
	lines := pdfLines(t, path)
	entries := untilTOCEnd(t, lines)[1:]
	pdf, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	number := func(s []byte) float64 {
		f, err := strconv.ParseFloat(string(s), 64)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}

	// target[i] is the distance of the target of entry i from the top of the page.
	target := map[int]float64{}
	link := regexp.MustCompile(`/Subtype\s*/Link\s*/Rect\s*\[\S+ (\S+) \S+ ([^\]\s]+)\][^>]*/Dest (\d+) 0 R`)
	for _, m := range link.FindAllSubmatch(pdf, -1) {
		middle := pageHeight - (number(m[1])+number(m[2]))/2
		dest := regexp.MustCompile(`(?m)^` + string(m[3]) + ` 0 obj\s*\[\d+ 0 R\s*/XYZ \S+ (\S+) `).FindSubmatch(pdf)
		if dest == nil {
			t.Fatalf("the target %s of a link is not in the PDF", m[3])
		}
		for i, e := range entries {
			if middle < e[0].bottom && middle > e[0].bottom-12 {
				target[i] = pageHeight - number(dest[1])
			}
		}
	}
	for i, title := range []string{"Alfa", "Bravo", "Charlie", "Delta"} {
		for _, l := range lines[len(entries)+1:] {
			if !strings.HasSuffix(l.text(), title) {
				continue
			}
			if at, ok := target[i]; !ok || at > l[0].bottom || at < l[0].bottom-30 {
				t.Errorf("the entry of %s links to %.1fpt (link: %t), want the heading, which ends at %.1fpt", title, at, ok, l[0].bottom)
			}
		}
	}
}

// The page number of an entry is at the right edge and never outside of the text
// area. When the last word fits on its line, but not together with the page
// number, a break between words takes the word along; without one the number has
// a line of its own (doc 06). The titles grow by the width of an "i", 2.6pt, so
// that some fall into each case.
func TestIntegrationTOCPageNumber(t *testing.T) {
	realTypst(t)
	// The longest word is still narrower than the line.
	const oneWordTitles, titles = 20, 45
	var src strings.Builder
	src.WriteString("omega\n\n{toc}\n\n" + afterTOC + "\n")
	for i := 0; i < oneWordTitles; i++ {
		fmt.Fprintf(&src, "\n# %s {-}\n", strings.Repeat("x", 80)+strings.Repeat("i", i))
	}
	for i := 0; i < titles-oneWordTitles; i++ {
		fmt.Fprintf(&src, "\n# %s omega {-}\n", strings.Repeat("xxxx ", 17)+strings.Repeat("i", i+1))
	}
	for _, leader := range []string{"dots", "none"} {
		t.Run(leader, func(t *testing.T) {
			dir := tocProject(t, "en", "", map[string]string{
				"main.md": src.String(), "styles.yml": tocStyles(nil),
				"layout.yml": "layout: { toc: { leader: " + leader + " }, footer: { center: \"\" } }\n",
			})
			build(t, ExitOK, dir)
			pages := pdfPages(t, filepath.Join(dir, "build", "document.pdf"))
			omega := pages[0][0].to() - pages[0][0].from()
			var lines []pdfLine
			for _, page := range pages {
				lines = append(lines, page...)
			}
			lines = untilTOCEnd(t, lines)[2:]

			alone, together := 0, 0 // entries with the number on its own line, and with a word taken along
			for i := 0; i < titles; i++ {
				end := 0
				for end < len(lines) && !endsWithPage.MatchString(lines[end].text()) {
					end++
				}
				if end == len(lines) {
					t.Fatalf("entry %d has no page number:\n%s", i+1, textOf(lines))
				}
				entry := lines[:end+1]
				lines = lines[end+1:]
				first, last := entry[0], entry[end]
				oneWord := i < oneWordTitles
				name := fmt.Sprintf("entry %d (one word: %t, %d lines)", i+1, oneWord, len(entry))

				if len(entry) > 2 {
					t.Errorf("%s: want at most 2 lines:\n%s", name, textOf(entry))
					continue
				}
				if first.to() > pageRight+0.1 {
					t.Errorf("%s: the first line ends at %.2fpt, outside of the text area (%.2fpt)", name, first.to(), pageRight)
				}
				wantPt(t, name+", end of the page number", last.to(), pageRight)
				if hasLeader := strings.Contains(strings.ReplaceAll(last.text(), " ", ""), "..."); hasLeader != (leader == "dots") && len(entry) == 2 {
					t.Errorf("%s: the last line has a leader: %t", name, hasLeader)
				}
				if len(entry) == 1 {
					continue
				}
				if strings.Contains(first.text(), "..") {
					t.Errorf("%s: the leader is not on the line of the page number: %q", name, first.text())
				}
				rest := strings.Trim(last.text(), " .0123456789")
				switch {
				case oneWord && rest != "":
					t.Errorf("%s: the last line is %q, want only the page number", name, last.text())
				case oneWord:
					alone++
				case rest != "omega":
					t.Errorf("%s: the last line is %q, want the last word and the page number", name, last.text())
				case first.to()+2.5+omega < pageRight:
					together++
				}
			}
			if len(lines) != 0 {
				t.Errorf("there is more in the table:\n%s", textOf(lines))
			}
			if !t.Failed() && (alone == 0 || together == 0) {
				t.Errorf("%d numbers alone on a line and %d with a word that would fit without it; the test needs both", alone, together)
			}
		})
	}
}

// align of an entry works as for headings (D-47), between marker_x and the right
// edge. The leader fills the last line, so with center and right it starts at
// marker_x.
func TestIntegrationTOCAlign(t *testing.T) {
	realTypst(t)
	const step, gap = 20, 7
	const markerX = pageLeft + step
	title := strings.TrimSpace(strings.Repeat(
		"lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod tempor incididunt ut labore et dolore magna aliqua ", 3))
	for _, tc := range []struct {
		name, align, leader string
		styles              map[string]string
	}{
		{"left", "left", "dots", map[string]string{"toc_2": "align: left"}},
		{"justify", "justify", "dots", map[string]string{"toc_2": "align: justify"}},
		{"center", "center", "dots", map[string]string{"toc_2": "align: center"}},
		{"right", "right", "none", map[string]string{"toc_2": "align: right"}},
		{"center inherited from toc_1", "center", "none", map[string]string{"toc_1": "align: center"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := tocProject(t, "en", "## "+title+"\n", map[string]string{
				"styles.yml": tocStyles(tc.styles),
				"layout.yml": fmt.Sprintf("layout: { indent_step: 2em, toc: { leader: %s } }\nnumbering: { heading: { gap: %dpt } }\n", tc.leader, gap),
			})
			build(t, ExitOK, dir)
			entry := untilTOCEnd(t, pdfLines(t, filepath.Join(dir, "build", "document.pdf")))[1:]
			if len(entry) < 3 || entry[0][0].text != "0.1." {
				t.Fatalf("want an entry with the number 0.1. and at least 3 lines:\n%s", textOf(entry))
			}
			full, last := entry[:len(entry)-1], entry[len(entry)-1]
			number := entry[0][0]
			wantPt(t, "number to title", entry[0][1].from-number.to, gap)
			wantPt(t, "end of the page number", last.to(), pageRight)
			if !endsWithPage.MatchString(last.text()) {
				t.Errorf("the last line %q has no page number", last.text())
			}

			shortest := math.Inf(1) // width of the lines before the last one
			for i, l := range full {
				name := fmt.Sprintf("line %d", i+1)
				shortest = min(shortest, l.to()-l.from())
				switch tc.align {
				case "left", "justify":
					start := markerX
					if i > 0 {
						start += number.to - number.from + gap
					}
					wantPt(t, "start of "+name, l.from(), start)
					if tc.align == "justify" {
						wantPt(t, "end of "+name, l.to(), pageRight)
					}
				case "center":
					wantPt(t, "middle of "+name, (l.from()+l.to())/2, (markerX+pageRight)/2)
				case "right":
					wantPt(t, "end of "+name, l.to(), pageRight)
				}
			}
			if (tc.align == "center" || tc.align == "right") && shortest > pageRight-markerX-10 {
				t.Error("all lines are almost full, so the test does not show the alignment")
			}
			start := markerX
			if tc.align == "left" || tc.align == "justify" {
				start += number.to - number.from + gap
			}
			wantPt(t, "start of the last line", last.from(), start)
			if tc.align == "left" {
				stretched := true
				for _, l := range full {
					stretched = stretched && math.Abs(l.to()-pageRight) < 0.1
				}
				if stretched {
					t.Error("the lines are justified")
				}
			}
		})
	}
}
