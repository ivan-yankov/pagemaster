package emit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 027: the data for {chapter} (D-22, doc 06). What the header
// prints is tested in internal/cli/page_test.go.

const chapterMark = "<pm-chapter>"

// The emitter writes `#metadata(<text>)<pm-chapter>` after each level-1 heading,
// also an unnumbered one and an appendix, and after no other heading. The text is
// always content, without emphasis and escaped like the heading (doc 08, Chapter
// text), so Typst applies smart quotes to it. Inline code, math and footnotes in headings are not emitted yet
// (TestNotEmittedYet), so their text for {chapter} is not tested here.
func TestChapterMetadata(t *testing.T) {
	const src = "alfa\n\n# Bravo *it* __**b *c***__ \\#x [y] \\*s\\* // = \"q\" {#sec:b}\n\n## Charlie\n\n# Delta {-}\n\n### Echo {-}\n\n{appendix}\n\n# Foxtrot\n\ngolf\n\n# See {@sec:b}\n"
	out := emitList(t, elementsConfig(t, ""), src)
	body := generated(t, out, "body.typ")

	headings := strings.Split(body, "#pm-heading(")
	if strings.Contains(headings[0], chapterMark) {
		t.Errorf("there is a %s before the first heading:\n%s", chapterMark, body)
	}
	for _, h := range headings[1:] {
		want := 0
		if strings.HasPrefix(h, "1") {
			want = 1
		}
		if n := strings.Count(h, chapterMark); n != want {
			t.Errorf("%d %s after this heading, want %d:\n#pm-heading(%s", n, chapterMark, want, h)
		}
	}

	for _, m := range chapterMetadata.FindAllString(body, -1) {
		if !strings.HasPrefix(m, "#metadata([") || !strings.HasSuffix(m, "])"+chapterMark) {
			t.Errorf("%s is not content", m)
		}
	}

	compile(t, typstBin(t), out, map[string]string{
		"body.typ": body + `
// The characters of plain text; anything else, such as emphasis, fails.
#let flat(c) = {
  assert.eq(type(c), content)
  if c == [ ] { " " }
  else if c.func() == smartquote { "\"" }
  else if c.has("children") { c.children.map(flat).join() }
  else { c.text }
}
#context {
  let values = query(<pm-chapter>).map(m => m.value)
  assert.eq(values.slice(0, -1).map(flat), ("Bravo it b c #x [y] *s* // = \"q\"", "Delta", "Foxtrot"))
  assert.eq(type(values.last()), content)
}
`,
	})
}

// A footnote in a level-1 heading is not repeated by the header, so the numbers of
// the footnotes do not shift (S0.10 of backlog 004). The emitter cannot write
// footnotes before task 031, so body.typ is written here in the form of doc 06.
func TestChapterKeepsFootnoteNumbers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "layout.yml")
	if err := os.WriteFile(path, []byte("layout: { header: { left: \"\", center: \"{chapter}\", right: \"\", first_page: same } }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	layout, err := config.LoadLayout(path)
	if err != nil {
		t.Fatal(err)
	}
	out := emitList(t, resolved(t, config.Layer{PGM: &config.PGM{Language: ptr("en")}, Layout: layout}), "alfa\n")
	compile(t, typstBin(t), out, map[string]string{
		"body.typ": `#import "pgm.typ": pm-p, pm-heading
#pm-p("body")[one#footnote[first]]

#pm-heading(1)[Alfa#footnote[second]]
#metadata([Alfa])<pm-chapter>

#pm-p("body")[two#footnote[third]]
#pagebreak()
#pm-p("body")[three#footnote[fourth]]
#context {
  let notes = query(footnote)
  assert.eq(notes.map(n => n.body), ([first], [second], [third], [fourth]))
  assert.eq(notes.map(n => counter(footnote).at(n.location()).first()), (1, 2, 3, 4))
}
`,
	})
}

// {pagebreak} is always a break and {pages} only on a page with content. The block
// after them has no gap before it, and they have no entry in the source map.
func TestPageDirectives(t *testing.T) {
	const src = "{pages format=roman start=007}\n\nalfa\n\n{pagebreak}\n{pagebreak}\n{pages start=1 format=arabic}\n\nbravo\n\n{pages format=roman start=2}\n\ncharlie\n"
	out := emitList(t, elementsConfig(t, ""), src)
	_, body, _ := strings.Cut(generated(t, out, "body.typ"), "\n")
	want := `
#pm-pages("I", 7)

#pm-p("body")[alfa]

#pagebreak()

#pagebreak()

#pm-pages("1", 1)

#pm-p("body")[bravo]

#pagebreak()

#pm-pages("I", 2)

#pm-p("body")[charlie]
`
	if body != want {
		t.Errorf("body.typ:\n%s\nwant:\n%s", body, want)
	}
	for i, line := range strings.Split("\n"+body, "\n") {
		if _, ok := out.SourceMap.Lookup(i + 1); ok != strings.HasPrefix(line, "#pm-p(") {
			t.Errorf("line %d, %q: in the source map = %t", i+1, line, ok)
		}
	}
}

// The texts of the header and the footer are data in resolved.typ. The metadata is
// literal text there, and a value that is not set still counts as configured.
func TestRunningTexts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "layout.yml")
	layoutYML := "layout:\n  header: { left: \"{title} \\\"#{date}\", center: \"\", right: \"{date}\" }\n  footer: { center: \"{author}, {page}\" }\n  page_numbering: { format: roman, start: 3 }\n"
	if err := os.WriteFile(path, []byte(layoutYML), 0o644); err != nil {
		t.Fatal(err)
	}
	layout, err := config.LoadLayout(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg := resolved(t, config.Layer{PGM: &config.PGM{Language: ptr("en"), Title: ptr("A \"b\""), Author: []string{"C", "D"}}, Layout: layout})
	got := generated(t, emitList(t, cfg, "alfa\n"), "resolved.typ")
	for _, want := range []string{
		"      left: (\"A \\\"b\\\"\", \" \\\"#\", \"\"),\n      center: (),\n      right: (\"\",),\n",
		"      center: (\"C, D\", \", \", (token: \"page\")),\n",
		"    page_numbering: (\n      format: \"I\",\n      start: 3,\n    ),\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("resolved.typ does not contain\n%s\nin\n%s", want, got)
		}
	}
}
