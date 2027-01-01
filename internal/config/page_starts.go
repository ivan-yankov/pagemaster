package config

import (
	"fmt"
	"reflect"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/ivan-yankov/pagemaster/internal/numbering"
)

// pageStartLevels decodes the list of heading levels n at path, the only list of whole
// numbers in the schema. Every wrong item gives one error, at the item (doc 04,
// Config validation checklist).
func (d *decoder) pageStartLevels(n *yaml.Node, dst reflect.Value, path string) {
	if n.Kind != yaml.SequenceNode {
		d.add(n, CodeType, fmt.Sprintf("%s: expected a list of heading levels, got %s", path, describe(n)),
			"write a list, e.g. [1, 2]")
		return
	}
	levels := make([]int, 0, len(n.Content))
	for i, item := range n.Content {
		if item.Kind == yaml.AliasNode && item.Alias != nil {
			// The error belongs to this item, not to the one with the anchor.
			value := *item.Alias
			value.Line, value.Column = item.Line, item.Column
			item = &value
		}
		itemPath := fmt.Sprintf("%s[%d]", path, i)
		level, ok := d.headingLevel(item, itemPath)
		if !ok {
			continue
		}
		if slices.Contains(levels, level) {
			d.add(item, CodeValue, fmt.Sprintf("%s: level %d is already in the list", itemPath, level),
				"remove the repeated level")
			continue
		}
		levels = append(levels, level)
	}
	dst.Set(reflect.ValueOf(levels))
}

// headingLevel reads the heading level n and records an error for any other value.
func (d *decoder) headingLevel(n *yaml.Node, path string) (int, bool) {
	hint := fmt.Sprintf("use a whole number from 1 to %d, without quotes", numbering.MaxLevel)
	huge := isHugeInteger(n) // YAML reads it as a float, but it is a whole number
	if !huge && !d.scalar(n, "!!int", "a whole number", path, hint) {
		return 0, false
	}
	var v int
	if huge || n.Decode(&v) != nil || v < 1 || v > numbering.MaxLevel {
		d.add(n, CodeValue, fmt.Sprintf("%s: value %s is not allowed", path, n.Value), hint)
		return 0, false
	}
	return v, true
}
