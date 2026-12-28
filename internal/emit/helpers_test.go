package emit

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/project"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// plainProject is shared with the build tests of internal/cli.
var plainProject = filepath.Join("..", "..", "testdata", "emit", "plain-bg")

// emitProject runs the stages before the emitter on a project directory and
// emits it.
func emitProject(t *testing.T, dir string) *Output {
	t.Helper()
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := config.LoadLayout(filepath.Join(dir, "layout.yml"))
	if err != nil {
		t.Fatal(err)
	}
	styles, err := config.LoadStyles(filepath.Join(dir, "styles.yml"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := p.ParseContent()
	if err != nil {
		t.Fatal(err)
	}
	return emitContent(t, c, resolved(t, config.Layer{PGM: p.Config, Layout: layout, Styles: styles}))
}

// emitFiles parses Markdown files and emits them with the base configuration.
func emitFiles(t *testing.T, files ...md.File) *Output {
	t.Helper()
	return emitFilesWith(t, resolved(t, config.Layer{}), files...)
}

func emitFilesWith(t *testing.T, cfg *config.Resolved, files ...md.File) *Output {
	t.Helper()
	c, err := md.ParseFiles(files)
	if err != nil {
		t.Fatalf("the test source has source errors: %v", err)
	}
	return emitContent(t, c, cfg)
}

func emitContent(t *testing.T, c *md.Content, cfg *config.Resolved) *Output {
	t.Helper()
	for _, n := range c.Doc.Children {
		switch n.(type) {
		case *ir.Paragraph, *ir.Heading:
		default:
			t.Fatalf("%s: the test source has a %T; it must be plain paragraphs and headings", n.Position(), n)
		}
	}
	res, err := resolve.Check(c.Doc, c.Labels, nil, cfg, resolve.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return emitDoc(t, c.Doc, cfg, res)
}

func emitDoc(t *testing.T, doc *ir.Document, cfg *config.Resolved, res *resolve.Result) *Output {
	t.Helper()
	out, err := Typst(doc, cfg, res)
	if err != nil {
		t.Fatalf("Typst: %v", err)
	}
	return out
}

// resolved lays the project layer over the built-in base template.
func resolved(t *testing.T, layer config.Layer) *config.Resolved {
	t.Helper()
	cfg, err := config.Resolve(config.Layer{}, layer)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// generated returns the content of one generated file.
func generated(t *testing.T, out *Output, name string) string {
	t.Helper()
	for _, f := range out.Files {
		if f.Name == name {
			return string(f.Data)
		}
	}
	t.Fatalf("%s is not among the generated files", name)
	return ""
}

// typstBin returns the pinned Typst, or skips the test.
func typstBin(t *testing.T) string {
	t.Helper()
	bin, err := exec.LookPath("typst")
	if err != nil {
		t.Skipf("Typst is not installed; install version %s to run this test", typst.PinnedTypstVersion)
	}
	if _, err := typst.Verify(bin, false); err != nil {
		t.Skipf("Typst %s is needed to run this test: %v", typst.PinnedTypstVersion, err)
	}
	return bin
}

// compile writes the generated files, with some of them replaced, and compiles
// main.typ. A failed assertion in a replaced file fails the test. Only the fonts
// in fontPaths and the ones embedded in Typst are used.
func compile(t *testing.T, bin string, out *Output, replace map[string]string, fontPaths ...string) {
	t.Helper()
	_, err := typst.Compile(bin, typst.CompileOptions{
		Root: writeBuild(t, out, replace), FontPaths: fontPaths, IgnoreSystemFonts: true,
		Input: "build/main.typ", Output: "build/out.pdf",
	})
	var ce *typst.CompileError
	if errors.As(err, &ce) {
		t.Fatalf("Typst rejects the output:\n%s", ce.Stderr)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// writeBuild writes the generated files, with some of them replaced, to build/
// in a new directory and returns that directory.
func writeBuild(t *testing.T, out *Output, replace map[string]string) (root string) {
	t.Helper()
	root = t.TempDir()
	write := func(name, data string) {
		path := filepath.Join(root, "build", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range out.Files {
		write(f.Name, string(f.Data))
	}
	for name, data := range replace {
		write(name, data)
	}
	return root
}

// probeLibrary replaces pgm.typ. Its pm-p records what Typst understood of a
// paragraph as a string: anything but text shows up as <element>, and emphasis
// as in markedText.
const probeLibrary = `
#let plain-element(c) = {
  let f = repr(c.func())
  if f == "space" { " " }
  else if f == "smartquote" { if c.at("double", default: true) { "\"" } else { "'" } }
  else if f in ("text", "symbol") { c.text }
  else { "<" + f + ">" }
}
#let pm-text(weight: "regular", style: "normal", body) = {
  assert(weight in ("regular", "bold") and style in ("normal", "italic"))
  let bits = (if style == "italic" { 1 } else { 0 }) + (if weight == "bold" { 2 } else { 0 })
  [#metadata((emphasis: bits, body: [#body]))]
}
#let pm-underline(body) = [#metadata((emphasis: 4, body: [#body]))]
#let marked(st, s) = str.from-unicode(0xE000 + st) + s
// Every piece of text, after the mark of its emphasis.
#let pieces(c, st) = {
  let f = repr(c.func())
  if f == "metadata" { pieces(c.value.body, st.bit-or(c.value.emphasis)) }
  else if f == "sequence" { c.children.map(x => pieces(x, st)).join("", default: "") }
  else { marked(st, plain-element(c)) }
}
// Keeps only the marks where the emphasis of the text changes.
#let plain(c) = {
  let (out, current, next) = ("", 0, 0)
  for char in pieces(c, 0).codepoints() {
    let n = char.to-unicode() - 0xE000
    if n >= 0 and n < 8 { next = n; continue }
    if next != current { out += marked(next, ""); current = next }
    out += char
  }
  out
}
#let pm-p(..args) = [#metadata(plain(args.pos().last()))<probe>]
#let pm-heading = pm-p
#let pm-item = pm-p
`

var libraryImport = regexp.MustCompile(`(?m)^#import "pgm\.typ": (.+)$`)

// probeFor returns probeLibrary with a function that does nothing for every
// other name that body.typ imports; the probe is only for paragraphs, headings
// and items.
func probeFor(t *testing.T, body string) string {
	t.Helper()
	m := libraryImport.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("body.typ does not import the library:\n%s", body)
	}
	library := probeLibrary
	for _, name := range strings.Split(m[1], ",") {
		if name = strings.TrimSpace(name); !strings.Contains(probeLibrary, "#let "+name+"(") && !strings.Contains(probeLibrary, "#let "+name+" =") {
			library += "#let " + name + "(..args) = none\n"
		}
	}
	return library
}

// probeMain replaces main.typ and compares the paragraphs with want.json.
const probeMain = `
#include "body.typ"
#context {
  let space = regex("[ \t\n\r\u{b}\u{c}\u{85}\u{2028}\u{2029}]+")
  let got = query(<probe>).map(m => m.value.replace(space, " ").trim(" "))
  let want = json("want.json")
  assert.eq(got.len(), want.len(), message: "number of paragraphs")
  for (i, w) in want.enumerate() {
    if got.at(i) != w { panic("paragraph " + str(i), "got", got.at(i), "want", w) }
  }
}
`

// probeBody puts these in front of body.typ, so that the direct calls of the
// emitted markup (doc 08, Emission rules) are recorded and not drawn.
const probeBody = `#import "pgm.typ": pm-text as text, pm-underline as underline
`

// checkWithTypst compares the paragraphs of body.typ, as Typst reads them,
// with want.
func checkWithTypst(t *testing.T, bin string, out *Output, want []string) {
	t.Helper()
	norm := make([]string, len(want))
	for i, w := range want {
		norm[i] = normalise(w)
	}
	data, err := json.Marshal(norm)
	if err != nil {
		t.Fatal(err)
	}
	compile(t, bin, out, map[string]string{
		"pgm.typ": probeFor(t, generated(t, out, "body.typ")), "main.typ": probeMain, "want.json": string(data),
		"body.typ": probeBody + generated(t, out, "body.typ"),
	})
}

// spaces are the characters Typst reads as a space or a line end in markup.
// A run of them is one space, in Markdown and in Typst.
var spaces = regexp.MustCompile("[ \t\n\r\v\f\u0085\u2028\u2029]+")

func normalise(s string) string {
	return strings.Trim(spaces.ReplaceAllString(s, " "), " ")
}
