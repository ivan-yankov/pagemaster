package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// These tests run the real Typst and are skipped without it.

func buildPDF(t *testing.T, dir string) string {
	t.Helper()
	build(t, ExitOK, dir)
	pdf, err := os.ReadFile(filepath.Join(dir, "build", "plain-bg.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(pdf), "%PDF-") {
		t.Fatalf("the output starts with %.8q, want a PDF", pdf)
	}
	return string(pdf)
}

func TestIntegrationPlainBulgarianDocument(t *testing.T) {
	realTypst(t)
	dir := copyProject(t, plainProject)
	buildPDF(t, dir)

	t.Run("text", func(t *testing.T) {
		tool, err := exec.LookPath("pdftotext")
		if err != nil {
			t.Skip("pdftotext is not installed; the text of the PDF is not checked")
		}
		out, err := exec.Command(tool, "-enc", "UTF-8", filepath.Join(dir, "build", "plain-bg.pdf"), "-").Output()
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Join(strings.Fields(string(out)), " ")
		for _, want := range []string{
			"Здравей, свят!", "- тук няма списък", `бр. #1, т.е. "евтино" [виж бележка] - 100% ~ 50/50...`,
			"Глава първа", "= Това не е заглавие, а // това не е коментар:",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("the PDF does not contain %q:\n%s", want, got)
			}
		}
	})
}

// The date is not an input of the build (INV-ARCH-1, D-37).
func TestIntegrationReproducibleBuild(t *testing.T) {
	realTypst(t)
	dir := copyProject(t, plainProject)
	t.Setenv("SOURCE_DATE_EPOCH", "1")
	first := buildPDF(t, dir)
	t.Setenv("SOURCE_DATE_EPOCH", "1000000000")
	if second := buildPDF(t, dir); first != second {
		t.Error("two builds with different SOURCE_DATE_EPOCH give different PDF files")
	}
}

// A document with several styles builds without a message and embeds the font of
// each style. Only fonts embedded in Typst are used.
func TestIntegrationSeveralStyles(t *testing.T) {
	realTypst(t)
	dir := newProject(t, map[string]string{
		"pgm.yml": "language: bg\ncontent: [main.md]\nfonts: { ignore_system: true }\n",
		"styles.yml": `styles:
  body:
    font: { family: "Libertinus Serif", color: "#202020" }
    spacing: { after_other: 4pt }
  h2:
    font: { family: "DejaVu Sans Mono", background: "#ffeecc" }
    underline: true
  h3:
    font: { family: "Libertinus Serif" }
    bold: false
    italic: true
    align: center
`,
		"main.md": "# Глава\n\nПърви абзац.\n\nВтори абзац.\n\n## Раздел\n\nТрети абзац.\n\n### Точка\n\nКрай.\n",
	})
	if stderr := build(t, ExitOK, dir); stderr != "" {
		t.Errorf("messages:\n%s", stderr)
	}
	path := filepath.Join(dir, "build", "document.pdf")
	pdf, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, font := range []string{
		"LibertinusSerif-Regular", "LibertinusSerif-Bold", "LibertinusSerif-Italic", "DejaVuSansMono-Bold",
	} {
		if !regexp.MustCompile(`/FontName/[A-Z]{6}\+` + font + `\b`).Match(pdf) {
			t.Errorf("the PDF does not embed %s", font)
		}
	}

	tool, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext is not installed; the text of the PDF is not checked")
	}
	text, err := exec.Command(tool, "-enc", "UTF-8", path, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	const want = "1. Глава Първи абзац. Втори абзац. 1.1. Раздел Трети абзац. 1.1.1. Точка Край."
	if got := strings.Join(strings.Fields(string(text)), " "); !strings.HasPrefix(got, want) {
		t.Errorf("text = %q, want %q", got, want)
	}
}

// TestINV_FONT_1: the PDF embeds every font it uses (doc 10). Only the fonts
// embedded in Typst are used, so the result does not depend on the machine.
func TestINV_FONT_1(t *testing.T) {
	realTypst(t)
	dir := newProject(t, map[string]string{
		"pgm.yml": "language: bg\ncontent: [main.md]\nfonts: { ignore_system: true }\n",
		"styles.yml": `styles:
  body: { font: { family: "Libertinus Serif" } }
  h1: { font: { family: "DejaVu Sans Mono" }, bold: true }
`,
		"main.md": "# Глава\n\nТекст.\n",
	})
	build(t, ExitOK, dir)
	pdf, err := os.ReadFile(filepath.Join(dir, "build", "document.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	for _, font := range []string{"LibertinusSerif-Regular", "DejaVuSansMono-Bold"} {
		if !regexp.MustCompile(`/FontName\s*/[A-Z]{6}\+` + font + `\b`).Match(pdf) {
			t.Errorf("the PDF does not name the font %s", font)
		}
	}
	// A font that is only named has a descriptor without a font file.
	descriptors := len(regexp.MustCompile(`/Type\s*/FontDescriptor\b`).FindAll(pdf, -1))
	files := len(regexp.MustCompile(`/FontFile[23]?\s+\d+\s+\d+\s+R\b`).FindAll(pdf, -1))
	if descriptors < 2 || files != descriptors {
		t.Errorf("%d font descriptors and %d embedded font files, want the same number, at least 2", descriptors, files)
	}
}

// The real Typst reports a missing font family as a warning; the text is kept
// in a fallback font (doc 10).
func TestIntegrationMissingFont(t *testing.T) {
	realTypst(t)
	dir := newProject(t, map[string]string{
		"pgm.yml":    "language: bg\ncontent: [main.md]\nfonts: { ignore_system: true }\n",
		"styles.yml": "styles:\n  body: { font: { family: No Such Font } }\n",
		"main.md":    "текст\n",
	})
	stderr := build(t, ExitOK, dir)
	// Once, although the library uses the family at several places (doc 08).
	if n := len(regexp.MustCompile(`(?mi)^.+: warning W-FONT-MISSING: .*no such font`).FindAllString(stderr, -1)); n != 1 {
		t.Errorf("%d W-FONT-MISSING warnings that name the family, want 1:\n%s", n, stderr)
	}
	if strings.Contains(stderr, "pgm.typ") {
		t.Errorf("a warning has a position in the library:\n%s", stderr)
	}
	if !isFile(filepath.Join(dir, "build", "document.pdf")) {
		t.Error("there is no PDF")
	}
}

// A real Typst error is reported at the Markdown file and line. PDF/A does not
// allow a character without a glyph, here U+12000. Typst counts U+2028 as a line
// end, so one in an earlier paragraph must not move the position.
func TestIntegrationTypstErrorPosition(t *testing.T) {
	realTypst(t)
	for _, tc := range []struct{ name, earlier string }{
		{"plain", "one two"},
		{"after U+2028", "one\u2028two\u2028three\u2028four"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{
				"pgm.yml": "language: en\ncontent: [main.md, chapters/01.md]\n" +
					"fonts: { ignore_system: true }\noutput: { pdf_standard: a-2b }\n",
				// The default fonts of the styles are not embedded in Typst.
				"styles.yml":     "styles:\n  body: { font: { family: Libertinus Serif } }\n",
				"main.md":        "first\n",
				"chapters/01.md": tc.earlier + "\n\nmiddle\n\nbad \U00012000 character\n\nlast\n",
			})
			wantOutput(t, build(t, ExitUser, dir), `chapters/01\.md:5: error E-TYPST-COMPILE: [^\n]+\n`)
			if isFile(filepath.Join(dir, "build", "document.pdf")) {
				t.Error("there is a PDF")
			}
		})
	}
}

// A Typst without embedded fonts finds no font at all here. It would write a
// PDF without text and exit with 0, so the build must fail (doc 08, doc 10).
func TestIntegrationNoUsableFont(t *testing.T) {
	realTypst(t)
	if runtime.GOOS == "windows" {
		t.Skip("the typst wrapper is a POSIX shell script; skipped on Windows")
	}
	bin, err := exec.LookPath("typst")
	if err != nil {
		t.Fatal(err)
	}
	if bin, err = filepath.Abs(bin); err != nil {
		t.Fatal(err)
	}
	// A flag, because pgm removes the TYPST_* variables.
	wrapper := filepath.Join(t.TempDir(), "typst")
	script := `#!/bin/sh
case " $* " in
*" --version "*) exec '` + bin + `' "$@" ;;
esac
exec '` + bin + `' "$@" --ignore-embedded-fonts
`
	if err := os.WriteFile(wrapper, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := newProject(t, map[string]string{
		"pgm.yml": "language: bg\ncontent: [main.md]\nfonts: { ignore_system: true }\n",
		"main.md": "текст\n",
	})
	// Typst also warns about each family of the styles that it does not find.
	const missing = `(?:.+: warning W-FONT-MISSING: .+\n)*`
	wantOutput(t, build(t, ExitUser, "--typst-path", wrapper, dir), missing+noFontMessage+missing)
	if isFile(filepath.Join(dir, "build", "document.pdf")) {
		t.Error("there is a PDF")
	}
}
