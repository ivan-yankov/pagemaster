package cli

import (
	"encoding/binary"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 064: files that are not valid UTF-8 (doc 04, Encoding of referenced files; D-70).

const hintEncoding = "save the file as UTF-8"

// badEncoding matches the one line for a file with bad bytes. place is a regular expression for
// file:line; a column after it does not match.
func badEncoding(place string) string {
	return addMessage(place, "E-PRJ-ENCODING", hintEncoding)
}

// cp1251 encodes ASCII and the Bulgarian letters.
func cp1251(t *testing.T, s string) string {
	t.Helper()
	var b strings.Builder
	for _, r := range s {
		switch {
		case r < 0x80:
			b.WriteByte(byte(r))
		case r >= 'А' && r <= 'я':
			b.WriteByte(byte(r - 'А' + 0xc0))
		default:
			t.Fatalf("cp1251: %q is not supported", r)
		}
	}
	return b.String()
}

// utf16BOM encodes s as UTF-16 with a byte order mark.
func utf16BOM(order binary.AppendByteOrder, s string) string {
	var out []byte
	for _, u := range utf16.Encode([]rune("\ufeff" + s)) {
		out = order.AppendUint16(out, u)
	}
	return string(out)
}

// wantStopped checks that check and build print want and exit with 1, and that the build neither
// runs Typst nor writes a file. Unlike wantRejected it accepts several lines.
func wantStopped(t *testing.T, dir, want string) {
	t.Helper()
	bin := fakeTypst(t, typst.PinnedTypstVersion, "")
	root := filepath.Dir(dir)
	before := snapshot(t, root)
	for _, args := range [][]string{{"check", dir}, {"build", "--typst-path", bin, dir}} {
		code, stdout, stderr := run(args, testVersion)
		if code != ExitUser || stdout != "" {
			t.Errorf("pgm %s: exit code = %d, want %d; stdout = %q, want empty", args[0], code, ExitUser, stdout)
		}
		wantOutput(t, stderr, want)
	}
	if compileArgs(t, bin) != nil {
		t.Error("Typst was run to compile")
	}
	wantUnchanged(t, before, snapshot(t, root))
}

// wantInputErrors is wantStopped for errors without warnings. It also runs the commands without any
// Typst, which would be exit code 3 if they looked for one.
func wantInputErrors(t *testing.T, dir, want string) {
	t.Helper()
	wantStopped(t, dir, want)
	wantConfigErrors(t, filepath.Dir(dir), dir, want)
}

// Regression: the seven cases of task 064, in its base project.
func TestInputLostWithoutMessage(t *testing.T) {
	const base = "name: d\nlanguage: en\n"
	const listed = base + "content: [m.md]\n"
	const text = "# Title\n\nText.\n"
	for _, tc := range []struct {
		name    string
		files   map[string]string
		want    string
		warning bool
	}{
		{"1a content in cp1251", map[string]string{"pgm.yml": listed, "m.md": cp1251(t, "Text.\n\n# Глава\n")}, badEncoding(`m\.md:3`), false},
		{"1b bibliography in cp1251", map[string]string{
			"pgm.yml": listed + "bibliography: r.bib\n", "m.md": "# Title\n\nText [@ivanov].\n\n{bibliography}\n",
			"r.bib": cp1251(t, "@book{ivanov,\n  title = {Книга},\n  year = {2001}\n}\n"),
		}, badEncoding(`r\.bib:2`), false},
		{"2a empty pgm.yml", map[string]string{"pgm.yml": "", "m.md": text}, noContent(`pgm\.yml`), false},
		{"2a no content key", map[string]string{"pgm.yml": base, "m.md": text}, noContent(`pgm\.yml`), false},
		{"2a empty list", map[string]string{"pgm.yml": base + "content: []\n", "m.md": text}, noContent(`pgm\.yml:3:1`), false},
		{"2b empty content file", map[string]string{"pgm.yml": listed, "m.md": ""}, emptyContent("m.md"), true},
		{"2b content file with white space", map[string]string{"pgm.yml": listed, "m.md": " \n\t\n"}, emptyContent("m.md"), true},
		{"3a layout.yaml", map[string]string{"pgm.yml": listed, "m.md": text, "layout.yaml": "page: { size: a5 }\n"},
			misnamed("layout.yaml", "layout.yml"), false},
		{"3b styles.yaml", map[string]string{"pgm.yml": listed, "m.md": text, "styles.yaml": "styles:\n  body: { font: { size: 20pt } }\n"},
			misnamed("styles.yaml", "styles.yml"), false},
		{"3b style.yml", map[string]string{"pgm.yml": listed, "m.md": text, "style.yml": "styles:\n  body: { font: { size: 20pt } }\n"},
			misnamed("style.yml", "styles.yml"), false},
		{"3c locales/en.yaml", map[string]string{"pgm.yml": listed, "m.md": text, "locales/en.yaml": "names: { contents: \"MYTOC\" }\n"},
			misnamed("locales/en.yaml", "locales/en.yml"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, tc.files)
			if tc.warning {
				wantContentWarnings(t, dir, tc.want)
			} else {
				wantInputErrors(t, dir, tc.want)
			}
		})
	}
}

// Acceptance: a content file, a .bib file and a CSL file, each named as written in pgm.yml. The
// message for the .bib file is the only one: no E-TYPST-COMPILE and no E-CITE-UNKNOWN.
func TestEncodingRejected(t *testing.T) {
	const config = "language: en\n"
	const cited = "Text [@alfa].\n\n{bibliography}\n"
	const alfa = "@book{alfa, title = {A}}\n"
	cases := []struct{ name, data, line string }{
		{"cp1251 on line 1", cp1251(t, "% Книга\ntext\n"), "1"},
		{"cp1251 on a later line", cp1251(t, "% a\n\n% b\n% Книга\n% Глава\n"), "4"},
		{"cp1251 after CRLF", cp1251(t, "% a\r\n\r\n% Книга\r\n"), "3"},
		// Only LF bytes count.
		{"after a lone CR", "% a\r% b\n% \xff\n", "2"},
		{"after a byte order mark and valid Cyrillic text", "\ufeff% Книга\n% \xe3\n", "2"},
		{"UTF-16 LE", utf16BOM(binary.LittleEndian, "% a\n% b\n"), "1"},
		{"UTF-16 BE", utf16BOM(binary.BigEndian, "% a\n% b\n"), "1"},
		{"character cut off at the end of the file", "% a\n% \xd0", "2"},
		{"character cut off at the end of a line", "% a\n% \xd0\n% b\n", "2"},
		{"encoded surrogate", "% a\n% \xed\xa0\x80\n", "2"},
	}
	for _, kind := range []struct {
		name  string
		file  string // the file with the bad bytes
		files map[string]string
	}{
		{"content", "main.md", map[string]string{"pgm.yml": config + "content: [main.md]\n"}},
		{"content as written", "./sub/../main.md", map[string]string{"pgm.yml": config + "content: [./sub/../main.md]\n", "sub/x": ""}},
		{"content outside the project", "../shared/main.md", map[string]string{"pgm.yml": config + "content: [../shared/main.md]\n"}},
		{"bibliography", "refs.bib", map[string]string{"pgm.yml": config + "content: [main.md]\nbibliography: refs.bib\n", "main.md": cited}},
		{"bibliography as written", "./sub/../refs.bib", map[string]string{
			"pgm.yml": config + "content: [main.md]\nbibliography: ./sub/../refs.bib\n", "main.md": cited, "sub/x": "",
		}},
		{"bibliography that is not used", "refs.bib", map[string]string{"pgm.yml": config + "content: [main.md]\nbibliography: refs.bib\n", "main.md": "Text.\n"}},
		{"CSL", "own.csl", map[string]string{
			"pgm.yml": config + "content: [main.md]\nbibliography: refs.bib\nbibliography_style: own.csl\n", "main.md": cited, "refs.bib": alfa,
		}},
		{"CSL without a bibliography", "../shared/own.csl", map[string]string{
			"pgm.yml": config + "content: [main.md]\nbibliography_style: ../shared/own.csl\n", "main.md": "Text.\n",
		}},
	} {
		for _, tc := range cases {
			t.Run(kind.name+"/"+tc.name, func(t *testing.T) {
				dir := newProject(t, kind.files)
				writeFile(t, filepath.Join(dir, filepath.FromSlash(kind.file)), tc.data)
				wantInputErrors(t, dir, badEncoding(regexp.QuoteMeta(kind.file)+":"+tc.line))
			})
		}
	}
}

// Acceptance: all files with bad bytes are reported in one run, one error per entry. Doc 04
// also says which other messages there are in that run.
func TestEncodingWithOtherMessages(t *testing.T) {
	const config = "language: en\ncontent: [z.md, a.md]\nbibliography: refs.bib\nbibliography_style: own.csl\n"
	const cited = "[@alfa; @nobody]\n\n{bibliography}\n\nSee {@fig:gone}.\n"
	const alfa = "@book{alfa, title = {A}}\n"
	unknownRef := messageAt("a.md:5:5", "E-REF-UNKNOWN")
	for _, tc := range []struct {
		name, z, a, bib, csl, styles string
		want                         string
	}{
		{name: "all files", z: "\xff\n\xff\n", a: "a\n\xff \xfe\n", bib: "\n\n\xff\n", csl: "\n\n\n\xff\n",
			want: badEncoding(`a\.md:2`) + badEncoding(`own\.csl:4`) + badEncoding(`refs\.bib:3`) + badEncoding(`z\.md:1`)},
		// No content file is parsed: no E-SRC-DIRECTIVE, no unknown reference and no warning.
		{name: "one content file, errors in the other", z: "\xff\n", a: "{gone}\n\n" + cited, bib: alfa, csl: "<style/>", want: badEncoding(`z\.md:1`)},
		{name: "one content file, the other is empty", z: "\xff\n", a: "", bib: alfa, csl: "<style/>", want: badEncoding(`z\.md:1`)},
		{name: "bibliography, errors in a content file", z: "z\n", a: cited, bib: "\xff\n", csl: "<style/>",
			want: unknownRef + badEncoding(`refs\.bib:1`)},
		// A CSL file does not hide the unknown key.
		{name: "CSL, errors in a content file", z: "z\n", a: cited, bib: alfa, csl: "\xff\n",
			want: `a\.md:1:1: error E-CITE-UNKNOWN: [^\n]*nobody[^\n]*\n` + unknownRef + badEncoding(`own\.csl:1`)},
		{name: "configuration error", z: "\xff\n", a: "\xff\n", bib: "\xff\n", csl: "\xff\n", styles: "nope: 1\n",
			want: messageAt("styles.yml:1:1", "E-CFG-UNKNOWN-KEY")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"pgm.yml": config, "z.md": tc.z, "a.md": tc.a, "refs.bib": tc.bib, "own.csl": tc.csl}
			if tc.styles != "" {
				files["styles.yml"] = tc.styles
			}
			wantInputErrors(t, newProject(t, files), tc.want)
		})
	}
	t.Run("the same content file twice", func(t *testing.T) {
		wantInputErrors(t, newProject(t, map[string]string{"pgm.yml": "language: en\ncontent: [a.md, a.md]\n", "a.md": "a\n\xff\n"}),
			badEncoding(`a\.md:2`)+badEncoding(`a\.md:2`))
	})
}

// Doc 04: files with bad bytes are reported together with files that cannot be read.
func TestEncodingWithUnreadableFile(t *testing.T) {
	notRoot(t)
	noTypst(t)
	dir := newProject(t, map[string]string{
		"pgm.yml": "language: en\ncontent: [z.md, locked.md, a.md]\n", "z.md": "\xff\n", "locked.md": "b\n", "a.md": "a\n\xff\n",
	})
	chmod(t, filepath.Join(dir, "locked.md"), 0)
	want := badEncoding(`a\.md:2`) + `locked\.md: error E-PRJ-READ: [^\n]+\n` + badEncoding(`z\.md:1`)
	for _, command := range []string{"check", "build"} {
		code, _, stderr := run([]string{command, dir}, testVersion)
		if code != ExitUser {
			t.Errorf("pgm %s: exit code = %d, want %d", command, code, ExitUser)
		}
		wantOutput(t, stderr, want)
	}
	if exists(filepath.Join(dir, "build")) {
		t.Error("build/ was created")
	}
}

// Acceptance: valid UTF-8 gives no message, in any of the three files.
func TestEncodingAccepted(t *testing.T) {
	for _, tc := range []struct{ name, start, text string }{
		{"Cyrillic", "", "Книга"},
		{"byte order mark", "\ufeff", "Книга"},
		{"replacement character", "", "a \ufffd b"},
		{"replacement character after a byte order mark", "\ufeff", "\ufffd"},
		{"four bytes", "", "\U0001d54f"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{
				"pgm.yml":  "language: en\ncontent: [main.md]\nbibliography: refs.bib\nbibliography_style: own.csl\n",
				"main.md":  tc.start + "# " + tc.text + "\r\n\r\nText [@alfa].\r\n\r\n{bibliography}\r\n",
				"refs.bib": tc.start + "@book{alfa, title = {" + tc.text + "}}\n",
				"own.csl":  tc.start + "<style><!-- " + tc.text + " --></style>\n",
			})
			wantChecked(t, dir)
			if stderr := build(t, ExitOK, "--typst-path", fakeTypst(t, typst.PinnedTypstVersion, ""), dir); stderr != "" {
				t.Errorf("pgm build: stderr:\n%s", stderr)
			}
		})
	}
}

// Doc 11, Order of work of pgm add: it reports the content files, and does not read the
// bibliography and the CSL file.
func TestAddEncoding(t *testing.T) {
	files := func(z, a string) map[string]string {
		return map[string]string{
			"pgm.yml": contentConfig("z.md", "a.md") + "bibliography: refs.bib\nbibliography_style: own.csl\n",
			"z.md":    z, "a.md": a, "refs.bib": "\xff\n", "own.csl": "\xff\n",
		}
	}
	for _, kind := range []string{"chapter", "appendix"} {
		t.Run(kind, func(t *testing.T) {
			root := addProject(t, files("z\n\xff\n", "\xff\n"))
			wantOutput(t, addFails(t, root, ExitUser, kind, "new"), badEncoding(`a\.md:1`)+badEncoding(`z\.md:2`))
		})
	}
	t.Run("only the other files", func(t *testing.T) {
		addOK(t, addProject(t, files("z\n", "a\n")), "chapter", "new", "chapters/01-new.md")
	})
}
