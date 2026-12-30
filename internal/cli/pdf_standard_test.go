package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 038: output.pdf_standard (R-OUT-2). TestBuildInvocation checks
// that each allowed value reaches the command line of Typst.

// pdfStandards are the allowed values of output.pdf_standard (doc 04), with the
// PDF version and the PDF/A part and level that the PDF declares about itself.
var pdfStandards = []struct{ value, version, part, level string }{
	{"null", "1.7", "", ""},
	{"a-2b", "1.7", "2", "B"},
	{"a-2u", "1.7", "2", "U"},
	{"a-3b", "1.7", "3", "B"},
	{"a-3u", "1.7", "3", "U"},
	{"a-4", "2.0", "4", ""}, // PDF/A-4 has no level
}

// `pgm check` and `pgm build` report a value outside the list at the value in
// pgm.yml, before Typst runs. All invalid forms are tested in internal/config.
func TestPDFStandardRejected(t *testing.T) {
	for _, value := range []string{"a-1a", "ua-1"} {
		t.Run(value, func(t *testing.T) {
			dir := newProject(t, map[string]string{
				"pgm.yml": "language: en\ncontent: [main.md]\noutput: { pdf_standard: " + value + " }\n",
				"main.md": "text\n",
			})
			before := readTree(t, dir)
			want := `pgm\.yml:3:25: error E-CFG-VALUE: [^\n]*` + regexp.QuoteMeta(value) + `[^\n]* \(hint: [^\n]+\)\n`

			code, _, stderr := run([]string{"check", dir}, testVersion)
			if code != ExitUser {
				t.Errorf("pgm check: exit code = %d, want %d", code, ExitUser)
			}
			wantOutput(t, stderr, want)

			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			code, _, stderr = run([]string{"build", "--typst-path", bin, dir}, testVersion)
			if code != ExitUser {
				t.Errorf("pgm build: exit code = %d, want %d", code, ExitUser)
			}
			wantOutput(t, stderr, want)
			if compileArgs(t, bin) != nil {
				t.Error("Typst was run")
			}
			if after := readTree(t, dir); !reflect.DeepEqual(before, after) {
				t.Error("files were written")
			}
		})
	}
}

// Acceptance: the real Typst accepts each allowed value and writes a PDF that
// declares it. This does not validate the PDF: Typst writes the declaration
// itself.
func TestIntegrationPDFStandards(t *testing.T) {
	realTypst(t)
	for _, std := range pdfStandards {
		t.Run(std.value, func(t *testing.T) {
			dir := newProject(t, map[string]string{
				"pgm.yml": "language: bg\ntitle: Проба\ncontent: [main.md]\n" +
					"fonts: { ignore_system: true }\noutput: { pdf_standard: " + std.value + " }\n",
				// The default fonts of the styles are not embedded in Typst.
				"styles.yml": "styles:\n  body: { font: { family: Libertinus Serif } }\n",
				"main.md":    "# Глава\n\nПърви абзац.\n\n- точка\n\n## Раздел\n\nВтори абзац.\n",
			})
			if stderr := build(t, ExitOK, dir); stderr != "" {
				t.Errorf("messages:\n%s", stderr)
			}
			data, err := os.ReadFile(filepath.Join(dir, "build", "document.pdf"))
			if err != nil {
				t.Fatal(err)
			}
			pdf := string(data)
			if !strings.HasPrefix(pdf, "%PDF-"+std.version) {
				t.Errorf("the output starts with %.8q, want PDF %s", pdf, std.version)
			}
			for tag, want := range map[string]string{"part": std.part, "conformance": std.level} {
				got := ""
				if m := regexp.MustCompile(`<pdfaid:` + tag + `>([^<]*)<`).FindStringSubmatch(pdf); m != nil {
					got = m[1]
				}
				if got != want {
					t.Errorf("pdfaid:%s = %q, want %q", tag, got, want)
				}
			}
		})
	}
}
