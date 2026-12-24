package config

import (
	"fmt"
	"sort"
	"strings"
)

// Config error codes (doc 04, "Config error codes").
const (
	CodeUnknownKey   = "E-CFG-UNKNOWN-KEY"
	CodeDuplicateKey = "E-CFG-DUPLICATE-KEY"
	CodeType         = "E-CFG-TYPE"
	CodeUnit         = "E-CFG-UNIT"
	CodeColor        = "E-CFG-COLOR"
	CodeValue        = "E-CFG-VALUE"
	CodePattern      = "E-CFG-PATTERN"
	CodeParent       = "E-CFG-PARENT"
	CodeValign       = "E-CFG-VALIGN"
	CodeBox          = "E-CFG-BOX"
	CodeNegative     = "E-CFG-NEGATIVE"
	CodeSyntax       = "E-CFG-SYNTAX"
	CodeRead         = "E-CFG-READ"
)

// Error is one positioned config error. Line and Col are 1-based; they are 0
// when unknown (for example, the file cannot be read) and are then left out
// of the formatted message.
type Error struct {
	File    string
	Line    int
	Col     int
	Code    string
	Message string
	Hint    string
}

// Error formats the error as "file:line:col: CODE: message (hint: ...)".
func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString(e.File)
	if e.Line > 0 {
		fmt.Fprintf(&b, ":%d", e.Line)
		if e.Col > 0 {
			fmt.Fprintf(&b, ":%d", e.Col)
		}
	}
	fmt.Fprintf(&b, ": %s: %s", e.Code, e.Message)
	if e.Hint != "" {
		fmt.Fprintf(&b, " (hint: %s)", e.Hint)
	}
	return b.String()
}

// Errors is the collected list of errors of one or more config files.
// Loaders return it sorted by position so all problems are reported together.
type Errors []*Error

// Error lists every error, one per line.
func (l Errors) Error() string {
	parts := make([]string, len(l))
	for i, e := range l {
		parts[i] = e.Error()
	}
	return strings.Join(parts, "\n")
}

// sorted returns a copy of l ordered by file, line and column.
func (l Errors) sorted() Errors {
	out := append(Errors(nil), l...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Col < b.Col
	})
	return out
}
