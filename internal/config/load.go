package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"

	"go.yaml.in/yaml/v3"
)

// LoadPGM reads and strictly decodes a pgm.yml file. Unset keys stay nil.
// A non-nil error is always Errors.
func LoadPGM(path string) (*PGM, error) {
	return load[PGM](path)
}

// LoadLayout reads and strictly decodes a layout.yml file. Unset keys stay
// nil. A non-nil error is always Errors.
func LoadLayout(path string) (*Layout, error) {
	return load[Layout](path)
}

// LoadStyles reads and strictly decodes a styles.yml file. Unset keys stay
// nil. A non-nil error is always Errors.
func LoadStyles(path string) (*Styles, error) {
	return load[Styles](path)
}

// load reads path and decodes it into a new T, collecting every error of the
// file instead of stopping at the first one (doc 01, error policy).
func load[T any](path string) (*T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, Errors{{
			File: path, Code: CodeRead,
			Message: fmt.Sprintf("cannot read config file: %v", err),
			Hint:    "check that the file exists and is readable",
		}}
	}
	return decodeBytes[T](path, data)
}

// decodeBytes strictly decodes data, read from path, into a new T. path is
// used only in positions; embedded files pass their path under builtInDir.
func decodeBytes[T any](path string, data []byte) (*T, error) {
	doc, cerr := ParseSingleDocument(path, data)
	if cerr != nil {
		return nil, Errors{cerr}
	}
	out := new(T)
	d := &decoder{file: path}
	root := documentRoot(doc)
	if root != nil {
		d.decode(root, reflect.ValueOf(out).Elem(), "")
	}
	if len(d.errs) > 0 {
		return nil, d.errs.sorted()
	}
	if root != nil {
		switch f := any(out).(type) {
		case *Styles:
			f.positions = stylePositions(path, root)
		case *Layout:
			f.stylePositions = headerStylePositions(path, root)
			f.pagePositions = pageKeyPositions(path, root)
		}
	}
	return out, nil
}

// ParseSingleDocument parses data, read from path, into a node tree and rejects
// a second YAML document: a config file holds exactly one. An empty file yields
// an empty node. A leading "---" before the only document is allowed. Errors are
// E-CFG-SYNTAX. Locale files use it too (doc 10, "Locale error codes").
func ParseSingleDocument(path string, data []byte) (*yaml.Node, *Error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return &yaml.Node{}, nil
		}
		return nil, syntaxError(path, err)
	}
	var next yaml.Node
	err := dec.Decode(&next)
	switch {
	case errors.Is(err, io.EOF):
		return &doc, nil
	case err != nil:
		return nil, syntaxError(path, err)
	}
	// The document node of an explicit document starts at its "---" marker.
	return nil, &Error{
		File: path, Line: next.Line, Code: CodeSyntax,
		Message: "only one YAML document is allowed",
		Hint:    `remove the second "---" and merge its keys into the first document`,
	}
}

// documentRoot returns the top-level node, or nil for an empty file.
func documentRoot(doc *yaml.Node) *yaml.Node {
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return nil
	}
	return doc.Content[0]
}

// syntaxError converts a YAML parser error for the file path to
// E-CFG-SYNTAX. The parser reports only a line, so the column stays 0
// (unknown).
func syntaxError(path string, err error) *Error {
	msg := err.Error()
	e := &Error{
		File: path, Code: CodeSyntax,
		Hint: "fix the YAML syntax near this line (indentation, colons, quotes)",
	}
	var line int
	if n, _ := fmt.Sscanf(msg, "yaml: line %d:", &line); n == 1 {
		e.Line = line
		// The position is in Line; drop the parser's "yaml: line N: " prefix
		// so the formatted error does not show the line twice.
		msg = strings.TrimPrefix(msg, fmt.Sprintf("yaml: line %d:", line))
	} else {
		msg = strings.TrimPrefix(msg, "yaml:")
	}
	e.Message = strings.TrimSpace(msg)
	return e
}
