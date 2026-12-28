package emit

import (
	"regexp"
	"strings"
	"testing"
)

// The arguments that depend on the neighbours of a block (doc 08, How blocks are drawn). What
// they change on the page is tested in notes_place_test.go and places_test.go.
func TestNeighbourArguments(t *testing.T) {
	const keep = placeStyles + "  list_item: { keep_together: true }\n  code: { keep_together: true }\n" +
		"  note: { based_on: body, keep_with_next: true }\n  quote: { keep_with_next: true }\n"
	const note = "\n\n[^n]: x\n"
	for _, tc := range []struct {
		name, src string
		call      string // the start of the call
		want      string // its arguments of this kind, in order
	}{
		{"paragraph after a heading", "# a\n\nb\n", `#pm-p(`, "after-kept: true"},
		{"paragraph after a paragraph", "a\n\nb\n", `#pm-p(`, ""},
		{"paragraph after a page break", "# a\n\n{pagebreak}\n\nb\n", `#pm-p(`, ""},
		{"first paragraph in .columns", "a\n\n::: {.columns n=2}\nb\n\nc\n:::\n", `#pm-p("body", `, "after-kept: true"},
		{"paragraph after a div with keep_with_next", "::: {.note}\na\n:::\n\nb\n", `#pm-p("body"`, "after-kept: true"},
		{"paragraph in such a div", "::: {.note}\na\n\nb\n:::\n", `#pm-p("note"`, ""},
		{"paragraph after a quote with keep_with_next", "> a\n\nb\n", `#pm-p("body"`, "after-kept: true"},
		{"paragraph in such a quote", "> a\n>\n> b\n", `#pm-p("quote"`, ""},
		{"keep_together in the page flow", "a\n\n- b\n", `#pm-item(`, ""},
		{"keep_together after a heading", "# a\n\n- b\n", `#pm-item(`, "after-kept: true, cell: true"},
		{"keep_together in .columns", "::: {.columns n=2}\na\n\n- b\n:::\n", `#pm-item(`, "cell: true"},
		{"keep_together of code after a heading", "# a\n\n```\nb\n```\n", `#pm-code(`, "cell: true"},
		{"heading without a note", "# a\n\nb\n", `#pm-heading(`, ""},
		{"heading with a note", "# a[^n]\n\nb" + note, `#pm-heading(`, "reserve: 8pt"},
		{"heading with a note before a quote", "# a[^n]\n\n> b" + note, `#pm-heading(`, "reserve: 14pt"},
		{"heading with a note before a quote in .columns", "# a[^n]\n\n::: {.columns n=2}\n> b\n:::" + note, `#pm-heading(`, "reserve: 14pt"},
		{"heading with a note before an empty quote", "# a[^n]\n\n>\n\nb" + note, `#pm-heading(`, "reserve: 8pt"},
		{"heading with a note before raw Typst in a quote", "> # a[^n]\n>\n> ```{=typst}\n> b\n> ```" + note, `#pm-heading(`, "reserve: 8pt"},
		{"heading with a note at the end", "# a[^n]" + note, `#pm-heading(`, "reserve: 0pt"},
		{"heading with a note in .columns", "::: {.columns n=2}\n# a[^n]\n:::" + note, `#pm-heading(`, ""},
		{"figure without a note", "![a](a.png)\n", `#pm-figure(`, ""},
		{"figure with a note", "![a *b[^n]*](a.png)" + note, `#pm-figure(`, "whole: true"},
		{"figure with a note after a heading", "# a\n\n![b[^n]](a.png)" + note, `#pm-figure(`, ""},
		{"figure with a note in a div", "::: {.note}\n![b[^n]](a.png)\n:::" + note, `#pm-figure(`, ""},
		{"figure with a note in .columns", "::: {.columns n=2}\na\n\n![b[^n]](a.png)\n:::" + note, `#pm-figure(`, ""},
		{"figure with a note first in an item", "- ![b[^n]](a.png)" + note, `#pm-figure(`, ""},
		{"figure with a note later in an item", "- a\n\n  ![b[^n]](a.png)" + note, `#pm-figure(`, "whole: true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := generated(t, emitList(t, layoutConfig(t, keep, placeLayout), tc.src), "body.typ")
			_, call, ok := strings.Cut(body, "\n"+tc.call)
			if !ok {
				t.Fatalf("body.typ has no %s:\n%s", tc.call, body)
			}
			call, _, _ = strings.Cut(call, "\n")
			args := regexp.MustCompile(`(after-kept|cell|whole): true|reserve: [0-9.]+pt`).FindAllString(call, -1)
			if got := strings.Join(args, ", "); got != tc.want {
				t.Errorf("the arguments are %q, want %q: %s%s", got, tc.want, tc.call, call)
			}
		})
	}
}
