package config

import "testing"

// An item that is an alias is reported where it stands, not at its anchor, and a whole
// number of any size is a wrong value, not a wrong type.
func TestPageStartLevelsItems(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		line, col int
	}{
		{"alias repeats a level", "layout:\n  page_start_levels:\n    - &a 1\n    - *a\n", 4, 7},
		{"more than 64 bits", "layout:\n  page_start_levels: [99999999999999999999]\n", 2, 23},
	} {
		t.Run(tc.name, func(t *testing.T) { onlyLayoutError(t, tc.src, tc.line, tc.col, CodeValue) })
	}
}
