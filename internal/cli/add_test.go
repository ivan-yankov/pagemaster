package cli

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/project"
)

// Tests for task 034: the files that `pgm add` creates and their place in content (doc 11, Adding
// content files). The editing of pgm.yml is in add_config_test.go, errors are in
// add_errors_test.go, and INV-ADD-3 and INV-ADD-6 in internal/scaffold/add_test.go.

// Acceptance: the file has the next number or letter. Only names in the directory count, whether
// content lists them or not (doc 11, File names).
func TestAddFileName(t *testing.T) {
	for _, tc := range []struct {
		name, kind string
		existing   []string
		want       string
	}{
		{"first", "chapter", nil, "chapters/01-new.md"},
		{"next", "chapter", []string{"01-a.md", "02-b.md"}, "chapters/03-new.md"},
		{"gap", "chapter", []string{"01-a.md", "05-b.md"}, "chapters/06-new.md"},
		{"zero", "chapter", []string{"00-a.md"}, "chapters/01-new.md"},
		{"one digit", "chapter", []string{"9-a.md"}, "chapters/10-new.md"},
		{"numbers, not text", "chapter", []string{"9-a.md", "10-b.md"}, "chapters/11-new.md"},
		{"three digits with zeros", "chapter", []string{"007-a.md"}, "chapters/08-new.md"},
		{"any text after the hyphen", "chapter", []string{"04-Моят текст_1.md"}, "chapters/05-new.md"},
		{"same slug", "chapter", []string{"01-new.md"}, "chapters/02-new.md"},
		{"99", "chapter", []string{"99-a.md"}, "chapters/100-new.md"},
		{"998", "chapter", []string{"998-a.md"}, "chapters/999-new.md"},
		{"other names", "chapter", []string{"1000-a.md", "05.md", "05_a.md", "05-a.txt", "a-05-b.md", "x05-a.md", "notes.md"}, "chapters/01-new.md"},

		{"first", "appendix", nil, "appendices/a-new.md"},
		{"next", "appendix", []string{"a-a.md"}, "appendices/b-new.md"},
		{"gap", "appendix", []string{"a-a.md", "d-b.md"}, "appendices/e-new.md"},
		{"upper case", "appendix", []string{"B-a.md"}, "appendices/c-new.md"},
		{"mixed case", "appendix", []string{"C-a.md", "b-b.md"}, "appendices/d-new.md"},
		{"same slug", "appendix", []string{"a-new.md"}, "appendices/b-new.md"},
		{"y", "appendix", []string{"y-a.md"}, "appendices/z-new.md"},
		{"other names", "appendix", []string{"ab-a.md", "1-a.md", "c.md", "c_a.md", "c-a.txt", "б-a.md"}, "appendices/a-new.md"},
	} {
		t.Run(tc.kind+" "+tc.name, func(t *testing.T) {
			files := map[string]string{}
			dir, _, _ := strings.Cut(tc.want, "/")
			for _, name := range tc.existing {
				files[dir+"/"+name] = "text\n"
			}
			root := addProject(t, files) // content lists only main.md
			addOK(t, root, tc.kind, "new", tc.want)
			if got, want := readFile(t, "pgm.yml"), contentConfig("main.md", tc.want); got != want {
				t.Errorf("pgm.yml:\n%s\nwant:\n%s", got, want)
			}
		})
	}

	t.Run("names outside the directory do not count", func(t *testing.T) {
		root := addProject(t, map[string]string{
			"pgm.yml":       contentConfig("other/07-a.md", "08-b.md", "appendices/09-c.md"),
			"other/07-a.md": "a\n", "08-b.md": "b\n", "appendices/09-c.md": "c\n", "chapters/sub/10-d.md": "d\n",
		})
		addOK(t, root, "chapter", "new", "chapters/01-new.md")
	})
	t.Run("listed files count", func(t *testing.T) {
		root := addProject(t, map[string]string{
			"pgm.yml": contentConfig("chapters/03-a.md", "chapters/01-b.md"), "chapters/03-a.md": "a\n", "chapters/01-b.md": "b\n",
		})
		addOK(t, root, "chapter", "new", "chapters/04-new.md")
	})
}

// Acceptance: the bytes of a chapter (doc 11, Slug and heading; File content).
func TestAddChapterContent(t *testing.T) {
	for slug, heading := range map[string]string{
		"getting-started": "Getting started", "a": "A", "part-2-of-3": "Part 2 of 3", "x1": "X1", "2024": "2024",
	} {
		t.Run(slug, func(t *testing.T) {
			root := addProject(t, nil)
			addOK(t, root, "chapter", slug, "chapters/01-"+slug+".md")
			if got, want := readFile(t, "chapters/01-"+slug+".md"), "{pagebreak}\n\n# "+heading+"\n"; got != want {
				t.Errorf("file = %q, want %q", got, want)
			}
		})
	}
}

// Acceptance: an appendix starts with {appendix} only when the document has none. Only a directive
// at the top level of a content file counts, not file or directory names (doc 11, File content).
func TestAddAppendixContent(t *testing.T) {
	const later = "{pagebreak}\n\n# Data tables\n"
	const first = "{appendix}\n\n" + later
	for _, tc := range []struct{ name, listed, src, want string }{
		{"no appendix", "main.md", "# Main\n", first},
		{"appendix", "main.md", appendixFile, later},
		{"appendix in a chapter", "chapters/01-a.md", "# A\n\n{appendix}\n", later},
		{"CRLF", "main.md", "  {appendix}  \r\n\r\n# A\r\n", later},
		{"only the name of the file", "appendices/a-a.md", "# A\n", first},
		{"code block", "main.md", "```\n{appendix}\n```\n", first},
		{"escaped", "main.md", "\\{appendix}\n", first},
		{"in running text", "main.md", "see {appendix}\n", first},
		{"in a list item", "main.md", "- a\n\n  {appendix}\n", first},
		{"in a div", "main.md", "::: {.abstract}\n{appendix}\n:::\n", first},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := addProject(t, map[string]string{"pgm.yml": contentConfig(tc.listed), tc.listed: tc.src})
			want := "appendices/a-data-tables.md"
			if strings.HasPrefix(tc.listed, "appendices/") {
				want = "appendices/b-data-tables.md"
			}
			addOK(t, root, "appendix", "data-tables", want)
			if got := readFile(t, want); got != tc.want {
				t.Errorf("file = %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("a file that content does not list", func(t *testing.T) {
		root := addProject(t, map[string]string{"appendices/a-old.md": appendixFile})
		addOK(t, root, "appendix", "data-tables", "appendices/b-data-tables.md")
		if got := readFile(t, "appendices/b-data-tables.md"); got != first {
			t.Errorf("file = %q, want %q", got, first)
		}
	})
}

// Acceptance: the place in content (doc 11, Place in content). With several {appendix} the first
// one counts, and errors that only the semantic checks find do not stop the command.
func TestAddPlace(t *testing.T) {
	const chapter, appendix = "chapters/01-new.md", "appendices/a-new.md"
	for _, tc := range []struct {
		name, kind string
		files      []string // name and content in turn
		want       []string
	}{
		{"chapter, no appendix", "chapter", []string{"a.md", "a\n", "b.md", "b\n"}, []string{"a.md", "b.md", chapter}},
		{"chapter, appendix last", "chapter", []string{"a.md", "a\n", "b.md", appendixFile}, []string{"a.md", chapter, "b.md"}},
		{"chapter, appendix in the middle", "chapter", []string{"a.md", "a\n", "b.md", appendixFile, "c.md", "c\n"}, []string{"a.md", chapter, "b.md", "c.md"}},
		{"chapter, appendix first", "chapter", []string{"a.md", appendixFile, "b.md", "b\n"}, []string{chapter, "a.md", "b.md"}},
		{"chapter, several appendices", "chapter", []string{"a.md", "a\n", "b.md", appendixFile, "c.md", "c\n\n{appendix}\n"}, []string{"a.md", chapter, "b.md", "c.md"}},
		{"chapter, two appendices in one file", "chapter", []string{"a.md", "a\n", "b.md", appendixFile + "\n{appendix}\n"}, []string{"a.md", chapter, "b.md"}},
		{"chapter, blank lines before the appendix", "chapter", []string{"a.md", "a\n", "b.md", "\n \n" + appendixFile}, []string{"a.md", chapter, "b.md"}},
		{"chapter, appendix in a container", "chapter", []string{"a.md", "a\n", "b.md", "- a\n\n  {appendix}\n"}, []string{"a.md", "b.md", chapter}},
		{"chapter, front matter in the first file", "chapter", []string{"a.md", emptyFront + "a\n", "b.md", appendixFile}, []string{"a.md", chapter, "b.md"}},
		{"chapter, front matter and no appendix", "chapter", []string{"a.md", emptyFront + "a\n"}, []string{"a.md", chapter}},
		{"appendix, none yet", "appendix", []string{"a.md", "a\n"}, []string{"a.md", appendix}},
		{"appendix, a chapter after the first one", "appendix", []string{"a.md", appendixFile, "b.md", "b\n"}, []string{"a.md", "b.md", appendix}},
		{"appendix, content before the first one", "appendix", []string{"a.md", emptyFront + "a\n\n" + appendixFile}, []string{"a.md", appendix}},
		{"appendix, after the bibliography", "appendix", []string{"a.md", "a\n\n{bibliography}\n"}, []string{"a.md", appendix}},
		{"unknown reference", "chapter", []string{"a.md", "see {@sec:gone}\n"}, []string{"a.md", chapter}},
		{"unknown citation and div class", "appendix", []string{"a.md", "[@gone]\n\n::: {.gone}\n:::\n"}, []string{"a.md", appendix}},
		{"warnings are not printed", "chapter", []string{"a.md", "---\nother: x\n---\na\n"}, []string{"a.md", chapter}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var listed []string
			files := map[string]string{}
			for i := 0; i < len(tc.files); i += 2 {
				listed = append(listed, tc.files[i])
				files[tc.files[i]] = tc.files[i+1]
			}
			files["pgm.yml"] = contentConfig(listed...)
			root := addProject(t, files)
			want := chapter
			if tc.kind == "appendix" {
				want = appendix
			}
			addOK(t, root, tc.kind, "new", want)
			if got, want := readFile(t, "pgm.yml"), contentConfig(tc.want...); got != want {
				t.Errorf("pgm.yml:\n%s\nwant:\n%s", got, want)
			}
		})
	}

	t.Run("invalid layout.yml and styles.yml are not read", func(t *testing.T) {
		root := addProject(t, map[string]string{layoutFile: "[", stylesFile: "gone: 1\n"})
		addOK(t, root, "chapter", "new", chapter)
	})
}

// addSequences returns all sequences of n kinds.
func addSequences(n int) [][]string {
	if n == 0 {
		return [][]string{nil}
	}
	var out [][]string
	for _, s := range addSequences(n - 1) {
		out = append(out, append(slices.Clone(s), "chapter"), append(slices.Clone(s), "appendix"))
	}
	return out
}

// INV-ADD-4: no chapter is after {appendix}, and there is never a second {appendix}.
func TestINV_ADD_4(t *testing.T) {
	for _, typ := range initTypes {
		for _, kinds := range addSequences(3) {
			t.Run(typ+" "+strings.Join(kinds, " "), func(t *testing.T) {
				root := newCwd(t)
				initOK(t, typ, root, "--name", "doc")
				for _, kind := range kinds {
					if code, _, stderr := runAdd(t, kind, "new"); code != ExitOK {
						t.Fatalf("pgm add %s: exit code = %d\n%s", kind, code, stderr)
					}
				}
				p, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				appendices := 0
				for _, name := range p.Content {
					if strings.HasPrefix(name, "chapters/") && appendices > 0 {
						t.Errorf("%s is after {appendix}: %q", name, p.Content)
					}
					appendices += strings.Count("\n"+readFile(t, filepath.FromSlash(name)), "\n{appendix}\n")
				}
				if want := typ == "book" || slices.Contains(kinds, "appendix"); (appendices == 1) != want || appendices > 1 {
					t.Errorf("the document has %d {appendix}: %q", appendices, p.Content)
				}
			})
		}
	}
}

// INV-ADD-5: a new project passes `pgm check` after every step of any sequence.
func TestINV_ADD_5(t *testing.T) {
	for _, typ := range initTypes {
		for _, kinds := range addSequences(3) {
			t.Run(typ+" "+strings.Join(kinds, " "), func(t *testing.T) {
				root := newCwd(t)
				initOK(t, typ, root, "--name", "doc")
				for _, kind := range kinds {
					if code, _, stderr := runAdd(t, kind, "same-slug"); code != ExitOK {
						t.Fatalf("pgm add %s: exit code = %d\n%s", kind, code, stderr)
					}
					wantChecked(t)
				}
			})
		}
	}

	t.Run("content of every type", func(t *testing.T) {
		for typ, want := range map[string]string{
			"article":      "article.md chapters/01-more.md chapters/02-more.md appendices/a-data.md appendices/b-data.md",
			"presentation": "presentation.md chapters/01-more.md chapters/02-more.md appendices/a-data.md appendices/b-data.md",
			"book": "front/titlepage.md front/preface.md chapters/01-introduction.md chapters/02-methods.md " +
				"chapters/03-more.md chapters/04-more.md appendices/a-supplement.md appendices/b-data.md appendices/c-data.md",
		} {
			root := newCwd(t)
			initOK(t, typ, root, "--name", "doc")
			for _, args := range [][2]string{{"appendix", "data"}, {"chapter", "more"}, {"appendix", "data"}, {"chapter", "more"}} {
				if code, _, stderr := runAdd(t, args[0], args[1]); code != ExitOK {
					t.Fatalf("pgm add %q: exit code = %d\n%s", args, code, stderr)
				}
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(p.Content, " "); got != want {
				t.Errorf("%s: content = %s\nwant %s", typ, got, want)
			}
		}
	})
}

// INV-ADD-7: the same project and arguments give the same files and output, also for an error.
func TestINV_ADD_7(t *testing.T) {
	result := func() (map[string]string, string) {
		root := newCwd(t)
		initOK(t, "book", root, "--name", "doc")
		var output strings.Builder
		for _, args := range [][]string{{"chapter", "one"}, {"appendix", "two"}, {"chapter", "Three"}, {"chapter", "one"}} {
			_, stdout, stderr := runAdd(t, args...)
			output.WriteString(stdout + stderr)
		}
		writeFiles(t, root, map[string]string{"chapters/999-last.md": "a\n"})
		_, stdout, stderr := runAdd(t, "chapter", "four")
		output.WriteString(stdout + stderr)
		return snapshot(t, root), output.String()
	}
	files, output := result()
	for range 3 {
		again, out := result()
		wantUnchanged(t, files, again)
		if out != output {
			t.Errorf("output:\n%s\nearlier:\n%s", out, output)
		}
	}
}
