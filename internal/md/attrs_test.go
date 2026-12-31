package md

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
)

// Tests for task 013: attribute sets and labels (doc 03, Attributes,
// Block directives, Labels). INV-SRC-6 is tested in inv_test.go.
//
// API under test:
//   ParseAttrs(s string) (ir.Attrs, bool)
//   ParseWithLabels(src []byte, file string, labels *ir.Labels) (*ir.Document, error)
// A label is registered at the position of the element carrying it (for a
// heading: its `#` marker). Label errors come back as config.Errors (or a
// single *config.Error) and the document is still returned.

// fmtAttrs is a stable text form of an attribute set for comparisons.
func fmtAttrs(a ir.Attrs) string {
	var parts []string
	if a.ID != "" {
		parts = append(parts, "#"+a.ID)
	}
	for _, c := range a.Classes {
		parts = append(parts, "."+c)
	}
	for _, p := range a.Pairs {
		parts = append(parts, p.Key+"="+p.Value)
	}
	if a.Unnumbered {
		parts = append(parts, "-")
	}
	return "{" + strings.Join(parts, " ") + "}"
}

// srcErrors returns the positioned errors carried by err (config.Errors or
// a single *config.Error). It fails the test for any other error type.
func srcErrors(t *testing.T, err error) []*config.Error {
	t.Helper()
	if err == nil {
		return nil
	}
	var list config.Errors
	if errors.As(err, &list) {
		return list
	}
	var one *config.Error
	if errors.As(err, &one) {
		return []*config.Error{one}
	}
	t.Fatalf("error %v (%T) is neither config.Errors nor *config.Error", err, err)
	return nil
}

// parseLabels parses src with a fresh label table and returns all three.
func parseLabels(t *testing.T, src, file string) (*ir.Document, *ir.Labels, []*config.Error) {
	t.Helper()
	defer failOnPanic(t, src)
	labels := ir.NewLabels()
	doc, err := ParseWithLabels([]byte(src), file, labels)
	errs := srcErrors(t, err)
	if doc == nil {
		t.Fatalf("ParseWithLabels(%q) returned nil document (err %v)", src, err)
	}
	return doc, labels, errs
}

// headings returns every heading of the document in order.
func headings(doc *ir.Document) []*ir.Heading {
	var out []*ir.Heading
	ir.Walk(doc, func(n ir.Node) bool {
		if h, ok := n.(*ir.Heading); ok {
			out = append(out, h)
		}
		return true
	})
	return out
}

// Acceptance: valid and invalid attribute strings, table-tested.
func TestParseAttrs(t *testing.T) {
	valid := []struct {
		in   string
		want ir.Attrs
	}{
		{"{#sec:intro}", ir.Attrs{ID: "sec:intro"}},
		{"{.note}", ir.Attrs{Classes: []string{"note"}}},
		{"{.a .b}", ir.Attrs{Classes: []string{"a", "b"}}},
		{"{width=60%}", ir.Attrs{Pairs: []ir.Attr{{Key: "width", Value: "60%"}}}},
		{"{n=2 k=v}", ir.Attrs{Pairs: []ir.Attr{{Key: "n", Value: "2"}, {Key: "k", Value: "v"}}}},
		{"{-}", ir.Attrs{Unnumbered: true}},
		{"{#fig:plot width=60%}", ir.Attrs{ID: "fig:plot", Pairs: []ir.Attr{{Key: "width", Value: "60%"}}}},
		{"{#sec:a .x -}", ir.Attrs{ID: "sec:a", Classes: []string{"x"}, Unnumbered: true}},
		{"{- #sec:a}", ir.Attrs{ID: "sec:a", Unnumbered: true}},
		{"{.x #eq:e k=v - .y}", ir.Attrs{ID: "eq:e", Classes: []string{"x", "y"},
			Pairs: []ir.Attr{{Key: "k", Value: "v"}}, Unnumbered: true}},
		{"{ #sec:a }", ir.Attrs{ID: "sec:a"}},
		{"{  .x   k=v  }", ir.Attrs{Classes: []string{"x"}, Pairs: []ir.Attr{{Key: "k", Value: "v"}}}},
		{"{\t#sec:a\t-\t}", ir.Attrs{ID: "sec:a", Unnumbered: true}},
		// Label syntax is not checked here; ir.Labels.Add reports it.
		{"{#Sec:Intro}", ir.Attrs{ID: "Sec:Intro"}},
		{"{#intro}", ir.Attrs{ID: "intro"}},
	}
	for _, tc := range valid {
		t.Run("valid "+tc.in, func(t *testing.T) {
			got, ok := ParseAttrs(tc.in)
			if !ok {
				t.Fatalf("ParseAttrs(%q) ok=false, want %s", tc.in, fmtAttrs(tc.want))
			}
			if fmtAttrs(got) != fmtAttrs(tc.want) {
				t.Errorf("ParseAttrs(%q) = %s, want %s", tc.in, fmtAttrs(got), fmtAttrs(tc.want))
			}
		})
	}

	invalid := []struct {
		name, in string
	}{
		{"empty string", ""},
		{"empty set", "{}"},
		{"blank set", "{  }"},
		{"no braces", "#sec:a"},
		{"unclosed", "{#sec:a"},
		{"unopened", "#sec:a}"},
		{"text before", "x{#sec:a}"},
		{"text after", "{#sec:a}x"},
		{"two sets", "{#sec:a}{.x}"},
		{"empty id", "{#}"},
		{"empty class", "{.}"},
		{"empty key", "{=v}"},
		{"double dash", "{--}"},
		{"dash word", "{-x}"},
		{"two ids", "{#sec:a #sec:b}"},
		{"directive word", "{pagebreak}"},
		{"directive with args", "{pages format=roman start=1}"},
		{"bare word among items", "{#sec:a word}"},
		{"bare word after pair", "{k=v word}"},
		{"nested brace", "{#sec:{a}}"},
		{"cross-ref", "{@eq:energy}"},
		{"raw typst info", "{=typst}"},
		{"at sign in a pair", "{@k=v}"},
		{"at sign item after an id", "{#sec:a @k=v}"},
		{"at sign item before a class", "{@k=v .a}"},
		{"at sign alone", "{@}"},
	}
	for _, tc := range invalid {
		t.Run("invalid "+tc.name, func(t *testing.T) {
			if got, ok := ParseAttrs(tc.in); ok {
				t.Errorf("ParseAttrs(%q) = %s, ok=true; want not an attribute set", tc.in, fmtAttrs(got))
			}
		})
	}
}

// Attributes attach to the heading on the same line and are removed from
// its text.
func TestHeadingAttrs(t *testing.T) {
	tests := []struct {
		src   string
		attrs string // fmtAttrs of the heading
		text  string // merged heading text
	}{
		{"# Title {#sec:intro}", "{#sec:intro}", "Title"},
		{"## Two words {#sec:two -}", "{#sec:two -}", "Two words"},
		{"# Title {-}", "{-}", "Title"},
		{"# Title {#sec:a}   ", "{#sec:a}", "Title"},
		{"\t# Title {#sec:a}", "{#sec:a}", "Title"},
		{"> # Quoted {#sec:q}", "{#sec:q}", "Quoted"},
		{"- # In item {#sec:li}", "{#sec:li}", "In item"},
		{"# Plain", "{}", "Plain"},
	}
	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) {
			doc, _, errs := parseLabels(t, tc.src, "t.md")
			if len(errs) != 0 {
				t.Fatalf("unexpected errors: %v", errs)
			}
			hs := headings(doc)
			if len(hs) != 1 {
				t.Fatalf("got %d headings, want 1\n%s", len(hs), dump(doc, false))
			}
			if got := fmtAttrs(hs[0].Attrs); got != tc.attrs {
				t.Errorf("attrs = %s, want %s", got, tc.attrs)
			}
			if got := headingText(hs[0]); got != tc.text {
				t.Errorf("heading text = %q, want %q", got, tc.text)
			}
		})
	}
}

// headingText concatenates the text of the heading's inline children.
func headingText(h *ir.Heading) string {
	var b strings.Builder
	ir.Walk(h, func(n ir.Node) bool {
		switch n := n.(type) {
		case *ir.Text:
			b.WriteString(n.Value)
		case *ir.Code:
			b.WriteString("`" + n.Text + "`")
		}
		return true
	})
	return b.String()
}

// Acceptance: `# Title {#sec:intro}` registers the label with position.
func TestHeadingLabelRegistered(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "labels.md"))
	if err != nil {
		t.Fatal(err)
	}
	labels := ir.NewLabels()
	doc, err := ParseWithLabels(src, "labels.md", labels)
	if errs := srcErrors(t, err); len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	want := []struct {
		label, kind, name string
		line, col         int
	}{
		{"sec:intro", "sec", "intro", 1, 1},
		{"sec:background", "sec", "background", 5, 1},
		{"sec:deep", "sec", "deep", 7, 3},
	}
	hs := headings(doc)
	for i, w := range want {
		l, ok := labels.Lookup(w.label)
		if !ok {
			t.Errorf("label %q not registered", w.label)
			continue
		}
		pos := ir.Pos{File: "labels.md", Line: w.line, Col: w.col}
		if l.Kind != w.kind || l.Name != w.name || l.Pos != pos {
			t.Errorf("label %q = {%s %s %s}, want {%s %s %s}", w.label, l.Kind, l.Name, l.Pos, w.kind, w.name, pos)
		}
		// The registered position is the heading's own position.
		if i < len(hs) && hs[i].Pos != l.Pos {
			t.Errorf("label %q at %s, heading at %s", w.label, l.Pos, hs[i].Pos)
		}
	}
	if _, ok := labels.Lookup("sec:unlabelled"); ok {
		t.Error("a heading without #id registered a label")
	}

	// Plain Parse also reads the attributes (with its own label table).
	doc2 := mustParse(t, "# Title {#sec:intro}", "t.md")
	if hs := headings(doc2); len(hs) != 1 || hs[0].Attrs.ID != "sec:intro" {
		t.Errorf("Parse did not attach the label:\n%s", dump(doc2, false))
	}
}

// Acceptance: `-` is recorded as 'unnumbered'.
func TestHeadingUnnumbered(t *testing.T) {
	tests := []struct {
		src  string
		want bool
		id   string
	}{
		{"# Preface {-}", true, ""},
		{"# Preface {- -}", true, ""},
		{"# Preface {#sec:preface -}", true, "sec:preface"},
		{"# Preface {#sec:preface}", false, "sec:preface"},
		{"# Preface", false, ""},
		{"# Preface -", false, ""},
	}
	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) {
			doc, labels, errs := parseLabels(t, tc.src, "t.md")
			if len(errs) != 0 {
				t.Fatalf("unexpected errors: %v", errs)
			}
			hs := headings(doc)
			if len(hs) != 1 {
				t.Fatalf("got %d headings, want 1", len(hs))
			}
			if hs[0].Attrs.Unnumbered != tc.want {
				t.Errorf("Unnumbered = %v, want %v", hs[0].Attrs.Unnumbered, tc.want)
			}
			if hs[0].Attrs.ID != tc.id {
				t.Errorf("ID = %q, want %q", hs[0].Attrs.ID, tc.id)
			}
			if tc.id != "" {
				if _, ok := labels.Lookup(tc.id); !ok {
					t.Errorf("label %q not registered", tc.id)
				}
			}
			if strings.Contains(headingText(hs[0]), "{") {
				t.Errorf("attribute set left in heading text %q", headingText(hs[0]))
			}
		})
	}
}

// Acceptance: attributes not at the end of the line are not attributes;
// they stay literal text and register nothing. The same holds for text that
// is not a well-formed attribute set, for escaped or code-span braces, and
// for blocks that take no attributes (paragraphs).
func TestAttrsNotAtEndOfLine(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string // dump without positions
	}{
		{"text after set", "# Title {#sec:a} more", lines(
			"Document",
			"  Heading level=1",
			"    Text \"Title {#sec:a} more\"")},
		{"set in the middle", "# A {.x} B", lines(
			"Document",
			"  Heading level=1",
			"    Text \"A {.x} B\"")},
		{"set at line start", "# {#sec:a} Title", lines(
			"Document",
			"  Heading level=1",
			"    Text \"{#sec:a} Title\"")},
		{"malformed set", "# Title {#sec:a word}", lines(
			"Document",
			"  Heading level=1",
			"    Text \"Title {#sec:a word}\"")},
		{"directive-like", "# Title {pagebreak}", lines(
			"Document",
			"  Heading level=1",
			"    Text \"Title {pagebreak}\"")},
		{"escaped brace", "# Title \\{#sec:a}", lines(
			"Document",
			"  Heading level=1",
			"    Text \"Title {#sec:a}\"")},
		{"inside code span", "# Title `{#sec:a}`", lines(
			"Document",
			"  Heading level=1",
			"    Text \"Title \"",
			"    Code \"{#sec:a}\"")},
		{"paragraph", "Some text {#sec:a}", lines(
			"Document",
			"  Paragraph",
			"    Text \"Some text {#sec:a}\"")},
		{"next line", "# Title\n{#sec:a}", lines(
			"Document",
			"  Heading level=1",
			"    Text \"Title\"",
			"  Paragraph",
			"    Text \"{#sec:a}\"")},
		{"paragraph line end then more", "a {#sec:a}\nb", lines(
			"Document",
			"  Paragraph",
			"    Text \"a {#sec:a}\\nb\"")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, labels, errs := parseLabels(t, tc.src, "t.md")
			if len(errs) != 0 {
				t.Errorf("unexpected errors: %v", errs)
			}
			if got := dump(doc, false); got != tc.want {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", tc.src, got, tc.want)
			}
			if _, ok := labels.Lookup("sec:a"); ok {
				t.Errorf("label sec:a registered from %q", tc.src)
			}
			for _, h := range headings(doc) {
				if got := fmtAttrs(h.Attrs); got != "{}" {
					t.Errorf("heading got attrs %s, want none", got)
				}
			}
		})
	}

	// Control: the same set at the end of the line is read, so the cases
	// above are not passing only because attributes are never parsed.
	t.Run("control at end", func(t *testing.T) {
		_, labels, _ := parseLabels(t, "# Title {#sec:a}", "t.md")
		if _, ok := labels.Lookup("sec:a"); !ok {
			t.Error("control: label sec:a at the end of the line was not registered")
		}
	})
}

// A label that is not kind:name with a known kind and a valid name is
// E-SRC-LABEL-SYNTAX at the element, with a hint; nothing is registered.
func TestLabelSyntaxError(t *testing.T) {
	tests := []struct {
		name, src, label string
		line, col        int
	}{
		{"no kind", "# T {#intro}", "intro", 1, 1},
		{"unknown kind", "# T {#foo:bar}", "foo:bar", 1, 1},
		{"uppercase", "# T {#Sec:Intro}", "Sec:Intro", 1, 1},
		{"bad name char", "# T {#sec:a.b}", "sec:a.b", 1, 1},
		{"empty name", "# T {#sec:}", "sec:", 1, 1},
		{"second line", "Text.\n\n  ## T {#sec:Bad}", "sec:Bad", 3, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, labels, errs := parseLabels(t, tc.src, "t.md")
			if len(errs) != 1 {
				t.Fatalf("got %d errors %v, want 1 %s", len(errs), errs, ir.CodeLabelSyntax)
			}
			e := errs[0]
			if e.Code != ir.CodeLabelSyntax {
				t.Errorf("code = %q, want %q", e.Code, ir.CodeLabelSyntax)
			}
			if e.File != "t.md" || e.Line != tc.line || e.Col != tc.col {
				t.Errorf("error at %s:%d:%d, want t.md:%d:%d", e.File, e.Line, e.Col, tc.line, tc.col)
			}
			if e.Hint == "" {
				t.Errorf("error %q has no hint", e.Error())
			}
			if _, ok := labels.Lookup(tc.label); ok {
				t.Errorf("invalid label %q was registered", tc.label)
			}
		})
	}
}

// Errors are collected, not fail-fast (doc 01, Error policy): every bad
// label in a file is reported, in source order.
func TestLabelErrorsCollected(t *testing.T) {
	src := "# A {#sec:a}\n\n# B {#bad}\n\n# C {#sec:a}\n\n# D {#sec:d}\n"
	_, labels, errs := parseLabels(t, src, "t.md")
	var got []string
	for _, e := range errs {
		got = append(got, fmt.Sprintf("%s@%d:%d", e.Code, e.Line, e.Col))
	}
	want := []string{
		ir.CodeLabelSyntax + "@3:1",
		ir.CodeLabelDuplicate + "@5:1",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("errors = %v, want %v", got, want)
	}
	if _, ok := labels.Lookup("sec:d"); !ok {
		t.Error("label after the errors was not registered")
	}
}

// Regression: inline markup inside a trailing attribute set belongs to the
// set, not to the heading. The value keeps its raw source text and no
// inline node from inside the braces leaks into the heading. A pair is an
// error on a heading (task 065), so its value is read with ParseAttrs.
func TestHeadingAttrsInlineMarkupInValue(t *testing.T) {
	tests := []struct {
		src   string
		attrs string // fmtAttrs of the set
		want  string // dump without positions
	}{
		{"# T {#sec:_a_}", "{#sec:_a_}", lines(
			"Document",
			"  Heading level=1",
			"    Text \"T\"")},
		{"# T {k=`v`}", "{k=`v`}", lines(
			"Document",
			"  Heading level=1",
			"    Text \"T\"")},
		{"# T {k=*x*}", "{k=*x*}", lines(
			"Document",
			"  Heading level=1",
			"    Text \"T\"")},
		{"# T {k=_x_}", "{k=_x_}", lines(
			"Document",
			"  Heading level=1",
			"    Text \"T\"")},
		{"# T {.c k=**x**}", "{.c k=**x**}", lines(
			"Document",
			"  Heading level=1",
			"    Text \"T\"")},
		{"# *T* {k=`v`}", "{k=`v`}", lines(
			"Document",
			"  Heading level=1",
			"    Emphasis",
			"      Text \"T\"")},
	}
	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) {
			doc, _, errs := parseLabels(t, tc.src, "t.md")
			set := tc.src[strings.Index(tc.src, "{"):]
			if got, ok := ParseAttrs(set); !ok || fmtAttrs(got) != tc.attrs {
				t.Errorf("ParseAttrs(%q) = %s, %v; want %s", set, fmtAttrs(got), ok, tc.attrs)
			}
			attrs, wantErrs := tc.attrs, ""
			if strings.Contains(set, "=") {
				attrs, wantErrs = "{}", codeHeading+"@1:1"
			}
			if got := strings.Join(divErrors(t, errs, "t.md"), ","); got != wantErrs {
				t.Errorf("errors = %q, want %q", got, wantErrs)
			}
			if got := dump(doc, false); got != tc.want {
				t.Errorf("source: %q\ngot:\n%s\nwant:\n%s", tc.src, got, tc.want)
			}
			hs := headings(doc)
			if len(hs) != 1 {
				t.Fatalf("got %d headings, want 1", len(hs))
			}
			if got := fmtAttrs(hs[0].Attrs); got != attrs {
				t.Errorf("attrs = %s, want %s", got, attrs)
			}
		})
	}
}
