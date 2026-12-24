package config

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Tests for task 046, loader part: the numbering keys of layout.yml (doc 05)
// and the errors E-CFG-PATTERN and E-CFG-VALUE at the positions of doc 04,
// "Positions of numbering errors".

// codePattern is the doc 04 code of an invalid numbering pattern. It is
// spelled out here so that the test checks the constant in errors.go.
const codePattern = "E-CFG-PATTERN"

// doc05Values are the values of testdata/config/numbering/doc05.yml, which
// are also the base defaults (doc 05).
var doc05Values = map[string]any{
	"numbering.heading.levels":     []string{"{h1}.", "{h1}.{h2}.", "{h1}.{h2}.{h3}."},
	"numbering.appendix.pattern":   "{n}",
	"numbering.equation.pattern":   "({h1}.{n})",
	"numbering.equation.reset_on":  "h1",
	"numbering.figure.pattern":     "{h1}.{n}",
	"numbering.figure.reset_on":    "h1",
	"numbering.figure.caption_sep": ". ",
	"numbering.table.pattern":      "{h1}.{n}",
	"numbering.table.reset_on":     "h1",
	"numbering.table.caption_sep":  ". ",
	"numbering.scheme.pattern":     "{h1}.{n}",
	"numbering.scheme.reset_on":    "h1",
	"numbering.scheme.caption_sep": ". ",
	"numbering.list.ordered":       []string{"{n})", "{n})", "{n})"},
	"numbering.list.bullets":       []string{"●", "○", "–"},
	"layout.scope_indent":          true,
}

// layoutValue returns the value at a dotted path of yaml keys: a string, a
// bool, an int, a []string, a Length, or nil when the key is unset. A key that is
// not in the schema, or a missing entry of a map, fails the test. Looking it up by key keeps the tests independent of
// the Go field names.
func layoutValue(t *testing.T, l *Layout, path string) any {
	t.Helper()
	v := reflect.ValueOf(l)
	for _, key := range strings.Split(path, ".") {
		if v.IsNil() {
			return nil
		}
		if v.Kind() == reflect.Map {
			entry := v.MapIndex(reflect.ValueOf(key))
			if !entry.IsValid() {
				t.Errorf("%s: no entry %q", path, key)
				return nil
			}
			v = entry
			continue
		}
		f, ok := fieldByYAML(v.Elem(), key)
		if !ok {
			t.Errorf("%s: key %q is not in the schema", path, key)
			return nil
		}
		v = f
	}
	if v.IsNil() {
		return nil
	}
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.CanInt() {
		return int(v.Int())
	}
	return v.Interface()
}

func wantLayoutValues(t *testing.T, l *Layout, want map[string]any) {
	t.Helper()
	for path, w := range want {
		if got := layoutValue(t, l, path); !reflect.DeepEqual(got, w) {
			t.Errorf("%s = %#v, want %#v", path, got, w)
		}
	}
}

// writeLayout writes src to a layout.yml in a temporary directory.
func writeLayout(t *testing.T, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "layout.yml")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// loadLayoutSource loads src, which must be valid.
func loadLayoutSource(t *testing.T, src string) *Layout {
	t.Helper()
	l, err := LoadLayout(writeLayout(t, src))
	if err != nil {
		t.Fatalf("LoadLayout: %v\n%s", err, src)
	}
	return l
}

// onlyLayoutError loads src and returns its single error, checked for file,
// position, code and hint.
func onlyLayoutError(t *testing.T, src string, line, col int, code string) *Error {
	t.Helper()
	path := writeLayout(t, src)
	_, err := LoadLayout(path)
	list := errorList(t, err)
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1:\n%v\n%s", len(list), err, src)
	}
	e := list[0]
	wantAt(t, e, path, line, col, code)
	if e.Hint == "" {
		t.Error("hint is empty; every user-facing error carries a fix hint (doc 01)")
	}
	return e
}

func wantMentions(t *testing.T, e *Error, texts ...string) {
	t.Helper()
	for _, s := range texts {
		if !strings.Contains(e.Message, s) {
			t.Errorf("message %q does not mention %q", e.Message, s)
		}
	}
}

var characterInMessage = regexp.MustCompile(`character (\d+)`)

// wantCharacter checks the character named in the message; 0 means that the
// message must not name one.
func wantCharacter(t *testing.T, e *Error, want int) {
	t.Helper()
	got := 0
	if m := characterInMessage.FindStringSubmatch(e.Message); m != nil {
		got, _ = strconv.Atoi(m[1])
	}
	if got != want {
		t.Errorf("message %q names character %d, want %d (0 = none)", e.Message, got, want)
	}
}

// Acceptance: "A layout.yml with the numbering: block of doc 05 and
// layout.scope_indent loads without errors, and every value is in the decoded
// struct". The second fixture gives each key a value of its own; its bullets
// contain braces, which are literal text there (doc 05).
func TestLoadNumberingKeys(t *testing.T) {
	for _, tc := range []struct {
		file string
		want map[string]any
	}{
		{"doc05.yml", doc05Values},
		{"distinct.yml", map[string]any{
			"numbering.heading.levels":     []string{"{h1:roman}", "{h2:alpha}"},
			"numbering.appendix.pattern":   "App {n:alpha_upper}",
			"numbering.equation.pattern":   "E{n}",
			"numbering.equation.reset_on":  "never",
			"numbering.figure.pattern":     "F{n}",
			"numbering.figure.reset_on":    "never",
			"numbering.figure.caption_sep": " f ",
			"numbering.table.pattern":      "T{n}",
			"numbering.table.reset_on":     "h1",
			"numbering.table.caption_sep":  " t ",
			"numbering.scheme.pattern":     "S{n}",
			"numbering.scheme.reset_on":    "never",
			"numbering.scheme.caption_sep": " s ",
			"numbering.list.ordered":       []string{"{n:roman}.", "{n:alpha})"},
			"numbering.list.bullets":       []string{"{", "}", "{x}", "{n:greek}"},
			"layout.scope_indent":          false,
		}},
	} {
		t.Run(tc.file, func(t *testing.T) {
			l, err := LoadLayout(fixture("numbering", tc.file))
			if err != nil {
				t.Fatalf("LoadLayout: %v", err)
			}
			wantLayoutValues(t, l, tc.want)
		})
	}
}

// TestCaptionSepIsLiteral: braces have no meaning in caption_sep (doc 05).
func TestCaptionSepIsLiteral(t *testing.T) {
	for _, kind := range []string{"figure", "table", "scheme"} {
		for _, sep := range []string{"{", "}", "{x}", "", " – "} {
			l := loadLayoutSource(t, "numbering:\n  "+kind+": { caption_sep: '"+sep+"' }\n")
			wantLayoutValues(t, l, map[string]any{"numbering." + kind + ".caption_sep": sep})
		}
	}
}

// TestNumberingNullIsUnset: a null key counts as not set (doc 04, "Files"),
// so it is neither an empty list nor an invalid pattern.
func TestNumberingNullIsUnset(t *testing.T) {
	l := loadLayoutSource(t, `layout: { scope_indent: null }
numbering:
  heading: { levels: null }
  appendix: { pattern: ~ }
  equation: { pattern: null, reset_on: null }
  figure: { pattern: , reset_on: ~, caption_sep: null }
  table:
  scheme: null
  list: { ordered: null, bullets: ~ }
`)
	want := map[string]any{}
	for path := range doc05Values {
		want[path] = nil
	}
	wantLayoutValues(t, l, want)
}

// patternKeys lists every key that holds a pattern. src has one %s for the
// YAML value of the pattern under test, which starts at line:col.
var patternKeys = []struct {
	key, src  string
	line, col int
}{
	{"numbering.heading.levels[0]", "numbering:\n  heading:\n    levels: [%s]\n", 3, 14},
	{"numbering.heading.levels[2]", "numbering:\n  heading:\n    levels:\n      - \"{h1}.\"\n      - \"{h2}.\"\n      - %s\n", 6, 9},
	{"numbering.heading.levels[5]", "numbering:\n  heading:\n    levels: [a, b, c, d, e, %s]\n", 3, 29},
	{"numbering.appendix.pattern", "numbering:\n  appendix: { pattern: %s }\n", 2, 24},
	{"numbering.equation.pattern", "numbering:\n  equation: { pattern: %s, reset_on: h1 }\n", 2, 24},
	{"numbering.figure.pattern", "numbering:\n  figure:\n    pattern: %s\n", 3, 14},
	{"numbering.table.pattern", "numbering:\n  table: { pattern: %s }\n", 2, 21},
	// Columns count characters: two Cyrillic letters before the value.
	{"numbering.scheme.pattern", "numbering:\n  scheme: { caption_sep: \"жю\", pattern: %s }\n", 2, 41},
	{"numbering.list.ordered[0]", "numbering:\n  list:\n    ordered: [%s]\n", 3, 15},
	{"numbering.list.ordered[1]", "numbering:\n  list:\n    ordered:\n      - \"{n})\"\n      - %s\n", 5, 9},
}

// Acceptance: "Table test: an unknown token, an unknown number style and an
// unbalanced { and }, for each key that holds a pattern (list items included),
// give the doc 04 code at the doc 04 position; the message names the key, the
// pattern and the character inside it".
func TestPatternErrorsPerKey(t *testing.T) {
	for _, bad := range []struct {
		name, pattern string
		char          int // 1-based, counted in characters
	}{
		{"unknown token", "({n}.{x})", 6},
		{"unknown style", "{n}.{n:greek}", 5},
		{"unclosed brace", "({n}.{n", 6},
		{"lone close brace", "{n}}", 4},
		{"non-ASCII before the error", "№ – {x}{n}", 5},
		{"upper-case token", "{N}", 1},
		{"space in token", "{ n }", 1},
		{"upper-case style", "{n:Roman}", 1},
		{"only the first problem", "{n}{a}{b}", 4},
	} {
		for _, k := range patternKeys {
			t.Run(bad.name+"/"+k.key, func(t *testing.T) {
				src := strings.Replace(k.src, "%s", `"`+bad.pattern+`"`, 1)
				e := onlyLayoutError(t, src, k.line, k.col, codePattern)
				wantMentions(t, e, k.key, bad.pattern)
				wantCharacter(t, e, bad.char)
			})
		}
	}
}

// TestPatternErrorQuoting: the position is the opening quote (or the first
// character of a plain value), and the character counts in the decoded
// pattern, so escapes do not shift it (doc 04).
func TestPatternErrorQuoting(t *testing.T) {
	for _, tc := range []struct {
		name, value, pattern string
		char                 int
	}{
		{"double quotes", `"a {x}"`, "a {x}", 3},
		{"single quotes", `'a {x}'`, "a {x}", 3},
		{"plain", `a {x}`, "a {x}", 3},
		{"escape", `"\u2116 {x}"`, "№ {x}", 3},
		{"doubled single quote", `'it''s {x}'`, "it's {x}", 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := onlyLayoutError(t, "numbering:\n  figure:\n    pattern: "+tc.value+"\n", 3, 14, codePattern)
			wantMentions(t, e, "numbering.figure.pattern", tc.pattern)
			wantCharacter(t, e, tc.char)
		})
	}
}

// Acceptance: "An appendix pattern without {n} [...] give the doc 04 code and
// position". A missing {n} has no character (doc 04).
func TestAppendixPatternNeedsN(t *testing.T) {
	for _, pattern := range []string{"", "Appendix", "{h1}.", "n"} {
		t.Run(pattern, func(t *testing.T) {
			e := onlyLayoutError(t, "numbering:\n  appendix: { pattern: \""+pattern+"\" }\n", 2, 24, codePattern)
			wantMentions(t, e, "numbering.appendix.pattern", pattern, "{n}")
			wantCharacter(t, e, 0)
		})
	}
	t.Run("not required elsewhere", func(t *testing.T) {
		loadLayoutSource(t, `numbering:
  heading: { levels: [""] }
  equation: { pattern: "(*)" }
  figure: { pattern: "{h1}" }
  list: { ordered: ["-"] }
`)
	})
}

// Acceptance: "Empty lists and {hK} tokens in list.ordered are handled as doc
// 05 says", token part: only {n} is allowed there, with any number style.
func TestOrderedListTokens(t *testing.T) {
	for _, tc := range []struct {
		pattern string
		char    int
	}{
		{"{h1}", 1}, {"{h2}", 1}, {"{h3}", 1}, {"{h4}", 1}, {"{h5}", 1}, {"{h6}", 1},
		{"№ {n}.{h1:roman})", 7},
		{"{h1}{x}", 1},
		{"{x}{h1}", 1},
	} {
		t.Run(tc.pattern, func(t *testing.T) {
			e := onlyLayoutError(t, "numbering:\n  list: { ordered: [\"{n})\", \""+tc.pattern+"\"] }\n", 2, 29, codePattern)
			wantMentions(t, e, "numbering.list.ordered[1]", tc.pattern)
			wantCharacter(t, e, tc.char)
		})
	}
	t.Run("every style of n", func(t *testing.T) {
		loadLayoutSource(t, `numbering: { list: { ordered: ["{n}", "{n:arabic}", "{n:roman}", "{n:roman_lower}", "{n:alpha}", "{n:alpha_upper}"] } }`)
	})
}

// Acceptance: "Empty lists [...] are handled as doc 05 says", loader part:
// the error is at the start of the list. An empty levels is allowed and is
// not the same as an unset one.
func TestEmptyNumberingLists(t *testing.T) {
	for _, tc := range []struct {
		key, src  string
		line, col int
	}{
		{"numbering.list.ordered", "numbering:\n  list: { ordered: [] }\n", 2, 20},
		{"numbering.list.bullets", "numbering:\n  list:\n    bullets: []\n", 3, 14},
	} {
		t.Run(tc.key, func(t *testing.T) {
			wantMentions(t, onlyLayoutError(t, tc.src, tc.line, tc.col, CodeValue), tc.key)
		})
	}
	t.Run("levels", func(t *testing.T) {
		l := loadLayoutSource(t, "numbering: { heading: { levels: [] } }\n")
		wantLayoutValues(t, l, map[string]any{"numbering.heading.levels": []string{}})
	})
}

// Acceptance: "a reset_on other than h1 or never [...] give the doc 04 code
// and position".
func TestResetOnValues(t *testing.T) {
	for _, tc := range []struct {
		kind string
		col  int // of the value
	}{{"equation", 25}, {"figure", 23}, {"table", 22}, {"scheme", 23}} {
		for _, bad := range []string{"h2", "H1", "", "always"} {
			t.Run(tc.kind+"/"+bad, func(t *testing.T) {
				e := onlyLayoutError(t, "numbering:\n  "+tc.kind+": { reset_on: \""+bad+"\" }\n", 2, tc.col, CodeValue)
				wantMentions(t, e, "numbering."+tc.kind+".reset_on", bad)
			})
		}
		for _, good := range []string{"h1", "never"} {
			l := loadLayoutSource(t, "numbering:\n  "+tc.kind+": { reset_on: "+good+" }\n")
			wantLayoutValues(t, l, map[string]any{"numbering." + tc.kind + ".reset_on": good})
		}
	}
}

// TestINV_NUM_13 (configuration side) covers the acceptance item "seven
// heading levels [...]; six levels are accepted". There is one error, at the
// seventh item; the patterns from there on are not checked (doc 04). What the
// levels mean for a document is in TestHeadingLevelsFromYAML.
func TestINV_NUM_13(t *testing.T) {
	const six = `"{h1}", "{h2}", "{h3}", "{h4}", "{h5}", "{h6}"`
	t.Run("six", func(t *testing.T) {
		l := loadLayoutSource(t, "numbering:\n  heading:\n    levels: ["+six+"]\n")
		wantLayoutValues(t, l, map[string]any{
			"numbering.heading.levels": []string{"{h1}", "{h2}", "{h3}", "{h4}", "{h5}", "{h6}"},
		})
	})
	for _, tc := range []struct{ name, rest string }{
		{"seven", `"{n}"`},
		{"seventh is not a valid pattern", `"{h7}"`},
		{"nine, one error per list", `"{h7}", "{", "}"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 13 characters before the list, "[", six items of 6 characters
			// with ", " after each: the seventh starts at column 62.
			e := onlyLayoutError(t, "numbering:\n  heading:\n    levels: ["+six+", "+tc.rest+"]\n", 3, 62, CodeValue)
			wantMentions(t, e, "numbering.heading.levels")
		})
	}
}

// Acceptance: "Wrong types are E-CFG-TYPE (for example levels: "{h1}." and
// scope_indent: 1)". An unquoted {n} is a YAML mapping, an easy mistake.
func TestNumberingWrongTypes(t *testing.T) {
	for _, tc := range []struct {
		key, src  string
		line, col int
	}{
		{"numbering.heading.levels", "numbering:\n  heading: { levels: \"{h1}.\" }\n", 2, 22},
		{"numbering.heading.levels[1]", "numbering:\n  heading: { levels: [\"{h1}\", 2] }\n", 2, 31},
		{"layout.scope_indent", "layout:\n  scope_indent: 1\n", 2, 17},
		{"layout.scope_indent", "layout:\n  scope_indent: \"true\"\n", 2, 17},
		{"numbering.appendix", "numbering:\n  appendix: \"{n}\"\n", 2, 13},
		{"numbering.figure.pattern", "numbering:\n  figure: { pattern: {n} }\n", 2, 22},
		{"numbering.equation.pattern", "numbering:\n  equation: { pattern: 5 }\n", 2, 24},
		{"numbering.table.reset_on", "numbering:\n  table: { reset_on: false }\n", 2, 22},
		{"numbering.scheme.caption_sep", "numbering:\n  scheme: { caption_sep: 1 }\n", 2, 26},
		{"numbering.list.ordered", "numbering:\n  list: { ordered: \"{n})\" }\n", 2, 20},
		{"numbering.list.ordered[0]", "numbering:\n  list: { ordered: [1] }\n", 2, 21},
		{"numbering.list.bullets", "numbering:\n  list: { bullets: \"-\" }\n", 2, 20},
		{"numbering.list.bullets[1]", "numbering:\n  list: { bullets: [\"-\", 2] }\n", 2, 26},
	} {
		t.Run(tc.key, func(t *testing.T) {
			wantMentions(t, onlyLayoutError(t, tc.src, tc.line, tc.col, CodeType), tc.key)
		})
	}
}

// TestINV_CFG_1_NumberingKeys covers INV-CFG-1 for the new groups and the
// acceptance item "a misspelt key such as reset_no is E-CFG-UNKNOWN-KEY with a
// hint". TestINV_CFG_1 covers the other files.
func TestINV_CFG_1_NumberingKeys(t *testing.T) {
	for _, tc := range []struct {
		key, src  string
		line, col int
		suggest   string // "" = only a hint is required
	}{
		{"reset_no", "numbering:\n  figure: { reset_no: h1 }\n", 2, 13, "reset_on"},
		{"levls", "numbering:\n  heading: { levls: [] }\n", 2, 14, "levels"},
		{"patern", "numbering:\n  appendix: { patern: \"{n}\" }\n", 2, 15, "pattern"},
		{"equatoin", "numbering:\n  equatoin: { pattern: \"{n}\" }\n", 2, 3, "equation"},
		{"orderd", "numbering:\n  list: { orderd: [] }\n", 2, 11, "ordered"},
		{"scope_indnt", "layout:\n  scope_indnt: true\n", 2, 3, "scope_indent"},
		// Keys that exist in another group only (doc 05).
		{"caption_sep", "numbering:\n  equation: { caption_sep: \".\" }\n", 2, 15, ""},
		{"reset_on", "numbering:\n  appendix: { reset_on: h1 }\n", 2, 15, ""},
	} {
		t.Run(tc.key, func(t *testing.T) {
			e := onlyLayoutError(t, tc.src, tc.line, tc.col, CodeUnknownKey)
			wantMentions(t, e, tc.key)
			if tc.suggest != "" && !strings.Contains(e.Hint, `did you mean "`+tc.suggest+`"`) {
				t.Errorf("hint = %q, want did-you-mean %q", e.Hint, tc.suggest)
			}
		})
	}
}

// Acceptance: "Several errors in one layout.yml are reported together, in
// order of position". The keys are not in schema order, and several errors
// share a line.
func TestNumberingErrorsCollected(t *testing.T) {
	path := fixture("numbering", "many-errors.yml")
	_, err := LoadLayout(path)
	list := errorList(t, err)
	want := []struct {
		line, col int
		code      string
	}{
		{3, 23, codePattern},    // {h1} in list.ordered
		{4, 14, CodeValue},      // empty bullets
		{5, 13, CodeUnknownKey}, // reset_no
		{5, 37, CodeValue},      // reset_on: h2
		{5, 50, codePattern},    // unclosed brace
		{6, 24, codePattern},    // appendix without {n}
		{8, 23, codePattern},    // {x} in the second level
		{8, 30, CodeType},       // number as the third level
		{8, 57, CodeValue},      // seventh level; {y} and {z} are not checked
		{10, 17, CodeType},      // scope_indent: 1
	}
	if len(list) != len(want) {
		t.Fatalf("got %d errors, want %d:\n%v", len(list), len(want), err)
	}
	for i, w := range want {
		wantAt(t, list[i], path, w.line, w.col, w.code)
	}
}
