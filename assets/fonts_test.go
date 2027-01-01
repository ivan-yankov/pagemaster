package assets

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"go.yaml.in/yaml/v3"
)

// Tests for the font library in fonts/ (doc 10, Fonts; D-73). What `pgm init` does with the
// embedded families is tested in internal/cli/init_fonts_test.go.

const fontsDir = "fonts"

// The variants of a family (D-73). Oblique and BoldOblique count as Italic and BoldItalic.
const (
	regular    = "Regular"
	bold       = "Bold"
	italic     = "Italic"
	boldItalic = "BoldItalic"
)

// fontFamily is a family that the library must have (doc 10, Fonts; THIRD-PARTY.md).
type fontFamily struct {
	name     string // as in font.family; the directory is the name without spaces
	licence  string // file name
	says     string // text of the licence, in lower case
	variants []string
}

func (f fontFamily) dir() string { return familyDir(f.name) }

const (
	oflText  = "sil open font license"
	veraText = "bitstream vera"
)

var library = []fontFamily{
	{"Noto Serif", "OFL.txt", oflText, []string{bold, boldItalic, italic, regular}},
	{"DejaVu Sans Mono", "LICENSE", veraText, []string{bold, boldItalic, italic, regular}},
	{"Noto Sans", "OFL.txt", oflText, []string{bold, boldItalic, italic, regular}},
	{"Noto Sans Mono", "OFL.txt", oflText, []string{bold, regular}}, // has no italic
	{"JetBrains Mono", "OFL.txt", oflText, []string{bold, boldItalic, italic, regular}},
	{"Liberation Serif", "LICENSE", oflText, []string{bold, boldItalic, italic, regular}},
	{"Liberation Sans", "LICENSE", oflText, []string{bold, boldItalic, italic, regular}},
	{"Liberation Mono", "LICENSE", oflText, []string{bold, boldItalic, italic, regular}},
}

// familyDir returns the directory of a family: its name without spaces (D-73).
func familyDir(family string) string { return strings.ReplaceAll(family, " ", "") }

// libraryFS returns the library on the disk.
func libraryFS(t *testing.T) fs.FS {
	t.Helper()
	if st, err := os.Stat(fontsDir); err != nil || !st.IsDir() {
		t.Fatalf("there is no font library: assets/%s is not a directory (%v)", fontsDir, err)
	}
	return os.DirFS(fontsDir)
}

// filesBelow returns the content of all files in fsys by path. Everything must be a regular file.
func filesBelow(t *testing.T, fsys fs.FS) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", name)
		}
		out[name], err = fs.ReadFile(fsys, name)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// embeddedFamilies returns the directories in fonts/ of the binary.
func embeddedFamilies(t *testing.T) []string {
	t.Helper()
	entries, err := fs.ReadDir(FS, fontsDir)
	if err != nil {
		t.Fatalf("no fonts are embedded: %v", err)
	}
	var dirs []string
	for _, e := range entries {
		if !e.IsDir() {
			t.Errorf("%s/%s is embedded, but it is not a family", fontsDir, e.Name())
			continue
		}
		dirs = append(dirs, e.Name())
	}
	return dirs
}

// Acceptance, tests (c) and "all eight families in all available styles": each family directory
// has its licence file and static .ttf files for the variants of D-73, and nothing else.
func TestFontLibraryFamilies(t *testing.T) {
	fsys := libraryFS(t)
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	want := []string{"README.md"}
	for _, f := range library {
		want = append(want, f.dir())
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("assets/fonts has %q, want %q", got, want)
	}

	for _, family := range library {
		t.Run(family.dir(), func(t *testing.T) {
			sub, err := fs.Sub(fsys, family.dir())
			if err != nil {
				t.Fatal(err)
			}
			files := filesBelow(t, sub)
			if licence, ok := files[family.licence]; !ok {
				t.Errorf("the licence file %s is missing", family.licence)
			} else if !strings.Contains(strings.ToLower(string(licence)), family.says) {
				t.Errorf("%s does not contain %q", family.licence, family.says)
			}
			delete(files, family.licence)

			var variants []string
			for name, data := range files {
				if !strings.HasSuffix(name, ".ttf") || strings.Contains(name, "/") {
					t.Errorf("%s is neither a .ttf file of the family nor its licence file", name)
					continue
				}
				font, err := parseFont(data)
				if err != nil {
					t.Errorf("%s: %v", name, err)
					continue
				}
				if font.variable {
					t.Errorf("%s is a variable font: it has the table fvar", name)
				}
				if font.family != family.name {
					t.Errorf("%s has the family %q, want %q", name, font.family, family.name)
				}
				if v := variantOfFile(name, family.dir()); v != font.variant {
					t.Errorf("%s is the variant %q by its name, but %s in the font", name, v, font.variant)
				}
				variants = append(variants, font.variant)
			}
			slices.Sort(variants)
			if !slices.Equal(variants, family.variants) {
				t.Errorf("variants = %q, want %q", variants, family.variants)
			}
		})
	}
}

// variantOfFile returns the variant that a file name states, or "" for an unknown name.
func variantOfFile(name, dir string) string {
	switch rest := strings.TrimPrefix(strings.TrimSuffix(name, ".ttf"), dir); rest {
	case "", "-Regular":
		return regular
	case "-Bold":
		return bold
	case "-Italic", "-Oblique":
		return italic
	case "-BoldItalic", "-BoldOblique":
		return boldItalic
	}
	return ""
}

type fontInfo struct {
	family   string
	variant  string
	variable bool
}

// parseFont reads the few fields of a TrueType file that the tests need: the table directory, the
// style bits in head, and the family in name.
func parseFont(data []byte) (info fontInfo, err error) {
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("the file is cut off")
		}
	}()
	u16 := func(b []byte, at int) int { return int(binary.BigEndian.Uint16(b[at:])) }
	u32 := func(b []byte, at int) int { return int(binary.BigEndian.Uint32(b[at:])) }
	if !bytes.HasPrefix(data, []byte{0, 1, 0, 0}) {
		return info, fmt.Errorf("not a TrueType font: it starts with %.4q", data)
	}
	tables := map[string][]byte{}
	for i := 0; i < u16(data, 4); i++ {
		record := data[12+16*i:]
		offset := u32(record, 8)
		tables[string(record[:4])] = data[offset : offset+u32(record, 12)]
	}
	_, info.variable = tables["fvar"]

	const boldBit, italicBit = 1, 2 // of macStyle
	info.variant = map[int]string{0: regular, boldBit: bold, italicBit: italic, boldBit | italicBit: boldItalic}[u16(tables["head"], 44)&3]

	// The typographic family (16) wins over the family (1). Windows records are UTF-16.
	name := tables["name"]
	best := 0
	for i := 0; i < u16(name, 2); i++ {
		record := name[6+12*i:]
		id := u16(record, 6)
		if u16(record, 0) != 3 || u16(record, 4) != 0x409 || (id != 1 && id != 16) || id < best {
			continue
		}
		best = id
		start := u16(name, 4) + u16(record, 10)
		raw := name[start : start+u16(record, 8)]
		units := make([]uint16, len(raw)/2)
		for j := range units {
			units[j] = binary.BigEndian.Uint16(raw[2*j:])
		}
		info.family = string(utf16.Decode(units))
	}
	return info, nil
}

// fontFamilies adds every font.family below a YAML node to families.
func fontFamilies(n *yaml.Node, families map[string]bool) {
	if n.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			var font struct {
				Family string `yaml:"family"`
			}
			if n.Content[i].Value == "font" && n.Content[i+1].Decode(&font) == nil && font.Family != "" {
				families[font.Family] = true
			}
		}
	}
	for _, child := range n.Content {
		fontFamilies(child, families)
	}
}

// Acceptance: the embedded families are exactly those that font.family names in the built-in
// templates, including base. So a template with a family that is not embedded fails here.
func TestEmbeddedFontsAreThoseOfTemplates(t *testing.T) {
	used := map[string]bool{}
	for _, pattern := range []string{"templates/*/styles.yml", "templates/*/layout.yml"} {
		files, err := fs.Glob(FS, pattern)
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: no files (%v)", pattern, err)
		}
		for _, file := range files {
			data, err := fs.ReadFile(FS, file)
			if err != nil {
				t.Fatal(err)
			}
			var node yaml.Node
			if err := yaml.Unmarshal(data, &node); err != nil {
				t.Fatalf("%s: %v", file, err)
			}
			fontFamilies(&node, used)
		}
	}
	if len(used) == 0 {
		t.Fatal("no template names a font family")
	}
	var want []string
	for family := range used {
		want = append(want, familyDir(family))
	}
	slices.Sort(want)
	got := embeddedFamilies(t)
	if !slices.Equal(got, want) {
		t.Errorf("embedded families = %q, want those of the templates: %q", got, want)
	}

	// The directory could have the files of another family.
	for _, dir := range got {
		files, err := fs.Glob(FS, fontsDir+"/"+dir+"/*.ttf")
		if err != nil || len(files) == 0 {
			t.Errorf("%s has no .ttf files (%v)", dir, err)
		}
		for _, file := range files {
			data, err := fs.ReadFile(FS, file)
			if err != nil {
				t.Fatal(err)
			}
			if font, err := parseFont(data); err != nil || !used[font.family] {
				t.Errorf("%s has the family %q, which no template uses (%v)", file, font.family, err)
			}
		}
	}
}

// Doc 10, Fonts: the first group of the library. TestEmbeddedFontsAreThoseOfTemplates compares it
// with the templates; this list finds a family that is missing in both (D-78).
func TestEmbeddedFontFamilies(t *testing.T) {
	want := []string{"DejaVuSansMono", "NotoSans", "NotoSansMono", "NotoSerif"}
	if got := embeddedFamilies(t); !slices.Equal(got, want) {
		t.Errorf("embedded families = %q, want %q", got, want)
	}
}

// Acceptance: an embedded family is complete, with its licence file, and identical to the library.
func TestEmbeddedFontsComplete(t *testing.T) {
	embedded := embeddedFamilies(t)
	disk := libraryFS(t)
	for _, dir := range embedded {
		want, err := fs.Sub(disk, dir)
		if err != nil {
			t.Fatal(err)
		}
		got, err := fs.Sub(FS, fontsDir+"/"+dir)
		if err != nil {
			t.Fatal(err)
		}
		if !maps.EqualFunc(filesBelow(t, got), filesBelow(t, want), bytes.Equal) {
			t.Errorf("the embedded files of %s are not those of assets/fonts/%s", dir, dir)
		}
	}
}

// Acceptance, test (e), the part of the binary: the library has families that no template uses,
// and they are not embedded.
func TestLibraryOnlyFontsNotEmbedded(t *testing.T) {
	embedded := embeddedFamilies(t)
	entries, err := fs.ReadDir(libraryFS(t), ".")
	if err != nil {
		t.Fatal(err)
	}
	only := 0
	for _, e := range entries {
		if e.IsDir() && !slices.Contains(embedded, e.Name()) {
			only++
		}
	}
	if only == 0 {
		t.Error("every family of the library is embedded; the other families must stay in the repository")
	}
	if _, err := fs.Stat(FS, fontsDir+"/README.md"); err == nil {
		t.Error("the README of the library is embedded")
	}
}
