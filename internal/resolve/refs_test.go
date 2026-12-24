package resolve

import (
	"errors"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// TestINV_REF_3: an unknown label, a duplicate label, a kind mismatch or a
// reference to an unnumbered heading, equation, figure, scheme or table is an
// error before rendering
// (doc 07). Duplicates are found by md (doc 03, Labels); see the subtest
// "duplicate label".
func TestINV_REF_3(t *testing.T) {
	const table = "| a |\n|---|\n\n"
	tests := []struct {
		name  string
		src   string
		want  []string
		hints []string // hints[i] must be part of the text of message i
	}{
		{name: "known label", src: "$$ x $$ {#eq:energy}\n\nSee {@eq:energy}.\n"},
		{name: "forward reference", src: "See {@eq:energy}.\n\n$$ x $$ {#eq:energy}\n"},
		{name: "unknown with a near label",
			src:   "$$ x $$ {#eq:energy}\n\nSee {@eq:energy2}.\n",
			want:  []string{at("m.md:3:5", CodeUnknownLabel)},
			hints: []string{`did you mean "eq:energy"?`}},
		{name: "every unknown reference is reported",
			src: "{@sec:a} and {@sec:a}\n",
			want: []string{at("m.md:1:1", CodeUnknownLabel),
				at("m.md:1:14", CodeUnknownLabel)}},
		{name: "unknown in a heading, item, caption, cell and footnote",
			src: "# T {@sec:h}\n\n- {@sec:i}\n\n![C {@sec:c}](a.png)\n\n| {@sec:t} |\n|---|\n\nx[^1]\n\n[^1]: {@sec:n}\n",
			want: []string{at("m.md:1:5", CodeUnknownLabel), at("m.md:3:3", CodeUnknownLabel),
				at("m.md:5:5", CodeUnknownLabel), at("m.md:7:3", CodeUnknownLabel),
				at("m.md:12:7", CodeUnknownLabel)}},
		{name: "code is not a reference", src: "`{@sec:a}`\n"},

		{name: "right kinds", src: "# T {#sec:a}\n\n$$ x $$ {#eq:a}\n\n![](a.png){#fig:a}\n\n![](b.png){#sch:a}\n\n" + table + ": C {#tbl:a}\n"},
		{name: "heading with an equation label", src: "# T {#eq:a}\n",
			want: []string{at("m.md:1:1", CodeLabelKind)}, hints: []string{`did you mean "sec:a"?`}},
		{name: "equation with a section label", src: "$$ x $$ {#sec:a}\n",
			want: []string{at("m.md:1:1", CodeLabelKind)}, hints: []string{`did you mean "eq:a"?`}},
		{name: "figure with a table label", src: "![](a.png){#tbl:a}\n",
			want: []string{at("m.md:1:1", CodeLabelKind)}, hints: []string{`did you mean "fig:a"`}}, // "sch:a" may follow
		{name: "table with a figure label", src: table + ": C {#fig:a}\n",
			want: []string{at("m.md:1:1", CodeLabelKind)}, hints: []string{`did you mean "tbl:a"?`}},
		{name: "wrong kind in a container", src: "> $$ x $$ {#fig:a}\n",
			want: []string{at("m.md:1:3", CodeLabelKind)}, hints: []string{`did you mean "eq:a"?`}},
		{name: "a reference to a label of the wrong kind is not a second error",
			src:  "# T {#eq:a}\n\nSee {@eq:a}.\n",
			want: []string{at("m.md:1:1", CodeLabelKind)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := checkFiles(t, "", file("m.md", tc.src))
			wantPlaces(t, errs, tc.want)
			wantHints(t, errs)
			for i, h := range tc.hints {
				if i < len(errs) && !strings.Contains(errs[i].Message+" "+errs[i].Hint, h) {
					t.Errorf("message %q (hint %q) does not contain %q", errs[i].Message, errs[i].Hint, h)
				}
			}
		})
	}

	t.Run("no suggestion without a near label", func(t *testing.T) {
		_, _, errs := checkFiles(t, "", file("m.md", "# T {#sec:introduction}\n\n{@eq:z}\n"))
		wantPlaces(t, errs, []string{at("m.md:3:1", CodeUnknownLabel)})
		for _, e := range errs {
			if strings.Contains(e.Message+e.Hint, "did you mean") {
				t.Errorf("unexpected suggestion: %v", e)
			}
			if !strings.Contains(e.Message, `"eq:z"`) {
				t.Errorf("message %q does not name the label", e.Message)
			}
		}
	})

	t.Run("labels are global across files", func(t *testing.T) {
		_, _, errs := checkFiles(t, "",
			file("b.md", "{@sec:two} {@sec:three}\n"), file("a.md", "# Two {#sec:two}\n\n{@sec:tow}\n"))
		wantPlaces(t, errs, []string{at("b.md:1:12", CodeUnknownLabel), at("a.md:3:1", CodeUnknownLabel)})
	})

	t.Run("duplicate label", func(t *testing.T) {
		_, err := md.ParseFiles([]md.File{file("a.md", "# A {#sec:x}\n"), file("b.md", "\n# B {#sec:x}\n")})
		var errs config.Errors
		if !errors.As(err, &errs) {
			t.Fatalf("got %v, want config.Errors", err)
		}
		wantPlaces(t, errs, []string{at("b.md:2:1", ir.CodeLabelDuplicate)})
		wantHints(t, errs)
		if !strings.Contains(errs[0].Message, "a.md:1:1") {
			t.Errorf("message %q does not name the first definition", errs[0].Message)
		}
	})

	t.Run("unnumbered", testUnnumberedRefs)
}

// testUnnumberedRefs is the part of INV-REF-3 about elements marked {-}.
func testUnnumberedRefs(t *testing.T) {
	tests := []struct {
		name   string
		files  []md.File
		want   []string
		labels []string // the label that each CodeUnnumbered message must name
	}{
		{name: "heading", files: []md.File{file("m.md", "# A {#sec:a -}\n\nSee {@sec:a}.\n")},
			want: []string{at("m.md:3:5", CodeUnnumbered)}, labels: []string{"sec:a"}},
		{name: "equation", files: []md.File{file("m.md", "$$ x $$ {#eq:b -}\n\nSee {@eq:b}.\n")},
			want: []string{at("m.md:3:5", CodeUnnumbered)}, labels: []string{"eq:b"}},
		{name: "heading and equation in one paragraph",
			files: []md.File{file("m.md", "# A {#sec:a -}\n\n$$ x $$ {#eq:b -}\n\nSee {@sec:a} and {@eq:b}.\n")},
			want:  []string{at("m.md:5:5", CodeUnnumbered), at("m.md:5:18", CodeUnnumbered)}, labels: []string{"sec:a", "eq:b"}},
		{name: "equation in a container", files: []md.File{file("m.md", "> $$ x $$ {#eq:b -}\n\n{@eq:b}\n")},
			want: []string{at("m.md:3:1", CodeUnnumbered)}, labels: []string{"eq:b"}},
		{name: "figure, scheme and table",
			files: []md.File{file("m.md", "![a](a.png){#fig:a -}\n\n![](b.png){#sch:b -}\n\n| c |\n|---|\n\n: {#tbl:c -}\n\n{@fig:a} {@sch:b} {@tbl:c}\n")},
			want:  []string{at("m.md:10:1", CodeUnnumbered), at("m.md:10:10", CodeUnnumbered), at("m.md:10:19", CodeUnnumbered)}, labels: []string{"fig:a", "sch:b", "tbl:c"}},
		{name: "figure and table, forward from another file and twice",
			files: []md.File{file("m.md", "{@tbl:c} {@fig:a} {@fig:a}\n"), file("n.md", "> ![a](a.png){#fig:a -}\n\n| c |\n|---|\n\n: d {#tbl:c -}\n")},
			want:  []string{at("m.md:1:1", CodeUnnumbered), at("m.md:1:10", CodeUnnumbered), at("m.md:1:19", CodeUnnumbered)}, labels: []string{"tbl:c", "fig:a", "fig:a"}},
		{name: "wrong kind on an unnumbered figure and table",
			files: []md.File{file("m.md", "![a](a.png){#tbl:a -}\n\n| c |\n|---|\n\n: d {#fig:c -}\n\n{@tbl:a} {@fig:c}\n")},
			want:  []string{at("m.md:1:1", CodeLabelKind), at("m.md:3:1", CodeLabelKind)}},
		{name: "numbered figure, scheme and table, and unnumbered ones without a reference",
			files: []md.File{file("m.md", "![a](a.png){#fig:a}\n\n![](b.png){#sch:b}\n\n| c |\n|---|\n\n: {#tbl:c}\n\n![](d.png){#fig:d -}\n\n{@fig:a} {@sch:b} {@tbl:c}\n")}},
		{name: "level 2 heading", files: []md.File{file("m.md", "# A\n\n## B {#sec:b -}\n\nSee {@sec:b}.\n")},
			want: []string{at("m.md:5:5", CodeUnnumbered)}, labels: []string{"sec:b"}},
		{name: "level 6 heading", files: []md.File{file("m.md", "# A\n\n###### B {#sec:b -}\n\nSee {@sec:b}.\n")},
			want: []string{at("m.md:5:5", CodeUnnumbered)}, labels: []string{"sec:b"}},
		{name: "appendix heading", files: []md.File{file("m.md", "{appendix}\n\n# B {#app:b -}\n\nSee {@app:b}.\n")},
			want: []string{at("m.md:5:5", CodeUnnumbered)}, labels: []string{"app:b"}},
		{name: "deeper heading and equation in an appendix",
			files: []md.File{file("m.md", "{appendix}\n\n# B\n\n## C {#sec:c -}\n\n$$ x $$ {#eq:d -}\n\n{@sec:c} {@eq:d}\n")},
			want:  []string{at("m.md:9:1", CodeUnnumbered), at("m.md:9:10", CodeUnnumbered)}, labels: []string{"sec:c", "eq:d"}},

		{name: "forward references",
			files: []md.File{file("m.md", "{@sec:a} {@eq:b} {@app:c}\n\n# A {#sec:a -}\n\n$$ x $$ {#eq:b -}\n\n{appendix}\n\n# C {#app:c -}\n")},
			want: []string{at("m.md:1:1", CodeUnnumbered), at("m.md:1:10", CodeUnnumbered),
				at("m.md:1:18", CodeUnnumbered)}, labels: []string{"sec:a", "eq:b", "app:c"}},
		// The files are in document order, not in the order of their names.
		{name: "in another content file, both directions",
			files: []md.File{file("b.md", "# A {#sec:a -}\n\nSee {@eq:b}.\n"), file("a.md", "$$ x $$ {#eq:b -}\n\nAs in {@sec:a}.\n")},
			want:  []string{at("b.md:3:5", CodeUnnumbered), at("a.md:3:7", CodeUnnumbered)}, labels: []string{"eq:b", "sec:a"}},
		{name: "a label referenced twice",
			files: []md.File{file("m.md", "{@sec:a}\n\n# A {#sec:a -}\n\n{@sec:a} and {@sec:a}\n"), file("n.md", "{@sec:a}\n")},
			want: []string{at("m.md:1:1", CodeUnnumbered), at("m.md:5:1", CodeUnnumbered),
				at("m.md:5:14", CodeUnnumbered), at("n.md:1:1", CodeUnnumbered)},
			labels: []string{"sec:a", "sec:a", "sec:a", "sec:a"}},
		{name: "in a heading, item, caption, cell and footnote",
			files: []md.File{file("m.md", "# T {@eq:b}\n\n- {@eq:b}\n\n![C {@eq:b}](a.png)\n\n| {@eq:b} |\n|---|\n\nx[^1]\n\n[^1]: {@eq:b}\n\n$$ x $$ {#eq:b -}\n")},
			want: []string{at("m.md:1:5", CodeUnnumbered), at("m.md:3:3", CodeUnnumbered), at("m.md:5:5", CodeUnnumbered),
				at("m.md:7:3", CodeUnnumbered), at("m.md:12:7", CodeUnnumbered)},
			labels: []string{"eq:b", "eq:b", "eq:b", "eq:b", "eq:b"}},
		{name: "document order with the other errors",
			files: []md.File{file("m.md", "# A {#sec:a -}\n\n{@sec:a} {@eq:none} [@k] {@sec:a}\n\n{continue}\n\nText {@eq:b}.\n\n$$ x $$ {#eq:b -}\n\n# C {#eq:c}\n\n{@eq:b}\n")},
			want: []string{at("m.md:3:1", CodeUnnumbered), at("m.md:3:10", CodeUnknownLabel),
				at("m.md:3:21", CodeUnknownCitation), at("m.md:3:26", CodeUnnumbered),
				at("m.md:5:1", CodeContinue), at("m.md:7:6", CodeUnnumbered),
				at("m.md:11:1", CodeLabelKind), at("m.md:13:1", CodeUnnumbered)},
			labels: []string{"sec:a", "sec:a", "eq:b", "eq:b"}},
		{name: "only the references to unnumbered elements",
			files: []md.File{file("m.md", "# A {#sec:a}\n\n# B {#sec:b -}\n\n$$ x $$ {#eq:a}\n\n$$ y $$ {#eq:b -}\n\n{@sec:a} {@sec:b} {@eq:a} {@eq:b}\n")},
			want:  []string{at("m.md:9:10", CodeUnnumbered), at("m.md:9:27", CodeUnnumbered)}, labels: []string{"sec:b", "eq:b"}},

		{name: "numbered elements",
			files: []md.File{file("m.md", "{@sec:a} {@sec:b} {@eq:a} {@app:c}\n\n# A {#sec:a}\n\n## B {#sec:b}\n\n$$ x $$ {#eq:a}\n\n{appendix}\n\n# C {#app:c}\n")}},
		{name: "numbered elements under an unnumbered heading",
			files: []md.File{file("m.md", "# A {-}\n\n## B {#sec:b}\n\n$$ x $$ {#eq:a}\n\n{@sec:b} {@eq:a}\n")}},
		{name: "labels without a reference",
			files: []md.File{file("m.md", "# A {#sec:a -}\n\n## B {#sec:b -}\n\n$$ x $$ {#eq:b -}\n\n{appendix}\n\n# C {#app:c -}\n")}},

		{name: "unknown label next to an unnumbered element",
			files: []md.File{file("m.md", "# A {#sec:a -}\n\n{@sec:ab}\n")},
			want:  []string{at("m.md:3:1", CodeUnknownLabel)}},
		{name: "wrong kind on an unnumbered heading",
			files: []md.File{file("m.md", "# A {#eq:a -}\n\n{@eq:a}\n")},
			want:  []string{at("m.md:1:1", CodeLabelKind)}},
		{name: "wrong kind on an unnumbered equation",
			files: []md.File{file("m.md", "$$ x $$ {#sec:b -}\n\n{@sec:b}\n")},
			want:  []string{at("m.md:1:1", CodeLabelKind)}},
		{name: "wrong kind on an unnumbered appendix heading",
			files: []md.File{file("m.md", "{appendix}\n\n# B {#sec:b -}\n\n{@sec:b}\n")},
			want:  []string{at("m.md:3:1", CodeLabelKind)}},
		{name: "wrong kind on a deeper unnumbered appendix heading",
			files: []md.File{file("m.md", "{appendix}\n\n# B\n\n## C {#app:c -}\n\n{@app:c}\n")},
			want:  []string{at("m.md:5:1", CodeLabelKind)}},
		{name: "wrong kind, forward reference from another file",
			files: []md.File{file("m.md", "{@eq:a}\n"), file("n.md", "# A {#eq:a -}\n")},
			want:  []string{at("n.md:1:1", CodeLabelKind)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := checkFiles(t, "", tc.files...)
			wantPlaces(t, errs, tc.want)
			wantHints(t, errs)
			i := 0
			for _, e := range errs {
				if e.Code != CodeUnnumbered {
					continue
				}
				if i < len(tc.labels) && !strings.Contains(e.Message, `"`+tc.labels[i]+`"`) {
					t.Errorf("message %q does not name the label %q", e.Message, tc.labels[i])
				}
				i++
			}
		})
	}
}

// Several labels are equally near: the suggestion must not depend on map
// order (INV-CLI-2).
func TestSuggestionIsDeterministic(t *testing.T) {
	src := "# A {#sec:a1}\n\n# B {#sec:a2}\n\n# C {#sec:a3}\n\n{@sec:a4}\n"
	first := ""
	for i := 0; i < 30; i++ {
		_, _, errs := checkFiles(t, "", file("m.md", src))
		if len(errs) != 1 {
			t.Fatalf("got %d errors, want 1: %v", len(errs), errs)
		}
		if i == 0 {
			first = errs.Error()
		} else if errs.Error() != first {
			t.Fatalf("run %d: %s\nfirst: %s", i+1, errs.Error(), first)
		}
	}
}

// Scope item "appendix state": level-1 headings after {appendix} are
// appendices and take only the kind `app`, numbered or not; every other
// heading takes only `sec` (doc 07, Cross-references; D-36). The state carries
// over to the next content file.
func TestAppendixLabelKind(t *testing.T) {
	tests := []struct {
		name  string
		files []md.File
		want  []string
		hint  string // part of the first hint
	}{
		{name: "appendix heading", files: []md.File{file("m.md", "# A {#sec:a}\n\n{appendix}\n\n# B {#app:b}\n\n## C {#sec:c}\n\n{@app:b}\n")}},
		{name: "appendix in the next file", files: []md.File{file("m.md", "{appendix}\n"), file("n.md", "# B {#app:b}\n")}},
		{name: "section label on an appendix", files: []md.File{file("m.md", "{appendix}\n\n# B {#sec:b}\n")},
			want: []string{at("m.md:3:1", CodeLabelKind)}, hint: `did you mean "app:b"?`},
		{name: "section label on an unnumbered appendix", files: []md.File{file("m.md", "{appendix}\n\n# B {#sec:b -}\n")},
			want: []string{at("m.md:3:1", CodeLabelKind)}, hint: `did you mean "app:b"?`},
		{name: "appendix label on an unnumbered appendix", files: []md.File{file("m.md", "{appendix}\n\n# B {#app:b -}\n")}},
		{name: "appendix label on a deeper heading", files: []md.File{file("m.md", "{appendix}\n\n# B\n\n## C {#app:c}\n")},
			want: []string{at("m.md:5:1", CodeLabelKind)}, hint: `did you mean "sec:c"?`},
		{name: "a reference to the wrong kind is not a second error",
			files: []md.File{file("m.md", "{appendix}\n\n# B {#sec:b}\n\nSee {@sec:b}.\n")},
			want:  []string{at("m.md:3:1", CodeLabelKind)}},
		{name: "before the appendix", files: []md.File{file("m.md", "# A {#app:a}\n\n{appendix}\n\n# B {#app:b}\n")},
			want: []string{at("m.md:1:1", CodeLabelKind)}},
		{name: "without an appendix", files: []md.File{file("m.md", "# A {#app:a}\n")},
			want: []string{at("m.md:1:1", CodeLabelKind)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := checkFiles(t, "", tc.files...)
			wantPlaces(t, errs, tc.want)
			wantHints(t, errs)
			if len(errs) > 0 && !strings.Contains(errs[0].Hint, tc.hint) {
				t.Errorf("hint %q does not contain %q", errs[0].Hint, tc.hint)
			}
		})
	}
}
