package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/emit"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for task 035: the projects in examples/ are also end-to-end tests (doc 11, doc 12).
// The tests that run Typst build a copy, so nothing is written into examples/.

// example is a project in examples/ with what its PDF must have.
type example struct {
	name               string
	minPages, maxPages int
	// headings are numbers that must stand before the title of a heading of the document.
	headings []string
	// equations are numbers that must stand beside a display equation.
	equations []string
	// text has regular expressions for the text of the PDF, with every run of white space
	// replaced by one space. {figure}, {table} and {appendix} stand for the words of the
	// document's language.
	text []string
}

var examples = []example{
	{
		name: "article", minPages: 2, maxPages: 15,
		headings:  []string{"1.", "2.", "1.1."},
		equations: []string{"(1)"},
		text:      []string{`{figure} 1\b`, `{table} 1\b`},
	},
	{
		name: "book", minPages: 8, maxPages: 40,
		headings:  []string{"1.", "1.1.", "2.", "2.1.", "2.1.1."},
		equations: []string{"(2.1)"},
		text: []string{
			`{figure} [1-9]\.1\b`, `{table} 2\.1\b`,
			`{appendix} A\b`, `{table} A\.1\b`, // INV-NUM-3
		},
	},
}

func exampleDir(name string) string {
	return filepath.Join("..", "..", "examples", name)
}

// copyExample copies an example without the build/ that the user may have there.
func copyExample(t *testing.T, name string) string {
	t.Helper()
	dir := copyProject(t, exampleDir(name))
	if err := os.RemoveAll(filepath.Join(dir, buildDir)); err != nil {
		t.Fatal(err)
	}
	return dir
}

// checkExample runs the stages before the emitter. An example gives no message at all.
func checkExample(t *testing.T, dir string) *checkedProject {
	t.Helper()
	checked, diags, err := checkProject(dir, resolve.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range diags {
		t.Errorf("%s", d)
	}
	if len(diags) > 0 {
		t.Fatalf("%s: pgm check gives messages, want none", dir)
	}
	return checked
}

// emitExample returns the generated files by name.
func emitExample(t *testing.T, dir string) map[string]string {
	t.Helper()
	checked := checkExample(t, dir)
	out, err := emit.Typst(checked.doc, checked.cfg, checked.result)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range out.Files {
		files[f.Name] = string(f.Data)
	}
	return files
}

// buildExample builds the example in dir with the real Typst and returns the path of the PDF.
// The only message allowed is a missing font, because fonts can be missing on the machine.
func buildExample(t *testing.T, dir string) string {
	t.Helper()
	pdf := filepath.Join(dir, buildDir, *checkExample(t, dir).cfg.PGM.Output.File)
	wantOutput(t, build(t, ExitOK, dir), `(?:[^\n]+: warning W-FONT-MISSING: [^\n]+\n)*`)
	return pdf
}

// Acceptance: both examples build to PDF, with every font embedded and a page count in the
// expected range (doc 12).
func TestIntegrationExamples(t *testing.T) {
	realTypst(t)
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			pdf, err := os.ReadFile(buildExample(t, copyExample(t, ex.name)))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(string(pdf), "%PDF-") {
				t.Fatalf("the output starts with %.8q, want a PDF", pdf)
			}
			// A font that is only named has a descriptor without a font file.
			descriptors := len(regexp.MustCompile(`/Type\s*/FontDescriptor\b`).FindAll(pdf, -1))
			files := len(regexp.MustCompile(`/FontFile[23]?\s+\d+\s+\d+\s+R\b`).FindAll(pdf, -1))
			if descriptors == 0 || files != descriptors {
				t.Errorf("%d font descriptors and %d embedded font files, want the same number, at least 1", descriptors, files)
			}
			pages := len(regexp.MustCompile(`/Type\s*/Page\b`).FindAll(pdf, -1))
			if pages < ex.minPages || pages > ex.maxPages {
				t.Errorf("%d pages, want %d to %d", pages, ex.minPages, ex.maxPages)
			}
		})
	}
}

// Acceptance: the text of the PDF has the expected numbers.
func TestIntegrationExamplesNumbers(t *testing.T) {
	realTypst(t)
	tool, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext is not installed; the numbers in the PDF are not checked")
	}
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			dir := copyExample(t, ex.name)
			checked := checkExample(t, dir)
			// -layout keeps the space between an equation and its number, so that a citation
			// or a reference, which can look the same, is not taken for the number.
			out, err := exec.Command(tool, "-layout", "-enc", "UTF-8", buildExample(t, dir), "-").Output()
			if err != nil {
				t.Fatal(err)
			}
			text := strings.Join(strings.Fields(string(out)), " ")

			titles := headingTitles(checked.doc)
			for _, number := range ex.headings {
				if !slices.ContainsFunc(titles, func(title string) bool {
					return strings.Contains(" "+text, " "+number+" "+title)
				}) {
					t.Errorf("no heading has the number %q", number)
				}
			}
			for _, number := range ex.equations {
				if !regexp.MustCompile(`(?m) {3,}` + regexp.QuoteMeta(number) + `( {3,}|$)`).Match(out) {
					t.Errorf("no equation has the number %q", number)
				}
			}
			var words []string
			for kind, word := range checked.cfg.Labels.Kinds {
				words = append(words, "{"+kind+"}", regexp.QuoteMeta(word))
			}
			for _, want := range ex.text {
				want = strings.NewReplacer(words...).Replace(want)
				if !regexp.MustCompile(want).MatchString(text) {
					t.Errorf("the text of the PDF does not match %q", want)
				}
			}
			if t.Failed() {
				t.Logf("text:\n%s", out)
			}
		})
	}
}

// headingTitles returns the titles of the headings that are plain text.
func headingTitles(doc *ir.Document) []string {
	var titles []string
	ir.Walk(doc, func(n ir.Node) bool {
		if h, ok := n.(*ir.Heading); ok && len(h.Children) == 1 {
			if text, ok := h.Children[0].(*ir.Text); ok {
				titles = append(titles, strings.Join(strings.Fields(text.Value), " "))
			}
		}
		return true
	})
	return titles
}

// Acceptance: the generated Typst equals the golden files, and two runs give the same files.
func TestGoldenExamples(t *testing.T) {
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			first, second := emitExample(t, copyExample(t, ex.name)), emitExample(t, copyExample(t, ex.name))
			wantSameFiles(t, first, second)
			if t.Failed() {
				return // never a golden file from output that is not stable
			}
			for _, name := range []string{"body.typ", "resolved.typ"} {
				got, ok := first[name]
				if !ok {
					t.Fatalf("%s is not generated", name)
				}
				compareExampleGolden(t, filepath.Join("..", "..", "testdata", "golden", "examples", ex.name, name), got)
			}
		})
	}
}

// INV-ARCH-1, D-37: two builds of an example give the same files, also the same bytes of the
// PDF, wherever the project is and whatever the date is.
func TestINV_ARCH_1_Examples(t *testing.T) {
	realTypst(t)
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			var builds []map[string]string
			for _, epoch := range []string{"1", "1000000000"} {
				t.Setenv("SOURCE_DATE_EPOCH", epoch)
				pdf := buildExample(t, copyExample(t, ex.name))
				if !isFile(pdf) {
					t.Fatalf("there is no %s", pdf)
				}
				builds = append(builds, readTree(t, filepath.Dir(pdf)))
			}
			wantSameFiles(t, builds[0], builds[1])
		})
	}
}

// Acceptance: every directive and every kind of numbering is used in at least one example. The
// names come from the code, so a new one fails here until an example has it. The parsed
// document is searched, so a directive shown in code does not count.
func TestExamplesCoverage(t *testing.T) {
	directives, kinds := map[string]bool{}, map[string]bool{}
	for _, ex := range examples {
		collectUsed(checkExample(t, exampleDir(ex.name)).doc, directives, kinds)
	}
	for _, tc := range []struct {
		what string
		want []string
		used map[string]bool
	}{
		{"directive", knownDirectives(t), directives},
		{"kind of numbering", numberingKinds(t), kinds},
	} {
		for _, name := range tc.want {
			if !tc.used[name] {
				t.Errorf("no example has the %s %q", tc.what, name)
			}
		}
	}
}

// collectUsed adds the names of the directives in doc, and the keys of `numbering` in
// layout.yml whose numbers doc shows. An element with {-} shows none.
func collectUsed(doc *ir.Document, directives, kinds map[string]bool) {
	inAppendix := false
	ir.Walk(doc, func(n ir.Node) bool {
		switch n := n.(type) {
		case *ir.Directive:
			directives[n.Name] = true
			inAppendix = inAppendix || n.Name == "appendix"
		case *ir.Heading:
			kind := "heading"
			if inAppendix && n.Level == 1 {
				kind = "appendix"
			}
			kinds[kind] = kinds[kind] || !n.Attrs.Unnumbered
		case *ir.MathDisplay:
			kinds["equation"] = kinds["equation"] || !n.Attrs.Unnumbered
		case *ir.Figure:
			kinds[n.Kind()] = kinds[n.Kind()] || !n.Attrs.Unnumbered
		case *ir.Table:
			kinds["table"] = kinds["table"] || !n.Attrs.Unnumbered
		case *ir.List:
			kinds["list"] = kinds["list"] || n.Ordered
		}
		return true
	})
}

// knownDirectives returns the names in the registry of internal/md. The registry is not
// exported; the hint for an unknown directive lists it.
func knownDirectives(t *testing.T) []string {
	t.Helper()
	_, err := md.ParseFiles([]md.File{{Name: "x.md", Src: []byte("{no-such-directive}\n")}})
	var errs config.Errors
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Code != md.CodeDirective {
		t.Fatalf("an unknown directive gives %v, want one %s", err, md.CodeDirective)
	}
	list, ok := strings.CutPrefix(errs[0].Hint, "use one of: ")
	names := strings.Split(list, ", ")
	if !ok || !slices.Contains(names, "pagebreak") {
		t.Fatalf("the hint %q does not list the directives", errs[0].Hint)
	}
	return names
}

// numberingKinds returns the keys of `numbering` in layout.yml, from the schema.
func numberingKinds(t *testing.T) []string {
	t.Helper()
	var keys []string
	schema := reflect.TypeOf(config.Numbering{})
	for i := range schema.NumField() {
		if key, _, _ := strings.Cut(schema.Field(i).Tag.Get("yaml"), ","); key != "" {
			keys = append(keys, key)
		}
	}
	if !slices.Contains(keys, "heading") {
		t.Fatalf("the keys of numbering are %q, want heading among them", keys)
	}
	return keys
}

// wantSameFiles compares two sets of files by name and content.
func wantSameFiles(t *testing.T, a, b map[string]string) {
	t.Helper()
	for name, data := range a {
		if other, ok := b[name]; !ok || other != data {
			t.Errorf("%s differs between two runs", name)
		}
	}
	for name := range b {
		if _, ok := a[name]; !ok {
			t.Errorf("%s is only in the second run", name)
		}
	}
}

// compareExampleGolden compares got with the golden file path, or rewrites the file when
// -update is set.
func compareExampleGolden(t *testing.T, path, got string) {
	t.Helper()
	if *update {
		writeFile(t, path, got)
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden file missing: %v (review the output, then run go test ./internal/cli -run TestGoldenExamples -update)", err)
	}
	if got != string(want) {
		t.Errorf("output differs from %s\ngot:\n%s\nwant:\n%s", path, got, want)
	}
}
