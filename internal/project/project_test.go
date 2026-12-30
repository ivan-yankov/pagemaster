package project

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// fixture returns the directory of a fixture project under testdata/.
func fixture(name string) string {
	return filepath.Join("testdata", name)
}

// errorList unwraps the collected errors returned by Load. Load must return
// a non-nil error whose concrete type is config.Errors (doc 01, error policy:
// config errors are collected and reported together).
func errorList(t *testing.T, err error) config.Errors {
	t.Helper()
	if err == nil {
		t.Fatal("expected errors, got nil")
	}
	var list config.Errors
	if !errors.As(err, &list) {
		t.Fatalf("error has type %T, want config.Errors: %v", err, err)
	}
	if len(list) == 0 {
		t.Fatal("config.Errors is empty")
	}
	return list
}

// TestLoad: Load locates pgm.yml in dir and returns the content order,
// template, language and bibliography path as written (task 010 scope).
func TestLoad(t *testing.T) {
	tests := []struct {
		name         string
		dir          string
		wantContent  []string
		wantTemplate string
		wantLanguage string
		wantBib      string
	}{
		{
			name:         "article, flow list",
			dir:          "article",
			wantContent:  []string{"article.md"},
			wantTemplate: "article",
			wantLanguage: "en",
			wantBib:      "refs.bib",
		},
		{
			name: "book, block list keeps order",
			dir:  "book",
			wantContent: []string{
				"front/titlepage.md",
				"front/preface.md",
				"chapters/01-introduction.md",
				"chapters/02-methods.md",
				"appendices/a-supplement.md",
			},
			wantTemplate: "book",
			wantLanguage: "bg",
			wantBib:      "refs.bib",
		},
		{
			name:         "no bibliography gives empty path",
			dir:          "no-bibliography",
			wantContent:  []string{"main.md"},
			wantTemplate: "article",
			wantLanguage: "en",
			wantBib:      "",
		},
		{
			name:         "local template under templates/",
			dir:          "local-template",
			wantContent:  []string{"main.md"},
			wantTemplate: "mytpl",
			wantLanguage: "en",
			wantBib:      "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := Load(fixture(tc.dir))
			if err != nil {
				t.Fatalf("Load(%q) error:\n%v", tc.dir, err)
			}
			if p == nil {
				t.Fatal("Load returned nil project without error")
			}
			if p.Dir != fixture(tc.dir) {
				t.Errorf("Dir = %q, want %q", p.Dir, fixture(tc.dir))
			}
			if p.Config == nil {
				t.Error("Config is nil, want the decoded pgm.yml")
			}
			if !reflect.DeepEqual(p.Content, tc.wantContent) {
				t.Errorf("Content = %q, want %q", p.Content, tc.wantContent)
			}
			if p.Template != tc.wantTemplate {
				t.Errorf("Template = %q, want %q", p.Template, tc.wantTemplate)
			}
			if p.Language != tc.wantLanguage {
				t.Errorf("Language = %q, want %q", p.Language, tc.wantLanguage)
			}
			if p.Bibliography != tc.wantBib {
				t.Errorf("Bibliography = %q, want %q", p.Bibliography, tc.wantBib)
			}
		})
	}
}

// wantErr is one expected error of Load. Col 0 means "any column > 0".
type wantErr struct {
	line int
	col  int
	code string
	// mention must appear in the message (for example the missing path).
	mention string
}

// TestLoadErrors: invalid projects give positioned, coded errors in pgm.yml,
// in a deterministic order.
func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want []wantErr
	}{
		{
			name: "missing content file, block list",
			dir:  "missing-content",
			want: []wantErr{{line: 4, code: CodeMissingFile, mention: "chapters/02.md"}},
		},
		{
			name: "missing content file, flow list",
			dir:  "missing-content-flow",
			want: []wantErr{{line: 3, code: CodeMissingFile, mention: "chapters/missing.md"}},
		},
		{
			name: "two missing content files follow content order",
			dir:  "missing-two",
			want: []wantErr{
				{line: 5, code: CodeMissingFile, mention: "z-missing.md"},
				{line: 5, code: CodeMissingFile, mention: "a-missing.md"},
			},
		},
		{
			name: "missing bibliography file",
			dir:  "missing-bibliography",
			want: []wantErr{{line: 5, code: CodeMissingFile, mention: "nosuch.bib"}},
		},
		{
			name: "unknown template",
			dir:  "unknown-template",
			want: []wantErr{{line: 3, code: config.CodeValue, mention: "nosuch"}},
		},
		{
			name: "unknown key in pgm.yml",
			dir:  "pgm-unknown-key",
			want: []wantErr{{line: 1, col: 1, code: config.CodeUnknownKey, mention: "titel"}},
		},
		{
			// Doc 01 error policy: an unknown template must not hide the
			// missing content and bibliography files.
			name: "unknown template with missing files",
			dir:  "template-and-missing",
			want: []wantErr{
				{line: 3, code: config.CodeValue, mention: "nosuch"},
				{line: 4, code: CodeMissingFile, mention: "gone.md"},
				{line: 7, code: CodeMissingFile, mention: "nosuch.bib"},
			},
		},
		{
			// Doc 01 error policy: a strict-decode error in pgm.yml must not
			// hide the missing content files.
			name: "unknown key with missing content file",
			dir:  "key-and-missing",
			want: []wantErr{
				{line: 1, col: 1, code: config.CodeUnknownKey, mention: "titel"},
				{line: 4, code: CodeMissingFile, mention: "gone.md"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(fixture(tc.dir))
			list := errorList(t, err)
			if len(list) != len(tc.want) {
				t.Fatalf("got %d errors, want %d:\n%v", len(list), len(tc.want), list)
			}
			for i, w := range tc.want {
				e := list[i]
				if filepath.Base(e.File) != ConfigFile {
					t.Errorf("error %d: File = %q, want a path to %s", i, e.File, ConfigFile)
				}
				if e.Code != w.code {
					t.Errorf("error %d: Code = %q, want %q", i, e.Code, w.code)
				}
				if e.Line != w.line {
					t.Errorf("error %d: Line = %d, want %d", i, e.Line, w.line)
				}
				if w.col > 0 && e.Col != w.col {
					t.Errorf("error %d: Col = %d, want %d", i, e.Col, w.col)
				}
				if e.Col <= 0 {
					t.Errorf("error %d: Col = %d, want a 1-based column", i, e.Col)
				}
				if !strings.Contains(e.Message, w.mention) {
					t.Errorf("error %d: Message %q does not mention %q", i, e.Message, w.mention)
				}
				if strings.Contains(e.Hint, "\n") || strings.Contains(e.Message, "\n") {
					t.Errorf("error %d: message and hint must be one line: %q / %q", i, e.Message, e.Hint)
				}
			}
		})
	}
}

// TestLoadMissingContentAtContentLine covers the acceptance item "Missing
// content file is reported with the line of `content:` in pgm.yml". The
// missing entry is on a later line than `content:` in the block list, so
// this distinguishes the key line from the item line.
func TestLoadMissingContentAtContentLine(t *testing.T) {
	tests := []struct {
		dir         string
		contentLine int
		missing     string
	}{
		{dir: "missing-content", contentLine: 4, missing: "chapters/02.md"},
		{dir: "missing-content-flow", contentLine: 3, missing: "chapters/missing.md"},
	}
	for _, tc := range tests {
		t.Run(tc.dir, func(t *testing.T) {
			_, err := Load(fixture(tc.dir))
			list := errorList(t, err)
			var found bool
			for _, e := range list {
				if e.Code != CodeMissingFile || !strings.Contains(e.Message, tc.missing) {
					continue
				}
				found = true
				if e.Line != tc.contentLine {
					t.Errorf("missing %s reported at line %d, want line %d of content:", tc.missing, e.Line, tc.contentLine)
				}
			}
			if !found {
				t.Fatalf("no %s error mentions %q:\n%v", CodeMissingFile, tc.missing, list)
			}
		})
	}
}

// TestLoadNoConfig: a directory without pgm.yml is a user error with a
// stable code, not a panic or a bare OS error.
func TestLoadNoConfig(t *testing.T) {
	tests := []string{"no-config", "does-not-exist"}
	for _, dir := range tests {
		t.Run(dir, func(t *testing.T) {
			_, err := Load(fixture(dir))
			list := errorList(t, err)
			if len(list) != 1 {
				t.Fatalf("got %d errors, want 1:\n%v", len(list), list)
			}
			if list[0].Code != CodeNoConfig {
				t.Errorf("Code = %q, want %q", list[0].Code, CodeNoConfig)
			}
			if filepath.Base(list[0].File) != ConfigFile {
				t.Errorf("File = %q, want a path to %s", list[0].File, ConfigFile)
			}
		})
	}
}

// TestLoadDeterministic: the same project gives the same errors in the same
// order (INV-CLI-2 at the package level).
func TestLoadDeterministic(t *testing.T) {
	tests := []string{"missing-two", "missing-content", "pgm-unknown-key", "article"}
	for _, dir := range tests {
		t.Run(dir, func(t *testing.T) {
			_, err1 := Load(fixture(dir))
			for i := 0; i < 10; i++ {
				_, err2 := Load(fixture(dir))
				if (err1 == nil) != (err2 == nil) {
					t.Fatalf("run %d: error presence differs: %v vs %v", i+2, err1, err2)
				}
				if err1 != nil && err1.Error() != err2.Error() {
					t.Fatalf("run %d: errors differ\nfirst:\n%v\nnow:\n%v", i+2, err1, err2)
				}
			}
		})
	}
}

// TestErrorCodes: project codes follow E-<AREA>-<NAME> (doc 13).
func TestErrorCodes(t *testing.T) {
	tests := []struct {
		name, code, want string
	}{
		{"CodeMissingFile", CodeMissingFile, "E-PRJ-MISSING-FILE"},
		{"CodeRead", CodeRead, "E-PRJ-READ"},
		{"CodeNoConfig", CodeNoConfig, "E-PRJ-NO-CONFIG"},
		{"CodeImageOutside", CodeImageOutside, "E-PRJ-IMAGE-OUTSIDE"},
		{"CodeTemplateConfig", CodeTemplateConfig, "E-PRJ-TEMPLATE-CONFIG"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.code != tc.want {
				t.Errorf("%s = %q, want %q", tc.name, tc.code, tc.want)
			}
		})
	}
	if ConfigFile != "pgm.yml" {
		t.Errorf("ConfigFile = %q, want %q", ConfigFile, "pgm.yml")
	}
}
