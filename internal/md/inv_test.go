package md

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Invariant tests for task 012 (doc 03, Dialect rules).

// INV-SRC-1. Acceptance: leading spaces or a tab never create a code block.
func TestINV_SRC_1(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string // expected dump without positions; "" checks only "no code"
	}{
		{"four spaces", "    code", lines(
			"Document",
			"  Paragraph",
			"    Text \"code\"")},
		{"eight spaces", "        code", lines(
			"Document",
			"  Paragraph",
			"    Text \"code\"")},
		{"one tab", "\tcode", lines(
			"Document",
			"  Paragraph indent",
			"    Text \"code\"")},
		{"two tabs", "\t\tcode", ""},
		{"after paragraph", "para\n\n    code", lines(
			"Document",
			"  Paragraph",
			"    Text \"para\"",
			"  Paragraph",
			"    Text \"code\"")},
		{"two indented lines", "    x := 1\n    y := 2", ""},
		{"inside list item", "- item\n\n        code", lines(
			"Document",
			"  List bullet",
			"    ListItem",
			"      Paragraph",
			"        Text \"item\"",
			"      Paragraph",
			"        Text \"code\"")},
		{"inside blockquote", ">     code", lines(
			"Document",
			"  Blockquote",
			"    Paragraph",
			"      Text \"code\"")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc := mustParse(t, tc.src, "t.md")
			if n := countCode(doc); n != 0 {
				t.Errorf("got %d code block(s), want 0 (INV-SRC-1)\n%s", n, dump(doc, false))
			}
			if tc.want == "" {
				return
			}
			if got := dump(doc, false); got != tc.want {
				t.Errorf("IR mismatch\ngot:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

// INV-SRC-2. Acceptance: a single leading TAB sets the first-line-indent
// flag; spaces do not. Leading whitespace never reaches the text.
func TestINV_SRC_2(t *testing.T) {
	tests := []struct {
		name   string
		src    string
		indent []bool // per top-level paragraph, in order
	}{
		{"no indent", "text", []bool{false}},
		{"one space", " text", []bool{false}},
		{"three spaces", "   text", []bool{false}},
		{"four spaces", "    text", []bool{false}},
		{"eight spaces", "        text", []bool{false}},
		{"one tab", "\ttext", []bool{true}},
		{"tab on second paragraph", "text\n\n\ttext", []bool{false, true}},
		{"tab on first paragraph only", "\ttext\n\ntext", []bool{true, false}},
		{"spaces then tab paragraph", "    text\n\n\ttext", []bool{false, true}},
		// Leading whitespace ending in a TAB sets the flag (doc 03).
		{"two tabs", "\t\ttext", []bool{true}},
		{"space then tab", " \ttext", []bool{true}},
		{"three spaces then tab", "   \ttext", []bool{true}},
		{"tab then space", "\t text", []bool{false}},
		{"two spaces", "  text", []bool{false}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc := mustParse(t, tc.src, "t.md")
			if len(doc.Children) != len(tc.indent) {
				t.Fatalf("got %d top-level blocks, want %d\n%s", len(doc.Children), len(tc.indent), dump(doc, false))
			}
			for i, c := range doc.Children {
				p, ok := c.(*ir.Paragraph)
				if !ok {
					t.Fatalf("block %d is %T, want *ir.Paragraph\n%s", i, c, dump(doc, false))
				}
				if p.Indent != tc.indent[i] {
					t.Errorf("block %d: Indent = %v, want %v", i, p.Indent, tc.indent[i])
				}
				want := lines("Paragraph", "  Text \"text\"")
				if p.Indent {
					want = lines("Paragraph indent", "  Text \"text\"")
				}
				if got := dump(p, false); got != want {
					t.Errorf("block %d: leading whitespace reached the IR\ngot:\n%s\nwant:\n%s", i, got, want)
				}
			}
		})
	}

	// Containers. Whitespace is counted from the line start or after the
	// blockquote marker (`>` and one optional space). It may place the
	// paragraph inside a list item and also set the flag. The first block of an
	// item never gets it, on the marker line or below it.
	nested := []struct {
		name string
		src  string
		want string
	}{
		{"tab paragraph in list item", "- item\n\n\tText", lines(
			"Document",
			"  List bullet",
			"    ListItem",
			"      Paragraph",
			"        Text \"item\"",
			"      Paragraph indent",
			"        Text \"Text\"")},
		{"two tabs paragraph in list item", "- item\n\n\t\tText", lines(
			"Document",
			"  List bullet",
			"    ListItem",
			"      Paragraph",
			"        Text \"item\"",
			"      Paragraph indent",
			"        Text \"Text\"")},
		{"tab paragraph in ordered item", "1. item\n\n\tText", lines(
			"Document",
			"  List ordered start=1",
			"    ListItem",
			"      Paragraph",
			"        Text \"item\"",
			"      Paragraph indent",
			"        Text \"Text\"")},
		{"spaces paragraph in list item", "- item\n\n  Text", lines(
			"Document",
			"  List bullet",
			"    ListItem",
			"      Paragraph",
			"        Text \"item\"",
			"      Paragraph",
			"        Text \"Text\"")},
		{"tab after bullet marker", "-\tText", lines(
			"Document",
			"  List bullet",
			"    ListItem",
			"      Paragraph",
			"        Text \"Text\"")},
		{"tab after ordered marker", "1.\tText", lines(
			"Document",
			"  List ordered start=1",
			"    ListItem",
			"      Paragraph",
			"        Text \"Text\"")},
		{"tab paragraph below a bullet marker", "-\n\tText", docOf(item(pText("Text")))},
		{"tab paragraph below an ordered marker", "1.\n\tText", docOf(
			node("List ordered start=1", node("ListItem", pText("Text"))))},
		{"tab paragraph below a marker in blockquote", "> -\n> \tText", docOf(node("Blockquote", item(pText("Text"))))},
		{"tab paragraphs below a marker", "-\n\ta\n\n\tb", docOf(
			item(pText("a"), node("Paragraph indent", txt("b"))))},
		{"tab paragraph after a heading in an item", "- # h\n\n\tb", docOf(
			item(node("Heading level=1", txt("h")), node("Paragraph indent", txt("b"))))},
		{"tab in blockquote", "> \tx", lines(
			"Document",
			"  Blockquote",
			"    Paragraph indent",
			"      Text \"x\"")},
		{"tab directly after the blockquote marker", ">\tx", docOf(
			node("Blockquote", node("Paragraph indent", txt("x"))))},
		{"tab paragraph after a nested list", "- a\n\n\t- b\n\n\tText", docOf(
			item(pText("a"), item(pText("b")), node("Paragraph indent", txt("Text"))))},
		{"tab paragraph in list item in blockquote", "> - a\n>\n> \tText", docOf(
			node("Blockquote", item(pText("a"), node("Paragraph indent", txt("Text")))))},
		{"spaces in blockquote", ">   x", lines(
			"Document",
			"  Blockquote",
			"    Paragraph",
			"      Text \"x\"")},
		{"tab on second blockquote paragraph", "> a\n>\n> \tb", lines(
			"Document",
			"  Blockquote",
			"    Paragraph",
			"      Text \"a\"",
			"    Paragraph indent",
			"      Text \"b\"")},
	}
	for _, tc := range nested {
		t.Run(tc.name, func(t *testing.T) {
			doc := mustParse(t, tc.src, "t.md")
			if got := dump(doc, false); got != tc.want {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", tc.src, got, tc.want)
			}
		})
	}
}

// INV-SRC-3. Acceptance: list nesting is read from structure; whitespace
// indentation does not change the IR. Every variant in a group must give
// the same tree (positions aside) as the stated expectation.
func TestINV_SRC_3(t *testing.T) {
	bulletTree := lines(
		"Document",
		"  List bullet",
		"    ListItem",
		"      Paragraph",
		"        Text \"a\"",
		"      List bullet",
		"        ListItem",
		"          Paragraph",
		"            Text \"b\"",
		"          List bullet",
		"            ListItem",
		"              Paragraph",
		"                Text \"c\"",
		"    ListItem",
		"      Paragraph",
		"        Text \"d\"")
	orderedTree := lines(
		"Document",
		"  List ordered start=1",
		"    ListItem",
		"      Paragraph",
		"        Text \"a\"",
		"      List ordered start=1",
		"        ListItem",
		"          Paragraph",
		"            Text \"b\"",
		"    ListItem",
		"      Paragraph",
		"        Text \"c\"")
	flatTree := lines(
		"Document",
		"  List bullet",
		"    ListItem",
		"      Paragraph",
		"        Text \"a\"",
		"    ListItem",
		"      Paragraph",
		"        Text \"b\"")
	bodyTree := lines(
		"Document",
		"  List bullet",
		"    ListItem",
		"      Paragraph",
		"        Text \"a\"",
		"      Paragraph",
		"        Text \"more\"",
		"    ListItem",
		"      Paragraph",
		"        Text \"b\"")
	tests := []struct {
		name     string
		want     string
		variants map[string]string
	}{
		{"bullet nesting", bulletTree, map[string]string{
			"two spaces":  "- a\n  - b\n    - c\n- d",
			"four spaces": "- a\n    - b\n        - c\n- d",
			"tabs":        "- a\n\t- b\n\t\t- c\n- d",
		}},
		{"ordered nesting", orderedTree, map[string]string{
			"three spaces": "1. a\n   1. b\n2. c",
			"four spaces":  "1. a\n    1. b\n2. c",
			"tab":          "1. a\n\t1. b\n2. c",
		}},
		{"top-level indent", flatTree, map[string]string{
			"none":         "- a\n- b",
			"one space":    " - a\n - b",
			"three spaces": "   - a\n   - b",
			"four spaces":  "    - a\n    - b",
			"eight spaces": "        - a\n        - b",
			"tab":          "\t- a\n\t- b",
			"mixed":        "\t- a\n- b",
		}},
		{"indented top level with nesting", lines(
			"Document",
			"  List bullet",
			"    ListItem",
			"      Paragraph",
			"        Text \"a\"",
			"      List bullet",
			"        ListItem",
			"          Paragraph",
			"            Text \"b\""), map[string]string{
			"none":        "- a\n  - b",
			"tabs":        "\t- a\n\t\t- b",
			"four spaces": "    - a\n        - b",
		}},
		{"item body paragraph", bodyTree, map[string]string{
			"aligned":    "- a\n\n  more\n- b",
			"six spaces": "- a\n\n      more\n- b",
		}},
	}
	for _, tc := range tests {
		for vname, src := range tc.variants {
			t.Run(tc.name+"/"+vname, func(t *testing.T) {
				doc := mustParse(t, src, "t.md")
				if got := dump(doc, false); got != tc.want {
					t.Errorf("IR depends on whitespace (INV-SRC-3)\nsource: %q\ngot:\n%s\nwant:\n%s", src, got, tc.want)
				}
			})
		}
	}
}

// INV-SRC-3, INV-SRC-8: a list whose marker is indented by one to three columns
// gives the same IR as the list without the indentation. The content column of
// an item counts the indentation of its marker once.
func TestINV_SRC_3_IndentedMarker(t *testing.T) {
	orderedItem := func(children ...[]string) []string {
		return node("List ordered start=1", node("ListItem", children...))
	}
	checkDivs(t, []divCase{
		{"paragraph in an ordered item", " 1. a\n\n    b", docOf(orderedItem(pText("a"), pText("b")))},
		{"list in an ordered item", "   1) a\n      - c", docOf(orderedItem(pText("a"), item(pText("c"))))},
		{"paragraph in a bullet item", " - a\n\n   b", docOf(item(pText("a"), pText("b")))},
	})

	same := func(t *testing.T, src, ref string) {
		t.Helper()
		got, want := dump(mustParse(t, src, "t.md"), false), dump(mustParse(t, ref, "t.md"), false)
		if got != want {
			t.Errorf("the indentation changes the IR\nsource: %q\ngot:\n%s\nwant (as %q):\n%s", src, got, ref, want)
		}
	}
	// M is the marker with its space, C the same number of spaces.
	bodies := []struct{ name, src string }{
		{"paragraph", "Ma\n\nCb\n"},
		{"paragraph, one column less", "Ma\n\nB\n"},
		{"list", "Ma\nC- b\n"},
		{"list after a blank line", "Ma\n\nC1. b\n\nCc\n"},
		{"three levels", "Ma\nC- b\n\nC  c\n\nC  1) d\n\nC     e\n\nC  f\n\nCg\n"},
		{"several items", "Ma\n\nCb\nMc\nC- d\nMe\n\nCf\n\ng\n"},
		{"item below its marker", "M\nCa\n\nCb\n"},
		{"code", "Ma\n\nC```\nC  x\nC```\n\nCb\n"},
	}
	for _, marker := range []string{"- ", "* ", "1. ", "1) ", "10. ", "-   "} {
		column := strings.Repeat(" ", len(marker))
		for _, b := range bodies {
			ref := strings.NewReplacer("M", marker, "C", column, "B", column[1:]+"b").Replace(b.src)
			for indent := 1; indent <= 3; indent++ {
				for _, in := range []struct{ name, outer string }{
					{"", ""}, {" in an item", "  "}, {" in a blockquote", "> "},
				} {
					t.Run(fmt.Sprintf("%s/%q by %d%s", b.name, marker, indent, in.name), func(t *testing.T) {
						src, want := prefixLines(ref, in.outer+strings.Repeat(" ", indent)), prefixLines(ref, in.outer)
						if in.outer == "  " {
							src, want = "- x\n\n"+src, "- x\n\n"+want
						}
						same(t, src, want)
					})
				}
			}
		}
	}

	// In an item, a TAB up to the marker can be only one to three columns wide.
	for _, tc := range []struct{ name, marker, tab string }{
		{"one column", "1. ", "\t"}, {"two columns", "- ", "\t"}, {"three columns", "100. ", "\t\t"},
		{"a space and a tab", "- ", "  \t"},
	} {
		column := strings.Repeat(" ", len(tc.marker))
		for _, inner := range []string{"- ", "1. "} {
			body := "T" + inner + "b\n\nT" + strings.Repeat(" ", len(inner)) + "c\n\nT" + strings.Repeat(" ", len(inner)) + "- d\n\n" +
				// One column less than the text of the inner item: in the outer item.
				"T" + strings.Repeat(" ", len(inner)-1) + "e\n"
			t.Run("tab/"+tc.name+"/"+inner, func(t *testing.T) {
				same(t, tc.marker+"a\n\n"+strings.ReplaceAll(body, "T", tc.tab), tc.marker+"a\n\n"+strings.ReplaceAll(body, "T", column))
			})
		}
	}
}

// prefixLines puts prefix in front of every line, without trailing spaces on
// empty lines.
func prefixLines(src, prefix string) string {
	var b strings.Builder
	for _, line := range strings.SplitAfter(src, "\n") {
		switch line {
		case "":
		case "\n":
			b.WriteString(strings.TrimRight(prefix, " ") + line)
		default:
			b.WriteString(prefix + line)
		}
	}
	return b.String()
}

// INV-SRC-4. Acceptance: `1.` and `1)` give identical IR, positions
// included. The start number is kept; the delimiter is not.
func TestINV_SRC_4(t *testing.T) {
	tests := []struct {
		name  string
		dot   string
		paren string
	}{
		{"single item", "1. a", "1) a"},
		{"two items", "1. a\n2. b", "1) a\n2) b"},
		{"start five", "5. a\n6. b", "5) a\n6) b"},
		{"nested", "1. a\n   1. b\n2. c", "1) a\n   1) b\n2) c"},
		{"loose", "1. a\n\n2. b", "1) a\n\n2) b"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc := mustParse(t, tc.dot, "t.md")
			if l, ok := firstBlock(doc).(*ir.List); !ok || !l.Ordered {
				t.Fatalf("%q: want an ordered list first\n%s", tc.dot, dump(doc, false))
			}
			a := dump(doc, true)
			b := dump(mustParse(t, tc.paren, "t.md"), true)
			if a != b {
				t.Errorf("delimiter changed the IR (INV-SRC-4)\n`.` gives:\n%s\n`)` gives:\n%s", a, b)
			}
		})
	}

	// Adjacent sibling lists of the same kind are one list, whatever the
	// marker characters; the later items continue the numbering of the
	// first, so Start is the first list's start. Ordered and bullet lists
	// stay separate, and so do lists with another block between them.
	ordered2 := lines(
		"Document",
		"  List ordered start=1",
		"    ListItem",
		"      Paragraph",
		"        Text \"a\"",
		"    ListItem",
		"      Paragraph",
		"        Text \"b\"")
	bullet2 := lines(
		"Document",
		"  List bullet",
		"    ListItem",
		"      Paragraph",
		"        Text \"a\"",
		"    ListItem",
		"      Paragraph",
		"        Text \"b\"")
	merge := []struct {
		name string
		src  string
		want string
	}{
		{"dot then paren", "1. a\n1) b", ordered2},
		{"paren then dot", "1) a\n2. b", ordered2},
		{"dot then paren loose", "1. a\n\n1) b", ordered2},
		{"start kept from first list", "3. a\n1) b", lines(
			"Document",
			"  List ordered start=3",
			"    ListItem",
			"      Paragraph",
			"        Text \"a\"",
			"    ListItem",
			"      Paragraph",
			"        Text \"b\"")},
		{"dash then star", "- a\n* b", bullet2},
		{"dash then plus", "- a\n+ b", bullet2},
		{"star then plus loose", "* a\n\n+ b", bullet2},
		// Tight and loose lists are not distinguished.
		{"tight then loose bullets", "- a\n- b\n* c\n\n* d", docOf(node("List bullet",
			node("ListItem", pText("a")), node("ListItem", pText("b")),
			node("ListItem", pText("c")), node("ListItem", pText("d"))))},
		{"tight then loose ordered", "1. a\n2. b\n1) c\n\n2) d", docOf(node("List ordered start=1",
			node("ListItem", pText("a")), node("ListItem", pText("b")),
			node("ListItem", pText("c")), node("ListItem", pText("d"))))},
		{"three bullet markers", "- a\n* b\n+ c", lines(
			"Document",
			"  List bullet",
			"    ListItem",
			"      Paragraph",
			"        Text \"a\"",
			"    ListItem",
			"      Paragraph",
			"        Text \"b\"",
			"    ListItem",
			"      Paragraph",
			"        Text \"c\"")},
		{"ordered then bullet", "1. a\n- b", lines(
			"Document",
			"  List ordered start=1",
			"    ListItem",
			"      Paragraph",
			"        Text \"a\"",
			"  List bullet",
			"    ListItem",
			"      Paragraph",
			"        Text \"b\"")},
		{"bullet then ordered", "- a\n1. b", lines(
			"Document",
			"  List bullet",
			"    ListItem",
			"      Paragraph",
			"        Text \"a\"",
			"  List ordered start=1",
			"    ListItem",
			"      Paragraph",
			"        Text \"b\"")},
		{"paragraph between", "1. a\n\np\n\n1) b", lines(
			"Document",
			"  List ordered start=1",
			"    ListItem",
			"      Paragraph",
			"        Text \"a\"",
			"  Paragraph",
			"    Text \"p\"",
			"  List ordered start=1",
			"    ListItem",
			"      Paragraph",
			"        Text \"b\"")},
		{"nested dot then paren", "1. a\n   1. b\n   1) c\n2. d", lines(
			"Document",
			"  List ordered start=1",
			"    ListItem",
			"      Paragraph",
			"        Text \"a\"",
			"      List ordered start=1",
			"        ListItem",
			"          Paragraph",
			"            Text \"b\"",
			"        ListItem",
			"          Paragraph",
			"            Text \"c\"",
			"    ListItem",
			"      Paragraph",
			"        Text \"d\"")},
		{"nested dash then star", "- a\n  - b\n  * c", lines(
			"Document",
			"  List bullet",
			"    ListItem",
			"      Paragraph",
			"        Text \"a\"",
			"      List bullet",
			"        ListItem",
			"          Paragraph",
			"            Text \"b\"",
			"        ListItem",
			"          Paragraph",
			"            Text \"c\"")},
		{"both levels mixed", "1. a\n   - b\n   + c\n1) d", lines(
			"Document",
			"  List ordered start=1",
			"    ListItem",
			"      Paragraph",
			"        Text \"a\"",
			"      List bullet",
			"        ListItem",
			"          Paragraph",
			"            Text \"b\"",
			"        ListItem",
			"          Paragraph",
			"            Text \"c\"",
			"    ListItem",
			"      Paragraph",
			"        Text \"d\"")},
	}
	for _, tc := range merge {
		t.Run("merge/"+tc.name, func(t *testing.T) {
			doc := mustParse(t, tc.src, "t.md")
			if got := dump(doc, false); got != tc.want {
				t.Errorf("adjacent lists (INV-SRC-4)\nsource: %q\ngot:\n%s\nwant:\n%s", tc.src, got, tc.want)
			}
		})
	}

	// The merged list keeps the position of its first marker; each item
	// keeps its own.
	t.Run("merge/positions", func(t *testing.T) {
		doc := mustParse(t, "1. a\n1) b", "t.md")
		want := lines(
			"Document @t.md:1:1",
			"  List ordered start=1 @t.md:1:1",
			"    ListItem @t.md:1:1",
			"      Paragraph @t.md:1:4",
			"        Text \"a\" @t.md:1:4",
			"    ListItem @t.md:2:1",
			"      Paragraph @t.md:2:4",
			"        Text \"b\" @t.md:2:4")
		if got := dump(doc, true); got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})
}

// INV-SRC-8. Leading whitespace before a block marker is not significant:
// the marker opens its block at any indentation, so the IR equals that of
// the unindented source. A block other than a paragraph never gets the
// first-line-indent flag, and no marker survives as paragraph text.
func TestINV_SRC_8(t *testing.T) {
	tests := []struct {
		name string
		src  string
		ref  string // the same source without the leading whitespace
	}{
		{"tab bullet", "\t- a", "- a"},
		{"four spaces bullets", "    - a\n    - b", "- a\n- b"},
		{"eight spaces bullet", "        - a", "- a"},
		{"tab star", "\t* a", "* a"},
		{"tab ordered dot", "\t1. a", "1. a"},
		{"tab ordered paren", "\t1) a", "1) a"},
		{"four spaces ordered", "    3. a\n    4. b", "3. a\n4. b"},
		{"tab heading", "\t# H", "# H"},
		{"four spaces heading", "    # H", "# H"},
		{"two tabs heading", "\t\t## H", "## H"},
		{"tab blockquote", "\t> q", "> q"},
		{"four spaces blockquote", "    > q", "> q"},
		{"four spaces fence", "    ```\ncode\n    ```", "```\ncode\n```"},
		{"tab fence with lang", "\t```go\nx\n\t```", "```go\nx\n```"},
		{"tab tilde fence", "\t~~~\nx\n~~~", "~~~\nx\n~~~"},
		{"after paragraph", "p\n\n\t- a", "p\n\n- a"},
		{"heading after paragraph", "p\n\n    # H", "p\n\n# H"},
		{"tab nested lists", "\t- a\n\t\t- b", "- a\n  - b"},
		{"spaces nested lists", "    - a\n        - b\n    - c", "- a\n  - b\n- c"},
		{"heading inside blockquote", ">     # H", "> # H"},
		{"list inside blockquote", "> \t- x", "> - x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc := mustParse(t, tc.src, "t.md")
			got := dump(doc, false)
			want := dump(mustParse(t, tc.ref, "t.md"), false)
			if got != want {
				t.Errorf("leading whitespace changed the block (INV-SRC-8)\nsource: %q\ngot:\n%s\nwant (as %q):\n%s", tc.src, got, tc.ref, want)
			}
			// No marker character leaks into paragraph text, and no
			// paragraph opened by a marker carries the flag.
			ir.Walk(doc, func(n ir.Node) bool {
				switch n := n.(type) {
				case *ir.Paragraph:
					if n.Indent {
						t.Errorf("paragraph at %s has Indent; only plain paragraphs may", n.Pos)
					}
				case *ir.Text:
					v := strings.TrimLeft(n.Value, " \t")
					for _, m := range []string{"- ", "* ", "1. ", "1) ", "3. ", "#", "> ", "```", "~~~"} {
						if strings.HasPrefix(v, m) {
							t.Errorf("marker %q left as text %q at %s", m, n.Value, n.Pos)
						}
					}
				}
				return true
			})
		})
	}
}

// INV-SRC-8: an indented list marker interrupts a paragraph, and an indented
// line of fence characters closes a code block. The text after the closing
// line shows that the block has ended.
func TestINV_SRC_8_Indented(t *testing.T) {
	code := docOf(node(`CodeBlock lang="" text="a\n"`), pText("q"))
	checkDivs(t, []divCase{
		{"list marker after a paragraph line", "para\n    - a", docOf(pText("para"), item(pText("a")))},
		{"closing line, four spaces", "```\na\n    ```\nq", code},
		{"closing line, tab", "```\na\n\t```\nq", code},
		{"longer closing line, four spaces", "```\na\n    `````\nq", code},
		{"longer closing line, tab", "```\na\n\t`````\nq", code},
		{"tildes, four spaces", "~~~\na\n    ~~~\nq", code},
		{"tildes, tab", "~~~\na\n\t~~~\nq", code},
	})
}

// INV-SRC-6. Labels are unique per document; a repeat is
// E-SRC-LABEL-DUPLICATE reported at the repeat and naming the first
// definition (doc 03, Labels). Acceptance (task 013): duplicate label is
// reported with both positions. Labels are global across content files, so
// a table shared by two parses also catches the repeat.
func TestINV_SRC_6(t *testing.T) {
	tests := []struct {
		name  string
		files []struct{ name, src string }
		first ir.Pos // where the label stays defined
		dup   ir.Pos // where the error is reported
	}{
		{
			name: "same file",
			files: []struct{ name, src string }{
				{"a.md", "# One {#sec:x}\n\nText.\n\n## Two {#sec:x}\n"},
			},
			first: ir.Pos{File: "a.md", Line: 1, Col: 1},
			dup:   ir.Pos{File: "a.md", Line: 5, Col: 1},
		},
		{
			name: "indented repeat",
			files: []struct{ name, src string }{
				{"a.md", "  # One {#sec:x .a}\n\n\t### Two {#sec:x -}\n"},
			},
			first: ir.Pos{File: "a.md", Line: 1, Col: 3},
			dup:   ir.Pos{File: "a.md", Line: 3, Col: 2},
		},
		{
			name: "across files",
			files: []struct{ name, src string }{
				{"ch1.md", "# One {#sec:x}\n"},
				{"ch2.md", "Text.\n\n# Two {#sec:x}\n"},
			},
			first: ir.Pos{File: "ch1.md", Line: 1, Col: 1},
			dup:   ir.Pos{File: "ch2.md", Line: 3, Col: 1},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			labels := ir.NewLabels()
			var errs []*config.Error
			for _, f := range tc.files {
				doc, err := ParseWithLabels([]byte(f.src), f.name, labels)
				if doc == nil {
					t.Fatalf("%s: nil document (err %v)", f.name, err)
				}
				errs = append(errs, srcErrors(t, err)...)
			}
			if len(errs) != 1 {
				t.Fatalf("got %d errors %v, want 1 %s (INV-SRC-6)", len(errs), errs, ir.CodeLabelDuplicate)
			}
			e := errs[0]
			if e.Code != ir.CodeLabelDuplicate {
				t.Errorf("code = %q, want %q", e.Code, ir.CodeLabelDuplicate)
			}
			if e.File != tc.dup.File || e.Line != tc.dup.Line || e.Col != tc.dup.Col {
				t.Errorf("error at %s:%d:%d, want %s (the repeat)", e.File, e.Line, e.Col, tc.dup)
			}
			if !strings.Contains(e.Error(), tc.first.String()) {
				t.Errorf("error %q does not name the first definition %s", e.Error(), tc.first)
			}
			if !strings.Contains(e.Error(), "sec:x") {
				t.Errorf("error %q does not name the label", e.Error())
			}
			if e.Hint == "" {
				t.Errorf("error %q has no hint", e.Error())
			}
			l, ok := labels.Lookup("sec:x")
			if !ok || l.Pos != tc.first {
				t.Errorf("label sec:x = %v (ok %v), want first definition at %s", l.Pos, ok, tc.first)
			}
		})
	}
}

// INV-SRC-9. The markers of figures, tables, captions, footnotes, citations
// and cross-references, and emphasis markers, form their element or are an
// error, never silent text.
func TestINV_SRC_9(t *testing.T) {
	lineStart := []struct{ name, valid, invalid, code string }{
		{"figure", "![a](p)", "![a", codeFigure},
		{"table", "| a |\n|---|", "| a", codeTable},
		{"caption", "", ": c", codeTable},
		{"empty caption", "", ":", codeTable},
		{"footnote definition", "", "[^1]: n", codeFootnote}, // unused
		{"invalid footnote definition", "", "[^A]: n", codeFootnote},
	}
	inline := []struct{ name, valid, invalid, code string }{
		{"image", "", "![a](p)", codeFigure},
		{"footnote", "", "[^1]", codeFootnote}, // undefined
		{"invalid footnote", "", "[^A]", codeFootnote},
		{"citation", "[@a]", "[@a", codeCitation},
		{"cross-reference", "{@eq:x}", "{@eq:x", ir.CodeLabelSyntax},
	}

	// element reports whether the document has a node of this task.
	element := func(doc *ir.Document) bool {
		return len(nodesOf[*ir.Figure](doc))+len(nodesOf[*ir.Table](doc))+
			len(nodesOf[*ir.Citation](doc))+len(nodesOf[*ir.Ref](doc)) > 0
	}
	codes := func(t *testing.T, src string) (*ir.Document, string) {
		doc, _, errs := parseLabels(t, src, "t.md")
		return doc, strings.Join(divErrors(t, errs, "t.md"), ",")
	}

	for _, m := range lineStart {
		for _, c := range []struct {
			name, before, indent, pos string // indent applies to every line
		}{
			{"alone", "", "", "1:1"},
			{"after a tab", "", "\t", "1:2"},
			{"interrupts a paragraph", "x\n", "", "2:1"},
			{"not lazy after an item", "- x\n", "", "2:1"},
			{"not lazy after a quote", "> x\n", "", "2:1"},
			{"ends open math", "x $a\n", "", "2:1"},
			{"ends open code", "x `a\n", "", "2:1"},
		} {
			t.Run("line start/"+m.name+"/"+c.name, func(t *testing.T) {
				indented := func(s string) string { return c.indent + strings.ReplaceAll(s, "\n", "\n"+c.indent) }
				if _, got := codes(t, c.before+indented(m.invalid)); got != m.code+"@"+c.pos {
					t.Errorf("%q: errors = %q, want %s@%s", m.invalid, got, m.code, c.pos)
				}
				if m.valid == "" {
					return
				}
				if doc, got := codes(t, c.before+indented(m.valid)); got != "" || !element(doc) {
					t.Errorf("%q: errors = %q, tree:\n%s", m.valid, got, dumpDivs(doc, false))
				}
			})
		}
	}

	for _, m := range inline {
		t.Run("running text/"+m.name, func(t *testing.T) {
			for _, c := range []struct{ before, after, pos string }{
				{"x ", " y", "1:3"}, {"# x ", "", "1:5"}, {"x\ny ", "", "2:3"}, {"- x ", "", "1:5"}, {"**x ", "**", "1:5"},
			} {
				if _, got := codes(t, c.before+m.invalid+c.after); got != m.code+"@"+c.pos {
					t.Errorf("%q: errors = %q, want %s@%s", c.before+m.invalid+c.after, got, m.code, c.pos)
				}
				if m.valid == "" {
					continue
				}
				if doc, got := codes(t, c.before+m.valid+c.after); got != "" || !element(doc) {
					t.Errorf("%q: errors = %q, tree:\n%s", c.before+m.valid+c.after, got, dumpDivs(doc, false))
				}
			}
		})
	}

	// An emphasis marker forms its element or is an error. The other cases of
	// doc 03, Emphasis markers, are in emphasis_test.go.
	for _, m := range []string{"*", "**", "_", "__"} {
		t.Run("running text/emphasis "+m, func(t *testing.T) {
			around := "__" // of the other character, so that it cannot pair
			if m[0] == '_' {
				around = "**"
			}
			for _, c := range []struct{ before, after, pos string }{
				{"", "", "1:1"}, {"x ", " y", "1:3"}, {"# x ", "", "1:5"}, {"x\ny ", "", "2:3"}, {"- x ", "", "1:5"},
				{around + "x ", around, "1:5"},
			} {
				if _, got := codes(t, c.before+m+"a"+c.after); got != codeEmphasis+"@"+c.pos {
					t.Errorf("%q: errors = %q, want %s@%s", c.before+m+"a"+c.after, got, codeEmphasis, c.pos)
				}
				doc, got := codes(t, c.before+m+"a"+m+c.after)
				n := len(nodesOf[*ir.Emphasis](doc)) + len(nodesOf[*ir.Strong](doc)) + len(nodesOf[*ir.Underline](doc))
				want := 1
				if c.before == around+"x " {
					want = 2
				}
				if got != "" || n != want {
					t.Errorf("%q: errors = %q, tree:\n%s", c.before+m+"a"+m+c.after, got, dumpDivs(doc, false))
				}
			}
		})
	}

	// A backslash before the first character makes the marker literal.
	for _, s := range []string{"![a](p)", "| a |", ": c", "[^1]: n", "[^A]: n", "[^1]", "[@a]", "[@", "{@eq:x}", "{@"} {
		checkDivs(t, []divCase{
			{"escaped at line start " + s, `\` + s, docOf(pText(s))},
			{"escaped in text " + s, `x \` + s, docOf(pText("x " + s))},
		})
	}

	// Both forms are content in a code block and in display math; the
	// running-text forms also in inline code and inline math.
	for _, s := range []string{"![a](p)", "![a", "| a |", "|", ": c", ":", "[^1]: n", "[^A]: n", "[^A]", "[@a]", "[@]", "{@eq:x}", "{@}", "*a", "b**", "_a", "b__"} {
		q := fmt.Sprintf("%q", s)
		checkDivs(t, []divCase{
			{"code block " + s, "```\n" + s + "\n```", docOf(node(`CodeBlock lang="" text=` + strings.TrimSuffix(q, `"`) + `\n"`))},
			{"display math " + s, "$$\n" + s + "\n$$", docOf(node("MathDisplay {} " + q))},
			{"inline code " + s, "x `" + s + "`", docOf(pOf(txt("x "), node("Code "+q)))},
			{"inline math " + s, "x $" + s + "$", docOf(pOf(txt("x "), node("MathInline "+q)))},
		})
	}

	// Blocks are read before inline content: the open delimiter stays text.
	fig := node(`Figure "p" {}`)
	checkDivs(t, []divCase{
		{"math open before figure", "$a\n![](p)\nb$", docOf(pText("$a"), fig, pText("b$"))},
		{"code open before figure", "`a\n![](p)\nb`", docOf(pText("`a"), fig, pText("b`"))},
		{"math closes on the figure line", "$a\n![](p$)", docOf(pText("$a"), node(`Figure "p$" {}`))},
		{"math open before table", "$a\n| b$ |\n|---|", docOf(pText("$a"), node("Table {}", row("b$")))},
		{"code open before table", "`a\n| b` |\n|---|", docOf(pText("`a"), node("Table {}", row("b`")))},
		{"math open before definition", "$a[^1]\n[^1]: b$", docOf(pOf(txt("$a"), node(`Footnote "1"`, txt("b$"))))},
		{"line without a marker continues math", "$a\nb | c : d$", docOf(pOf(node(`MathInline "a\nb | c : d"`)))},
		{"colon without whitespace continues math", "$a\n:b$", docOf(pOf(node(`MathInline "a\n:b"`)))},
		{"inline marker continues math", "$a\n[@b]$", docOf(pOf(node(`MathInline "a\n[@b]"`)))},
	})
	checkMathErrors(t, []mathErrCase{
		{"math open before caption", "$a\n: b$", docOf(pText("$a"), pText(": b$")), at(codeTable, "2:1")},
	})

	// `![^` and `![@` are not images, also at the start of a line.
	checkDivs(t, []divCase{
		{"exclamation mark before footnote", "![^1] x\n\n[^1]: n", docOf(pOf(txt("!"), node(`Footnote "1"`, txt("n")), txt(" x")))},
		{"exclamation mark before citation", "![@a](p)", docOf(pOf(txt("!"), node(`Citation ["a"]`), txt("(p)")))},
		{"the same in text", "x![@a]", docOf(pOf(txt("x!"), node(`Citation ["a"]`)))},
		{"no interruption", "x\n![@a]", docOf(pOf(txt("x\n!"), node(`Citation ["a"]`)))},
	})
	checkMathErrors(t, []mathErrCase{
		{"invalid footnote after exclamation mark", "![^A]", docOf(pText("![^A]")), at(codeFootnote, "1:2")},
		{"invalid citation after exclamation mark", "![@]", docOf(pText("![@]")), at(codeCitation, "1:2")},
		{"no definition after exclamation mark", "![^A]: n", docOf(pText("![^A]: n")), at(codeFootnote, "1:2")},
	})

	// Whichever inline element opens first wins; all come before emphasis.
	em := func(s string) []string { return node("Emphasis", txt(s)) }
	checkDivs(t, []divCase{
		{"code first", "`[@a` b]", docOf(pOf(node(`Code "[@a"`), txt(" b]")))},
		{"math first", "$[@a$]", docOf(pOf(node(`MathInline "[@a"`), txt("]")))},
		{"citation before emphasis", "_a [@b_c] d_", docOf(pOf(node("Emphasis", txt("a "), node(`Citation ["b_c"]`), txt(" d"))))},
		{"reference before emphasis", "_a {@eq:b_} d_", docOf(pOf(node("Emphasis", txt("a "), node(`Ref "eq:b_"`), txt(" d"))))},
		{"footnote before emphasis", "_a [^b_] d_\n\n[^b_]: n", docOf(pOf(node("Emphasis", txt("a "), node(`Footnote "b_"`, txt("n")), txt(" d"))))},
	})
	checkMathErrors(t, []mathErrCase{
		{"math after a failed citation", "[@$a$]", docOf(pOf(txt("[@"), node(`MathInline "a"`), txt("]"))), at(codeCitation, "1:1")},
		{"code after a failed reference", "{@`a}`", docOf(pOf(txt("{@"), node(`Code "a}"`))), at(ir.CodeLabelSyntax, "1:1")},
		{"emphasis after a failed footnote", "[^*a*", docOf(pOf(txt("[^"), em("a"))), at(codeFootnote, "1:1")},
	})
}
