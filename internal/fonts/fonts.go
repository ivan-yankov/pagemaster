// Package fonts reports the font families that a build sees (doc 10, Fonts).
package fonts

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Family is a font family with all its variants.
type Family struct {
	Name     string
	Variants []Variant
}

// Variant is one font of a family. Weight and Stretch are ranges, e.g.
// "400-700", for the axes of a variable font.
type Variant struct {
	Style   string // one of styleOrder
	Weight  string
	Stretch string // with percent signs
	Path    string // "(embedded)" for a font embedded in Typst
}

// styleOrder is the order of the styles in the report.
var styleOrder = [...]string{"normal", "italic", "oblique"}

// MissingFamily is a family that styles use and the build does not see.
type MissingFamily struct {
	Family string
	Styles []string // sorted
}

// Format returns the report of doc 10, sorted.
func Format(families []Family) string {
	families = slices.Clone(families)
	slices.SortFunc(families, func(a, b Family) int {
		return compareNames(a.Name, b.Name)
	})
	var b strings.Builder
	for _, f := range families {
		fmt.Fprintln(&b, f.Name)
		variants := slices.Clone(f.Variants)
		slices.SortFunc(variants, compareVariants)
		for _, v := range variants {
			fmt.Fprintf(&b, "  %s %s %s %s\n", v.Style, v.Weight, v.Stretch, v.Path)
		}
	}
	return b.String()
}

// compareNames ignores the case; names that differ only in case still have a
// fixed order.
func compareNames(a, b string) int {
	return cmp.Or(cmp.Compare(strings.ToLower(a), strings.ToLower(b)), cmp.Compare(a, b))
}

func compareVariants(a, b Variant) int {
	return cmp.Or(
		cmp.Compare(slices.Index(styleOrder[:], a.Style), slices.Index(styleOrder[:], b.Style)),
		cmp.Compare(firstNumber(a.Weight), firstNumber(b.Weight)),
		cmp.Compare(firstNumber(a.Stretch), firstNumber(b.Stretch)),
		cmp.Compare(a.Path, b.Path),
		// Fonts at the same path: a collection, or embedded fonts.
		cmp.Compare(a.Weight, b.Weight),
		cmp.Compare(a.Stretch, b.Stretch),
	)
}

// firstNumber returns the number at the start of a weight or stretch.
func firstNumber(s string) float64 {
	if end := strings.IndexAny(s, "-%"); end >= 0 {
		s = s[:end]
	}
	n, _ := strconv.ParseFloat(s, 64) // Parse has checked the form
	return n
}

// Missing returns the used families that are not in families, sorted by
// family. used maps a style name to its family.
func Missing(families []Family, used map[string]string) []MissingFamily {
	known := map[string]bool{}
	for _, f := range families {
		known[strings.ToLower(f.Name)] = true
	}
	styles := make([]string, 0, len(used))
	for style := range used {
		styles = append(styles, style)
	}
	slices.Sort(styles)

	var out []MissingFamily
	index := map[string]int{} // in out, by lower-case family
	for _, style := range styles {
		key := strings.ToLower(used[style])
		if known[key] {
			continue
		}
		i, ok := index[key]
		if !ok {
			i = len(out)
			index[key] = i
			out = append(out, MissingFamily{Family: used[style]})
		}
		out[i].Styles = append(out[i].Styles, style)
	}
	slices.SortFunc(out, func(a, b MissingFamily) int { return compareNames(a.Family, b.Family) })
	return out
}
