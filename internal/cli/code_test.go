package cli

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 031: code blocks and inline code as they are printed (doc 03, Code blocks;
// doc 04, Markdown element to style; D-59).

const (
	// monoWidth is the width of every character of DejaVu Sans Mono in em.
	monoWidth = 0.602
	// codeInset is the border and the padding of the base style code.
	codeInset = 0.5 + 2

	codeLangText = `the block is printed as plain text (hint: use a language name that Typst knows, such as "python", or remove the name)`
)

// Acceptance: an unknown language is a warning at the opening fence, one per block, in check
// and in build, and the block is printed as plain text. With --strict it is an error.
func TestIntegrationUnknownCodeLanguage(t *testing.T) {
	src := "alfa\n\n```nolang\nif bravo # x\n```\n\n- ```golang\n  charlie\n  ```\n\n```Python\ndelta\n```\n"
	dir := elementProject(t, src, noFooter, nil)
	want := []docDiag{
		docWarn("main.md", 3, 1, "W-SRC-CODE-LANG", `unknown code language "nolang"; `+codeLangText),
		docWarn("main.md", 7, 3, "W-SRC-CODE-LANG", `unknown code language "golang"; `+codeLangText),
	}
	code, _, stderr := run([]string{"check", dir}, testVersion)
	if code != ExitOK {
		t.Errorf("pgm check: exit code = %d, want %d", code, ExitOK)
	}
	wantDocDiags(t, stderr, want)
	wantDocDiags(t, build(t, ExitOK, "--typst-path", fakeTypst(t, typst.PinnedTypstVersion, ""), dir), want)
	if code, _, _ := run([]string{"check", "--strict", dir}, testVersion); code != ExitUser {
		t.Errorf("pgm check --strict: exit code = %d, want %d", code, ExitUser)
	}

	realTypst(t)
	wantDocDiags(t, build(t, ExitOK, dir), want)
	wantLines(t, pdfLines(t, dir+"/build/document.pdf"), "alfa", "if bravo # x", "charlie", "delta")
}

// Text of a known language has the colours of Typst; other text has the colour of the style.
func TestIntegrationCodeColours(t *testing.T) {
	realTypst(t)
	const styles = serif10 + "  code: { font: { color: \"#00ff00\" }, border: { width: 0pt } }\n"
	isGreen := func(r, g, b uint32) bool { return g > 0xd000 && r < 0x3000 && b < 0x3000 }
	isOther := func(r, g, b uint32) bool { // neither a shade of the green text nor black
		return b < 0xc000 && r > g+0x3000 || b > g+0x3000
	}
	for _, tc := range []struct {
		name, info         string
		coloured, wantWarn bool
	}{{"known", "python", true, false}, {"unknown", "nolang", false, true}, {"none", "", false, false}} {
		t.Run(tc.name, func(t *testing.T) {
			dir := elementProject(t, "```"+tc.info+"\ndef alfa(): return \"bravo\"\nzzz\n```\n", noFooter, map[string]string{"styles.yml": styles})
			if stderr := build(t, ExitOK, dir); (stderr != "") != tc.wantWarn {
				t.Errorf("messages: %q", stderr)
			}
			img := renderBuild(t, dir)
			if pixelBox(img, isGreen) == (box{}) {
				t.Error("no text has the colour of the style code")
			}
			if got := pixelBox(img, isOther) != (box{}); got != tc.coloured {
				t.Errorf("there is text in other colours: %t, want %t", got, tc.coloured)
			}
		})
	}
}

// Acceptance: a code block with tabs, blank lines and a page break prints as doc 03, Code
// blocks says: tab stops every 4 columns, equal lines, every blank line, and a break between
// two lines. With keep_together the block moves to the next page as a whole.
func TestIntegrationCodeBlockLines(t *testing.T) {
	realTypst(t)
	const lines = 30
	const char = monoWidth * 9 // of the base style code
	var src strings.Builder
	src.WriteString("alfa\n\nbravo\n\n```\n")
	for i := 1; i <= lines; i++ {
		switch {
		case i%5 == 0:
			src.WriteString("\n") // blank
		case i%2 == 0:
			fmt.Fprintf(&src, "\tk%d\tx\n", i)
		default:
			fmt.Fprintf(&src, "k%d  y\n", i)
		}
	}
	src.WriteString("```\n\ndelta\n")
	for _, keep := range []bool{false, true} {
		t.Run(fmt.Sprintf("keep_together %t", keep), func(t *testing.T) {
			// The page has room for less than the block, or, with keep_together, for the block but
			// not for the text before it.
			layout := "page: { width: 400pt, height: 300pt }\nmargins: { top: 40pt, bottom: 60pt, left: 50pt, right: 70pt }\n" + headerFooter(nil, nil)
			styles := serif10
			if keep {
				layout = strings.Replace(layout, "height: 300pt", "height: 520pt", 1)
				styles += "  code: { keep_together: true }\n"
			}
			text := src.String()
			if keep {
				text = strings.Repeat("filler\n\n", 10) + text
			}
			pages := buildPages(t, elementProject(t, text, layout, map[string]string{"styles.yml": styles}), smallTop, 60)
			var pitch float64
			next, before := 1, mark{page: -1}
			broken := false
			for i, p := range pages {
				for _, l := range p.lines {
					if !strings.HasPrefix(l[0].text, "k") {
						continue
					}
					for next%5 == 0 {
						next++
					}
					column, second, end := 0.0, 4.0+math.Ceil(float64(len(l[0].text)+1)/4)*4, "x"
					if next%2 == 0 {
						column = 4
					} else {
						second, end = float64(len(l[0].text)+2), "y"
					}
					if len(l) != 2 || l[0].text != fmt.Sprintf("k%d", next) || l[1].text != end {
						t.Fatalf("line %q, want k%d and %s", l.text(), next, end)
					}
					wantPt(t, "start of "+l[0].text, l[0].from, smallLeft+codeInset+column*char)
					wantPt(t, "second word after "+l[0].text, l[1].from, smallLeft+codeInset+second*char)
					if l[0].bottom > p.height-60+2 {
						t.Errorf("%s ends at %.1fpt, below the text area", l[0].text, l[0].bottom)
					}
					if i == before.page {
						down := l[0].bottom - before.bottom
						if (next-1)%5 == 0 {
							down /= 2 // a blank line is as high as the others
						}
						if pitch == 0 {
							pitch = down
						}
						wantPt(t, "distance between lines at "+l[0].text, down, pitch)
					} else if before.page >= 0 {
						broken = true
					}
					before = mark{i, l[0]}
					next++
				}
			}
			for next%5 == 0 {
				next++
			}
			if next != lines+1 && next != lines+2 {
				t.Errorf("the code ends before line %d of %d", next, lines)
			}
			if broken == keep {
				t.Errorf("the block breaks: %t, want %t", broken, !keep)
			}
			if keep && before.page != 1 {
				t.Errorf("the block is on page %d, want page 2", before.page+1)
			}
		})
	}
}

// Acceptance: a code block as the first block of a list item: the marker stands alone at
// marker_x, and the block follows below at text_x, with its frame (doc 05, Layout model). A
// later block of the item starts at the scope, which is marker_x.
func TestIntegrationListItemStartsWithCode(t *testing.T) {
	realTypst(t)
	const width = 60 // marker_min_width
	const src = "- ```\n  alfa\n  ```\n\n  ```\n  bravo\n  ```\n\n- before\n\n  - ```\n    charlie\n    ```\n"
	const layout = "layout: { indent_step: 2em, footer: { center: \"\" } }\nnumbering: { list: { gap: 5pt, marker_min_width: 60pt } }\n"
	dir := elementProject(t, src, layout, nil)
	lines := printed(t, dir, "document.pdf")
	wantLines(t, lines, "●", "alfa", "bravo", "● before", "○", "charlie")
	left := map[string]float64{"alfa": width, "bravo": 0, "charlie": 20 + width}
	for word, x := range left {
		wantPt(t, "start of "+word, findText(t, lines, word).from(), pageLeft+x+codeInset)
	}
	wantPt(t, "marker of the first item", lines[0].from(), pageLeft)
	wantPt(t, "marker of the nested item", findText(t, lines, "○").from(), pageLeft+20)
	if marker, code := lines[0][0].bottom, lines[1][0].bottom; code < marker+8 {
		t.Errorf("the code at %.1fpt is not on a line below its marker at %.1fpt", code, marker)
	}

	frames := rules(renderBuild(t, dir)) // the upper and the lower border of every block
	if len(frames) != 6 {
		t.Fatalf("%d horizontal borders, want 6", len(frames))
	}
	for i, word := range []string{"alfa", "bravo", "charlie"} {
		for _, r := range frames[2*i : 2*i+2] {
			wantPixels(t, "left border of "+word, r.left, pageLeft+left[word])
			wantPixels(t, "right border of "+word, r.right, pageRight)
		}
	}
}

// Acceptance: inline code has the font family of code and the size of the text around it, and
// no frame or padding: the next word follows after one space. The other properties are
// tested by TestInlineCodeStyle in internal/emit.
func TestIntegrationInlineCode(t *testing.T) {
	realTypst(t)
	const styles = serif10 + "  code: { padding: 20pt, border: { width: 3pt }, font: { size: 25pt } }\n  h1: { font: { size: 20pt }, bold: false }\n  caption: { font: { size: 8pt } }\n"
	dir := elementProject(t, "a mm`iiMMii`mm a\n\n# a mm`iiMMhh`mm a {-}\n\n![a mm`iiMMcc`mm a](fig.png)\n\na *mm`iiMMee`mm* a\n", noFooter,
		map[string]string{"styles.yml": styles})
	lines := printed(t, dir, "document.pdf")
	word := func(id string) pdfWord {
		for _, l := range lines {
			for _, w := range l {
				if w.text == "mmiiMM"+id+"mm" {
					return w
				}
			}
		}
		t.Fatalf("mmiiMM%smm is not one word:\n%s", id, textOf(lines))
		return pdfWord{}
	}
	plain := word("ii")
	letters := plain.to - plain.from - 6*monoWidth*10 // mmmm in 10pt Libertinus Serif
	if letters < 25 || letters > 40 {
		t.Fatalf("mmmm is %.1fpt wide in 10pt text, so the code between has another font or size, or a padding", letters)
	}
	heading := word("hh")
	wantPt(t, "word in the heading", heading.to-heading.from, 2*(6*monoWidth*10+letters))
	caption := word("cc")
	wantPt(t, "word in the caption", caption.to-caption.from, 0.8*(6*monoWidth*10+letters))
	if got := rules(renderBuild(t, dir)); len(got) > 0 {
		t.Errorf("there are borders around inline code: %v", got)
	}
}
