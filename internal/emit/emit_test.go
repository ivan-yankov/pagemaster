package emit

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/assets"
	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// update rewrites the golden files: go test ./internal/emit -update
var update = flag.Bool("update", false, "rewrite golden files in testdata/golden/emit")

func ptr(s string) *string { return &s }

func TestGoldenPlainDocument(t *testing.T) {
	out := emitProject(t, plainProject)
	for _, name := range []string{"body.typ", "resolved.typ"} {
		t.Run(name, func(t *testing.T) {
			got := generated(t, out, name)
			path := filepath.Join("..", "..", "testdata", "golden", "emit", "plain-bg", name)
			if *update {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("golden file missing: %v (review the output, then run go test ./internal/emit -run TestGolden -update)", err)
			}
			if got != string(want) {
				t.Errorf("output differs from %s\ngot:\n%s\nwant:\n%s", path, got, want)
			}
		})
	}
}

// The set of generated files is fixed by doc 08. The library is a copy of the
// embedded one.
func TestGeneratedFiles(t *testing.T) {
	out := emitProject(t, plainProject)
	got := map[string]bool{}
	for _, f := range out.Files {
		if got[f.Name] {
			t.Errorf("%s is generated twice", f.Name)
		}
		got[f.Name] = true
	}
	want := map[string]bool{
		"resolved.typ": true, "body.typ": true, "main.typ": true, "pgm.typ": true, "sourcemap.json": true,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("generated files = %v, want %v", got, want)
	}
	library, err := fs.ReadFile(assets.FS, "typst/pgm.typ")
	if err != nil {
		t.Fatal(err)
	}
	if generated(t, out, "pgm.typ") != string(library) {
		t.Error("pgm.typ differs from the embedded assets/typst/pgm.typ")
	}
}

// The golden file only shows a change of resolved.typ; this test says what it
// must contain.
func TestResolvedTyp(t *testing.T) {
	const hostile = `x"); #panic("y") \`
	cfg := resolved(t, config.Layer{Styles: &config.Styles{Styles: map[string]*config.Style{
		hostile: {BasedOn: ptr("body"), Font: &config.Font{Family: ptr(hostile)}},
	}}})
	out := emitDoc(t, &ir.Document{}, cfg, &resolve.Result{})
	got := generated(t, out, "resolved.typ")

	for name := range cfg.Styles {
		if name != hostile && !strings.Contains(got, name) {
			t.Errorf("style %q is missing", name)
		}
	}
	if !regexp.MustCompile(`\b595\.2[78]\d*pt`).MatchString(got) {
		t.Error("the page width 210mm is not there in pt")
	}
	// D-17: all lengths are absolute pt.
	if m := regexp.MustCompile(`\d(mm|cm|in|em)\b`).FindString(got); m != "" {
		t.Errorf("a length is not in pt: %q", m)
	}

	t.Run("names are data", func(t *testing.T) {
		quoted, err := json.Marshal(hostile) // also a valid Typst string
		if err != nil {
			t.Fatal(err)
		}
		compile(t, typstBin(t), out, map[string]string{"main.typ": `
#import "resolved.typ" as r
#let keys-and-values(v) = if type(v) == dictionary {
  v.keys() + v.values().map(keys-and-values).flatten()
} else if type(v) == array { v.map(keys-and-values).flatten() } else { (v,) }
#let found = keys-and-values(dictionary(r)).filter(v => v == ` + string(quoted) + `)
#assert(found.len() >= 2, message: "style name and font family, found " + repr(found))
`})
	})
}

// The part of INV-ARCH-1 owned by the emitter: the same input gives the same
// bytes, whatever the order of Go maps.
func TestINV_ARCH_1(t *testing.T) {
	first := emitProject(t, plainProject)
	for i := 0; i < 20; i++ {
		if again := emitProject(t, plainProject); !reflect.DeepEqual(first.Files, again.Files) {
			t.Fatalf("run %d gives different files", i+2)
		}
	}
}

// Hyphenation, smart quotes and the language are set from the configuration,
// not left to the defaults of Typst (D-07).
func TestINV_BE_6(t *testing.T) {
	tests := []struct {
		name   string
		lang   *string
		quotes bool
	}{
		{"Bulgarian", ptr("bg"), false},
		{"English with smart quotes", ptr("en"), true},
		{"no language", nil, false},
	}
	for _, tc := range tests {
		cfg := resolved(t, config.Layer{PGM: &config.PGM{
			Language: tc.lang, Text: &config.Text{SmartQuotes: &tc.quotes},
		}})
		out := emitDoc(t, &ir.Document{}, cfg, &resolve.Result{})
		t.Run(tc.name+"/emitted", func(t *testing.T) {
			all := generated(t, out, "main.typ") + generated(t, out, "resolved.typ") + generated(t, out, "pgm.typ")
			want := []string{"hyphenate:", "smartquote(enabled:"}
			if tc.lang != nil {
				want = append(want, strconv.Quote(*tc.lang))
			} else if m := regexp.MustCompile(`lang:\s*"[^"]*"`).FindString(all); m != "" {
				t.Errorf("the generated files contain %q without a language", m)
			}
			for _, s := range want {
				if !strings.Contains(all, s) {
					t.Errorf("the generated files do not contain %q", s)
				}
			}
		})
		t.Run(tc.name+"/in effect", func(t *testing.T) {
			// A language set before the generated code shows whether that
			// code sets one itself: the default of Typst is also "en".
			const outer = "de"
			lang := outer
			if tc.lang != nil {
				lang = *tc.lang
			}
			compile(t, typstBin(t), out, map[string]string{
				"main.typ": fmt.Sprintf("#set text(lang: %q)\n", outer) + generated(t, out, "main.typ"),
				"body.typ": fmt.Sprintf(`
#context {
  assert.eq(text.lang, %q)
  assert.eq(text.hyphenate, false)
  assert.eq(smartquote.enabled, %t)
}
`, lang, tc.quotes)})
		})
	}
}

// Every emitted block has its source position in the source map. Each word
// below is found in body.typ; its line maps to the first source line of the
// block, also when the word is on a later line of the block (doc 08).
func TestINV_BE_7(t *testing.T) {
	out := emitFiles(t,
		md.File{Name: "main.md", Src: []byte("---\nabstract: T\n---\n\nalfa text\nbravo = text\n\n\n\ndelta\n\n# hotel\n")},
		md.File{Name: "chapters/01.md", Src: []byte("golf\n\nkilo ]\n#x lima\nmike\n")},
		md.File{Name: "chapters/02.md", Src: []byte("\n\ntango\n")},
	)
	want := map[string]struct {
		file string
		line int
	}{
		"alfa": {"main.md", 5}, "bravo": {"main.md", 5}, "delta": {"main.md", 10}, "hotel": {"main.md", 12},
		"golf": {"chapters/01.md", 1}, "kilo": {"chapters/01.md", 3},
		"lima": {"chapters/01.md", 3}, "mike": {"chapters/01.md", 3},
		"tango": {"chapters/02.md", 3},
	}
	body := strings.Split(generated(t, out, "body.typ"), "\n")
	seen := map[string]bool{}
	for i, line := range body {
		for word, w := range want {
			if !regexp.MustCompile(`\b` + word + `\b`).MatchString(line) {
				continue
			}
			seen[word] = true
			pos, ok := out.SourceMap.Lookup(i + 1)
			if !ok || pos.File != w.file || pos.Line != w.line {
				t.Errorf("line %d of body.typ (%s) maps to %s:%d, %t; want %s:%d",
					i+1, word, pos.File, pos.Line, ok, w.file, w.line)
			}
		}
	}
	for word := range want {
		if !seen[word] {
			t.Errorf("%s is not in body.typ", word)
		}
	}
	// The line of a gap stands alone and has no position (doc 08).
	gaps := 0
	for i, line := range body {
		if !anyV.MatchString(line) {
			continue
		}
		gaps++
		if !regexp.MustCompile(`^#` + weakV.String() + `$`).MatchString(line) {
			t.Errorf("line %d of body.typ, %q, has more than the gap", i+1, line)
		}
		if pos, ok := out.SourceMap.Lookup(i + 1); ok {
			t.Errorf("line %d of body.typ, %q, maps to %v, want no position", i+1, line, pos)
		}
	}
	if gaps != 5 {
		t.Errorf("%d lines with a gap, want 5 between 6 blocks", gaps)
	}
	for _, line := range []int{-1, 0, len(body) + 1} {
		if pos, ok := out.SourceMap.Lookup(line); ok {
			t.Errorf("Lookup(%d) = %v, want no position", line, pos)
		}
	}
	for i, line := range body {
		if _, ok := out.SourceMap.Lookup(i + 1); ok && (line == "" || strings.HasPrefix(line, "#import")) {
			t.Errorf("line %d of body.typ, %q, belongs to no block but has a position", i+1, line)
		}
	}
}

// Typst counts these characters as line ends too. In text the emitter writes them
// as spaces, so body.typ has no line end other than LF there, and the blocks after
// the text map to their source lines (doc 08, "Generated files").
func TestINV_BE_7_TextLineEnds(t *testing.T) {
	for _, tc := range []struct{ name, char string }{
		{"U+000B", "\v"}, {"U+000C", "\f"}, {"U+0085", "\u0085"}, {"U+2028", "\u2028"}, {"U+2029", "\u2029"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.ReplaceAll("alfa|bravo|charlie\n\n# delta|echo\n\nfoxtrot **golf|hotel** india\n\n- juliet|kilo\n\nlast\n", "|", tc.char)
			out := emitList(t, resolved(t, config.Layer{}), src)
			// The source map alone would not show it: it counts the lines of what was written.
			if body := generated(t, out, "body.typ"); strings.Contains(body, tc.char) {
				t.Errorf("body.typ has the line end %s:\n%q", tc.name, body)
			}
			wantBlockLines(t, out, 1, 3, 5, 7, 9)
		})
	}
}

// sourcemap.json has the format of doc 08, "Generated files", and the same
// data as the source map in memory.
func TestSourceMapFile(t *testing.T) {
	out := emitProject(t, plainProject)
	var got struct {
		File  string `json:"file"`
		Lines []struct {
			Line       int    `json:"line"`
			Source     string `json:"source"`
			SourceLine int    `json:"source_line"`
		} `json:"lines"`
	}
	data := generated(t, out, "sourcemap.json")
	dec := json.NewDecoder(strings.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("%v in\n%s", err, data)
	}
	if got.File != "body.typ" {
		t.Errorf("file = %q, want body.typ", got.File)
	}
	entries := map[int]bool{}
	sources := map[string]bool{}
	last := 0
	for _, e := range got.Lines {
		if e.Line <= last {
			t.Errorf("line %d comes after line %d, want ascending order", e.Line, last)
		}
		last = e.Line
		entries[e.Line] = true
		sources[fmt.Sprintf("%s:%d", e.Source, e.SourceLine)] = true
		if pos, ok := out.SourceMap.Lookup(e.Line); !ok || pos.File != e.Source || pos.Line != e.SourceLine {
			t.Errorf("Lookup(%d) = %v, %t; the file has %s:%d", e.Line, pos, ok, e.Source, e.SourceLine)
		}
	}
	for i := range strings.Split(generated(t, out, "body.typ"), "\n") {
		if _, ok := out.SourceMap.Lookup(i + 1); ok && !entries[i+1] {
			t.Errorf("line %d has a position but no entry in the file", i+1)
		}
	}
	want := map[string]bool{
		"intro.md:1": true, "intro.md:3": true, "intro.md:6": true, "chapters/01.md:1": true, "chapters/01.md:3": true,
	}
	if !reflect.DeepEqual(sources, want) {
		t.Errorf("source positions = %v, want the blocks %v", sources, want)
	}

	// An empty document has an empty list, not null.
	empty := emitDoc(t, &ir.Document{}, resolved(t, config.Layer{}), &resolve.Result{})
	if data := generated(t, empty, "sourcemap.json"); strings.Contains(data, "null") {
		t.Errorf("sourcemap.json of an empty document has a null:\n%s", data)
	}
}
