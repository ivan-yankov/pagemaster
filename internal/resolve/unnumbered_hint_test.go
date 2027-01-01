package resolve

import (
	"strings"
	"testing"
)

// The hint of E-REF-UNNUMBERED names what removes the number: {-}, the setting
// numbering.heading.enabled, or both.
func TestUnnumberedHeadingHint(t *testing.T) {
	const setting, mark = "numbering.heading.enabled", `remove "-"`
	for _, tc := range []struct {
		name, keys, src string
		setting, mark   bool
	}{
		{"marked, numbers on", "enabled: true", "# a {#sec:a -}\n\n{@sec:a}\n", false, true},
		{"numbers off", "enabled: false", "# a {#sec:a}\n\n{@sec:a}\n", true, false},
		{"marked, numbers off", "enabled: false", "# a {#sec:a -}\n\n{@sec:a}\n", true, true},
		{"marked in the appendix, numbers off", "enabled: false", "{appendix}\n\n# a {#app:a -}\n\n{@app:a}\n", false, true},
		{"marked equation, numbers off", "enabled: false", "$$ x $$ {#eq:a -}\n\n{@eq:a}\n", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := checkFilesWith(t, numbersConfig(t, tc.keys), "", file("m.md", tc.src))
			if len(errs) != 1 || errs[0].Code != CodeUnnumbered {
				t.Fatalf("got %v, want one %s", errs, CodeUnnumbered)
			}
			hint := errs[0].Hint
			if strings.Contains(hint, setting) != tc.setting || strings.Contains(hint, mark) != tc.mark {
				t.Errorf("hint = %q; names the setting: want %v, names {-}: want %v", hint, tc.setting, tc.mark)
			}
		})
	}
}
