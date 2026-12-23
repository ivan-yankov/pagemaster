package typst

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// samplesDir holds real Typst output saved by backlog 001; doc 08 names it as
// the parser test input.
var samplesDir = filepath.Join("..", "..", "spike", "001-environment", "errors")

// readSample returns the Typst output in a saved sample. The recording script
// added a first line "$ command" and a last line "[exit N]".
func readSample(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(samplesDir, name))
	if err != nil {
		t.Fatal(err)
	}
	command, body, _ := strings.Cut(string(b), "\n")
	end := strings.LastIndex(body, "[exit ")
	if !strings.HasPrefix(command, "$ ") || end < 0 {
		t.Fatalf("%s: unexpected sample layout", name)
	}
	return body[:end]
}

// Expected columns are one more than in the samples: Typst counts from 0,
// pgm from 1 (doc 08, Diagnostics).
func TestParseDiagnosticsSamples(t *testing.T) {
	tests := []struct {
		sample string
		want   []Diagnostic
	}{
		{"err-syntax.human.txt", []Diagnostic{{
			Severity: SeverityError,
			Position: Position{"errors/src/err-syntax.typ", 4, 6},
			Message:  "unclosed delimiter",
		}}},
		{"err-unknown-var.human.txt", []Diagnostic{{
			Severity: SeverityError,
			Position: Position{"errors/src/err-unknown-var.typ", 4, 8},
			Message:  "unknown variable: pm-undefined-style",
			Hints:    []string{"if you meant to use subtraction, try adding spaces around the minus signs: `pm - undefined - style`"},
		}}},
		{"err-multi.human.txt", []Diagnostic{{
			Severity: SeverityError,
			Position: Position{"errors/src/err-multi.typ", 2, 10},
			Message:  "unknown variable: undefined-one",
			Hints:    []string{"if you meant to use subtraction, try adding spaces around the minus sign: `undefined - one`"},
		}}},
		{"err-missing-file.human.txt", []Diagnostic{{
			Severity: SeverityError,
			Position: Position{"errors/src/err-missing-file.typ", 4, 10},
			Message:  "file not found (searched at <spike-dir>/errors/src/sub/does-not-exist.typ)",
		}}},
		{"err-outside-root.human.txt", []Diagnostic{{
			Severity: SeverityError,
			Position: Position{"errors/src/err-outside-root.typ", 2, 7},
			Message:  "path `\"../../../run.sh\"` would escape the project root",
			Hints: []string{
				"cannot access files outside of the project sandbox",
				"you can adjust the project root with the `--root` argument",
			},
		}}},
		{"err-nested.human.txt", []Diagnostic{{
			Severity: SeverityError,
			Position: Position{"errors/src/sub/inner.typ", 2, 37},
			Message:  "expected length, found string",
			Trace: []Position{
				{"errors/src/sub/inner.typ", 3, 2},
				{"errors/src/err-nested.typ", 2, 2},
			},
		}}},
		{"err-no-span.human.txt", []Diagnostic{{
			Severity: SeverityError,
			Message:  "PDF/UA-1 error: missing document title",
			Hints:    []string{"set the title with `set document(title: [...])`"},
		}}},
		{"warn-unknown-font.human.txt", []Diagnostic{
			{
				Severity: SeverityWarning,
				Position: Position{"font-path.typ", 10, 13},
				Message:  "unknown font family: pgmnosuchfont",
			},
			{
				Severity: SeverityWarning,
				Position: Position{"font-path.typ", 12, 13},
				Message:  "unknown font family: pgmnosuchfont",
			},
		}},
	}
	covered := map[string]bool{}
	for _, tc := range tests {
		covered[tc.sample] = true
		t.Run(tc.sample, func(t *testing.T) {
			checkDiagnostics(t, ParseDiagnostics(readSample(t, tc.sample)), tc.want)
		})
	}

	files, err := filepath.Glob(filepath.Join(samplesDir, "*.human.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !covered[filepath.Base(f)] {
			t.Errorf("sample %s has no test case", filepath.Base(f))
		}
	}
}

// checkDiagnostics compares field by field; nil and empty lists are equal.
func checkDiagnostics(t *testing.T, got, want []Diagnostic) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d diagnostics, want %d\ngot: %+v", len(got), len(want), got)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Severity != w.Severity {
			t.Errorf("diagnostic %d severity = %q, want %q", i, g.Severity, w.Severity)
		}
		if g.Position != w.Position {
			t.Errorf("diagnostic %d position = %+v, want %+v", i, g.Position, w.Position)
		}
		if g.Message != w.Message {
			t.Errorf("diagnostic %d message = %q, want %q", i, g.Message, w.Message)
		}
		if !slices.Equal(g.Hints, w.Hints) {
			t.Errorf("diagnostic %d hints = %q, want %q", i, g.Hints, w.Hints)
		}
		if !slices.Equal(g.Trace, w.Trace) {
			t.Errorf("diagnostic %d trace = %+v, want %+v", i, g.Trace, w.Trace)
		}
	}
}
