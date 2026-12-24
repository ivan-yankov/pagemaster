package emit

import (
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for task 049: the PDF metadata in main.typ (doc 08, Emission rules, "PDF
// metadata"; D-52).

// pdfMetadata is the metadata that main.typ sets. A nil field is not set.
type pdfMetadata struct {
	Title            *string
	Author, Keywords []string
}

// yaml returns the keys of m for pgm.yml. A JSON value is also a YAML value.
func (m pdfMetadata) yaml(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	add := func(key string, v any) {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString(key + ": " + string(data) + "\n")
	}
	if m.Title != nil {
		add("title", *m.Title)
	}
	if m.Author != nil {
		add("author", m.Author)
	}
	if m.Keywords != nil {
		add("keywords", m.Keywords)
	}
	return b.String()
}

// emitPGM emits an empty document with the given pgm.yml.
func emitPGM(t *testing.T, yaml string) *Output {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pgm.yml")
	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := config.LoadPGM(path)
	if err != nil {
		t.Fatalf("LoadPGM: %v", err)
	}
	return emitDoc(t, &ir.Document{}, resolved(t, config.Layer{PGM: p}), &resolve.Result{})
}

const setDocument = "#set document("

// emittedMetadata reads the one `#set document(...)` of main.typ. set is false
// without one. Only string literals and arrays of them are accepted as values,
// and only the keys of doc 08.
func emittedMetadata(t *testing.T, out *Output) (m pdfMetadata, set bool) {
	t.Helper()
	if strings.Contains(generated(t, out, "pgm.typ"), "set document") {
		t.Error("pgm.typ sets the document metadata; main.typ must do it")
	}
	main := generated(t, out, "main.typ")
	_, rest, found := strings.Cut(main, setDocument)
	if !found {
		if strings.Contains(main, "document") {
			t.Fatalf("main.typ has metadata in an unknown form:\n%s", main)
		}
		return m, false
	}
	r := literalReader{t: t, rest: rest}
	seen := map[string]bool{}
	for !r.accept(")") {
		key, _, ok := strings.Cut(r.rest, ":")
		if key = strings.TrimSpace(key); !ok || seen[key] {
			t.Fatalf("no new key at %.60q in\n%s", r.rest, main)
		}
		seen[key] = true
		r.accept(key)
		r.expect(":")
		switch key {
		case "title":
			s := r.str()
			m.Title = &s
		case "author":
			m.Author = r.array()
		case "keywords":
			m.Keywords = r.array()
		default:
			t.Fatalf("the key %q must not be set in\n%s", key, main)
		}
		if !r.accept(",") {
			r.expect(")")
			break
		}
	}
	if len(seen) == 0 {
		t.Errorf("empty %s) in\n%s", setDocument, main)
	}
	if strings.Contains(r.rest, "set document") {
		t.Errorf("more than one set document in\n%s", main)
	}
	return m, true
}

// literalReader reads Typst string literals and arrays of them.
type literalReader struct {
	t    *testing.T
	rest string
}

func (r *literalReader) accept(token string) bool {
	r.rest = strings.TrimLeft(r.rest, " \n")
	after, ok := strings.CutPrefix(r.rest, token)
	r.rest = after
	return ok
}

func (r *literalReader) expect(token string) {
	r.t.Helper()
	if !r.accept(token) {
		r.t.Fatalf("want %q at %.60q", token, r.rest)
	}
}

// array reads ("a",) or ("a", "b"). Typst reads ("a") as a string.
func (r *literalReader) array() []string {
	r.t.Helper()
	r.expect("(")
	out := []string{}
	comma := true
	for !r.accept(")") {
		if !comma {
			r.t.Fatalf("no comma at %.60q", r.rest)
		}
		out = append(out, r.str())
		comma = r.accept(",")
	}
	if len(out) == 1 && !comma {
		r.t.Fatalf("(%q) is not an array in Typst; it needs a comma", out[0])
	}
	return out
}

func (r *literalReader) str() string {
	r.t.Helper()
	r.expect(`"`)
	var b strings.Builder
	for {
		c, n := utf8.DecodeRuneInString(r.rest)
		if n == 0 {
			r.t.Fatal("the string literal is not closed")
		}
		r.rest = r.rest[n:]
		switch c {
		case '"':
			return b.String()
		case '\\':
			b.WriteRune(r.escape())
		default:
			b.WriteRune(c)
		}
	}
}

// escape reads an escape sequence after its backslash.
func (r *literalReader) escape() rune {
	r.t.Helper()
	if hex, ok := strings.CutPrefix(r.rest, "u{"); ok {
		digits, after, _ := strings.Cut(hex, "}")
		v, err := strconv.ParseUint(digits, 16, 32)
		if err != nil {
			r.t.Fatalf(`bad escape \u{%.10s`, hex)
		}
		r.rest = after
		return rune(v)
	}
	for _, e := range []struct {
		name string
		char rune
	}{{`"`, '"'}, {`\`, '\\'}, {"n", '\n'}, {"r", '\r'}, {"t", '\t'}} {
		if after, ok := strings.CutPrefix(r.rest, e.name); ok {
			r.rest = after
			return e.char
		}
	}
	r.t.Fatalf(`unknown escape \%.5s`, r.rest)
	return 0
}

// checkMetadata checks the metadata of main.typ, first as a text and then as
// Typst understands it.
func checkMetadata(t *testing.T, out *Output, want pdfMetadata) {
	t.Helper()
	t.Run("reader", func(t *testing.T) {
		got, set := emittedMetadata(t, out)
		if wantSet := !reflect.DeepEqual(want, pdfMetadata{}); set != wantSet {
			t.Errorf("main.typ has a set document: %t, want %t", set, wantSet)
		}
		if !reflect.DeepEqual(got, want) {
			g, _ := json.Marshal(got)
			w, _ := json.Marshal(want)
			t.Errorf("metadata = %.2000s\nwant %.2000s", g, w)
		}
	})
	t.Run("typst", func(t *testing.T) {
		bin := typstBin(t)
		data, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		// The title is content; a title from a string is one text element.
		compile(t, bin, out, map[string]string{"want.json": string(data), "body.typ": `
#context {
  let want = json("want.json")
  let or-empty(v) = if v == none { () } else { v }
  let title = if document.title == none { none } else { document.title.at("text", default: document.title) }
  assert.eq(title, want.Title)
  assert.eq(document.author, or-empty(want.Author))
  assert.eq(document.keywords, or-empty(want.Keywords))
  assert.eq(document.date, auto)
}
`})
	})
}

// The generated main.typ with several authors and one keyword. The golden file of
// plain-bg has only a title. After a change of the layout of the file, review it
// and run go test ./internal/emit -run TestGoldenMetadata -update.
func TestGoldenMetadata(t *testing.T) {
	for _, name := range []string{"metadata", "plain-bg"} {
		t.Run(name, func(t *testing.T) {
			got := generated(t, emitProject(t, filepath.Join("..", "..", "testdata", "emit", name)), "main.typ")
			path := filepath.Join("..", "..", "testdata", "golden", "emit", name, "main.typ")
			if *update {
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("output differs from %s\ngot:\n%s\nwant:\n%s", path, got, want)
			}
		})
	}
}

// Each key that is set is emitted, and no other. author and keywords are arrays,
// also with one item.
func TestMetadataKeys(t *testing.T) {
	tests := []struct {
		name, yaml string
		want       pdfMetadata
	}{
		{"none", "language: en\n", pdfMetadata{}},
		{"name is not the title", "name: example\n", pdfMetadata{}},
		{"subtitle and date", "subtitle: S\ndate: 2026-12-23\n", pdfMetadata{}},
		{"null values", "title: ~\nauthor: ~\nkeywords: ~\n", pdfMetadata{}},
		{"empty lists", "author: []\nkeywords: []\n", pdfMetadata{}},
		{"title", "title: T\n", pdfMetadata{Title: ptr("T")}},
		{"title and empty lists", "title: T\nauthor: []\nkeywords: []\n", pdfMetadata{Title: ptr("T")}},
		{"one author as a string", "author: Petrov, Ivan\n", pdfMetadata{Author: []string{"Petrov, Ivan"}}},
		{"one author in a list", "author: [A]\n", pdfMetadata{Author: []string{"A"}}},
		{"several authors", "author: [B, A, C]\n", pdfMetadata{Author: []string{"B", "A", "C"}}},
		{"one keyword", "keywords: [k]\n", pdfMetadata{Keywords: []string{"k"}}},
		{"several keywords", "keywords: [b, a]\n", pdfMetadata{Keywords: []string{"b", "a"}}},
		{"all", "title: T\nsubtitle: S\nauthor: [A, B]\ndate: D\nkeywords: [k, l]\n",
			pdfMetadata{Title: ptr("T"), Author: []string{"A", "B"}, Keywords: []string{"k", "l"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { checkMetadata(t, emitPGM(t, tc.yaml), tc.want) })
	}
}

// Values from pgm.yml reach the metadata unchanged and are never read as Typst
// markup or code.
func TestINV_SRC_5_Metadata(t *testing.T) {
	values := []string{
		`"`, `\`, "#", "$", "*", "]", `a \" b`, `\\`, `\u{41}`, `\n`,
		`x"); #panic("y") \`, `", date: datetime.today(), title: "`, `#set document(title: "no")`,
		`] #panic("y") [`, "$x$ *b* _i_ <l> @r // c /* d */ = -- ...", "Енергия „въведение“ — Ѝ", "a, b; c", "  two  spaces  ",
	}
	for _, v := range values {
		t.Run(v, func(t *testing.T) {
			want := pdfMetadata{Title: &v, Author: []string{v}, Keywords: []string{v, v}}
			checkMetadata(t, emitPGM(t, want.yaml(t)), want)
		})
	}
}

// The same for random printable text (doc 08, INV-BE-1).
func TestINV_BE_1_Metadata(t *testing.T) {
	const n = 1000
	rnd := rand.New(rand.NewSource(49))
	var want pdfMetadata
	for i := 0; i < n; i++ {
		want.Author = append(want.Author, randomText(rnd))
		want.Keywords = append(want.Keywords, randomText(rnd))
	}
	title := strings.Join(want.Keywords, " ")
	want.Title = &title
	checkMetadata(t, emitPGM(t, want.yaml(t)), want)
}
