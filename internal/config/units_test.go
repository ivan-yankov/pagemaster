package config

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

// TestINV_CFG_3 covers INV-CFG-3. Parsing (task 006): lengths use the units
// pt mm cm in em, colours are #rrggbb or #rrggbbaa. Conversion (task 008,
// D-17): after config.Resolve every length is absolute pt; em in a style is
// relative to that style's own flattened font size, em in layout to the
// body font size.
func TestINV_CFG_3(t *testing.T) {
	t.Run("lengths", func(t *testing.T) {
		tests := []struct {
			in      string
			want    Length
			wantErr bool
		}{
			{in: "11pt", want: Length{Value: 11, Unit: UnitPt}},
			{in: "0pt", want: Length{Value: 0, Unit: UnitPt}},
			{in: "2.5mm", want: Length{Value: 2.5, Unit: UnitMM}},
			{in: "1cm", want: Length{Value: 1, Unit: UnitCM}},
			{in: "0.75in", want: Length{Value: 0.75, Unit: UnitIn}},
			{in: "0.19em", want: Length{Value: 0.19, Unit: UnitEm}},
			{in: "1.5em", want: Length{Value: 1.5, Unit: UnitEm}},
			{in: "11px", wantErr: true},
			{in: "11", wantErr: true},
			{in: "pt", wantErr: true},
			{in: "abc", wantErr: true},
			{in: "", wantErr: true},
			{in: "11PT", wantErr: true},
			{in: "1.2.3pt", wantErr: true},
		}
		for _, tc := range tests {
			t.Run(tc.in, func(t *testing.T) {
				got, err := ParseLength(tc.in)
				if tc.wantErr {
					if err == nil {
						t.Fatalf("ParseLength(%q) = %+v, want error", tc.in, got)
					}
					return
				}
				if err != nil {
					t.Fatalf("ParseLength(%q): %v", tc.in, err)
				}
				if got != tc.want {
					t.Errorf("ParseLength(%q) = %+v, want %+v", tc.in, got, tc.want)
				}
			})
		}
	})

	t.Run("units", func(t *testing.T) {
		// The unit constants spell the YAML unit suffixes.
		tests := []struct {
			unit Unit
			want string
		}{
			{UnitPt, "pt"}, {UnitMM, "mm"}, {UnitCM, "cm"}, {UnitIn, "in"}, {UnitEm, "em"},
		}
		for _, tc := range tests {
			if string(tc.unit) != tc.want {
				t.Errorf("unit %q, want %q", tc.unit, tc.want)
			}
		}
	})

	t.Run("colours", func(t *testing.T) {
		tests := []struct {
			in      string
			want    Color
			wantErr bool
		}{
			{in: "#000000", want: Color{R: 0, G: 0, B: 0, A: 255}},
			{in: "#ff8000", want: Color{R: 0xff, G: 0x80, B: 0x00, A: 255}},
			{in: "#FF8000", want: Color{R: 0xff, G: 0x80, B: 0x00, A: 255}},
			{in: "#33669980", want: Color{R: 0x33, G: 0x66, B: 0x99, A: 0x80}},
			{in: "#ffffff00", want: Color{R: 0xff, G: 0xff, B: 0xff, A: 0}},
			{in: "#fff", wantErr: true},
			{in: "#00000", wantErr: true},
			{in: "#1234567", wantErr: true},
			{in: "#123456789", wantErr: true},
			{in: "000000", wantErr: true},
			{in: "#gggggg", wantErr: true},
			{in: "red", wantErr: true},
			{in: "", wantErr: true},
		}
		for _, tc := range tests {
			t.Run(tc.in, func(t *testing.T) {
				got, err := ParseColor(tc.in)
				if tc.wantErr {
					if err == nil {
						t.Fatalf("ParseColor(%q) = %+v, want error", tc.in, got)
					}
					return
				}
				if err != nil {
					t.Fatalf("ParseColor(%q): %v", tc.in, err)
				}
				if got != tc.want {
					t.Errorf("ParseColor(%q) = %+v, want %+v", tc.in, got, tc.want)
				}
			})
		}
	})

	t.Run("conversion", testLengthConversion)
	t.Run("em font size", testEmFontSize)
	t.Run("numbering lengths", testNumberingLengths)
	t.Run("page limits", testPageLimitLengths)
}

// numberingLengthKeys are the layout.yml lengths of doc 05 and their value
// position (line, column) in the testdata/config/numbering fixtures.
var numberingLengthKeys = []struct {
	key       string
	line, col int
	wantPt    float64 // value of lengths.yml at a 10pt body
}{
	{"layout.indent_step", 2, 16, 12},
	{"numbering.heading.gap", 5, 10, 5},
	{"numbering.heading.min_width", 6, 16, 720 / 25.4},
	{"numbering.list.gap", 8, 10, 2.5},
	{"numbering.list.marker_min_width", 9, 23, 15},
}

// testNumberingLengths covers the lengths of doc 05 (task 019): they are
// known keys, are validated with a position, have a base default and are
// converted to pt with em relative to the body font size (D-17).
func testNumberingLengths(t *testing.T) {
	resolve := func(t *testing.T, file string) *Resolved {
		t.Helper()
		layout, err := LoadLayout(fixture("numbering", file))
		if err != nil {
			t.Fatalf("LoadLayout: %v", err)
		}
		return mustResolve(t, Layer{}, Layer{Layout: layout, Styles: flattenStyleFixture(t, "units-styles.yml")})
	}
	check := func(t *testing.T, r *Resolved, key string, want float64) {
		t.Helper()
		got := lengthAt(reflect.ValueOf(r.Layout), key)
		if got == nil {
			t.Errorf("%s is unset", key)
		} else if got.Unit != UnitPt || math.Abs(got.Value-want) > 1e-9 {
			t.Errorf("%s = %g%s, want %gpt", key, got.Value, got.Unit, want)
		}
	}

	t.Run("converted", func(t *testing.T) {
		r := resolve(t, "lengths.yml")
		for _, k := range numberingLengthKeys {
			check(t, r, k.key, k.wantPt)
		}
	})
	t.Run("zero accepted", func(t *testing.T) {
		r := resolve(t, "zero.yml")
		for _, k := range numberingLengthKeys {
			check(t, r, k.key, 0)
		}
	})
	t.Run("base default in pt", func(t *testing.T) {
		r := mustResolve(t, Layer{}, Layer{})
		for _, k := range numberingLengthKeys {
			got := lengthAt(reflect.ValueOf(r.Layout), k.key)
			if got == nil {
				t.Errorf("%s has no default", k.key)
			} else if got.Unit != UnitPt || got.Value < 0 {
				t.Errorf("%s default = %g%s, want a non-negative pt length", k.key, got.Value, got.Unit)
			}
		}
	})

	for _, tc := range []struct{ name, file, code string }{
		{"bad units", "bad-units.yml", CodeUnit},
		{"negative", "negative.yml", CodeNegative},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadLayout(fixture("numbering", tc.file))
			list := errorList(t, err)
			for _, k := range numberingLengthKeys {
				e := findAt(list, k.line, k.col)
				if e == nil {
					t.Errorf("%s: no error at %d:%d; got:\n%v", k.key, k.line, k.col, err)
					continue
				}
				if e.Code != tc.code || !strings.Contains(e.Message, k.key) {
					t.Errorf("%s: got %v, want code %s naming the key", k.key, e, tc.code)
				}
			}
			if len(list) != len(numberingLengthKeys) {
				t.Errorf("got %d errors, want %d:\n%v", len(list), len(numberingLengthKeys), err)
			}
		})
	}
}

// lengthAt returns the length at a dotted path of yaml keys, or nil when a
// key is not in the schema or not set. Looking it up by key keeps the test
// independent of the Go field names.
func lengthAt(v reflect.Value, path string) *Length {
	for _, key := range strings.Split(path, ".") {
		if v.Kind() == reflect.Pointer {
			v = v.Elem()
		}
		if v.Kind() != reflect.Struct {
			return nil
		}
		field := -1
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).Tag.Get("yaml") == key {
				field = i
			}
		}
		if field < 0 {
			return nil
		}
		v = v.Field(field)
	}
	l, _ := v.Interface().(*Length)
	return l
}

// testLengthConversion resolves testdata/config/flatten/units-*.yml (body
// 10pt; big 20pt; small 8pt based on big; panel based on code) and checks
// the converted values, then walks the whole result for any non-pt length.
func testLengthConversion(t *testing.T) {
	project := Layer{
		Styles: flattenStyleFixture(t, "units-styles.yml"),
	}
	layout, err := LoadLayout(fixture("flatten", "units-layout.yml"))
	if err != nil {
		t.Fatalf("LoadLayout: %v", err)
	}
	project.Layout = layout
	r := mustResolve(t, Layer{}, project)

	const mm = 72 / 25.4
	style := func(name string) *Style {
		t.Helper()
		s := r.Styles[name]
		if s == nil {
			t.Fatalf("style %q missing after Resolve", name)
		}
		return s
	}
	tests := []struct {
		name string
		got  func() *Length
		want float64
	}{
		// em in a style: its own flattened font size.
		{"body.line_gap 0.2em at 10pt", func() *Length { return style("body").LineGap }, 2},
		{"body.tab_size 1.5em at 10pt", func() *Length { return style("body").TabSize }, 15},
		{"big.line_gap inherited 0.2em at 20pt", func() *Length { return style("big").LineGap }, 4},
		{"big.tab_size inherited 1.5em at 20pt", func() *Length { return style("big").TabSize }, 30},
		{"big.spacing.before_other 0.5em at 20pt", func() *Length { return style("big").Spacing.BeforeOther }, 10},
		{"small.spacing.before_other inherited 0.5em at 8pt", func() *Length { return style("small").Spacing.BeforeOther }, 4},
		{"small.line_gap inherited 0.2em at 8pt", func() *Length { return style("small").LineGap }, 1.6},
		// Absolute units.
		{"big.spacing.after_same 1cm", func() *Length { return style("big").Spacing.AfterSame }, 10 * mm},
		{"small.spacing.after_same inherited 1cm", func() *Length { return style("small").Spacing.AfterSame }, 10 * mm},
		{"panel.padding 1mm", func() *Length { return style("panel").Padding }, mm},
		{"panel.border.width 0.1in", func() *Length { return style("panel").Border.Width }, 7.2},
		{"big.font.size 20pt", func() *Length { return style("big").Font.Size }, 20},
		// em in layout: the body font size.
		{"margins.top 2em at body 10pt", func() *Length { return r.Layout.Margins.Top }, 20},
		{"margins.left 10mm", func() *Length { return r.Layout.Margins.Left }, 10 * mm},
		{"margins.right 1in", func() *Length { return r.Layout.Margins.Right }, 72},
		{"page.width 210mm from base", func() *Length { return r.Layout.Page.Width }, 210 * mm},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// A nil group (for example spacing of an unflattened style)
			// is reported as unset, not as a panic.
			defer func() {
				if recover() != nil {
					t.Error("length is unset (its group is nil)")
				}
			}()
			got := tc.got()
			if got == nil {
				t.Fatal("length is unset")
			}
			if got.Unit != UnitPt || math.Abs(got.Value-tc.want) > 1e-9 {
				t.Errorf("got %g%s, want %gpt", got.Value, got.Unit, tc.want)
			}
		})
	}

	t.Run("no length left in another unit", func(t *testing.T) {
		for _, p := range nonPtLengths(reflect.ValueOf(r).Elem(), "") {
			t.Errorf("length not converted to pt: %s", p)
		}
	})
}

// nonPtLengths walks v and returns the paths of every set Length whose unit
// is not pt.
func nonPtLengths(v reflect.Value, path string) []string {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil
		}
		return nonPtLengths(v.Elem(), path)
	case reflect.Map:
		var out []string
		iter := v.MapRange()
		for iter.Next() {
			out = append(out, nonPtLengths(iter.Value(), path+"."+iter.Key().String())...)
		}
		return out
	case reflect.Struct:
		if l, ok := v.Interface().(Length); ok {
			if l.Unit != UnitPt {
				return []string{fmt.Sprintf("%s = %g%s", path, l.Value, l.Unit)}
			}
			return nil
		}
		var out []string
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				out = append(out, nonPtLengths(v.Field(i), path+"."+v.Type().Field(i).Name)...)
			}
		}
		return out
	}
	return nil
}
