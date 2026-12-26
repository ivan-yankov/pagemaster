package i18n

import "testing"

// Task 032: the title of {index} (doc 10, Locale files). A project can override it, so
// it is a known key.
func TestIndexLabel(t *testing.T) {
	for lang, want := range map[string]string{"bg": "Азбучен указател", "en": "Index"} {
		t.Run(lang, func(t *testing.T) {
			got, err := mustLoad(t, lang, "").Label("names.index")
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf(`Label("names.index") = %q, want %q`, got, want)
			}
		})
	}
}
