package emit

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// checkWithReader compares the paragraphs of body.typ with want without Typst.
// It reads the escaped markup back with the lexer rules of Typst 0.15.1 and
// fails on anything that Typst would not print as it is.
func checkWithReader(t *testing.T, out *Output, want []string) {
	t.Helper()
	got, err := readParagraphs(generated(t, out, "body.typ"))
	if err != nil {
		t.Fatalf("paragraph %d %q: %v", len(got), at(want, len(got)), err)
	}
	if len(got) != len(want) {
		t.Fatalf("body.typ has %d paragraphs, want %d", len(got), len(want))
	}
	for i := range want {
		if g, w := normalise(got[i]), normalise(want[i]); g != w {
			t.Fatalf("paragraph %d:\n got %q\nwant %q", i, g, w)
		}
	}
}

func at(s []string, i int) string {
	if i < len(s) {
		return s[i]
	}
	return ""
}

// blockCall starts a call that draws a block of text.
var blockCall = regexp.MustCompile(`#pm-(p|heading|item)\(`)

// readParagraphs returns the text of every call `#pm-p(...)[text]`,
// `#pm-heading(...)[text]` and `#pm-item(...)[text]` (doc 08). Emphasis is given as in markedText.
func readParagraphs(body string) ([]string, error) {
	var out []string
	for {
		call := blockCall.FindStringIndex(body)
		if call == nil {
			return out, nil
		}
		body = body[call[1]:]
		n := argsEnd(body)
		if n < 0 || !strings.HasPrefix(body[n:], ")[") {
			return out, fmt.Errorf("the call is not of the form #pm-...(...)[...]")
		}
		body = body[n+2:]
		text, n, err := readMarkup(body)
		if err != nil {
			return out, err
		}
		out = append(out, text)
		body = body[n:]
	}
}

// argsEnd returns the index of the `)` that closes an argument list.
func argsEnd(s string) int {
	depth, inString := 0, false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case inString && c == '\\':
			i++
		case c == '"':
			inString = !inString
		case inString:
		case c == '(':
			depth++
		case c == ')' && depth == 0:
			return i
		case c == ')':
			depth--
		}
	}
	return -1
}

var (
	unicodeEscape = regexp.MustCompile(`^\\u\{([0-9a-fA-F]+)\}`)
	// blockMarker is what starts a heading, list or term item. Typst accepts
	// any Unicode white space after it.
	blockMarker = regexp.MustCompile(`^(=+|-|\+|/|[0-9]+\.)([\s\v\x{85}\p{Z}]|$)`)
	// inlineMarkup is markup anywhere in a line.
	inlineMarkup = regexp.MustCompile("^([*_`$#\\[~]|//|/\\*|\\.\\.\\.|--|-\\?|https?://|<[\\p{L}\\p{N}_]|@[\\p{L}\\p{N}_])")
	minusSign    = regexp.MustCompile(`^-\p{N}`)
	// blankLine ends a paragraph.
	blankLine = regexp.MustCompile("^(\r\n|[\n\r\v\f\u0085\u2028\u2029])[ \t]*[\n\r\v\f\u0085\u2028\u2029]")
)

// readMarkup reads text up to the `]` that ends the content block. n is the
// number of bytes read.
func readMarkup(s string) (text string, n int, err error) {
	var w styledWriter
	n, err = readStyled(&w, s, 0)
	if err != nil {
		return "", n, err
	}
	return w.String(), n, nil
}

// readStyled is readMarkup for text inside the emphasis st, which it writes
// to w.
func readStyled(w *styledWriter, s string, st emphasis) (n int, err error) {
	lineStart := true
	prev := ' '
	for n < len(s) {
		rest := s[n:]
		r := []rune(rest[:min(len(rest), 4)])[0]
		size := len(string(r))
		switch {
		case r == ']':
			return n, nil
		case r == '\\':
			if m := unicodeEscape.FindStringSubmatch(rest); m != nil {
				v, err := strconv.ParseUint(m[1], 16, 32)
				if err != nil {
					return n, err
				}
				r, size = rune(v), len(m[0])
			} else {
				next := []rune(rest[1:min(len(rest), 5)])
				if len(next) == 0 || unicode.IsSpace(next[0]) {
					return n, fmt.Errorf("a backslash makes a line break at %.20q", rest)
				}
				r, size = next[0], 1+len(string(next[0]))
			}
			w.write(r, st)
			lineStart = false
		case emphasisCall.MatchString(rest):
			if size, err = readEmphasis(w, rest, st); err != nil {
				return n, err
			}
			r = ')'
			lineStart = false
		case blankLine.MatchString(rest):
			return n, fmt.Errorf("paragraph break at %.20q", rest)
		case spaces.MatchString(string(r)):
			w.write(r, st)
			lineStart = lineStart || r != ' ' && r != '\t'
		case lineStart && blockMarker.MatchString(rest):
			return n, fmt.Errorf("unescaped block marker at %.20q", rest)
		case inlineMarkup.MatchString(rest),
			minusSign.MatchString(rest) && !unicode.IsLetter(prev) && !unicode.IsNumber(prev):
			return n, fmt.Errorf("unescaped markup at %.20q", rest)
		default:
			w.write(r, st)
			lineStart = false
		}
		prev = r
		n += size
	}
	return n, fmt.Errorf("the content block is not closed")
}

// The reader stands in for Typst, so it must reject what Typst interprets.
func TestReadMarkup(t *testing.T) {
	for _, s := range []string{
		"= x", "a\n- x", "a\u2028+ x", "1. x", "/ x: y", "=\u00a0x", "a\\\nb", "a // b", "/* a */",
		"#x", "#strong[x]", "#text(size: 1pt)[x]", "#text[x](y)", "#text[x][y]", "#text[x].y", "#(text[x])(y)", "$x$", "*x*", "_x_", "`x`", "a~b", "a\n \nb", "a\r\rb", "a -5", "a--b", "a...", "@x", "<x>", "http://x", "a[b]",
	} {
		if got, _, err := readMarkup(s + "]"); err == nil {
			t.Errorf("readMarkup(%q) = %q, want an error", s, got)
		}
	}
	const src = `\= \u{23}x\] a = b, 1.5 a-b & c / d < e @ f` + "\nж]"
	const want = "= #x] a = b, 1.5 a-b & c / d < e @ f\nж"
	if got, _, err := readMarkup(src); err != nil || got != want {
		t.Errorf("readMarkup = %q, %v; want %q", got, err, want)
	}
}
