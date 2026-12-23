package config

import (
	"fmt"
	"sort"
	"strings"
)

// nonNegativeKeys are the style keys that must not be negative (doc 04,
// Spacing model, INV-STY-4). The keys are relative to one style.
var nonNegativeKeys = []string{
	"spacing.before_same",
	"spacing.before_other",
	"spacing.after_same",
	"spacing.after_other",
	"line_gap",
}

// nonNegativeLayoutKeys are the layout.yml keys that must not be negative
// (doc 05). No key path of pgm.yml or styles.yml equals one of them.
var nonNegativeLayoutKeys = map[string]bool{
	"layout.indent_step":              true,
	"numbering.heading.gap":           true,
	"numbering.heading.min_width":     true,
	"numbering.list.gap":              true,
	"numbering.list.marker_min_width": true,
}

const negativeHint = "use 0 or a positive length, e.g. 0pt"

// stylesPrefix is the key path of the style map in styles.yml.
const stylesPrefix = "styles."

// nonNegativeKey reports whether the dotted decoder path names one of the
// nonNegativeKeys of a style, and returns the style name and the key.
func nonNegativeKey(path string) (style, key string, ok bool) {
	if !strings.HasPrefix(path, stylesPrefix) {
		return "", "", false
	}
	rest := path[len(stylesPrefix):]
	for _, k := range nonNegativeKeys {
		if name, found := strings.CutSuffix(rest, "."+k); found && name != "" {
			return name, k, true
		}
	}
	return "", "", false
}

func negativeMessage(style, key, value string) string {
	return fmt.Sprintf("style %q: %s must not be negative (found %s)", style, key, value)
}

// checkNegative returns one E-CFG-NEGATIVE error per negative spacing value
// or line_gap of the merged styles (INV-STY-4). Loaded files are already
// checked with positions while decoding; this covers layers built in code.
func checkNegative(styles map[string]*Style) Errors {
	names := make([]string, 0, len(styles))
	for name := range styles {
		names = append(names, name)
	}
	sort.Strings(names)

	var errs Errors
	for _, name := range names {
		s := styles[name]
		if s == nil {
			continue
		}
		values := []*Length{s.LineGap}
		keys := []string{"line_gap"}
		if sp := s.Spacing; sp != nil {
			values = append(values, sp.BeforeSame, sp.BeforeOther, sp.AfterSame, sp.AfterOther)
			keys = append(keys, nonNegativeKeys[:4]...)
		}
		for i, l := range values {
			if l != nil && l.Value < 0 {
				errs = append(errs, &Error{
					File: mergedStylesFile, Code: CodeNegative,
					Message: negativeMessage(name, keys[i], fmt.Sprintf("%v%s", l.Value, l.Unit)),
					Hint:    negativeHint,
				})
			}
		}
	}
	return errs
}
