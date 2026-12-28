package scaffold

import (
	"reflect"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

const contentKey = "content"

// lineBreak matches the line breaks that the YAML parser counts.
var lineBreak = regexp.MustCompile("\r\n|[\n\r\u0085\u2028\u2029]")

// insertEntry returns the text old of pgm.yml with one more line, for entry at
// the index place of content (doc 11, Editing pgm.yml). name is the path of the
// file for errors.
func insertEntry(name string, old []byte, place int, entry string) ([]byte, error) {
	shapeError := func(line int, message string) error {
		return addError(name, line, CodeAddContent, message, `write content as a block list, one "- path" per line`)
	}
	doc, cerr := config.ParseSingleDocument(name, old)
	if cerr != nil {
		return nil, config.Errors{cerr}
	}
	key, list := findContent(doc)
	if key == nil {
		return nil, shapeError(0, "the key content is missing")
	}
	if list.Kind != yaml.SequenceNode || list.Style&yaml.FlowStyle != 0 || len(list.Content) == 0 || place > len(list.Content) {
		return nil, shapeError(key.Line, "content is not a block list with at least one item")
	}

	neighbour := list.Content[max(place-1, 0)]
	lines := splitLines(string(old))
	i := neighbour.Line - 1
	if i >= len(lines) || !isOneLineItem(lines[i], neighbour) {
		return nil, shapeError(neighbour.Line, "the item of content next to the new one is not on one line")
	}
	line := lines[i]
	end := lineBreak.FindString(line)
	inserted := line[:strings.Index(line, "-")] + "- " + entry
	switch {
	case end != "":
		inserted += end
	case place == 0:
		inserted += previousBreak(lines[:i])
	default:
		inserted = previousBreak(lines[:i]) + inserted
	}
	if place > 0 {
		i++
	}
	text := []byte(strings.Join(slices.Insert(lines, i, inserted), ""))
	if !onlyAdds(name, old, text, place, entry) {
		return nil, shapeError(key.Line, "content cannot be edited safely")
	}
	return text, nil
}

// findContent returns the nodes of the key content and of its value, or nil.
func findContent(doc *yaml.Node) (key, value *yaml.Node) {
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, nil
	}
	pairs := doc.Content[0].Content
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i].Value == contentKey {
			return pairs[i], pairs[i+1]
		}
	}
	return nil, nil
}

// splitLines splits s after every line break.
func splitLines(s string) []string {
	var lines []string
	start := 0
	for _, m := range lineBreak.FindAllStringIndex(s, -1) {
		lines = append(lines, s[start:m[1]])
		start = m[1]
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

// previousBreak returns the break of the last line of lines, for a neighbour
// that has none.
func previousBreak(lines []string) string {
	if len(lines) == 0 {
		return "\n"
	}
	return lineBreak.FindString(lines[len(lines)-1])
}

// isOneLineItem reports whether line has the whole list item with the value
// item. The parser gives no end position, so the line is parsed alone: a part of
// a longer value is an error or another value.
func isOneLineItem(line string, item *yaml.Node) bool {
	marker := strings.TrimLeft(line, " ")
	if !strings.HasPrefix(marker, "- ") && !strings.HasPrefix(marker, "-\t") {
		return false
	}
	if item.Kind == yaml.AliasNode { // always one word, unknown in the line alone
		return true
	}
	doc, err := config.ParseSingleDocument("", []byte(line))
	if err != nil || len(doc.Content) == 0 {
		return false
	}
	list := doc.Content[0]
	return list.Kind == yaml.SequenceNode && len(list.Content) == 1 &&
		list.Content[0].Kind == yaml.ScalarNode && list.Content[0].Value == item.Value
}

// onlyAdds reports whether the only difference between the values of two texts of
// pgm.yml is entry at the index place of content.
func onlyAdds(name string, old, text []byte, place int, entry string) bool {
	before, after := decodeKeys(name, old), decodeKeys(name, text)
	list, ok := before[contentKey].([]any)
	if !ok || place > len(list) {
		return false
	}
	before[contentKey] = slices.Insert(slices.Clone(list), place, any(entry))
	return reflect.DeepEqual(before, after)
}

// decodeKeys returns the values of pgm.yml with all aliases replaced, or nil.
func decodeKeys(name string, text []byte) map[string]any {
	doc, cerr := config.ParseSingleDocument(name, text)
	if cerr != nil {
		return nil
	}
	var keys map[string]any
	if err := doc.Decode(&keys); err != nil {
		return nil
	}
	return keys
}
