package resolve

import (
	"fmt"
	"strings"
	"testing"
)

// continueCase is a document with an ordered list whose first item is
// "target". start is the wanted number of that item; 0 means it is not checked.
// errs are the wanted errors.
type continueCase struct {
	name  string
	src   string
	start int
	errs  []string
}

func runContinue(t *testing.T, tests []continueCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, res, errs := checkFiles(t, "", file("m.md", tc.src))
			wantPlaces(t, errs, tc.errs)
			wantHints(t, errs)
			if tc.start != 0 {
				if got := listStart(t, c, res); got != tc.start {
					t.Errorf("target list starts at %d, want %d", got, tc.start)
				}
			}
		})
	}
}

// Acceptance: {continue} continues the last earlier ordered list with the same
// parent and no heading in between; without predecessor it is E-NUM-CONTINUE
// (doc 05, Ordered lists and {continue}; D-36). Headings: TestINV_NUM_11.
func TestContinue(t *testing.T) {
	runContinue(t, []continueCase{
		{name: "typed number is ignored", src: "1) a\n2) b\n\nText.\n\n{continue}\n1) target\n", start: 3},
		{name: "without continue the typed start is used", src: "1) a\n2) b\n\nText.\n\n7) target\n", start: 7},
		{name: "continue directly after the list", src: "1) a\n{continue}\n1) target\n", start: 2},
		{name: "predecessor with a typed start", src: "5) a\n6) b\n\nText.\n\n{continue}\n1) target\n", start: 7},
		{name: "chain", src: "1) a\n\nT.\n\n{continue}\n1) b\n2) c\n\nT.\n\n{continue}\n1) target\n", start: 4},
		{name: "most recent list wins", src: "1) a\n2) b\n3) c\n\nT.\n\n1) d\n\nT.\n\n{continue}\n1) target\n", start: 2},
		{name: "after a heading", src: "# A\n\n1) a\n\nT.\n\n{continue}\n1) target\n", start: 2},

		{name: "nested list", src: "1) a\n\n   1) x\n   2) y\n\n   T.\n\n   {continue}\n   1) target\n", start: 3},
		{name: "nested list in between is skipped", src: "1) a\n   1) x\n   2) y\n   3) z\n2) b\n\nT.\n\n{continue}\n1) target\n", start: 3},

		{name: "no list before", src: "Text.\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:3:1", CodeContinue)}},
		{name: "only a bullet list before", src: "- a\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:3:1", CodeContinue)}},
		{name: "only a nested list before", src: "- a\n  1) x\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:4:1", CodeContinue)}},
		{name: "only the enclosing list before", src: "1) a\n\n   {continue}\n   1) target\n",
			errs: []string{at("m.md:3:4", CodeContinue)}},
	})
}

// The predecessor has the same parent: the same list item, div or blockquote,
// or the top level. Lists inside other blocks are never the predecessor.
func TestContinueParent(t *testing.T) {
	runContinue(t, []continueCase{
		{name: "different items, depth 2", src: "1) a\n   1) x\n2) b\n\n   {continue}\n   1) target\n",
			errs: []string{at("m.md:5:4", CodeContinue)}},
		{name: "different items, depth 3", src: "- a\n  - b\n    1) x\n  - c\n\n    {continue}\n    1) target\n",
			errs: []string{at("m.md:6:5", CodeContinue)}},
		{name: "list in a div in between", src: "1) a\n2) b\n\n::: {.note}\n1) x\n2) y\n3) z\n:::\n\n{continue}\n1) target\n", start: 3},
		{name: "list in a blockquote in between", src: "1) a\n2) b\n\n> 1) x\n> 2) y\n> 3) z\n\n{continue}\n1) target\n", start: 3},
		{name: "only a list in a div before", src: "::: {.note}\n1) x\n:::\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:5:1", CodeContinue)}},
		{name: "only a list outside the div before", src: "1) a\n\n::: {.note}\n{continue}\n1) target\n:::\n",
			errs: []string{at("m.md:4:1", CodeContinue)}},
		{name: "different divs", src: "::: {.note}\n1) x\n:::\n\n::: {.note}\n{continue}\n1) target\n:::\n",
			errs: []string{at("m.md:6:1", CodeContinue)}},
		{name: "within one div", src: "1) z\n\n::: {.note}\n1) a\n2) b\n\nT.\n\n{continue}\n1) target\n:::\n", start: 3},
		{name: "within one blockquote", src: "> 1) a\n> 2) b\n>\n> T.\n>\n> {continue}\n> 1) target\n", start: 3},
	})
}

// The next block after {continue}, with the same parent, must be an ordered
// list; at most one error is reported per {continue}.
func TestContinueNextBlock(t *testing.T) {
	runContinue(t, []continueCase{
		{name: "paragraph", src: "1) a\n\n{continue}\n\nText.\n\n1) b\n",
			errs: []string{at("m.md:3:1", CodeContinue)}},
		{name: "bullet list", src: "1) a\n\n{continue}\n- b\n",
			errs: []string{at("m.md:3:1", CodeContinue)}},
		{name: "another continue", src: "1) a\n\n{continue}\n{continue}\n1) target\n", start: 2,
			errs: []string{at("m.md:3:1", CodeContinue)}},
		{name: "nothing", src: "1) a\n\n{continue}\n",
			errs: []string{at("m.md:3:1", CodeContinue)}},
		{name: "end of the parent", src: "> 1) a\n>\n> {continue}\n\n1) b\n",
			errs: []string{at("m.md:3:3", CodeContinue)}},
		{name: "no predecessor and no list is one error", src: "{continue}\n\nText.\n",
			errs: []string{at("m.md:1:1", CodeContinue)}},
		{name: "footnote definition is not a block", src: "1) a[^1]\n\n{continue}\n\n[^1]: Note.\n\n1) target\n", start: 2},
	})

	t.Run("list in the next content file", func(t *testing.T) {
		c, res, errs := checkFiles(t, "", file("m.md", "1) a\n2) b\n\n{continue}\n"), file("n.md", "1) target\n"))
		wantPlaces(t, errs, nil)
		if got := listStart(t, c, res); got != 3 {
			t.Errorf("target list starts at %d, want 3", got)
		}
	})
}

// TestINV_NUM_11: every heading, of any level, numbered or not, clears the
// list history: a list that starts before the heading cannot be continued
// after it, so {continue} is E-NUM-CONTINUE.
func TestINV_NUM_11(t *testing.T) {
	tests := []continueCase{
		{name: "same level", src: "# A\n\n1) a\n\n# B\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:7:1", CodeContinue)}},
		{name: "higher level", src: "# A\n\n## A1\n\n1) a\n\n# B\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:9:1", CodeContinue)}},
		{name: "same level, not level 1", src: "# A\n\n## A1\n\n1) a\n\n## A2\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:9:1", CodeContinue)}},
		{name: "unnumbered heading", src: "# A\n\n1) a\n\n# B {-}\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:7:1", CodeContinue)}},
		{name: "deeper level", src: "# A\n\n1) a\n\n## A1\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:7:1", CodeContinue)}},
		{name: "deeper unnumbered heading", src: "# A\n\n1) a\n\n## A1 {-}\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:7:1", CodeContinue)}},
		{name: "list before the first heading", src: "1) a\n\n# A\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:5:1", CodeContinue)}},
		{name: "heading inside a div", src: "1) a\n\n::: {.note}\n## H\n:::\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:7:1", CodeContinue)}},
		{name: "heading inside the list", src: "1) a\n\n   ## H\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:5:1", CodeContinue)}},
		{name: "history starts again after the heading",
			src: "# A\n\n1) a\n2) b\n3) c\n\n# B\n\n1) d\n\nT.\n\n{continue}\n1) target\n", start: 2},
		{name: "history starts again after an unnumbered heading",
			src: "# A\n\n1) a\n2) b\n3) c\n\n## B {-}\n\n1) d\n\nT.\n\n{continue}\n1) target\n", start: 2},
		{name: "unnumbered heading inside a div", src: "1) a\n\n::: {.note}\n## H {-}\n:::\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:7:1", CodeContinue)}},
		{name: "labelled unnumbered heading", src: "1) a\n\n# H {#sec:h -}\n\n{continue}\n1) target\n",
			errs: []string{at("m.md:5:1", CodeContinue)}},
	}
	for level := 1; level <= 6; level++ {
		heading := strings.Repeat("#", level) + " H {-}"
		tests = append(tests,
			continueCase{name: fmt.Sprintf("unnumbered level %d", level),
				src:  "# A\n\n1) a\n\n" + heading + "\n\n{continue}\n1) target\n",
				errs: []string{at("m.md:7:1", CodeContinue)}},
			continueCase{name: fmt.Sprintf("unnumbered level %d in an appendix", level),
				src:  "{appendix}\n\n# A\n\n1) a\n\n" + heading + "\n\n{continue}\n1) target\n",
				errs: []string{at("m.md:9:1", CodeContinue)}})
	}
	runContinue(t, tests)

	t.Run("unnumbered heading in the next content file", func(t *testing.T) {
		_, _, errs := checkFiles(t, "", file("m.md", "1) a\n"), file("n.md", "# B {-}\n\n{continue}\n1) target\n"))
		wantPlaces(t, errs, []string{at("n.md:3:1", CodeContinue)})
	})
}

// TestINV_NUM_12: paragraphs, figures, equations or other blocks except
// headings between two lists do not break continuation.
func TestINV_NUM_12(t *testing.T) {
	blocks := []struct{ name, src string }{
		{"paragraph", "Text."},
		{"figure", "![C](a.png)"},
		{"equation", "$$ x $$"},
		{"table", "| a |\n|---|\n| b |\n\n: C"},
		{"code block", "```go\nx\n```"},
		{"raw Typst", "```{=typst}\nx\n```"},
		{"blockquote", "> q"},
		{"div", "::: {.note}\nx\n:::"},
		{"bullet list", "- x\n- y"},
		{"page break", "{pagebreak}"},
		{"several blocks", "Text.\n\n$$ x $$\n\n![C](a.png)\n\nText."},
	}
	var tests []continueCase
	for _, b := range blocks {
		tests = append(tests, continueCase{name: b.name,
			src: "# A\n\n1) a\n2) b\n\n" + b.src + "\n\n{continue}\n1) target\n", start: 3})
	}
	runContinue(t, tests)

	t.Run("content file boundary", func(t *testing.T) {
		c, res, errs := checkFiles(t, "", file("m.md", "1) a\n2) b\n"), file("n.md", "{continue}\n1) target\n"))
		wantPlaces(t, errs, nil)
		if got := listStart(t, c, res); got != 3 {
			t.Errorf("target list starts at %d, want 3", got)
		}
	})
}
