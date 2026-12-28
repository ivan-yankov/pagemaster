package resolve

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// indexTerms numbers the index terms in document order and returns the entries of the
// index in their order (doc 06, Alphabetical index).
func indexTerms(doc *ir.Document, cfg *config.Resolved) (map[*ir.IndexTerm]int, []IndexEntry) {
	numbers := map[*ir.IndexTerm]int{}
	terms := map[string][]int{}
	ir.Walk(doc, func(n ir.Node) bool {
		if t, ok := n.(*ir.IndexTerm); ok {
			numbers[t] = len(numbers) + 1
			text := termText(t)
			terms[text] = append(terms[text], numbers[t])
		}
		return true
	})

	first, second := unicode.Latin, unicode.Cyrillic
	if l := cfg.PGM.Language; l != nil && *l == "bg" {
		first, second = second, first
	}
	type sortedEntry struct {
		IndexEntry
		key []indexRune
	}
	var sorted []sortedEntry
	for text, n := range terms {
		sorted = append(sorted, sortedEntry{IndexEntry{text, n}, indexKey(text, first, second)})
	}
	// The texts are different, so the order is complete and does not depend on the map.
	slices.SortFunc(sorted, func(a, b sortedEntry) int {
		return cmp.Or(slices.CompareFunc(a.key, b.key, indexRune.compare), cmp.Compare(a.Text, b.Text))
	})
	var entries []IndexEntry
	for _, e := range sorted {
		entries = append(entries, e.IndexEntry)
	}
	return numbers, entries
}

// termText returns the text of a term without emphasis, with single spaces and without
// white space at its ends. White space is that of the parser and hard line breaks: U+00A0
// is not.
func termText(t *ir.IndexTerm) string {
	var b strings.Builder
	ir.Walk(t, func(n ir.Node) bool {
		switch n := n.(type) {
		case *ir.Text:
			b.WriteString(n.Value)
		case *ir.LineBreak:
			b.WriteByte('\n')
		}
		return true
	})
	isSpace := func(r rune) bool { return strings.ContainsRune(" \t\r\n", r) }
	return strings.Join(strings.FieldsFunc(b.String(), isSpace), " ")
}

// indexRune is one character of a sort key: its group and the character to compare
// inside the group.
type indexRune struct {
	group int
	char  rune
}

func (a indexRune) compare(b indexRune) int {
	return cmp.Or(cmp.Compare(a.group, b.group), cmp.Compare(a.char, b.char))
}

// indexKey returns the sort key of an entry. Letters of the script first come before
// those of second, and both before all others.
func indexKey(text string, first, second *unicode.RangeTable) []indexRune {
	var key []indexRune
	for _, r := range text {
		r = unicode.ToLower(r)
		if r == 'ѝ' {
			r = 'и' // its code point is after я
		}
		group := 1
		switch {
		case r == ' ':
			group = 0
		case unicode.IsDigit(r):
			group = 2
		case !unicode.IsLetter(r):
		case unicode.Is(first, r):
			group = 3
		case unicode.Is(second, r):
			group = 4
		default:
			group = 5
		}
		key = append(key, indexRune{group, r})
	}
	return key
}

// checkIndex warns about every {index} when there are no entries.
func checkIndex(doc *ir.Document, entries []IndexEntry) config.Errors {
	if len(entries) > 0 {
		return nil
	}
	var warnings config.Errors
	ir.Walk(doc, func(n ir.Node) bool {
		if d, ok := n.(*ir.Directive); ok && d.Name == "index" {
			warnings = append(warnings, newError(d.Pos, CodeIndexEmpty,
				"{index} in a document without index terms",
				"mark terms as [term]{.idx}, or remove {index}"))
		}
		return true
	})
	return warnings
}
