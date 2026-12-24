package config

import (
	"fmt"

	"github.com/ivan-yankov/pagemaster/internal/numbering"
)

// The check and parse functions below hold the validation rules of the
// numbering keys (doc 05). The loader and Resolve both use them. They return
// errors without a position; the loader adds it. Keys are dotted paths from
// the root of layout.yml; no key path of pgm.yml or styles.yml equals one.

// mergedLayoutFile names the file in errors of layers built in Go.
const mergedLayoutFile = "layout.yml"

// Keys with rules of their own.
const (
	keyLevels   = "numbering.heading.levels"
	keyAppendix = "numbering.appendix.pattern"
	keyOrdered  = "numbering.list.ordered"
	keyBullets  = "numbering.list.bullets"
)

// elementKinds are the element kinds that have a pattern and a reset rule.
var elementKinds = []string{"equation", "figure", "table", "scheme"}

func elementPatternKey(kind string) string { return "numbering." + kind + ".pattern" }
func elementResetKey(kind string) string   { return "numbering." + kind + ".reset_on" }

func numberingError(code, msg, hint string) *Error {
	return &Error{File: mergedLayoutFile, Code: code, Message: msg, Hint: hint}
}

// checkNumberingString checks the string v at key. A key without a numbering
// rule accepts every string.
func checkNumberingString(key, v string) *Error {
	if key == keyAppendix {
		_, err := parseAppendixPattern(v)
		return err
	}
	for _, kind := range elementKinds {
		switch key {
		case elementPatternKey(kind):
			_, err := parsePattern(key, v)
			return err
		case elementResetKey(kind):
			_, err := parseReset(key, v)
			return err
		}
	}
	return nil
}

// checkNumberingCount checks the number of items of the list at key.
func checkNumberingCount(key string, n int) *Error {
	switch {
	case key == keyLevels && n > numbering.MaxLevel:
		return numberingError(CodeValue,
			fmt.Sprintf("%s: %d heading levels, at most %d are allowed", key, n, numbering.MaxLevel),
			"remove the levels after the sixth")
	case (key == keyOrdered || key == keyBullets) && n == 0:
		return numberingError(CodeValue, key+": the list is empty, at least one entry is required",
			"add an entry, or remove the key to keep the default")
	}
	return nil
}

// parseNumberingItem parses item i (from 0) of the list at key. Items that
// are not patterns, and those after the last allowed heading level (doc 04),
// are not checked and give the zero Pattern.
func parseNumberingItem(key string, i int, v string) (numbering.Pattern, *Error) {
	itemKey := fmt.Sprintf("%s[%d]", key, i)
	switch {
	case key == keyLevels && i < numbering.MaxLevel:
		return parsePattern(itemKey, v)
	case key == keyOrdered:
		p, err := numbering.ParseListItem(v)
		if err != nil {
			return p, numberingError(CodePattern, fmt.Sprintf("%s: %v", itemKey, err),
				"use only the token {n}, with an optional number style, e.g. {n:roman}")
		}
		return p, nil
	}
	return numbering.Pattern{}, nil
}

func parsePattern(key, v string) (numbering.Pattern, *Error) {
	p, err := numbering.Parse(v)
	if err != nil {
		return p, numberingError(CodePattern, fmt.Sprintf("%s: %v", key, err),
			"use the tokens {h1} to {h6} and {n}, with an optional number style, e.g. {n:roman}")
	}
	return p, nil
}

func parseAppendixPattern(v string) (numbering.Pattern, *Error) {
	p, err := parsePattern(keyAppendix, v)
	if err == nil && !p.HasOwnCounter() {
		err = numberingError(CodePattern,
			fmt.Sprintf("%s: numbering pattern %q has no {n} token", keyAppendix, v),
			"add {n}, the number of the appendix, e.g. {n:alpha_upper}")
	}
	return p, err
}

func parseReset(key, v string) (numbering.Reset, *Error) {
	r := numbering.Reset(v)
	if !r.Valid() {
		return r, numberingError(CodeValue, fmt.Sprintf("%s: value %q is not allowed", key, v),
			fmt.Sprintf("use %s or %s", numbering.ResetH1, numbering.ResetNever))
	}
	return r, nil
}

// resolveNumbering sets Numbering and OrderedPatterns of r from its merged
// layout and returns every error found. The base template sets all keys used
// here (doc 05), so none is nil after the merge.
func resolveNumbering(r *Resolved) Errors {
	var errs Errors
	collect := func(e *Error) {
		if e != nil {
			errs = append(errs, e)
		}
	}
	list := func(key string, items []string) []numbering.Pattern {
		collect(checkNumberingCount(key, len(items)))
		out := make([]numbering.Pattern, len(items))
		for i, item := range items {
			var e *Error
			out[i], e = parseNumberingItem(key, i, item)
			collect(e)
		}
		return out
	}
	element := func(kind string, pattern, resetOn *string) numbering.Element {
		p, e := parsePattern(elementPatternKey(kind), *pattern)
		collect(e)
		reset, e := parseReset(elementResetKey(kind), *resetOn)
		collect(e)
		return numbering.Element{Pattern: p, ResetOn: reset}
	}

	n := r.Layout.Numbering
	r.Numbering.Headings = list(keyLevels, n.Heading.Levels)
	appendix, e := parseAppendixPattern(*n.Appendix.Pattern)
	collect(e)
	r.Numbering.Appendix = appendix
	r.Numbering.Elements = map[string]numbering.Element{
		"equation": element("equation", n.Equation.Pattern, n.Equation.ResetOn),
		"figure":   element("figure", n.Figure.Pattern, n.Figure.ResetOn),
		"table":    element("table", n.Table.Pattern, n.Table.ResetOn),
		"scheme":   element("scheme", n.Scheme.Pattern, n.Scheme.ResetOn),
	}
	r.OrderedPatterns = list(keyOrdered, n.List.Ordered)
	collect(checkNumberingCount(keyBullets, len(n.List.Bullets)))
	return errs
}
