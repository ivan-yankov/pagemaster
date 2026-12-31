package md

import (
	"fmt"
	"strings"
	"testing"
)

// Tests for task 017: raw Typst blocks (doc 03, Raw Typst).

// raw is a raw Typst node with its text.
func raw(text string) []string { return node(fmt.Sprintf("RawTypst %q", text)) }

// Acceptance: a raw Typst block is kept verbatim.
func TestRawTypst(t *testing.T) {
	body := "#set text(red)  \n*a* _b_ $x$ \\$ &amp; [@k] [^1] {@eq:x}\n\n\t{toc}\n::: {.a}\n$$\n| a |\n![a](p)\n[^1]: n\n: c\n# H\n~~~\n"
	a := docOf(raw("a\n"))
	checkDivs(t, []divCase{
		{"verbatim", "```{=typst}\n" + body + "```\n", docOf(raw(body))},
		{"whitespace around the info string", "``` \t{=typst} \t\na\n```", a},
		{"tildes", "~~~{=typst}\na\n~~~", a},
		{"longer fence", "````{=typst}\n```\na\n````", docOf(raw("```\na\n"))},
		{"line ends kept", "```{=typst}\r\na\r\n\r\nb\r\n```\r\n", docOf(raw("a\r\n\r\nb\r\n"))},
		{"empty", "```{=typst}\n```", docOf(raw(""))},
		{"blank lines", "```{=typst}\n\n  \n```", docOf(raw("\n  \n"))},
		{"interrupts paragraph", "x\n```{=typst}\na\n```\ny", docOf(pText("x"), raw("a\n"), pText("y"))},

		{"language is code", "```typst\na\n```", docOf(node(`CodeBlock lang="typst" text="a\n"`))},
	})
	checkMathErrors(t, []mathErrCase{
		{"language before the braces is code", "```go {=typst}\na\n```", docOf(node(`CodeBlock lang="go" text="a\n"`)), at(codeCodeInfo, "1:1")},
	})
}

// Only container markers, container indentation and the fence's own
// indentation are removed. A tab that is only partly container indentation
// leaves the rest of its width as spaces, as in CommonMark.
func TestRawTypstContainers(t *testing.T) {
	checkDivs(t, []divCase{
		{"fence indentation", "  ```{=typst}\n    a\n  b\nc\n  ```", docOf(raw("  a\nb\nc\n"))},
		{"fence indented by four spaces", "    ```{=typst}\n      a\n    ```", docOf(raw("  a\n"))},
		{"fence indented by a tab", "\t```{=typst}\n\ta\n\t\tb\n\t```", docOf(raw("a\n\tb\n"))},
		{"in item", "- ```{=typst}\n  a\n    b\n\n  c\n  ```", docOf(item(raw("a\n  b\n\nc\n")))},
		{"tab after the item indentation", "- ```{=typst}\n  \ta\tb\n  ```", docOf(item(raw("\ta\tb\n")))},
		{"tab partly item indentation", "- ```{=typst}\n\ta\n  ```", docOf(item(raw("  a\n")))},
		{"two tabs in an ordered item", "1. ```{=typst}\n\t\ta\n   ```", docOf(node("List ordered start=1", node("ListItem", raw(" \ta\n"))))},
		{"in nested item", "- x\n  - ```{=typst}\n      a\n    ```", docOf(item(pText("x"), item(raw("  a\n"))))},
		{"in item, fence indented", "- x\n\n    ```{=typst}\n      a\n    ```", docOf(item(pText("x"), raw("  a\n")))},
		{"in quote", "> ```{=typst}\n> a\n>   b\n>\n> > c\n> ```", docOf(node("Blockquote", raw("a\n  b\n\n> c\n")))},
		{"tab in quote", "> ```{=typst}\n> \ta\n> ```", docOf(node("Blockquote", raw("\ta\n")))},
		{"in div", "::: {.a}\n```{=typst}\n:::\n```\n:::", docOf(node("Div {.a}", raw(":::\n")))},
	})
}

// An info string that starts with `{` but is not exactly `{=typst}` is an
// error at the fence, and the block stays a code block. Its language is the
// trimmed info string as written.
func TestRawTypstInfo(t *testing.T) {
	for _, info := range []string{"{=latex}", "{.python}", "{=Typst}", "{ =typst }", "{=typst", "{=typst}x", "{=typst} x", "{=typst}\tx", "{.python}\ttitle=x", "{=typst .a}", "{}", "{", `{=a\_b} &amp;  x`} {
		for _, end := range []string{"  ```\n", ""} {
			t.Run(fmt.Sprintf("%s closed=%v", info, end != ""), func(t *testing.T) {
				doc, _, errs := parseLabels(t, "x\n\n  ``` \t"+info+" \t\n  a\n"+end, "t.md")
				if got := strings.Join(divErrors(t, errs, "t.md"), ","); got != codeRaw+"@3:3" {
					t.Errorf("errors = %q, want %s@3:3", got, codeRaw)
				}
				want := docOf(pText("x"), node(fmt.Sprintf("CodeBlock lang=%q text=%q", info, "a\n")))
				if got := dumpDivs(doc, false); got != want {
					t.Errorf("got:\n%s\nwant:\n%s", got, want)
				}
			})
		}
	}
}

// A raw block still open at the end of its container or file is an error at
// its opening fence.
func TestRawTypstUnclosed(t *testing.T) {
	checkMathErrors(t, []mathErrCase{
		{"end of file", "x\n\n  ```{=typst}\n  a\n\n  b\n", docOf(pText("x"), raw("a\n\nb\n")), at(codeRaw, "3:3")},
		{"opening line only", "```{=typst}", docOf(raw("")), at(codeRaw, "1:1")},
		{"shorter fence", "````{=typst}\n```\n", docOf(raw("```\n")), at(codeRaw, "1:1")},
		{"other fence", "~~~{=typst}\n```\n", docOf(raw("```\n")), at(codeRaw, "1:1")},
		{"end of item", "- ```{=typst}\n  a\nb", docOf(item(raw("a\n")), pText("b")), at(codeRaw, "1:3")},
		{"end of quote", "> ```{=typst}\n> a\nb", docOf(node("Blockquote", raw("a\n")), pText("b")), at(codeRaw, "1:3")},
		// The other cases are in TestFencedCodeUnclosed.
		{"plain code has its own error", "```\na\n", docOf(node(`CodeBlock lang="" text="a\n"`)), at(codeCodeUnclosed, "1:1")},
	})
}
