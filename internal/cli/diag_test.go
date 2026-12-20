package cli

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// TestDiagnosticString: the standard message format of doc 09,
// "file:line:col: error CODE: text", with the hint on the same line.
func TestDiagnosticString(t *testing.T) {
	tests := []struct {
		name string
		d    Diagnostic
		want string
	}{
		{
			name: "error with position and hint",
			d: Diagnostic{File: "styles.yml", Line: 12, Col: 3, Severity: SeverityError,
				Code: "E-CFG-NEGATIVE", Message: "spacing.after_same must be >= 0", Hint: "use 0pt or more"},
			want: "styles.yml:12:3: error E-CFG-NEGATIVE: spacing.after_same must be >= 0 (hint: use 0pt or more)",
		},
		{
			name: "error without hint",
			d: Diagnostic{File: "chapters/02.md", Line: 41, Col: 7, Severity: SeverityError,
				Code: "E-REF-UNKNOWN", Message: `unknown label "eq:energy2"`},
			want: `chapters/02.md:41:7: error E-REF-UNKNOWN: unknown label "eq:energy2"`,
		},
		{
			name: "warning",
			d: Diagnostic{File: "a.md", Line: 1, Col: 1, Severity: SeverityWarning,
				Code: "W-SRC-EXAMPLE", Message: "text"},
			want: "a.md:1:1: warning W-SRC-EXAMPLE: text",
		},
		{
			name: "unknown column is left out",
			d: Diagnostic{File: "pgm.yml", Line: 4, Severity: SeverityError,
				Code: "E-CFG-SYNTAX", Message: "bad"},
			want: "pgm.yml:4: error E-CFG-SYNTAX: bad",
		},
		{
			name: "unknown position is left out",
			d: Diagnostic{File: "pgm.yml", Severity: SeverityError,
				Code: "E-PRJ-NO-CONFIG", Message: "no pgm.yml"},
			want: "pgm.yml: error E-PRJ-NO-CONFIG: no pgm.yml",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.d.String(); got != tc.want {
				t.Errorf("String() =\n  %q\nwant\n  %q", got, tc.want)
			}
		})
	}
}

// TestDiagnosticFromConfig: config errors keep file, position, code,
// message and hint, and become errors.
func TestDiagnosticFromConfig(t *testing.T) {
	errs := config.Errors{
		{File: "styles.yml", Line: 3, Col: 28, Code: config.CodeNegative, Message: "m1", Hint: "h1"},
		{File: "pgm.yml", Line: 1, Col: 1, Code: config.CodeUnknownKey, Message: "m2"},
	}
	want := []Diagnostic{
		{File: "styles.yml", Line: 3, Col: 28, Severity: SeverityError, Code: config.CodeNegative, Message: "m1", Hint: "h1"},
		{File: "pgm.yml", Line: 1, Col: 1, Severity: SeverityError, Code: config.CodeUnknownKey, Message: "m2"},
	}
	got := DiagnosticsFromConfig(errs)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DiagnosticsFromConfig =\n%#v\nwant\n%#v", got, want)
	}
}

// TestSortDiagnostics: order is by file, then line, then column; entries at
// the same position keep their input order (INV-CLI-2).
func TestSortDiagnostics(t *testing.T) {
	d := func(file string, line, col int, msg string) Diagnostic {
		return Diagnostic{File: file, Line: line, Col: col, Severity: SeverityError, Code: "E-X-Y", Message: msg}
	}
	tests := []struct {
		name string
		in   []Diagnostic
		want []Diagnostic
	}{
		{
			name: "file, line, column",
			in:   []Diagnostic{d("styles.yml", 1, 1, "s"), d("pgm.yml", 9, 1, "p9"), d("pgm.yml", 2, 5, "p2c5"), d("layout.yml", 4, 1, "l"), d("pgm.yml", 2, 1, "p2c1")},
			want: []Diagnostic{d("layout.yml", 4, 1, "l"), d("pgm.yml", 2, 1, "p2c1"), d("pgm.yml", 2, 5, "p2c5"), d("pgm.yml", 9, 1, "p9"), d("styles.yml", 1, 1, "s")},
		},
		{
			name: "same position keeps input order",
			in:   []Diagnostic{d("pgm.yml", 5, 1, "z-missing.md"), d("pgm.yml", 5, 1, "a-missing.md")},
			want: []Diagnostic{d("pgm.yml", 5, 1, "z-missing.md"), d("pgm.yml", 5, 1, "a-missing.md")},
		},
		{
			name: "empty",
			in:   []Diagnostic{},
			want: []Diagnostic{},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := append([]Diagnostic{}, tc.in...)
			SortDiagnostics(got)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("SortDiagnostics =\n%v\nwant\n%v", got, tc.want)
			}
		})
	}
}

// TestDiagnosticOneLine is the unit part of INV-CLI-3: whatever the message and
// hint contain, a formatted diagnostic is exactly one line.
func TestDiagnosticOneLine(t *testing.T) {
	tests := []struct {
		name          string
		message, hint string
		mustContain   []string
	}{
		{"multi-line hint", "msg", "first line\nsecond line", []string{"first line", "second line"}},
		{"CRLF hint", "msg", "first\r\nsecond", []string{"first", "second"}},
		{"multi-line message", "one\ntwo", "fix it", []string{"one", "two", "fix it"}},
		{"trailing newline", "msg\n", "hint\n", []string{"msg", "hint"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := Diagnostic{File: "pgm.yml", Line: 1, Col: 1, Severity: SeverityError,
				Code: "E-CFG-VALUE", Message: tc.message, Hint: tc.hint}.String()
			if strings.ContainsAny(s, "\r\n") {
				t.Errorf("String() spans more than one line: %q", s)
			}
			for _, c := range tc.mustContain {
				if !strings.Contains(s, c) {
					t.Errorf("String() = %q, lost %q", s, c)
				}
			}
		})
	}
}
