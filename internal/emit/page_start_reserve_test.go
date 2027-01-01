package emit

import (
	"fmt"
	"strings"
	"testing"
)

// A heading with a note directly before a page start has no reserve, because no text follows it on
// its page (spike/069-page-starts). Every other heading with a note keeps its reserve.
func TestPageStartReserve(t *testing.T) {
	const none, gap = "reserve: false", "pt"
	for _, tc := range []struct{ name, src, want string }{
		{"before a page start", "## x[^n]\n\n# a\n", none},
		{"blocks between that print nothing", "## x[^n]\n\n::: {.note}\n:::\n\n{appendix}\n\n# a\n", none},
		{"last in a list", "- b\n- c\n\n  - d\n\n    ## x[^n]\n\n# a\n", none},
		{"starts a page itself", "b\n\n# x[^n]\n\n# a\n", none},

		{"text between", "## x[^n]\n\nb\n\n# a\n", gap},
		{"heading of another level between", "## x[^n]\n\n## b\n\n# a\n", gap},
		{"not last in its item", "- b\n\n  ## x[^n]\n\n  c\n\n# a\n", gap},
		{"not in the last item", "- b\n\n  ## x[^n]\n- c\n\n# a\n", gap},
		{"text after the list", "- b\n\n  ## x[^n]\n\nc\n\n# a\n", gap},
		{"in a div", "::: {.note}\n## x[^n]\n:::\n\n# a\n", gap},
		{"in a block quote", "> ## x[^n]\n\n# a\n", gap},
		{"before {pagebreak}", "## x[^n]\n\n{pagebreak}\n\n# a\n", gap},
		{"before a div with a heading", "## x[^n]\n\n::: {.note}\n# a\n:::\n", gap},
		{"end of the document", "## x[^n]\n", gap},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := emittedFor(t, "body.typ", "layout: { page_start_levels: [1] }\n", tc.src+"\n[^n]: note\n")
			_, args, ok := strings.Cut(body, ", reserve: ")
			args, _, _ = strings.Cut(args, ")")
			if !ok || strings.Count(body, "reserve: ") != 1 || !strings.HasSuffix("reserve: "+args, tc.want) {
				t.Errorf("the reserve is %q, want one that ends in %q:\n%s", args, tc.want, body)
			}
		})
	}
}

// With the reserve, a heading before a page start went to a page of its own, or its note went on
// on an extra page, although both fit. Here they fit in every copy.
func TestPageStartReserveWastesNoSpace(t *testing.T) {
	const copies = 21
	for _, tc := range []struct {
		name, block string
		noteWords   int
		first, last float64 // heights of the filler in pt
	}{
		{"short note", "## MkIh x NOTE {-}", 3, 190, 245},
		{"note of four lines", "## MkIh x NOTE {-}", 32, 150, 212},
		{"in a list item, short note", "- MkIk x\n\n  ## MkIh x NOTE {-}", 3, 173, 228},
		{"in a list item, note of four lines", "- MkIk x\n\n  ## MkIh x NOTE {-}", 32, 135, 195},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var src strings.Builder
			for i := range copies {
				height := tc.first + float64(i)*(tc.last-tc.first)/(copies-1)
				text := fmt.Sprintf("Fill%.2f\n\nMkIe x\n\n%s\n\n# MkIa x {-}\n\n[^nI]: MkIn %s MkIo\n\n{pagebreak}\n\n", height, tc.block, words(i, tc.noteWords))
				text = strings.ReplaceAll(strings.ReplaceAll(text, "NOTE", "MkIm[^nI]"), "MkI", fmt.Sprintf("Mk%d", i))
				src.WriteString(strings.ReplaceAll(text, "[^nI]", fmt.Sprintf("[^n%d]", i)))
			}
			places := placesOf(t, emitList(t, layoutConfig(t, placeStyles, placeLayout+"  page_start_levels: [1]\n"), src.String()))
			for i := range copies {
				page := func(mark string) int { return places.one(t, fmt.Sprint(i)+mark).page }
				want := 2*i + 1
				for _, mark := range []string{"e", "h", "m", "n", "o"} {
					if page(mark) != want {
						t.Errorf("copy %d: Mk%s is on page %d, want %d", i, mark, page(mark), want)
					}
				}
				if page("a") != want+1 {
					t.Errorf("copy %d: the page start is on page %d, want %d", i, page("a"), want+1)
				}
			}
		})
	}
}
