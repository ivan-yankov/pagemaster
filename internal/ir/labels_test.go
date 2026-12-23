package ir

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 011: label table (doc 03, Labels; INV-SRC-6). Label errors
// are config.Error values, the positioned error type already used by config
// and project, so the CLI can print them without a new conversion.

// labelError asserts err is a *config.Error with the given code at pos.
func labelError(t *testing.T, err error, code string, pos Pos) *config.Error {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s error, got nil", code)
	}
	var e *config.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a *config.Error", err, err)
	}
	if e.Code != code {
		t.Errorf("code = %q, want %q", e.Code, code)
	}
	if e.File != pos.File || e.Line != pos.Line || e.Col != pos.Col {
		t.Errorf("error at %s:%d:%d, want %s", e.File, e.Line, e.Col, pos)
	}
	if e.Hint == "" {
		t.Errorf("error %q has no fix hint (doc 01, error policy)", e.Error())
	}
	return e
}

// Error codes are stable E-SRC-* codes (doc 13, conventions).
func TestLabelErrorCodes(t *testing.T) {
	for _, c := range []string{CodeLabelDuplicate, CodeLabelSyntax} {
		if !strings.HasPrefix(c, "E-SRC-") {
			t.Errorf("code %q does not start with E-SRC-", c)
		}
	}
	if CodeLabelDuplicate == CodeLabelSyntax {
		t.Error("duplicate and syntax errors share one code")
	}
}

// Valid labels of every kind are added and can be looked up with kind,
// name and position.
func TestLabelAddLookup(t *testing.T) {
	cases := []struct {
		label, kind, name string
	}{
		{"sec:intro", "sec", "intro"},
		{"eq:energy", "eq", "energy"},
		{"fig:plot-2", "fig", "plot-2"},
		{"tbl:results_v1", "tbl", "results_v1"},
		{"sch:circuit", "sch", "circuit"},
		{"app:a", "app", "a"},
		{"lst:main", "lst", "main"},
		{"sec:0", "sec", "0"},
		{"sec:a-b_c-9", "sec", "a-b_c-9"},
	}
	tab := NewLabels()
	for i, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			pos := at("a.md", i+1, 3)
			if err := tab.Add(tc.label, pos); err != nil {
				t.Fatalf("Add(%q) = %v, want nil", tc.label, err)
			}
			got, ok := tab.Lookup(tc.label)
			if !ok {
				t.Fatalf("Lookup(%q) not found", tc.label)
			}
			want := Label{Kind: tc.kind, Name: tc.name, Pos: pos}
			if got != want {
				t.Fatalf("Lookup(%q) = %+v, want %+v", tc.label, got, want)
			}
		})
	}
	if _, ok := tab.Lookup("sec:missing"); ok {
		t.Error("Lookup of a label never added reported found")
	}
}

// The kinds are exactly sec eq fig tbl sch app lst (doc 03, Labels).
func TestLabelKinds(t *testing.T) {
	want := []string{"sec", "eq", "fig", "tbl", "sch", "app", "lst"}
	if got := LabelKinds(); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("LabelKinds() = %v, want %v", got, want)
	}
}

// Acceptance: label names outside [a-z0-9_-]+ are rejected. A label is
// "kind:name"; an unknown kind or a missing separator is rejected too.
func TestLabelSyntaxRejected(t *testing.T) {
	cases := []struct {
		name, label string
	}{
		{"uppercase name", "sec:Intro"},
		{"empty name", "sec:"},
		{"space in name", "sec:a b"},
		{"dot in name", "fig:a.b"},
		{"colon in name", "eq:a:b"},
		{"non-ascii name", "sec:\u00e4bc"},
		{"cyrillic name", "sec:\u0443\u0432\u043e\u0434"},
		{"plus in name", "eq:a+b"},
		{"slash in name", "fig:a/b"},
		{"trailing newline", "sec:a\n"},
		{"unknown kind", "foo:a"},
		{"uppercase kind", "SEC:a"},
		{"empty kind", ":a"},
		{"no kind", "intro"},
		{"hash prefix", "#sec:intro"},
		{"empty", ""},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tab := NewLabels()
			pos := at("b.md", i+1, 5)
			err := tab.Add(tc.label, pos)
			e := labelError(t, err, CodeLabelSyntax, pos)
			if tc.label != "" && !strings.Contains(e.Message, tc.label) &&
				!strings.Contains(e.Message, strconv.Quote(tc.label)) {
				t.Errorf("message %q does not name the label %q", e.Message, tc.label)
			}
			if _, ok := tab.Lookup(tc.label); ok {
				t.Errorf("rejected label %q was stored", tc.label)
			}
		})
	}
}

// Acceptance: duplicate label returns an error naming both positions, the
// repeat in its position fields and the first definition in its message.
// INV-SRC-6 (data structure level): labels are unique per document and
// global across content files, so a repeat in another file is a duplicate.
func TestINV_SRC_6(t *testing.T) {
	cases := []struct {
		name          string
		label         string
		first, second Pos
	}{
		{"same file", "sec:intro", at("ch1.md", 3, 1), at("ch1.md", 40, 1)},
		{"other file", "eq:energy", at("chapters/01.md", 12, 7), at("chapters/02.md", 5, 9)},
		{"same line", "fig:a", at("a.md", 2, 3), at("a.md", 2, 30)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tab := NewLabels()
			if err := tab.Add(tc.label, tc.first); err != nil {
				t.Fatalf("first Add: %v", err)
			}
			err := tab.Add(tc.label, tc.second)
			// The error is reported at the repeated occurrence ...
			e := labelError(t, err, CodeLabelDuplicate, tc.second)
			// ... which its position fields carry, so the message names
			// only the label and the first definition.
			if !strings.Contains(e.Message, tc.first.String()) {
				t.Errorf("message %q does not name the first definition %s", e.Message, tc.first)
			}
			if strings.Contains(e.Message, tc.second.String()) {
				t.Errorf("message %q repeats the position of the error %s", e.Message, tc.second)
			}
			if !strings.Contains(e.Message, tc.label) {
				t.Errorf("message %q does not name the label %q", e.Message, tc.label)
			}
			// The printed error still names both positions.
			for _, p := range []Pos{tc.first, tc.second} {
				if !strings.Contains(e.Error(), p.String()) {
					t.Errorf("error %q does not name position %s", e.Error(), p)
				}
			}
			// The first definition stays the one that is looked up.
			got, ok := tab.Lookup(tc.label)
			if !ok || got.Pos != tc.first {
				t.Errorf("Lookup after duplicate = %+v, %v; want first position %s", got, ok, tc.first)
			}
		})
	}
}

// Labels are "kind:name": the same name under different kinds is two
// different labels, not a duplicate.
func TestLabelSameNameOtherKind(t *testing.T) {
	tab := NewLabels()
	if err := tab.Add("fig:a", at("a.md", 1, 1)); err != nil {
		t.Fatal(err)
	}
	if err := tab.Add("tbl:a", at("a.md", 2, 1)); err != nil {
		t.Fatalf("Add(tbl:a) after fig:a = %v, want nil", err)
	}
}
