package cli

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Tests for task 026: images that are limited by the page height, and images of
// content files with an absolute path (doc 03, Figures).

// The upper and the lower edge of the text on an A4 page with margins of 25mm.
const (
	pageTop    = pageLeft
	pageBottom = 297/25.4*72 - pageLeft
)

// renderedImages returns the boxes of the red images of every page of a project
// that was built.
func renderedImages(t *testing.T, dir string) [][]box {
	t.Helper()
	out := t.TempDir()
	cmd := exec.Command("typst", "--color", "never", "compile", "--root", dir, "--ignore-system-fonts",
		"--ppi", fmt.Sprint(72*renderScale), filepath.Join(dir, "build", "main.typ"), filepath.Join(out, "page-{0p}.png"))
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("typst: %v\n%s", err, msg)
	}
	files, err := filepath.Glob(filepath.Join(out, "page-*.png"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no pages were rendered (%v)", err)
	}
	var pages [][]box
	for _, name := range files { // Glob sorts them
		pages = append(pages, redBoxes(decodePNG(t, name)))
	}
	return pages
}

func decodePNG(t *testing.T, name string) image.Image {
	t.Helper()
	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// captionWords is a caption of n different words: id0001, id0002 and so on.
func captionWords(id string, n int) []string {
	words := make([]string, n)
	for i := range words {
		words[i] = fmt.Sprintf("%s%04d", id, i+1)
	}
	return words
}

// tallFigure is a figure whose image is limited by the page height.
type tallFigure struct {
	id, before, image, attrs string  // before stands on the line of the figure or above it
	words                    int     // of the caption; 0: {-} without a caption
	left                     float64 // edge of the area
	// Size of the image. 0: as high as the caption allows; the width is a third.
	width, height float64
}

func (f tallFigure) source() string {
	return f.before + "![" + strings.Join(captionWords(f.id, f.words), " ") + "](" + f.image + ")" + f.attrs + "\n\n"
}

// placedFigure is where a figure was printed. words are those of its caption.
type placedFigure struct {
	page  int
	image box
	words []placedWord
}

type placedWord struct {
	page int
	pdfWord
}

// buildTallFigures prints the figures in one document. It checks what holds for
// all of them: one image each, in the right proportions, every word of the caption
// once and in order, and nothing outside of the text area.
func buildTallFigures(t *testing.T, figures []tallFigure) []placedFigure {
	t.Helper()
	src := ""
	for _, f := range figures {
		src += f.source()
	}
	// The styles figure and caption are those of the base template, so the default
	// keep_together applies.
	dir := elementProject(t, src, "layout: { indent_step: 2em }\nnumbering: { list: { gap: 5pt, marker_min_width: 60pt } }\n", map[string]string{
		"tall.png":  redPNG(t, 300, 900),
		"small.png": redPNG(t, 100, 300),
		"near.png":  redPNG(t, 225, 675),
	})
	if stderr := build(t, ExitOK, dir); stderr != "" {
		t.Errorf("messages:\n%s", stderr)
	}

	var placed []placedFigure
	for page, boxes := range renderedImages(t, dir) {
		for _, b := range boxes {
			placed = append(placed, placedFigure{page: page, image: b})
		}
	}
	if len(placed) != len(figures) {
		t.Fatalf("%d images, want %d: %+v", len(placed), len(figures), placed)
	}
	pages := pdfPages(t, filepath.Join(dir, "build", "document.pdf"))
	for i, f := range figures {
		p := &placed[i]
		if b := p.image; b.top < pageTop-0.5 || b.bottom > pageBottom+0.5 || b.left < pageLeft+f.left-0.5 || b.right > pageRight+0.5 {
			t.Errorf("figure %s: the image is at %+v, outside of its area", f.id, b)
		}
		wantPixels(t, "figure "+f.id+": middle of the image", (p.image.left+p.image.right)/2, (pageLeft+f.left+pageRight)/2)
		wantPixels(t, "figure "+f.id+": a third of the height", (p.image.bottom-p.image.top)/3, p.image.right-p.image.left)

		var printed []string
		for page, lines := range pages {
			for _, l := range lines {
				for _, w := range l {
					if strings.HasPrefix(w.text, f.id+"0") || strings.HasPrefix(w.text, f.id+"1") {
						p.words = append(p.words, placedWord{page, w})
						printed = append(printed, w.text)
					}
				}
			}
		}
		want := captionWords(f.id, f.words)
		same := 0
		for same < len(printed) && same < len(want) && printed[same] == want[same] {
			same++
		}
		if same != len(want) || len(printed) != len(want) {
			t.Errorf("figure %s: %d words of the caption are printed, the first %d as in the source; want %d",
				f.id, len(printed), same, len(want))
		}
		outside := 0
		for _, w := range p.words {
			if w.bottom > pageBottom+0.5 || w.bottom < pageTop || w.from < pageLeft+f.left-0.5 || w.to > pageRight+0.5 {
				outside++
			}
		}
		if outside > 0 {
			t.Errorf("figure %s: %d words of the caption are outside of the text area", f.id, outside)
		}
	}
	return placed
}

// An image that is too high for one page together with its caption is reduced until
// both fit, with or without a width. An image that fits is not changed, also when
// it does not fit in the rest of the page.
func TestIntegrationTallImage(t *testing.T) {
	realTypst(t)
	const full = pageBottom - pageTop
	const cm = 72 / 2.54
	for _, group := range []struct {
		name    string
		figures []tallFigure
	}{
		{"reduced", []tallFigure{
			{id: "natural", image: "tall.png", words: 2},
			{id: "percent", image: "tall.png", attrs: "{width=100%}", words: 2},
			// 697pt high: alone on a page it would fit.
			{id: "absolute", image: "tall.png", attrs: "{width=8.2cm}", words: 2},
			{id: "scheme", image: "tall.png", attrs: "{#sch:s}", words: 2},
			{id: "lines", image: "tall.png", attrs: "{width=100%}", words: 60},
			{id: "page", image: "tall.png", words: 300},
			{id: "indented", before: "### x {-}\n\n", image: "tall.png", attrs: "{width=100%}", words: 60, left: 40},
			{id: "item", before: "# x {-}\n\n- ", image: "tall.png", attrs: "{#sch:i width=100%}", words: 60, left: 60},
		}},
		{"not changed", []tallFigure{
			{id: "nocaption", image: "tall.png", attrs: "{-}", width: full / 3, height: full},
			{id: "near", image: "near.png", words: 2, width: 225, height: 675},
			{id: "small", image: "small.png", words: 2, width: 100, height: 300},
			{id: "first", image: "small.png", words: 2, width: 100, height: 300},
			// It does not fit below the figure before it.
			{id: "second", image: "tall.png", attrs: "{width=5cm}", words: 2, width: 5 * cm, height: 15 * cm},
		}},
	} {
		t.Run(group.name, func(t *testing.T) {
			t.Parallel()
			for i, p := range buildTallFigures(t, group.figures) {
				f := group.figures[i]
				if f.height > 0 {
					wantPixels(t, "figure "+f.id+": width of the image", p.image.right-p.image.left, f.width)
					wantPixels(t, "figure "+f.id+": height of the image", p.image.bottom-p.image.top, f.height)
				}
				if len(p.words) == 0 {
					continue
				}
				last := p.words[len(p.words)-1]
				if p.words[0].page != p.page || last.page != p.page {
					t.Errorf("figure %s: the image is on page %d, the caption on pages %d to %d; want one page",
						f.id, p.page+1, p.words[0].page+1, last.page+1)
				}
				if p.words[0].bottom < p.image.bottom {
					t.Errorf("figure %s: the caption starts above the lower edge of the image", f.id)
				}
				// Not smaller than needed: image and caption fill the page.
				if free := pageBottom - last.bottom + p.image.top - pageTop; f.height == 0 && math.Abs(free) > 2 {
					t.Errorf("figure %s: %.1fpt of the page are free, want the image as high as the caption allows", f.id, free)
				}
			}
		})
	}
}

// A caption that alone is too long for one page is never cut: the figure breaks
// across pages, also with the default keep_together. The image then has the size
// it would have alone on a page.
func TestIntegrationTallCaption(t *testing.T) {
	realTypst(t)
	const full = pageBottom - pageTop
	const words = 1100
	for _, f := range []tallFigure{
		{id: "natural", image: "tall.png", width: full / 3, height: full},
		{id: "percent", image: "tall.png", attrs: "{width=50%}", width: (pageRight - pageLeft) / 2, height: (pageRight - pageLeft) / 2 * 3},
		{id: "small", image: "small.png", width: 100, height: 300},
		{id: "item", before: "# x {-}\n\n- ", image: "small.png", attrs: "{#sch:i}", left: 60, width: 100, height: 300},
	} {
		t.Run(f.id, func(t *testing.T) {
			t.Parallel()
			f.words = words
			p := buildTallFigures(t, []tallFigure{f})[0]
			wantPixels(t, "width of the image", p.image.right-p.image.left, f.width)
			wantPixels(t, "height of the image", p.image.bottom-p.image.top, f.height)
			if n := len(p.words); n > 0 && p.words[n-1].page == p.words[0].page {
				t.Error("the caption is on one page, so it is not too long for one")
			}
		})
	}
}

// The path of an image is relative to its content file, however pgm.yml names that
// file and however the project directory is given on the command line.
func TestIntegrationImageOfAbsoluteContent(t *testing.T) {
	realTypst(t)
	// setup returns a project whose only content file is chapters/01.md, and a
	// symbolic link to the project. pic.png is 100pt wide next to the content file
	// and 50pt in the project directory.
	setup := func(t *testing.T) (dir, link string) {
		dir = elementProject(t, "", "", map[string]string{
			"chapters/01.md":       "![alfa](img/pic.png)\n\n![bravo](../up.png)\n",
			"chapters/img/pic.png": redPNG(t, 100, 10),
			"img/pic.png":          redPNG(t, 50, 10),
			"up.png":               redPNG(t, 70, 10),
		})
		link = filepath.Join(filepath.Dir(dir), "link")
		if err := os.Symlink(dir, link); err != nil {
			t.Skipf("no symbolic links here: %v", err)
		}
		return dir, link
	}
	for _, tc := range []struct {
		name string
		// arg and cwd are the argument and the working directory of pgm build, and
		// base is the absolute path of the project in pgm.yml.
		run func(dir, link string) (arg, cwd, base string)
	}{
		{"absolute project directory", func(dir, link string) (string, string, string) { return dir, "", dir }},
		{"relative project directory", func(dir, link string) (string, string, string) { return "project", filepath.Dir(dir), dir }},
		{"current directory", func(dir, link string) (string, string, string) { return ".", dir, dir }},
		{"project directory is a link", func(dir, link string) (string, string, string) { return link, "", dir }},
		{"relative link", func(dir, link string) (string, string, string) { return "link", filepath.Dir(dir), dir }},
		{"content path through a link", func(dir, link string) (string, string, string) { return dir, "", link }},
		{"both through the link", func(dir, link string) (string, string, string) { return link, "", link }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, link := setup(t)
			arg, cwd, base := tc.run(dir, link)
			writeFile(t, filepath.Join(dir, "pgm.yml"),
				"language: en\ncontent: [\""+filepath.ToSlash(filepath.Join(base, "chapters", "01.md"))+"\"]\nfonts: { ignore_system: true }\n")
			if cwd != "" {
				chdir(t, cwd)
			}
			if stderr := build(t, ExitOK, arg); stderr != "" {
				t.Errorf("messages:\n%s", stderr)
			}
			images := redBoxes(renderBuild(t, dir))
			if len(images) != 2 {
				t.Fatalf("%d images, want 2", len(images))
			}
			wantPixels(t, "width of img/pic.png", images[0].right-images[0].left, 100)
			wantPixels(t, "width of ../up.png", images[1].right-images[1].left, 70)
		})
	}
}

// An image outside of the project stops the build, however its content file is
// named, also when the project has an image that a wrong path could reach. A
// content directory that is a link in the project counts as a part of it.
func TestIntegrationImageOutsideProject(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct {
		name    string
		content func(dir, other string) string // in pgm.yml
		ok      bool
	}{
		{"relative content path", func(dir, other string) string { return "../other/01.md" }, false},
		{"absolute content path", func(dir, other string) string { return filepath.Join(other, "01.md") }, false},
		{"absolute content path through a link in the project", func(dir, other string) string { return filepath.Join(dir, "linked", "01.md") }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := elementProject(t, "", "", map[string]string{"pic.png": redPNG(t, 50, 10), "other/pic.png": redPNG(t, 50, 10)})
			other := filepath.Join(filepath.Dir(dir), "other")
			writeFile(t, filepath.Join(other, "01.md"), "![alfa](pic.png)\n")
			writeFile(t, filepath.Join(other, "pic.png"), redPNG(t, 100, 10))
			if err := os.Symlink(other, filepath.Join(dir, "linked")); err != nil {
				t.Skipf("no symbolic links here: %v", err)
			}
			writeFile(t, filepath.Join(dir, "pgm.yml"),
				"language: en\ncontent: [\""+filepath.ToSlash(tc.content(dir, other))+"\"]\nfonts: { ignore_system: true }\n")
			if !tc.ok {
				if stderr := build(t, ExitUser, dir); !strings.Contains(stderr, "01.md:1: error E-TYPST-COMPILE: ") {
					t.Errorf("stderr = %q, want an error at the image", stderr)
				}
				return
			}
			build(t, ExitOK, dir)
			images := redBoxes(renderBuild(t, dir))
			if len(images) != 1 {
				t.Fatalf("%d images, want 1", len(images))
			}
			wantPixels(t, "width of the image", images[0].right-images[0].left, 100)
		})
	}
}
