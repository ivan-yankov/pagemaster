package emit

import (
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// Tests for task 032: index terms and {index} in body.typ (doc 08, Emission rules, Index
// terms; D-56). What is printed is tested in internal/cli/index_test.go.

var idxMark = regexp.MustCompile(`#pm-idx\((\d+)\)`)

// indexCall returns the code of the only #pm-index call, up to the end of its block.
func indexCall(t *testing.T, body string) string {
	t.Helper()
	_, call, ok := strings.Cut(body, "#pm-index(")
	if !ok || strings.Contains(call, "#pm-index(") {
		t.Fatalf("body.typ must have one #pm-index call:\n%s", body)
	}
	call, _, _ = strings.Cut(call, "\n\n")
	return call
}

// allPlaces has a term in every place that the emitter can write, and all the elements that
// print copies of them.
const allPlaces = "{toc}\n\n{lof}\n\n{lot}\n\n{index}\n\n# One [alfa]{.idx}\n\nText [bravo *it*]{.idx}(x) and *[charlie]{.idx}*.\n\n" +
	"- [delta]{.idx}\n\n![Fig [echo]{.idx}](a.png)\n\n| [foxtrot]{.idx} |\n|---|\n| [golf]{.idx} |\n\n: Tab [hotel]{.idx}\n\n" +
	"::: {.titlepage}\n[alfa]{.idx}\n:::\n"

// A term is its content followed directly by its mark, with a number of its own that
// ascends in document order. The copies for {chapter}, {lof} and {lot} have no mark, and
// the entries of the index have no emphasis.
func TestIndexTermMarks(t *testing.T) {
	body := generated(t, emitList(t, elementsConfig(t, ""), allPlaces), "body.typ")
	var numbers []int
	for _, m := range idxMark.FindAllStringSubmatch(body, -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatal(err)
		}
		numbers = append(numbers, n)
	}
	if want := 9; len(numbers) != want {
		t.Errorf("%d marks %v, want one for each of the %d terms:\n%s", len(numbers), numbers, want, body)
	}
	if !slices.IsSorted(numbers) || len(slices.Compact(slices.Clone(numbers))) != len(numbers) {
		t.Errorf("the numbers of the marks are %v, want them ascending", numbers)
	}
	for _, before := range []string{
		`alfa`, `bravo #text(style: "italic")[it];`, `#text(style: "italic")[charlie`, `delta`, `echo`, `foxtrot`, `golf`, `hotel`,
	} {
		if !strings.Contains(body, before+"#pm-idx(") {
			t.Errorf("there is no mark directly after %s:\n%s", before, body)
		}
	}
	if m := chapterMetadata.FindString(body); m == "" || strings.Contains(m, "pm-idx") {
		t.Errorf("the text for {chapter} is %q, want one without a mark", m)
	}
	call := indexCall(t, body)
	rest := call
	for _, text := range []string{"alfa", "bravo it", "charlie", "delta", "echo", "foxtrot", "golf", "hotel"} {
		var ok bool
		if _, rest, ok = strings.Cut(rest, text); !ok {
			t.Fatalf("the entry %q is missing or out of order in #pm-index(%s", text, call)
		}
	}
	if strings.Contains(call, "text(") {
		t.Errorf("the entries have emphasis: #pm-index(%s", call)
	}
}

// Text after a term is never read as a part of the mark, and the mark adds no text
// (INV-BE-1).
func TestINV_BE_1_IndexTerm(t *testing.T) {
	var src, want []string
	for _, after := range []string{"(b)", "\\[b\\]", "[b]", ".b", ";", ".at(0)", " b", ",", "2", "\"c\"", "-", ": x"} {
		src = append(src, "x [a]{.idx}"+after)
		want = append(want, "x a"+strings.ReplaceAll(after, "\\", ""))
	}
	src = append(src, "x [ a ]{.idx} y", `[#panic("x") \*b\* \[c\] $d // e]{.idx}`, "[a]{.idx}[b]{.idx}")
	want = append(want, "x a y", `#panic("x") *b* [c] $d // e`, "ab")
	out := emitFiles(t, md.File{Name: "main.md", Src: []byte(strings.Join(src, "\n\n") + "\n")})
	if n := len(idxMark.FindAllString(generated(t, out, "body.typ"), -1)); n != len(src)+1 {
		t.Errorf("%d marks, want %d", n, len(src)+1)
	}
	checkWithTypst(t, typstBin(t), out, want)
}

// Typst finds one mark for every term, although {toc}, {lof}, {lot} and {chapter} in the
// header print copies of the headings and captions.
func TestIndexMarksInTypst(t *testing.T) {
	cfg := resolved(t, config.Layer{PGM: &config.PGM{Language: ptr("en")},
		Layout: loadLayout(t, "layout: { header: { left: \"\", center: \"{chapter}\", right: \"\", first_page: same } }\n")})
	out := emitList(t, cfg, allPlaces)
	// A rectangle replaces the image, because there is no file.
	body := regexp.MustCompile(`image\([^)]*\)`).ReplaceAllString(generated(t, out, "body.typ"), "rect(width: 20pt, height: 10pt)")
	compile(t, typstBin(t), out, map[string]string{"body.typ": body + `
#context assert.eq(query(<pm-idx>).len(), 9, message: "number of marks")
`})
}

// For its neighbours {index} starts with toc_title and ends with toc_2, or with toc_title
// if it has no entries. The gaps inside are in TestINV_BE_3_Index of internal/cli.
func TestINV_BE_3_Index(t *testing.T) {
	cfg := elementsConfig(t, gapStyles+
		"  toc_title: { spacing: { before_same: 50pt, before_other: 100pt, after_same: 60pt, after_other: 5pt } }\n"+
		"  toc_1: { spacing: { after_other: 1000pt } }\n"+
		"  toc_2: { spacing: { before_same: 0pt, before_other: 2000pt, after_same: 0pt, after_other: 13pt } }\n")
	const before, afterEntry, afterTitle = 4 + 100, 13 + 3, 5 + 3
	const term = "\n\n[c]{.idx}\n"
	for _, tc := range []struct {
		name, src string
		want      []float64
	}{
		{"entries", "a\n\n{index}\n\nb [c]{.idx}\n", []float64{before, afterEntry}},
		{"no entries", "a\n\n{index}\n\nb\n", []float64{before, afterTitle}},
		{"two", "a\n\n{index}\n\n{index}\n\nb [c]{.idx}\n", []float64{before, 13 + 100, afterEntry}},
		{"two, no entries", "a\n\n{index}\n\n{index}\n\nb\n", []float64{before, 60 + 50, afterTitle}},
		{"in columns", "a\n\n::: {.columns n=2}\n{index}\n:::\n\nb [c]{.idx}\n", []float64{before, afterEntry}},
		{"in columns, no entries", "a\n\n::: {.columns n=2}\n{index}\n:::\n\nb\n", []float64{before, afterTitle}},
		{"first and last", "{index}" + term + "\n{index}\n", []float64{afterEntry, before}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := generated(t, emitList(t, cfg, tc.src), "body.typ")
			var got []float64
			for _, m := range weakV.FindAllStringSubmatch(body, -1) {
				v, err := strconv.ParseFloat(m[1], 64)
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, v)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("the gaps are %v, want %v:\n%s", got, tc.want, body)
			}
		})
	}
}

// The calls for terms and for the index, also one without entries. The golden files are
// written with -update when the feature exists; review them then.
func TestGoldenIndex(t *testing.T) {
	for name, src := range map[string]string{
		"index":       allPlaces + "\n[Матрица]{.idx}, [матрица]{.idx}, [\"q\" #x \\[y\\] \\\\]{.idx}\n",
		"index-empty": "alfa\n\n{index}\n\nbravo\n",
	} {
		t.Run(name, func(t *testing.T) {
			out := emitContentFile(t, elementsConfig(t, ""), "main.md", src)
			goldenFile(t, filepath.Join("..", "..", "testdata", "golden", "emit", name, "body.typ"), generated(t, out, "body.typ"))
		})
	}
}
