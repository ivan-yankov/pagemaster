package md

import (
	"fmt"
	"strings"
	"testing"
)

// Tests for task 052: emphasis markers without a partner (doc 03, Emphasis
// markers).

const (
	codeEmphasis = "E-SRC-EMPHASIS"
	emphasisHint = "add the matching marker, or write a backslash before each character for literal text"
)

// noPartner is one expected E-SRC-EMPHASIS: its "line:col" and the characters
// left without a partner.
type noPartner struct{ pos, chars string }

type emphasisCase struct {
	name, src, tree string
	want            []noPartner // in source order
}

// checkEmphasis compares the tree and the errors with code, position, message
// and hint, in the order they are reported.
func checkEmphasis(t *testing.T, tests []emphasisCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, _, errs := parseLabels(t, tc.src, "t.md")
			var got, want []string
			for _, e := range errs {
				got = append(got, e.Error())
			}
			for _, w := range tc.want {
				want = append(want, fmt.Sprintf(`t.md:%s: %s: emphasis marker "%s" has no partner in this block (hint: %s)`,
					w.pos, codeEmphasis, w.chars, emphasisHint))
			}
			if g, w := strings.Join(got, "\n"), strings.Join(want, "\n"); g != w {
				t.Errorf("source: %q\ngot errors:\n%s\nwant:\n%s", tc.src, g, w)
			}
			if got := dumpDivs(doc, false); got != tc.tree {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", tc.src, got, tc.tree)
			}
		})
	}
}

// one is a list with one expected error.
func one(pos, chars string) []noPartner { return []noPartner{{pos, chars}} }

func italic(in ...[]string) []string     { return node("Emphasis", in...) }
func bold(in ...[]string) []string       { return node("Strong", in...) }
func underlined(in ...[]string) []string { return node("Underline", in...) }

// Acceptance: every case of the table in doc 03 that is an error, for each of
// the markers. The characters without a partner stay in the IR as text.
func TestEmphasisWithoutPartner(t *testing.T) {
	var tests []emphasisCase
	for _, m := range []string{"*", "**", "_", "__"} {
		tests = append(tests,
			emphasisCase{"opening " + m, m + "a", docOf(pText(m + "a")), one("1:1", m)},
			emphasisCase{"closing " + m, "a" + m, docOf(pText("a" + m)), one("1:2", m)},
			emphasisCase{"opening in text " + m, "x " + m + "a y", docOf(pText("x " + m + "a y")), one("1:3", m)},
			emphasisCase{"closing in text " + m, "x a" + m + " y", docOf(pText("x a" + m + " y")), one("1:4", m)},
		)
	}
	checkEmphasis(t, append(tests, []emphasisCase{
		{"argument", "*args", docOf(pText("*args")), one("1:1", "*")},
		{"name", "_name", docOf(pText("_name")), one("1:1", "_")},
		{"between digits", "5*3", docOf(pText("5*3")), one("1:2", "*")},
		{"two between digits", "5**3", docOf(pText("5**3")), one("1:2", "**")},
		{"address", "https://x.org/_a", docOf(pText("https://x.org/_a")), one("1:15", "_")},

		// Partly matched: only the characters left over are reported.
		{"opening longer, stars", "**a*", docOf(pOf(txt("*"), italic(txt("a")))), one("1:1", "*")},
		{"opening longer, underscores", "__a_", docOf(pOf(txt("_"), italic(txt("a")))), one("1:1", "_")},
		{"closing longer, stars", "*a**", docOf(pOf(italic(txt("a")), txt("*"))), one("1:4", "*")},
		{"closing longer, underscores", "_a__", docOf(pOf(italic(txt("a")), txt("_"))), one("1:4", "_")},
		{"two characters left at the start", "***a*", docOf(pOf(txt("**"), italic(txt("a")))), one("1:1", "**")},
		{"two characters left at the end", "*a***", docOf(pOf(italic(txt("a")), txt("**"))), one("1:4", "**")},
		{"one of three left at the start", "***a**", docOf(pOf(txt("*"), bold(txt("a")))), one("1:1", "*")},
		{"one of three left at the end", "**a***", docOf(pOf(bold(txt("a")), txt("*"))), one("1:6", "*")},
		{"left in the middle of a run", "*a***b*", docOf(pOf(italic(txt("a")), txt("*"), italic(txt("b")))), one("1:4", "*")},

		{"inside valid emphasis", "**a _b**", docOf(pOf(bold(txt("a _b")))), one("1:5", "_")},
		{"run that cannot pair by its length", "*a**b*", docOf(pOf(italic(txt("a**b")))), one("1:3", "**")},
		{"different characters", "*a_", docOf(pText("*a_")), []noPartner{{"1:1", "*"}, {"1:3", "_"}}},
		{"crossed", "*a _b* c_", docOf(pOf(italic(txt("a _b")), txt(" c_"))), []noPartner{{"1:4", "_"}, {"1:9", "_"}}},
		{"one error per run", "**a __b c** d", docOf(pOf(bold(txt("a __b c")), txt(" d"))), one("1:5", "__")},
		{"reading continues", "*a **b** __c", docOf(pOf(txt("*a "), bold(txt("b")), txt(" __c"))),
			[]noPartner{{"1:1", "*"}, {"1:10", "__"}}},

		// A literal run does not become a partner.
		{"literal run is no partner", "*a * b", docOf(pText("*a * b")), one("1:1", "*")},
		// The rest of a run after an escaped character is still a marker.
		{"second star not escaped", `\**a`, docOf(pText("**a")), one("1:3", "*")},
		{"second underscore not escaped", `\__a`, docOf(pText("__a")), one("1:3", "_")},
		{"escaped closing", `*a\*`, docOf(pText("*a*")), one("1:1", "*")},

		// Literal or ordinary text by another rule.
		{"autolink", "<https://x.org/_a>", docOf(pText("<https://x.org/_a>")), one("1:16", "_")},
		{"link", "[*a](b)", docOf(pText("[*a](b)")), one("1:2", "*")},
	}...))
}

// Acceptance: every case that doc 03 lists as literal gives no error.
func TestEmphasisLiteralRuns(t *testing.T) {
	var tests []divCase
	for _, m := range []string{"*", "**", "_", "__"} {
		for _, src := range []string{"5 " + m + " 3", "a " + m + " b", m + " a " + m, "x\n" + m + "\ny"} {
			if strings.HasPrefix(src, "* ") {
				continue // a list item; see below
			}
			tests = append(tests, divCase{src, src, docOf(pText(src))})
		}
	}
	for _, src := range []string{"a_b", "snake__case", "snake__case__name", "***", "* * *", "** *", "___", "x\n***\ny"} {
		tests = append(tests, divCase{src, src, docOf(pText(src))})
	}
	checkDivs(t, append(tests,
		divCase{"star item", "* a *", docOf(item(pText("a *")))},
		divCase{"literal run inside emphasis", "*a * b*", docOf(pOf(italic(txt("a * b"))))},
		divCase{"intraword underscore inside emphasis", "_a_b_", docOf(pOf(italic(txt("a_b"))))},
	))
}

// Acceptance: escaped markers, and markers in inline code, code blocks and
// math, give no error.
func TestEmphasisMarkersAsContent(t *testing.T) {
	var tests []divCase
	for _, m := range []string{"*", "**", "_", "__"} {
		escaped := strings.Repeat(`\`+m[:1], len(m))
		for _, s := range []struct{ escaped, plain string }{
			{escaped + "a", m + "a"}, {"a" + escaped, "a" + m}, {escaped + "a" + escaped, m + "a" + m},
		} {
			tests = append(tests, divCase{"escaped " + s.plain, s.escaped, docOf(pText(s.plain))})
		}
		for _, s := range []string{m + "a", "a" + m} {
			q := fmt.Sprintf("%q", s)
			tests = append(tests,
				divCase{"inline code " + s, "x `" + s + "`", docOf(pOf(txt("x "), node("Code "+q)))},
				divCase{"inline math " + s, "x $" + s + "$", docOf(pOf(txt("x "), node("MathInline "+q)))},
				divCase{"code block " + s, "```\n" + s + "\n```", docOf(node(fmt.Sprintf(`CodeBlock lang="" text=%q`, s+"\n")))},
				divCase{"display math " + s, "$$\n" + s + "\n$$", docOf(node("MathDisplay {} " + q))},
			)
		}
	}
	checkDivs(t, tests)

	// A marker in verbatim content is no partner either.
	checkEmphasis(t, []emphasisCase{
		{"partner in code", "*a `b*`", docOf(pOf(txt("*a "), node(`Code "b*"`))), one("1:1", "*")},
		{"partner in math", "_a $b_$", docOf(pOf(txt("_a "), node(`MathInline "b_"`))), one("1:1", "_")},
	})
}

// A marker cannot be closed in another block. Each table cell, caption and
// footnote definition is a block of its own here.
func TestEmphasisBlocks(t *testing.T) {
	two := func(a, b, m string) []noPartner { return []noPartner{{a, m}, {b, m}} }
	tab := "| h |\n|---|\n"
	table := func(cap []string) string { return docOf(node("Table {}", row("h"), cap)) }
	checkEmphasis(t, []emphasisCase{
		{"line break in a paragraph", "*a\nb*", docOf(pOf(italic(txt("a\nb")))), nil},
		{"paragraphs", "*a\n\nb*", docOf(pText("*a"), pText("b*")), two("1:1", "3:2", "*")},
		{"items", "- __a\n- b__", docOf(node("List bullet", node("ListItem", pText("__a")), node("ListItem", pText("b__")))),
			two("1:3", "2:4", "__")},
		{"heading", "# *a\nb*", docOf(node("Heading level=1", txt("*a")), pText("b*")), two("1:3", "2:2", "*")},
		{"quote", "> _a\n\nb_", docOf(node("Blockquote", pText("_a")), pText("b_")), two("1:3", "3:2", "_")},
		{"around a directive", "**a\n{toc}\nb**", docOf(pText("**a"), node("Directive toc []"), pText("b**")), two("1:1", "3:2", "**")},
		{"cells", "| *a | b* |\n|---|---|", docOf(node("Table {}", row("*a", "b*"))), two("1:3", "1:9", "*")},
		{"rows", "| h |\n|---|\n| __a |\n| b__ |", docOf(node("Table {}", row("h"), row("__a"), row("b__"))), two("3:3", "4:4", "__")},
		{"table caption", tab + ": **a", table(caption("**a")), one("3:3", "**")},
		{"caption and next paragraph", tab + ": *a\nb*", docOf(node("Table {}", row("h"), caption("*a")), pText("b*")), two("3:3", "4:2", "*")},
		{"figure caption", "![*a](p)\nb*", docOf(node(`Figure "p" {}`, caption("*a")), pText("b*")), two("1:3", "2:2", "*")},
		{"footnote definition", "*x[^1]\n\n[^1]: n*", docOf(pOf(txt("*x"), node(`Footnote "1"`, txt("n*")))), two("1:1", "3:8", "*")},
		{"footnote inside emphasis", "*x[^1]*\n\n[^1]: _n", docOf(pOf(italic(txt("x"), node(`Footnote "1"`, txt("_n"))))), one("3:7", "_")},
	})

	// Nothing inside a figure line that cannot be read is reported.
	checkMathErrors(t, []mathErrCase{
		{"unreadable figure line", "![*a", docOf(pText("![*a")), at(codeFigure, "1:1")},
	})
}

// The characters of a valid attribute set are not content. In a set that is
// not valid, or not at its place, they are.
func TestEmphasisAndAttributes(t *testing.T) {
	h := func(in ...[]string) string { return docOf(node("Heading level=1", in...)) }
	checkEmphasis(t, []emphasisCase{
		{"heading label", "# T {#sec:a_}", h(txt("T")), nil},
		{"heading label after emphasis", "# _T_ {#sec:_a_}", h(italic(txt("T"))), nil},
		{"underscore in the set does not close", "# _a {#sec:b_}", h(txt("_a")), one("1:3", "_")},
		{"set does not close two characters", "# __a {#sec:b__}", h(txt("__a")), one("1:3", "__")},
		{"table caption", "| h |\n|---|\n: _c {#tbl:b_}", docOf(node("Table {#tbl:b_}", row("h"), caption("_c"))), one("3:3", "_")},
		{"figure", "![c](p){#fig:a_}", docOf(node(`Figure "p" {#fig:a_}`, caption("c"))), nil},
		{"display math", "$$ x $$ {#eq:a_}", docOf(node(`MathDisplay {#eq:a_} "x"`)), nil},

		{"malformed set", "# T {#sec:_a b}", h(txt("T {#sec:_a b}")), one("1:11", "_")},
		{"escaped set", `# T \{#sec:a_}`, h(txt("T {#sec:a_}")), one("1:13", "_")},
		{"set in a paragraph", "T {#sec:_a}", docOf(pText("T {#sec:_a}")), one("1:9", "_")},
	})
	// A pair is not allowed on a heading (task 065), but its characters are still not content.
	checkMathErrors(t, []mathErrCase{
		{"star in the set does not close", "# *a {k=b*}", h(txt("*a")), []string{codeEmphasis + "@1:3", codeHeading + "@1:1"}},
	})
}

// Acceptance: all are reported together in source order, also with errors of
// other markers; columns count bytes.
func TestEmphasisErrorsInOrder(t *testing.T) {
	src := strings.Join([]string{
		"ж *а и **б",      // 1: ж is two bytes
		"",                //
		"# Щюя__",         // 3
		"",                //
		"- _ъ [@] ь*",     // 5
		"",                //
		"| я | **ю |",     // 7
		"|---|-----|",     //
		"",                //
		"край [^1] ж**",   // 10
		"",                //
		"[^1]: бел_ежка_", // 12: only the last can close
	}, "\n")
	_, _, errs := parseLabels(t, src, "t.md")
	var got []string
	for _, e := range errs {
		got = append(got, fmt.Sprintf("%s@%d:%d", e.Code, e.Line, e.Col))
	}
	em := func(pos string) string { return codeEmphasis + "@" + pos }
	want := []string{
		em("1:4"), em("1:11"), em("3:9"), em("5:3"), codeCitation + "@5:7", em("5:13"),
		em("7:8"), em("10:17"), em("12:22"),
	}
	if g, w := strings.Join(got, "\n"), strings.Join(want, "\n"); g != w {
		t.Errorf("got:\n%s\nwant:\n%s", g, w)
	}
}
