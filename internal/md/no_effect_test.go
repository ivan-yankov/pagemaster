package md

import (
	"fmt"
	"strings"
	"testing"
)

// Tests for task 065: attributes and info string text that would have no
// effect are errors (doc 03, Attributes, Math capture rules and Code blocks;
// D-71).

const (
	codeHeading  = "E-SRC-HEADING"
	codeCodeInfo = "E-SRC-CODE-INFO"
)

// attrsHost is an element that takes only `#id` and `-`.
type attrsHost struct {
	name, src  string // src is the element without a set
	node       []string
	id         string // a valid label
	code       string
	start, end string // the message before the item, and the hint
}

var attrsHosts = []attrsHost{
	{"heading", "# T", node("Heading level=1", txt("T")), "sec:a", codeHeading, "invalid heading attributes",
		`only "#sec:name" ("#app:name" for an appendix) and "-" are allowed after a heading, for example "# Title {#sec:name}"`},
	{"display math", "$$ x $$", node(`MathDisplay {} "x"`), "eq:a", codeMathSyntax, "invalid attributes of display math",
		`only "#eq:name" and "-" are allowed, for example "$$ x $$ {#eq:name}"`},
}

// message is the whole error for an item, such as `class ".big"`.
func (h attrsHost) message(pos, item string) string {
	return fmt.Sprintf("t.md:%s: %s: %s: %s is not allowed here (hint: %s)", pos, h.code, h.start, item, h.end)
}

// checkErrorText compares the errors with their messages and hints, in the
// order in which they are reported.
func checkErrorText(t *testing.T, src string, want ...string) {
	t.Helper()
	_, _, errs := parseLabels(t, src, "t.md")
	var got []string
	for _, e := range errs {
		got = append(got, e.Error())
	}
	if g, w := strings.Join(got, "\n"), strings.Join(want, "\n"); g != w {
		t.Errorf("source: %q\ngot errors:\n%s\nwant:\n%s", src, g, w)
	}
}

// Regression, cases 1 and 2. Acceptance: a class or a pair, alone and with
// `#id` or `-`, is one error that names the first item, classes before pairs.
// The element stays without its set, and the label is not registered.
func TestAttrsWithoutEffect(t *testing.T) {
	const class, pair = `class ".big"`, `attribute "size"`
	for _, h := range attrsHosts {
		for _, tc := range []struct{ set, item string }{
			{"{color=red width=3}", `attribute "color"`},
			{"{.big size=3}", class},
			{"{.big}", class},
			{"{size=3}", pair},
			{"{#ID .big}", class},
			{"{.big #ID}", class},
			{"{#ID size=3}", pair},
			{"{- .big}", class},
			{"{size=3 -}", pair},
			{"{#ID - size=3 .big .c}", class},
			{"{size=3 .big}", class},
			// A label of a dropped set gets no error of its own.
			{"{#bad .big}", class},
		} {
			t.Run(h.name+" "+tc.set, func(t *testing.T) {
				src := h.src + " " + strings.ReplaceAll(tc.set, "ID", h.id)
				checkErrorText(t, src, h.message("1:1", tc.item))
				doc, labels, _ := parseLabels(t, src, "t.md")
				if got, want := dumpDivs(doc, false), docOf(h.node); got != want {
					t.Errorf("got:\n%s\nwant:\n%s", got, want)
				}
				for _, n := range headings(doc) {
					if got := fmtAttrs(n.Attrs); got != "{}" {
						t.Errorf("heading attrs = %s, want none", got)
					}
				}
				if _, ok := labels.Lookup(h.id); ok {
					t.Error("the label of a dropped set is registered")
				}
			})
		}
	}
}

// Acceptance: a label in a dropped set does not count as a definition.
func TestDroppedLabelIsNoDuplicate(t *testing.T) {
	for _, h := range attrsHosts {
		good, bad := h.src+" {#"+h.id+"}\n", h.src+" {#"+h.id+" .big}\n"
		for _, tc := range []struct{ name, src, errPos, labelPos string }{
			{"dropped first", bad + "\n" + good, "1:1", "t.md:3:1"},
			{"dropped second", good + "\n" + bad, "3:1", "t.md:1:1"},
		} {
			t.Run(h.name+", "+tc.name, func(t *testing.T) {
				checkErrorText(t, tc.src, h.message(tc.errPos, `class ".big"`))
				_, labels, _ := parseLabels(t, tc.src, "t.md")
				if l, ok := labels.Lookup(h.id); !ok || l.Pos.String() != tc.labelPos {
					t.Errorf("label = %+v, %v; want it at %s", l, ok, tc.labelPos)
				}
			})
		}
	}
}

// Acceptance: the sets with an effect give no error on all heading levels and
// on display math, and the label is registered.
func TestAttrsWithEffect(t *testing.T) {
	type host struct{ src, id string }
	hosts := []host{{"$$ x $$", "eq:a"}}
	for level := 1; level <= 6; level++ {
		hosts = append(hosts, host{strings.Repeat("#", level) + " T", "sec:a"})
	}
	for _, h := range hosts {
		for _, tc := range []struct{ set, attrs string }{
			{"{-}", "{-}"}, {"{- -}", "{-}"}, {"{#ID}", "{#ID}"}, {"{#ID -}", "{#ID -}"},
		} {
			src := h.src + " " + strings.ReplaceAll(tc.set, "ID", h.id)
			t.Run(src, func(t *testing.T) {
				checkErrorText(t, src)
				doc, labels, _ := parseLabels(t, src, "t.md")
				var got []string
				for _, n := range headings(doc) {
					got = append(got, fmtAttrs(n.Attrs))
				}
				for _, n := range displays(doc) {
					got = append(got, fmtAttrs(n.Attrs))
				}
				if want := strings.ReplaceAll(tc.attrs, "ID", h.id); strings.Join(got, ",") != want {
					t.Errorf("attrs = %q, want %s", got, want)
				}
				if _, ok := labels.Lookup(h.id); ok != strings.Contains(tc.set, "#") {
					t.Errorf("label %s registered: %v", h.id, ok)
				}
			})
		}
	}
}

// Acceptance: a set on a heading that is not well formed or not at the end of
// the line stays literal text without an error, also with a class or a pair.
func TestMalformedHeadingSetIsText(t *testing.T) {
	for _, text := range []string{
		"T {#sec:a word}", "T {.big word}", "T {size=3 word}", "T {#}", "T {.}", "T {#a #b}", "T {#a #b .big}", "T {.big} more",
	} {
		t.Run(text, func(t *testing.T) {
			checkMathErrors(t, []mathErrCase{{"text", "# " + text, docOf(node("Heading level=1", txt(text))), nil}})
		})
	}
}

// Acceptance: a formula with two faults gives one math error, the first in the
// order of doc 03. A set with an item that is not allowed is dropped also when
// another error is reported.
func TestMathFaultRank(t *testing.T) {
	const (
		delimiter = "string is never closed"
		single    = `single "$"`
		empty     = "display math is empty"
		after     = "after display math"
		item      = `class ".big" is not allowed here`
	)
	for _, tc := range []struct{ src, source, code, message string }{
		{`$$ "a $$ {#eq:a .big}`, `"a`, codeMathDelimiter, delimiter},
		{"$$ a $ b $$ {#eq:a .big}", "a $ b", codeMathSyntax, single},
		{"$$ $ $$ text", "$", codeMathSyntax, single},
		{"$$ $$ {#eq:a .big}", "", codeMathSyntax, empty},
		{"$$ $$ text", "", codeMathSyntax, empty},
		{"$$ x $$ {#eq:a .big} text", "x", codeMathSyntax, after},
		{"$$ x $$ {.big word}", "x", codeMathSyntax, after},
		{"$$ x $$ {.big} {#eq:a}", "x", codeMathSyntax, after},
		{"$$ x $$ {#eq:a .big}", "x", codeMathSyntax, item},
	} {
		t.Run(tc.src, func(t *testing.T) {
			doc, labels, errs := parseLabels(t, tc.src, "t.md")
			if got := divErrors(t, errs, "t.md"); strings.Join(got, ",") != tc.code+"@1:1" {
				t.Fatalf("errors = %v, want one %s at 1:1", got, tc.code)
			}
			if !strings.Contains(errs[0].Message, tc.message) {
				t.Errorf("message = %q, want it to contain %q", errs[0].Message, tc.message)
			}
			if got, want := dumpDivs(doc, false), docOf(node(fmt.Sprintf("MathDisplay {} %q", tc.source))); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
			if _, ok := labels.Lookup("eq:a"); ok {
				t.Error("the label of a dropped set is registered")
			}
		})
	}
}

// codeOf is a code block with the text "a\n".
func codeOf(lang string) []string {
	return node(fmt.Sprintf("CodeBlock lang=%q text=%q", lang, "a\n"))
}

// Regression, case 3. Acceptance: text after the first word of the info string
// is one error at the opening fence that quotes the text. The block keeps its
// language and content.
func TestInfoStringText(t *testing.T) {
	const hint = `write only the language name after the opening fence, for example "python"`
	for _, tc := range []struct{ info, lang, quoted string }{
		{`python {.numberLines} title="x.py"`, "python", `"{.numberLines} title=\"x.py\""`},
		{"python x", "python", `"x"`},
		{"python\tx", "python", `"x"`},
		{" \tpython \t x \t", "python", `"x"`},
		{"nolang x", "nolang", `"x"`},
		{"nolang\tx", "nolang", `"x"`},
		{"go {=typst}", "go", `"{=typst}"`},
		{"go\t{=typst}", "go", `"{=typst}"`},
		{"go дума  b\tc", "go", `"дума  b\tc"`},
		{"go \x1b[31mx\x7f", "go", `"\x1b[31mx\x7f"`},
	} {
		for _, fence := range []string{"```", "~~~"} {
			t.Run(fence+tc.info, func(t *testing.T) {
				src := "x\n\n  " + fence + tc.info + "\n  a\n  " + fence + "\n"
				checkErrorText(t, src, "t.md:3:3: "+codeCodeInfo+": unexpected "+tc.quoted+" after the language of a code block (hint: "+hint+")")
				doc, _, _ := parseLabels(t, src, "t.md")
				if got, want := dumpDivs(doc, false), docOf(pText("x"), codeOf(tc.lang)); got != want {
					t.Errorf("got:\n%s\nwant:\n%s", got, want)
				}
			})
		}
	}
}

// Acceptance: an info string of one word or none gives no error, also with
// white space around it. `{=typst}` stays raw Typst, any other info string that
// starts with `{` gives only E-SRC-RAW (all forms are in TestRawTypstInfo), and
// a block that is also not closed gives only E-SRC-CODE-UNCLOSED.
func TestInfoStringOtherResults(t *testing.T) {
	for _, fence := range []string{"```", "~~~"} {
		block := func(info string) string { return fence + info + "\na\n" + fence }
		var tests []mathErrCase
		for _, tc := range []struct{ info, lang string }{
			{"", ""}, {" \t ", ""}, {"python", "python"}, {" python ", "python"}, {"\tpython\t", "python"},
			{" \tnolang \t", "nolang"}, {"python{.numberLines}", "python{.numberLines}"},
		} {
			tests = append(tests, mathErrCase{fmt.Sprintf("%s%q", fence, tc.info), block(tc.info), docOf(codeOf(tc.lang)), nil})
		}
		checkCRLFErrors(t, tests)
		checkMathErrors(t, []mathErrCase{
			{fence + " raw", block(" {=typst}\t"), docOf(raw("a\n")), nil},
			{fence + " text after the braces", block("{.python} x"), docOf(codeOf("{.python} x")), at(codeRaw, "1:1")},
			{fence + " not closed", fence + "python x\na\n", docOf(codeOf("python")), at(codeCodeUnclosed, "1:1")},
			{fence + " not closed, TAB", fence + "python\tx\na\n", docOf(codeOf("python")), at(codeCodeUnclosed, "1:1")},
			{fence + " not closed, in item", "- " + fence + "python x\n  a\nb", docOf(item(codeOf("python")), pText("b")), at(codeCodeUnclosed, "1:3")},
		})
	}
}

// checkCRLFErrors checks the cases, and their errors also with CRLF line ends.
// Unlike checkCRLF it does not compare the tree: code keeps its line ends.
func checkCRLFErrors(t *testing.T, tests []mathErrCase) {
	t.Helper()
	checkMathErrors(t, tests)
	for _, tc := range tests {
		tc.name, tc.src, tc.tree = tc.name+" with CRLF", strings.ReplaceAll(tc.src, "\n", "\r\n"), ""
		checkMathErrors(t, []mathErrCase{tc})
	}
}

// Acceptance: the errors stand at the start of the element in every container,
// also with CRLF line ends.
func TestNoEffectPositions(t *testing.T) {
	for _, e := range []struct {
		name, code string
		lines      []string
	}{
		{"heading", codeHeading, []string{"## T {.big}"}},
		{"display math", codeMathSyntax, []string{"$$", "x", "$$ {.big}"}},
		{"code", codeCodeInfo, []string{"```go x", "a", "```"}},
	} {
		in := func(first, prefix string) string { return first + strings.Join(e.lines, "\n"+prefix) + "\n" }
		checkCRLFErrors(t, []mathErrCase{
			{e.name + ", top level", "p\n\n" + in("", ""), "", at(e.code, "3:1")},
			{e.name + ", indented", in("  ", "  "), "", at(e.code, "1:3")},
			{e.name + ", list item", "- p\n\n" + in("  ", "  "), "", at(e.code, "3:3")},
			{e.name + ", item marker line", in("- ", "  "), "", at(e.code, "1:3")},
			{e.name + ", block quote", in("> ", "> "), "", at(e.code, "1:3")},
			{e.name + ", div", "::: {.a}\n" + in("", "") + ":::\n", "", at(e.code, "2:1")},
			{e.name + ", item in quote", in("> - ", ">   "), "", at(e.code, "1:5")},
		})
	}
}

// Acceptance: all faulty elements are reported in one run, in source order and
// with the name of their content file.
func TestNoEffectErrorsInOrder(t *testing.T) {
	_, errs := parseFiles(t,
		"b.md", "# A {.a}\n\n```go x\n```\n\n$$ x $$ {k=v}\n\n- ## B {k=v}\n\n~~~go\ty\n~~~\n",
		"a.md", "p\n\n$$ y $$ {.c}\n\n> # C {.c}\n\n```go z\n```\n")
	var got []string
	for _, e := range errs {
		got = append(got, posOf(e)+" "+e.Code)
	}
	want := []string{
		"b.md:1:1 " + codeHeading, "b.md:3:1 " + codeCodeInfo, "b.md:6:1 " + codeMathSyntax, "b.md:8:3 " + codeHeading, "b.md:10:1 " + codeCodeInfo,
		"a.md:3:1 " + codeMathSyntax, "a.md:5:3 " + codeHeading, "a.md:7:1 " + codeCodeInfo,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("errors:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
