package resolve

import (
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
}
