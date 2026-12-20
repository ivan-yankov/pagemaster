package config

import "testing"

// TestINV_CFG_3 covers the parsing half of INV-CFG-3 and the acceptance item
// "lengths and colours parse into typed values": lengths use the units
// pt mm cm in em, colours are #rrggbb or #rrggbbaa. Conversion of em to
// absolute pt is done by config.Resolve and is tested with it (task 007+).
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
}
