package config

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// Tests for task 008: style flattening and validation (doc 04,
// "Inheritance", INV-STY-1..3, D-24, D-25).

// flattenStyleFixture loads a styles fixture under testdata/config/flatten.
// An empty name gives nil.
func flattenStyleFixture(t *testing.T, name string) *Styles {
	t.Helper()
	if name == "" {
		return nil
	}
	s, err := LoadStyles(fixture("flatten", name))
	if err != nil {
		t.Fatalf("LoadStyles(%s): %v", name, err)
	}
	return s
}

// styleCase is one Resolve run with a template and a project styles fixture
// (under testdata/config/flatten). wantCode "" means Resolve must succeed;
// otherwise Resolve must return Errors with an error of that code that
// names wantStyle.
type styleCase struct {
	name              string
	template, project string
	wantCode          string
	wantStyle         string
}

// run resolves the case and checks the outcome. It returns the result of a
// successful Resolve, or nil.
func (c styleCase) run(t *testing.T) *Resolved {
	t.Helper()
	template := Layer{Styles: flattenStyleFixture(t, c.template)}
	project := Layer{Styles: flattenStyleFixture(t, c.project)}
	r, err := Resolve(template, project)
	if c.wantCode == "" {
		if err != nil {
			t.Fatalf("Resolve: unexpected error: %v", err)
		}
		if r == nil || r.Styles == nil {
			t.Fatalf("Resolve returned an incomplete result: %+v", r)
		}
		return r
	}
	wantErrorCode(t, err, c.wantCode, c.wantStyle)
	return nil
}

// wantErrorCode fails unless err is Errors with an entry of the given code
// whose formatted text names style (so the user can find the culprit).
func wantErrorCode(t *testing.T, err error, code, style string) {
	t.Helper()
	list := errorList(t, err)
	var codes []string
	for _, e := range list {
		codes = append(codes, e.Code)
		if e.Code != code {
			continue
		}
		if style != "" && !strings.Contains(e.Error(), style) {
			t.Errorf("%s error does not name style %q: %v", code, style, e)
		}
		return
	}
	t.Errorf("error codes = %v, want %s; errors:\n%v", codes, code, err)
}

func runCases(t *testing.T, cases []styleCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { c.run(t) })
	}
}

// Case groups, one per acceptance item. TestINV_STY_1 and TestINV_STY_3 run
// the groups their invariant states, so the data is written once.
var (
	parentErrorCases = []styleCase{
		{name: "cycle of two new styles", project: "cycle-two.yml", wantCode: CodeParent, wantStyle: "alpha"},
		{name: "style based on itself", project: "cycle-self.yml", wantCode: CodeParent, wantStyle: "alpha"},
		{name: "cycle through built-in styles", project: "cycle-builtin.yml", wantCode: CodeParent, wantStyle: "h1"},
		{name: "unknown parent", project: "unknown-parent.yml", wantCode: CodeParent, wantStyle: "aside"},
	}
	noBasedOnCases = []styleCase{
		{name: "new project style without based_on", project: "no-based-on.yml", wantCode: CodeParent, wantStyle: "aside"},
		{name: "new template style without based_on", template: "template-note-no-based-on.yml", wantCode: CodeParent, wantStyle: "note"},
	}
	overrideCases = []styleCase{
		{name: "project overrides built-in styles", project: "override-builtin.yml"},
		{name: "project overrides a template style", template: "template-note.yml", project: "project-note-override.yml"},
	}
	bodyBasedOnCases = []styleCase{
		{name: "body based on h1", project: "body-based-on.yml", wantCode: CodeParent, wantStyle: "body"},
		{name: "body based on itself", project: "body-based-on-self.yml", wantCode: CodeParent, wantStyle: "body"},
	}
	valignCases = []styleCase{
		{name: "new paragraph style", project: "valign-paragraph.yml", wantCode: CodeValign, wantStyle: "aside"},
		{name: "built-in paragraph style quote", project: "valign-builtin-paragraph.yml", wantCode: CodeValign, wantStyle: "quote"},
		{name: "box style declaring kind box", project: "valign-box.yml"},
		{name: "kind box inherited from code", project: "valign-inherited-box.yml"},
		{name: "table_cell and table_header", project: "valign-table-cell.yml"},
		{name: "base code and titlepage"},
	}
)

// missingBodyCase checks that flattening rejects a style set without the
// root style. Resolve cannot produce this (base always has body and merge
// never removes a style), so flattenStyles is called directly. The error is
// E-CFG-PARENT (doc 04, "Config error codes").
func missingBodyCase(t *testing.T) {
	t.Helper()
	for _, tc := range []struct {
		name   string
		styles map[string]*Style
	}{
		{"fixture without body", flattenStyleFixture(t, "missing-body.yml").Styles},
		{"empty style set", map[string]*Style{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := flattenStyles(tc.styles)
			wantErrorCode(t, err, CodeParent, "body")
		})
	}
}

// Acceptance: "Cycle, unknown parent (E-CFG-PARENT), missing body are
// errors".
func TestStyleParentErrors(t *testing.T) {
	runCases(t, parentErrorCases)
	t.Run("missing body", missingBodyCase)
}

// Every user-facing error has a one-line hint (doc 01, "Error policy"). The
// wording is free, except that a close match is suggested, and only then.
func TestParentErrorHints(t *testing.T) {
	resolve := func(file string) error {
		_, err := Resolve(Layer{}, Layer{Styles: flattenStyleFixture(t, file)})
		return err
	}
	// Resolve cannot produce a missing body, see missingBodyCase.
	_, missingBody := flattenStyles(map[string]*Style{})
	for _, tc := range []struct {
		name    string
		err     error
		suggest string // style named by the "did you mean" hint, "" for none
	}{
		{"unknown parent, close match", resolve("unknown-parent-close.yml"), "body"},
		{"unknown parent, no close match", resolve("unknown-parent-no-match.yml"), ""},
		{"missing body", missingBody, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			list := errorList(t, tc.err)
			if len(list) != 1 {
				t.Fatalf("got %d errors, want 1:\n%v", len(list), tc.err)
			}
			e := list[0]
			if e.Code != CodeParent {
				t.Errorf("code = %q, want %q", e.Code, CodeParent)
			}
			if strings.TrimSpace(e.Hint) == "" || strings.ContainsAny(e.Hint, "\r\n") {
				t.Errorf("hint = %q, want one line", e.Hint)
			}
			didYouMean := strings.Contains(strings.ToLower(e.Hint), "did you mean")
			if didYouMean != (tc.suggest != "") || !strings.Contains(e.Hint, tc.suggest) {
				t.Errorf("hint = %q, want did-you-mean only for a close match (%q)", e.Hint, tc.suggest)
			}
		})
	}
}

// Acceptance: "A new style without based_on is rejected with E-CFG-PARENT".
// The message must say the style needs based_on (doc 04 INV-STY-1).
func TestStyleWithoutBasedOnRejected(t *testing.T) {
	runCases(t, noBasedOnCases)
	_, err := Resolve(Layer{}, Layer{Styles: flattenStyleFixture(t, "no-based-on.yml")})
	for _, e := range errorList(t, err) {
		if e.Code == CodeParent && !strings.Contains(e.Message, "based_on") {
			t.Errorf("E-CFG-PARENT message does not mention based_on: %v", e)
		}
	}
}

// Acceptance: "A project override of a built-in style without based_on is
// accepted (key comes from the base template)". The overridden style must
// still inherit from its base parent.
func TestBuiltinOverrideWithoutBasedOn(t *testing.T) {
	runCases(t, overrideCases)

	r := styleCase{project: "override-builtin.yml"}.run(t)
	if r == nil {
		return
	}
	h1, h2 := r.Styles["h1"], r.Styles["h2"]
	if got := leafString(t, h2, "italic"); got != "true" {
		t.Errorf("h2.italic = %s, want true (project override)", got)
	}
	if got, want := leafString(t, h2, "bold"), leafString(t, h1, "bold"); got != want {
		t.Errorf("h2.bold = %s, want %s inherited from h1", got, want)
	}
	if got := leafString(t, r.Styles["quote"], "font.size"); got != "9pt" {
		t.Errorf("quote.font.size = %s, want 9pt", got)
	}
}

// Acceptance: "body with based_on is rejected".
func TestBodyWithBasedOnRejected(t *testing.T) {
	runCases(t, bodyBasedOnCases)
}

// Acceptance: "valign on a non-box, non-cell style is an error
// (E-CFG-VALIGN)". Box kind may be declared or inherited (flattening is per
// property, kind included); table_cell and table_header are the table cell
// styles.
func TestStyleValign(t *testing.T) {
	runCases(t, valignCases)
}

// Acceptance: "Deep chains (4 levels) resolve correctly". The chain
// body <- l1 <- l2 (template) <- l3 <- l4 (project) crosses layers, and the
// project also changes body, which must reach l4 (D-24). The built-in chain
// h6 <- h5 <- h4 <- h3 <- h2 <- h1 <- body is checked too.
func TestStyleDeepChain(t *testing.T) {
	r := styleCase{template: "deep-template.yml", project: "deep-project.yml"}.run(t)
	if r == nil {
		return
	}
	body := r.Styles["body"]
	l4 := r.Styles["l4"]
	if l4 == nil {
		t.Fatal("l4 missing after Resolve")
	}
	tests := []struct {
		path, want string
	}{
		{"font.family", "Project Sans"},  // body, project layer
		{"font.size", "12pt"},            // l3 over l1
		{"bold", "true"},                 // l1
		{"italic", "true"},               // l2
		{"underline", "true"},            // l4
		{"align", "center"},              // l3
		{"spacing.before_same", "1pt"},   // l4
		{"spacing.before_other", "10pt"}, // l1
		{"spacing.after_same", "3pt"},    // l2
		{"spacing.after_other", leafString(t, body, "spacing.after_other")},
		{"font.color", leafString(t, body, "font.color")},
		{"keep_with_next", leafString(t, body, "keep_with_next")},
		{"keep_together", leafString(t, body, "keep_together")},
		{"kind", leafString(t, body, "kind")},
	}
	for _, tc := range tests {
		t.Run("l4."+tc.path, func(t *testing.T) {
			if got := leafString(t, l4, tc.path); got != tc.want {
				t.Errorf("l4.%s = %s, want %s", tc.path, got, tc.want)
			}
		})
	}

	// Built-in chain: h6 sets only bold false, h5 only italic true, h4 only
	// font.size; the rest comes from h3, h2, h1 and body.
	h1, h4, h6 := r.Styles["h1"], r.Styles["h4"], r.Styles["h6"]
	for _, tc := range []struct {
		path string
		want string
	}{
		{"bold", "false"},
		{"italic", "true"},
		{"font.size", leafString(t, h4, "font.size")},
		{"align", leafString(t, h1, "align")},
		{"keep_with_next", leafString(t, h1, "keep_with_next")},
		{"font.family", "Project Sans"},
	} {
		t.Run("h6."+tc.path, func(t *testing.T) {
			if got := leafString(t, h6, tc.path); got != tc.want {
				t.Errorf("h6.%s = %s, want %s", tc.path, got, tc.want)
			}
		})
	}
}

// TestINV_STY_1: single inheritance via based_on; body is the required root
// without a parent; every other style needs based_on; the check runs on the
// merged layers (D-25).
func TestINV_STY_1(t *testing.T) {
	t.Run("root body required", missingBodyCase)
	t.Run("body has no parent", func(t *testing.T) { runCases(t, bodyBasedOnCases) })
	t.Run("non-root needs based_on", func(t *testing.T) { runCases(t, noBasedOnCases) })
	t.Run("based_on checked on merged layers", func(t *testing.T) { runCases(t, overrideCases) })
}

// TestINV_STY_2 (acceptance: "Child inherits every unspecified property;
// spacing fields inherit individually"). Flattening is per property: a
// child that sets one field of font or spacing keeps the other fields of
// its parent.
func TestINV_STY_2(t *testing.T) {
	t.Run("fixture", func(t *testing.T) {
		in := flattenStyleFixture(t, "inherit.yml").Styles
		pristine := flattenStyleFixture(t, "inherit.yml").Styles
		out, err := flattenStyles(in)
		if err != nil {
			t.Fatalf("flattenStyles: %v", err)
		}
		tests := []struct {
			style, path, want string
		}{
			// child: sets font.size, bold, spacing.before_other.
			{"child", "font.size", "14pt"},
			{"child", "font.family", "Root Serif"},
			{"child", "font.color", "#112233"},
			{"child", "font.background", "#ffffff"},
			{"child", "bold", "true"},
			{"child", "italic", "false"},
			{"child", "align", "justify"},
			{"child", "kind", "paragraph"},
			{"child", "spacing.before_same", "1pt"},
			{"child", "spacing.before_other", "12pt"},
			{"child", "spacing.after_same", "3pt"},
			{"child", "spacing.after_other", "4pt"},
			{"child", "line_gap", "0.2em"},
			{"child", "tab_size", "2em"},
			{"child", "keep_with_next", "false"},
			// grandchild: sets font.family, align, spacing.after_same.
			{"grandchild", "font.family", "Grand Sans"},
			{"grandchild", "font.size", "14pt"},
			{"grandchild", "font.color", "#112233"},
			{"grandchild", "bold", "true"},
			{"grandchild", "align", "left"},
			{"grandchild", "spacing.before_same", "1pt"},
			{"grandchild", "spacing.before_other", "12pt"},
			{"grandchild", "spacing.after_same", "7pt"},
			{"grandchild", "spacing.after_other", "4pt"},
			{"grandchild", "line_gap", "0.2em"},
			// body itself is unchanged.
			{"body", "font.size", "10pt"},
			{"body", "spacing.before_other", "2pt"},
		}
		for _, tc := range tests {
			t.Run(tc.style+"."+tc.path, func(t *testing.T) {
				s := out[tc.style]
				if s == nil {
					t.Fatalf("style %q missing after flattening", tc.style)
				}
				if got := leafString(t, s, tc.path); got != tc.want {
					t.Errorf("%s.%s = %s, want %s", tc.style, tc.path, got, tc.want)
				}
			})
		}
		// INV-ARCH-2: flattening returns new styles and leaves its input alone.
		if !reflect.DeepEqual(in, pristine) {
			t.Error("flattenStyles mutated its input")
		}
	})

	// Every property of every base style equals its own declared value or,
	// if it declares none, the flattened value of its parent.
	t.Run("base, every property", func(t *testing.T) {
		base, err := Base()
		if err != nil {
			t.Fatalf("Base: %v", err)
		}
		declared := base.Styles.Styles
		out, err := flattenStyles(declared)
		if err != nil {
			t.Fatalf("flattenStyles(base): %v", err)
		}
		names := make([]string, 0, len(declared))
		for name := range declared {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			d := declared[name]
			if d.BasedOn == nil {
				continue // body
			}
			parent, got := out[*d.BasedOn], out[name]
			if parent == nil || got == nil {
				t.Errorf("%s: flattened style or parent %q missing", name, *d.BasedOn)
				continue
			}
			for path, set := range styleLeaves(d) {
				if path == "based_on" {
					continue
				}
				want := leafString(t, parent, path)
				if set {
					want = leafString(t, d, path)
				}
				if g := leafString(t, got, path); g != want {
					t.Errorf("%s.%s = %s, want %s", name, path, g, want)
				}
			}
		}
	})
}

// TestINV_STY_3: missing based_on on a non-root style, based_on on body,
// cycles and unknown parents are E-CFG-PARENT; valign on a non-box,
// non-cell style is E-CFG-VALIGN.
func TestINV_STY_3(t *testing.T) {
	for _, g := range []struct {
		name  string
		cases []styleCase
	}{
		{"missing based_on", noBasedOnCases},
		{"based_on on body", bodyBasedOnCases},
		{"cycles and unknown parents", parentErrorCases},
		{"valign", valignCases},
	} {
		t.Run(g.name, func(t *testing.T) { runCases(t, g.cases) })
	}
}

// TestINV_CFG_2 (acceptance: "After Resolve, every applicable property of
// every style (built-in and user, all layer combinations) is set and every
// non-applicable box property is unset", D-26). Applicability is defined by
// applicabilityViolations (doc 04, "Kind-specific properties").
func TestINV_CFG_2(t *testing.T) {
	resolveTemplate := loadLayer(t, "template-pgm.yml", "template-layout.yml", "template-styles.yml")
	resolveProject := loadLayer(t, "project-pgm.yml", "project-layout.yml", "project-styles.yml")
	styles := func(name string) Layer { return Layer{Styles: flattenStyleFixture(t, name)} }
	tests := []struct {
		name              string
		template, project Layer
	}{
		{name: "base only"},
		{name: "base and template", template: resolveTemplate},
		{name: "base and project", project: resolveProject},
		{name: "base, template and project", template: resolveTemplate, project: resolveProject},
		{name: "deep chain across layers", template: styles("deep-template.yml"), project: styles("deep-project.yml")},
		{name: "built-in overrides without based_on", project: styles("override-builtin.yml")},
		{name: "user box styles", project: styles("valign-box.yml")},
		{name: "user style based on code", project: styles("valign-inherited-box.yml")},
		{name: "length conversion fixture", project: styles("units-styles.yml")},
		{name: "user box style setting every box property", project: styles("box-complete.yml")},
		{name: "user box style based on titlepage", project: styles("box-from-titlepage.yml")},
		{name: "paragraph style based on code", project: styles("paragraph-from-code.yml")},
		{name: "table_header valign override", project: styles("table-header-valign.yml")},
		{name: "paragraph style based on table_cell", project: styles("table-cell-child.yml")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := mustResolve(t, tc.template, tc.project)
			for _, name := range builtinStyleNames {
				if r.Styles[name] == nil {
					t.Errorf("built-in style %q missing after Resolve", name)
				}
			}
			names := make([]string, 0, len(r.Styles))
			for name := range r.Styles {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				unset, extra := applicabilityViolations(name, r.Styles[name])
				if len(unset) > 0 {
					t.Errorf("style %q has unset properties after Resolve: %s", name, strings.Join(unset, ", "))
				}
				if len(extra) > 0 {
					t.Errorf("style %q (kind %s) has non-applicable box properties set after Resolve: %s",
						name, leafString(t, r.Styles[name], "kind"), strings.Join(extra, ", "))
				}
			}
		})
	}
}

// boxProps are the box properties (doc 04, "Kind-specific properties").
var boxProps = []string{"border.width", "padding", "valign"}

// wantLeaves checks leaf values of one resolved style. "<unset>" means nil.
func wantLeaves(t *testing.T, r *Resolved, style string, want map[string]string) {
	t.Helper()
	s := r.Styles[style]
	if s == nil {
		t.Fatalf("style %q missing after Resolve", style)
	}
	paths := make([]string, 0, len(want))
	for p := range want {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if got := leafString(t, s, p); got != want[p] {
			t.Errorf("%s.%s = %s, want %s", style, p, got, want[p])
		}
	}
}

// onlyBoxError checks a fixture in which style is the only style with an
// E-CFG-BOX problem: err holds exactly one E-CFG-BOX error (one per style,
// INV-STY-8, INV-STY-9), it names style, and it is returned. Its message
// must list every offending or missing property (checked by the caller).
func onlyBoxError(t *testing.T, err error, style string) *Error {
	t.Helper()
	var codes []string
	var box []*Error
	for _, e := range errorList(t, err) {
		codes = append(codes, e.Code)
		if e.Code == CodeBox {
			box = append(box, e)
		}
	}
	if len(box) != 1 {
		t.Fatalf("got %d %s errors, want exactly 1 (one per style, INV-STY-8, INV-STY-9); codes = %v; errors:\n%v",
			len(box), CodeBox, codes, err)
	}
	if !strings.Contains(box[0].Error(), style) {
		t.Errorf("%s error does not name style %q: %v", CodeBox, style, box[0])
	}
	return box[0]
}

// TestINV_STY_7: flattening copies every property from the parent's
// resolved style, then clears each box property that does not apply to the
// child. A child inherits only what its parent's resolved style contains
// (D-26).
func TestINV_STY_7(t *testing.T) {
	t.Run("paragraph based on code has no box properties", func(t *testing.T) {
		r := styleCase{project: "paragraph-from-code.yml"}.run(t)
		if r == nil {
			return
		}
		code := r.Styles["code"]
		wantLeaves(t, r, "p", map[string]string{
			"kind":         "paragraph",
			"border.width": "<unset>",
			"padding":      "<unset>",
			"valign":       "<unset>",
			"font.family":  leafString(t, code, "font.family"),
			"font.size":    leafString(t, code, "font.size"),
			"align":        leafString(t, code, "align"),
		})
		if got := leafString(t, code, "font.family"); got != "DejaVu Sans Mono" {
			t.Errorf("code.font.family = %s, want DejaVu Sans Mono (base)", got)
		}
	})

	t.Run("clearing propagates down the chain", func(t *testing.T) {
		_, err := Resolve(Layer{}, Layer{Styles: flattenStyleFixture(t, "box-from-paragraph-from-code.yml")})
		e := onlyBoxError(t, err, "b")
		for _, p := range boxProps {
			if !strings.Contains(e.Message, p) {
				t.Errorf("E-CFG-BOX message does not list %s: %v", p, e)
			}
		}
	})

	t.Run("paragraph based on table_cell has no valign", func(t *testing.T) {
		r := styleCase{project: "table-cell-child.yml"}.run(t)
		if r == nil {
			return
		}
		wantLeaves(t, r, "x", map[string]string{
			"kind":   "paragraph",
			"valign": "<unset>",
		})
		wantLeaves(t, r, "table_cell", map[string]string{"valign": "top"})
	})

	t.Run("box based on titlepage inherits its box properties", func(t *testing.T) {
		r := styleCase{project: "box-from-titlepage.yml"}.run(t)
		if r == nil {
			return
		}
		wantLeaves(t, r, "note", map[string]string{
			"kind":         "box",
			"border.width": "0pt",
			"padding":      "0pt",
			"valign":       "center",
		})
	})
}

// TestINV_STY_8: border or padding declared on a style that does not
// resolve to kind box is E-CFG-BOX; valign declared on a style that is
// neither a box nor a table cell style is E-CFG-VALIGN. Each check runs
// where the key is declared, not where it is inherited (D-26).
func TestINV_STY_8(t *testing.T) {
	cases := []styleCase{
		{name: "padding on a paragraph style", project: "padding-paragraph.yml", wantCode: CodeBox, wantStyle: "p"},
		{name: "border on a paragraph style", project: "border-paragraph.yml", wantCode: CodeBox, wantStyle: "p"},
		{name: "padding on a paragraph style based on code", project: "padding-paragraph-from-code.yml", wantCode: CodeBox, wantStyle: "p"},
		{name: "inherited box properties are cleared, not rejected", project: "paragraph-from-code.yml"},
		{name: "table_header valign override", project: "table-header-valign.yml"},
		{name: "inherited valign on a non-cell style is cleared, not rejected", project: "table-cell-child.yml"},
	}
	runCases(t, cases)
	t.Run("valign", func(t *testing.T) { runCases(t, valignCases) })

	// The check runs on the merged styles: base declares border, padding and
	// valign on code, so a project cannot turn code into a paragraph style.
	t.Run("code overridden to paragraph", func(t *testing.T) {
		_, err := Resolve(Layer{}, Layer{Styles: flattenStyleFixture(t, "code-paragraph.yml")})
		e := onlyBoxError(t, err, "code")
		for _, p := range []string{"border", "padding"} {
			if !strings.Contains(e.Message, p) {
				t.Errorf("E-CFG-BOX message does not name %s: %v", p, e)
			}
		}
		wantErrorCode(t, err, CodeValign, "code")
	})

	t.Run("table_header valign value", func(t *testing.T) {
		r := styleCase{project: "table-header-valign.yml"}.run(t)
		if r == nil {
			return
		}
		wantLeaves(t, r, "table_header", map[string]string{"valign": "bottom"})
		wantLeaves(t, r, "table_cell", map[string]string{"valign": "top"})
	})
}

// TestINV_STY_9: there are no built-in box defaults. A box style without
// border.width, padding or valign after flattening is E-CFG-BOX, and the
// message names the missing properties. In base, code and titlepage set all
// three and table_cell sets valign: top (D-26).
func TestINV_STY_9(t *testing.T) {
	t.Run("bare box based on body", func(t *testing.T) {
		_, err := Resolve(Layer{}, Layer{Styles: flattenStyleFixture(t, "box-bare.yml")})
		e := onlyBoxError(t, err, "note")
		for _, p := range boxProps {
			if !strings.Contains(e.Message, p) {
				t.Errorf("E-CFG-BOX message does not list %s: %v", p, e)
			}
		}
		if e.Hint == "" {
			t.Error("E-CFG-BOX has no hint (doc 04 INV-STY-9: set them, or use based_on: code or titlepage)")
		}
	})

	t.Run("box with every property set", func(t *testing.T) {
		r := styleCase{project: "box-complete.yml"}.run(t)
		if r == nil {
			return
		}
		wantLeaves(t, r, "note", map[string]string{
			"kind":         "box",
			"border.width": "1pt",
			"padding":      "3pt",
			"valign":       "top",
		})
		if unset, extra := applicabilityViolations("note", r.Styles["note"]); len(unset)+len(extra) > 0 {
			t.Errorf("note: unset %v, non-applicable set %v", unset, extra)
		}
	})

	t.Run("box based on titlepage", func(t *testing.T) {
		styleCase{project: "box-from-titlepage.yml"}.run(t)
	})

	t.Run("incomplete box through a paragraph parent", func(t *testing.T) {
		styleCase{project: "box-from-paragraph-from-code.yml", wantCode: CodeBox, wantStyle: "b"}.run(t)
	})

	t.Run("base declarations", func(t *testing.T) {
		base, err := Base()
		if err != nil {
			t.Fatalf("Base: %v", err)
		}
		for _, tc := range []struct {
			style string
			paths []string
		}{
			{"code", boxProps},
			{"titlepage", boxProps},
			{"table_cell", []string{"valign"}},
		} {
			d := base.Styles.Styles[tc.style]
			if d == nil {
				t.Errorf("base has no style %q", tc.style)
				continue
			}
			leaves := styleLeaves(d)
			for _, p := range tc.paths {
				if !leaves[p] {
					t.Errorf("base %s does not declare %s", tc.style, p)
				}
			}
		}
		if v := base.Styles.Styles["table_cell"].Valign; v == nil || *v != "top" {
			t.Errorf("base table_cell.valign = %v, want top", v)
		}
	})

	t.Run("base only resolves table cells with valign top", func(t *testing.T) {
		r := styleCase{}.run(t)
		if r == nil {
			return
		}
		wantLeaves(t, r, "table_cell", map[string]string{"valign": "top"})
		wantLeaves(t, r, "table_header", map[string]string{"valign": "top"})
	})
}

// testEmFontSize is the "em font size" part of TestINV_CFG_3: font.size in
// em is one E-CFG-UNIT error on each style that declares it, in any layer,
// and none on the styles that only inherit it.
func testEmFontSize(t *testing.T) {
	for _, tc := range []struct {
		name              string
		template, project string
		want              []string // styles with an error, sorted
	}{
		{name: "declared in the project", project: "em-font-size.yml", want: []string{"h1"}},
		{name: "declared in the template", template: "em-font-size.yml", project: "em-font-size-bold.yml", want: []string{"h1"}},
		{name: "declared by two styles", project: "em-font-size-two.yml", want: []string{"h1", "h2"}},
		{name: "overridden with pt by a child", project: "em-font-size-override.yml", want: []string{"h1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Resolve(
				Layer{Styles: flattenStyleFixture(t, tc.template)},
				Layer{Styles: flattenStyleFixture(t, tc.project)},
			)
			var got []string
			for _, e := range errorList(t, err) {
				if e.Code != CodeUnit {
					t.Errorf("unexpected error: %v", e)
					continue
				}
				// Messages quote the style name first: style "h1": ...
				parts := strings.SplitN(e.Message, `"`, 3)
				if len(parts) < 3 {
					t.Errorf("%s error does not name a style: %v", CodeUnit, e)
					continue
				}
				got = append(got, parts[1])
			}
			sort.Strings(got)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("styles with %s = %v, want %v (only where font.size is declared); errors:\n%v",
					CodeUnit, got, tc.want, err)
			}
		})
	}
}

// leafString returns the value of the leaf property at path (dotted yaml
// keys, as in styleLeaves) formatted for comparison, or "<unset>".
// Lengths format as "<value><unit>", colours as #rrggbb[aa].
func leafString(t *testing.T, s *Style, path string) string {
	t.Helper()
	if s == nil {
		t.Fatalf("leafString(%s) on nil style", path)
	}
	v := reflect.ValueOf(s).Elem()
	for _, key := range strings.Split(path, ".") {
		if v.Kind() == reflect.Pointer {
			if v.IsNil() {
				return "<unset>"
			}
			v = v.Elem()
		}
		f, ok := fieldByYAML(v, key)
		if !ok {
			t.Fatalf("leafString: no field %q in path %q", key, path)
		}
		v = f
	}
	if v.IsNil() {
		return "<unset>"
	}
	switch x := v.Elem().Interface().(type) {
	case Length:
		return fmt.Sprintf("%g%s", x.Value, x.Unit)
	case Color:
		if x.A == 255 {
			return fmt.Sprintf("#%02x%02x%02x", x.R, x.G, x.B)
		}
		return fmt.Sprintf("#%02x%02x%02x%02x", x.R, x.G, x.B, x.A)
	default:
		return fmt.Sprint(x)
	}
}

// fieldByYAML returns the field of struct v whose yaml tag is key.
func fieldByYAML(v reflect.Value, key string) (reflect.Value, bool) {
	tp := v.Type()
	for i := 0; i < tp.NumField(); i++ {
		if strings.Split(tp.Field(i).Tag.Get("yaml"), ",")[0] == key {
			return v.Field(i), true
		}
	}
	return reflect.Value{}, false
}
