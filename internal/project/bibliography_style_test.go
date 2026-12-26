package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 030: the path rules of bibliography_style (doc 04, Project error codes;
// doc 11, Referenced paths; D-57). A CSL file that cannot be read is tested in
// internal/cli.

// A value that ends in .csl is a path, relative to the project directory or absolute. A
// missing file or a directory is E-PRJ-MISSING-FILE at the key, also without bibliography.
// Any other value is a name and is not checked.
func TestLoadBibliographyStyle(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "project")
	for _, name := range []string{"project/main.md", "project/refs.bib", "project/own.csl", "project/csl/own.csl", "shared/own.csl"} {
		writeFile(t, filepath.Join(root, filepath.FromSlash(name)), "text\n")
	}
	if err := os.Mkdir(filepath.Join(dir, "folder.csl"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Joining this absolute path with the project directory gives a file that exists.
	decoy := filepath.Join(root, "decoy.csl")
	writeFile(t, filepath.Join(dir, strings.TrimPrefix(decoy, filepath.VolumeName(decoy))), "text\n")

	for _, tc := range []struct {
		name, value string
		missing     bool
	}{
		{"built-in name", "ieee", false},
		{"unknown name", "no-such-style", false},
		{"csl without a dot is a name", "nosuchcsl", false},
		{"file in the project", "own.csl", false},
		{"file in a folder", "./csl/own.csl", false},
		{"file outside the project", "../shared/own.csl", false},
		{"absolute path", filepath.Join(root, "shared", "own.csl"), false},

		{"missing file", "nosuch.csl", true},
		{"missing file outside the project", "../nosuch.csl", true},
		{"directory", "folder.csl", true},
		{"missing absolute path", filepath.Join(root, "nosuch.csl"), true},
		{"missing absolute path, joined path exists", decoy, true},
	} {
		for _, bibliography := range []string{"", "bibliography: refs.bib\n"} {
			t.Run(tc.name+", "+strings.TrimSpace(bibliography), func(t *testing.T) {
				writeFile(t, filepath.Join(dir, ConfigFile),
					fmt.Sprintf("content: [main.md]\nbibliography_style: '%s'\n%s", tc.value, bibliography))
				p, err := Load(dir)
				if p == nil {
					t.Fatalf("Load returned no project: %v", err)
				}
				if got := p.Config.BibliographyStyle; got == nil || *got != tc.value {
					t.Errorf("bibliography_style = %v, want %q as written", got, tc.value)
				}
				if !tc.missing {
					if err != nil {
						t.Errorf("Load: %v, want no error", err)
					}
					return
				}
				list := errorList(t, err)
				if len(list) != 1 {
					t.Fatalf("got %d errors, want 1:\n%v", len(list), list)
				}
				e := list[0]
				if e.Code != CodeMissingFile || filepath.Base(e.File) != ConfigFile || e.Line != 2 || e.Col != 1 {
					t.Errorf("got %v, want %s at pgm.yml:2:1", e, CodeMissingFile)
				}
				if !strings.Contains(e.Message, tc.value) || e.Hint == "" || strings.Contains(e.Hint, "\n") {
					t.Errorf("message %q must name the path as written, and the hint %q must be one line", e.Message, e.Hint)
				}
			})
		}
	}
}

// The error is collected with those of the other files and with decode errors (doc 01,
// Error policy).
func TestLoadBibliographyStyleWithOtherErrors(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ConfigFile),
		"titel: T\nbibliography_style: nosuch.csl\ncontent: [gone.md]\nbibliography: nosuch.bib\n")
	_, err := Load(dir)
	var got []string
	for _, e := range errorList(t, err) {
		got = append(got, fmt.Sprintf("%d %s", e.Line, e.Code))
	}
	want := []string{"1 " + config.CodeUnknownKey, "2 " + CodeMissingFile, "3 " + CodeMissingFile, "4 " + CodeMissingFile}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
