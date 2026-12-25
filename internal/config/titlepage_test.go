package config

import (
	"strings"
	"testing"
)

// Tests for task 028, configuration part: layout.titlepage.counts (doc 06, Title
// page, D-54; doc 04, Config validation checklist and Positions of page layout
// errors). valign of a paragraph style (E-CFG-VALIGN) is tested by TestStyleValign.

const keyCounts = "layout.titlepage.counts"

// Acceptance: title pages do not use page numbers by default. A layer that does not
// set the key, or sets it to null, keeps the value of the lower layer.
func TestTitlePageCountsDefaultAndMerge(t *testing.T) {
	const yes, no = "layout: { titlepage: { counts: true } }", "layout: { titlepage: { counts: false } }"
	for _, tc := range []struct {
		name, template, project string
		want                    bool
	}{
		{"no layout.yml", "", "", false},
		{"project", "", yes, true},
		{"template", yes, "", true},
		{"project over template", yes, no, false},
		{"null value", "", "layout: { titlepage: { counts: null } }", false},
		{"null value keeps the template", yes, "layout: { titlepage: { counts: ~ } }", true},
		{"null mapping keeps the template", yes, "layout: { titlepage: ~ }", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantLayoutValues(t, resolveLayouts(t, tc.template, tc.project).Layout, map[string]any{keyCounts: tc.want})
		})
	}
}

// A value that is not a boolean is E-CFG-TYPE at the value.
func TestTitlePageCountsType(t *testing.T) {
	for _, value := range []string{`"true"`, "1", "0", "none", `""`, "[true]", "{ a: true }"} {
		t.Run(value, func(t *testing.T) {
			e := onlyLayoutError(t, "layout:\n  titlepage:\n    counts: "+value+"\n", 3, 13, CodeType)
			wantMentions(t, e, keyCounts)
		})
	}
	t.Run("titlepage is not a mapping", func(t *testing.T) {
		wantMentions(t, onlyLayoutError(t, "layout:\n  titlepage: false\n", 2, 14, CodeType), "layout.titlepage")
	})
}

// TestINV_CFG_1_TitlePageKeys covers INV-CFG-1 for layout.titlepage. The setting
// holds for the whole document, so an entry of page_layouts does not have it.
func TestINV_CFG_1_TitlePageKeys(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		line, col int
		suggest   string // "" for none required
	}{
		{"misspelt counts", "layout:\n  titlepage: { count: true }\n", 2, 16, "counts"},
		{"misspelt titlepage", "layout:\n  titelpage: { counts: true }\n", 2, 3, "titlepage"},
		{"valign belongs to the style", "layout:\n  titlepage: { valign: top }\n", 2, 16, ""},
		{"in an entry of page_layouts", "layout:\n  page_layouts:\n    wide: { titlepage: { counts: true } }\n", 3, 13, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := onlyLayoutError(t, tc.src, tc.line, tc.col, CodeUnknownKey)
			if tc.suggest != "" && !strings.Contains(e.Hint, `did you mean "`+tc.suggest+`"`) {
				t.Errorf("hint = %q, want did-you-mean %q", e.Hint, tc.suggest)
			}
		})
	}
}
