package typst

import (
	"regexp"
	"strconv"
	"strings"
)

// Severity of a Typst diagnostic.
type Severity string

// Severities, as written by Typst.
const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Position is a place in a generated file. Line and Col are 1-based, Col
// counts code points. Typst prints 0-based columns; ParseDiagnostics has
// already added 1, so callers must not add it again. The zero value means
// Typst gave no location.
type Position struct {
	File string
	Line int
	Col  int
}

// Diagnostic is one Typst message. Trace lists the call and include frames,
// innermost first.
type Diagnostic struct {
	Severity Severity
	Position Position
	Message  string
	Hints    []string
	Trace    []Position
}

// The line forms of the human format (doc 08, Diagnostics).
var (
	headerLine   = regexp.MustCompile(`^(error|warning): (.*)$`)
	locationLine = regexp.MustCompile(`^\s*┌─ (.+):(\d+):(\d+)$`)
	hintLine     = regexp.MustCompile(`^\s*= hint: (.*)$`)
	traceLine    = regexp.MustCompile(`^\s*while .* at (.+):(\d+):(\d+)$`)
)

// traceCodeIndent starts the code line below a trace frame; the frame itself
// is indented less.
const traceCodeIndent = "    "

// ParseDiagnostics parses the human diagnostic format of Typst (doc 08).
// Lines of no known form, such as source excerpts, are skipped.
func ParseDiagnostics(stderr string) []Diagnostic {
	var diags []Diagnostic
	lines := strings.Split(stderr, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSuffix(lines[i], "\r")
		if m := headerLine.FindStringSubmatch(line); m != nil {
			diags = append(diags, Diagnostic{Severity: Severity(m[1]), Message: m[2]})
			continue
		}
		if len(diags) == 0 {
			continue
		}
		d := &diags[len(diags)-1]
		if m := locationLine.FindStringSubmatch(line); m != nil {
			d.Position = position(m)
		} else if m := hintLine.FindStringSubmatch(line); m != nil {
			d.Hints = append(d.Hints, m[1])
		} else if m := traceLine.FindStringSubmatch(line); m != nil {
			d.Trace = append(d.Trace, position(m))
			// The code line is document text and could look like a frame.
			if i+1 < len(lines) && strings.HasPrefix(lines[i+1], traceCodeIndent) {
				i++
			}
		}
	}
	return diags
}

// position converts a match of file, line and 0-based column. The groups are
// digits only, so Atoi cannot fail on them for any real file size.
func position(m []string) Position {
	line, _ := strconv.Atoi(m[2])
	col, _ := strconv.Atoi(m[3])
	return Position{File: m[1], Line: line, Col: col + 1}
}
