package config

import "go.yaml.in/yaml/v3"

// Keys of a page layout, as in an entry of page_layouts. In the document's own
// layout only the key of the columns differs (keyColumns).
const (
	keyPage         = "page"
	keyPageWidth    = "page.width"
	keyPageHeight   = "page.height"
	keyMarginLeft   = "margins.left"
	keyMarginRight  = "margins.right"
	keyMarginTop    = "margins.top"
	keyMarginBottom = "margins.bottom"
	keyEntryColumns = "columns"
)

// pageKey is a key of the page layout called layout; DefaultPageLayout is the
// document's own. It is not one string, because names may contain dots.
type pageKey struct{ layout, key string }

// path returns the dotted key path in layout.yml.
func (k pageKey) path() string {
	switch {
	case k.layout != DefaultPageLayout:
		return keyPageLayouts + "." + k.layout + "." + k.key
	case k.key == keyEntryColumns:
		return keyColumns
	}
	return k.key
}

// length returns the length that p sets at key, or nil.
func (p *PageLayout) length(key string) *Length {
	if p.Page != nil {
		switch key {
		case keyPageWidth:
			return p.Page.Width
		case keyPageHeight:
			return p.Page.Height
		}
	}
	if p.Margins != nil {
		switch key {
		case keyMarginLeft:
			return p.Margins.Left
		case keyMarginRight:
			return p.Margins.Right
		case keyMarginTop:
			return p.Margins.Top
		case keyMarginBottom:
			return p.Margins.Bottom
		}
	}
	return nil
}

// sets reports whether l itself sets the value of k.
func (l *Layout) sets(k pageKey) bool {
	if l == nil {
		return false
	}
	p := l.PageLayout(k.layout)
	if p == nil {
		return false
	}
	if k.key == keyEntryColumns {
		return p.Columns != nil
	}
	return p.length(k.key) != nil
}

// pageDeclaration returns the declaration of k in the highest of the layers that
// sets it, and the key written there: keyPage when a size name sets the width or
// the height. A layer built in Go has no position. Layers count as in
// mergeDeclarations.
func pageDeclaration(k pageKey, layers []Layer) (at declaration, written pageKey) {
	for i, l := range layers {
		if !l.Layout.sets(k) {
			continue
		}
		at, written = declaration{Position: Position{File: mergedLayoutFile}, layer: i + 1}, k
		if p, ok := l.Layout.pagePositions[k]; ok {
			at.Position = p
		} else if p, ok := l.Layout.pagePositions[pageKey{k.layout, keyPage}]; ok {
			at.Position, written.key = p, keyPage
		}
	}
	return at, written
}

// pageKeyPositions returns the positions of the page size, margin and column keys
// in the decoded layout.yml tree root. A size name is recorded at keyPage, a
// mapping at its keys. A null value is unset. The tree must have been decoded
// without errors.
func pageKeyPositions(file string, root *yaml.Node) map[pageKey]Position {
	out := map[pageKey]Position{}
	add := func(layout, key string, k, v *yaml.Node) {
		if !isNull(v) {
			out[pageKey{layout, key}] = Position{File: file, Line: k.Line, Col: k.Column}
		}
	}
	// group records the keys of page or margins.
	group := func(layout string, k, v *yaml.Node) {
		if k.Value != keyPage && k.Value != "margins" {
			return
		}
		if v.Kind != yaml.MappingNode {
			add(layout, k.Value, k, v)
			return
		}
		eachEntry(v, func(sub, v *yaml.Node) { add(layout, join(k.Value, sub.Value), sub, v) })
	}
	eachEntry(root, func(k, v *yaml.Node) {
		group(DefaultPageLayout, k, v)
		if k.Value != "layout" {
			return
		}
		eachEntry(v, func(k, v *yaml.Node) {
			switch k.Value {
			case keyEntryColumns:
				add(DefaultPageLayout, keyEntryColumns, k, v)
			case "page_layouts":
				eachEntry(v, func(name, entry *yaml.Node) {
					eachEntry(entry, func(k, v *yaml.Node) {
						group(name.Value, k, v)
						if k.Value == keyEntryColumns {
							add(name.Value, keyEntryColumns, k, v)
						}
					})
				})
			}
		})
	})
	return out
}
