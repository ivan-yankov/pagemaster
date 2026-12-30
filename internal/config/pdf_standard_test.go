package config

import (
	"strings"
	"testing"
)

// Tests for task 038, configuration part: output.pdf_standard (R-OUT-2; doc 04,
// Config validation checklist).

const pdfStandardKeyDoc04 = "output.pdf_standard"

// pdfStandardsDoc04 are the allowed values other than null.
var pdfStandardsDoc04 = []string{"a-2b", "a-2u", "a-3b", "a-3u", "a-4"}

// Acceptance: each allowed value is accepted and kept as written; null is unset.
func TestPDFStandardAllowed(t *testing.T) {
	want := map[string]any{"null": nil, "~": nil, `"a-2b"`: "a-2b"}
	for _, value := range pdfStandardsDoc04 {
		want[value] = value
	}
	for value, want := range want {
		t.Run(value, func(t *testing.T) {
			p, err := LoadPGM(writePGM(t, "output: { pdf_standard: "+value+" }\n"))
			if err != nil {
				t.Fatalf("LoadPGM: %v", err)
			}
			got := mustResolve(t, Layer{}, Layer{PGM: p}).PGM.Output.PDFStandard
			if val(got) != want {
				t.Errorf("%s = %#v, want %#v", pdfStandardKeyDoc04, val(got), want)
			}
		})
	}
}

// Acceptance: any other value is E-CFG-VALUE, and a wrong type E-CFG-TYPE, both
// at the start of the value.
func TestPDFStandardRejected(t *testing.T) {
	for code, values := range map[string][]string{
		CodeValue: {
			"a-1a", "a-2a", "a-3a", "ua-1", // future work (FW-10)
			"a-1b", "a-4f", "a-4e", `"1.7"`, `"2.0"`, // known to Typst, but not allowed
			"a-2b,a-3b", `"a-2b,ua-1"`, // Typst accepts lists
			"A-2B", "a2b", "pdf/a-2b", `"a-2b "`, `" a-2b"`, "none", `"null"`, `""`,
		},
		CodeType: {"1.7", "2", "true", "[a-2b]", "{ a: 1 }"},
	} {
		for _, value := range values {
			t.Run(value, func(t *testing.T) {
				path := writePGM(t, "language: en\noutput:\n  file: x.pdf\n  pdf_standard: "+value+"\n")
				_, err := LoadPGM(path)
				list := errorList(t, err)
				if len(list) != 1 {
					t.Fatalf("got %d errors, want 1:\n%v", len(list), err)
				}
				e := list[0]
				wantAt(t, e, path, 4, 17, code)
				wantMentions(t, e, pdfStandardKeyDoc04)
				if code != CodeValue {
					return
				}
				wantMentions(t, e, strings.Trim(value, `"`))
				for _, allowed := range append([]string{"null"}, pdfStandardsDoc04...) {
					if !strings.Contains(e.Hint, allowed) {
						t.Errorf("hint = %q does not list %q", e.Hint, allowed)
					}
				}
			})
		}
	}

	t.Run("reported with the other errors", func(t *testing.T) {
		path := writePGM(t, "titel: x\noutput: { pdf_standard: a-1a, fil: x.pdf }\n")
		_, err := LoadPGM(path)
		list := errorList(t, err)
		if len(list) != 3 {
			t.Fatalf("got %d errors, want 3:\n%v", len(list), err)
		}
		wantAt(t, list[0], path, 1, 1, CodeUnknownKey)
		wantAt(t, list[1], path, 2, 25, CodeValue)
		wantAt(t, list[2], path, 2, 31, CodeUnknownKey)
	})
}
