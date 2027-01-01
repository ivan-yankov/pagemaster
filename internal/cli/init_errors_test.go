package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Tests for task 033: arguments that `pgm init` refuses with exit code 2 (doc 09, "Errors of pgm
// init"; doc 11; D-66). Problems with the target directory are in init_test.go.

// Every case runs with and without --dry-run. Nothing is created.
func TestInitUsageErrors(t *testing.T) {
	long := strings.Repeat("a", 252) // one byte more than doc 04, Output name, allows
	type usageCase struct {
		name string
		args []string
		says string // regular expression for the first line
	}
	const order = `(?i)type.*dir.*flags`
	cases := []usageCase{
		{"no arguments", nil, ""},
		{"neither directory nor name", []string{"article"}, "--name"},
		{"three arguments", []string{"article", "doc", "extra"}, "extra"},
		{"unknown flag", []string{"article", "doc", "--nope"}, "nope"},
		{"flags before the type", []string{"--name", "x", "article", "doc"}, order},
		{"flags between type and directory", []string{"article", "--name", "x", "doc"}, order},
		{"argument after the flags", []string{"article", "doc", "--force", "extra"}, order},

		{"unknown type", []string{"artikel", "doc"}, "artikel.*article, book, presentation"},
		{"base as a type", []string{"base", "doc"}, "base"},
		{"path as a type", []string{"../article", "doc"}, `\.\./article`},
		{"path to a local template", []string{"templates/mytpl", "doc"}, "templates/mytpl"},
		{"dot as a type", []string{".", "doc"}, ""},
		{"empty type", []string{"", "doc"}, ""},
		{"local type without scaffold/pgm.yml", []string{"noscaffold", "doc"}, "noscaffold"},
		// layout.yml and styles.yml come only from the root of a template (doc 11, Templates).
		{"type with scaffold/layout.yml", []string{"with-layout", "doc"}, `layout\.yml`},
		{"type with scaffold/layout.yml and --template", []string{"with-layout", "doc", "--template", "book"}, `layout\.yml`},
		{"type with scaffold/styles.yml", []string{"with-styles", "doc"}, `styles\.yml`},
		{"type with scaffold/styles.yml and --template", []string{"with-styles", "doc", "--template", "book"}, `styles\.yml`},
		{"unknown template", []string{"article", "doc", "--template", "nope"}, "nope.*article, book, presentation"},
		{"base as a template", []string{"article", "doc", "--template", "base"}, "base"},
		{"path as a template", []string{"article", "doc", "--template", "../article"}, `\.\./article`},

		// The message lists the built-in locales.
		{"unknown language", []string{"article", "doc", "--lang", "xx"}, `xx.*\bbg\b.*\ben\b`},
		{"language in upper case", []string{"article", "doc", "--lang", "EN"}, `EN.*\bbg\b.*\ben\b`},
		{"empty language", []string{"article", "doc", "--lang", ""}, `\bbg\b.*\ben\b`},
		{"path as a language", []string{"article", "doc", "--lang", "../locales/en"}, `\bbg\b.*\ben\b`},

		{"overwrite without force", []string{"article", "doc", "--overwrite"}, "--force"},
		{"overwrite without force, empty directory", []string{"article", "empty", "--overwrite"}, "--force"},
		{"overwrite without force, existing files", []string{"article", "full", "--overwrite"}, "--force"},

		// D-41 and D-58: <name>.pdf is one file name without control characters, at most 255 bytes.
		{"empty name", []string{"article", "doc", "--name", ""}, "name"},
		{"name with a slash", []string{"article", "doc", "--name", "a/b"}, "name.*a/b"},
		{"name with a backslash", []string{"article", "doc", "--name", `a\b`}, "name"},
		{"long name", []string{"article", "doc", "--name", long}, "name.*251"},
		{"long name from the directory", []string{"article", long}, "name.*251"},
		{"name with a line feed from the directory", []string{"article", "a\nb"}, "name"},
		{"path as a name without a directory", []string{"article", "--name", "../doc"}, `name.*\.\./doc`},
		{"dot as a name without a directory", []string{"article", "--name", "."}, "name"},
		{"two dots as a name without a directory", []string{"article", "--name", ".."}, "name"},
	}
	// Flags of other commands, and names that no command has (D-68).
	for _, flag := range []string{"--strict", "--verbose", "--keep-build", "--typst-path=x", "--out=x", "--no-raw"} {
		name, _, _ := strings.Cut(strings.TrimLeft(flag, "-"), "=")
		cases = append(cases, usageCase{flag, []string{"article", "doc", flag}, name})
	}
	// The character set of D-58, for every text value.
	for _, flag := range []string{"name", "title", "author"} {
		for _, bad := range []struct{ name, text string }{
			{"NUL", "\x00"}, {"TAB", "\t"}, {"LF", "\n"}, {"CR", "\r"}, {"ESC", "\x1b"}, {"DEL", "\x7f"}, {"NEL", "\u0085"},
			{"U+2028", "\u2028"}, {"U+2029", "\u2029"}, {"invalid UTF-8", "\xff"},
		} {
			cases = append(cases, usageCase{flag + " with " + bad.name,
				[]string{"article", "doc", "--" + flag, "a" + bad.text + "b"}, flag})
		}
	}

	root := newCwd(t)
	files := localTemplate("templates/mytpl")
	for _, name := range []string{"base", "noscaffold", "with-layout", "with-styles"} {
		for file, data := range localTemplate("templates/" + name) {
			files[file] = data
		}
	}
	delete(files, "templates/noscaffold/scaffold/pgm.yml")
	files["templates/with-layout/scaffold/layout.yml"] = "margins: { left: 32mm }\n"
	files["templates/with-styles/scaffold/styles.yml"] = "styles: {}\n"
	files["cwd/full/pgm.yml"] = "mine\n"
	files["cwd/empty/x"] = ""
	for name, data := range files {
		if strings.HasPrefix(name, "templates/") {
			name = "cwd/" + name
		}
		writeFile(t, filepath.Join(root, name), data)
	}
	if err := os.Remove(filepath.Join(root, "cwd", "empty", "x")); err != nil {
		t.Fatal(err)
	}
	chdir(t, filepath.Join(root, "cwd"))

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, args := range [][]string{tc.args, append(slices.Clone(tc.args), "--dry-run")} {
				if message := usageRefused(t, root, args...); !regexp.MustCompile(tc.says).MatchString(message) {
					t.Errorf("pgm init %.200q: the message does not match %q:\n%s", args, tc.says, message)
				}
				// A project that was created by mistake must not fail the next cases too.
				if err := os.RemoveAll("doc"); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	t.Run("flag without a value", func(t *testing.T) {
		for _, flag := range []string{"--name", "--title", "--author", "--lang", "--template"} {
			if message := usageRefused(t, root, "article", "doc", flag); !strings.Contains(message, flag[2:]) {
				t.Errorf("the message does not name %s:\n%s", flag, message)
			}
		}
	})
	t.Run("longest name", func(t *testing.T) {
		initOK(t, "article", "doc", "--name", long[1:], "--dry-run")
	})
}
