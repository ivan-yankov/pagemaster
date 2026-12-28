package config

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Helpers of the tests for task 058 (page_limits_test.go, page_limits_positions_test.go).

// mark stands before the place of an expected error in a source; two marks are two errors at
// one place.
const mark = "§"

// cutMarks returns src without the marks, and "line:col" of each one. Columns count characters
// (doc 01, Error policy).
func cutMarks(src string) (clean string, at []string) {
	line, col := 1, 1
	var b strings.Builder
	for _, r := range src {
		if string(r) == mark {
			at = append(at, fmt.Sprintf("%d:%d", line, col))
			continue
		}
		b.WriteRune(r)
		col++
		if r == '\n' {
			line, col = line+1, 1
		}
	}
	return b.String(), at
}

// layerFiles are the sources of layout.yml and styles.yml of the template and the project, with
// marks. The keys are template/layout, template/styles, project/layout and project/styles.
type layerFiles map[string]string

// write writes the files, and returns a function that loads them and the wanted errors as
// "file:line:col CODE".
func (f layerFiles) write(t *testing.T) (load func() (template, project Layer), want []string) {
	t.Helper()
	dir := t.TempDir()
	path := func(key string) string { return filepath.Join(dir, strings.ReplaceAll(key, "/", "-")+".yml") }
	for key, src := range f {
		clean, at := cutMarks(src)
		if err := os.WriteFile(path(key), []byte(clean), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, pos := range at {
			want = append(want, path(key)+":"+pos+" "+CodeValue)
		}
	}
	layer := func(name string) (l Layer) {
		var err error
		if _, ok := f[name+"/layout"]; ok {
			if l.Layout, err = LoadLayout(path(name + "/layout")); err != nil {
				t.Fatalf("the loader must accept the file, the error is found after the merge: %v", err)
			}
		}
		if _, ok := f[name+"/styles"]; ok {
			if l.Styles, err = LoadStyles(path(name + "/styles")); err != nil {
				t.Fatal(err)
			}
		}
		return l
	}
	slices.Sort(want)
	return func() (Layer, Layer) { return layer("template"), layer("project") }, want
}

// resolve resolves the files, checks the codes and positions of all errors, and returns them.
func (f layerFiles) resolve(t *testing.T) Errors {
	t.Helper()
	load, want := f.write(t)
	_, err := Resolve(load())
	var list Errors
	if err != nil {
		list = errorList(t, err)
	}
	var got []string
	for _, e := range list {
		got = append(got, fmt.Sprintf("%s:%d:%d %s", e.File, e.Line, e.Col, e.Code))
		if e.Hint == "" || strings.Contains(e.Hint, "\n") {
			t.Errorf("hint = %q, want one line (doc 01)", e.Hint)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("got  %q\nwant %q\nmessages:\n%v", got, want, list)
	}
	return list
}

var numbers = regexp.MustCompile(`\b\d+(?:\.\d+)?(?:pt|mm|cm|in|em)?\b`)

// lengthsIn and integersIn return the lengths, in pt, and the whole numbers without a unit in a
// message or a hint.
func lengthsIn(text string, bodyPt float64) (out []Length) {
	for _, s := range numbers.FindAllString(text, -1) {
		if l, err := ParseLength(s); err == nil {
			out = append(out, toPt(l, bodyPt))
		}
	}
	return out
}

func integersIn(text string) (out []int) {
	for _, s := range numbers.FindAllString(text, -1) {
		if n, err := strconv.Atoi(s); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// names reports whether text has the length l in any unit, rounded or not.
func names(text string, l string, bodyPt float64) bool {
	want, err := ParseLength(l)
	if err != nil {
		panic(err)
	}
	return slices.ContainsFunc(lengthsIn(text, bodyPt), func(got Length) bool {
		return math.Abs(got.Value-toPt(want, bodyPt).Value) < 0.15 // half of 0.1mm
	})
}

// setLength sets key, for example page.width, in the document's own layout or in an entry.
func setLength(l *Layout, entry, key string, v Length) {
	page, margins := &l.Page, &l.Margins
	if entry != "" {
		e := entryOf(l, entry)
		page, margins = &e.Page, &e.Margins
	}
	if *page == nil {
		*page = &Page{}
	}
	if *margins == nil {
		*margins = &Margins{}
	}
	*map[string]**Length{
		"width": &(*page).Width, "height": &(*page).Height, "left": &(*margins).Left,
		"right": &(*margins).Right, "top": &(*margins).Top, "bottom": &(*margins).Bottom,
	}[key] = &v
}

func setColumns(l *Layout, entry string, n int) {
	if entry != "" {
		entryOf(l, entry).Columns = &n
		return
	}
	if l.Layout == nil {
		l.Layout = &Offsets{}
	}
	l.Layout.Columns = &n
}

// entryOf returns the entry of page_layouts called name, which it adds when it is missing.
func entryOf(l *Layout, name string) *PageLayout {
	if l.Layout == nil {
		l.Layout = &Offsets{}
	}
	if l.Layout.PageLayouts == nil {
		l.Layout.PageLayouts = map[string]*PageLayout{}
	}
	if l.Layout.PageLayouts[name] == nil {
		l.Layout.PageLayouts[name] = &PageLayout{}
	}
	return l.Layout.PageLayouts[name]
}

// wantHintWorks applies the hint of the only error of f in the project: a number of columns, or
// a length for a key that the hint names. One of these changes must remove the error, and every
// number of columns must. entry is the layout of the error, "" for the document's own.
func (f layerFiles) wantHintWorks(t *testing.T, hint, axis, entry string, bodyPt float64) {
	t.Helper()
	load, _ := f.write(t)
	works := func(change func(*Layer)) bool {
		template, project := load()
		if project.Layout == nil {
			project.Layout = &Layout{}
		}
		change(&project)
		_, err := Resolve(template, project)
		return err == nil
	}
	low, high, size := "left", "right", "width"
	if axis == "height" {
		low, high, size = "top", "bottom", "height"
	}
	ok := false
	if axis == "columns" {
		for _, n := range integersIn(hint) {
			if !works(func(l *Layer) { setColumns(l.Layout, entry, n) }) {
				t.Errorf("hint %q: %d columns do not remove the error", hint, n)
			}
			ok = true
		}
	}
	has := func(words ...string) bool {
		return !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(hint, w) })
	}
	for _, l := range lengthsIn(hint, bodyPt) {
		set := func(keys []string, v Length) bool {
			return works(func(p *Layer) {
				for _, key := range keys {
					setLength(p.Layout, entry, key, v)
				}
			})
		}
		half := Length{Value: l.Value / 2, Unit: l.Unit}
		ok = ok || has(size) && set([]string{size}, l) || has(low) && set([]string{low}, l) || has(high) && set([]string{high}, l) ||
			(has("margin") || has(low, high)) && (set([]string{low, high}, l) || set([]string{low, high}, half)) ||
			has("font.size") && works(func(p *Layer) {
				if p.Styles == nil {
					p.Styles = &Styles{Styles: map[string]*Style{}}
				}
				p.Styles.Styles["body"] = &Style{Font: &Font{Size: &l}}
			})
	}
	if !ok {
		t.Errorf("hint %q names no value that removes the error", hint)
	}
}
