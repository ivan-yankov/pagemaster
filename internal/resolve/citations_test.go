package resolve

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

const twoEntries = "@book{knuth1984,\n  title = {A},\n}\n\n@article{lamport1994,\n  title = {B},\n}\n"

// TestINV_REF_5: a citation key missing in the .bib is an error; an unused
// entry is a warning (doc 07).
func TestINV_REF_5(t *testing.T) {
	tests := []struct {
		name     string
		bib      string
		src      string
		want     []string
		warnings []string // "file:line key" of the unused entries
		text     string   // part of the first error
	}{
		{name: "all found and used", bib: twoEntries, src: "[@knuth1984; @lamport1994]\n"},
		{name: "missing key", bib: twoEntries, src: "[@knuth1984; @lamport1994]\n\nSee [@nobody].\n",
			want: []string{at("m.md:3:5", CodeUnknownCitation)}, text: `"nobody"`},
		{name: "missing key near an entry", bib: twoEntries, src: "[@knuth1984; @lamport1994] [@knuth1985]\n",
			want: []string{at("m.md:1:28", CodeUnknownCitation)}, text: `did you mean "knuth1984"?`},
		{name: "keys are case-sensitive", bib: "@book{knuth1984, title = {A}}\n", src: "[@Knuth1984] [@knuth1984]\n",
			want: []string{at("m.md:1:1", CodeUnknownCitation)}},
		{name: "every missing key of one citation", bib: "", src: "[@one; @two]\n",
			want: []string{at("m.md:1:1", CodeUnknownCitation), at("m.md:1:1", CodeUnknownCitation)}, text: `"one"`},
		{name: "unused entry", bib: twoEntries, src: "[@knuth1984]\n",
			warnings: []string{"refs.bib:5 lamport1994"}},
		{name: "no citation at all", bib: twoEntries, src: "Text.\n",
			warnings: []string{"refs.bib:1 knuth1984", "refs.bib:5 lamport1994"}},
		{name: "used in a footnote and a caption", bib: twoEntries,
			src: "x[^1]\n\n[^1]: [@knuth1984]\n\n![C [@lamport1994]](a.png)\n"},
		{name: "used only in code", bib: "@book{k, title = {A}}\n", src: "`[@k]`\n",
			warnings: []string{"refs.bib:1 k"}},
		{name: "error and warning together", bib: twoEntries, src: "[@knuth1984] [@nobody]\n",
			want: []string{at("m.md:1:14", CodeUnknownCitation)}, warnings: []string{"refs.bib:5 lamport1994"}},
		{name: "commented-out entry", bib: "% @book{old, title = {A}}\n@book{k, title = {B}}\n", src: "[@k] [@old]\n",
			want: []string{at("m.md:1:6", CodeUnknownCitation)}, text: `"old"`},
		{name: "unused entry after an escaped brace", bib: "@book{k, title = {x \\{ y}}\n@book{l, title = {B}}\n", src: "[@k]\n",
			warnings: []string{"refs.bib:2 l"}},

		// Task 050: an entry reached from a cited entry through crossref or
		// xdata is used. The first case is the reported bug.
		{name: "crossref parent",
			bib: "@inproceedings{paper, author = {A. Author}, title = {T}, crossref = {proc}}\n" +
				"@proceedings{proc, title = {Proceedings}, year = 2020, publisher = {P}}\n", src: "See [@paper].\n"},
		{name: "crossref parent before the child", bib: "@book{p, title = {P}}\n@book{k, crossref = {p}}\n", src: "[@k]\n"},
		{name: "xdata parent", bib: "@book{k, xdata = {p}}\n@xdata{p, year = 2020}\n", src: "[@k]\n"},
		{name: "xdata parent before the child", bib: "@xdata{p, year = 2020}\n@book{k, xdata = {p}}\n", src: "[@k]\n"},
		{name: "several xdata parents, one entry unused",
			bib: "@xdata{p, year = 2020}\n@book{k, xdata = {p, q,r}}\n@xdata{q, year = 1}\n@xdata{r, year = 2}\n@xdata{s, year = 3}\n",
			src: "[@k]\n", warnings: []string{"refs.bib:5 s"}},
		{name: "crossref and xdata in one entry", bib: "@book{k, xdata = {q}, crossref = {p}}\n@book{p, year = 1}\n@xdata{q, year = 2}\n", src: "[@k]\n"},
		{name: "crossref chain", bib: "@book{c, year = 1}\n@book{b, crossref = {c}}\n@book{a, crossref = {b}}\n", src: "[@a]\n"},
		{name: "xdata chain", bib: "@book{a, xdata = {b}}\n@xdata{b, xdata = {c}}\n@xdata{c, year = 1}\n", src: "[@a]\n"},
		{name: "mixed chain", bib: "@book{a, crossref = {b}}\n@book{b, xdata = {c}}\n@xdata{c, crossref = {d}}\n@book{d, year = 1}\n", src: "[@a]\n"},
		{name: "chain entered in the middle", bib: "@book{a, crossref = {b}}\n@book{b, crossref = {c}}\n@book{c, year = 1}\n", src: "[@b]\n",
			warnings: []string{"refs.bib:1 a"}},
		{name: "cited entry names itself", bib: "@book{a, crossref = {a}, xdata = {a}}\n", src: "[@a]\n"},
		{name: "uncited entry names itself", bib: "@book{a, crossref = {a}}\n", src: "Text.\n", warnings: []string{"refs.bib:1 a"}},
		{name: "cycle reached from a cited entry", bib: "@book{k, crossref = {a}}\n@book{a, crossref = {b}}\n@book{b, xdata = {a}}\n", src: "[@k]\n"},
		{name: "cited entry in a cycle", bib: "@book{a, crossref = {b}}\n@book{b, crossref = {a}}\n", src: "[@a]\n"},
		{name: "uncited cycle", bib: "@book{a, crossref = {b}}\n@book{b, xdata = {a}}\n@book{k, year = 1}\n", src: "[@k]\n",
			warnings: []string{"refs.bib:1 a", "refs.bib:2 b"}},
		{name: "parent of an uncited entry", bib: "@book{a, crossref = {p}}\n@book{p, year = 1}\n", src: "Text.\n",
			warnings: []string{"refs.bib:1 a", "refs.bib:2 p"}},
		{name: "parents not in the file", bib: "@book{k, crossref = {no}, xdata = {nope, p}}\n@xdata{p, year = 1}\n", src: "[@k]\n"},
		{name: "parent keys are case-sensitive", bib: "@book{k, crossref = {Proc}}\n@book{proc, year = 1}\n", src: "[@k]\n",
			warnings: []string{"refs.bib:2 proc"}},
		{name: "edge white space is part of the parent key", bib: "@book{k, crossref = { p}, xdata = {q }}\n@book{p, year = 1}\n@xdata{q, year = 1}\n", src: "[@k]\n",
			warnings: []string{"refs.bib:2 p", "refs.bib:3 q"}},
		{name: "crossref inside a value or a comment is no field",
			bib: "@book{k, note = {crossref = {p}}, % crossref = {q},\n year = 1}\n@book{p, year = 1}\n@book{q, year = 1}\n", src: "[@k]\n",
			warnings: []string{"refs.bib:3 p", "refs.bib:4 q"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, res, errs := checkFiles(t, tc.bib, file("m.md", tc.src))
			wantPlaces(t, errs, tc.want)
			wantHints(t, errs)
			if tc.text != "" && len(errs) > 0 && !strings.Contains(errs[0].Message+" "+errs[0].Hint, tc.text) {
				t.Errorf("error %v does not contain %q", errs[0], tc.text)
			}
			if len(res.Warnings) != len(tc.warnings) {
				t.Fatalf("got %d warnings, want %d:\n%v", len(res.Warnings), len(tc.warnings), res.Warnings)
			}
			wantHints(t, res.Warnings)
			for i, w := range tc.warnings {
				place, key, _ := strings.Cut(w, " ")
				g := res.Warnings[i]
				if g.Code != CodeUnusedEntry || g.File+":"+strconv.Itoa(g.Line) != place || g.Col < 1 ||
					!strings.Contains(g.Message, `"`+key+`"`) {
					t.Errorf("warning %d = %v, want %s at %s naming %q", i, g, CodeUnusedEntry, place, key)
				}
			}
		})
	}
}

// The keys are read from the .bib file; nothing else of it is interpreted
// (task scope: key extraction only).
func TestBibEntries(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string // "line key"
	}{
		{"empty", "", nil},
		{"entries in source order", twoEntries, []string{"1 knuth1984", "5 lamport1994"}},
		{"CRLF line ends", strings.ReplaceAll(twoEntries, "\n", "\r\n"), []string{"1 knuth1984", "5 lamport1994"}},
		{"entry type in any case, spaces around the key", "@BOOK { a:b/c.d+e-f_1 , title = {A}}\n", []string{"1 a:b/c.d+e-f_1"}},
		{"parentheses", "@book(k, title = {A})\n@book{l, title = {B}}\n", []string{"1 k", "2 l"}},
		{"Cyrillic key", "@book{иванов2001, title = {A}}\n", []string{"1 иванов2001"}},
		{"not entries", "@comment{x, y}\n@string{ s = \"S\" }\n@Preamble{ \"p, q\" }\n@book{k, title = s}\n", []string{"4 k"}},
		{"text between entries", "Exported by a tool.\n@book{k, title = {A}}\n", []string{"2 k"}},
		{"at sign inside values", "@book{k,\n  note = {see @book{fake, x} {n}},\n  url = \"@misc{no, }\",\n}\n@book{l, title = {A}}\n",
			[]string{"1 k", "5 l"}},

		// Every expectation below was observed with the pinned Typst 0.15.1.
		// A comment runs from "%" to the line feed, between entries and
		// between fields. Entry l shows that reading goes on correctly.
		{"comment before an entry", "% @book{c, title={C}}\n@book{l, title={L}}\n", []string{"2 l"}},
		{"comment after an entry", "@book{k, title={A}} % @book{c, title={C}}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"comment at the end of the file", "@book{l, title={L}}\n% @book{c, title={C}}", []string{"1 l"}},
		{"comment with CRLF", "% @book{c, }\r\n@book{l, title={L}}\r\n", []string{"2 l"}},
		{"backslash does not escape a comment", "\\% @book{c, title={C}}\n@book{l, title={L}}\n", []string{"2 l"}},
		{"unbalanced comment between entries", "% }{{ \" @book{\n@book{l, title={L}}\n", []string{"2 l"}},
		{"comment after a field, closing brace", "@book{k,\n title={A}, % } @book{c, title={C}}\n year=2000}\n@book{l, title={L}}\n", []string{"1 k", "4 l"}},
		{"comment after a field, opening brace", "@book{k,\n title={A}, % {\n year=2000}\n@book{l, title={L}}\n", []string{"1 k", "4 l"}},
		{"comment after a field, quote", "@book{k,\n title={A}, % a \" b\n year=2000}\n@book{l, title={L}}\n", []string{"1 k", "4 l"}},
		{"comment after a bare value", "@book{k, year=2000 % {\n}\n@book{l, title={L}}\n", []string{"1 k", "3 l"}},
		{"comment between key and first field", "@book{k, % {\n title={A}}\n@book{l, title={L}}\n", []string{"1 k", "3 l"}},

		// Inside a value and inside a key "%" is an ordinary character.
		{"percent in a braced value", "@book{k, title={50% off}}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"percent in a quoted value", "@book{k, title=\"50% off\"}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"escaped percent in a braced value", "@book{k, title={50\\% off}}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"escaped percent in a quoted value", "@book{k, title=\"50\\% off\"}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"percent in a key", "@book{k%x, title={A}}\n@book{l, title={L}}\n", []string{"1 k%x", "2 l"}},

		// Inside a value a backslash escapes the next character.
		{"escaped opening brace", "@book{k, title={x \\{ y}}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"escaped closing brace", "@book{k, title={x \\} @book{c, title={C}} }}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"escaped opening brace in quotes", "@book{k, title=\"x \\{ y\"}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"escaped closing brace in quotes", "@book{k, title=\"x \\} y\"}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"escaped quote in quotes", "@book{k, title=\"x \\\" y\"}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"accent in braces", "@book{k, title={M{\\\"u}ller}}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"accent in quotes", "@book{k, title=\"M{\\\"u}ller\"}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"escaped backslash before the closing brace", "@book{k, title={x \\\\}}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},
		{"escaped backslash before the closing quote", "@book{k, title=\"x \\\\\"}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},

		// A quoted value ends at the next quote mark, also after an open brace.
		{"opening brace in quotes", "@book{k, title=\"a { b\"}\n@book{l, title={L}}\n", []string{"1 k", "2 l"}},

		// @comment ends at the first closing brace: nothing nests, "%" and
		// the backslash have no meaning.
		{"percent in @comment", "@comment{50% off}\n@book{l, title={L}}\n", []string{"2 l"}},
		{"closing brace after a percent in @comment", "@comment{ a % }\n@book{l, title={L}}\n", []string{"2 l"}},
		{"escaped closing brace in @comment", "@comment{ a \\}\n@book{l, title={L}}\n", []string{"2 l"}},
		{"opening brace in @comment", "@comment{ a { b }\n@book{l, title={L}}\n", []string{"2 l"}},
		{"escaped opening brace in @comment", "@comment{ a \\{ b }\n@book{l, title={L}}\n", []string{"2 l"}},
		{"entry in @comment", "@comment{ @book{c, title={C}} }\n@book{l, title={L}}\n", []string{"2 l"}},

		// @string and @preamble values follow the rules of field values.
		{"comment in @string", "@string{ s = {S} % } @book{c, title={C}}\n }\n@book{l, title={L}}\n", []string{"3 l"}},
		{"percent in a @string value", "@string{ s = {50%} }\n@book{l, title={L}}\n", []string{"2 l"}},
		{"escaped brace in @string", "@string{ s = {x \\{ y} }\n@book{l, title={L}}\n", []string{"2 l"}},
		{"escaped quote in @string", "@string{ s = \"x \\\" y\" }\n@book{l, title={L}}\n", []string{"2 l"}},
		{"percent in @preamble", "@preamble{ \"50% }\" }\n@book{l, title={L}}\n", []string{"2 l"}},
		{"escaped brace in @preamble", "@preamble{ \"x \\{ y\" }\n@book{l, title={L}}\n", []string{"2 l"}},
		{"escaped quote in @preamble", "@preamble{ \"x \\\" y\" }\n@book{l, title={L}}\n", []string{"2 l"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, e := range BibEntries([]byte(tc.src), "refs.bib") {
				got = append(got, strconv.Itoa(e.Pos.Line)+" "+e.Key)
				if e.Pos.File != "refs.bib" || e.Pos.Col < 1 {
					t.Errorf("entry %q at %v, want a position in refs.bib", e.Key, e.Pos)
				}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}

	// Task 050: the parent keys. One line of want is an entry: "key [parents]".
	parents := []struct {
		name string
		src  string
		want []string
	}{
		{"no parent fields", "@book{k, title = {A}}\n", []string{`k []`}},
		{"braced crossref", "@book{k, crossref = {p}}\n", []string{`k ["p"]`}},
		{"quoted crossref", "@book{k, crossref = \"p\"}\n", []string{`k ["p"]`}},
		{"braced xdata", "@book{k, xdata = {p,q, r}}\n", []string{`k ["p" "q" "r"]`}},
		{"quoted xdata", "@book{k, xdata = \"p, q\"}\n", []string{`k ["p" "q"]`}},
		{"crossref goes before xdata", "@book{k, xdata = {q, p}, crossref = {r}}\n", []string{`k ["r" "q" "p"]`}},
		{"field names in any case", "@book{k, CrossRef = {p}, XDATA = {q}}\n", []string{`k ["p" "q"]`}},
		{"no spaces, and line breaks around the equals sign", "@book{k,crossref={p},xdata\n =\n {q}\n}\n", []string{`k ["p" "q"]`}},
		{"white space around xdata commas", "@book{k, xdata = {p ,\n\tq\r\n, r}}\n", []string{`k ["p" "q" "r"]`}},
		{"empty xdata items", "@book{k, xdata = {,p,, ,q,}}\n", []string{`k ["p" "q"]`}},
		{"edge white space is part of the key", "@book{k, crossref = { p }, xdata = { q , r }}\n", []string{`k [" p " " q" "r "]`}},
		{"comma in crossref", "@book{k, crossref = {p, q}}\n", []string{`k ["p, q"]`}},
		{"last repeated field wins", "@book{k, crossref = {a}, xdata = {b, c}, CROSSREF = {p}, xdata = {q}}\n", []string{`k ["p" "q"]`}},
		{"key case is kept", "@book{k, crossref = {Иванов:P}}\n", []string{`k ["Иванов:P"]`}},
		{"entry in parentheses", "@book(k, crossref = {p}, xdata = \"q\")\n@book{l, crossref = {r}}\n", []string{`k ["p" "q"]`, `l ["r"]`}},
		{"after a bare value", "@book{k, year = 2020, crossref = {p}, month = jan, xdata = {q}}\n", []string{`k ["p" "q"]`}},
		{"after a comment", "@book{k, % note\n crossref = {p}, % xdata = {x},\n xdata = {q}}\n", []string{`k ["p" "q"]`}},
		{"parents stay with their entry", "@book{k, crossref = {p}}\n@book{l, year = 1}\n@book{m, xdata = {q}}\n", []string{`k ["p"]`, `l []`, `m ["q"]`}},

		// Not a field.
		{"inside a braced value", "@book{k, note = {a, crossref = {x}, xdata = {y}, b}}\n", []string{`k []`}},
		{"inside a quoted value", "@book{k, note = \"a, crossref = {x}, xdata = {y}, b\"}\n", []string{`k []`}},
		{"after an escaped brace in a value", "@book{k, note = {a \\}, crossref = {x}, }}\n", []string{`k []`}},
		{"in a comment", "@book{k,\n% crossref = {x},\n year = 1, % xdata = {y},\n}\n", []string{`k []`}},
		{"in @comment and @string", "@comment{ crossref = {x} }\n@string{crossref = {x}}\n@book{k, year = 1}\n", []string{`k []`}},
		{"names that contain the word", "@book{k, mycrossref = {x}, crossrefs = {x}, my-xdata = {x}, xdata2 = {x}}\n", []string{`k []`}},
		{"entry key", "@book{crossref, title = {x}}\n", []string{`crossref []`}},

		// Known limitation (doc 07): Typst resolves these, pgm does not.
		{"@string name", "@string{s = {p}}\n@book{k, crossref = s, xdata = s}\n", []string{`k []`}},
		{"concatenation", "@string{s = {p}}\n@book{k, crossref = {p} # {q}, xdata = s # \"q\"}\n", []string{`k []`}},
	}
	for _, tc := range parents {
		t.Run("parents/"+tc.name, func(t *testing.T) {
			var got []string
			for _, e := range BibEntries([]byte(tc.src), "refs.bib") {
				got = append(got, fmt.Sprintf("%s %q", e.Key, e.Parents))
				if e.Parents != nil && len(e.Parents) == 0 {
					t.Errorf("entry %q has empty parents, want nil", e.Key)
				}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}
