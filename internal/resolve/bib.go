package resolve

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// BibEntry is one entry of a .bib file.
type BibEntry struct {
	Key string
	// Pos is the position of the `@`.
	Pos ir.Pos
	// Parents are the keys named by crossref, then those of xdata in list
	// order, also keys that are not in the file. It is nil if there are none.
	Parents []string
}

// BibEntries returns the entries of a .bib file in source order. Only the
// keys and the parent fields crossref and xdata are read; other fields are
// skipped without checking them. Comments, values and escapes are read as in
// the pinned Typst, which differs from classic BibTeX, so that both see the
// same entries. An entry without a key is left out, and an entry that is not
// closed runs to the end of the file: Typst reports malformed files. A leading
// byte order mark is ignored.
func BibEntries(src []byte, file string) []BibEntry {
	s := &bibScanner{src: string(bytes.TrimPrefix(src, []byte("\xEF\xBB\xBF")))}
	var out []BibEntry
	line, lineStart, counted := 1, 0, 0
	for {
		at := strings.IndexAny(s.src[s.off:], "@%")
		if at < 0 {
			return out
		}
		at += s.off
		if s.src[at] == '%' {
			s.off = at
			s.skipPast('\n')
			continue
		}
		s.off = at + 1
		kind := strings.ToLower(s.word())
		s.space()
		if kind == "" || s.off == len(s.src) || s.src[s.off] != '{' && s.src[s.off] != '(' {
			continue // an `@` in the text between entries
		}
		closing := byte('}')
		if s.src[s.off] == '(' {
			closing = ')'
		}
		s.off++
		key := ""
		switch kind {
		case "comment":
			// Free text: nothing nests and no character is special.
			s.skipPast(closing)
			continue
		case "string", "preamble":
		default:
			key = s.key(closing)
		}
		parents := s.fields(closing)
		if key == "" {
			continue
		}
		before := s.src[counted:at]
		if i := strings.LastIndexByte(before, '\n'); i >= 0 {
			line += strings.Count(before, "\n")
			lineStart = counted + i + 1
		}
		counted = at
		out = append(out, BibEntry{Key: key, Pos: ir.Pos{File: file, Line: line, Col: at - lineStart + 1}, Parents: parents})
	}
}

// bibScanner reads BibTeX source from left to right.
type bibScanner struct {
	src string
	off int
}

func (s *bibScanner) space() {
	s.takeWhile(unicode.IsSpace)
}

// word reads an entry type and the whitespace before it.
func (s *bibScanner) word() string {
	s.space()
	return s.takeWhile(unicode.IsLetter)
}

// key reads the entry key. It is empty if the text up to the first comma or
// the end of the entry is not one word, as in `@book{title = {A}}`. A `%` in
// the key is part of it.
func (s *bibScanner) key(closing byte) string {
	s.space()
	key := s.takeWhile(func(r rune) bool {
		return !unicode.IsSpace(r) && !strings.ContainsRune(`,={}"`, r) && r != rune(closing)
	})
	s.space()
	if s.off < len(s.src) && (s.src[s.off] == ',' || s.src[s.off] == closing) {
		return key
	}
	return ""
}

// fields moves behind the closing delimiter of an entry and returns the keys
// of its parents. A delimiter inside a value or a `%` comment does not count.
func (s *bibScanner) fields(closing byte) []string {
	var crossref, xdata []string
	var field []byte // the current field, with `{` in place of each value
	var value string // its last value, with the delimiters
	for s.off < len(s.src) {
		c := s.src[s.off]
		switch c {
		case '%':
			s.skipPast('\n')
			field = append(field, ' ')
			continue
		case '{', '"':
			start := s.off
			s.skipValue()
			value = s.src[start:s.off]
			field = append(field, '{')
			continue
		}
		s.off++
		if c != ',' && c != closing {
			field = append(field, c)
			continue
		}
		// The last repeated field wins, also if its value is not plain.
		name, form, _ := strings.Cut(string(field), "=")
		plain := strings.TrimSpace(form) == "{"
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "crossref":
			crossref = nil
			if plain && len(value) > 2 {
				crossref = []string{value[1 : len(value)-1]}
			}
		case "xdata":
			xdata = nil
			if plain {
				xdata = splitKeys(value[1 : len(value)-1])
			}
		}
		field = field[:0]
		if c == closing {
			return append(crossref, xdata...)
		}
	}
	return append(crossref, xdata...)
}

// splitKeys splits an xdata value at the commas and leaves out empty items.
// White space around a comma is ignored, but at the start or end of the value
// it is part of the key, as in Typst.
func splitKeys(value string) []string {
	var keys []string
	items := strings.Split(value, ",")
	for i, key := range items {
		if i > 0 {
			key = strings.TrimLeftFunc(key, unicode.IsSpace)
		}
		if i < len(items)-1 {
			key = strings.TrimRightFunc(key, unicode.IsSpace)
		}
		if key != "" {
			keys = append(keys, key)
		}
	}
	return keys
}

// skipValue moves behind the braced or quoted value that starts here. A
// backslash escapes the next character and `%` is an ordinary character.
// Braces nest in a braced value only: a quoted value ends at the next quote
// mark, also after an open brace.
func (s *bibScanner) skipValue() {
	braced := s.src[s.off] == '{'
	s.off++
	for depth := 1; s.off < len(s.src); {
		c := s.src[s.off]
		s.off++
		switch {
		case c == '\\':
			// Skipping one byte is enough: no byte of a longer character
			// looks like a delimiter.
			if s.off < len(s.src) {
				s.off++
			}
		case braced && c == '{':
			depth++
		case braced && c == '}', !braced && c == '"':
			depth--
			if depth == 0 {
				return
			}
		}
	}
}

// skipPast moves behind the next c, or to the end of the source.
func (s *bibScanner) skipPast(c byte) {
	if i := strings.IndexByte(s.src[s.off:], c); i >= 0 {
		s.off += i + 1
	} else {
		s.off = len(s.src)
	}
}

func (s *bibScanner) takeWhile(ok func(rune) bool) string {
	start := s.off
	for s.off < len(s.src) {
		r, size := utf8.DecodeRuneInString(s.src[s.off:])
		if !ok(r) {
			break
		}
		s.off += size
	}
	return s.src[start:s.off]
}
