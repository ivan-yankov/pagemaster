// Package numbering formats heading, element and list numbers from config
// patterns and models the counters behind them (doc 05). It is pure logic:
// Typst draws the final numbers (D-09), and this package predicts them.
package numbering

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// MaxLevel is the deepest heading level: the last one a pattern can name
// ({h6}) and the largest number of heading patterns (INV-NUM-13).
const MaxLevel = 6

// ownCounter is the part.counter value of {n}; 1..MaxLevel are {h1}..{h6}.
const ownCounter = MaxLevel + 1

// Pattern is a parsed number pattern. The zero value formats to "".
type Pattern struct {
	parts []part
}

// part is a literal (counter 0) or a token.
type part struct {
	literal string
	counter int
	style   style
}

// Values are the counter values a pattern is formatted with.
type Values struct {
	H [MaxLevel]int // H[k-1] is the counter of heading level k
	N int           // the element's own counter
}

// PatternError reports a syntax error in a pattern. Col is the 1-based
// position in Pattern, counted in characters.
type PatternError struct {
	Pattern string
	Col     int
	Message string
}

// Error formats the message with the pattern and the position inside it.
func (e *PatternError) Error() string {
	return fmt.Sprintf("numbering pattern %q, character %d: %s", e.Pattern, e.Col, e.Message)
}

// Parse parses a pattern (doc 05, "Pattern language"). A non-nil error is a
// *PatternError for the first problem in the pattern.
func Parse(pattern string) (Pattern, error) {
	return parse(pattern, true)
}

// ParseListItem parses a pattern of an ordered list, where {n} is the only
// token (doc 05, "Pattern language"). Errors are those of Parse.
func ParseListItem(pattern string) (Pattern, error) {
	return parse(pattern, false)
}

// parse implements Parse; without headings, {h1}..{h6} are errors too.
func parse(pattern string, headings bool) (Pattern, error) {
	want := "n"
	if headings {
		want = "h1 to h6 or n"
	}
	fail := func(at int, format string, args ...any) (Pattern, error) {
		return Pattern{}, &PatternError{
			Pattern: pattern,
			Col:     utf8.RuneCountInString(pattern[:at]) + 1,
			Message: fmt.Sprintf(format, args...),
		}
	}
	var p Pattern
	for pos := 0; pos < len(pattern); {
		n := strings.IndexAny(pattern[pos:], "{}")
		if n < 0 {
			n = len(pattern) - pos
		}
		if n > 0 {
			p.parts = append(p.parts, part{literal: pattern[pos : pos+n]})
			pos += n
			continue
		}
		if pattern[pos] == '}' {
			return fail(pos, `"}" without a matching "{"`)
		}
		body := pattern[pos+1:]
		end := strings.IndexAny(body, "{}")
		if end < 0 || body[end] == '{' {
			return fail(pos, `"{" is not closed`)
		}
		name, styleName, hasStyle := strings.Cut(body[:end], ":")
		counter, ok := parseCounter(name)
		if !ok {
			return fail(pos, "unknown token %q: want %s", name, want)
		}
		if counter != ownCounter && !headings {
			return fail(pos, "token %q is not allowed here: want %s", name, want)
		}
		st := styleArabic
		if hasStyle {
			if st, ok = parseStyle(styleName); !ok {
				return fail(pos, "unknown number style %q: want arabic, roman, roman_lower, alpha or alpha_upper", styleName)
			}
		}
		p.parts = append(p.parts, part{counter: counter, style: st})
		pos += 1 + end + 1
	}
	return p, nil
}

// parseCounter returns the part.counter value of a token name.
func parseCounter(name string) (int, bool) {
	if name == "n" {
		return ownCounter, true
	}
	if len(name) == 2 && name[0] == 'h' && name[1] >= '1' && name[1] <= '0'+MaxLevel {
		return int(name[1] - '0'), true
	}
	return 0, false
}

// Format returns the displayed number for the counter values v.
func (p Pattern) Format(v Values) string {
	var b strings.Builder
	for _, t := range p.parts {
		switch t.counter {
		case 0:
			b.WriteString(t.literal)
		case ownCounter:
			b.WriteString(t.style.format(v.N))
		default:
			b.WriteString(t.style.format(v.H[t.counter-1]))
		}
	}
	return b.String()
}

// Part is one piece of a pattern: a token, or literal text when Token is "".
type Part struct {
	Literal string
	Token   string // name as written in the pattern: h1 to h6, or n
	Style   string // number style of the token, e.g. arabic
}

// Parts returns the pieces of p in order, for the emitter (doc 08, INV-BE-4).
func (p Pattern) Parts() []Part {
	var out []Part
	for _, t := range p.parts {
		switch t.counter {
		case 0:
			out = append(out, Part{Literal: t.literal})
		case ownCounter:
			out = append(out, Part{Token: "n", Style: string(t.style)})
		default:
			out = append(out, Part{Token: fmt.Sprintf("h%d", t.counter), Style: string(t.style)})
		}
	}
	return out
}

// HasOwnCounter reports whether p has an {n} token.
func (p Pattern) HasOwnCounter() bool {
	_, ok := p.ownStyle()
	return ok
}

// ownStyle returns the style of the first {n} token.
func (p Pattern) ownStyle() (style, bool) {
	for _, t := range p.parts {
		if t.counter == ownCounter {
			return t.style, true
		}
	}
	return "", false
}

// withH1Style returns a copy of p whose {h1} tokens have style s.
func (p Pattern) withH1Style(s style) Pattern {
	parts := append([]part(nil), p.parts...)
	for i := range parts {
		if parts[i].counter == 1 {
			parts[i].style = s
		}
	}
	return Pattern{parts: parts}
}
