package cli

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Tests for task 033: what `pgm init` writes and prints (doc 11, INV-INIT-1..3 and 7; D-66).
// Refused arguments are in init_errors_test.go, the content of the projects in
// init_layout_test.go, and check and build in init_build_test.go.

// INV-INIT-1: init writes only into dir, refuses a non-empty dir without --force, keeps existing
// files with --force alone, and with --overwrite replaces only files that the template has.
func TestINV_INIT_1(t *testing.T) {
	t.Parallel()
	t.Run("refuses a directory that is not empty", func(t *testing.T) {
		for _, tc := range []struct{ name, file string }{
			{"unrelated file", "doc/notes.txt"},
			{"project file", "doc/pgm.yml"},
			{"hidden file only", "doc/.hidden"},
			{"file in a subdirectory", "doc/sub/notes.txt"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				root := newRoot(t)
				writeFiles(t, root, map[string]string{tc.file: "mine\n"})
				for _, typ := range initTypes {
					message := targetRefused(t, root, "E-INIT-DIR", typ, filepath.Join(root, "doc"))
					if !strings.Contains(message, "doc") || !strings.Contains(message, "--force") {
						t.Errorf("the message names neither the directory nor --force:\n%s", message)
					}
				}
			})
		}
	})

	t.Run("refuses a target that is a file", func(t *testing.T) {
		root := newRoot(t)
		writeFiles(t, root, map[string]string{"doc": "mine\n"})
		doc := filepath.Join(root, "doc")
		targetRefused(t, root, "E-INIT-DIR", "article", doc)
		targetRefused(t, root, "E-INIT-DIR", "article", doc, "--force", "--overwrite")
	})

	t.Run("accepts a missing, an empty and a linked empty directory", func(t *testing.T) {
		root := newRoot(t)
		if err := os.Mkdir(filepath.Join(root, "empty"), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, dir := range []string{"missing", "empty"} {
			initOK(t, "article", filepath.Join(root, dir))
			if !isFile(filepath.Join(root, dir, "pgm.yml")) {
				t.Errorf("%s: pgm.yml was not created", dir)
			}
		}
		// Only links inside dir are refused (doc 09).
		if err := os.Mkdir(filepath.Join(root, "target"), 0o755); err != nil {
			t.Fatal(err)
		}
		linkIn(t, root, map[string]string{"link": "target"})
		initOK(t, "article", filepath.Join(root, "link"))
		if !isFile(filepath.Join(root, "target", "pgm.yml")) {
			t.Error("link: pgm.yml was not created")
		}
	})

	// The files of the user are longer than the new ones, so a write without truncation is found.
	long := strings.Repeat("mine\n", 10000)
	mine := map[string]string{"pgm.yml": long, "chapters/01-introduction.md": long, "notes.txt": long, "chapters/09-own.md": long}
	for _, tc := range []struct {
		name, action string
		flags        []string
		kept         []string
	}{
		{"force keeps existing files", "keep", []string{"--force"},
			[]string{"pgm.yml", "chapters/01-introduction.md", "notes.txt", "chapters/09-own.md"}},
		{"force and overwrite replace files of the template", "overwrite", []string{"--force", "--overwrite"},
			[]string{"notes.txt", "chapters/09-own.md"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRoot(t)
			doc, fresh := filepath.Join(root, "doc"), filepath.Join(root, "fresh")
			writeFiles(t, doc, mine)
			initOK(t, "book", fresh, "--name", "same")
			want := readTree(t, fresh)
			lines := outputLines(want, map[string]string{"pgm.yml": tc.action, "chapters/01-introduction.md": tc.action})

			args := append([]string{"book", doc, "--name", "same"}, tc.flags...)
			before := snapshot(t, root)
			if got := initOK(t, append(args, "--dry-run")...); got != lines {
				t.Errorf("--dry-run printed:\n%s\nwant:\n%s", got, lines)
			}
			wantUnchanged(t, before, snapshot(t, root))
			if got := initOK(t, args...); got != lines {
				t.Errorf("init printed:\n%s\nwant:\n%s", got, lines)
			}
			for _, name := range tc.kept {
				want[name] = long
			}
			wantUnchanged(t, want, readTree(t, doc))
		})
	}

	t.Run("writes nothing outside dir", func(t *testing.T) {
		root := newRoot(t)
		writeFiles(t, root, map[string]string{"other/notes.txt": "mine\n"})
		for _, typ := range initTypes {
			before := snapshot(t, root)
			initOK(t, typ, filepath.Join(root, typ+"-doc"))
			after := snapshot(t, root)
			for name := range after {
				if name == typ+"-doc" || strings.HasPrefix(name, typ+"-doc"+string(filepath.Separator)) {
					delete(after, name)
				}
			}
			wantUnchanged(t, before, after)
		}
	})
}

// Doc 09, "Errors of pgm init": a path that cannot be created is E-INIT-WRITE. It is found before
// the first write, so nothing is written at all, not even inside dir. A symbolic link in dir is
// never followed.
func TestInitCannotWrite(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		files map[string]string
		links map[string]string
	}{
		{"link to a file outside", map[string]string{"outside/file": "mine\n"}, map[string]string{"doc/pgm.yml": "../outside/file"}},
		{"link to a missing file outside", map[string]string{"outside/file": ""}, map[string]string{"doc/styles.yml": "../outside/missing"}},
		{"link to a file inside", map[string]string{"doc/own.yml": "mine\n"}, map[string]string{"doc/pgm.yml": "own.yml"}},
		{"link in a subdirectory", map[string]string{"outside/file": "mine\n"}, map[string]string{"doc/chapters/02-methods.md": "../../outside/file"}},
		{"linked directory outside", map[string]string{"outside/file": "mine\n"}, map[string]string{"doc/chapters": "../outside"}},
		{"linked directory inside", map[string]string{"doc/own/file": "mine\n"}, map[string]string{"doc/chapters": "own"}},
		{"linked directory that is missing", map[string]string{"doc/own": ""}, map[string]string{"doc/front": "missing"}},
		{"file in place of a directory", map[string]string{"doc/chapters": "mine\n"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRoot(t)
			writeFiles(t, root, tc.files)
			linkIn(t, root, tc.links)
			doc := filepath.Join(root, "doc")
			targetRefused(t, root, "E-INIT-WRITE", "book", doc, "--force")
			targetRefused(t, root, "E-INIT-WRITE", "book", doc, "--force", "--overwrite")
		})
	}
	t.Run("directory in place of a file", func(t *testing.T) {
		root := newRoot(t)
		writeFiles(t, root, map[string]string{"doc/pgm.yml/file": "mine\n"})
		targetRefused(t, root, "E-INIT-WRITE", "book", filepath.Join(root, "doc"), "--force", "--overwrite")
	})
	t.Run("other links do not matter", func(t *testing.T) {
		root := newRoot(t)
		writeFiles(t, root, map[string]string{"outside/file": "mine\n"})
		linkIn(t, root, map[string]string{"doc/own": "../outside", "doc/chapters/own.md": "../../outside/file"})
		before := snapshot(t, filepath.Join(root, "outside"))
		initOK(t, "book", filepath.Join(root, "doc"), "--force", "--overwrite")
		wantUnchanged(t, before, snapshot(t, filepath.Join(root, "outside")))
	})
}

// INV-INIT-2: init works offline and needs no other file: neither the source repository, nor
// Typst, nor PGM_HOME. TestMain sends every HTTP request to a closed port.
func TestINV_INIT_2(t *testing.T) {
	for _, typ := range initTypes {
		t.Run(typ, func(t *testing.T) {
			root := newCwd(t)
			noTypst(t)
			t.Setenv("PGM_HOME", filepath.Join(root, "no-such-home"))
			initOK(t, typ, "doc")
			template := embeddedFiles(t, "templates/"+typ)
			wantFromTemplate(t, readTree(t, "doc"), embeddedFiles(t, "templates/"+typ+"/scaffold"),
				template[layoutFile], template[stylesFile])
			if isDir("no-such-home") {
				t.Error("init created PGM_HOME")
			}
		})
	}
}

// INV-INIT-3 and the acceptance item "same arguments give byte-identical output": the files and
// the text on stdout.
func TestINV_INIT_3(t *testing.T) {
	for _, typ := range initTypes {
		t.Run(typ, func(t *testing.T) {
			args := []string{typ, "doc", "--title", "Заглавие: \"A\"", "--author", "A. Author", "--lang", "en"}
			newCwd(t)
			stdout := initOK(t, args...)
			first := snapshot(t, "doc")
			for i := 0; i < 5; i++ {
				newCwd(t)
				if again := initOK(t, args...); again != stdout {
					t.Fatalf("run %d: stdout differs\nfirst:\n%s\nnow:\n%s", i+2, stdout, again)
				}
				wantUnchanged(t, first, snapshot(t, "doc"))
			}
		})
	}
}

// localTemplate is a template with names that no built-in template has. Its project passes check.
func localTemplate(dir string) map[string]string {
	return map[string]string{
		dir + "/layout.yml": "# local layout {{name}}\nmargins: { left: 31mm }\n",
		dir + "/styles.yml": "# local styles {{title}}\nstyles:\n  local_note: { based_on: body }\n",
		dir + "/scaffold/pgm.yml": "name: {{name}}\ntitle: {{title}}\nauthor: {{author}} # {{other}}\n" +
			"language: {{language}}\ntemplate: {{template}}\ncontent: [text/odd name.md]\n",
		dir + "/scaffold/text/odd name.md":   "# {{title}}\n\nBy {{author}}, {{language}}, {{name}}, {{unknown}}, {{ name }}.\n\n::: {.local_note}\nNote.\n:::\n",
		dir + "/scaffold/a/b/c/deep.yaml":    "title: {{title}}\n",
		dir + "/scaffold/a/{{name}}.txt":     "{{name}} {{title}}\n",
		dir + "/scaffold/a.b/order.txt":      "",
		dir + "/scaffold/refs.bib":           "% {{author}}\n",
		dir + "/scaffold/void/.gitkeep":      "",
		dir + "/scaffold/.hidden":            "{{language}}\n",
		dir + "/scaffold/data/not-utf-8.bin": "\x89PNG\r\n\x1a\n\x00\xff{{name}}\xfe",
	}
}

// INV-INIT-7: scaffold/ is the single source of truth for what init creates. Acceptance: "no
// file list is hard-coded in Go".
func TestINV_INIT_7(t *testing.T) {
	// A template that the Go code cannot know gives exactly its own files.
	t.Run("local template", func(t *testing.T) {
		root := newCwd(t)
		files := localTemplate("templates/mytpl")
		writeFiles(t, root, files)
		stdout := initOK(t, "mytpl", "doc", "--name", "myname", "--title", "Mytitle", "--author", "Myauthor", "--lang", "en")
		got := readTree(t, filepath.Join(root, "doc"))
		scaffold := readTree(t, filepath.Join(root, "templates/mytpl/scaffold"))
		wantFromTemplate(t, got, scaffold, files["templates/mytpl/layout.yml"], files["templates/mytpl/styles.yml"])
		if want := outputLines(got, nil); stdout != want {
			t.Errorf("init printed:\n%s\nwant:\n%s", stdout, want)
		}
		wantMetadata(t, filepath.Join(root, "doc"), "myname", "Mytitle", "Myauthor", "en")
	})

	t.Run("built-in template", func(t *testing.T) {
		for _, typ := range initTypes {
			doc := filepath.Join(newRoot(t), "doc")
			initOK(t, typ, doc)
			template := embeddedFiles(t, "templates/"+typ)
			wantFromTemplate(t, readTree(t, doc), embeddedFiles(t, "templates/"+typ+"/scaffold"),
				template[layoutFile], template[stylesFile])
		}
	})

	// No Go file outside the tests names a file of a scaffold or an embedded font. pgm.yml has a meaning for other
	// commands, and .gitkeep for empty directories.
	t.Run("no names in Go", func(t *testing.T) {
		names := map[string]bool{}
		for _, typ := range initTypes {
			for file := range embeddedFiles(t, "templates/"+typ+"/scaffold") {
				names[file], names[path.Base(file)] = true, true
			}
		}
		for file := range embeddedFonts(t) {
			names[file], names[path.Base(file)], names[path.Base(path.Dir(file))] = true, true, true
		}
		for _, name := range []string{"pgm.yml", ".gitkeep"} {
			delete(names, name)
		}
		if len(names) == 0 {
			t.Fatal("the built-in scaffolds have no files")
		}
		for _, dir := range []string{"..", filepath.Join("..", "..", "cmd"), filepath.Join("..", "..", "assets")} {
			for file, text := range goStrings(t, dir) {
				for _, s := range text {
					if names[strings.TrimPrefix(s, "/")] {
						t.Errorf("%s names the scaffold or font file %q", file, s)
					}
				}
			}
		}
	})
}

// goStrings returns the string literals of the Go files below dir, without the tests.
func goStrings(t *testing.T, dir string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	err := filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return err
		}
		tree, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(tree, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if s, err := strconv.Unquote(lit.Value); err == nil {
					out[file] = append(out[file], s)
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Acceptance: "--dry-run lists files and writes nothing". Its output is that of a normal run: one
// line per file, sorted by path in byte order.
func TestInitDryRun(t *testing.T) {
	t.Parallel()
	for _, typ := range initTypes {
		t.Run(typ, func(t *testing.T) {
			root := newRoot(t)
			doc := filepath.Join(root, "doc")
			dry := initOK(t, typ, doc, "--dry-run")
			wantUnchanged(t, map[string]string{".": "directory"}, snapshot(t, root))

			stdout := initOK(t, typ, doc)
			if want := outputLines(readTree(t, doc), nil); stdout != want {
				t.Errorf("init printed:\n%s\nwant:\n%s", stdout, want)
			}
			if dry != stdout {
				t.Errorf("--dry-run printed:\n%s\ninit printed:\n%s", dry, stdout)
			}
		})
	}
}

// Doc 11, Templates: a local template wins over a built-in one of the same name, for <type> and
// for --template. --template chooses layout.yml, styles.yml and {{template}}, which is null for a
// local template. The project passes check without the local template.
func TestInitTemplateChoice(t *testing.T) {
	local := localTemplate("local")
	const builtinArticle, localType = "article.md", "a/b/c/deep.yaml" // files of the scaffolds
	for _, tc := range []struct {
		name, local  string // local is the name of a local template, if any
		args         []string
		scaffoldFile string
		template     string // "" for a local one
	}{
		{"built-in type", "", []string{"article", "doc"}, builtinArticle, "article"},
		{"local type", "mytpl", []string{"mytpl", "doc"}, localType, ""},
		{"local type wins", "article", []string{"article", "doc"}, localType, ""},
		{"other local templates do not matter", "mytpl", []string{"article", "doc"}, builtinArticle, "article"},
		{"built-in --template", "", []string{"article", "doc", "--template", "book"}, builtinArticle, "book"},
		{"built-in --template for a local type", "mytpl", []string{"mytpl", "doc", "--template", "book"}, localType, "book"},
		{"local --template", "mytpl", []string{"article", "doc", "--template", "mytpl"}, builtinArticle, ""},
		{"local --template wins", "book", []string{"article", "doc", "--template", "book"}, builtinArticle, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newCwd(t)
			if tc.local != "" {
				writeFiles(t, root, localTemplate("templates/"+tc.local))
			}
			initOK(t, tc.args...)
			got := readTree(t, filepath.Join(root, "doc"))
			if _, ok := got[tc.scaffoldFile]; !ok {
				t.Errorf("%s was not created: the scaffold is not the one of the type", tc.scaffoldFile)
			}
			layout, styles := local["local/layout.yml"], local["local/styles.yml"]
			if tc.template != "" {
				files := embeddedFiles(t, "templates/"+tc.template)
				layout, styles = files[layoutFile], files[stylesFile]
			}
			if got[layoutFile] != layout {
				t.Errorf("layout.yml is not the one of the template:\n%s", got[layoutFile])
			}
			if got[stylesFile] != styles {
				t.Errorf("styles.yml is not the one of the template:\n%s", got[stylesFile])
			}
			wantTag, wantValue := "!!str", tc.template
			if tc.template == "" {
				wantTag, wantValue = "!!null", "null"
			}
			if v := yamlValue(t, got["pgm.yml"], "template"); v.Tag != wantTag || v.Value != wantValue {
				t.Errorf("template = %s %q, want %s %q", v.Tag, v.Value, wantTag, wantValue)
			}
			// The local style is missing in a built-in template; pgm check reports that (doc 11).
			if tc.scaffoldFile == localType && tc.template != "" {
				return
			}
			// Built-in scaffolds may use styles that this local template does not have.
			if tc.scaffoldFile == builtinArticle && tc.template == "" {
				return
			}
			if err := os.RemoveAll(filepath.Join(root, "templates")); err != nil {
				t.Fatal(err)
			}
			wantChecked(t, "doc")
		})
	}

	// Only a type needs a scaffold/.
	t.Run("--template without a scaffold", func(t *testing.T) {
		root := newCwd(t)
		writeFiles(t, root, map[string]string{
			"templates/plain/layout.yml": local["local/layout.yml"], "templates/plain/styles.yml": local["local/styles.yml"],
		})
		initOK(t, "article", "doc", "--template", "plain")
		if got := readTree(t, "doc")[layoutFile]; got != local["local/layout.yml"] {
			t.Errorf("layout.yml is not the one of the template:\n%s", got)
		}
	})
}

// Doc 11, Templates: scaffold/ must not have layout.yml or styles.yml directly in its root (the
// refusal is in TestInitUsageErrors). Deeper files of the same name are ordinary files, and the
// scaffold of a template that only --template names is not used.
func TestInitConfigNamesInScaffold(t *testing.T) {
	root := newCwd(t)
	files := localTemplate("templates/mytpl")
	files["templates/mytpl/scaffold/examples/layout.yml"] = "# example layout\n"
	files["templates/mytpl/scaffold/examples/styles.yml"] = "# example styles\n"
	writeFiles(t, root, files)
	writeFiles(t, root, map[string]string{
		"templates/other/layout.yml":          "# other layout\n",
		"templates/other/styles.yml":          files["templates/mytpl/styles.yml"],
		"templates/other/scaffold/layout.yml": "# not used\n",
	})
	for _, tc := range []struct {
		name, layout string
		args         []string
	}{
		{"type", files["templates/mytpl/layout.yml"], nil},
		{"other template", "# other layout\n", []string{"--template", "other"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := strings.ReplaceAll(tc.name, " ", "-")
			initOK(t, append([]string{"mytpl", dir}, tc.args...)...)
			wantFromTemplate(t, readTree(t, dir), readTree(t, filepath.Join(root, "templates/mytpl/scaffold")),
				tc.layout, files["templates/mytpl/styles.yml"])
			wantChecked(t, dir)
		})
	}
}

// Doc 11, Placeholders: replaced in one pass, only in .yml, .yaml and .md files of scaffold/. A
// YAML value is a double-quoted string or null. In Markdown there is a backslash before every
// ASCII punctuation character, and a missing author is empty text.
func TestInitPlaceholders(t *testing.T) {
	const punctuation = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
	var escaped strings.Builder
	for _, r := range punctuation {
		escaped.WriteString(`\` + string(r))
	}
	for _, tc := range []struct {
		name  string
		args  []string
		files map[string]string
	}{
		{"values", []string{"--name", "n", "--title", "Заглавие " + punctuation, "--author", "{{name}} {{title}}", "--lang", "en"}, map[string]string{
			"text/odd name.md": "# Заглавие " + escaped.String() + "\n\nBy \\{\\{name\\}\\} \\{\\{title\\}\\}, en, n, {{unknown}}, {{ name }}.\n\n::: {.local_note}\nNote.\n:::\n",
		}},
		{"plain values", []string{"--name", "n", "--title", "T", "--author", "A"}, map[string]string{
			"pgm.yml": "name: \"n\"\ntitle: \"T\"\nauthor: \"A\" # {{other}}\nlanguage: \"bg\"\ntemplate: null\ncontent: [text/odd name.md]\n",
		}},
		{"no author", []string{"--name", "n"}, map[string]string{
			"pgm.yml":          "name: \"n\"\ntitle: \"n\"\nauthor: null # {{other}}\nlanguage: \"bg\"\ntemplate: null\ncontent: [text/odd name.md]\n",
			"text/odd name.md": "# n\n\nBy , bg, n, {{unknown}}, {{ name }}.\n\n::: {.local_note}\nNote.\n:::\n",
			"a/b/c/deep.yaml":  "title: \"n\"\n",
		}},
		{"copied unchanged", []string{"--name", "n"}, map[string]string{
			"a/{{name}}.txt":     "{{name}} {{title}}\n",
			"refs.bib":           "% {{author}}\n",
			".hidden":            "{{language}}\n",
			"data/not-utf-8.bin": "\x89PNG\r\n\x1a\n\x00\xff{{name}}\xfe",
			"layout.yml":         "# local layout {{name}}\nmargins: { left: 31mm }\n",
			"styles.yml":         "# local styles {{title}}\nstyles:\n  local_note: { based_on: body }\n",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newCwd(t)
			writeFiles(t, root, localTemplate("templates/mytpl"))
			initOK(t, append([]string{"mytpl", "doc"}, tc.args...)...)
			got := readTree(t, "doc")
			for name, want := range tc.files {
				if got[name] != want {
					t.Errorf("%s:\n%q\nwant:\n%q", name, got[name], want)
				}
			}
			wantChecked(t, "doc")
		})
	}
}

// Doc 11, Scaffolding command: the default directory is ./<name>, and the default name is the
// last element of the absolute path of the directory. An empty --title or --author counts as not
// given.
func TestInitDefaults(t *testing.T) {
	for _, tc := range []struct {
		name, cwd string
		args      []string
		dir       string
		wantName  string
		wantTitle string
	}{
		{"directory from name", "", []string{"--name", "my-article"}, "my-article", "my-article", "my-article"},
		{"name from directory", "", []string{"my-article"}, "my-article", "my-article", "my-article"},
		{"name from a directory with a slash", "", []string{"a/Статия 1/"}, "a/Статия 1", "Статия 1", "Статия 1"},
		{"name from the current directory", "my-article", []string{"."}, "my-article", "my-article", "my-article"},
		{"name from the parent directory", "my-article/sub", []string{"..", "--force"}, "my-article", "my-article", "my-article"},
		{"title from name", "", []string{"doc", "--name", "report"}, "doc", "report", "report"},
		{"dots as a name with a directory", "", []string{"doc", "--name", ".."}, "doc", "..", ".."},
		{"title", "", []string{"doc", "--title", "My title"}, "doc", "doc", "My title"},
		{"empty title and author", "", []string{"doc", "--title", "", "--author", ""}, "doc", "doc", "doc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newCwd(t)
			if tc.cwd != "" {
				if err := os.MkdirAll(tc.cwd, 0o755); err != nil {
					t.Fatal(err)
				}
				chdir(t, tc.cwd)
			}
			initOK(t, append([]string{"article"}, tc.args...)...)
			wantMetadata(t, filepath.Join(root, tc.dir), tc.wantName, tc.wantTitle, "", "bg")
		})
	}
}
