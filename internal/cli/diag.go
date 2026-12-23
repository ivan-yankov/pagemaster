package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Severity of a diagnostic.
type Severity int

// Severities. Warnings never stop a build (doc 01, error policy).
const (
	SeverityError Severity = iota
	SeverityWarning
)

// String returns the word used in messages.
func (s Severity) String() string {
	if s == SeverityWarning {
		return "warning"
	}
	return "error"
}

// noFile stands in for the file in a message that belongs to no file (doc 09,
// "Error format").
const noFile = "pgm"

// Diagnostic is one user-facing message in the standard format of doc 09.
// Line and Col are 1-based; 0 means unknown and is left out.
type Diagnostic struct {
	File     string
	Line     int
	Col      int
	Severity Severity
	Code     string
	Message  string
	Hint     string
}

// String formats d as "file:line:col: error CODE: text (hint: ...)". The
// result is always one line (INV-CLI-3): line breaks inside the message or
// hint are folded into spaces.
func (d Diagnostic) String() string {
	var b strings.Builder
	b.WriteString(d.File)
	if d.Line > 0 {
		fmt.Fprintf(&b, ":%d", d.Line)
		if d.Col > 0 {
			fmt.Fprintf(&b, ":%d", d.Col)
		}
	}
	fmt.Fprintf(&b, ": %s %s: %s", d.Severity, d.Code, oneLine(d.Message))
	if h := oneLine(d.Hint); h != "" {
		fmt.Fprintf(&b, " (hint: %s)", h)
	}
	return b.String()
}

// oneLine joins the non-empty lines of s with single spaces.
func oneLine(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	lines := strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == '\r' })
	parts := lines[:0]
	for _, l := range lines {
		if t := strings.TrimSpace(l); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " ")
}

// DiagnosticsFromConfig converts collected config errors into error
// diagnostics, keeping their order.
func DiagnosticsFromConfig(errs config.Errors) []Diagnostic {
	out := make([]Diagnostic, 0, len(errs))
	for _, e := range errs {
		if e == nil {
			continue
		}
		out = append(out, Diagnostic{
			File: e.File, Line: e.Line, Col: e.Col, Severity: SeverityError,
			Code: e.Code, Message: e.Message, Hint: e.Hint,
		})
	}
	return out
}

// SortDiagnostics orders ds by file, line and column. Diagnostics at the same
// position keep their order, so output is deterministic (INV-CLI-2).
func SortDiagnostics(ds []Diagnostic) {
	sort.SliceStable(ds, func(i, j int) bool {
		a, b := ds[i], ds[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Col < b.Col
	})
}

// printDiagnostics prints ds in the given order. It returns ExitUser when one
// of them is an error.
func printDiagnostics(e env, ds []Diagnostic) int {
	code := ExitOK
	for _, d := range ds {
		fmt.Fprintln(e.stderr, d.String())
		if d.Severity == SeverityError {
			code = ExitUser
		}
	}
	return code
}
