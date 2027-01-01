package config

import (
	"cmp"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ivan-yankov/pagemaster/internal/numbering"
)

// decoder walks a yaml.Node tree into the schema structs and collects
// positioned errors. It is created per file and never shared.
type decoder struct {
	file string
	errs Errors
}

func (d *decoder) add(n *yaml.Node, code, msg, hint string) {
	d.errs = append(d.errs, &Error{
		File: d.file, Line: n.Line, Col: n.Column,
		Code: code, Message: msg, Hint: hint,
	})
}

// decode stores the value of n into dst. path is the dotted key path used in
// messages. A YAML null leaves dst unset.
func (d *decoder) decode(n *yaml.Node, dst reflect.Value, path string) {
	if n.Kind == yaml.AliasNode && n.Alias != nil {
		n = n.Alias
	}
	if isNull(n) {
		return
	}
	t := dst.Type()
	switch {
	case t == reflect.TypeFor[*Length]():
		d.length(n, dst, path)
	case t == reflect.TypeFor[*Color]():
		d.color(n, dst, path)
	case t == reflect.TypeFor[*string]():
		if d.text(n, path) {
			v := n.Value
			if e := cmp.Or(checkNumberingString(path, v), checkTOCLeader(path, v), checkRefFormat(path, v), checkPageString(path, v), checkPDFStandard(path, v)); e != nil {
				d.add(n, e.Code, e.Message, e.Hint)
				return
			}
			dst.Set(reflect.ValueOf(&v))
		}
	case t == reflect.TypeFor[*bool]():
		if d.scalar(n, "!!bool", "a boolean", path, "write true or false") {
			v := n.Value == "true"
			if d.boolAllowed(n, path, v) {
				dst.Set(reflect.ValueOf(&v))
			}
		}
	case t == reflect.TypeFor[*int]():
		d.integer(n, dst, path)
	case t == reflect.TypeFor[[]string]():
		d.stringList(n, dst, path)
	case t == reflect.TypeFor[[]int]():
		d.pageStartLevels(n, dst, path)
	case t == reflect.TypeFor[*Page]() && n.Kind != yaml.MappingNode:
		d.pageSize(n, dst, path)
	case t.Kind() == reflect.Map:
		d.mapping(n, dst, path)
	case t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Struct:
		v := reflect.New(t.Elem())
		d.object(n, v.Elem(), path)
		dst.Set(v)
	case t.Kind() == reflect.Struct:
		d.object(n, dst, path)
	default:
		// Unreachable for the schema in schema.go; guards future fields.
		panic(fmt.Sprintf("config: unsupported schema type %s at %s", t, path))
	}
}

// object decodes a mapping into the struct v, matching keys to yaml tags.
func (d *decoder) object(n *yaml.Node, v reflect.Value, path string) {
	if !d.isMapping(n, path) {
		return
	}
	fields := map[string]int{}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		if tag := t.Field(i).Tag.Get("yaml"); tag != "" {
			fields[tag] = i
		}
	}
	seen := map[string]*yaml.Node{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, val := n.Content[i], n.Content[i+1]
		key, ok := d.key(k, path, seen)
		if !ok {
			continue
		}
		idx, known := fields[key]
		if !known {
			d.unknownKey(k, key, path, fields)
			continue
		}
		if t.Field(idx).Type == reflect.TypeFor[*Color]() && d.unquotedColor(k, val, join(path, key)) {
			continue
		}
		d.decode(val, v.Field(idx), join(path, key))
	}
}

// unquotedColor reports an unquoted hex colour in block style. YAML reads
// `color: #ff0000` as an empty value followed by the comment "#ff0000", so the
// colour would silently vanish. Only an empty value (not an explicit null or
// ~) whose same-line comment starts with hex digits is flagged; a comment such
// as "# inherit" is left alone.
func (d *decoder) unquotedColor(k, val *yaml.Node, path string) bool {
	if !isNull(val) || val.Value != "" {
		return false
	}
	c := k.LineComment
	if c == "" {
		c = val.LineComment
	}
	if !strings.HasPrefix(c, "#") {
		return false
	}
	token := strings.Fields(c)[0]
	if len(token) < 2 || strings.TrimLeft(token[1:], "0123456789abcdefABCDEF") != "" {
		return false
	}
	d.add(k, CodeColor,
		fmt.Sprintf("%s: unquoted colour %s is read as a YAML comment, so the value is empty", path, token),
		fmt.Sprintf("quote the value: %q", token))
	return true
}

// mapping decodes a mapping with free string keys (style and page layout names).
// A null entry becomes an empty value so that "name:" declares the name.
func (d *decoder) mapping(n *yaml.Node, dst reflect.Value, path string) {
	if !d.isMapping(n, path) {
		return
	}
	t := dst.Type()
	m := reflect.MakeMapWithSize(t, len(n.Content)/2)
	seen := map[string]*yaml.Node{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, val := n.Content[i], n.Content[i+1]
		key, ok := d.key(k, path, seen)
		if !ok {
			continue
		}
		if e := checkEntryName(path, key); e != nil {
			d.add(k, e.Code, e.Message, e.Hint)
		}
		if val.Kind == yaml.AliasNode && val.Alias != nil {
			val = val.Alias // an alias of null declares the name too
		}
		elem := reflect.New(t.Elem()).Elem()
		if isNull(val) && t.Elem().Kind() == reflect.Pointer {
			elem.Set(reflect.New(t.Elem().Elem()))
		} else {
			d.decode(val, elem, join(path, key))
		}
		m.SetMapIndex(reflect.ValueOf(key), elem)
	}
	dst.Set(m)
}

// text reports whether n is a string and records an E-CFG-TYPE error
// otherwise. The metadata key "date" takes any scalar (doc 04, Document
// metadata). Paths are relative to the file root, so it can only occur in
// pgm.yml.
func (d *decoder) text(n *yaml.Node, path string) bool {
	if path != "date" {
		return d.scalar(n, "!!str", "a string", path, `quote the value, e.g. "text"`)
	}
	if n.Kind == yaml.ScalarNode {
		return true
	}
	d.add(n, CodeType, fmt.Sprintf("%s: expected a single value, got %s", path, describe(n)),
		"write one value, e.g. 2026-12-23")
	return false
}

// stringList decodes a list of strings. The metadata key "author", which can
// only occur in pgm.yml, also takes one string (doc 04, Document metadata).
func (d *decoder) stringList(n *yaml.Node, dst reflect.Value, path string) {
	if path == "author" && n.Kind != yaml.SequenceNode {
		if d.scalar(n, "!!str", "a string or a list of strings", path,
			`write a string, e.g. "A. Author", or a list of strings, e.g. ["A. Author", "B. Author"]`) {
			dst.Set(reflect.ValueOf([]string{n.Value}))
		}
		return
	}
	if n.Kind != yaml.SequenceNode {
		d.add(n, CodeType, fmt.Sprintf("%s: expected a list of strings, got %s", path, describe(n)),
			"write a list, e.g. [a, b]")
		return
	}
	if e := checkNumberingCount(path, len(n.Content)); e != nil {
		at := n
		if len(n.Content) > numbering.MaxLevel {
			at = n.Content[numbering.MaxLevel] // the first item too many
		}
		d.add(at, e.Code, e.Message, e.Hint)
	}
	list := make([]string, 0, len(n.Content))
	for i, item := range n.Content {
		if item.Kind == yaml.AliasNode && item.Alias != nil {
			item = item.Alias
		}
		if d.scalar(item, "!!str", "a string", fmt.Sprintf("%s[%d]", path, i), `quote the value, e.g. "text"`) {
			if _, e := parseNumberingItem(path, i, item.Value); e != nil {
				d.add(item, e.Code, e.Message, e.Hint)
			}
			list = append(list, item.Value)
		}
	}
	dst.Set(reflect.ValueOf(list))
}

func (d *decoder) integer(n *yaml.Node, dst reflect.Value, path string) {
	const hint = "write a whole number without quotes, e.g. 3"
	if path == keyPageStart && isHugeInteger(n) {
		e := pageStartError(n.Value)
		d.add(n, e.Code, e.Message, e.Hint)
		return
	}
	if !d.scalar(n, "!!int", "a whole number", path, hint) {
		return
	}
	var v int
	if err := n.Decode(&v); err != nil {
		d.add(n, CodeValue, fmt.Sprintf("%s: %s is not a valid whole number", path, n.Value), hint)
		return
	}
	if e := cmp.Or(checkTOCDepth(path, v), checkColumns(path, v), checkPageStart(path, v)); e != nil {
		d.add(n, e.Code, e.Message, e.Hint)
		return
	}
	dst.Set(reflect.ValueOf(&v))
}

func (d *decoder) length(n *yaml.Node, dst reflect.Value, path string) {
	if n.Kind != yaml.ScalarNode {
		d.add(n, CodeType, fmt.Sprintf("%s: expected a length, got %s", path, describe(n)),
			"write a number with a unit, e.g. 11pt")
		return
	}
	l, err := ParseLength(n.Value)
	if err != nil {
		d.add(n, CodeUnit, fmt.Sprintf("%s: %v", path, err),
			"use one of the units pt, mm, cm, in, em, e.g. 11pt")
		return
	}
	if style, key, ok := nonNegativeKey(path); ok && l.Value < 0 {
		d.add(n, CodeNegative, negativeMessage(style, key, n.Value), negativeHint)
		return
	}
	if nonNegativeLayoutKeys[path] && l.Value < 0 {
		d.add(n, CodeNegative, fmt.Sprintf("%s must not be negative (found %s)", path, n.Value), negativeHint)
		return
	}
	if e := checkPageLength(path, n.Value, l); e != nil {
		d.add(n, e.Code, e.Message, e.Hint)
		return
	}
	dst.Set(reflect.ValueOf(&l))
}

func (d *decoder) color(n *yaml.Node, dst reflect.Value, path string) {
	if n.Kind != yaml.ScalarNode {
		d.add(n, CodeType, fmt.Sprintf("%s: expected a colour, got %s", path, describe(n)),
			`write a quoted hex colour, e.g. "#336699"`)
		return
	}
	c, err := ParseColor(n.Value)
	if err != nil {
		d.add(n, CodeColor, fmt.Sprintf("%s: %v", path, err),
			`write "#rrggbb" or "#rrggbbaa" in quotes, e.g. "#336699"`)
		return
	}
	dst.Set(reflect.ValueOf(&c))
}

// pageSize decodes a page that is not a mapping: the name of a size, which sets
// both the width and the height (doc 06, "Page size").
func (d *decoder) pageSize(n *yaml.Node, dst reflect.Value, path string) {
	if !d.scalar(n, "!!str", "a page size name or a mapping of width and height", path,
		"write a name, e.g. a4, or { width: 210mm, height: 297mm }") {
		return
	}
	page, e := namedPage(path, n.Value)
	if e != nil {
		d.add(n, e.Code, e.Message, e.Hint)
		return
	}
	dst.Set(reflect.ValueOf(page))
}

// boolAllowed checks booleans whose values are restricted in version 1 and
// records an E-CFG-VALUE error for a forbidden value. Paths are relative to
// the file root, so "text.hyphenation" can only occur in pgm.yml.
func (d *decoder) boolAllowed(n *yaml.Node, path string, v bool) bool {
	if path == "text.hyphenation" && v {
		d.add(n, CodeValue, "text.hyphenation: hyphenation is not available in version 1",
			"remove the key or write hyphenation: false")
		return false
	}
	return true
}

// scalar reports whether n is a scalar with the given YAML tag and records an
// E-CFG-TYPE error otherwise.
func (d *decoder) scalar(n *yaml.Node, tag, want, path, hint string) bool {
	if n.Kind == yaml.ScalarNode && n.ShortTag() == tag {
		return true
	}
	d.add(n, CodeType, fmt.Sprintf("%s: expected %s, got %s", path, want, describe(n)), hint)
	return false
}

func (d *decoder) isMapping(n *yaml.Node, path string) bool {
	if n.Kind == yaml.MappingNode {
		return true
	}
	where := path
	if where == "" {
		where = "top level"
	}
	d.add(n, CodeType, fmt.Sprintf("%s: expected a mapping of keys, got %s", where, describe(n)),
		"write key: value pairs")
	return false
}

// key returns the text of a mapping key. Keys must be plain strings and
// unique within their mapping; seen holds the keys of the current mapping.
// The YAML parser accepts duplicates in a node tree, so strictness needs
// this check.
func (d *decoder) key(k *yaml.Node, path string, seen map[string]*yaml.Node) (string, bool) {
	if k.Kind != yaml.ScalarNode || k.ShortTag() != "!!str" {
		d.add(k, CodeType, fmt.Sprintf("%s: expected a string key, got %s", path, describe(k)),
			"use snake_case names as keys")
		return "", false
	}
	if first, dup := seen[k.Value]; dup {
		d.add(k, CodeDuplicateKey,
			fmt.Sprintf("duplicate key %q, first set at line %d", join(path, k.Value), first.Line),
			"keep only one of the entries")
		return "", false
	}
	seen[k.Value] = k
	return k.Value, true
}

func (d *decoder) unknownKey(k *yaml.Node, key, path string, fields map[string]int) {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	hint := "allowed keys: " + strings.Join(names, ", ")
	if s := suggest(key, names); s != "" {
		hint = fmt.Sprintf("did you mean %q?", s)
	}
	where := "at top level"
	if path != "" {
		where = "in " + path
	}
	d.add(k, CodeUnknownKey, fmt.Sprintf("unknown key %q %s", key, where), hint)
}

func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null"
}

// describe names the YAML type of n for messages.
func describe(n *yaml.Node) string {
	switch n.Kind {
	case yaml.MappingNode:
		return "a mapping"
	case yaml.SequenceNode:
		return "a list"
	case yaml.ScalarNode:
		switch n.ShortTag() {
		case "!!str":
			return fmt.Sprintf("string %q", n.Value)
		case "!!bool":
			return "boolean " + n.Value
		case "!!int", "!!float":
			return "number " + n.Value
		case "!!null":
			return "null"
		}
		return fmt.Sprintf("%s %q", n.ShortTag(), n.Value)
	}
	return "an unsupported value"
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}
