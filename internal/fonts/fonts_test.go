package fonts

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// update rewrites the golden files: go test ./internal/fonts -update
var update = flag.Bool("update", false, "rewrite golden files in testdata/golden")

// parseListing parses output of `typst fonts --variants`.
func parseListing(t *testing.T, listing string) []Family {
	t.Helper()
	families, err := Parse(listing)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return families
}

// The fixture has the form of the output of Typst 0.15.1. Its order is mixed
// to test the sorting of doc 10: families case-insensitively, variants by
// weight, stretch (as a number) and path.
func TestFormatGolden(t *testing.T) {
	listing, err := os.ReadFile(filepath.Join("testdata", "typst-fonts-variants.txt"))
	if err != nil {
		t.Fatal(err)
	}
	got := Format(parseListing(t, string(listing)))
	golden := filepath.Join("testdata", "golden", "list.txt")
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Style is the first sort key, before the weight. Doc 10 does not say which
// style comes first, so only the grouping is checked.
func TestFormatGroupsStyles(t *testing.T) {
	got := Format(parseListing(t, `C059
  ├ /f/C059-BdIta.otf
  │   Style: Italic, Weight: 700, Stretch: 100%
  ├ /f/C059-Roman.otf
  │   Style: Normal, Weight: 400, Stretch: 100%
  ├ /f/C059-Italic.otf
  │   Style: Italic, Weight: 400, Stretch: 100%
  └ /f/C059-Bold.otf
      Style: Normal, Weight: 700, Stretch: 100%

`))
	for _, group := range []string{
		"  italic 400 100% /f/C059-Italic.otf\n  italic 700 100% /f/C059-BdIta.otf\n",
		"  normal 400 100% /f/C059-Roman.otf\n  normal 700 100% /f/C059-Bold.otf\n",
	} {
		if !strings.Contains(got, group) {
			t.Errorf("got:\n%s\nwant it to contain:\n%s", got, group)
		}
	}
	if n := strings.Count(got, "\n"); n != 5 {
		t.Errorf("%d lines, want 5:\n%s", n, got)
	}
}

func TestParseWithoutFonts(t *testing.T) {
	if got := parseListing(t, ""); len(got) != 0 {
		t.Errorf("Parse(\"\") = %+v, want no families", got)
	}
}

// Another output format must not look like a system without fonts.
func TestParseUnknownFormat(t *testing.T) {
	for _, listing := range []string{
		"  ├ /f/a.ttf\n  │   Style: Normal, Weight: 400, Stretch: 100%\n", // no family
		"A\n  └ /f/a.ttf\n      something else\n",
		"A\n  └ /f/a.ttf\n",
	} {
		if got, err := Parse(listing); err == nil {
			t.Errorf("Parse(%q) = %+v, want an error", listing, got)
		}
	}
}

// Doc 10: the match is on the whole name and case-insensitive; one entry for
// each missing family, sorted by family, with its styles.
func TestMissing(t *testing.T) {
	variant := func(path string) string {
		return "\n  └ " + path + "\n      Style: Normal, Weight: 400, Stretch: 100%\n\n"
	}
	families := parseListing(t, "Noto Serif"+variant("/f/n.ttf")+"DejaVu Sans Mono"+variant("(Embedded)"))
	tests := []struct {
		name string
		used map[string]string // family by style
		want []MissingFamily
	}{
		{"nothing used", nil, nil},
		{"all found", map[string]string{"body": "Noto Serif", "code": "DejaVu Sans Mono"}, nil},
		{"other case", map[string]string{"body": "noto serif", "code": "DEJAVU SANS MONO"}, nil},
		{"code", map[string]string{"body": "Noto Serif", "code": "No Such Mono"},
			[]MissingFamily{{Family: "No Such Mono", Styles: []string{"code"}}}},
		{"part of a name", map[string]string{"body": "Noto"},
			[]MissingFamily{{Family: "Noto", Styles: []string{"body"}}}},
		{"longer name", map[string]string{"body": "Noto Serif Display"},
			[]MissingFamily{{Family: "Noto Serif Display", Styles: []string{"body"}}}},
		{"several", map[string]string{"h2": "Alpha", "body": "Zeta", "h1": "Alpha", "code": "Mid", "quote": "Noto Serif"},
			[]MissingFamily{
				{Family: "Alpha", Styles: []string{"h1", "h2"}},
				{Family: "Mid", Styles: []string{"code"}},
				{Family: "Zeta", Styles: []string{"body"}},
			}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Missing(families, tc.used)
			if len(got) == 0 && len(tc.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Missing = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// Doc 10: the order of the styles is normal, italic, oblique.
func TestFormatStyleOrder(t *testing.T) {
	got := Format(parseListing(t, `A
  ├ /f/o.ttf
  │   Style: Oblique, Weight: 100, Stretch: 100%
  ├ /f/i.ttf
  │   Style: Italic, Weight: 200, Stretch: 100%
  └ /f/n.ttf
      Style: Normal, Weight: 300, Stretch: 100%
`))
	want := "A\n  normal 300 100% /f/n.ttf\n  italic 200 100% /f/i.ttf\n  oblique 100 100% /f/o.ttf\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Doc 10: spellings that differ only in case give one entry, with the spelling
// of the alphabetically first style.
func TestMissingSpellings(t *testing.T) {
	got := Missing(nil, map[string]string{"h1": "NO SUCH", "body": "No Such", "quote": "no such"})
	want := []MissingFamily{{Family: "No Such", Styles: []string{"body", "h1", "quote"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Missing = %+v, want %+v", got, want)
	}
}

// Typst 0.15.1 lists a variable font in another form. The entries are its real
// output for fonts with these axes; only the names and the default slant are
// changed.
func TestVariableFonts(t *testing.T) {
	got := Format(parseListing(t, `Gelasio
  ├ /f/Gelasio[wght].ttf (Variable)
  │   Style: Normal
  │   Stretch: 100%
  │   Weight: 400-700 (Default: 400)
  └ /f/Gelasio-Light.ttf
      Style: Normal, Weight: 300, Stretch: 100%

Italic
  └ /f/ital.ttf (Variable)
      Weight: 400
      Stretch: 100%
      Italic: 0-1 (Default: 0)

Optical
  └ /f/opsz.ttf (Variable)
      Style: Normal
      Weight: 400
      Stretch: 100%
      Optical Size: 8pt-144pt (Default: 14pt)

Slant
  └ /f/slnt.ttf (Variable)
      Stretch: 100%
      Slant: -10-0 (Default: -10)
      Weight: 300-900 (Default: 400)

Width
  └ /f/wdth.ttf (Variable)
      Style: Normal
      Weight: 100-900 (Default: 400)
      Stretch: 62.5%-125% (Default: 100%)

`))
	want := `Gelasio
  normal 300 100% /f/Gelasio-Light.ttf
  normal 400-700 100% /f/Gelasio[wght].ttf
Italic
  normal 400 100% /f/ital.ttf
Optical
  normal 400 100% /f/opsz.ttf
Slant
  oblique 300-900 100% /f/slnt.ttf
Width
  normal 100-900 62.5%-125% /f/wdth.ttf
`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
