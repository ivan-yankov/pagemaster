package i18n

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// langPos is the position of the language key that the tests pass to Load.
var langPos = config.Position{File: "some/dir/pgm.yml", Line: 7, Col: 3}

// labelKeys are the keys of the locale file sketch in doc 10, "Locale files".
var labelKeys = []string{
	"names.chapter", "names.section", "names.appendix", "names.figure", "names.table",
	"names.scheme", "names.equation", "names.contents",
	"names.list_of_figures", "names.list_of_tables", "names.bibliography",
	"names.abstract", "names.keywords",
}

// overrideFixture is a project locales/bg.yml that changes names.figure only.
var overrideFixture = filepath.Join("..", "..", "testdata", "i18n", "bg.yml")

func mustLoad(t *testing.T, lang, override string) *Locale {
	t.Helper()
	l, err := Load(lang, langPos, override)
	if err != nil {
		t.Fatalf("Load(%q, %q): %v", lang, override, err)
	}
	if l == nil {
		t.Fatalf("Load(%q, %q) returned nil locale", lang, override)
	}
	return l
}

// Acceptance: "Locale lookup returns bg and en labels".
// bg values are the ones in doc 10; en values are only checked where the
// English word is unambiguous, the rest must be present and non-empty.
func TestLocaleLabels(t *testing.T) {
	want := map[string]map[string]string{
		"bg": {
			"names.chapter":         "Глава",
			"names.section":         "Раздел",
			"names.appendix":        "Приложение",
			"names.figure":          "Фигура",
			"names.table":           "Таблица",
			"names.scheme":          "Схема",
			"names.equation":        "Формула",
			"names.contents":        "Съдържание",
			"names.list_of_figures": "Списък на фигурите",
			"names.list_of_tables":  "Списък на таблиците",
			"names.bibliography":    "Литература",
			"names.abstract":        "Резюме",
			"names.keywords":        "Ключови думи",
		},
		"en": {
			"names.chapter": "Chapter",
			"names.section": "Section",
			"names.figure":  "Figure",
			"names.table":   "Table",
		},
	}
	for _, lang := range []string{"bg", "en"} {
		l := mustLoad(t, lang, "")
		for _, key := range labelKeys {
			t.Run(lang+"/"+key, func(t *testing.T) {
				got, err := l.Label(key)
				if err != nil {
					t.Fatalf("Label(%q): %v", key, err)
				}
				if strings.TrimSpace(got) == "" {
					t.Fatalf("Label(%q) is empty", key)
				}
				if w, ok := want[lang][key]; ok && got != w {
					t.Errorf("Label(%q) = %q, want %q", key, got, w)
				}
			})
		}
	}
}

// Acceptance: "a project locale overrides a key". Keys the project file does
// not set keep the embedded value.
func TestLocaleProjectOverride(t *testing.T) {
	l := mustLoad(t, "bg", overrideFixture)
	tests := []struct {
		key, want string
	}{
		{"names.figure", "Фиг."},   // overridden by the project
		{"names.table", "Таблица"}, // embedded value kept
		{"names.chapter", "Глава"}, // embedded value kept
	}
	for _, tc := range tests {
		t.Run(tc.key, func(t *testing.T) {
			got, err := l.Label(tc.key)
			if err != nil {
				t.Fatalf("Label(%q): %v", tc.key, err)
			}
			if got != tc.want {
				t.Errorf("Label(%q) = %q, want %q", tc.key, got, tc.want)
			}
		})
	}

	// The override must not leak into a locale loaded without it.
	plain := mustLoad(t, "bg", "")
	if got, _ := plain.Label("names.figure"); got != "Фигура" {
		t.Errorf("bg without override: names.figure = %q, want %q", got, "Фигура")
	}
}

// INV-I18N-1: labels come only from locale keys; a missing key is an error
// that names the key. Acceptance: "a missing key gives an error naming the key".
func TestINV_I18N_1(t *testing.T) {
	tests := []struct {
		name, lang, override, key string
	}{
		{"bg unknown label", "bg", "", "names.no_such_label"},
		{"en unknown label", "en", "", "names.no_such_label"},
		{"unknown section", "bg", "", "no_such_section.figure"},
		{"bg with project override", "bg", overrideFixture, "names.no_such_label"},
		{"empty key", "en", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := mustLoad(t, tc.lang, tc.override)
			got, err := l.Label(tc.key)
			if err == nil {
				t.Fatalf("Label(%q) = %q, want an error", tc.key, got)
			}
			if !strings.Contains(err.Error(), tc.key) {
				t.Errorf("error %q does not name the key %q", err, tc.key)
			}
			if got != "" {
				t.Errorf("Label(%q) returned %q with the error, want empty", tc.key, got)
			}
		})
	}
}

// INV-CFG-1 applied to a project locales/<lang>.yml (doc 04, "Files"): keys
// not present in the embedded locale of that language are E-CFG-UNKNOWN-KEY
// errors that name the key, with a "did you mean" hint where one is close.
func TestLocaleOverrideUnknownKey(t *testing.T) {
	fixture := func(name string) string {
		return filepath.Join("..", "..", "testdata", "i18n", name)
	}
	tests := []struct {
		name, lang, file, key, hint string
	}{
		{"nested typo bg", "bg", "unknown_nested.yml", "names.figur", "names.figure"},
		{"nested typo en", "en", "unknown_nested.yml", "names.figur", "names.figure"},
		{"top-level unknown", "bg", "unknown_top.yml", "foo", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l, err := Load(tc.lang, langPos, fixture(tc.file))
			if err == nil {
				t.Fatalf("Load(%q, %q) = %v, want an E-CFG-UNKNOWN-KEY error", tc.lang, tc.file, l)
			}
			msg := err.Error()
			for _, want := range []string{"E-CFG-UNKNOWN-KEY", tc.key, tc.hint} {
				if want != "" && !strings.Contains(msg, want) {
					t.Errorf("error %q does not contain %q", msg, want)
				}
			}
		})
	}
}
