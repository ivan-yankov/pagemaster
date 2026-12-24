package fonts

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Forms of a weight and a stretch; a variable font has a range.
var (
	weightForm  = regexp.MustCompile(`^\d+(-\d+)?$`)
	stretchForm = regexp.MustCompile(`^\d+(\.\d+)?%(-\d+(\.\d+)?%)?$`)
)

// Parse reads the output of `typst fonts --variants`. A family name is
// followed by its fonts, each with a path line and its properties. The
// properties of a static font are on one line; those of a variable font are on
// a line each:
//
//	Family
//	  ├ /path/static.ttf
//	  │   Style: Normal, Weight: 400, Stretch: 100%
//	  └ /path/variable.ttf (Variable)
//	      Style: Normal
//	      Stretch: 100%
//	      Weight: 400-700 (Default: 400)
//
// Any other form is an error, so that a changed format does not look like a
// system without fonts.
func Parse(listing string) ([]Family, error) {
	var families []Family
	inFamily := false
	var path string // of the font being read, "" for none
	var props map[string]string

	// endFont adds the font being read to its family.
	endFont := func() error {
		if path == "" {
			return nil
		}
		v, err := newVariant(path, props)
		if err != nil {
			return err
		}
		f := &families[len(families)-1]
		f.Variants = append(f.Variants, v)
		path = ""
		return nil
	}
	endFamily := func() error {
		if err := endFont(); err != nil {
			return err
		}
		if inFamily && len(families[len(families)-1].Variants) == 0 {
			return fmt.Errorf("family %q has no fonts", families[len(families)-1].Name)
		}
		inFamily = false
		return nil
	}

	for i, line := range strings.Split(listing, "\n") {
		var err error
		if line == "" {
			err = endFamily()
		} else if p, ok := cutAnyPrefix(line, "  ├ ", "  └ "); ok {
			err = endFont()
			if err == nil && (!inFamily || p == "") {
				err = fmt.Errorf("unexpected text %q", line)
			}
			path, props = p, map[string]string{}
		} else if text, ok := cutAnyPrefix(line, "  │   ", "      "); ok {
			if path == "" || !addProperties(props, text) {
				err = fmt.Errorf("unexpected text %q", line)
			}
		} else {
			err = endFamily()
			families = append(families, Family{Name: line})
			inFamily = true
		}
		if err != nil {
			return nil, fmt.Errorf("fonts: list of Typst fonts, line %d: %w", i+1, err)
		}
	}
	if err := endFamily(); err != nil {
		return nil, fmt.Errorf("fonts: end of the list of Typst fonts: %w", err)
	}
	return families, nil
}

func cutAnyPrefix(s string, prefixes ...string) (string, bool) {
	for _, p := range prefixes {
		if rest, ok := strings.CutPrefix(s, p); ok {
			return rest, true
		}
	}
	return "", false
}

// addProperties adds the "name: value" pairs of a line to props.
func addProperties(props map[string]string, line string) bool {
	pairs := []string{line}
	// Only this line has several pairs; the name of another axis comes from
	// the font and can contain a comma.
	if strings.HasPrefix(line, "Style: ") {
		pairs = strings.Split(line, ", ")
	}
	for _, pair := range pairs {
		name, value, ok := strings.Cut(pair, ": ")
		if !ok {
			return false
		}
		props[name] = value
	}
	return true
}

// newVariant checks the properties of a font. Axes that the report does not
// show, such as the optical size, are ignored.
func newVariant(path string, props map[string]string) (Variant, error) {
	path = strings.TrimSuffix(path, " (Variable)")
	if path == "(Embedded)" {
		path = "(embedded)"
	}
	style, err := styleOf(props)
	if err != nil {
		return Variant{}, fmt.Errorf("font %s: %w", path, err)
	}
	weight, _ := splitDefault(props["Weight"])
	stretch, _ := splitDefault(props["Stretch"])
	if !weightForm.MatchString(weight) || !stretchForm.MatchString(stretch) {
		return Variant{}, fmt.Errorf("font %s: unexpected weight %q or stretch %q", path, weight, stretch)
	}
	return Variant{Style: style, Weight: weight, Stretch: stretch, Path: path}, nil
}

// styleOf returns the style of a font. A variable font with an italic or slant
// axis has no style of its own: the default of the axis decides.
func styleOf(props map[string]string) (string, error) {
	if s, ok := props["Style"]; ok {
		if s = strings.ToLower(s); slices.Contains(styleOrder[:], s) {
			return s, nil
		}
		return "", fmt.Errorf("unexpected style %q", props["Style"])
	}
	style := ""
	for _, axis := range []struct{ name, style string }{{"Slant", "oblique"}, {"Italic", "italic"}} {
		value, ok := props[axis.name]
		if !ok {
			continue
		}
		_, def := splitDefault(value)
		n, err := strconv.ParseFloat(def, 64)
		if err != nil {
			return "", fmt.Errorf("unexpected axis %s %q", axis.name, value)
		}
		if n != 0 {
			style = axis.style
		} else if style == "" {
			style = "normal"
		}
	}
	if style == "" {
		return "", fmt.Errorf("no style")
	}
	return style, nil
}

// splitDefault splits "400-700 (Default: 400)". A value without a default is
// its own default.
func splitDefault(value string) (rng, def string) {
	rng, def, ok := strings.Cut(value, " (Default: ")
	if !ok {
		return value, value
	}
	return rng, strings.TrimSuffix(def, ")")
}
