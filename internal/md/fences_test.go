package md

import (
	"fmt"
	"strings"
	"testing"
)

// INV-SRC-8 (task 045): from each content line of a fenced block as many
// columns of leading whitespace are removed as the opening fence has inside
// its container. Ordinary code and raw Typst give the same text. FENCE in a
// source stands for the opening fence with its info string.
func TestINV_SRC_8_FenceContent(t *testing.T) {
	top := func(code []string) string { return docOf(code) }
	inItem := func(code []string) string { return docOf(item(code)) }
	afterA := func(code []string) string { return docOf(item(pText("a"), code)) }
	tests := []struct {
		name, src, text string
		doc             func(code []string) string
	}{
		{"same tab", "\tFENCE\n\tx\n\t```\n", "x\n", top},
		{"deeper by a tab", "\tFENCE\n\t\tx\n\t```\n", "\tx\n", top},
		{"deeper by spaces", "\tFENCE\n\t  x\n\t```\n", "  x\n", top},
		{"less indented", "\tFENCE\n  x\ny\n\t```\n", "x\ny\n", top},
		{"four spaces", "\tFENCE\n    x\n\t```\n", "x\n", top},
		{"six spaces", "\tFENCE\n      x\n\t```\n", "  x\n", top},
		{"spaces and a tab to the same column", "\tFENCE\n  \tx\n\t```\n", "x\n", top},
		{"later tabs kept", "\tFENCE\n\tx\ty\n\t```\n", "x\ty\n", top},
		{"blank lines", "\tFENCE\n\n\t\n  \n\t  \n\tx\n\t```\n", "\n\n\n  \nx\n", top},
		{"two tabs", "\t\tFENCE\n\t\tx\n\ty\n\t\t\tz\n\t\t```\n", "x\ny\n\tz\n", top},
		{"space and tab before the fence", " \tFENCE\n\tx\n\t```\n", "x\n", top},
		{"spaces before the fence, tab before the text", "  FENCE\n\tx\n  ```\n", "  x\n", top},
		{"four spaces before the fence, tab before the text", "    FENCE\n\tx\n    ```\n", "x\n", top},

		{"tab in item", "- a\n\n\tFENCE\n\tx\n\t\ty\n  z\n\t```\n", "x\n\ty\nz\n", afterA},
		{"two tabs in item", "- a\n\n\t\tFENCE\n\t\tx\n\ty\n\t\t```\n", "x\ny\n", afterA},
		{"tab in ordered item", "1. a\n\n\tFENCE\n\tx\n\t\ty\n\t```\n", "x\n\ty\n", func(code []string) string {
			return docOf(node("List ordered start=1", node("ListItem", pText("a"), code)))
		}},
		{"on the marker line, tab partly item indentation", "- FENCE\n\tx\n  ```\n", "  x\n", inItem},
		{"on the marker line, whitespace line", "- FENCE\n    \n  x\n  ```\n", "  \nx\n", inItem},
		{"in div", "::: {.a}\n\tFENCE\n\tx\n\t\ty\n  z\n\t```\n:::\n", "x\n\ty\nz\n", func(code []string) string {
			return docOf(node("Div {.a}", code))
		}},
		{"in quote", "> \tFENCE\n> \tx\n> \t\ty\n> \t```\n", "x\n\ty\n", func(code []string) string {
			return docOf(node("Blockquote", code))
		}},
	}
	for _, tc := range tests {
		for _, kind := range []struct {
			name, info string
			node       []string
		}{
			{"code", "", node(fmt.Sprintf("CodeBlock lang=\"\" text=%q", tc.text))},
			{"raw", rawInfo, raw(tc.text)},
		} {
			t.Run(tc.name+", "+kind.name, func(t *testing.T) {
				src := strings.ReplaceAll(tc.src, "FENCE", "```"+kind.info)
				if got, want := dumpDivs(mustParse(t, src, "t.md"), false), tc.doc(kind.node); got != want {
					t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", src, got, want)
				}
			})
		}
	}

	t.Run("CRLF", func(t *testing.T) {
		got := dump(mustParse(t, "\t```\r\n\tx\r\n\t\ty\r\n\t```\r\n", "t.md"), false)
		want := dump(mustParse(t, "```\r\nx\r\n\ty\r\n```\r\n", "t.md"), false)
		if got != want {
			t.Errorf("got:\n%s\nwant, as without the tab:\n%s", got, want)
		}
	})
}
