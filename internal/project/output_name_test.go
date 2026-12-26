package project

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for the output name (doc 04, "Output name", D-41 and D-58).

const (
	outputFileHint = `use a file name such as report.pdf, without control characters and at most 255 bytes long; the file is always written to build/`
	outputNameHint = `use a name without "/", "\" or control characters and at most 251 bytes long, or set output.file`
)

// loadPGM loads a project with the given pgm.yml and one content file, main.md.
func loadPGM(t *testing.T, pgm string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string]string{ConfigFile: pgm, "main.md": "text\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, err := Load(dir)
	return filepath.Join(dir, ConfigFile), err
}

func TestOutputNameValid(t *testing.T) {
	for _, tc := range []struct{ name, pgm string }{
		{"file name", "output: { file: report.pdf }\n"},
		{"spaces and Cyrillic", "output: { file: Моят отчет.pdf }\n"},
		{"dots", "output: { file: a.b.pdf }\n"},
		{"generated name with the extension", "output: { file: main.typ.pdf }\n"},
		{"nothing set", ""},
		{"null file without a name", "output: { file: null }\n"},
		{"null output", "output: null\n"},
		{"null file with a name", "name: report\noutput: { file: null }\n"},
		{"null name", "name: null\n"},
		{"default from name", "name: Моят отчет\n"},
		{"default from a name with the extension", "name: report.pdf\n"},
		{"the name is not checked when the file is set", "name: ../a/b\noutput: { file: report.pdf }\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := loadPGM(t, "content: [main.md]\n"+tc.pgm); err != nil {
				t.Errorf("Load: %v", err)
			}
		})
	}
}

func TestOutputNameInvalid(t *testing.T) {
	type place struct {
		line, col int
		hint      string
	}
	atFile, atName := place{3, 3, outputFileHint}, place{2, 1, outputNameHint}
	type tcase struct {
		name, pgm string
		want      place
	}
	tests := []tcase{
		{"file in a flow mapping", "output: { pdf_standard: a-2b, file: main.typ }\n", place{2, 31, outputFileHint}},
		{"both invalid", "output:\n  file: x.png\nname: a/b\n", atFile},
		{"name with a slash", "name: a/b\n", atName},
		{"name with a backslash", "name: 'a\\b'\n", atName},
		{"name that leaves build", "name: ../../x\n", atName},
		{"empty name", "name: \"\"\n", atName},
		{"name with a null file", "name: a/b\noutput: { file: null }\n", atName},
	}
	for _, file := range []string{
		"", "sub/x.pdf", `sub\x.pdf`, "..", "../x.pdf", "/tmp/x.pdf", "x.pdf/", "report", "x.png", "x.PDF",
		"x.pdf ", ".pdf", "main.typ", "sourcemap.json",
	} {
		tests = append(tests, tcase{"file '" + file + "'", "output:\n  file: '" + file + "'\n", atFile})
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path, err := loadPGM(t, "content: [main.md]\n"+tc.pgm)
			list := errorList(t, err)
			if len(list) != 1 {
				t.Fatalf("got %d errors, want 1:\n%v", len(list), list)
			}
			e := *list[0]
			if e.Message == "" {
				t.Error("Message is empty")
			}
			e.Message = ""
			want := config.Error{File: path, Line: tc.want.line, Col: tc.want.col, Code: config.CodeValue, Hint: tc.want.hint}
			if e != want {
				t.Errorf("got  %+v\nwant %+v", e, want)
			}
		})
	}
}

// The output name is reported together with the other errors of pgm.yml
// (doc 01, error policy).
func TestOutputNameWithOtherErrors(t *testing.T) {
	_, err := loadPGM(t, "titel: x\noutput: { file: x.png }\ncontent: [main.md, gone.md]\n")
	list := errorList(t, err)
	var got []string
	for _, e := range list {
		got = append(got, e.Code)
	}
	want := []string{config.CodeUnknownKey, config.CodeValue, CodeMissingFile}
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("codes = %q, want %q:\n%v", got, want, list)
	}
}
