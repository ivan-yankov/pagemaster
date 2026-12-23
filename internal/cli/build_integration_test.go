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

// The real Typst reports a missing font family as a warning; the text is kept
// in a fallback font (doc 10).
func TestIntegrationMissingFont(t *testing.T) {
	t.Skip("the font family of a style is applied from task 023 on")
	realTypst(t)
	dir := newProject(t, map[string]string{
		"pgm.yml":    "language: bg\ncontent: [main.md]\nfonts: { ignore_system: true }\n",
		"styles.yml": "styles:\n  body: { font: { family: No Such Font } }\n",
		"main.md":    "текст\n",
	})
	stderr := build(t, ExitOK, dir)
	if !regexp.MustCompile(`(?mi)^.+: warning W-FONT-MISSING: .*no such font`).MatchString(stderr) {
		t.Errorf("no W-FONT-MISSING warning that names the family:\n%s", stderr)
	}
	if !isFile(filepath.Join(dir, "build", "document.pdf")) {
		t.Error("there is no PDF")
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
	wantOutput(t, build(t, ExitUser, "--typst-path", wrapper, dir), noFontMessage)
	if isFile(filepath.Join(dir, "build", "document.pdf")) {
		t.Error("there is a PDF")
	}
}
