package cli

import (
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 064: a project without content, and empty content files (doc 04, Missing and empty
// content; D-70).

const (
	hintNoContent    = "list at least one content file, e.g. content: [article.md]"
	hintEmptyContent = "write text in the file, or remove it from content"
)

// noContent matches the one line for a project without content. place is a regular expression.
func noContent(place string) string {
	return addMessage(place, "E-PRJ-NO-CONTENT", hintNoContent)
}

// emptyContent matches the one warning for the empty content file name.
func emptyContent(name string) string {
	return regexp.QuoteMeta(name) + `: warning W-PRJ-EMPTY-CONTENT: [^\n]+ ` + regexp.QuoteMeta("(hint: "+hintEmptyContent+")") + `\n`
}

// noContentCase is a pgm.yml without content and the place of the error, a regular expression.
type noContentCase struct{ name, config, place string }

func noContentCases() []noContentCase {
	return []noContentCase{
		{"empty pgm.yml", "", `pgm\.yml`},
		{"pgm.yml with only a comment", "# content: [main.md]\n", `pgm\.yml`},
		{"pgm.yml with only null", "null\n", `pgm\.yml`},
		{"pgm.yml with only a tilde", "~\n", `pgm\.yml`},
		{"pgm.yml with only a document start", "---\n", `pgm\.yml`},
		{"no key", "name: d\nlanguage: en\n", `pgm\.yml`},
		{"no value", "name: d\ncontent:\nlanguage: en\n", `pgm\.yml:2:1`},
		{"null", "name: d\nlanguage: en\ncontent: null\n", `pgm\.yml:3:1`},
		{"tilde", "content: ~\n", `pgm\.yml:1:1`},
		{"empty list", "name: d\n\ncontent: []\n", `pgm\.yml:3:1`},
		{"key that is not at the start of the line", "{ name: d, content: [] }\n", `pgm\.yml:1:12`},
	}
}

// Acceptance: every form without content is one error, at the key when there is one.
func TestNoContent(t *testing.T) {
	for _, tc := range noContentCases() {
		t.Run(tc.name, func(t *testing.T) {
			wantInputErrors(t, newProject(t, map[string]string{"pgm.yml": tc.config, "main.md": "# Main\n"}), noContent(tc.place))
		})
	}
}

// Doc 04: the error is reported with the other configuration errors and hides none of them.
func TestNoContentWithOtherErrors(t *testing.T) {
	const unknown = "E-CFG-UNKNOWN-KEY"
	const base = "language: en\ncontent: []\n"
	here := noContent(`pgm\.yml:2:1`)
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"unknown key", map[string]string{"pgm.yml": base + "nope: 1\n"}, here + messageAt("pgm.yml:3:1", unknown)},
		{"unknown key, no content key", map[string]string{"pgm.yml": "nope: 1\n"}, noContent(`pgm\.yml`) + messageAt("pgm.yml:1:1", unknown)},
		{"unknown key, null", map[string]string{"pgm.yml": "nope: 1\ncontent: null\n"}, messageAt("pgm.yml:1:1", unknown) + here},
		{"wrong type of another key", map[string]string{"pgm.yml": base + "name: [d]\n"}, here + `pgm\.yml:3:\d+: error E-CFG-TYPE: [^\n]+\n`},
		{"missing bibliography", map[string]string{"pgm.yml": base + "bibliography: gone.bib\n"}, here + messageAt("pgm.yml:3:1", "E-PRJ-MISSING-FILE")},
		{"invalid output name", map[string]string{"pgm.yml": base + "output: { file: a/b.pdf }\n"}, here + `pgm\.yml:3:\d+: error E-CFG-VALUE: [^\n]+\n`},
		{"unknown template", map[string]string{"pgm.yml": base + "template: nope\n"}, here + messageAt("pgm.yml:3:1", "E-CFG-VALUE")},
		{"unknown language", map[string]string{"pgm.yml": "language: xx\ncontent: []\n"}, `pgm\.yml:1:\d+: error E-I18N-LANG: [^\n]+\n` + here},
		{"files of the project", map[string]string{
			"pgm.yml": base, "layout.yml": "nope: 1\n", "styles.yml": "nope: 1\n", "locales/en.yml": "nope: 1\n",
		}, messageAt("layout.yml:1:1", unknown) + messageAt("locales/en.yml:1:1", unknown) + here + messageAt("styles.yml:1:1", unknown)},
		// Found only after the project and the template are merged.
		{"merged styles", map[string]string{"pgm.yml": base, "styles.yml": "styles:\n  x: {based_on: nope}\n"},
			here + messageAt("styles.yml:2:7", "E-CFG-PARENT")},
		{"pgm.yml in the template", map[string]string{
			"pgm.yml": base + "template: my\n", "templates/my/layout.yml": "nope: 1\n", "templates/my/pgm.yml": strayConfig,
		}, here + messageAt("templates/my/layout.yml:1:1", unknown) + templateConfig("my")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantInputErrors(t, newProject(t, tc.files), tc.want)
		})
	}
}

// Doc 04: no such error when pgm.yml cannot be read, does not parse or is not a mapping, or when
// content already has an error.
func TestNoContentNotReported(t *testing.T) {
	line := func(code string) string { return `pgm\.yml(:\d+(:\d+)?)?: error ` + code + `: [^\n]+\n` }
	for _, tc := range []struct{ name, config, want string }{
		{"syntax error", "name: [\n", line("E-CFG-SYNTAX")},
		{"syntax error after the empty list", "content: []\nname: [\n", line("E-CFG-SYNTAX")},
		{"pgm.yml is a list", "- main.md\n", line("E-CFG-TYPE")},
		{"pgm.yml is a string", "main.md\n", line("E-CFG-TYPE")},
		{"content is a string", "content: main.md\n", line("E-CFG-TYPE")},
		{"content is an empty string", "content: \"\"\n", line("E-CFG-TYPE")},
		{"content is a mapping", "content: {}\n", line("E-CFG-TYPE")},
		{"content with a list", "content: [[main.md]]\n", line("E-CFG-TYPE")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantInputErrors(t, newProject(t, map[string]string{"pgm.yml": tc.config, "main.md": "# Main\n"}), tc.want)
		})
	}
	t.Run("pgm.yml is a directory", func(t *testing.T) {
		wantInputErrors(t, newProject(t, map[string]string{"pgm.yml/x": ""}), line("E-CFG-READ"))
	})
}

// Acceptance: in a project without content, pgm add gives E-ADD-CONTENT and changes no file. Most of
// the forms are also in TestAddErrors.
func TestAddWithoutContent(t *testing.T) {
	column := regexp.MustCompile(`(:\d+):\d+$`)
	for _, tc := range noContentCases() {
		for _, kind := range []string{"chapter", "appendix"} {
			t.Run(tc.name+"/"+kind, func(t *testing.T) {
				root := addProject(t, map[string]string{"pgm.yml": tc.config, "main.md": "# Main\n"})
				// E-ADD-CONTENT names the line without a column.
				place := column.ReplaceAllString(tc.place, "$1")
				wantOutput(t, addFails(t, root, ExitUser, kind, "new"), addMessage(place, "E-ADD-CONTENT", hintAddShape))
			})
		}
	}
}

// Acceptance: pgm fonts does not need content.
func TestFontsWithoutContent(t *testing.T) {
	for _, tc := range noContentCases() {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{"pgm.yml": tc.config})
			bin := fakeTypstFonts(t, typst.PinnedTypstVersion, printListing)
			code, stdout, stderr := run([]string{"fonts", "--typst-path", bin, dir}, testVersion)
			if code != ExitOK || stdout != fontReport || stderr != "" {
				t.Errorf("exit code = %d, want %d; stdout:\n%s\nwant:\n%s\nstderr, want empty:\n%s", code, ExitOK, stdout, fontReport, stderr)
			}
		})
	}
	t.Run("with another error", func(t *testing.T) {
		noTypst(t)
		code, stdout, stderr := run([]string{"fonts", newProject(t, map[string]string{"pgm.yml": "nope: 1\n"})}, testVersion)
		if code != ExitUser || stdout != "" {
			t.Errorf("exit code = %d, want %d; stdout = %q, want empty", code, ExitUser, stdout)
		}
		wantOutput(t, stderr, messageAt("pgm.yml:1:1", "E-CFG-UNKNOWN-KEY"))
	})
}

// Acceptance: pgm doctor does not need content.
func TestDoctorWithoutContent(t *testing.T) {
	const fontDir = "font dir: fonts (not found)\n"
	home := t.TempDir()
	for _, tc := range noContentCases() {
		t.Run(tc.name, func(t *testing.T) {
			bin := fakeTypst(t, typst.PinnedTypstVersion, "")
			t.Setenv("PGM_HOME", home)
			chdir(t, newProject(t, map[string]string{"pgm.yml": tc.config}))
			checkDoctor(t, doctorHead(home)+"typst: "+typst.PinnedTypstVersion+" ("+bin+")\n"+fontDir, "--typst-path", bin)
		})
	}
	t.Run("no Typst", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("the message for an unsupported platform is different; skipped on Windows")
		}
		noTypst(t)
		t.Setenv("PGM_HOME", home)
		chdir(t, newProject(t, map[string]string{"pgm.yml": ""}))
		code, stdout, stderr := runDoctor(t)
		if want := doctorHead(home) + "typst: not usable\n" + fontDir; code != ExitEnv || stdout != want {
			t.Errorf("exit code = %d, want %d; stdout:\n%s\nwant:\n%s", code, ExitEnv, stdout, want)
		}
		wantOutput(t, stderr, `pgm: error E-TYPST-MISSING: [^\n]+\n`)
	})
}

// wantContentWarnings checks that check and build succeed with the warnings want, that the build
// writes the PDF, and that check --strict exits with 1. The Typst is a fake.
func wantContentWarnings(t *testing.T, dir, want string) {
	t.Helper()
	code, stdout, stderr := run([]string{"check", dir}, testVersion)
	if code != ExitOK || stdout != "" {
		t.Errorf("pgm check: exit code = %d, want %d; stdout = %q, want empty", code, ExitOK, stdout)
	}
	wantOutput(t, stderr, want)

	code, _, stderr = run([]string{"check", "--strict", dir}, testVersion)
	if code != ExitUser {
		t.Errorf("pgm check --strict: exit code = %d, want %d", code, ExitUser)
	}
	wantOutput(t, stderr, strings.ReplaceAll(want, ": warning ", ": error "))

	wantOutput(t, build(t, ExitOK, "--typst-path", fakeTypst(t, typst.PinnedTypstVersion, ""), dir), want)
	if pdfs, err := filepath.Glob(filepath.Join(dir, "build", "*.pdf")); err != nil || len(pdfs) != 1 {
		t.Errorf("pgm build wrote the PDFs %q, want one", pdfs)
	}
}

// Acceptance: every form of an empty content file gives the warning, and the build succeeds. White
// space other than spaces, tabs and line ends is still text, so it makes a paragraph.
func TestEmptyContentFile(t *testing.T) {
	const config = "language: en\ncontent: [main.md]\n"
	for _, tc := range []struct {
		name, src  string
		paragraphs int // in build/body.typ
	}{
		{"0 bytes", "", 0},
		{"white space", " \t\n\n  \n", 0},
		{"CRLF", "\r\n\r\n", 0},
		{"no-break space", "\u00a0\n", 1},
		{"Unicode white space", "\u00a0\n\u2003\u3000\n", 1},
		{"byte order mark", "\ufeff", 0},
		{"byte order mark and white space", "\ufeff \n", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{"pgm.yml": config, "main.md": tc.src})
			wantContentWarnings(t, dir, emptyContent("main.md"))
			body := readFile(t, filepath.Join(dir, "build", "body.typ"))
			if p, all := strings.Count(body, "#pm-p("), strings.Count(body, "#pm-"); p != tc.paragraphs || all != p {
				t.Errorf("body.typ has %d paragraphs and %d elements, want %d paragraphs and nothing else:\n%s", p, all, tc.paragraphs, body)
			}
		})
	}
	t.Run("the same file twice", func(t *testing.T) {
		wantContentWarnings(t, newProject(t, map[string]string{"pgm.yml": "language: en\ncontent: [main.md, main.md]\n", "main.md": ""}),
			emptyContent("main.md")+emptyContent("main.md"))
	})
	t.Run("several files, named as written", func(t *testing.T) {
		wantContentWarnings(t, newProject(t, map[string]string{
			"pgm.yml": "language: en\ncontent: [z.md, main.md, ./sub/../a.md]\n", "z.md": "\n", "main.md": "# Main\n", "a.md": "", "sub/x": "",
		}), emptyContent("./sub/../a.md")+emptyContent("z.md"))
	})
}

// A file with only front matter is not empty, and a file with any text is not.
func TestNotEmptyContentFile(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"empty front matter", emptyFront, ""},
		{"front matter after a byte order mark", "\ufeff" + emptyFront, ""},
		{"front matter with a key", "---\nother: x\n---\n", `main\.md:2:1: warning W-SRC-[A-Z-]+: [^\n]+\n`},
		{"one letter", "a", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{"pgm.yml": "language: en\ncontent: [main.md]\n", "main.md": tc.src})
			code, _, stderr := run([]string{"check", dir}, testVersion)
			if code != ExitOK {
				t.Errorf("pgm check: exit code = %d, want %d", code, ExitOK)
			}
			wantOutput(t, stderr, tc.want)
			wantOutput(t, build(t, ExitOK, "--typst-path", fakeTypst(t, typst.PinnedTypstVersion, ""), dir), tc.want)
		})
	}
}

// The warning does not hide errors in other files, and they do not hide it. Only a content file
// that is not read does (TestEncodingWithOtherMessages).
func TestEmptyContentFileWithErrors(t *testing.T) {
	const config = "language: en\ncontent: [a.md, main.md]\n"
	for _, tc := range []struct{ name, config, src, want string }{
		{"source error", config, "{gone}\n", emptyContent("a.md") + messageAt("main.md:1:1", "E-SRC-DIRECTIVE")},
		{"unknown reference", config, "See {@fig:gone}.\n", emptyContent("a.md") + messageAt("main.md:1:5", "E-REF-UNKNOWN")},
		{"bibliography with bad bytes", config + "bibliography: refs.bib\n", "Text.\n", emptyContent("a.md") + badEncoding(`refs\.bib:1`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{"pgm.yml": tc.config, "a.md": "", "main.md": tc.src, "refs.bib": "\xff\n"})
			wantStopped(t, dir, tc.want)
		})
	}
}

// Doc 11: pgm add prints no warnings.
func TestAddEmptyContentFile(t *testing.T) {
	root := addProject(t, map[string]string{"pgm.yml": contentConfig("main.md"), "main.md": ""})
	addOK(t, root, "chapter", "new", "chapters/01-new.md")
}

// Acceptance: the build with the real Typst succeeds, and an empty file adds nothing.
func TestIntegrationEmptyContentFile(t *testing.T) {
	realTypst(t)
	dir := newProject(t, map[string]string{
		"pgm.yml": "language: en\ncontent: [a.md, empty.md, b.md]\nfonts: { ignore_system: true }\n",
		"a.md":    "alfa\n", "empty.md": "\ufeff \n", "b.md": "bravo\n", "styles.yml": tocStyles(nil), "layout.yml": noFooter,
	})
	wantOutput(t, build(t, ExitOK, dir), emptyContent("empty.md"))
	if got, want := textOf(pdfLines(t, filepath.Join(dir, "build", "document.pdf"))), "alfa\nbravo"; got != want {
		t.Errorf("the text of the PDF is %q, want %q", got, want)
	}
}
