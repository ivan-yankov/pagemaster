package assets

import (
	"os"
	"regexp"
	"slices"
	"testing"
)

// The family, directory, "embedded" and licence file columns of a row in THIRD-PARTY.md.
var thirdPartyRow = regexp.MustCompile("(?m)^\\| ([^|`]+) \\| `([^`|]+)` \\| [^|]+ \\| (yes|no) \\| `([^`|]+)` \\|$")

// Doc 10, Fonts: THIRD-PARTY.md, which every release archive has, lists each family of the library
// with its licence file, and marks exactly the embedded families as embedded.
func TestThirdPartyFonts(t *testing.T) {
	data, err := os.ReadFile("../THIRD-PARTY.md")
	if err != nil {
		t.Fatal(err)
	}
	embedded := embeddedFamilies(t)
	var want, got []string
	for _, f := range library {
		mark := "no"
		if slices.Contains(embedded, f.dir()) {
			mark = "yes"
		}
		want = append(want, f.name+" "+f.dir()+" "+mark+" assets/fonts/"+f.dir()+"/"+f.licence)
	}
	for _, m := range thirdPartyRow.FindAllStringSubmatch(string(data), -1) {
		got = append(got, m[1]+" "+m[2]+" "+m[3]+" "+m[4])
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("rows of THIRD-PARTY.md:\n%q\nwant:\n%q", got, want)
	}
}
