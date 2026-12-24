package config

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// rootStyle is the style without a parent (INV-STY-1).
const rootStyle = "body"

// mergedStylesFile is the file name used in errors about the merged styles
// that no key in a file causes: a missing body style (doc 04, "Positions of
// merged-style errors"), or styles built in code.
const mergedStylesFile = "styles.yml"

// cellStyles are the table cell styles that may use valign (doc 04, "kind").
var cellStyles = map[string]bool{"table_cell": true, "table_header": true}

// flattenStyles is flattenDeclared for styles without known positions.
func flattenStyles(styles map[string]*Style) (map[string]*Style, error) {
	return flattenDeclared(styles, nil)
}

// flattenDeclared resolves based_on per property (INV-STY-1..3, D-24) and
// returns new styles; the input is not mutated. Lengths are not converted.
//
// Parent errors (missing body, based_on on body, missing based_on, unknown
// parent, cycle) are reported with E-CFG-PARENT. After a style is merged
// over its parent, the box properties that do not apply to its resolved
// kind are cleared before its children inherit (INV-STY-7). Declared box
// properties are then checked where they are declared (INV-STY-8): border
// or padding on a style that is not a box is E-CFG-BOX, valign on a style
// that is neither a box nor a table cell style is E-CFG-VALIGN. Finally a
// box style missing a box property is E-CFG-BOX, one error per style
// (INV-STY-9). A negative spacing value or line_gap is E-CFG-NEGATIVE
// (INV-STY-4). Errors are reported at the keys in decls (D-39).
func flattenDeclared(styles map[string]*Style, decls declarations) (map[string]*Style, error) {
	names := make([]string, 0, len(styles))
	for name := range styles {
		names = append(names, name)
	}
	sort.Strings(names)

	if errs := append(checkParents(styles, names, decls), checkNegative(styles, decls)...); len(errs) > 0 {
		return nil, errs
	}

	out := make(map[string]*Style, len(styles))
	var flatten func(name string) *Style
	flatten = func(name string) *Style {
		if s, ok := out[name]; ok {
			return s
		}
		decl := styles[name]
		s := &Style{}
		if decl.BasedOn != nil {
			merge(reflect.ValueOf(s).Elem(), reflect.ValueOf(flatten(*decl.BasedOn)).Elem())
		}
		merge(reflect.ValueOf(s).Elem(), reflect.ValueOf(decl).Elem())
		clearInapplicable(name, s)
		out[name] = s
		return s
	}
	for _, name := range names {
		flatten(name)
	}

	var errs Errors
	for _, name := range names {
		errs = append(errs, checkBoxDeclarations(name, styles, out[name], decls)...)
	}
	for _, name := range names {
		if e := checkBoxComplete(name, styles, out[name], decls); e != nil {
			errs = append(errs, e)
		}
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return out, nil
}

// isBox reports whether the flattened style s resolves to kind box.
func isBox(s *Style) bool {
	return s.Kind != nil && *s.Kind == "box"
}

// valignApplies reports whether valign applies to the flattened style
// (doc 04, "Kind-specific properties").
func valignApplies(name string, s *Style) bool {
	return isBox(s) || cellStyles[name]
}

// clearInapplicable unsets the box properties that do not apply to the
// flattened style s (INV-STY-7, D-26).
func clearInapplicable(name string, s *Style) {
	if !isBox(s) {
		s.Border = nil
		s.Padding = nil
	}
	if !valignApplies(name, s) {
		s.Valign = nil
	}
}

// checkBoxDeclarations checks the box properties that the merged style name
// declares against its flattened style flat (INV-STY-8).
func checkBoxDeclarations(name string, styles map[string]*Style, flat *Style, decls declarations) Errors {
	decl := styles[name]
	var errs Errors
	if !isBox(flat) {
		var keys []string
		if decl.Border != nil {
			keys = append(keys, "border")
		}
		if decl.Padding != nil {
			keys = append(keys, "padding")
		}
		if len(keys) > 0 {
			errs = append(errs, decls.misuse(styles, name, keys...).errorAt(CodeBox,
				fmt.Sprintf("style %q sets %s, but it is not a box style", name, strings.Join(keys, " and ")),
				"use kind: box, or remove "+strings.Join(keys, " and ")))
		}
	}
	if decl.Valign != nil && !valignApplies(name, flat) {
		errs = append(errs, decls.misuse(styles, name, "valign").errorAt(CodeValign,
			fmt.Sprintf("style %q sets valign, but it is neither a box style nor a table cell style", name),
			"use kind: box, or remove valign"))
	}
	return errs
}

// checkBoxComplete returns one E-CFG-BOX error listing every box property
// the flattened box style s lacks, or nil (INV-STY-9).
func checkBoxComplete(name string, styles map[string]*Style, s *Style, decls declarations) *Error {
	if !isBox(s) {
		return nil
	}
	var missing []string
	if s.Border == nil || s.Border.Width == nil {
		missing = append(missing, "border.width")
	}
	if s.Padding == nil {
		missing = append(missing, "padding")
	}
	if s.Valign == nil {
		missing = append(missing, "valign")
	}
	if len(missing) == 0 {
		return nil
	}
	return decls.incomplete(styles, name).errorAt(CodeBox,
		fmt.Sprintf("box style %q has no %s", name, strings.Join(missing, ", ")),
		"set them, or use based_on: code or based_on: titlepage")
}

// checkParents validates the based_on graph of the merged styles
// (INV-STY-1, INV-STY-3). names is the sorted list of style names.
func checkParents(styles map[string]*Style, names []string, decls declarations) Errors {
	var errs Errors
	add := func(d declaration, msg, hint string) {
		errs = append(errs, d.errorAt(CodeParent, msg, hint))
	}
	if styles[rootStyle] == nil {
		add(declaration{}, fmt.Sprintf("style %q is missing; it is the root style and is required", rootStyle),
			fmt.Sprintf("define style %q in styles.yml, without based_on", rootStyle))
	} else if p := styles[rootStyle].BasedOn; p != nil {
		add(decls[rootStyle]["based_on"], fmt.Sprintf("style %q is the root style and must not declare based_on (found %q)", rootStyle, *p),
			"remove based_on from "+rootStyle)
	}
	for _, name := range names {
		if name == rootStyle {
			continue
		}
		s := styles[name]
		switch {
		case s.BasedOn == nil:
			add(decls[name][nameKey], fmt.Sprintf("style %q needs based_on", name),
				fmt.Sprintf("add based_on: %s, or the name of another style", rootStyle))
		case styles[*s.BasedOn] == nil:
			add(decls[name]["based_on"], fmt.Sprintf("style %q is based on unknown style %q", name, *s.BasedOn),
				suggestStyle(*s.BasedOn, names))
		}
	}
	if len(errs) > 0 {
		return errs
	}

	// Every parent exists and only body has none, so each chain either
	// reaches body or enters a cycle. Report each cycle once.
	const (
		unvisited = iota
		visiting
		done
	)
	state := make(map[string]int, len(names))
	for _, start := range names {
		var path []string
		name := start
		for state[name] == unvisited {
			state[name] = visiting
			path = append(path, name)
			if name == rootStyle {
				break
			}
			name = *styles[name].BasedOn
		}
		if state[name] == visiting && name != rootStyle {
			cycle := startAtReported(path[indexOf(path, name):], decls)
			add(decls[cycle[0]]["based_on"], fmt.Sprintf("style %q is part of a based_on cycle: %s", cycle[0], strings.Join(append(cycle, cycle[0]), " -> ")),
				"base one of these styles on "+rootStyle+" or another style outside the cycle")
		}
		for _, n := range path {
			state[n] = done
		}
	}
	return errs
}

// startAtReported returns the based_on cycle rotated to start at the style it
// is reported at: the one whose based_on is declared in the highest layer,
// then the alphabetically first (doc 04, "Positions of merged-style errors").
func startAtReported(cycle []string, decls declarations) []string {
	first := 0
	for i, name := range cycle {
		a, b := decls[name]["based_on"].layer, decls[cycle[first]]["based_on"].layer
		if a > b || a == b && name < cycle[first] {
			first = i
		}
	}
	return append(append([]string(nil), cycle[first:]...), cycle[:first]...)
}

func indexOf(list []string, s string) int {
	for i, v := range list {
		if v == s {
			return i
		}
	}
	return -1
}

// suggestStyle returns the hint for an unknown parent name: "did you mean" only
// when a style has a close name.
func suggestStyle(name string, names []string) string {
	if s := suggest(name, names); s != "" {
		return fmt.Sprintf("did you mean %q?", s)
	}
	return fmt.Sprintf("set based_on to an existing style such as %s, or define style %q", rootStyle, name)
}

// Conversion factors to pt (INV-CFG-3, D-17).
var ptPerUnit = map[Unit]float64{
	UnitPt: 1,
	UnitMM: 72 / 25.4,
	UnitCM: 720 / 25.4,
	UnitIn: 72,
}

// convertLengths converts every length of the flattened styles and of the
// layout to pt in place (INV-CFG-3). em in a style is relative to the
// style's own flattened font size; em in the layout is relative to the body
// font size. font.size itself may not be in em: it would be relative to
// itself.
//
// merged holds the merged styles before flattening. An em font.size is one
// E-CFG-UNIT error on each style that declares it there, in any layer (like
// INV-STY-8), at its key in decls; styles that only inherit it are not
// reported. r must be owned by the caller; merged and decls are only read.
func convertLengths(r *Resolved, merged map[string]*Style, decls declarations) error {
	names := make([]string, 0, len(r.Styles))
	for name := range r.Styles {
		names = append(names, name)
	}
	sort.Strings(names)

	var errs Errors
	for _, name := range names {
		s := r.Styles[name]
		if s.Font == nil || s.Font.Size == nil {
			// Unreachable after flattening: body defines font.size in base.
			errs = append(errs, decls[name][nameKey].errorAt(CodeUnit,
				fmt.Sprintf("style %q has no font.size", name), ""))
			continue
		}
		if s.Font.Size.Unit == UnitEm {
			// An inherited em size comes from an ancestor that declares it.
			// Every ancestor is in r.Styles, so errs is not empty
			// once the loop ends.
			if declaresEmFontSize(merged[name]) {
				errs = append(errs, decls[name]["font.size"].errorAt(CodeUnit,
					fmt.Sprintf("style %q: font.size cannot be in em (em is relative to the font size itself)", name),
					"use pt, mm, cm or in, e.g. 11pt"))
			}
			continue
		}
		*s.Font.Size = toPt(*s.Font.Size, 0)
		convertIn(reflect.ValueOf(s).Elem(), s.Font.Size.Value)
	}
	if len(errs) > 0 {
		return errs
	}
	if r.Layout != nil {
		convertIn(reflect.ValueOf(r.Layout).Elem(), r.Styles[rootStyle].Font.Size.Value)
	}
	return nil
}

// declaresEmFontSize reports whether the merged, not yet flattened style
// decl itself sets font.size in em.
func declaresEmFontSize(decl *Style) bool {
	return decl != nil && decl.Font != nil && decl.Font.Size != nil && decl.Font.Size.Unit == UnitEm
}

// convertIn converts every set Length reachable from v to pt, with em
// relative to emPt. It writes through pointers and maps, so the caller must own
// everything reachable from v.
func convertIn(v reflect.Value, emPt float64) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			convertIn(v.Elem(), emPt)
		}
	case reflect.Struct:
		if v.Type() == reflect.TypeFor[Length]() {
			v.Set(reflect.ValueOf(toPt(v.Interface().(Length), emPt)))
			return
		}
		for i := 0; i < v.NumField(); i++ {
			convertIn(v.Field(i), emPt)
		}
	case reflect.Map:
		// Map elements are not settable, so each one is converted in a copy.
		for iter := v.MapRange(); iter.Next(); {
			elem := reflect.New(v.Type().Elem()).Elem()
			elem.Set(iter.Value())
			convertIn(elem, emPt)
			v.SetMapIndex(iter.Key(), elem)
		}
	}
}

// toPt returns l in pt; em is relative to emPt.
func toPt(l Length, emPt float64) Length {
	if l.Unit == UnitEm {
		return Length{Value: l.Value * emPt, Unit: UnitPt}
	}
	return Length{Value: l.Value * ptPerUnit[l.Unit], Unit: UnitPt}
}
