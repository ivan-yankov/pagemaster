package emit

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// builtinProbe is the probe string of doc 04, "Spacing model".
const builtinProbe = "ÉÅÖŃŻ ЙЁ бвйф fgjpqy рдуцщ 0123456789 ()[]{} ΆΈΉΊΌΎΏ ΐΰ"

// styled returns the base configuration with the given styles.yml on top.
func styled(t *testing.T, stylesYML string) *config.Resolved {
	t.Helper()
	return styledText(t, stylesYML, nil)
}

func styledText(t *testing.T, stylesYML string, text *config.Text) *config.Resolved {
	t.Helper()
	return resolved(t, config.Layer{PGM: &config.PGM{Text: text}, Styles: loadStyles(t, stylesYML)})
}

func loadStyles(t *testing.T, stylesYML string) *config.Styles {
	t.Helper()
	path := filepath.Join(t.TempDir(), "styles.yml")
	if err := os.WriteFile(path, []byte(stylesYML), 0o644); err != nil {
		t.Fatal(err)
	}
	styles, err := config.LoadStyles(path)
	if err != nil {
		t.Fatal(err)
	}
	return styles
}

// block is a block with plain text: a paragraph, or a heading when level > 0.
type block struct {
	level int
	text  string
}

func (b block) style() string {
	if b.level == 0 {
		return "body"
	}
	return "h" + strconv.Itoa(b.level)
}

// emitBlocks emits blocks for the tests of styles and spacing. The headings are
// unnumbered: their ink is only the given text, and every level is allowed
// (INV-NUM-13). Numbered headings are tested in heading_test.go.
func emitBlocks(t *testing.T, cfg *config.Resolved, blocks ...block) *Output {
	t.Helper()
	doc := &ir.Document{}
	for i, b := range blocks {
		pos := srcPos("main.md", 1+2*i, 1)
		children := []ir.Node{&ir.Text{Pos: pos, Value: b.text}}
		if b.level == 0 {
			doc.Children = append(doc.Children, &ir.Paragraph{Pos: pos, Children: children})
		} else {
			doc.Children = append(doc.Children, &ir.Heading{
				Pos: pos, Level: b.level, Attrs: ir.Attrs{Unnumbered: true}, Children: children,
			})
		}
	}
	return emitDoc(t, doc, cfg, &resolve.Result{})
}

// harnessPrelude is available to every harness body.
const harnessPrelude = `#import "pgm.typ": pm-p
#let probe = ` + `"` + builtinProbe + `"` + `
// Compares two lengths. Needs context.
#let near(what, got, want, tol: 0.01pt) = assert(
  calc.abs((got - want).to-absolute().pt()) <= tol.pt(),
  message: what + ": got " + repr(got.to-absolute()) + ", want " + repr(want.to-absolute()),
)
#let height(body) = measure(width: 400pt, body).height
// The text edges of a family by the method of doc 04: the largest top and the
// largest bottom, independently, of its four variants. Needs context.
#let reference(family, probe) = {
  let largest(t, b) = calc.max(..for w in ("regular", "bold") {
    for s in ("normal", "italic") {
      (measure(text(font: family, weight: w, style: s, size: 100pt, top-edge: t, bottom-edge: b, probe)).height / 100pt,)
    }
  })
  (largest("bounds", "baseline"), largest("baseline", "bounds"))
}
`

// The text edges of Libertinus Serif (doc 04, Text edges), in em. The probe in
// regular text reaches the bottom edge but only 0.82em up.
const (
	serifTop        = 0.858
	serifBottom     = 0.238
	serifRegularTop = 0.82
)

// harness returns the replacements that lay out body, Typst code that calls the
// library, on pages set up by page, the arguments of Typst's page.
func harness(t *testing.T, out *Output, page, body string) map[string]string {
	t.Helper()
	// After pm-setup, which sets the page from the configuration, with the base
	// footer (task 027).
	const include = "#include \"body.typ\""
	main := generated(t, out, "main.typ")
	if !strings.Contains(main, include) {
		t.Fatalf("main.typ does not include body.typ:\n%s", main)
	}
	return map[string]string{
		"main.typ": strings.Replace(main, include, "#set page("+page+")\n#set page(header: none, footer: none)\n"+include, 1),
		"body.typ": harnessPrelude + body,
	}
}

// emittedWith returns body.typ with placeholder words replaced by Typst code.
// The test controls the content of a block without knowing the call around it.
func emittedWith(t *testing.T, out *Output, code map[string]string) string {
	t.Helper()
	body := generated(t, out, "body.typ")
	for word, c := range code {
		if !strings.Contains(body, word) {
			t.Fatalf("body.typ does not contain the text %q:\n%s", word, body)
		}
		body = strings.ReplaceAll(body, word, c)
	}
	return keepChapters(generated(t, out, "body.typ"), body)
}

// keepChapters gives the metadata for {chapter} in body, a copy of original with
// other words, its original text: the words that the tests replace are
// those of the printed text.
func keepChapters(original, body string) string {
	chapters := chapterMetadata.FindAllString(original, -1)
	return chapterMetadata.ReplaceAllStringFunc(body, func(string) string {
		chapter := chapters[0]
		chapters = chapters[1:]
		return chapter
	})
}

var chapterMetadata = regexp.MustCompile(`#metadata\(.*\)<pm-chapter>`)

// render compiles to PNG and returns the pages.
func render(t *testing.T, bin string, out *Output, replace map[string]string, pixelsPerPt float64, fontPaths ...string) []*image.NRGBA {
	t.Helper()
	root := writeBuild(t, out, replace)
	args := []string{"--color", "never", "compile", "--root", root, "--ignore-system-fonts",
		"--ppi", strconv.FormatFloat(72*pixelsPerPt, 'f', -1, 64)}
	for _, p := range fontPaths {
		args = append(args, "--font-path", p)
	}
	args = append(args, filepath.Join(root, "build", "main.typ"), filepath.Join(root, "page-{0p}.png"))
	if msg, err := exec.Command(bin, args...).CombinedOutput(); err != nil {
		t.Fatalf("typst: %v\n%s", err, msg)
	}
	files, err := filepath.Glob(filepath.Join(root, "page-*.png"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no pages were rendered (%v)", err)
	}
	sort.Strings(files)
	var pages []*image.NRGBA
	for _, name := range files {
		pages = append(pages, readPNG(t, name))
	}
	return pages
}

func readPNG(t *testing.T, name string) *image.NRGBA {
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
	if n, ok := img.(*image.NRGBA); ok {
		return n
	}
	n := image.NewNRGBA(img.Bounds())
	draw.Draw(n, n.Bounds(), img, img.Bounds().Min, draw.Src)
	return n
}

// band is a run of pixel rows, last included.
type band struct{ first, last int }

func (b band) rows() int { return b.last - b.first + 1 }

// bands returns the runs of rows with at least one matching pixel.
func bands(img *image.NRGBA, match func(r, g, b uint8) bool) []band {
	var out []band
	for y := 0; y < img.Rect.Dy(); y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+4*img.Rect.Dx()]
		found := false
		for x := 0; x < len(row) && !found; x += 4 {
			found = match(row[x], row[x+1], row[x+2])
		}
		switch {
		case !found:
		case len(out) > 0 && out[len(out)-1].last == y-1:
			out[len(out)-1].last = y
		default:
			out = append(out, band{y, y})
		}
	}
	return out
}

// ink matches black text; a faint anti-aliased edge does not count.
func ink(r, g, b uint8) bool { return r < 200 && g < 200 && b < 200 }

// fontCase is a font family the tests need. paths is what Typst needs to find it.
type fontCase struct {
	family string
	paths  func(t *testing.T) []string
}

func embedded(*testing.T) []string { return nil }

var (
	libertinus = fontCase{"Libertinus Serif", embedded}
	dejaVuMono = fontCase{"DejaVu Sans Mono", embedded} // the code font of the base template
	notoSerif  = fontCase{"Noto Serif", notoSerifPaths} // the body font of the base template
)

// notoDirEnv names a directory with the static Noto Serif files.
const notoDirEnv = "PGM_TEST_NOTO_SERIF_DIR"

// notoSerifPaths returns a directory with only the four Noto Serif files, or
// skips the test when the font is not installed.
func notoSerifPaths(t *testing.T) []string {
	t.Helper()
	const regular = "NotoSerif-Regular.ttf"
	dirs := []string{os.Getenv(notoDirEnv)}
	if dirs[0] == "" {
		dirs = []string{
			"/usr/share/fonts", "/usr/local/share/fonts", "/Library/Fonts",
			"/snap/kf6-core24/current/usr/share/fonts/truetype/noto",
		}
		if home, err := os.UserHomeDir(); err == nil {
			dirs = append(dirs, filepath.Join(home, ".fonts"), filepath.Join(home, ".local", "share", "fonts"),
				filepath.Join(home, "Library", "Fonts"))
		}
	}
	found := ""
	for _, dir := range dirs {
		// Unreadable and missing directories are skipped.
		filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && d.Name() == regular {
				found = filepath.Dir(path)
				return filepath.SkipAll
			}
			return nil
		})
		if found != "" {
			break
		}
	}
	if found == "" {
		if dir := os.Getenv(notoDirEnv); dir != "" {
			t.Fatalf("%s=%s has no %s", notoDirEnv, dir, regular)
		}
		t.Skipf("the font Noto Serif is not installed (%s not found); install it or set %s to its directory", regular, notoDirEnv)
	}
	dst := t.TempDir()
	for _, variant := range []string{"Regular", "Bold", "Italic", "BoldItalic"} {
		name := "NotoSerif-" + variant + ".ttf"
		data, err := os.ReadFile(filepath.Join(found, name))
		if err != nil {
			t.Skipf("the font Noto Serif %s is not installed: %v", variant, err)
		}
		if err := os.WriteFile(filepath.Join(dst, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return []string{dst}
}

// props are style properties: YAML key to YAML value.
type props map[string]string

// plainStyles is styles.yml in which body, h1 to h6 and code have the given
// size and no spacing, emphasis or keep rule. body and the headings have the
// given family, code has the code font. change overrides properties by style.
func plainStyles(family string, size float64, change map[string]props) string {
	var b strings.Builder
	b.WriteString("styles:\n")
	for _, name := range []string{"body", "h1", "h2", "h3", "h4", "h5", "h6", "code"} {
		if name == "code" {
			family = dejaVuMono.family
		}
		all := props{
			"font": fmt.Sprintf("{ family: %q, size: %gpt }", family, size),
			"bold": "false", "italic": "false", "align": "left", "keep_with_next": "false",
			"spacing": "{ before_same: 0pt, before_other: 0pt, after_same: 0pt, after_other: 0pt }",
		}
		for key, value := range change[name] {
			all[key] = value
		}
		fmt.Fprintf(&b, "  %s:\n", name)
		for key, value := range all {
			fmt.Fprintf(&b, "    %s: %s\n", key, value)
		}
	}
	return b.String()
}
