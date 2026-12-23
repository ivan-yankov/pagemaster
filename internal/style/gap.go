// Package style computes values derived from resolved styles, such as the
// gap between adjacent blocks (doc 04, Spacing model).
package style

import (
	"fmt"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Named is a resolved style together with its name. The name decides
// same/other in the spacing model (identity by name, not by properties).
type Named struct {
	Name  string
	Style *config.Style
}

// Gap returns the space between block A and the following block B
// (doc 04, Spacing model, INV-STY-6, D-18): the plain sum
// A.after_<rel> + B.before_<rel>, where rel is same when the style names
// are equal and other otherwise. The kinds of A and B do not matter and
// line_gap is never part of it. A missing value counts as 0 (INV-STY-4).
//
// Gap takes resolved styles only: all their lengths are in pt (INV-CFG-3).
// It panics if a spacing length it uses has another unit, because that is
// a programming error, not a user error.
func Gap(a, b Named) config.Length {
	var after, before *config.Length
	sa, sb := spacing(a.Style), spacing(b.Style)
	if a.Name == b.Name {
		after, before = sa.AfterSame, sb.BeforeSame
	} else {
		after, before = sa.AfterOther, sb.BeforeOther
	}
	return config.Length{Value: ptValue(after) + ptValue(before), Unit: config.UnitPt}
}

// Gaps returns the gaps between consecutive blocks of one flow whose
// styles are names, looked up in styles: len(names)-1 gaps, the i-th
// between names[i] and names[i+1]. The first block gets no leading gap
// (INV-STY-5). A name that is not in styles is an error. Like Gap, it takes
// resolved styles only and panics if a spacing length it uses is not in pt.
func Gaps(styles map[string]*config.Style, names []string) ([]config.Length, error) {
	for _, name := range names {
		if styles[name] == nil {
			return nil, fmt.Errorf("style: unknown style %q", name)
		}
	}
	if len(names) < 2 {
		return nil, nil
	}
	out := make([]config.Length, len(names)-1)
	for i := range out {
		out[i] = Gap(
			Named{Name: names[i], Style: styles[names[i]]},
			Named{Name: names[i+1], Style: styles[names[i+1]]},
		)
	}
	return out, nil
}

// spacing returns the spacing of s, or an empty one when s or its spacing
// is missing.
func spacing(s *config.Style) config.Spacing {
	if s == nil || s.Spacing == nil {
		return config.Spacing{}
	}
	return *s.Spacing
}

// ptValue returns the value of a resolved length in pt; nil counts as 0.
// It panics if the unit is not pt (see Gap).
func ptValue(l *config.Length) float64 {
	if l == nil {
		return 0
	}
	if l.Unit != config.UnitPt {
		panic(fmt.Sprintf("style: spacing length %g%s is not in pt; Gap needs resolved styles (INV-CFG-3)", l.Value, l.Unit))
	}
	return l.Value
}
