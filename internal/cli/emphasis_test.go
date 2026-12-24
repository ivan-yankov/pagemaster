package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 052: inline emphasis.

// Acceptance: `pgm check` and `pgm build` both report every marker without a
// partner, with exit code 1 and without Typst (doc 03, Emphasis markers).
func TestEmphasisWithoutPartner(t *testing.T) {
	dir := newProject(t, map[string]string{
		"pgm.yml": "language: bg\ncontent: [a.md, b.md]\n",
		// Each file is read on its own, so its markers do not pair with those
		// of the other file.
		"a.md": "Тук *няма край.\n\n- **a*\n\n5*3 и __х\n",
		"b.md": "край_\n",
	})
	at := func(pos, chars string) string {
		return regexp.QuoteMeta(pos + `: error E-SRC-EMPHASIS: emphasis marker "` + chars + `" has no partner in this block ` +
			"(hint: add the matching marker, or write a backslash before each character for literal text)\n")
	}
	want := at("a.md:1:8", "*") + at("a.md:3:3", "*") + at("a.md:5:2", "*") + at("a.md:5:8", "__") + at("b.md:1:9", "_")

	bin := fakeTypst(t, typst.PinnedTypstVersion, "")
	wantOutput(t, build(t, ExitUser, "--typst-path", bin, dir), want)
	if compileArgs(t, bin) != nil {
		t.Error("Typst was run")
	}
	noTypst(t)
	wantOutput(t, build(t, ExitUser, dir), want)
	code, stdout, stderr := run([]string{"check", dir}, testVersion)
	if code != ExitUser || stdout != "" {
		t.Errorf("pgm check: exit code = %d, stdout = %q; want %d and nothing", code, stdout, ExitUser)
	}
	wantOutput(t, stderr, want)
}

// Acceptance: a Bulgarian document with the three forms and nesting builds to
// a PDF with the text and with a font for each form.
func TestIntegrationEmphasis(t *testing.T) {
	realTypst(t)
	dir := newProject(t, map[string]string{
		"pgm.yml":    "language: bg\ncontent: [main.md]\nfonts: { ignore_system: true }\n",
		"styles.yml": "styles:\n  body: { font: { family: \"Libertinus Serif\" }, bold: false, italic: false }\n",
		"main.md": "Тук има *курсив*, **получер** и __подчертан__ текст.\n\n" +
			"Вложени: *курсив с **получер** вътре*, **получер с __подчертан *курсив*__**(скоба).\n\n" +
			"Знаци: **#x \\$ [y] *@z // = ~*** и\n*нов\nред*.\n",
	})
	if stderr := build(t, ExitOK, dir); stderr != "" {
		t.Errorf("messages:\n%s", stderr)
	}
	path := filepath.Join(dir, "build", "document.pdf")
	pdf, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, font := range []string{"Regular", "Bold", "Italic", "BoldItalic"} {
		if !regexp.MustCompile(`/FontName\s*/[A-Z]{6}\+LibertinusSerif-` + font + `\b`).Match(pdf) {
			t.Errorf("the PDF does not embed the %s font", font)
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
	const want = "Тук има курсив, получер и подчертан текст. " +
		"Вложени: курсив с получер вътре, получер с подчертан курсив(скоба). " +
		"Знаци: #x $ [y] @z // = ~ и нов ред."
	if got := strings.Join(strings.Fields(string(text)), " "); !strings.HasPrefix(got, want) {
		t.Errorf("text = %q, want %q", got, want)
	}
}

// The project of the visual check (scripts/visual-022.sh) builds to a PDF.
func TestIntegrationVisualFormat(t *testing.T) {
	realTypst(t)
	dir := copyProject(t, filepath.Join("..", "..", "testdata", "visual", "022", "format"))
	build(t, ExitOK, dir)
	if !isFile(filepath.Join(dir, "build", "visual-022-format.pdf")) {
		t.Error("there is no PDF")
	}
}
