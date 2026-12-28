package cli

import (
	"os"
	"strings"
	"testing"
)

// Tests for task 034: details of doc 11, Adding content files, that the other add tests do not
// cover.

// Editing pgm.yml: comments above the first item, and the line break for an item without one.
func TestAddConfigDetails(t *testing.T) {
	const line = "chapters/01-new.md"
	for _, tc := range []struct{ name, before, after string }{
		{"comment above the first item", "content:\n  # The appendices\n\n  # one\n  - app.md\n",
			"content:\n  # The appendices\n\n  # one\n  - " + line + "\n  - app.md\n"},
		{"CRLF without a final newline", "name: doc\r\ncontent:\r\n  - main.md", "name: doc\r\ncontent:\r\n  - main.md\r\n  - " + line},
		{"CRLF without a final newline, first item", "content:\r\n  - app.md", "content:\r\n  - " + line + "\r\n  - app.md"},
		{"the preceding line decides", "name: doc\r\ncontent:\n  - main.md", "name: doc\r\ncontent:\n  - main.md\n  - " + line},
		{"other line breaks of YAML", "# a\u2028# b\u0085# c\rcontent:\n  - main.md\n", "# a\u2028# b\u0085# c\rcontent:\n  - main.md\n  - " + line + "\n"},
		{"byte order mark", "\uFEFFcontent:\n  - main.md\n", "\uFEFFcontent:\n  - main.md\n  - " + line + "\n"},
		{"anchor and alias", "title: &a main.md\ncontent:\n  - *a\n", "title: &a main.md\ncontent:\n  - *a\n  - " + line + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := addProject(t, map[string]string{"pgm.yml": tc.before, "main.md": "a\n", "app.md": appendixFile})
			addOK(t, root, "chapter", "new", line)
			if got := readFile(t, "pgm.yml"); got != tc.after {
				t.Errorf("pgm.yml = %q, want %q", got, tc.after)
			}
		})
	}
}

// Place in content: which error is reported, and content that belongs to a list of the file before.
func TestAddPlaceDetails(t *testing.T) {
	for _, tc := range []struct{ name, a, b, want string }{
		{"front matter and other content", emptyFront + "text\n\n{appendix}\n", "b\n", addMessage(`a\.md:5`, "E-ADD-CONTENT", hintAddBefore)},
		{"a list that continues from the file before", "- one\n", "- two\n\n{appendix}\n", addMessage(`b\.md:3`, "E-ADD-CONTENT", hintAddBefore)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := addProject(t, map[string]string{"pgm.yml": contentConfig("a.md", "b.md"), "a.md": tc.a, "b.md": tc.b})
			wantOutput(t, addFails(t, root, ExitUser, "chapter", "new"), tc.want)
		})
	}
}

// Slug and heading: a first character that is not a letter stays as it is.
func TestAddHeadingDigit(t *testing.T) {
	root := addProject(t, nil)
	addOK(t, root, "chapter", "2nd-look", "chapters/01-2nd-look.md")
	if got, want := readFile(t, "chapters/01-2nd-look.md"), "{pagebreak}\n\n# 2nd look\n"; got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
}

// Order of work, step 2: duplicate labels are found while parsing and stop the command.
func TestAddDuplicateLabel(t *testing.T) {
	root := addProject(t, map[string]string{"pgm.yml": contentConfig("a.md", "b.md"),
		"a.md": "# A {#sec:x}\n", "b.md": "# B {#sec:x}\n"})
	stderr := addFails(t, root, ExitUser, "chapter", "new")
	if !strings.HasPrefix(stderr, "b.md:1:") || strings.Count(stderr, "\n") != 1 || !strings.Contains(stderr, ": error E-SRC-LABEL-DUPLICATE: ") {
		t.Errorf("stderr:\n%s\nwant one E-SRC-LABEL-DUPLICATE in b.md", stderr)
	}
}

// Doc 09: loading reports a pgm.yml that cannot be read.
func TestAddUnreadableConfig(t *testing.T) {
	check := func(t *testing.T, stderr string) {
		t.Helper()
		if !strings.HasPrefix(stderr, "pgm.yml: error E-CFG-READ: ") || strings.Count(stderr, "\n") != 1 {
			t.Errorf("stderr:\n%s\nwant one E-CFG-READ for pgm.yml", stderr)
		}
	}
	t.Run("directory", func(t *testing.T) {
		root := newCwd(t)
		if err := os.Mkdir("pgm.yml", 0o755); err != nil {
			t.Fatal(err)
		}
		check(t, addFails(t, root, ExitUser, "chapter", "new"))
	})
	t.Run("permissions", func(t *testing.T) {
		notRoot(t)
		root := addProject(t, nil)
		before := readFile(t, "pgm.yml")
		chmod(t, "pgm.yml", 0o200)
		code, stdout, stderr := runAdd(t, "chapter", "new")
		chmod(t, "pgm.yml", 0o644)
		if code != ExitUser || stdout != "" {
			t.Errorf("exit code = %d, want %d; stdout = %q, want empty", code, ExitUser, stdout)
		}
		check(t, stderr)
		if tree := readTree(t, root); len(tree) != 2 || readFile(t, "pgm.yml") != before {
			t.Errorf("the project changed: %v", tree)
		}
	})
}
