package i18n

import (
	"errors"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 043: codes and positions of locale errors (doc 10, "Locale
// error codes", D-39).

// oneError returns the single config error in err, given as *config.Error or
// as config.Errors.
func oneError(t *testing.T, err error) *config.Error {
	t.Helper()
	if err == nil {
		t.Fatal("got no error")
	}
	var one *config.Error
	if errors.As(err, &one) {
		return one
	}
	var list config.Errors
	if !errors.As(err, &list) {
		t.Fatalf("error is %T (%v), want a config error", err, err)
	}
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1:\n%v", len(list), err)
	}
	return list[0]
}

// wantError checks the code, the position and that the hint is one line.
func wantError(t *testing.T, e *config.Error, code, file string, line, col int) {
	t.Helper()
	if e.Code != code || e.File != file || e.Line != line || e.Col != col {
		t.Errorf("error at %s:%d:%d %s, want %s:%d:%d %s\n  %v",
			e.File, e.Line, e.Col, e.Code, file, line, col, code, e)
	}
	if strings.TrimSpace(e.Hint) == "" || strings.ContainsAny(e.Hint, "\r\n") {
		t.Errorf("hint = %q, want one line", e.Hint)
	}
}

// Acceptance: "An unknown language gives the doc's i18n code at the position
// the doc defines, with a one-line hint". The hint lists the available
// languages. An empty string is an unknown language too.
func TestUnknownLanguage(t *testing.T) {
	for _, tc := range []struct {
		name, lang, override string
	}{
		{"unknown", "xx", ""},
		{"unknown, with a project file", "xx", overrideFixture},
		{"empty", "", ""},
		{"path", "../locales/bg", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(tc.lang, langPos, tc.override)
			e := oneError(t, err)
			wantError(t, e, "E-I18N-LANG", langPos.File, langPos.Line, langPos.Col)
			if !strings.Contains(e.Message, tc.lang) {
				t.Errorf("message %q does not name the language %q", e.Message, tc.lang)
			}
			for _, lang := range []string{"bg", "en"} {
				if !regexp.MustCompile(`\b` + lang + `\b`).MatchString(e.Hint) {
					t.Errorf("hint %q does not list the language %q", e.Hint, lang)
				}
			}
		})
	}
}

// Acceptance: "A missing label key gives the doc's i18n code, names the key
// and the language, and has the position the doc defines": the locale file
// without a line, also when the project has an override file.
func TestMissingLabel(t *testing.T) {
	const key = "names.no_such_label"
	for _, tc := range []struct {
		name, lang, override string
	}{
		{"bg", "bg", ""},
		{"en", "en", ""},
		{"bg with project override", "bg", overrideFixture},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := mustLoad(t, tc.lang, tc.override).Label(key)
			e := oneError(t, err)
			wantError(t, e, "E-I18N-LABEL", "locales/"+tc.lang+".yml", 0, 0)
			if !strings.Contains(e.Message, key) || !regexp.MustCompile(`\b`+tc.lang+`\b`).MatchString(e.Message) {
				t.Errorf("message %q does not name the key %q and the language %q", e.Message, key, tc.lang)
			}
			hint := strings.ToLower(e.Hint)
			for _, want := range []string{"built-in locale", "incomplete", "bug"} {
				if !strings.Contains(hint, want) {
					t.Errorf("hint %q does not contain %q (doc 10)", e.Hint, want)
				}
			}
		})
	}
}

// Acceptance: "Invalid YAML in a project locales/<lang>.yml gives
// E-CFG-SYNTAX with the file and the line, using the same position parsing as
// config files". The config loader reads the same file for comparison.
func TestLocaleSyntaxError(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "i18n", "bad_syntax.yml")
	_, err := Load("bg", langPos, path)
	e := oneError(t, err)
	wantError(t, e, config.CodeSyntax, path, 3, 0)

	_, err = config.LoadStyles(path)
	if want := oneError(t, err); e.Line != want.Line || e.Message != want.Message {
		t.Errorf("locale error  %v\nconfig error %v\nwant the same line and message", e, want)
	}
}

// INV-CFG-1 (strict parsing) applied to locale files: a second YAML document
// is E-CFG-SYNTAX, whatever it contains. The config loader reads the same
// file for comparison, so both must give the same error.
func TestLocaleSecondDocument(t *testing.T) {
	for _, tc := range []struct {
		file string
		line int
	}{
		{"two_documents.yml", 4},
		{"two_documents_unknown_key.yml", 5},
		{"two_documents_bad_syntax.yml", 7},
	} {
		t.Run(tc.file, func(t *testing.T) {
			path := filepath.Join("..", "..", "testdata", "i18n", tc.file)
			_, err := config.LoadStyles(path)
			want := oneError(t, err)
			wantError(t, want, config.CodeSyntax, path, tc.line, 0)

			_, err = Load("bg", langPos, path)
			if e := oneError(t, err); *e != *want {
				t.Errorf("locale error  %v\nconfig error %v\nwant the same error", e, want)
			}
		})
	}
}

// A project locale file without keys is valid and changes nothing. A "---"
// before the only document is allowed, as in config files.
func TestLocaleSingleDocument(t *testing.T) {
	for _, tc := range []struct {
		file, figure string
	}{
		{"empty.yml", "Фигура"},
		{"comment_only.yml", "Фигура"},
		{"document_start.yml", "Фиг."},
	} {
		t.Run(tc.file, func(t *testing.T) {
			l := mustLoad(t, "bg", filepath.Join("..", "..", "testdata", "i18n", tc.file))
			got, err := l.Label("names.figure")
			if err != nil {
				t.Fatalf("Label: %v", err)
			}
			if got != tc.figure {
				t.Errorf("names.figure = %q, want %q", got, tc.figure)
			}
		})
	}
}
