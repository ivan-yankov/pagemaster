package config

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// The functions below hold the rules of the reference formats, `refs` (doc 05).
// Like those in numbering.go they return errors without a position; the loader
// adds it.

const refFormatHint = "use the tokens {name} and {number}, without a number style; {number} is required"

// RefFormat is a parsed reference format: its parts in order.
type RefFormat []RefPart

// RefPart is one piece of a reference format: a token, or literal text when
// Token is "".
type RefPart struct {
	Literal string
	Token   string // "name", the locale word, or "number", the displayed number
}

// HasName reports whether f prints the locale word.
func (f RefFormat) HasName() bool { return f.has("name") }

func (f RefFormat) has(token string) bool {
	for _, p := range f {
		if p.Token == token {
			return true
		}
	}
	return false
}

// RefKind returns the key of `refs` for a label kind such as "sec". It is ""
// for a kind that has no reference format.
func RefKind(labelKind string) string {
	switch labelKind {
	case "sec":
		return "heading"
	case "app":
		return "appendix"
	case "eq":
		return "equation"
	case "fig":
		return "figure"
	case "tbl":
		return "table"
	case "sch":
		return "scheme"
	}
	return ""
}

// entries returns the formats of r by their key.
func (r *Refs) entries() map[string]*string {
	return map[string]*string{
		"heading": r.Heading, "appendix": r.Appendix, "equation": r.Equation,
		"figure": r.Figure, "table": r.Table, "scheme": r.Scheme,
	}
}

// checkRefFormat checks the string v at key. Keys outside `refs` accept every
// string.
func checkRefFormat(key, v string) *Error {
	if !strings.HasPrefix(key, "refs.") {
		return nil
	}
	_, err := parseRefFormat(key, v)
	return err
}

// parseRefFormat parses the format at key. The error is for the first problem.
func parseRefFormat(key, format string) (RefFormat, *Error) {
	fail := func(msg string) (RefFormat, *Error) {
		return nil, &Error{File: mergedLayoutFile, Code: CodePattern,
			Message: fmt.Sprintf("%s: reference format %q%s", key, format, msg), Hint: refFormatHint}
	}
	failAt := func(pos int, msg string) (RefFormat, *Error) {
		return fail(fmt.Sprintf(", character %d: %s", utf8.RuneCountInString(format[:pos])+1, msg))
	}
	var f RefFormat
	for pos := 0; pos < len(format); {
		n := strings.IndexAny(format[pos:], "{}")
		if n < 0 {
			n = len(format) - pos
		}
		if n > 0 {
			f = append(f, RefPart{Literal: format[pos : pos+n]})
			pos += n
			continue
		}
		if format[pos] == '}' {
			return failAt(pos, `"}" without a matching "{"`)
		}
		body := format[pos+1:]
		end := strings.IndexAny(body, "{}")
		if end < 0 || body[end] == '{' {
			return failAt(pos, `"{" is not closed`)
		}
		token := body[:end]
		if token != "name" && token != "number" {
			return failAt(pos, fmt.Sprintf("unknown token %q: want name or number", token))
		}
		f = append(f, RefPart{Token: token})
		pos += 1 + end + 1
	}
	if !f.has("number") {
		return fail(" has no {number} token")
	}
	return f, nil
}

// resolveRefs sets Refs of r from its merged layout and returns every error
// found. The base template sets all formats, so none is nil after the merge.
func resolveRefs(r *Resolved) Errors {
	var errs Errors
	r.Refs = map[string]RefFormat{}
	entries := r.Layout.Refs.entries()
	for _, kind := range []string{"heading", "appendix", "equation", "figure", "table", "scheme"} {
		f, err := parseRefFormat("refs."+kind, *entries[kind])
		if err != nil {
			errs = append(errs, err)
			continue
		}
		r.Refs[kind] = f
	}
	return errs
}
