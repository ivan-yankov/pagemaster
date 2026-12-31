package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 030: the generated files of the bibliography, and the messages of check
// and build (doc 08, Generated files and Diagnostics; doc 04, Project error codes; D-57).

const citedAndPrinted = "Text [@alfa; @bravo; @charlie].\n\n{bibliography}\n"

// The files of pgm.yml are copied byte for byte, from inside and outside the project, and
// the originals stay as they are. The label is in resolved.typ, not in the library or in
// body.typ (INV-I18N-1). {bibliography} maps to its source line (INV-BE-7). No Typst is
// needed.
func TestBuildBibliographyFiles(t *testing.T) {
	onPath(t, fakeTypst(t, typst.PinnedTypstVersion, ""))
	const bib = "\ufeff" + "@book{alfa, title = {Книга}}\r\n\r\n@book{bravo, title = {B}}\n@book{charlie, title = {\ufffd}}"
	const csl = "\ufeff<style/>\r\n\r\n"
	for _, tc := range []struct {
		name, language, override, bib, style string
		title                                string
		csl                                  bool
	}{
		{"default style", "bg", "", "refs.bib", "", "Литература", false},
		{"name of a style", "en", "", "refs.bib", "ieee", "References", false},
		{"CSL file", "en", "", "refs.bib", "own.csl", "References", true},
		{"outside the project", "en", "All books", "../shared/refs.bib", "../shared/own.csl", "All books", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"refs.bib": bib, "own.csl": csl}
			if tc.override != "" {
				files["locales/en.yml"] = "names: { bibliography: \"" + tc.override + "\" }\n"
			}
			dir := bibProject(t, tc.language, "", citedAndPrinted, files)
			pgm := "language: " + tc.language + "\ncontent: [main.md]\nbibliography: " + tc.bib + "\n"
			if tc.style != "" {
				pgm += "bibliography_style: " + tc.style + "\n"
			}
			writeFile(t, filepath.Join(dir, "pgm.yml"), pgm)
			shared := filepath.Join(filepath.Dir(dir), "shared")
			writeFile(t, filepath.Join(shared, "refs.bib"), bib)
			writeFile(t, filepath.Join(shared, "own.csl"), csl)

			if stderr := build(t, ExitOK, dir); stderr != "" {
				t.Errorf("messages:\n%s", stderr)
			}
			out := readTree(t, filepath.Join(dir, "build"))
			if out["bibliography.bib"] != bib {
				t.Errorf("build/bibliography.bib is %q, want the bytes of the .bib file", out["bibliography.bib"])
			}
			if got, ok := out["bibliography.csl"]; ok != tc.csl || ok && got != csl {
				t.Errorf("build/bibliography.csl is %q (there: %t), want the bytes of the CSL file: %t", got, ok, tc.csl)
			}
			for _, d := range []string{dir, shared} {
				if tree := readTree(t, d); tree["refs.bib"] != bib || tree["own.csl"] != csl {
					t.Errorf("a file in %s was changed", d)
				}
			}
			if !strings.Contains(out["resolved.typ"], `"`+tc.title+`"`) {
				t.Errorf("resolved.typ does not contain the label %q", tc.title)
			}
			for _, name := range []string{"body.typ", "pgm.typ"} {
				if strings.Contains(out[name], `"`+tc.title+`"`) {
					t.Errorf("%s contains the label %q", name, tc.title)
				}
			}

			var sourceMap struct {
				Lines []struct {
					Line       int `json:"line"`
					SourceLine int `json:"source_line"`
				} `json:"lines"`
			}
			if err := json.Unmarshal([]byte(out["sourcemap.json"]), &sourceMap); err != nil {
				t.Fatal(err)
			}
			body := strings.Split(out["body.typ"], "\n")
			found := false
			for _, l := range sourceMap.Lines {
				found = found || l.SourceLine == 3 && strings.Contains(body[l.Line-1], "#pm-bibliography(bibliography(")
			}
			if !found {
				t.Errorf("no line of body.typ with #pm-bibliography( maps to line 3 of main.md:\n%s", out["body.typ"])
			}
		})
	}
}

// Acceptance: real errors of Typst in the style and in the files. pgm check does not find
// them. An unknown style is at the line of {bibliography}; an error in a copy is at the
// same line and column of the file named in pgm.yml, also outside the project.
func TestIntegrationBibliographyErrors(t *testing.T) {
	realTypst(t)
	const compile = `: error E-TYPST-COMPILE: `
	const cited = "Text [@alfa].\n\n::: {.abstract}\nmore\n\n{bibliography}\n:::\n" // {bibliography} is on line 6
	const alfa = "@book{alfa, title = {A}}\n"
	csl := bibTestdata(t, "own.csl")
	for _, tc := range []struct {
		name, pgm string
		files     map[string]string // relative to the project
		want      string
	}{
		{"unknown style", "bibliography: refs.bib\nbibliography_style: no-such-style\n", map[string]string{"refs.bib": alfa},
			`main\.md:6` + compile + `unknown style: no-such-style\n`},
		{"unknown style with special characters", "bibliography: refs.bib\nbibliography_style: 'x\"); #panic(\"y\") \\'\n", map[string]string{"refs.bib": alfa},
			`main\.md:6` + compile + `unknown style: ` + regexp.QuoteMeta(`x"); #panic("y") \`) + `\n`},
		// The comma after the key is missing. Typst finds it at the "t" of title.
		{"malformed .bib", "bibliography: refs.bib\n", map[string]string{"refs.bib": alfa + "\n@book{bravo\n  title = {B},\n}\n"},
			`refs\.bib:4:3` + compile + `[^\n]*expected comma[^\n]*\n`},
		{"malformed .bib, CRLF", "bibliography: refs.bib\n", map[string]string{"refs.bib": "@book{alfa, title = {A}}\r\n\r\n@book{bravo\r\n  title = {B},\r\n}\r\n"},
			`refs\.bib:4:3` + compile + `[^\n]*expected comma[^\n]*\n`},
		// Columns count characters, not bytes.
		{"malformed .bib after Cyrillic text", "bibliography: refs.bib\n", map[string]string{"refs.bib": alfa + "@book{книга, title = {Я} year = {2001}}\n"},
			`refs\.bib:2:26` + compile + `[^\n]+\n`},
		{"duplicate key outside the project", "bibliography: ../shared/other.bib\n", map[string]string{"../shared/other.bib": alfa + alfa},
			`\.\./shared/other\.bib:2:1` + compile + `[^\n]*duplicate key[^\n]*\n`},
		{"invalid CSL file", "bibliography: refs.bib\nbibliography_style: ../shared/bad.csl\n",
			map[string]string{"refs.bib": alfa, "../shared/bad.csl": "<style\n"}, `\.\./shared/bad\.csl:1:1` + compile + `[^\n]*CSL[^\n]*\n`},
		{"no error", "bibliography: refs.bib\nbibliography_style: own.csl\n", map[string]string{"refs.bib": alfa, "own.csl": csl}, ``},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := newProject(t, map[string]string{"main.md": cited, "styles.yml": serifStyles, "pgm.yml": "language: en\ncontent: [main.md]\nfonts: { ignore_system: true }\n" + tc.pgm})
			for name, data := range tc.files {
				writeFile(t, filepath.Join(dir, filepath.FromSlash(name)), data)
			}
			if code, _, stderr := run([]string{"check", dir}, testVersion); code != ExitOK || strings.Contains(stderr, "error") {
				t.Errorf("pgm check: exit code = %d, want %d without errors\n%s", code, ExitOK, stderr)
			}
			code, _, stderr := run([]string{"build", dir}, testVersion)
			if wantCode := map[bool]int{true: ExitOK, false: ExitUser}[tc.want == ""]; code != wantCode {
				t.Errorf("pgm build: exit code = %d, want %d", code, wantCode)
			}
			// The entries that are not cited give warnings.
			wantOutput(t, regexp.MustCompile(`(?m)^.* W-CITE-UNUSED: .*\n`).ReplaceAllString(stderr, ""), tc.want)
			if isFile(filepath.Join(dir, "build", "document.pdf")) != (tc.want == "") {
				t.Errorf("a PDF is there: %t", tc.want != "")
			}
		})
	}
}

// Locations in the copies are mapped for errors and warnings, with and without a trace.
// 1 is added to the column (doc 08, Diagnostics). No other file of build/ is mapped.
func TestBuildMapsBibliographyMessages(t *testing.T) {
	message := func(severity, file string) string {
		return "cat >&2 <<'EOF'\n" + severity + ": some problem\n  ┌─ build/" + file + ":12:4\n  │\n12 │ x\n  │ ^\n\n" +
			"  while calling `bibliography` at build/body.typ:5:17\n    bibliography(\"bibliography.bib\")\n\nEOF\n"
	}
	for _, tc := range []struct{ name, bib, style, onCompile, want string }{
		{".bib", "refs.bib", "own.csl", message("error", "bibliography.bib") + "exit 1", `refs\.bib:12:5: error E-TYPST-COMPILE: some problem\n`},
		{"CSL", "refs.bib", "own.csl", message("error", "bibliography.csl") + "exit 1", `own\.csl:12:5: error E-TYPST-COMPILE: some problem\n`},
		{"warning", "refs.bib", "own.csl", message("warning", "bibliography.bib"), `refs\.bib:12:5: warning W-TYPST-COMPILE: some problem\n`},
		{"names as written", "./sub/../refs.bib", "./own.csl", message("error", "bibliography.csl") + "exit 1", `\./own\.csl:12:5: error E-TYPST-COMPILE: some problem\n`},
		{"names as written, .bib", "./sub/../refs.bib", "./own.csl", message("error", "bibliography.bib") + "exit 1",
			`\./sub/\.\./refs\.bib:12:5: error E-TYPST-COMPILE: some problem\n`},
		{"another file", "refs.bib", "own.csl", message("error", "resolved.typ") + "exit 1", `build/resolved\.typ:12:5: error E-TYPST-COMPILE: some problem\n`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := bibProject(t, "en", "", citedAndPrinted, map[string]string{
				"pgm.yml":  "language: en\ncontent: [main.md]\nbibliography: " + tc.bib + "\nbibliography_style: " + tc.style + "\n",
				"own.csl":  "<style/>",
				"sub/note": "",
			})
			code := ExitUser
			if tc.name == "warning" {
				code = ExitOK
			}
			wantOutput(t, build(t, code, "--typst-path", fakeTypst(t, typst.PinnedTypstVersion, tc.onCompile), dir), tc.want)
		})
	}
}

// Without citations only the title is printed, and the entries get their warnings.
func TestIntegrationBibliographyWithoutCitations(t *testing.T) {
	realTypst(t)
	for _, style := range []string{"", authorDateStyle} {
		dir := bibProject(t, "en", style, "alfa\n\n{bibliography}\n\nbravo\n", nil)
		wantDocDiags(t, build(t, ExitOK, dir), []docDiag{
			docWarn("refs.bib", 1, 1, "W-CITE-UNUSED", "charlie"), docWarn("refs.bib", 2, 1, "W-CITE-UNUSED", "alfa"), docWarn("refs.bib", 3, 1, "W-CITE-UNUSED", "bravo"),
		})
		if got, want := textOf(pdfLines(t, filepath.Join(dir, "build", "document.pdf"))), "alfa\nReferences\nbravo"; got != want {
			t.Errorf("the page is\n%s\nwant\n%s", got, want)
		}
	}
}

// Acceptance: check and build report the errors of D-57 and a missing key alike, before
// Typst is located (INV-REF-5, R-TOOL-4).
func TestBibliographyMessages(t *testing.T) {
	const bib = "bibliography: refs.bib\n"
	const all = "[@alfa; @bravo; @charlie]\n\n"
	const directive = "{bibliography}\n\n"
	for _, tc := range []struct {
		name, pgm, src string
		want           []docDiag
	}{
		{"missing key", "language: en\n" + bib, "x [@alfa; @brabo] [@bravo; @charlie]\n\n" + directive,
			[]docDiag{docErr("main.md", 1, 3, "E-CITE-UNKNOWN", `did you mean "bravo"?`)}},
		{"no {bibliography}", "language: en\n" + bib, "Text.\n\n" + all + "[@alfa]\n",
			[]docDiag{docErr("main.md", 3, 1, "E-CITE-NO-BIBLIOGRAPHY", "{bibliography}")}},
		{"no bibliography in pgm.yml", "language: en\n", "Text.\n\n" + directive + directive, []docDiag{
			docErr("main.md", 3, 1, "E-SRC-DIRECTIVE", "pgm.yml"), docErr("main.md", 5, 1, "E-SRC-DIRECTIVE", "main.md:3:1"),
		}},
		{"citations and no bibliography in pgm.yml", "language: en\n", "[@alfa]\n",
			[]docDiag{docErr("main.md", 1, 1, "E-CITE-UNKNOWN", "bibliography in pgm.yml")}},
		{"second {bibliography}", "language: en\n" + bib, all + directive + directive,
			[]docDiag{docErr("main.md", 5, 1, "E-SRC-DIRECTIVE", "main.md:3:1")}},
		{"no language", bib, all + directive + directive, []docDiag{
			docErr("main.md", 3, 1, "E-I18N-LANG", "language"),
			docErr("main.md", 5, 1, "E-I18N-LANG", "language"), docErr("main.md", 5, 1, "E-SRC-DIRECTIVE", "main.md:3:1"),
		}},
		{"neither", "", directive, []docDiag{
			docErr("main.md", 1, 1, "E-I18N-LANG", "language"), docErr("main.md", 1, 1, "E-SRC-DIRECTIVE", "pgm.yml"),
		}},
	} {
		for _, command := range []string{"check", "build"} {
			t.Run(tc.name+"/"+command, func(t *testing.T) {
				noTypst(t)
				dir := newProject(t, map[string]string{"pgm.yml": tc.pgm + "content: [main.md]\n", "main.md": tc.src, "refs.bib": threeBooks})
				code, _, stderr := run([]string{command, dir}, testVersion)
				if code != ExitUser {
					t.Errorf("exit code = %d, want %d", code, ExitUser)
				}
				wantDocDiags(t, stderr, tc.want)
			})
		}
	}
}

// Acceptance: a CSL file that is missing or cannot be read is an error of check and build,
// also without bibliography in pgm.yml and without citations. A name is not checked.
func TestBibliographyStyleFile(t *testing.T) {
	noTypst(t)
	for _, tc := range []struct {
		name, style string
		want        string // "" for no message of check
	}{
		{"missing", "sub/nosuch.csl", `pgm\.yml:3:1: error E-PRJ-MISSING-FILE: [^\n]*sub/nosuch\.csl[^\n]* \(hint: [^\n]+\)\n`},
		{"directory", "folder.csl", `pgm\.yml:3:1: error E-PRJ-MISSING-FILE: [^\n]*folder\.csl[^\n]* \(hint: [^\n]+\)\n`},
		{"unreadable", "./locked.csl", `\./locked\.csl: error E-PRJ-READ: [^\n]+ \(hint: [^\n]+\)\n`},
		{"readable", "own.csl", ""},
		{"built-in name", "ieee", ""},
		{"unknown name", "no-such-style", ""},
	} {
		for _, bibliography := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, bibliography %t", tc.name, bibliography), func(t *testing.T) {
				src, pgm := "Text.\n", "language: en\ncontent: [main.md]\nbibliography_style: "+tc.style+"\n"
				if bibliography {
					src, pgm = citedAndPrinted, pgm+"bibliography: refs.bib\n"
				}
				dir := newProject(t, map[string]string{
					"pgm.yml": pgm, "main.md": src, "refs.bib": threeBooks, "own.csl": "<style/>", "locked.csl": "<style/>", "folder.csl/x": "",
				})
				if tc.name == "unreadable" {
					locked := filepath.Join(dir, "locked.csl")
					if err := os.Chmod(locked, 0); err != nil {
						t.Fatal(err)
					}
					if _, err := os.ReadFile(locked); err == nil {
						t.Skip("file permissions do not stop this user (root or Windows)")
					}
				}
				code, _, stderr := run([]string{"check", dir}, testVersion)
				if wantCode := map[bool]int{true: ExitOK, false: ExitUser}[tc.want == ""]; code != wantCode {
					t.Errorf("pgm check: exit code = %d, want %d", code, wantCode)
				}
				wantOutput(t, stderr, tc.want)
				if tc.want != "" {
					wantOutput(t, build(t, ExitUser, dir), tc.want)
				}
				if strings.Contains(stderr, dir) {
					t.Errorf("stderr = %q contains the project directory", stderr)
				}
			})
		}
	}
}

// The errors of all files that pgm.yml names are reported together, in the order of the
// keys (doc 01, Error policy).
func TestBibliographyFilesMissingTogether(t *testing.T) {
	dir := newProject(t, map[string]string{
		"pgm.yml": "language: en\nbibliography_style: nosuch.csl\nbibliography: nosuch.bib\ncontent: [nosuch.md]\n",
	})
	_, _, stderr := run([]string{"check", dir}, testVersion)
	var got []string
	for _, d := range parseDiags(t, stderr) {
		got = append(got, fmt.Sprintf("%s:%d %s", d.file, d.line, d.code))
	}
	want := []string{"pgm.yml:2 E-PRJ-MISSING-FILE", "pgm.yml:3 E-PRJ-MISSING-FILE", "pgm.yml:4 E-PRJ-MISSING-FILE"}
	if !slices.Equal(got, want) {
		t.Errorf("messages %q, want %q:\n%s", got, want, stderr)
	}
}

// A .bib file that cannot be read hides the errors of the keys, which it causes. A CSL
// file that cannot be read does not.
func TestUnreadableBibliographyFiles(t *testing.T) {
	for _, tc := range []struct {
		name   string
		locked []string
		want   string
	}{
		{"CSL", []string{"own.csl"}, `main\.md:1:1: error E-CITE-UNKNOWN: [^\n]*nobody[^\n]*\nown\.csl: error E-PRJ-READ: [^\n]+\n`},
		{"both", []string{"refs.bib", "own.csl"}, `own\.csl: error E-PRJ-READ: [^\n]+\nrefs\.bib: error E-PRJ-READ: [^\n]+\n`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{
				"pgm.yml": "language: en\ncontent: [main.md]\nbibliography: refs.bib\nbibliography_style: own.csl\n",
				"main.md": "[@alfa; @bravo; @charlie; @nobody]\n\n{bibliography}\n", "refs.bib": threeBooks, "own.csl": "<style/>",
			})
			for _, name := range tc.locked {
				locked := filepath.Join(dir, name)
				if err := os.Chmod(locked, 0); err != nil {
					t.Fatal(err)
				}
				if _, err := os.ReadFile(locked); err == nil {
					t.Skip("file permissions do not stop this user (root or Windows)")
				}
			}
			_, _, stderr := run([]string{"check", dir}, testVersion)
			wantOutput(t, stderr, tc.want)
		})
	}
}
