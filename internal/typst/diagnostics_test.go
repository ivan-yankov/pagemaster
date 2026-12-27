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
		{"err-multiline.human.txt", []Diagnostic{{
			Severity: SeverityError,
			Position: Position{"errors/src/err-multiline.typ", 3, 2},
			Message:  "panicked with: first error: second warning: third = hint: fourth last",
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

// A message can continue on more lines (doc 08, Diagnostics). Every case also
// runs with CRLF line ends.
func TestParseDiagnosticsMultiLine(t *testing.T) {
	one := func(d Diagnostic) []Diagnostic {
		d.Severity = SeverityError
		return []Diagnostic{d}
	}
	const location = "  ┌─ a.typ:3:1\n  │\n3 │ #f()\n  │  ^^^\n"
	at := Position{"a.typ", 3, 2}
	tests := []struct {
		name, stderr string
		want         []Diagnostic
	}{
		// Lines that look like a header or a hint.
		{"continuation like an error", "error: a\nerror: b\n" + location + "\n", one(Diagnostic{Message: "a error: b", Position: at})},
		{"continuation like a warning", "error: a\nwarning: b\n" + location + "\n", one(Diagnostic{Message: "a warning: b", Position: at})},
		{"continuation like a hint", "error: a\n= hint: b\n" + location + "\n", one(Diagnostic{Message: "a = hint: b", Position: at})},
		{"unindented and real hint", "error: a\n= hint: b\n  = hint: c\n\n",
			one(Diagnostic{Message: "a = hint: b", Hints: []string{"c"}})},

		// What ends a message.
		{"then a location", "error: a\nb\nc\n" + location + "\n", one(Diagnostic{Message: "a b c", Position: at})},
		{"then a location with a hint", "error: a\nb\n" + location + "  = hint: h\n\n",
			one(Diagnostic{Message: "a b", Position: at, Hints: []string{"h"}})},
		{"then a hint without a location", "error: a\nb\n  = hint: h\n\n", one(Diagnostic{Message: "a b", Hints: []string{"h"}})},
		{"then a trace frame", "error: a\nb\n  while calling `f` at a.typ:3:1\n    f()\n\n",
			one(Diagnostic{Message: "a b", Trace: []Position{at}})},
		{"then a blank line", "error: a\nb\n\nc\n", one(Diagnostic{Message: "a b"})},
		{"then the end of the output", "error: a\nb\n", one(Diagnostic{Message: "a b"})},
		{"then the end of the output without a line end", "error: a\nb", one(Diagnostic{Message: "a b"})},

		// Hints do not continue, and a header needs a blank line before it.
		{"lines after a hint", "error: a\n  = hint: h\nb\nerror: c\n\n", one(Diagnostic{Message: "a", Hints: []string{"h"}})},

		{"text before the first header", "some text\nerror: a\nerror: b\n", one(Diagnostic{Message: "a error: b"})},
		{"two diagnostics", "warning: a\nb\n" + location + "\nerror: c\nd\n  = hint: h\n\n", []Diagnostic{
			{Severity: SeverityWarning, Message: "a b", Position: at},
			{Severity: SeverityError, Message: "c d", Hints: []string{"h"}},
		}},
		{"two diagnostics without a location", "warning: a\n\nerror: b\n\n", []Diagnostic{
			{Severity: SeverityWarning, Message: "a"},
			{Severity: SeverityError, Message: "b"},
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkDiagnostics(t, ParseDiagnostics(tc.stderr), tc.want)
		})
		t.Run(tc.name+"/CRLF", func(t *testing.T) {
			checkDiagnostics(t, ParseDiagnostics(strings.ReplaceAll(tc.stderr, "\n", "\r\n")), tc.want)
		})
	}
}

// The code line after a trace frame is document text, so it is no frame, also
// when it looks like one.
func TestParseDiagnosticsTraceCodeLine(t *testing.T) {
	const stderr = "error: some problem\n  ┌─ b.typ:1:4\n\n" +
		"  while calling `f` at b.typ:2:1\n    while x at a.typ:1:2\n\n"
	checkDiagnostics(t, ParseDiagnostics(stderr), []Diagnostic{{
		Severity: SeverityError,
		Position: Position{"b.typ", 1, 5},
		Message:  "some problem",
		Trace:    []Position{{"b.typ", 2, 2}},
	}})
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
