package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Tests for task 043: `pgm check` reports merged-style and locale errors with
// the file of the layer and the position of the key (doc 04 "Positions of
// merged-style errors", doc 09 "Error format", doc 10 "Locale error codes").

// writeProject creates a project in a temporary directory. A main.md is added
// so that every project has a document.
func writeProject(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	write := func(name, src string) {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("main.md", "# Heading\n\nSome text.\n")
	for name, src := range files {
		write(name, src)
	}
	return dir
}

// badLocale is a locale file with a YAML syntax error (a TAB) on line 3.
const badLocale = "names:\n  figure: \"Fig.\"\n\ttable: \"Tab.\"\n"

// Acceptance: "`pgm check` fixture bad-parent (and one fixture with an i18n
// error) matches a golden file in the format file:line:col: error CODE: text.
// Output is deterministic (INV-CLI-2)." want holds the start of each line, so
// the positions are checked apart from the wording in the golden files.
func TestCheckPositionsGolden(t *testing.T) {
	const h1Kind = "styles.yml:3:5: error E-CFG-BOX: "
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"bad-parent", map[string]string{
			"pgm.yml":                    "title: \"Bad parent\"\nlanguage: en\ntemplate: mytpl\ncontent: [main.md]\n",
			"styles.yml":                 "styles:\n  x: {based_on: nope}\n",
			"templates/mytpl/styles.yml": "styles:\n  aside:\n    italic: true\n    based_on: bodi\n",
		}, []string{
			"styles.yml:2:7: error E-CFG-PARENT: ",
			"templates/mytpl/styles.yml:4:5: error E-CFG-PARENT: ",
		}},
		// One key causes one error per style, all at the same position: the
		// order must still be fixed.
		{"box-heading", map[string]string{
			"pgm.yml":    "language: en\ncontent: [main.md]\n",
			"styles.yml": "styles:\n  h1:\n    kind: box\n",
		}, []string{h1Kind, h1Kind, h1Kind, h1Kind, h1Kind, h1Kind, h1Kind}},
		{"unknown-language", map[string]string{
			"pgm.yml": "title: \"Unknown language\"\nlanguage: xx\ncontent: [main.md]\n",
		}, []string{
			"pgm.yml:2:1: error E-I18N-LANG: ",
		}},
		{"locale-unknown-key", map[string]string{
			"pgm.yml":        "language: en\ncontent: [main.md]\n",
			"locales/en.yml": "names:\n  table: \"Tab.\"\n  figur: \"Fig.\"\n",
		}, []string{
			"locales/en.yml:3:3: error E-CFG-UNKNOWN-KEY: ",
		}},
		// A syntax error has a line only (doc 04, Config error codes).
		{"locale-syntax", map[string]string{
			"pgm.yml":        "language: bg\ncontent: [main.md]\n",
			"locales/bg.yml": badLocale,
		}, []string{
			"locales/bg.yml:3: error E-CFG-SYNTAX: ",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeProject(t, tc.files)
			code, stdout, stderr := run([]string{"check", dir}, testVersion)
			if code != ExitUser || stdout != "" {
				t.Errorf("exit code = %d, want %d; stdout = %q, want empty", code, ExitUser, stdout)
			}
			wantLinePrefixes(t, stderr, tc.want)
			for i := 0; i < 5; i++ {
				if _, _, again := run([]string{"check", dir}, testVersion); again != stderr {
					t.Fatalf("run %d differs\nfirst:\n%s\nnow:\n%s", i+2, stderr, again)
				}
			}
			compareGolden(t, "check-"+tc.name+".txt", stderr)
		})
	}
}

// wantLinePrefixes compares the message lines, in output order.
func wantLinePrefixes(t *testing.T, stderr string, want []string) {
	t.Helper()
	var lines []string
	if stderr != "" {
		lines = strings.Split(strings.TrimRight(stderr, "\n"), "\n")
	}
	if len(lines) != len(want) {
		t.Errorf("got %d messages, want %d:\n%s", len(lines), len(want), stderr)
		return
	}
	for i, w := range want {
		if !strings.HasPrefix(lines[i], w) {
			t.Errorf("message %d = %q, want prefix %q", i, lines[i], w)
		}
	}
}

// Acceptance: "an offending key declared in the project layer reports the
// project file and its line:col. The same key declared in a selected local
// template reports that template's file and line:col and names the template
// layer" (doc 09: the file path identifies the layer). The files are those
// of TestMergedStyleErrorLayer in internal/config.
func TestCheckMergedStyleLayers(t *testing.T) {
	for _, tc := range []struct {
		file, code string
		line, col  int
	}{
		{"parent.yml", "E-CFG-PARENT", 2, 7},
		{"box.yml", "E-CFG-BOX", 4, 5},
		{"valign.yml", "E-CFG-VALIGN", 4, 5},
		{"unit.yml", "E-CFG-UNIT", 4, 13},
		{"negative.yml", "E-CFG-NEGATIVE", 4, 28},
	} {
		src, err := os.ReadFile(filepath.Join("..", "..", "testdata", "config", "positions", "declared", tc.file))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range []string{"styles.yml", "templates/mytpl/styles.yml"} {
			t.Run(tc.code+"/"+file, func(t *testing.T) {
				files := map[string]string{
					"pgm.yml":                    "language: en\ntemplate: mytpl\ncontent: [main.md]\n",
					"templates/mytpl/styles.yml": "styles:\n  h2: {italic: true}\n",
				}
				files[file] = string(src)
				_, _, stderr := run([]string{"check", writeProject(t, files)}, testVersion)
				wantLinePrefixes(t, stderr, []string{
					fmt.Sprintf("%s:%d:%d: error %s: ", file, tc.line, tc.col, tc.code),
				})
			})
		}
	}
}

// TestCheckLocale: `pgm check` loads the locale of the set language with the
// project override; without a language it loads and reports nothing (doc 10).
func TestCheckLocale(t *testing.T) {
	const content = "content: [main.md]\n"
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string // nil: exit 0 without messages
	}{
		{"built-in locale only", map[string]string{
			"pgm.yml": "language: bg\n" + content,
		}, nil},
		{"valid override", map[string]string{
			"pgm.yml":        "language: bg\n" + content,
			"locales/bg.yml": "names:\n  figure: \"Fig.\"\n",
		}, nil},
		{"override of another language is not read", map[string]string{
			"pgm.yml":        "language: bg\n" + content,
			"locales/en.yml": badLocale,
		}, nil},
		{"language not set", map[string]string{
			"pgm.yml":        content,
			"locales/bg.yml": badLocale,
			"locales/en.yml": badLocale,
		}, nil},
		{"language null", map[string]string{
			"pgm.yml":        "language: null\n" + content,
			"locales/bg.yml": badLocale,
			"locales/en.yml": badLocale,
		}, nil},
		{"language empty", map[string]string{
			"pgm.yml": content + "language: \"\"\n",
		}, []string{"pgm.yml:2:1: error E-I18N-LANG: "}},
		{"project file does not add a language", map[string]string{
			"pgm.yml":        "language: xx\n" + content,
			"locales/xx.yml": "names:\n  figure: \"Fig.\"\n",
		}, []string{"pgm.yml:1:1: error E-I18N-LANG: "}},
		// Config errors are collected and reported together (doc 01).
		{"together with other errors", map[string]string{
			"pgm.yml":    "language: xx\ncontent: [main.md, missing.md]\n",
			"styles.yml": "styles:\n  x: {based_on: nope}\n",
		}, []string{
			"pgm.yml:1:1: error E-I18N-LANG: ",
			"pgm.yml:2:1: error E-PRJ-MISSING-FILE: ",
			"styles.yml:2:7: error E-CFG-PARENT: ",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantCode := ExitOK
			if tc.want != nil {
				wantCode = ExitUser
			}
			code, _, stderr := run([]string{"check", writeProject(t, tc.files)}, testVersion)
			if code != wantCode {
				t.Errorf("exit code = %d, want %d", code, wantCode)
			}
			wantLinePrefixes(t, stderr, tc.want)
		})
	}
}

// TestCheckNumberingTemplateLayer (task 046): numbering errors are found in
// every layer and reported in the file that contains the value, also when the
// project overrides that value (doc 04, "Positions of numbering errors").
func TestCheckNumberingTemplateLayer(t *testing.T) {
	dir := writeProject(t, map[string]string{
		"pgm.yml":                    "language: en\ntemplate: mytpl\ncontent: [main.md]\n",
		"layout.yml":                 "numbering:\n  figure: { pattern: \"{n}\" }\n",
		"templates/mytpl/layout.yml": "numbering:\n  figure: { pattern: \"{x}\" }\n",
	})
	code, _, stderr := run([]string{"check", dir}, testVersion)
	if code != ExitUser {
		t.Errorf("exit code = %d, want %d", code, ExitUser)
	}
	wantLinePrefixes(t, stderr, []string{"templates/mytpl/layout.yml:2:22: error E-CFG-PATTERN: "})
}
