package resolve

import "testing"

// Tests for task 028: where a title page may stand (doc 03, Classes and keys; D-54).

// Acceptance: .titlepage is allowed at the top level of a content file, any number
// of times. In a list item, blockquote or div it is E-SRC-DIV-CLASS at its fence.
func TestTitlePagePlace(t *testing.T) {
	const title = "::: {.titlepage}\nx\n:::\n"
	runContext(t, []contextCase{
		{name: "top level", src: title},
		{name: "several, in two files", src: "a\n\n" + title + "\n" + title + "\n# b\n\n- c\n\n" + title, next: title + "\nd\n"},
		{name: "after a div", src: "::: {.note}\nx\n:::\n\n" + title},

		{name: "in a bullet item", src: "- a\n\n  ::: {.titlepage}\n  x\n  :::\n", want: []string{at("m.md:3:3", codeDivClass)}, text: []string{"titlepage"}},
		{name: "first in an ordered item", src: "1) ::: {.titlepage}\n   x\n   :::\n", want: []string{at("m.md:1:4", codeDivClass)}},
		{name: "in a blockquote", src: "> ::: {.titlepage}\n> x\n> :::\n", want: []string{at("m.md:1:3", codeDivClass)}},
		{name: "in a div", src: "::: {.note}\n" + title + ":::\n", want: []string{at("m.md:2:1", codeDivClass)}},
		{name: "in columns", src: "::: {.columns n=2}\n" + title + ":::\n", want: []string{at("m.md:2:1", codeDivClass)}},
		{name: "in a title page", src: "::: {.titlepage}\n" + title + ":::\n", want: []string{at("m.md:2:1", codeDivClass)}},
		{name: "in a div with a wrong class", src: "::: {.typo}\n" + title + ":::\n",
			want: []string{at("m.md:1:1", codeDivClass), at("m.md:2:1", codeDivClass)}},
		{name: "empty", src: "::: {.note}\n::: {.titlepage}\n:::\n:::\n", want: []string{at("m.md:2:1", codeDivClass)}},
		{name: "in the second file", src: "a\n", next: "- b\n\n  ::: {.titlepage}\n  x\n  :::\n", want: []string{at("n.md:3:3", codeDivClass)}},

		// Only the class name makes a title page, so a style based on it is a box.
		{name: "style based on titlepage", styles: testStyles + "  cover: { based_on: titlepage }\n",
			src: "- a\n\n  ::: {.cover}\n  x\n  :::\n"},
	})
}

// A misplaced title page keeps its style: its keys, and the directives in it, are
// checked like those of a title page at the top level.
func TestMisplacedTitlePageOtherChecks(t *testing.T) {
	class := at("m.md:3:3", codeDivClass)
	key := at("m.md:3:3", codeDivKey)
	item := func(attrs, line string) string {
		return "- a\n\n  ::: {.titlepage" + attrs + "}\n  " + line + "\n  :::\n"
	}
	const keep = testStyles + "  titlepage: { keep_together: true }\n"
	runContext(t, []contextCase{
		// Unlike for the other class errors, a key that the class does not use counts.
		{name: "unused key", src: item(" n=2", "x"), want: []string{class, key}},
		{name: "two unused keys", src: item(" n=2 k=v", "x"), want: []string{class, key, key}},
		{name: "repeated key", src: item(" n=2 n=3", "x"), want: []string{class, key}},
		{name: "unused key at the top level", src: "::: {.titlepage n=2}\nx\n:::\n", want: []string{at("m.md:1:1", codeDivKey)}},

		{name: "pagebreak", src: item("", "{pagebreak}"), want: []string{class, "m.md:4:3"}},
		// .columns cannot have been meant, so the columns are checked.
		{name: "colbreak without columns", src: item("", "{colbreak}"), want: []string{class, "m.md:4:3"}},
		{name: "colbreak with two columns", layout: twoColumns, src: item("", "{colbreak}"), want: []string{class}},
		{name: "colbreak in columns", src: "::: {.columns n=2}\n::: {.titlepage}\n{colbreak}\n:::\n:::\n", want: []string{at("m.md:2:1", codeDivClass)}},
		{name: "colbreak, keep_together", layout: twoColumns, styles: keep, src: item("", "{colbreak}"),
			want: []string{class, "m.md:4:3"}, text: []string{"", "keep_together"}},
		{name: "colbreak, keep_together, top level", layout: twoColumns, styles: keep, src: "::: {.titlepage}\n{colbreak}\n:::\n",
			want: []string{"m.md:2:1"}, text: []string{"keep_together"}},

		// More than one class is the usual class error, which is reported once.
		{name: "two classes", src: "- a\n\n  ::: {.titlepage .note n=2}\n  {colbreak}\n  :::\n", want: []string{class}},
	})
}
