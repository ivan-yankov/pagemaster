package config

import "go.yaml.in/yaml/v3"

// Position is a place in a config file. Line and Col are 1-based; 0 means
// unknown.
type Position struct {
	File string
	Line int
	Col  int
}

// nameKey is the key under which the position of the style name itself is
// stored. No property has an empty name.
const nameKey = ""

// stylePositions returns the position of every key set in the decoded
// styles.yml tree root: style name -> dotted property key (e.g. "font.size")
// -> position. The style name is stored under nameKey. A null property is
// unset, so its key is not recorded; a null style entry ("x:") still declares
// the style, so its name is recorded. A key reached through a YAML alias has
// the position where it is written, in the anchored mapping.
//
// The tree must have been decoded without errors.
func stylePositions(file string, root *yaml.Node) map[string]map[string]Position {
	at := func(n *yaml.Node) Position { return Position{File: file, Line: n.Line, Col: n.Column} }

	var record func(keys map[string]Position, path string, n *yaml.Node)
	record = func(keys map[string]Position, path string, n *yaml.Node) {
		eachEntry(n, func(k, v *yaml.Node) {
			if isNull(v) {
				return
			}
			key := join(path, k.Value)
			keys[key] = at(k)
			record(keys, key, v)
		})
	}

	out := map[string]map[string]Position{}
	eachEntry(root, func(_, styles *yaml.Node) { // "styles" is the only top-level key
		eachEntry(styles, func(name, style *yaml.Node) {
			keys := map[string]Position{nameKey: at(name)}
			record(keys, "", style)
			out[name.Value] = keys
		})
	})
	return out
}

// eachEntry calls f for every entry of the mapping n, with aliased values
// replaced by their targets. It does nothing when n is not a mapping.
func eachEntry(n *yaml.Node, f func(k, v *yaml.Node)) {
	if n.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		v := n.Content[i+1]
		if v.Kind == yaml.AliasNode && v.Alias != nil {
			v = v.Alias
		}
		f(n.Content[i], v)
	}
}

// declaration is the position of a key in the highest layer that declares
// it. Layers count from 1, higher layers win. The zero value means that no
// file declares the key.
type declaration struct {
	Position
	layer int
}

// declarations holds the declaration of every key of the merged styles:
// style name -> dotted property key -> declaration. A nil value is valid and
// declares nothing.
type declarations map[string]map[string]declaration

// mergeDeclarations merges the key positions of the layers in the order of
// mergeLayers.
func mergeDeclarations(layers ...Layer) declarations {
	out := declarations{}
	for i, l := range layers {
		if l.Styles == nil {
			continue
		}
		for style, keys := range l.Styles.positions {
			if out[style] == nil {
				out[style] = map[string]declaration{}
			}
			for key, p := range keys {
				out[style][key] = declaration{Position: p, layer: i + 1}
			}
		}
	}
	return out
}

// highest returns the declaration in the highest layer; the first one wins a
// tie. Listing the declaring key before the keys that cause the error gives
// the rule of doc 04: a cause is reported only from a strictly higher layer.
func highest(list ...declaration) declaration {
	var best declaration
	for _, d := range list {
		if d.layer > best.layer {
			best = d
		}
	}
	return best
}

// errorAt returns an error at d, or at styles.yml without a position when no
// file declares the key.
func (d declaration) errorAt(code, msg, hint string) *Error {
	if d.layer == 0 {
		return &Error{File: mergedStylesFile, Code: code, Message: msg, Hint: hint}
	}
	return &Error{File: d.File, Line: d.Line, Col: d.Col, Code: code, Message: msg, Hint: hint}
}

// misuse returns the declaration to report for box properties that style name
// declares although its kind does not allow them (doc 04, "Positions of
// merged-style errors"). keys are the offending properties. The based_on
// graph of styles must be valid.
func (d declarations) misuse(styles map[string]*Style, name string, keys ...string) declaration {
	var list []declaration
	for _, key := range keys {
		list = append(list, d[name][key])
	}
	return highest(append(list, d.kindKeys(styles, name)...)...)
}

// kindKeys returns the declarations of the keys that determine the kind of style
// name: the based_on keys up to the nearest style that declares kind, and that
// kind (doc 04, "Positions of merged-style errors"). The based_on graph of styles
// must be valid.
func (d declarations) kindKeys(styles map[string]*Style, name string) []declaration {
	var list []declaration
	for styles[name].Kind == nil && styles[name].BasedOn != nil {
		list = append(list, d[name]["based_on"])
		name = *styles[name].BasedOn
	}
	return append(list, d[name]["kind"])
}

// incomplete returns the declaration to report for the box style name that
// lacks box properties (doc 04, "Positions of merged-style errors"). The
// based_on graph of styles must be valid.
func (d declarations) incomplete(styles map[string]*Style, name string) declaration {
	own := d[name]["kind"]
	if own.layer == 0 {
		own = d[name][nameKey]
	}
	list := []declaration{own}
	for {
		list = append(list, d[name]["kind"], d[name]["based_on"])
		if styles[name].BasedOn == nil {
			return highest(list...)
		}
		name = *styles[name].BasedOn
	}
}
