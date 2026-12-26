package config

import (
	"strings"
	"testing"
)

// Tests for task 030, configuration part: bibliography_style (doc 04, pgm.yml
// defaults; D-57). The default and the merge are in defaults_test.go. The path rules of
// a value that ends in .csl are tested in internal/project.

// The value is kept as written, a name and a path alike; null counts as not set.
func TestBibliographyStyleValue(t *testing.T) {
	for _, tc := range []struct {
		name, yaml     string
		loaded, wanted any
	}{
		{"built-in name", "bibliography_style: ieee", "ieee", "ieee"},
		// Go has no list of the names (D-57).
		{"unknown name", `bibliography_style: "No Such #style"`, "No Such #style", "No Such #style"},
		{"relative path", "bibliography_style: ../styles/own.csl", "../styles/own.csl", "../styles/own.csl"},
		{"absolute path", "bibliography_style: /styles/own.csl", "/styles/own.csl", "/styles/own.csl"},
		{"null", "bibliography_style: ~", nil, "iso-690-numeric"},
		// The default is the same for every language.
		{"not set, Bulgarian", "language: bg", nil, "iso-690-numeric"},
		{"not set, English", "language: en\nbibliography: refs.bib", nil, "iso-690-numeric"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := LoadPGM(writePGM(t, tc.yaml+"\n"))
			if err != nil {
				t.Fatalf("LoadPGM: %v", err)
			}
			if got := val(p.BibliographyStyle); got != tc.loaded {
				t.Errorf("loaded: %#v, want %#v", got, tc.loaded)
			}
			if got := val(mustResolve(t, Layer{}, Layer{PGM: p}).PGM.BibliographyStyle); got != tc.wanted {
				t.Errorf("resolved: %#v, want %#v", got, tc.wanted)
			}
		})
	}
}

// A value that is not a string is E-CFG-TYPE at the value.
func TestBibliographyStyleType(t *testing.T) {
	for _, value := range []string{"690", "true", "[ieee]", "{ name: ieee }"} {
		t.Run(value, func(t *testing.T) {
			path := writePGM(t, "language: en\nbibliography_style: "+value+"\n")
			list := errorList(t, loadAny(t, "pgm", path))
			if len(list) != 1 {
				t.Fatalf("got %d errors, want 1:\n%v", len(list), list)
			}
			wantAt(t, list[0], path, 2, 21, "E-CFG-TYPE")
			if !strings.Contains(list[0].Message, "bibliography_style") {
				t.Errorf("message %q does not name the key", list[0].Message)
			}
		})
	}
}

// TestINV_CFG_1_BibliographyStyleKey covers INV-CFG-1 for the key.
func TestINV_CFG_1_BibliographyStyleKey(t *testing.T) {
	path := writePGM(t, "bibliography_stlye: ieee\n")
	list := errorList(t, loadAny(t, "pgm", path))
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1:\n%v", len(list), list)
	}
	wantAt(t, list[0], path, 1, 1, "E-CFG-UNKNOWN-KEY")
	if !strings.Contains(list[0].Hint, `did you mean "bibliography_style"`) {
		t.Errorf("hint = %q, want did-you-mean bibliography_style", list[0].Hint)
	}
}
