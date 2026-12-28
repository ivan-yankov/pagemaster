package config

import (
	"fmt"
	"sort"
)

// The functions below check the limits of page_limits.go on the merged and filled
// page layouts (doc 04, "Positions of page layout errors").

// writtenPage is a filled page layout with its lengths in the units of the files,
// for messages.
type writtenPage struct {
	name    string // DefaultPageLayout for the document's own
	lengths map[string]Length
	columns int
}

// writtenPages copies the document's own layout and then the entries of
// page_layouts by name. l must be merged and filled, and not yet converted.
func writtenPages(l *Layout) []writtenPage {
	names := make([]string, 0, len(l.Layout.PageLayouts))
	for name := range l.Layout.PageLayouts {
		names = append(names, name)
	}
	sort.Strings(names)

	var out []writtenPage
	for _, name := range append([]string{DefaultPageLayout}, names...) {
		p := l.PageLayout(name)
		w := writtenPage{name: name, lengths: map[string]Length{}, columns: *p.Columns}
		for _, dir := range pageDirections() {
			for _, key := range []string{dir.low, dir.high, dir.size} {
				w.lengths[key] = *p.length(key) // set by the base template
			}
		}
		out = append(out, w)
	}
	return out
}

// pageDirection names the keys of one direction of a page.
type pageDirection struct {
	name            string // width or height
	low, high, size string
}

func pageDirections() [2]pageDirection {
	return [2]pageDirection{
		{"width", keyMarginLeft, keyMarginRight, keyPageWidth},
		{"height", keyMarginTop, keyMarginBottom, keyPageHeight},
	}
}

// checkPageLimits checks the text area and the columns of every page layout. r must
// be converted to pt; pages are its layouts before that. An entry of page_layouts
// that takes all values of a check from the document is not reported.
func checkPageLimits(r *Resolved, pages []writtenPage, decls declarations, layers ...Layer) Errors {
	var errs Errors
	for _, p := range pages {
		c := pageChecker{r: r, page: p, decls: decls, layers: layers}
		wide := true
		for i, dir := range pageDirections() {
			if c.textArea(dir) >= minTextEm*r.bodySize()-limitTolerance {
				continue
			}
			if i == 0 {
				wide = false
			}
			if at, own := c.cause(dir.low, dir.high, dir.size); own {
				errs = append(errs, at.errorAt(CodeValue, c.areaMessage(dir), c.areaHint(dir, at)))
			}
		}
		if !wide {
			continue // one mistake gives one error
		}
		width := pageDirections()[0]
		_, limit := r.FitColumns(int64(p.columns), c.textArea(width))
		if limit == nil {
			continue
		}
		if at, own := c.cause(keyEntryColumns, width.low, width.high, width.size); own {
			key := pageKey{p.name, keyEntryColumns}.path()
			hint := fmt.Sprintf("set %s to %d", key, limit.Max)
			if limit.Max > 1 {
				hint += " or less"
			}
			errs = append(errs, at.errorAt(CodeValue, fmt.Sprintf("%s: %s", key, limit.Message), hint))
		}
	}
	return errs
}

// pageChecker checks one page layout.
type pageChecker struct {
	r      *Resolved
	page   writtenPage
	decls  declarations
	layers []Layer
}

// pt returns the length at key in pt.
func (c pageChecker) pt(key string) float64 {
	return toPt(c.page.lengths[key], c.r.bodySize()).Value
}

// textArea returns the size of the text area in direction dir, in pt.
func (c pageChecker) textArea(dir pageDirection) float64 {
	return c.pt(dir.size) - c.pt(dir.low) - c.pt(dir.high)
}

// pageCause is the key at which an error is reported. The zero key is font.size of
// body.
type pageCause struct {
	declaration
	key pageKey
}

// cause returns the place of an error in which the keys take part, listed in the
// order for ties, and font.size of body after them. own is false for an entry of
// page_layouts that sets none of the keys.
func (c pageChecker) cause(keys ...string) (at pageCause, own bool) {
	var fromEntry, fromDocument []pageCause
	for _, key := range keys {
		d, written := pageDeclaration(pageKey{c.page.name, key}, c.layers)
		if d.layer > 0 {
			fromEntry = append(fromEntry, pageCause{d, written})
			continue
		}
		d, written = pageDeclaration(pageKey{DefaultPageLayout, key}, c.layers)
		fromDocument = append(fromDocument, pageCause{d, written})
	}
	fromDocument = append(fromDocument, pageCause{declaration: c.decls[rootStyle]["font.size"]})
	for _, cause := range append(fromEntry, fromDocument...) {
		if cause.layer > at.layer {
			at = cause
		}
	}
	return at, len(fromEntry) > 0
}

func (c pageChecker) areaMessage(dir pageDirection) string {
	prefix := ""
	if c.page.name != DefaultPageLayout {
		prefix = keyPageLayouts + "." + c.page.name + ": "
	}
	left := "no text " + dir.name
	if area := roundDown(c.textArea(dir), UnitMM); area.Value > 0 {
		left = fmt.Sprintf("a text %s of only %s", dir.name, lengthText(area))
	}
	text := func(key string) string { return key + " " + lengthText(c.page.lengths[key]) }
	return fmt.Sprintf("%s%s with %s and %s leaves %s; it must be at least %s",
		prefix, text(dir.size), text(dir.low), text(dir.high), left, c.r.minTextText())
}

// areaHint returns one change that makes the text area large enough: of the key at
// which the error is reported if that is possible, otherwise of both margins or of
// the page size.
func (c pageChecker) areaHint(dir pageDirection, at pageCause) string {
	smallest := minTextEm * c.r.bodySize()
	atMost := func(what string, limit Length) string {
		return fmt.Sprintf("reduce %s to %s or less", what, lengthText(limit))
	}
	minSize := roundUp(c.pt(dir.low)+c.pt(dir.high)+smallest, UnitMM)

	switch at.key.key {
	case "":
		if size, ok := c.largestBody(dir); ok {
			return atMost("font.size of body", size)
		}
	case dir.low, dir.high:
		other := dir.low
		if at.key.key == dir.low {
			other = dir.high
		}
		if limit := roundDown(c.pt(dir.size)-c.pt(other)-smallest, UnitMM); limit.Value >= 0 {
			return atMost(at.key.path(), limit)
		}
		if limit := roundDown(c.pt(dir.size)-smallest, UnitMM); limit.Value >= 0 {
			low, high := pageKey{c.page.name, dir.low}, pageKey{c.page.name, dir.high}
			return atMost(fmt.Sprintf("the sum of %s and %s", low.path(), high.path()), limit)
		}
	case keyPage:
		// A size name has no key for one direction, so both are given.
		size := map[string]Length{keyPageWidth: c.page.lengths[keyPageWidth], keyPageHeight: c.page.lengths[keyPageHeight]}
		size[dir.size] = minSize
		return fmt.Sprintf("use a larger page, e.g. %s: { width: %s, height: %s }",
			at.key.path(), lengthText(size[keyPageWidth]), lengthText(size[keyPageHeight]))
	case dir.size:
		return fmt.Sprintf("set %s to %s or more", at.key.path(), lengthText(minSize))
	}
	return fmt.Sprintf("set %s to %s or more", pageKey{c.page.name, dir.size}.path(), lengthText(minSize))
}

// largestBody returns the largest font size of body that leaves a large enough
// text area in direction dir. Lengths in em change with it. ok is false when no
// size does.
func (c pageChecker) largestBody(dir pageDirection) (size Length, ok bool) {
	fixed, em := 0.0, -minTextEm // the free space is fixed + em * size
	add := func(key string, sign float64) {
		if l := c.page.lengths[key]; l.Unit == UnitEm {
			em += sign * l.Value
		} else {
			fixed += sign * toPt(l, 0).Value
		}
	}
	add(dir.size, 1)
	add(dir.low, -1)
	add(dir.high, -1)
	if fixed <= 0 || em >= 0 {
		return Length{}, false
	}
	size = roundDown(fixed/-em, UnitPt)
	return size, size.Value > 0
}
