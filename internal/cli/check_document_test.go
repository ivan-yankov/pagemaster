package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for task 020: `pgm check` on the document.

// docDiag is one expected message. Col 0 means "any column > 0"; text must be
// part of the message.
type docDiag struct {
	diagPos
	severity string
	text     string
}

func docErr(file string, line, col int, code, text string) docDiag {
	return docDiag{diagPos{file, line, col, code}, "error", text}
}

func docWarn(file string, line, col int, code, text string) docDiag {
	return docDiag{diagPos{file, line, col, code}, "warning", text}
}

// wantDocDiags compares the messages in output order.
func wantDocDiags(t *testing.T, stderr string, want []docDiag) {
	t.Helper()
	got := parseDiags(t, stderr)
	if len(got) != len(want) {
		t.Fatalf("got %d messages, want %d:\n%s", len(got), len(want), stderr)
	}
	lines := strings.Split(strings.TrimRight(stderr, "\n"), "\n")
	for i, w := range want {
		g := got[i]
		if g.file != w.file || g.line != w.line || g.code != w.code || w.col > 0 && g.col != w.col || g.col <= 0 ||
			!strings.Contains(lines[i], ": "+w.severity+" ") || !strings.Contains(lines[i], w.text) {
			t.Errorf("message %d = %s\nwant %s at %s:%d:%d (col 0 = any) %s with text %q",
				i, lines[i], w.severity, w.file, w.line, w.col, w.code, w.text)
		}
	}
}

// movedKeyText is the message and the hint for a key that belongs in pgm.yml.
func movedKeyText(key string) string {
	return `front matter key "` + key + `" is not allowed (hint: remove it here and set it in pgm.yml)`
}

// abstractKeyText is the message and the hint for the key abstract (doc 03, D-65).
const abstractKeyText = `front matter key "abstract" is not allowed (hint: remove it here and write the text in a "::: {.abstract}" div)`

// unknownKeyText is the message and the hint for any other key.
func unknownKeyText(key string) string {
	return `unknown front matter key "` + key + `" is ignored (hint: front matter has no keys; set the document metadata in pgm.yml)`
}

// Expected messages of the fixtures, in output order.
func docErrorsWant() []docDiag {
	return []docDiag{
		docErr("chapters/02.md", 1, 1, resolve.CodeLabelKind, `did you mean "sec:method"?`),
		docWarn("main.md", 3, 1, "W-SRC-UNKNOWN-KEY", "titel"),
		docErr("main.md", 9, 5, "E-REF-UNKNOWN", `did you mean "eq:energy"?`),
		docErr("main.md", 9, 23, resolve.CodeUnknownCitation, `did you mean "knuth1984"?`),
		docErr("main.md", 11, 1, "E-NUM-CONTINUE", ""),
		docWarn("refs.bib", 6, 0, resolve.CodeUnusedEntry, "lamport1994"),
	}
}

func docWarningsWant() []docDiag {
	return []docDiag{
		docWarn("main.md", 3, 1, "W-SRC-UNKNOWN-KEY", "titel"),
		docWarn("refs.bib", 6, 0, resolve.CodeUnusedEntry, "lamport1994"),
	}
}

// TestCheckDocument covers the acceptance item "`pgm check` parses the
// content files and prints their source errors as errors and front matter
// warnings as warnings", and that the semantic checks are part of the
// command.
func TestCheckDocument(t *testing.T) {
	tests := []struct {
		name     string
		wantCode int
		want     []docDiag
	}{
		{"doc-valid", ExitOK, nil},
		{"doc-errors", ExitUser, docErrorsWant()},
		{"doc-warnings", ExitOK, docWarningsWant()},
		{"unknown-front-matter-key", ExitOK, []docDiag{
			docWarn("main.md", 2, 1, "W-SRC-UNKNOWN-KEY", unknownKeyText("abstrakt")),
			docWarn("main.md", 3, 1, "W-SRC-UNKNOWN-KEY", unknownKeyText("titel")),
		}},
		// Task 049: metadata keys in front matter. pgm.yml sets the same title,
		// another author and none of the other keys. Task 059: abstract.
		{"moved-front-matter-keys", ExitUser, []docDiag{
			docErr("main.md", 2, 1, "E-SRC-FRONTMATTER-KEY", movedKeyText("title")),
			docErr("main.md", 3, 1, "E-SRC-FRONTMATTER-KEY", movedKeyText("subtitle")),
			docErr("main.md", 4, 1, "E-SRC-FRONTMATTER-KEY", abstractKeyText),
			docErr("main.md", 5, 1, "E-SRC-FRONTMATTER-KEY", movedKeyText("author")),
			docErr("main.md", 6, 1, "E-SRC-FRONTMATTER-KEY", movedKeyText("date")),
			docErr("main.md", 7, 1, "E-SRC-FRONTMATTER-KEY", movedKeyText("keywords")),
		}},
		{"duplicate-labels", ExitUser, []docDiag{
			docErr("chapters/01.md", 1, 1, "E-SRC-LABEL-DUPLICATE", "main.md:3:1"),
		}},
		// The unknown reference in main.md is not reported: source errors stop
		// the pipeline before resolve (doc 01, error policy).
		{"source-errors", ExitUser, []docDiag{
			docErr("chapters/02.md", 1, 1, "E-SRC-LABEL-DUPLICATE", "main.md:4:1"),
			docErr("chapters/02.md", 3, 1, "E-SRC-DIRECTIVE", "nosuch"),
			docWarn("main.md", 2, 1, "W-SRC-UNKNOWN-KEY", "titel"),
		}},
		// Task 047: references to unnumbered headings and equations. The
		// fixture also has numbered elements with references and unnumbered
		// ones without.
		{"unnumbered-refs", 1, []docDiag{
			docErr("chapters/02.md", 3, 7, "E-REF-UNNUMBERED", `"sec:preface"`),
			docErr("main.md", 6, 5, "E-REF-UNNUMBERED", `"sec:preface"`),
			docErr("main.md", 6, 23, "E-REF-UNNUMBERED", `"eq:draft"`),
			docErr("main.md", 6, 39, "E-REF-UNNUMBERED", `"app:notes"`),
		}},
		// Task 048: directives in the wrong place and invalid fenced divs. The
		// fixture also has a valid div, layout and column breaks.
		{"directive-errors", ExitUser, []docDiag{
			docErr("chapters/02.md", 1, 1, "E-SRC-DIRECTIVE", `did you mean "wide"?`),
			docErr("chapters/02.md", 3, 3, "E-SRC-DIV-CLASS", `did you mean "note"?`),
			docErr("chapters/02.md", 7, 1, "E-SRC-DIV-KEY", ""),
			docErr("main.md", 17, 3, "E-SRC-DIRECTIVE", "pagebreak"),
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := run([]string{"check", projectFixture(tc.name)}, testVersion)
			if code != tc.wantCode {
				t.Errorf("exit code = %d, want %d\nstderr:\n%s", code, tc.wantCode, stderr)
			}
			if stdout != "" {
				t.Errorf("stdout must be empty, got:\n%s", stdout)
			}
			wantDocDiags(t, stderr, tc.want)
			// INV-CLI-2: same project, same messages.
			if _, _, again := run([]string{"check", projectFixture(tc.name)}, testVersion); again != stderr {
				t.Errorf("second run differs\nfirst:\n%s\nnow:\n%s", stderr, again)
			}
		})
	}

	// Files are named relative to the project from any directory.
	t.Run("current directory", func(t *testing.T) {
		_, _, want := run([]string{"check", projectFixture("doc-errors")}, testVersion)
		chdir(t, projectFixture("doc-errors"))
		_, _, got := run([]string{"check"}, testVersion)
		wantDocDiags(t, got, docErrorsWant())
		if got != want {
			t.Errorf("output differs\nin the project directory:\n%s\nfrom outside:\n%s", got, want)
		}
	})
}

// TestCheckStrict covers the acceptance item "`--strict` turns warnings into
// errors". The code of a message is stable (doc 01), so it does not change.
func TestCheckStrict(t *testing.T) {
	tests := []struct {
		name     string
		wantCode int
		want     []docDiag // as without --strict
	}{
		{"doc-valid", ExitOK, nil},
		{"doc-warnings", ExitUser, docWarningsWant()},
		{"doc-errors", ExitUser, docErrorsWant()},
		// Task 050: parents of a cited entry, through crossref and xdata.
		{"bib-parents", ExitOK, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, _, stderr := run([]string{"check", "--strict", projectFixture(tc.name)}, testVersion)
			if code != tc.wantCode {
				t.Errorf("exit code = %d, want %d\nstderr:\n%s", code, tc.wantCode, stderr)
			}
			var want []docDiag
			for _, w := range tc.want {
				w.severity = "error"
				want = append(want, w)
			}
			wantDocDiags(t, stderr, want)
		})
	}
}

// A .bib file that exists but cannot be read is E-PRJ-READ at the file as
// written, without a position (doc 04, Project error codes). It is the only
// message: without the keys no citation can be checked. The project is made
// here because permissions cannot be kept in a fixture.
func TestCheckUnreadableBibliography(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"pgm.yml":  "language: en\ncontent: [main.md]\nbibliography: refs.bib\n",
		"main.md":  "Text [@k].\n\n{bibliography}\n",
		"refs.bib": "@book{k, title = {A}}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bib := filepath.Join(dir, "refs.bib")
	if err := os.Chmod(bib, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(bib); err == nil {
		t.Skip("file permissions do not stop this user (root or Windows)")
	}
	code, _, stderr := run([]string{"check", dir}, testVersion)
	if code != ExitUser {
		t.Errorf("exit code = %d, want %d", code, ExitUser)
	}
	if !strings.HasPrefix(stderr, "refs.bib: error E-PRJ-READ: ") || strings.Count(stderr, "\n") != 1 {
		t.Errorf("stderr = %q, want one line starting with %q", stderr, "refs.bib: error E-PRJ-READ: ")
	}
	if strings.Contains(stderr, dir) {
		t.Errorf("stderr = %q contains the project directory", stderr)
	}
}
