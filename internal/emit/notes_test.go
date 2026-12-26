package emit

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 031: footnotes in body.typ (doc 08, Emission rules; D-59). Where they are
// printed is tested in notes_place_test.go, and how in internal/cli/notes_test.go.

// wantNotes is Typst code that checks the native footnotes of a document: their texts, given
// as an array of strings, and that they have the numbers 1, 2, 3 and so on. A repeated
// table header refers to its note with a footnote that has a label as body.
func wantNotes(texts ...string) string {
	return `
#let note-text(c) = {
  if type(c) == str { c }
  else if type(c) == array { c.map(note-text).join("", default: "") }
  else if type(c) != content { "" }
  else if c == [ ] { " " }
  else if c.has("text") { note-text(c.text) }
  else { c.fields().values().map(note-text).join("", default: "") }
}
#context {
  let notes = query(footnote).filter(n => type(n.body) == content)
  assert.eq(notes.map(n => note-text(n.body).trim()), ` + stringArray(texts) + `)
  assert.eq(notes.map(n => counter(footnote).at(n.location()).first()), range(1, notes.len() + 1))
}
`
}

// noteCall is the call at a marker. The text of the note follows.
var noteCall = regexp.MustCompile(`#pm-note\(([0-9]+)\)\[`)

// A footnote is a call of pm-note directly at its marker, with a number of its own and the
// text of the note as markup.
func TestFootnoteCalls(t *testing.T) {
	const src = "alfa[^a](x), *bravo[^b]*\n\n- charlie [^c].\n\n[^a]: one *two* \\#x\n[^b]: three\n[^c]: `four`\n"
	body := generated(t, emitList(t, elementsConfig(t, ""), src), "body.typ")
	seen := map[string]bool{}
	for _, m := range noteCall.FindAllStringSubmatch(body, -1) {
		seen[m[1]] = true
	}
	if len(seen) != 3 {
		t.Errorf("the calls of pm-note have the numbers %v, want three different ones:\n%s", seen, body)
	}
	for _, want := range []string{
		`alfa#pm-note\([0-9]+\)\[one #text\(style: "italic"\)\[two\]; \\#x\];`,
		`bravo#pm-note\([0-9]+\)\[three\];?\]`,
		`charlie #pm-note\([0-9]+\)\[#raw\("four"\);\];`,
	} {
		if !regexp.MustCompile(want).MatchString(body) {
			t.Errorf("body.typ has no %s:\n%s", want, body)
		}
	}
	compile(t, typstBin(t), emitList(t, elementsConfig(t, ""), src), map[string]string{
		"body.typ": body + wantNotes("one two #x", "three", "four"),
	})
}

// A copy of a text has no call of pm-note: neither {chapter} nor the captions of {lof} and
// {lot} (doc 08, Footnotes and Chapter text).
func TestCopiesHaveNoFootnote(t *testing.T) {
	const src = "{lof}\n\n{lot}\n\n# Alfa[^a] `b \"c\"  d` *echo*[^a2]\n\n![bravo[^b] `x`](a.png)\n\n| h[^h] |\n|---|\n\n: charlie[^c]\n\n" +
		"[^a]: one\n[^a2]: two\n[^b]: three\n[^h]: four\n[^c]: five\n"
	body := generated(t, emitList(t, elementsConfig(t, ""), src), "body.typ")
	if n := len(noteCall.FindAllString(body, -1)); n != 5 {
		t.Errorf("%d calls of pm-note, want one for each of the 5 notes:\n%s", n, body)
	}
	for _, want := range []string{
		`#pm-lof(([bravo #raw("x");],))`,
		`#pm-lot(([charlie],))`,
		// Inline code is a string, so that its quotes and spaces stay as written.
		`#metadata([Alfa #"b \"c\"  d"; echo])<pm-chapter>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body.typ has no %s:\n%s", want, body)
		}
	}
}

// The calls for footnotes, inline code and code blocks. The golden file is written with
// -update when the feature exists; review it then.
func TestGoldenFootnotesAndCode(t *testing.T) {
	const src = "{toc}\n\n{lof}\n\n# Alfa[^a] `code`\n\nbravo[^b] `a\"b\\c` *it `x`*\n\n- charlie[^c]\n\n  ![delta[^d]](a.png)\n\n" +
		"- ```python\n  if x:\n  \treturn \"y\"\n\n  z\n  ```\n\n## Echo[^e]\n\n```nolang\n#x\n```\n\n::: {.columns n=2}\nfoxtrot[^f]\n\n```\nplain\n```\n:::\n\n" +
		"::: {.titlepage}\ngolf[^g]\n:::\n\n| h[^h] |\n|---|\n| `t` |\n\n: hotel[^i]\n\n" +
		"[^a]: 1\n[^b]: *2* `c`\n[^c]: 3\n[^d]: 4\n[^e]: 5\n[^f]: 6\n[^g]: 7\n[^h]: 8\n[^i]: 9\n"
	out := emitContentFile(t, elementsConfig(t, ""), "main.md", src)
	goldenFile(t, filepath.Join("..", "..", "testdata", "golden", "emit", "footnotes-code", "body.typ"), generated(t, out, "body.typ"))
}

// INV-BE-8: a node in a footnote that cannot be emitted is reported once and in document
// order, also when the text with the note is copied to {lof} or {chapter}.
func TestINV_BE_8_Footnotes(t *testing.T) {
	first, second, third := srcPos("main.md", 9, 7), srcPos("main.md", 9, 9), srcPos("main.md", 11, 7)
	pos := srcPos("main.md", 1, 1)
	note := func(child ir.Node) *ir.Footnote {
		return &ir.Footnote{Pos: pos, ID: "a", Children: []ir.Node{textNode(pos), child}}
	}
	wantUnsupported(t, []ir.Node{
		&ir.Directive{Pos: pos, Name: "lof"},
		&ir.Heading{Pos: pos, Level: 1, Children: []ir.Node{textNode(pos), note(unknownNode{first})}},
		&ir.Paragraph{Pos: pos, Children: []ir.Node{textNode(pos), note(&ir.Emphasis{Pos: pos, Children: []ir.Node{unknownNode{second}}})}},
		&ir.Figure{Pos: pos, Path: "a.png", Caption: &ir.Caption{Pos: pos, Children: []ir.Node{textNode(pos), note(unknownNode{third})}}},
	}, first, second, third)
}

// INV-BE-1: the text of a footnote is never markup.
func TestINV_BE_1_Footnotes(t *testing.T) {
	out := emitList(t, resolved(t, config.Layer{}), "alfa[^a]\n\n[^a]: "+hostileSrc+"\n")
	body := generated(t, out, "body.typ")
	at := noteCall.FindStringIndex(body)
	if at == nil {
		t.Fatalf("body.typ has no call of pm-note:\n%s", body)
	}
	got, _, err := readMarkup(body[at[1]:])
	if err != nil {
		t.Fatal(err)
	}
	if normalise(got) != normalise(hostileText) {
		t.Errorf("the note is\n%q, want\n%q", normalise(got), normalise(hostileText))
	}
}
