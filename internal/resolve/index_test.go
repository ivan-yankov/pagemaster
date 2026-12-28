package resolve

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// Tests for task 032: the entries of the alphabetical index and its messages (doc 06,
// Alphabetical index; doc 03, Block directives; D-56).

const codeIndexEmpty = "W-SRC-INDEX-EMPTY"

// indexOf checks the files, which must give no messages, and returns the result with the
// index terms in document order.
func indexOf(t *testing.T, language string, files ...md.File) (*Result, []*ir.IndexTerm) {
	t.Helper()
	c, res, errs := checkFilesWith(t, refsConfig(t, "", language), "", files...)
	wantPlaces(t, errs, nil)
	wantPlaces(t, res.Warnings, nil)
	var terms []*ir.IndexTerm
	ir.Walk(c.Doc, func(n ir.Node) bool {
		if x, ok := n.(*ir.IndexTerm); ok {
			terms = append(terms, x)
		}
		return true
	})
	return res, terms
}

func entryTexts(res *Result) []string {
	var out []string
	for _, e := range res.Index {
		out = append(out, e.Text)
	}
	return out
}

func wantEntries(t *testing.T, res *Result, want []string) {
	t.Helper()
	if got := entryTexts(res); !slices.Equal(got, want) {
		t.Errorf("entries\n%q, want\n%q", got, want)
	}
}

// markAll is a source with every text as a term in a paragraph of its own.
func markAll(texts []string) string {
	var b strings.Builder
	for _, s := range texts {
		b.WriteString("[" + s + "]{.idx}\n\n")
	}
	return b.String()
}

// Acceptance: terms are collected from all content files, and wherever they stand. Every
// term has a number of its own, ascending in document order, and an entry has the
// numbers of its terms.
func TestIndexFromSeveralFiles(t *testing.T) {
	res, terms := indexOf(t, "en",
		file("a.md", "# x [alfa]{.idx}\n\n- [bravo]{.idx}\n\n  > [alfa]{.idx}\n\n{index}\n"),
		file("b.md", "![[charlie]{.idx}](p)\n\n| [alfa]{.idx} |\n|---|\n| [delta]{.idx} |\n\n: [bravo]{.idx}\n\nx[^1]\n\n[^1]: [echo]{.idx}\n"),
		file("c.md", "::: {.titlepage}\n*[alfa]{.idx}*\n:::\n"),
	)
	want := map[string][]string{ // the positions of the terms of each entry
		"alfa": {"a.md:1:5", "a.md:5:5", "b.md:3:3", "c.md:2:2"}, "bravo": {"a.md:3:3", "b.md:7:3"},
		"charlie": {"b.md:1:3"}, "delta": {"b.md:5:3"}, "echo": {"b.md:11:7"},
	}
	wantEntries(t, res, []string{"alfa", "bravo", "charlie", "delta", "echo"})

	if len(terms) != 9 || len(res.TermNumber) != len(terms) {
		t.Fatalf("%d terms and %d numbers, want 9", len(terms), len(res.TermNumber))
	}
	position := map[int]string{}
	last := 0
	for i, term := range terms {
		n, ok := res.TermNumber[term]
		if !ok || i > 0 && n <= last {
			t.Errorf("the term at %s has the number %d (%t) after %d", term.Pos, n, ok, last)
		}
		last = n
		position[n] = term.Pos.String()
	}
	for _, e := range res.Index {
		var got []string
		for _, n := range e.Terms {
			got = append(got, position[n])
		}
		if !reflect.DeepEqual(got, want[e.Text]) {
			t.Errorf("%s has the terms at %q, want %q", e.Text, got, want[e.Text])
		}
	}
}

// Two terms are one entry when their texts are equal without emphasis and with single
// spaces. Case counts, and Unicode forms are not normalised.
func TestIndexGrouping(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		want      []string // the entries
		terms     []int    // the number of terms of each
	}{
		{"emphasis", "[a b]{.idx} [a *b*]{.idx} [**a b**]{.idx} [__a__ b]{.idx} *[a b]{.idx}*\n", []string{"a b"}, []int{5}},
		{"emphasis inside a word", "[ab]{.idx} [**a**b]{.idx}\n", []string{"ab"}, []int{2}},
		{"white space", "[a b]{.idx} [ a  \t b ]{.idx} [a\nb]{.idx}\n", []string{"a b"}, []int{3}},
		{"hard line break", "[a b]{.idx} [a  \nb]{.idx} [a\\\nb]{.idx} [*a*  \n**b**]{.idx}\n", []string{"a b"}, []int{4}},
		{"hard line break in the order", "[aa]{.idx} [a  \nb]{.idx} [ac\\\nd]{.idx}\n", []string{"a b", "aa", "ac d"}, []int{1, 1, 1}},
		{"hard line break at the ends", "x [a\\\n]{.idx} [  \na]{.idx}\n", []string{"a"}, []int{2}},
		{"white space at emphasis", "[a **b** c]{.idx} [ a  **b**\nc]{.idx}\n", []string{"a b c"}, []int{2}},
		{"case", "[matrix]{.idx} [Matrix]{.idx} [matrix]{.idx} [MATRIX]{.idx}\n", []string{"MATRIX", "Matrix", "matrix"}, []int{1, 1, 2}},
		{"escapes", `[a \* \[b\]]{.idx} [a \* [b]]{.idx} [&amp;]{.idx}` + "\n", []string{"&", "a * [b]"}, []int{1, 2}},
		{"Unicode forms", "[\u00e9]{.idx} [e\u0301]{.idx} [\u00e9]{.idx}\n", []string{"e\u0301", "\u00e9"}, []int{1, 2}},
		{"different texts", "[a b]{.idx} [ab]{.idx} [a-b]{.idx}\n", []string{"a b", "a-b", "ab"}, []int{1, 1, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, _ := indexOf(t, "en", file("m.md", tc.src))
			wantEntries(t, res, tc.want)
			var got []int
			for _, e := range res.Index {
				got = append(got, len(e.Terms))
			}
			if !slices.Equal(got, tc.terms) {
				t.Errorf("the entries have %v terms, want %v", got, tc.terms)
			}
		})
	}
}

// Acceptance: the order of the entries, for Cyrillic and Latin letters. The result does
// not depend on the order of the terms.
func TestIndexOrder(t *testing.T) {
	for _, tc := range []struct {
		name     string
		language string // "": both
		want     []string
	}{
		{"Bulgarian alphabet", "", strings.Split("абвгдежзийклмнопрстуфхцчшщъьюя", "")},
		{"upper and lower case", "", []string{"ангел", "Ела", "жаба", "Йод", "ящик"}},
		{"ѝ is и", "", []string{"зебра", "Ѝ", "и", "ѝ", "ивица", "ѝг", "идея", "йод"}},
		{"prefix first", "", []string{"матрица", "матрица на съседство", "матрицата", "матрици"}},
		{"case decides last", "", []string{"МАТРИЦА", "Матрица", "матрица", "Матрица А", "матрица а", "Матрица б"}},
		{"case decides last, Latin", "", []string{"MATRIX", "Matrix", "matrix", "matrix a", "Matrix b"}},
		{"groups at the start", "", []string{"#а", "(а)", "-а", "10", "2", "3а", "а"}},
		{"groups inside", "", []string{"а", "а б", "а-б", "а1", "аб"}},
		{"digits one by one", "", []string{"1", "10", "100", "11", "2", "20"}},
		{"accented letters", "", []string{"ma", "mz", "Müller"}},
		{"letters of the language first, bg", "bg", []string{"2", "ангел", "Ящик", "alpha", "Zeta", "αλφα"}},
		{"letters of the language first, en", "en", []string{"2", "alpha", "Zeta", "ангел", "Ящик", "αλφα"}},
		{"letters inside, bg", "bg", []string{"x а", "x я", "x a", "x z"}},
		{"letters inside, en", "en", []string{"x a", "x z", "x а", "x я"}},
	} {
		languages := []string{tc.language}
		if tc.language == "" {
			languages = []string{"bg", "en"}
		}
		for _, language := range languages {
			t.Run(tc.name+"/"+language, func(t *testing.T) {
				reversed := slices.Clone(tc.want)
				slices.Reverse(reversed)
				mixed := append(slices.Clone(tc.want[len(tc.want)/2:]), tc.want[:len(tc.want)/2]...)
				for _, texts := range [][]string{tc.want, reversed, mixed} {
					res, _ := indexOf(t, language, file("m.md", markAll(texts)))
					wantEntries(t, res, tc.want)
				}
			})
		}
	}
}

// Acceptance: {index} in a document without terms is a warning at its `{`, one per
// directive. Terms without {index} give no message.
func TestIndexWithoutTerms(t *testing.T) {
	warn := func(places ...string) []string {
		var out []string
		for _, p := range places {
			out = append(out, at(p, codeIndexEmpty))
		}
		return out
	}
	for _, tc := range []struct {
		name  string
		files []md.File
		want  []string
	}{
		{"one", []md.File{file("m.md", "a\n\n  {index}\n")}, warn("m.md:3:3")},
		{"each directive", []md.File{file("m.md", "{index}\n\n- a\n\n  {index}\n\n::: {.columns n=2}\n{index}\n:::\n"), file("b.md", "{index}\n")},
			warn("m.md:1:1", "m.md:5:3", "m.md:8:1", "b.md:1:1")},
		{"only literal text", []md.File{file("m.md", "{index}\n\n\\[a]{.idx} `[b]{.idx}`\n")}, warn("m.md:1:1")},
		{"a term after it", []md.File{file("m.md", "{index}\n\n[a]{.idx}\n")}, nil},
		{"a term in another file", []md.File{file("m.md", "{index}\n"), file("b.md", "# [a]{.idx}\n")}, nil},
		{"a term in a footnote", []md.File{file("m.md", "{index}\n\nx[^1]\n\n[^1]: [a]{.idx}\n")}, nil},
		{"terms without {index}", []md.File{file("m.md", "[a]{.idx}\n")}, nil},
		{"neither", []md.File{file("m.md", "a\n")}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, res, errs := checkFiles(t, "", tc.files...)
			wantPlaces(t, errs, nil)
			wantPlaces(t, res.Warnings, tc.want)
			for _, w := range res.Warnings {
				if want := "mark terms as [term]{.idx}, or remove {index}"; w.Hint != want {
					t.Errorf("hint = %q, want %q", w.Hint, want)
				}
			}
		})
	}
}

// Without language {index} is E-I18N-LANG, also without terms, and the warning about the
// terms is not lost (doc 03, Block directives; doc 10).
func TestIndexNeedsLanguage(t *testing.T) {
	const src = "{index}\n\n::: {.abstract}\n{index}\n:::\n"
	errPlaces := []string{at("m.md:1:1", codeLang), at("m.md:4:1", codeLang)}
	for _, tc := range []struct {
		name, src      string
		errs, warnings []string
	}{
		{"terms", src + "\n[a]{.idx}\n", errPlaces, nil},
		{"no terms", src, errPlaces, []string{at("m.md:1:1", codeIndexEmpty), at("m.md:4:1", codeIndexEmpty)}},
		{"terms without {index}", "[a]{.idx}\n", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, res, errs := checkFilesWith(t, refsConfig(t, "", ""), "", file("m.md", tc.src))
			wantPlaces(t, errs, tc.errs)
			wantPlaces(t, res.Warnings, tc.warnings)
			wantHints(t, append(slices.Clone(errs), res.Warnings...))
		})
	}
}
