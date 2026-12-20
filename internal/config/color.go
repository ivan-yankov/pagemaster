package config

import (
	"fmt"
	"strconv"
)

// Color is an RGBA colour. A is 255 when the source has no alpha component.
type Color struct {
	R, G, B, A uint8
}

// ParseColor parses "#rrggbb" or "#rrggbbaa" with hexadecimal digits in
// either case (INV-CFG-3).
func ParseColor(s string) (Color, error) {
	if len(s) != 7 && len(s) != 9 || s[0] != '#' {
		return Color{}, fmt.Errorf("invalid colour %q: want #rrggbb or #rrggbbaa", s)
	}
	var parts [4]uint8
	parts[3] = 255
	for i := 0; i < (len(s)-1)/2; i++ {
		v, err := strconv.ParseUint(s[1+2*i:3+2*i], 16, 8)
		if err != nil {
			return Color{}, fmt.Errorf("invalid colour %q: %q is not a hexadecimal byte", s, s[1+2*i:3+2*i])
		}
		parts[i] = uint8(v)
	}
	return Color{R: parts[0], G: parts[1], B: parts[2], A: parts[3]}, nil
}
