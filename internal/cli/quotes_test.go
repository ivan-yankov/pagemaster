package cli

import (
	"image"
	"strings"
	"testing"
)

// Tests for task 057: block quotes as they are printed (D-61; doc 05, Layout model). A
// quote counts as a fenced div, so its offsets, its page breaks and a tall image in it are
// rows of TestINV_NUM_10_Divs, TestINV_PAGE_6_Divs, TestINV_PAGE_6 and
// TestIntegrationTallImageInDiv. An error in a quote is in TestIntegrationInlineMathError.

// quoted is the source of a block quote with the given content.
func quoted(content string) string {
	return "> " + strings.ReplaceAll(content, "\n", "\n> ") + "\n"
}

// Acceptance: the elements in a quote are between its left edge, one indent_step after
// base, and the right margin. They have the next numbers, which references outside the
// quote show, and a heading has one entry in {toc}. {toc} in a quote is laid out from its
// left edge.
func TestIntegrationQuoteElements(t *testing.T) {
	realTypst(t)
	const step = 20
	src := quoted("{toc}") + "\nRefs {@sec:a} {@eq:b} {@fig:c} {@tbl:d} end.\n\n" + pageBreak +
		"# Alfa\n\n$$ \"outer\" $$\n\n" + quoted("::: {.flush}\nbravo\n:::\n\n## Charlie {#sec:a}\n\n\tdelta\n\n-\techo\n- foxtrot\n\n"+
		"$$ \"golf\" $$ {#eq:b}\n\n![Hotel](wide.png){#fig:c width=100%}\n\n| india |\n|:-:|\n\n: Juliett {#tbl:d}\n\n"+
		"```\nkilo\n```\n\nlima[^n] $x$ mike") + "\nnovember\n\n[^n]: Oscar\n"
	dir := elementProject(t, src, "page: { width: 400pt, height: 600pt }\nmargins: { top: 40pt, bottom: 60pt, left: 50pt, right: 70pt }\n"+
		headerFooter(nil, nil)+"  indent_step: 2em\n  toc: { leader: none }\n", map[string]string{
		"styles.yml": serif10 + "  flush: { based_on: body, align: right }\n  quote: { tab_size: 30pt }\n",
		"wide.png":   redPNG(t, 40, 10),
	})
	pages := smallPages(t, dir)
	if len(pages) != 2 {
		t.Fatalf("%d pages, want 2", len(pages))
	}

	toc := pages[0].lines
	wantLines(t, toc, "Contents", "1. Alfa 2", "1.1. Charlie 2", "Refs Section 1.1. (1.2) Figure 1.1 Table 1.1 end.")
	if len(toc) != 4 {
		t.Fatalf("%d lines on the first page, want 4:\n%s", len(toc), textOf(toc))
	}
	for i, x := range []float64{step, step, 2 * step, 0} {
		wantPt(t, "start of "+toc[i].text(), toc[i].from(), smallLeft+x)
	}
	wantPt(t, "end of the entry of Alfa", toc[1].to(), smallRight)
	wantPt(t, "end of the entry of Charlie", toc[2].to(), smallRight)

	const left = smallLeft + step // of the quote
	const base = left + step      // under Charlie
	lines := pages[1].lines
	at := func(text string) pdfLine { t.Helper(); return findText(t, lines, text) }
	wantPt(t, "end of bravo", at("bravo").to(), smallRight)
	wantPt(t, "start of Charlie", at("1.1. Charlie").from(), base)
	wantPt(t, "start of delta, after a TAB", at("delta").from(), base+30)
	echo, foxtrot := at("● echo"), at("● foxtrot")
	wantPt(t, "marker of echo", echo.from(), base)
	wantPt(t, "text of echo, after a TAB", echo[1].from, foxtrot[1].from)
	if e := findEquation(t, lines, "outer"); e.String() != "outer (1.1)" {
		t.Errorf("the equation before the quote is %q", e)
	}
	golf := findEquation(t, lines, "golf")
	if golf.String() != "golf (1.2)" {
		t.Fatalf("the equation in the quote is %q, want golf (1.2)", golf)
	}
	const middle = (base + smallRight) / 2
	wantPt(t, "middle of golf", middleOf(golf.formula), middle)
	wantPt(t, "end of the number of golf", golf.number.to(), smallRight)
	for _, text := range []string{"Figure 1.1. Hotel", "india", "Table 1.1. Juliett"} {
		wantPt(t, "middle of "+text, middleOf(at(text)), middle)
	}
	images := renderedImages(t, dir)[1]
	if len(images) != 1 {
		t.Fatalf("%d images, want 1", len(images))
	}
	wantPixels(t, "left edge of the image", images[0].left, base)
	wantPixels(t, "right edge of the image", images[0].right, smallRight)
	wantPt(t, "start of kilo, inside border and padding", at("kilo").from(), base+2.5)
	wantPt(t, "start of lima", at("lima1").from(), base)
	wantPt(t, "start of november", at("november").from(), smallLeft)
	wantPt(t, "start of the footnote", at("1Oscar").from(), smallLeft)
}

// Acceptance: the right edge of a quote is the right margin, whatever its left edge is: at the
// top level, under a level-2 heading, in another quote, and without scope_indent.
func TestIntegrationQuoteRightEdge(t *testing.T) {
	realTypst(t)
	for _, scopeIndent := range []string{"true", "false"} {
		t.Run("scope_indent "+scopeIndent, func(t *testing.T) {
			t.Parallel()
			dir := elementProject(t, quoted("alfa")+"\n## x {-}\n\n"+quoted("bravo\n\n"+quoted("charlie")+"\ndelta"),
				smallPage+headerFooter(nil, nil)+"  indent_step: 2em\n  scope_indent: "+scopeIndent+"\n",
				map[string]string{"styles.yml": serif10 + "  quote: { align: right }\n"})
			lines := smallPages(t, dir)[0].lines
			for _, text := range []string{"alfa", "bravo", "charlie", "delta"} {
				wantPt(t, "end of "+text, findText(t, lines, text).to(), smallRight)
			}
		})
	}
}

// Acceptance: the background of the style quote fills the quote once, from its left edge to
// the right margin and between its paragraphs. A transparent colour shows an area that is
// drawn twice. A long quote continues on the next pages, with its background.
func TestIntegrationQuoteBackground(t *testing.T) {
	realTypst(t)
	const step, paragraphs = 20, 25
	src := "alfa\n\n" + quoted("bravo\n\ncharlie") + "\ndelta\n\n" + pageBreak +
		quoted(strings.TrimSpace(strings.Repeat("echo\n\n", paragraphs)))
	dir := elementProject(t, src, smallPage+headerFooter(nil, nil)+"  indent_step: 2em\n", map[string]string{
		"styles.yml": serif10 + "  quote: { font: { background: \"#ffff0080\" } }\n",
	})
	pages, images := smallPages(t, dir), renderedPages(t, dir)
	if len(pages) < 4 {
		t.Fatalf("%d pages, want at least 4: a quote longer than two pages must break", len(pages))
	}
	tinted := func(r, g, b uint32) bool { return r > 0xd000 && g > 0xd000 && b < 0xd000 }

	const gap = 6 // after_same of body, before_same is 0pt
	const top = smallTop + lineHeight + 6 + 6
	const bottom = top + 2*lineHeight + gap
	wantBox(t, "background", pixelBox(images[0], tinted), box{smallLeft + step, smallRight, top, bottom})
	blue := func(img image.Image, y float64) uint32 {
		_, _, b, _ := img.At(int(250*renderScale), int(y*renderScale)).RGBA()
		return b >> 8
	}
	for what, y := range map[string]float64{
		"bravo": top + lineHeight/2, "the gap": top + lineHeight + gap/2, "charlie": bottom - lineHeight/2,
	} {
		// Half of #ffff00 on white is 0x7f or 0x80; drawn twice it is about 0x3f.
		if b := blue(images[0], y); b < 0x78 || b > 0x88 {
			t.Errorf("the blue part of the background at %s is %#x, want about 0x80", what, b)
		}
	}

	words := 0
	for i := 1; i < len(pages); i++ {
		words += strings.Count(pages[i].body, "echo")
		b := pixelBox(images[i], tinted)
		wantPixels(t, "upper edge of the background on a later page", b.top, smallTop)
		wantPixels(t, "left edge of the background on a later page", b.left, smallLeft+step)
		if b.bottom > smallBottom+0.5 {
			t.Errorf("page %d: the background ends at %.1fpt, below the text area", i+1, b.bottom)
		}
	}
	if words != paragraphs {
		t.Errorf("%d paragraphs are printed, want %d", words, paragraphs)
	}
}
