package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile writes a file and its parent directories.
func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Paths in `content` and `bibliography` may be absolute (doc 11, Referenced
// paths; D-28). Regression: Load joined them with the project directory.
func TestLoadAbsolutePaths(t *testing.T) {
	const (
		present = iota
		missing
		// decoy: missing, but a file exists where joining the path with
		// the project directory points.
		decoy
	)
	tests := []struct {
		name                  string
		content, bibliography int
		wantLines             []int // lines of the E-PRJ-MISSING-FILE errors
	}{
		{"both exist", present, present, nil},
		{"missing content", missing, present, []int{1}},
		{"missing bibliography", present, missing, []int{2}},
		{"missing content, joined path exists", decoy, present, []int{1}},
		{"missing bibliography, joined path exists", present, decoy, []int{2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir, outside := t.TempDir(), t.TempDir()
			content, bib := filepath.Join(outside, "a.md"), filepath.Join(outside, "refs.bib")
			for path, state := range map[string]int{content: tc.content, bib: tc.bibliography} {
				switch state {
				case present:
					writeFile(t, path, "text\n")
				case decoy:
					rel := strings.TrimPrefix(path, filepath.VolumeName(path))
					writeFile(t, filepath.Join(dir, rel), "text\n")
				}
			}
			writeFile(t, filepath.Join(dir, ConfigFile),
				fmt.Sprintf("content: ['%s']\nbibliography: '%s'\n", content, bib))

			p, err := Load(dir)
			if p == nil {
				t.Fatalf("Load returned no project: %v", err)
			}
			if len(p.Content) != 1 || p.Content[0] != content || p.Bibliography != bib {
				t.Errorf("Content = %q, Bibliography = %q; want the paths as written", p.Content, p.Bibliography)
			}
			if len(tc.wantLines) == 0 {
				if err != nil {
					t.Errorf("Load: %v, want no error", err)
				}
				return
			}
			list := errorList(t, err)
			var got []int
			for _, e := range list {
				if e.Code != CodeMissingFile {
					t.Errorf("Code = %q, want %q", e.Code, CodeMissingFile)
				}
				got = append(got, e.Line)
			}
			if fmt.Sprint(got) != fmt.Sprint(tc.wantLines) {
				t.Errorf("errors at lines %v, want %v:\n%v", got, tc.wantLines, list)
			}
		})
	}
}
