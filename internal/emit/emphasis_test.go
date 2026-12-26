package emit

import (
	"regexp"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for task 052: inline emphasis (doc 08, Emission rules).

// hostile is text full of Typst markup, as Markdown source and as printed.
const (
	hostileSrc  = "= #x \\$y\\$ @z \\<b> [c] ~ \\`d\\` // -- ... \\* \\_ \\\\"
	hostileText = "= #x $y$ @z <b> [c] ~ `d` // -- ... * _ \\"
)

type emphasisCase struct {
	name, src string
	want      []part
}

func emphasisCases() []emphasisCase {
	const all = italic | bold | underlined
	cases := []emphasisCase{
		{"italic", "*a*", []part{{italic, "a"}}},
		{"italic with underscores", "_a_", []part{{italic, "a"}}},
		{"bold", "**a**", []part{{bold, "a"}}},
		{"underline", "__a__", []part{{underlined, "a"}}},

		{"bold inside italic", "*a **b** c*", []part{{italic, "a "}, {italic | bold, "b"}, {italic, " c"}}},
		{"italic inside bold", "**a *b* c**", []part{{bold, "a "}, {bold | italic, "b"}, {bold, " c"}}},
		{"bold inside underline", "__a **b** c__", []part{{underlined, "a "}, {underlined | bold, "b"}, {underlined, " c"}}},
		{"underline inside bold", "**a __b__ c**", []part{{bold, "a "}, {bold | underlined, "b"}, {bold, " c"}}},
		{"italic inside underline", "__a *b* c__", []part{{underlined, "a "}, {underlined | italic, "b"}, {underlined, " c"}}},
		{"underline inside italic", "*a __b__ c*", []part{{italic, "a "}, {italic | underlined, "b"}, {italic, " c"}}},
		{"all three", "__a **b *c* d** e__", []part{{underlined, "a "}, {underlined | bold, "b "}, {all, "c"},
			{underlined | bold, " d"}, {underlined, " e"}}},
		{"all three on the same text", "***__a__***", []part{{all, "a"}}},
		// `emph` would make the inner text upright.
		{"italic inside italic", "*a _b_ c*", []part{{italic, "a b c"}}},

		{"special characters at every level", "__" + hostileSrc + " **" + hostileSrc + " *" + hostileSrc + "* x** x__",
			[]part{{underlined, hostileText + " "}, {underlined | bold, hostileText + " "}, {all, hostileText},
				{underlined | bold, " x"}, {underlined, " x"}}},
		{"block markers at the start", "*- a* **\\+ b** __1. c__ */ d*", []part{{italic, "- a"}, plain(" "), {bold, "+ b"},
			plain(" "), {underlined, "1. c"}, plain(" "), {italic, "/ d"}}},

		{"spaces around", "a *b* c", []part{plain("a "), {italic, "b"}, plain(" c")}},
		{"space between", "*a* **b** __c__", []part{{italic, "a"}, plain(" "), {bold, "b"}, plain(" "), {underlined, "c"}}},
		{"no space added", "a*b*c", []part{plain("a"), {italic, "b"}, plain("c")}},
		{"no space added between", "*a*__b__**c**", []part{{italic, "a"}, {underlined, "b"}, {bold, "c"}}},
		{"no space added in nested", "**a*b*c**", []part{{bold, "a"}, {bold | italic, "b"}, {bold, "c"}}},
		{"space at an inner edge", "(*&#32;b&#32;*)", []part{plain("("), {italic, " b "}, plain(")")}},

		{"soft line break", "x **a\nb *c\nd*** y", []part{plain("x "), {bold, "a b "}, {bold | italic, "c d"}, plain(" y")}},
	}
	// Text directly after an emphasized part, at the top and inside another one.
	for _, after := range []string{"(b)", "[b]", ".b", ".b(c)", ";", "; b", ";;", ",", ":", "=", "-5", "/ b", "\"b\""} {
		for _, m := range []struct {
			marker string
			st     emphasis
		}{{"*", italic}, {"**", bold}, {"__", underlined}} {
			cases = append(cases, emphasisCase{m.marker + " then " + after, m.marker + "a" + m.marker + after,
				[]part{{m.st, "a"}, plain(after)}})
		}
		cases = append(cases, emphasisCase{"nested then " + after, "**x _a_" + after + " y**",
			[]part{{bold, "x "}, {bold | italic, "a"}, {bold, after + " y"}}})
	}
	return cases
}

// Acceptance: the three forms, alone and nested, with special characters,
// spaces, following text and line breaks. The reader accepts only the calls of
// doc 08.
func TestEmphasis(t *testing.T) {
	var src, want []string
	for _, tc := range emphasisCases() {
		w := markedText(tc.want...)
		src, want = append(src, tc.src), append(want, w)
		t.Run(tc.name, func(t *testing.T) {
			checkWithReader(t, emitFiles(t, md.File{Name: "main.md", Src: []byte(tc.src + "\n")}), []string{w})
		})
		t.Run(tc.name+" in a heading", func(t *testing.T) {
			if strings.Contains(tc.src, "\n") {
				t.Skip("a heading is one line")
			}
			checkWithReader(t, emitFiles(t, md.File{Name: "main.md", Src: []byte("# " + tc.src + "\n")}), []string{w})
		})
	}
	t.Run("typst", func(t *testing.T) {
		checkWithTypst(t, typstBin(t), emitFiles(t, md.File{Name: "main.md", Src: []byte(strings.Join(src, "\n\n") + "\n")}), want)
	})
}

// Acceptance: emphasis across a line break stays in one paragraph, and every
// line of it maps to the first source line of the block (INV-BE-7).
func TestEmphasisSourceMap(t *testing.T) {
	out := emitFiles(t, md.File{Name: "main.md", Src: []byte("first\n\nalfa **bravo\ncharlie *delta\necho*** golf\n\nlast\n")})
	want := map[string]int{"first": 1, "alfa": 3, "bravo": 3, "charlie": 3, "delta": 3, "echo": 3, "golf": 3, "last": 7}
	body := generated(t, out, "body.typ")
	if n := len(blockCall.FindAllString(body, -1)); n != 3 {
		t.Errorf("%d blocks, want 3:\n%s", n, body)
	}
	seen := map[string]bool{}
	for i, line := range strings.Split(body, "\n") {
		for word, source := range want {
			if !regexp.MustCompile(`\b` + word + `\b`).MatchString(line) {
				continue
			}
			seen[word] = true
			if pos, ok := out.SourceMap.Lookup(i + 1); !ok || pos.File != "main.md" || pos.Line != source {
				t.Errorf("line %d of body.typ (%s) maps to %v, %t; want main.md:%d", i+1, word, pos, ok, source)
			}
		}
	}
	if len(seen) != len(want) {
		t.Errorf("body.typ has only the words %v", seen)
	}
}

// Acceptance: an unsupported node inside emphasis is reported at its own
// position, at any depth and in document order.
func TestUnsupportedInsideEmphasis(t *testing.T) {
	t.Run("nodes", func(t *testing.T) {
		outer, first, second := srcPos("main.md", 1, 1), srcPos("main.md", 1, 5), srcPos("main.md", 2, 3)
		wantUnsupported(t, []ir.Node{&ir.Paragraph{Pos: outer, Children: []ir.Node{
			&ir.Emphasis{Pos: outer, Children: []ir.Node{textNode(outer), &ir.Strong{Pos: outer, Children: []ir.Node{unknownNode{first}}}}},
			&ir.Underline{Pos: outer, Children: []ir.Node{unknownNode{second}, textNode(outer)}},
		}}}, first, second)
	})
	// No inline node of the parser is unsupported any more, so the trees are built here.
	pos, at := srcPos("main.md", 1, 1), srcPos("main.md", 1, 5)
	italic := func(n ir.Node) ir.Node {
		return &ir.Emphasis{Pos: pos, Children: []ir.Node{textNode(pos), n, textNode(pos)}}
	}
	bold := func(n ir.Node) ir.Node {
		return &ir.Strong{Pos: pos, Children: []ir.Node{textNode(pos), n, textNode(pos)}}
	}
	underline := func(n ir.Node) ir.Node {
		return &ir.Underline{Pos: pos, Children: []ir.Node{textNode(pos), n, textNode(pos)}}
	}
	for _, tc := range []struct {
		name string
		node ir.Node
	}{
		{"in italic", italic(unknownNode{at})},
		{"in bold", bold(unknownNode{at})},
		{"in underline", underline(unknownNode{at})},
		{"in nested", underline(bold(italic(unknownNode{at})))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantUnsupported(t, []ir.Node{&ir.Paragraph{Pos: pos, Children: []ir.Node{tc.node}}}, at)
		})
	}
}

// The calls have their effect in Typst, also inside a style that is already
// bold or italic (doc 08): bold and italic do not toggle.
func TestEmphasisInEffect(t *testing.T) {
	bin := typstBin(t)
	for _, style := range []struct {
		name         string
		props        props
		bold, italic bool
	}{
		{"plain style", nil, false, false},
		{"bold style", props{"bold": "true"}, true, false},
		{"italic style", props{"italic": "true"}, false, true},
		{"bold, italic and underlined style", props{"bold": "true", "italic": "true", "underline": "true"}, true, true},
	} {
		t.Run(style.name, func(t *testing.T) {
			pos := srcPos("main.md", 1, 1)
			word := func(s string) ir.Node { return &ir.Text{Pos: pos, Value: s} }
			doc := &ir.Document{Children: []ir.Node{&ir.Paragraph{Pos: pos, Children: []ir.Node{
				word("NONE "), &ir.Emphasis{Pos: pos, Children: []ir.Node{word("ITALIC "),
					&ir.Strong{Pos: pos, Children: []ir.Node{word("BOTH")}}}},
				word(" "), &ir.Strong{Pos: pos, Children: []ir.Node{word("BOLD "),
					&ir.Underline{Pos: pos, Children: []ir.Node{word("UNDER")}}}},
				word(" AFTER"),
			}}}}
			cfg := styled(t, plainStyles(libertinus.family, 10, map[string]props{"body": style.props}))
			out := emitDoc(t, doc, cfg, &resolve.Result{})
			check := func(bold, italic bool) string {
				weight, slant := "regular", "normal"
				if bold || style.bold {
					weight = "bold"
				}
				if italic || style.italic {
					slant = "italic"
				}
				return `#context { assert.eq((text.weight, text.style), ("` + weight + `", "` + slant + `")); [x] };`
			}
			body := emittedWith(t, out, map[string]string{
				"NONE": check(false, false), "ITALIC": check(false, true), "BOTH": check(true, true),
				"BOLD": check(true, false), "UNDER": check(true, false), "AFTER": check(false, false),
			})
			compile(t, bin, out, map[string]string{"body.typ": body})
		})
	}
}
