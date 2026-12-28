package md

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for tasks 045 and 055: an unclosed string, block comment or raw text
// in math is E-SRC-MATH-DELIMITER (doc 03, Math capture rules).

// INV-SRC-7: strings, comments and raw text are read as in Typst, and the formula
// stays in the IR as written, with or without the error. Every body is
// tested as inline and as display math.
func TestINV_SRC_7_Delimiters(t *testing.T) {
	type body struct{ name, src string }
	unclosed := []body{
		{"comment", "a /* b"},
		{"string", `a "b`},
		{"only a comment opening", "/*"},
		{"only a quote", `"`},
		{"quote at the end", `a "`},
		{"second string", `"a" "b`},
		{"second comment", "/* a */ /* b"},
		{"string over lines", "\"a\nb"},
		{"comment over lines", "/* a\nb"},

		{"escaped quote in a string", `"a\"`},
		{"escaped dollar in a string", `"a\$`},
		{"even backslashes before a quote", `\\"a`},
		{"even backslashes before a comment", `\\/* a`},
		{"escaped slash before a comment", `\//* a`},
		{"escaped slash before a slash", `\// "a`},

		{"slash star slash", "/*/"},
		{"slash star slash and text", "a /*/ b"},
		{"nested comment closed once", "/* a /* b */ c"},
		{"nested comment after slash star slash", "/*/* a */"},
		{"backslash before the end of a comment", `/* a \*/ "b`},
		{"string after a comment with a quote", `/* " */ "a`},
		{"string after a comment with slashes", `/* // */ "a`},
		{"line comment in a string", `"a // b`},
		{"string after a string with a comment opening", `"/*" "a`},
		{"string after an unmatched comment end", `a */ "b`},
		// An unmatched `*/` is one token, so its `/` starts no comment.
		{"comment directly after an unmatched comment end", "a *//* b"},
		{"string directly after an unmatched comment end", `a */"b`},
		{"only an unmatched comment end and a quote", `*/"`},
		{"escaped star before a comment", `a \*/* b`},

		{"string after a line comment", "a // c\n\"b"},
		{"comment after a line comment", "a // c\n/* b"},
		{"backslash before the end of a line comment", "a // c \\\n\"b"},
		// Raw text.
		{"raw text", "a #[`] b"},
		{"raw text of three backticks", "a #[```] b"},
		{"three backticks and then two", "#[```a``] b"},
		{"three backticks and then one", "#[```a`] b"},
		{"four backticks and then three", "#[````a```] b"},
		{"six backticks are one run", "#[``````] b"},
		{"one backtick closed by two", "#[`a``] b"},
		{"three backticks closed by four", "#[```a````] b"},
		{"raw text after empty raw text", "#[``a`] b"},
		{"second raw text", "#[`a` `b] c"},
		{"second raw text of three backticks", "#[`a` ```b`] c"},
		{"raw text directly after the hash", "#`a"},
		{"raw text over lines", "#[`a\nb] c"},
		{"escaped backtick and then one", "#[\\`a`] b"},
		{"escaped backtick before a run", "#[\\``] b"},
		{"even backslashes before a backtick", "#[\\\\`] b"},
		{"raw text after a closed string", "#[x] \"`\" #[`] b"},
		{"raw text after a closed comment", "#[/* ` */ `] b"},
		{"raw text after a line comment", "#[x // `\n`] b"},
		{"raw text after a URL and a line end", "#[https://x.org\n`] b"},
		{"backtick in math mode after markup", "#[x] a ` b"},
		{"hash after an escaped one", "\\# #[`] b"},
		{"hash after one in a string", "\"#\" #[`] b"},
		{"hash after one in a comment", "/* # */ #[`] b"},
		{"even backslashes before the hash", "\\\\#[`] b"},
		// The formula is an error if one of the two readings fails.
		{"string after a quote in raw text", "#[`\"`] \"a"},
		{"comment after a comment opening in raw text", "#[`/*`] /* a"},
		{"quote in raw text", "#[`5\"`]"},
		{"comment opening in raw text", "#[`/*`]"},
		{"raw text with a quote", "#[`\"] b"},
		{"raw text with a comment opening", "#[`/*] b"},
	}
	closed := []body{
		{"string", `"a" b`},
		{"comment", "/* a */ b"},
		{"empty string", `"" b`},
		{"empty comment", "/**/ a"},
		{"stars only", "/***/ a"},
		{"string over lines", "\"a\nb\""},
		{"comment over lines", "/* a\nb */ c"},

		{"escaped quote outside a string", `a \" b`},
		{"escaped comment opening", `a \/* b`},
		{"escaped quote in a string", `"a\"b"`},
		{"escaped backslash in a string", `"a\\" b`},
		{"dollar next to strings", `"a" \$ "b"`},

		{"slash star slash, closed", "/*/ a */ b"},
		{"nested comment", "/* a /* b */ c */ d"},
		{"nested comment after slash star slash", "/*/* a */ b */ c"},
		{"backslash before the end of a comment", `/* a \*/ b`},
		{"comment opening in a string", `"a /* b" c`},
		{"slashes in a string", "\"a // b\nc\" d"},
		{"quote in a comment", `/* " */ a`},
		{"slashes in a comment", "/* // */ a"},
		{"unmatched comment end", "a */ b"},
		{"star directly after an unmatched comment end", "a */* b"},
		{"two unmatched comment ends", "a */*/ b"},
		{"comment directly after an unmatched comment end", "a *//* b */ c"},
		{"line comment directly after an unmatched comment end", `a */// "b`},
		{"slash and star apart", "a / * b"},

		{"quote in a line comment", `a // "b`},
		{"comment opening in a line comment", "a // /* b"},
		{"star after slashes", "a //* b"},
		{"text after a line comment", "a // \"c\nb"},

		{"raw text", "a #[`c`] b"},
		{"empty raw text", "a #[``] b"},
		{"raw text of three backticks", "#[```a b```] c"},
		{"raw text of four backticks", "#[````a b````] c"},
		{"one backtick in three", "#[```a ` b```] c"},
		{"two backticks in three", "#[```a `` b```] c"},
		{"three backticks in four", "#[````a ``` b````] c"},
		{"raw text over lines", "#[`a\nb`] c"},
		{"raw text of three backticks over lines", "#[```a\nb```] c"},
		{"one backtick closed by three", "#[`a```] b"},
		{"three backticks closed by five", "#[```a`````] b"},
		{"two raw texts", "#[`a` `b`] c"},
		{"raw text directly after the hash", "#`a` b"},
		// A backslash in raw text escapes nothing.
		{"backslash before the closing backtick", "#[`a\\`] b"},
		{"escaped backtick in markup", "#[a\\`b] c"},
		{"three escaped backticks in markup", "#[\\`\\`\\`a] b"},
		{"backtick in a string", "#\"`\" b"},
		{"backtick in a block comment", "#[a /* ` */ b] c"},
		{"backtick in a line comment", "#[a // `\nb] c"},
		{"paired quotes in raw text", "#[`\"a\"`] b"},
		{"closed comment in raw text", "#[`/* a */`] b"},
		{"slashes in raw text", "#[`//`] b"},
		// Without a hash before it, a backtick is a character of math mode.
		{"backtick in math mode", "a ` b"},
		{"backtick before markup", "a ` b #[x]"},
		{"backtick after an escaped hash", "a \\# ` b"},
		{"backtick after a hash in a string", "\"#\" ` b"},
		{"backtick after a hash in a block comment", "/* # */ ` b"},
		{"backtick after a hash in a line comment", "a // #\n` b"},
		// Limit: Typst has no string or comment here, so it opens raw text.
		{"limit, backtick between quotes in markup", "#[5\" ` 6\"]"},
		{"limit, backtick after a URL", "#[https://x.org `]"},
		// Limit: the backtick in math mode pairs with the one that opens raw
		// text, so the unclosed raw text is missed.
		{"limit, backtick in math mode and three in markup", "#[x] ` a #[```] b"},
		{"limit, backtick in math mode and one in markup", "#[x] ` a #[`] b"},
		{"limit, formula that closes raw text of an earlier one", "c ` ] d"},
	}
	// The line ends of a `//` comment are those of Typst.
	for _, e := range []string{"\n", "\r\n", "\r", "\v", "\f", "\u0085", "\u2028", "\u2029"} {
		unclosed = append(unclosed, body{fmt.Sprintf("line comment ended by %+q", e), "a // c" + e + `"b`})
		closed = append(closed, body{fmt.Sprintf("line comment ended by %+q", e), `a // "c` + e + "b"})
	}
	// The UTF-8 form of U+0445 has a byte 0x85, but is not U+0085.
	for _, e := range []string{" ", "\t", "\u00a0", "\u2027", "\u0445"} {
		closed = append(closed, body{fmt.Sprintf("line comment not ended by %+q", e), "a // c" + e + `"b`})
	}

	check := func(kind, code string, bodies []body) {
		var tests []mathErrCase
		for _, b := range bodies {
			q := fmt.Sprintf("%q", b.src)
			inline := mathErrCase{name: "inline, " + kind + " " + b.name, src: "p $" + b.src + "$ q",
				tree: docOf(pOf(txt("p "), node("MathInline "+q), txt(" q")))}
			display := mathErrCase{name: "display, " + kind + " " + b.name, src: "p\n\n  $$ " + b.src + " $$\n\nq",
				tree: docOf(pText("p"), node("MathDisplay {} "+q), pText("q"))}
			if code != "" {
				inline.want, display.want = at(code, "1:3"), at(code, "3:3")
			}
			tests = append(tests, inline, display)
		}
		checkMathErrors(t, tests)
	}
	check("unclosed", codeMathDelimiter, unclosed)
	check("closed", "", closed)
}

// The error of an inline formula is at its opening `$`, in every container
// and once per formula.
func TestMathDelimiterInline(t *testing.T) {
	m := node(`MathInline "\"a"`)
	d := func(pos ...string) []string {
		var out []string
		for _, p := range pos {
			out = append(out, codeMathDelimiter+"@"+p)
		}
		return out
	}
	checkMathErrors(t, []mathErrCase{
		{"two formulas", `x $"a$ y $"a$`, docOf(pOf(txt("x "), m, txt(" y "), m)), d("1:10", "1:3")},
		{"valid formula after", `$"a$ $b$`, docOf(pOf(m, txt(" "), node(`MathInline "b"`))), d("1:1")},
		{"second line", "x\nyz $\"a$", docOf(pOf(txt("x\nyz "), m)), d("2:4")},
		{"over a CRLF", "x $\"a\r\nb$", docOf(pOf(txt("x "), node(`MathInline "\"a\r\nb"`))), d("1:3")},
		{"heading", `# $"a$ {#sec:a}`, docOf(node("Heading level=1", m)), d("1:3")},
		{"item", `- $"a$`, docOf(item(pOf(m))), d("1:3")},
		{"quote", `> $"a$`, docOf(node("Blockquote", pOf(m))), d("1:3")},
		{"emphasis", `*$"a$*`, docOf(pOf(node("Emphasis", m))), d("1:2")},
		{"table cell", "| $\"a$ |\n|---|", docOf(node("Table {}", rowOf(m))), d("1:3")},
		{"figure caption", `![$"a$](p)`, docOf(node(`Figure "p" {}`, node("Caption", m))), d("1:3")},
		{"footnote", "x[^1]\n\n[^1]: $\"a$", docOf(pOf(txt("x"), fn("1", m))), d("3:7")},

		// pgm ends math at an unescaped `$`, also inside a string.
		{"dollar in a string", `$"a$b"$`, docOf(pOf(m, txt(`b"$`))), d("1:1")},
		{"dollar before a digit in a string", `$"a$5"$`, docOf(pOf(txt(`$"a`), node(`MathInline "5\""`))), d("1:4")},
		{"dollar in raw text", "$#[`$`]$", docOf(pOf(node("MathInline \"#[`\""), txt("`]$"))), d("1:1")},
		// No formula, no error.
		{"literal dollar", `a $"b c`, docOf(pText(`a $"b c`)), nil},
		{"code", "`$\"a$`", docOf(pOf(node(`Code "$\"a$"`))), nil},
	})
}

// Limit (doc 03): markup and raw text embedded in math are read by the same
// rules, although Typst accepts a lone quote there. An escaped quote works.
func TestMathDelimiterEmbeddedMarkup(t *testing.T) {
	const quote, escaped = `#[5" pipe]`, `#[5\" pipe]`
	tree := func(kind, src string) []string { return node(fmt.Sprintf("%s %q", kind, src)) }
	checkMathErrors(t, []mathErrCase{
		{"inline, quote", "$" + quote + "$", docOf(pOf(tree("MathInline", quote))), at(codeMathDelimiter, "1:1")},
		{"inline, escaped quote", "$" + escaped + "$", docOf(pOf(tree("MathInline", escaped))), nil},
		{"display, quote", "$$ " + quote + " $$", docOf(tree("MathDisplay {}", quote)), at(codeMathDelimiter, "1:1")},
		{"display, escaped quote", "$$ " + escaped + " $$", docOf(tree("MathDisplay {}", escaped)), nil},
		{"inline, quote in raw text", "$#[`5\"`]$", docOf(pOf(tree("MathInline", "#[`5\"`]"))), at(codeMathDelimiter, "1:1")},
		{"inline, comment opening in raw text", "$#[`/*`]$", docOf(pOf(tree("MathInline", "#[`/*`]"))), at(codeMathDelimiter, "1:1")},
	})
}

// At most one math error per formula, the first of UNCLOSED, DELIMITER and
// SYNTAX. Label errors are separate.
func TestMathDelimiterRank(t *testing.T) {
	tree := func(source string) string { return docOf(node("MathDisplay {} " + source)) }
	delimiter, unclosed := at(codeMathDelimiter, "1:1"), at(codeMathUnclosed, "1:1")
	checkMathErrors(t, []mathErrCase{
		{"string in an unclosed formula", `$$ "a`, tree(`"\"a"`), unclosed},
		{"comment in an unclosed formula", "$$ /* a", tree(`"/* a"`), unclosed},
		{"blank line in a string", "$$ \"a\n\nb\" $$", docOf(node(`MathDisplay {} "\"a"`), pText(`b" $$`)), unclosed},
		{"unclosed, string and single dollar", `$$ "a $ b`, tree(`"\"a $ b"`), unclosed},

		{"string and single dollar", `$$ "a $ b $$`, tree(`"\"a $ b"`), delimiter},
		{"comment and single dollar", "$$ a $ /* b $$", tree(`"a $ /* b"`), delimiter},
		{"string and text after", `$$ "a $$ text`, tree(`"\"a"`), delimiter},
		{"double dollar in a string", `$$ "a$$b" $$`, tree(`"\"a"`), delimiter},

		{"single dollar in a closed string", `$$ "a$b" $$`, tree(`"\"a$b\""`), at(codeMathSyntax, "1:1")},
		{"single dollar in a closed comment", "$$ /* $ */ a $$", tree(`"/* $ */ a"`), at(codeMathSyntax, "1:1")},

		{"raw text in an unclosed formula", "$$ #[`", tree("\"#[`\""), unclosed},
		{"blank line in raw text", "$$ #[`a\n\nb", docOf(node("MathDisplay {} \"#[`a\""), pText("b")), unclosed},
		{"raw text and single dollar", "$$ #[`] a $ b $$", tree("\"#[`] a $ b\""), delimiter},
		{"raw text and text after", "$$ #[`] $$ text", tree("\"#[`]\""), delimiter},
		{"double dollar in raw text", "$$ #[`$$`] $$", tree("\"#[`\""), delimiter},
		{"raw text and string", "$$ #[`] \"a $$", tree("\"#[`] \\\"a\""), delimiter},
		{"single dollar in closed raw text", "$$ #[`$`] $$", tree("\"#[`$`]\""), at(codeMathSyntax, "1:1")},

		{"label kept", `$$ "a $$ {#eq:a}`, docOf(node(`MathDisplay {#eq:a} "\"a"`)), delimiter},
		{"label error as well", `$$ "a $$ {#bad}`, "", []string{"E-SRC-LABEL-SYNTAX@1:1", codeMathDelimiter + "@1:1"}},
		{"two formulas", "$$ \"a $$\n\n$$ /* a $$", docOf(node(`MathDisplay {} "\"a"`), node(`MathDisplay {} "/* a"`)),
			[]string{codeMathDelimiter + "@1:1", codeMathDelimiter + "@3:1"}},
	})
}

// The message names what is not closed. When both readings of the formula find a
// fault, it is that of the reading with raw text.
func TestMathDelimiterMessage(t *testing.T) {
	names := []string{"string", "comment", "raw text"}
	for _, tc := range []struct{ name, src, want string }{
		{"raw text", "a #[`] b", "raw text"},
		{"raw text of three backticks", "a #[```] b", "raw text"},
		{"both readings, quote", "#[`\"] b", "raw text"},
		{"both readings, comment opening", "#[`/*] b", "raw text"},
		{"quote after closed raw text", "#[`\"`] \"a", "string"},
		{"quote in closed raw text", "#[`5\"`]", "string"},
		{"comment opening in closed raw text", "#[`/*`]", "comment"},
	} {
		for _, src := range []string{"$" + tc.src + "$", "$$ " + tc.src + " $$"} {
			t.Run(tc.name+", "+src, func(t *testing.T) {
				e := delimiterError(t, src)
				for _, name := range names {
					if got := strings.Contains(e.Message, name); got != (name == tc.want) {
						t.Errorf("message = %q, want it to name only %q", e.Message, tc.want)
					}
				}
			})
		}
	}
}

// Both forms of the hint for raw text have no error when they are applied.
func TestMathRawTextHint(t *testing.T) {
	for _, run := range []string{"`", "```", "````"} {
		t.Run(run, func(t *testing.T) {
			e := delimiterError(t, "$a #["+run+"c] b$")
			if !strings.Contains(e.Hint, "\\`") || !strings.Contains(e.Hint, "same number") {
				t.Errorf("hint = %q, want the same number of backticks, or \\` for each one", e.Hint)
			}
			for _, fixed := range []string{
				"a #[" + run + "c" + run + "] b",
				"a #[" + run + "c] b" + run, // directly before the closing "$"
				"a #[" + strings.Repeat("\\`", len(run)) + "c] b",
			} {
				for _, src := range []string{"$" + fixed + "$", "$$ " + fixed + " $$"} {
					if _, _, errs := parseLabels(t, src, "t.md"); len(errs) != 0 {
						t.Errorf("%s: errors = %v, want none", src, errs)
					}
				}
			}
		})
	}
}

// delimiterError parses src and returns its only error.
func delimiterError(t *testing.T, src string) *config.Error {
	t.Helper()
	_, _, errs := parseLabels(t, src, "t.md")
	if len(errs) != 1 || errs[0].Code != codeMathDelimiter {
		t.Fatalf("%s: errors = %v, want one %s", src, errs, codeMathDelimiter)
	}
	return errs[0]
}

// `\$` in a Typst string prints the backslash, so the hint for a `$` in a
// string gives the form of doc 03, with the dollar sign outside the string.
func TestMathDollarInStringHint(t *testing.T) {
	hint := func(t *testing.T, src string) string {
		_, _, errs := parseLabels(t, src, "t.md")
		if len(errs) != 1 || errs[0].Code != codeMathSyntax {
			t.Fatalf("errors = %v, want one %s", errs, codeMathSyntax)
		}
		return errs[0].Hint
	}
	t.Run("in a string", func(t *testing.T) {
		const form = `"a" \$ "b"`
		got := hint(t, `$$ "a$b" $$`)
		if !strings.Contains(got, form) || !strings.Contains(got, "outside") {
			t.Errorf("hint = %q, want it to put the dollar sign outside the string, as in %s", got, form)
		}
		if strings.Contains(got, `"a\$b"`) {
			t.Errorf("hint = %q suggests \\$ inside the string", got)
		}
	})
	t.Run("outside a string", func(t *testing.T) {
		if got := hint(t, "$$ a $ b $$"); !strings.Contains(got, `\$`) {
			t.Errorf(`hint = %q, want it to suggest \$`, got)
		}
	})
}
