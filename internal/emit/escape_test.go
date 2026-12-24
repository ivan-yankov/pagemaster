package emit

import (
	"math/rand"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// checkRoundTrip checks the paragraphs of out against want, first without and
// then with Typst.
func checkRoundTrip(t *testing.T, out *Output, want []string) {
	t.Helper()
	t.Run("reader", func(t *testing.T) { checkWithReader(t, out, want) })
	t.Run("typst", func(t *testing.T) { checkWithTypst(t, typstBin(t), out, want) })
}

// Random printable text never changes its meaning in Typst (doc 08, doc 12).
// A paragraph is split into several Text nodes, because markup can also arise
// where two nodes meet.
func TestINV_BE_1(t *testing.T) {
	const paragraphs = 3000
	rnd := rand.New(rand.NewSource(22))
	doc := &ir.Document{Pos: ir.Pos{File: "main.md", Line: 1, Col: 1}}
	var want []string
	for i := 0; i < paragraphs; i++ {
		text := randomText(rnd)
		pos := ir.Pos{File: "main.md", Line: 1 + 10*i, Col: 1}
		p := &ir.Paragraph{Pos: pos}
		for _, part := range split(rnd, text) {
			p.Children = append(p.Children, &ir.Text{Pos: pos, Value: part})
		}
		doc.Children = append(doc.Children, p)
		want = append(want, text)
	}
	checkRoundTrip(t, emitDoc(t, doc, resolved(t, config.Layer{}), &resolve.Result{}), want)
}

// The same for emphasized text, at every nesting level: neither the text nor
// what follows an emphasized part changes its meaning, and the emphasis covers
// exactly its own text.
func TestINV_BE_1_Emphasis(t *testing.T) {
	const paragraphs = 1500
	rnd := rand.New(rand.NewSource(52))
	doc := &ir.Document{Pos: ir.Pos{File: "main.md", Line: 1, Col: 1}}
	var want []string
	for i := 0; i < paragraphs; i++ {
		pos := ir.Pos{File: "main.md", Line: 1 + 10*i, Col: 1}
		g := emphasisGenerator{rnd: rnd, pos: pos}
		doc.Children = append(doc.Children, &ir.Paragraph{Pos: pos, Children: g.nodes(0, 0)})
		want = append(want, g.want.String())
	}
	checkRoundTrip(t, emitDoc(t, doc, resolved(t, config.Layer{}), &resolve.Result{}), want)
}

// emphasisGenerator makes random inline content with emphasis nested up to
// three levels deep, and the text it must print.
type emphasisGenerator struct {
	rnd  *rand.Rand
	pos  ir.Pos
	want styledWriter
}

func (g *emphasisGenerator) nodes(depth int, st emphasis) []ir.Node {
	var out []ir.Node
	for n := 1 + g.rnd.Intn(3); n > 0; n-- {
		kind := g.rnd.Intn(6)
		if depth == 3 || kind > 2 {
			text := randomText(g.rnd)
			// White space at an edge, but never two runs next to each other:
			// which emphasis their one space has does not matter.
			if g.want.b.Len() > 0 && !g.want.space && g.rnd.Intn(4) == 0 {
				text = []string{" ", "\n"}[g.rnd.Intn(2)] + text
			}
			out = append(out, &ir.Text{Pos: g.pos, Value: text})
			g.want.writeString(text, st)
			continue
		}
		switch kind {
		case 0:
			out = append(out, &ir.Emphasis{Pos: g.pos, Children: g.nodes(depth+1, st|italic)})
		case 1:
			out = append(out, &ir.Strong{Pos: g.pos, Children: g.nodes(depth+1, st|bold)})
		default:
			out = append(out, &ir.Underline{Pos: g.pos, Children: g.nodes(depth+1, st|underlined)})
		}
	}
	return out
}

// markupTokens are pieces of text that mean something in Typst markup.
var markupTokens = []string{
	"= ", "== ", "- ", "+ ", "/ ", "1. ", "12.", "\n", "\n", " ", " ", "\t",
	"//", "/*", "*/", "http://", "https://a.b", "...", "--", "---", "-?", "-5",
	`\`, `\\`, `\u{41}`, "#x", "#[", "](", "$x$", "<a>", "@a", "*", "_", "`", "```", "~", `"`, "'",
	"a", "ж", "0", ":", ";", "pm-p",
}

// lineEnd matches a line end with the white space around it. The parser gives
// no blank line within a paragraph.
var lineEnd = regexp.MustCompile(`[ \t]*\n[ \t\n]*`)

func randomText(rnd *rand.Rand) string {
	var b strings.Builder
	for n := 1 + rnd.Intn(12); n > 0; n-- {
		switch rnd.Intn(4) {
		case 0:
			b.WriteByte(byte(' ' + rnd.Intn('~'-' '+1)))
		case 1:
			b.WriteRune(randomPrintable(rnd))
		default:
			b.WriteString(markupTokens[rnd.Intn(len(markupTokens))])
		}
	}
	text := strings.Trim(lineEnd.ReplaceAllString(b.String(), "\n"), " \t\n")
	if text == "" {
		return "x"
	}
	return text
}

func randomPrintable(rnd *rand.Rand) rune {
	limit := []int{0x500, 0x3000, unicode.MaxRune + 1}[rnd.Intn(3)]
	for {
		if r := rune(rnd.Intn(limit)); unicode.IsPrint(r) {
			return r
		}
	}
}

// split cuts text into one to three parts between characters.
func split(rnd *rand.Rand, text string) []string {
	var parts []string
	runes := []rune(text)
	for len(parts) < 2 && len(runes) > 1 && rnd.Intn(2) == 0 {
		n := 1 + rnd.Intn(len(runes)-1)
		parts = append(parts, string(runes[:n]))
		runes = runes[n:]
	}
	return append(parts, string(runes))
}

// Markdown text is never interpreted as Typst markup, from the source to
// Typst. An empty want means the source itself.
func TestINV_SRC_5(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{name: "code", src: `#panic("x") #let x = 1; #x`},
		{name: "end of the content block", src: `a ] #panic("x") [ b`},
		{name: "heading", src: "= not a heading"},
		{name: "heading on the second line", src: "text\n= not a heading"},
		{name: "heading after a line separator", src: "text\u2028= not a heading"},
		{name: "heading marker and no-break space", src: "=\u00a0not a heading"},
		{name: "term", src: "/ term: text"},
		{name: "minus and dashes", src: "a -5 -- b --- c -? d..."},
		{name: "comments", src: `a // b /\* c \*/ d`, want: "a // b /* c */ d"},
		{name: "address", src: "see https://example.org/a//b now"},
		{name: "label and reference", src: "a &lt;lbl> @lbl", want: "a <lbl> @lbl"},
		{name: "dollar signs", src: "from $5 to $6"},
		{name: "no-break space and tilde", src: "a~b\u00a0c"},
		{name: "quotes", src: `"it's"`},
		{name: "unicode escape", src: `a \\u{41} b`, want: `a \u{41} b`},
		{name: "escaped markers", src: "\\*a\\* \\_b\\_ \\`c\\`", want: "*a* _b_ `c`"},
		{name: "backslash at the end", src: `a \\`, want: `a \`},
		{name: "lone carriage returns", src: "a\r\rb"},
	}
	var src, want []string
	for _, tc := range tests {
		if tc.want == "" {
			tc.want = tc.src
		}
		src, want = append(src, tc.src), append(want, tc.want)
		t.Run(tc.name, func(t *testing.T) {
			checkWithReader(t, emitFiles(t, md.File{Name: "main.md", Src: []byte(tc.src + "\n")}), []string{tc.want})
		})
	}
	t.Run("typst", func(t *testing.T) {
		out := emitFiles(t, md.File{Name: "main.md", Src: []byte(strings.Join(src, "\n\n") + "\n")})
		checkWithTypst(t, typstBin(t), out, want)
	})
}
