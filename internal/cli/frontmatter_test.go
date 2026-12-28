package cli

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 059: the front matter key abstract is an error, so its text is not
// lost without a message (doc 03, Front matter; D-65). The other cases are in
// internal/md.

const abstractInFrontMatter = "---\nabstract: SECRETTEXT\n---\nalfa\n"

// Regression test. It needs no Typst: the build must stop before it.
func TestAbstractInFrontMatterIsError(t *testing.T) {
	const want = "a.md:2:1: error E-SRC-FRONTMATTER-KEY: " + abstractKeyText + "\n"
	files := map[string]string{"pgm.yml": "language: en\ncontent: [a.md]\n", "a.md": abstractInFrontMatter}

	t.Run("check", func(t *testing.T) {
		code, stdout, stderr := run([]string{"check", newProject(t, files)}, testVersion)
		if code != ExitUser || stdout != "" || stderr != want {
			t.Errorf("exit code = %d, stdout = %q, stderr:\n%s\nwant %d, nothing and:\n%s", code, stdout, stderr, ExitUser, want)
		}
	})
	t.Run("build", func(t *testing.T) {
		dir := newProject(t, files)
		bin := fakeTypst(t, typst.PinnedTypstVersion, "")
		code, stdout, stderr := run([]string{"build", "--typst-path", bin, dir}, testVersion)
		if code != ExitUser || stdout != "" || stderr != want {
			t.Errorf("exit code = %d, stdout = %q, stderr:\n%s\nwant %d, nothing and:\n%s", code, stdout, stderr, ExitUser, want)
		}
		if compileArgs(t, bin) != nil {
			t.Error("Typst was run")
		}
		for name := range readTree(t, dir) {
			if strings.HasSuffix(name, ".pdf") {
				t.Errorf("there is a PDF: %s", name)
			}
		}
	})
}

// Acceptance: the document changed as the hint says builds and prints the text once.
// The style of the div is tested in internal/emit, TestDivParagraphStyle.
func TestIntegrationAbstractMovedToDiv(t *testing.T) {
	realTypst(t)
	dir := elementProject(t, "::: {.abstract}\nSECRETTEXT\n:::\n\nalfa\n", "", nil)
	if stderr := build(t, ExitOK, dir); stderr != "" {
		t.Errorf("messages:\n%s", stderr)
	}
	tool, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext is not installed; the text of the PDF is not checked")
	}
	text, err := exec.Command(tool, "-enc", "UTF-8", filepath.Join(dir, "build", "document.pdf"), "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	// The base footer prints the page number.
	if got, want := strings.Join(strings.Fields(string(text)), " "), "SECRETTEXT alfa 1"; got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}
