package config

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// TextPart is one piece of a text with tokens in braces, such as a reference
// format or a header text: a token, or literal text when Token is "".
type TextPart struct {
	Literal string
	Token   string // the name without braces, e.g. "number" or "page"
}

// tokenProblem is the first problem of a text with tokens.
type tokenProblem struct {
	char int // 1-based, in characters
	msg  string
}

// String formats p to follow the quoted text in a message.
func (p *tokenProblem) String() string {
	return fmt.Sprintf(", character %d: %s", p.char, p.msg)
}

// splitTokens splits text into its parts in order. Only the known names are
// allowed in braces, and a literal brace cannot be written. noun is the word for
// a token in messages.
func splitTokens(text, noun string, known ...string) ([]TextPart, *tokenProblem) {
	fail := func(pos int, msg string) ([]TextPart, *tokenProblem) {
		return nil, &tokenProblem{char: utf8.RuneCountInString(text[:pos]) + 1, msg: msg}
	}
	var parts []TextPart
	for pos := 0; pos < len(text); {
		n := strings.IndexAny(text[pos:], "{}")
		if n < 0 {
			n = len(text) - pos
		}
		if n > 0 {
			parts = append(parts, TextPart{Literal: text[pos : pos+n]})
			pos += n
			continue
		}
		if text[pos] == '}' {
			return fail(pos, `"}" without a matching "{"`)
		}
		body := text[pos+1:]
		end := strings.IndexAny(body, "{}")
		if end < 0 || body[end] == '{' {
			return fail(pos, `"{" is not closed`)
		}
		token := body[:end]
		if !slices.Contains(known, token) {
			last := len(known) - 1
			return fail(pos, fmt.Sprintf("unknown %s %q: want %s or %s", noun, token,
				strings.Join(known[:last], ", "), known[last]))
		}
		parts = append(parts, TextPart{Token: token})
		pos += 1 + end + 1
	}
	return parts, nil
}
