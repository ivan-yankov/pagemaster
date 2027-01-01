package config

import (
	"math"
	"testing"
)

// Tests for task 070: the values of the built-in template `presentation` over base (doc 11, The
// template `presentation`; D-77). How its slides look is tested in internal/cli.

// The table of doc 11. indent_step has no fixed value there.
func TestPresentationTemplateLayout(t *testing.T) {
	l := presentationTemplate(t).Layout
	if w, h := pt(l.Page.Width)*25.4/72, pt(l.Page.Height)*25.4/72; math.Abs(w-254) > 1e-6 || math.Abs(h-143) > 1e-6 {
		t.Errorf("the page is %vmm x %vmm, want 254mm x 143mm", w, h)
	}
	wantPageStarts(t, l, 1, 2)
	wantLayoutValues(t, l, map[string]any{
		"layout.titlepage.counts":     true,
		"layout.scope_indent":         true,
		"layout.header.left":          "",
		"layout.header.center":        "",
		"layout.header.right":         "",
		"layout.footer.left":          "",
		"layout.footer.center":        "",
		"layout.footer.right":         "{page}",
		yamlNumbersOn:                 false,
		"numbering.figure.pattern":    "{n}",
		"numbering.table.pattern":     "{n}",
		"numbering.scheme.pattern":    "{n}",
		"numbering.equation.pattern":  "({n})",
		"numbering.figure.reset_on":   "never",
		"numbering.table.reset_on":    "never",
		"numbering.scheme.reset_on":   "never",
		"numbering.equation.reset_on": "never",
	})
}

// The step is above 0 and smaller than that of base. Both are compared in em of their own body
// text, because base is for 11pt and the slides for 28pt.
func TestPresentationTemplateIndentStep(t *testing.T) {
	inEm := func(r *Resolved) float64 { return pt(r.Layout.Layout.IndentStep) / fontSize(t, r, "body") }
	got, base := inEm(presentationTemplate(t)), inEm(mustResolve(t, Layer{}, Layer{}))
	if got <= 0 || got >= base {
		t.Errorf("layout.indent_step is %.2fem of the body text, want more than 0 and less than %.2fem", got, base)
	}
}

// The fonts and the sizes that doc 11 fixes. Every other style with a size of its own in base has
// a larger one, because the sizes of base are for paper.
func TestPresentationTemplateStyles(t *testing.T) {
	r, base := presentationTemplate(t), mustResolve(t, Layer{}, Layer{})
	for name, want := range map[string]float64{"body": 28, "h1": 48, "h2": 40, "code": 20} {
		if got := fontSize(t, r, name); got != want {
			t.Errorf("the size of %s is %vpt, want %vpt", name, got, want)
		}
	}
	for name, want := range map[string]string{"body": "Noto Sans", "code": "Noto Sans Mono"} {
		if got := *r.Styles[name].Font.Family; got != want {
			t.Errorf("the font of %s is %q, want %q", name, got, want)
		}
	}
	for _, name := range []string{"h3", "h4", "caption", "table_cell", "footnote", "header", "bibliography", "abstract"} {
		if got, paper := fontSize(t, r, name), fontSize(t, base, name); got <= paper {
			t.Errorf("the size of %s is %vpt, want more than the %vpt of base", name, got, paper)
		}
	}
	if h2, h3 := fontSize(t, r, "h2"), fontSize(t, r, "h3"); h3 >= h2 {
		t.Errorf("the size of h3 is %vpt, want less than the %vpt of h2", h3, h2)
	}
}

func presentationTemplate(t *testing.T) *Resolved {
	t.Helper()
	layer, err := BuiltinTemplate("presentation")
	if err != nil {
		t.Fatal(err)
	}
	return mustResolve(t, layer, Layer{})
}

func pt(l *Length) float64 { return l.Value * ptPerUnit[l.Unit] }

// fontSize is the size of a style in pt.
func fontSize(t *testing.T, r *Resolved, style string) float64 {
	t.Helper()
	s := r.Styles[style]
	if s == nil {
		t.Fatalf("there is no style %q", style)
	}
	return pt(s.Font.Size)
}
