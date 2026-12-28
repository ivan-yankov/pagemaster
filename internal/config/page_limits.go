package config

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// The rules in this file limit the page size, the margins and the columns, so
// that text always has room (doc 06, Page size and INV-PAGE-7; D-64).

const (
	minTextEm   = 5.0 // smallest text area and column, in em of body
	columnGapEm = 1.5 // gap between columns, in em of body

	// limitTolerance, in pt, keeps rounding in unit conversion from rejecting a
	// layout that is exactly at a limit.
	limitTolerance = 0.001
)

// checkPageLength checks the length l at key, written as value: a page width or
// height, or a margin, in the document's own layout or in an entry of
// page_layouts. Other keys accept every length.
func checkPageLength(key, value string, l Length) *Error {
	is := func(names ...string) bool {
		for _, name := range names {
			if key == name || strings.HasPrefix(key, keyPageLayouts+".") && strings.HasSuffix(key, "."+name) {
				return true
			}
		}
		return false
	}
	size := is(keyPageWidth, keyPageHeight)
	switch {
	case !size && !is(keyMarginLeft, keyMarginRight, keyMarginTop, keyMarginBottom):
		return nil
	case l.Value < 0 && size:
		return &Error{Code: CodeNegative, Message: fmt.Sprintf("%s must not be negative (found %s)", key, value), Hint: pageSizeHint}
	case l.Value < 0:
		return &Error{Code: CodeNegative, Message: fmt.Sprintf("%s must not be negative (found %s)", key, value), Hint: negativeHint}
	case l.Value == 0 && size:
		return &Error{Code: CodeValue, Message: fmt.Sprintf("%s must be greater than 0 (found %s)", key, value), Hint: pageSizeHint}
	}
	return nil
}

const pageSizeHint = "use a positive length, e.g. 210mm"

// bodySize returns the font size of body in pt.
func (r *Resolved) bodySize() float64 { return r.Styles[rootStyle].Font.Size.Value }

// ColumnGap returns the gap between columns, in pt.
func (r *Resolved) ColumnGap() Length {
	return Length{Value: columnGapEm * r.bodySize(), Unit: UnitPt}
}

// ColumnLimit describes a number of columns that does not fit.
type ColumnLimit struct {
	Max     int64  // the largest number that fits, 1 or more
	Message string // names the number, the width and the limit
}

// FitColumns divides width, in pt, into n columns, 1 or more. It returns the width
// of one column in pt, or the limit when the columns are too narrow
// (INV-PAGE-7). One column always fits: the limit of the text area covers it.
func (r *Resolved) FitColumns(n int64, width float64) (column float64, limit *ColumnLimit) {
	gap := r.ColumnGap().Value
	// n columns fit when (width - (n-1)*gap) / n >= smallest, solved for n, so that
	// a huge n costs nothing and cannot overflow.
	smallest := minTextEm*r.bodySize() - limitTolerance
	largest := int64(math.MaxInt64)
	if q := (width + gap) / (smallest + gap); smallest+gap > 0 && q < math.MaxInt64 {
		largest = max(1, int64(q))
	}
	if n > largest {
		return 0, &ColumnLimit{Max: largest, Message: fmt.Sprintf(
			"%d columns do not fit in the width of %s: each column must be at least %s wide, with gaps of %gem",
			n, lengthText(roundDown(width, UnitMM)), r.minTextText(), columnGapEm)}
	}
	return (width - float64(n-1)*gap) / float64(n), nil
}

// minTextText describes the smallest text area and column in messages.
func (r *Resolved) minTextText() string {
	return fmt.Sprintf("%gem of body (%s at font.size %s)", minTextEm,
		lengthText(roundUp(minTextEm*r.bodySize(), UnitMM)), lengthText(roundDown(r.bodySize(), UnitPt)))
}

// Lengths in messages and hints have two decimals. Values that are too small, and
// upper limits, are rounded down, and lower limits up, so that a message never
// shows two equal values and a hint is on the safe side. roundingNoise, in
// hundredths of a unit, keeps 160mm from becoming 159.99mm.
const roundingNoise = 1e-4

func roundDown(pt float64, unit Unit) Length {
	return Length{Value: math.Floor(pt/ptPerUnit[unit]*100+roundingNoise) / 100, Unit: unit}
}

func roundUp(pt float64, unit Unit) Length {
	return Length{Value: math.Ceil(pt/ptPerUnit[unit]*100-roundingNoise) / 100, Unit: unit}
}

// lengthText formats l as in a config file.
func lengthText(l Length) string {
	return strconv.FormatFloat(l.Value, 'f', -1, 64) + string(l.Unit)
}
