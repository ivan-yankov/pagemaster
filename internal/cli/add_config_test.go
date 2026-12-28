package cli

import (
	"os"
	"strings"
	"testing"
)

// Tests for task 034: the inserted line in pgm.yml (doc 11, Editing pgm.yml).

// INV-ADD-2 and acceptance: only one line is inserted; every other byte, comments and the order
// stay. In the texts, "+" at the start of a line marks the inserted line.
func TestINV_ADD_2(t *testing.T) {
	const line = "chapters/01-new.md"
	for _, tc := range []struct{ name, config string }{
		{"two spaces", "content:\n  - main.md\n+  - " + line + "\nname: doc\n"},
		{"no indentation", "content:\n- main.md\n+- " + line + "\nname: doc\n"},
		{"six spaces", "content:\n      - main.md\n+      - " + line + "\nname: doc\n"},
		{"several spaces after the hyphen", "content:\n  -   main.md\n+  - " + line + "\n"},
		{"double quotes", "content:\n  - \"main.md\"\n+  - " + line + "\n"},
		{"single quotes", "content:\n  - 'main.md'\n+  - " + line + "\n"},
		{"quoted key", "\"content\":\n  - main.md\n+  - " + line + "\n"},
		{"comment on the lines", "content: # files\n  - main.md # first - one\n+  - " + line + "\nname: doc # n\n"},
		{"comments that look like the list", "# content:\n#  - old.md\ncontent:\n  # - old.md\n  - main.md\n+  - " + line + "\n  # - next.md\nname: doc\n"},
		{"blank lines after the list", "content:\n  - main.md\n+  - " + line + "\n\n\n# The name\nname: doc\n\n"},
		{"blank lines in the list", "content:\n\n  - main.md\n\n  - other.md\n+  - " + line + "\n\nname: doc\n"},
		{"block scalar that looks like the list", "title: |\n  content:\n  - x\ncontent:\n  - main.md\n+  - " + line + "\n"},
		{"document markers", "---\ncontent:\n  - main.md\n+  - " + line + "\n...\n"},
		{"trailing spaces", "content:  \n  - main.md  \n+  - " + line + "\nname: doc  \n"},
		{"odd spacing of other keys", "name:   doc\nfonts: { paths: [ fonts ] }\ncontent:\n  - main.md\n+  - " + line + "\ntitle:  'a'\n"},
		{"several lines in another item", "content:\n  - \"two\n    words.md\"\n  - main.md\n+  - " + line + "\n"},
		{"CRLF", "name: doc\r\ncontent:\r\n  - main.md\r\n+  - " + line + "\r\n\r\ntitle: a\r\n"},
		{"CRLF only in the list", "name: doc\ncontent:\r\n  - main.md\r\n+  - " + line + "\r\ntitle: a\n"},

		{"before the appendix", "content:\n  - main.md\n+  - " + line + "\n  - app.md\n"},
		{"comment above the appendix", "content:\n  - main.md # main\n+  - " + line + "\n\n  # The appendices\n  - app.md\n  - other.md\n"},
		{"first entry", "name: doc\ncontent:\n+    - " + line + "\n    - app.md\n    - main.md\n"},
		{"first entry, CRLF and quotes", "content:\r\n+- " + line + "\r\n- 'app.md'\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var before, after strings.Builder
			for _, l := range strings.SplitAfter(tc.config, "\n") {
				if inserted, ok := strings.CutPrefix(l, "+"); ok {
					after.WriteString(inserted)
					continue
				}
				before.WriteString(l)
				after.WriteString(l)
			}
			root := addProject(t, map[string]string{
				"pgm.yml": before.String(), "main.md": "a\n", "other.md": "b\n", "two words.md": "c\n", "app.md": appendixFile,
			})
			addOK(t, root, "chapter", "new", line)
			if got := readFile(t, "pgm.yml"); got != after.String() {
				t.Errorf("pgm.yml:\n%q\nwant:\n%q", got, after.String())
			}
		})
	}

	t.Run("no final newline", func(t *testing.T) {
		for _, tc := range []struct{ before, after string }{
			{"content:\n  - main.md", "content:\n  - main.md\n  - " + line},
			{"content:\n  - main.md # a", "content:\n  - main.md # a\n  - " + line},
			{"content:\n  - main.md\nname: doc", "content:\n  - main.md\n  - " + line + "\nname: doc"},
			{"content:\n  - app.md", "content:\n  - " + line + "\n  - app.md"},
		} {
			root := addProject(t, map[string]string{"pgm.yml": tc.before, "main.md": "a\n", "app.md": appendixFile})
			addOK(t, root, "chapter", "new", line)
			if got := readFile(t, "pgm.yml"); got != tc.after {
				t.Errorf("pgm.yml = %q, want %q", got, tc.after)
			}
		}
	})

	t.Run("an appendix goes to the end", func(t *testing.T) {
		root := addProject(t, map[string]string{
			"pgm.yml": "content:\n- app.md # a\n- main.md\n# end\nname: doc\n", "main.md": "a\n", "app.md": appendixFile,
		})
		addOK(t, root, "appendix", "new", "appendices/a-new.md")
		if got, want := readFile(t, "pgm.yml"), "content:\n- app.md # a\n- main.md\n- appendices/a-new.md\n# end\nname: doc\n"; got != want {
			t.Errorf("pgm.yml = %q, want %q", got, want)
		}
	})
}

// Step 5 of doc 11, Order of work: the new pgm.yml has the permissions of the old one.
func TestAddKeepsPermissions(t *testing.T) {
	notRoot(t)
	root := addProject(t, nil)
	for i, mode := range []os.FileMode{0o600, 0o664} {
		if err := os.Chmod("pgm.yml", mode); err != nil {
			t.Fatal(err)
		}
		addOK(t, root, "chapter", "new", []string{"chapters/01-new.md", "chapters/02-new.md"}[i])
		if st, err := os.Stat("pgm.yml"); err != nil || st.Mode().Perm() != mode {
			t.Errorf("pgm.yml: %v, %v, want permissions %v", st.Mode(), err, mode)
		}
	}
}
