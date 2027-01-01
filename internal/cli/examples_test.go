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
	"github.com/ivan-yankov/pagemaster/internal/numbering"
	"github.com/ivan-yankov/pagemaster/internal/resolve"
)

// Tests for tasks 035, 063 and 070: the projects in examples/ are also end-to-end tests (doc 11, doc 12).
// The tests that run Typst build a copy, so nothing is written into examples/.

// example is a project in examples/ with what its PDF must have.
type example struct {
	name               string
	minPages, maxPages int
	// headings are numbers that must stand before the title of a heading of the document.
	// {appendix} stands for the word of the document's language.
	headings []string
	// equations are numbers that must stand beside a display equation.
	equations []string
	// captions are the numbers of the numbered elements with a caption, by kind and in
	// document order.
	captions map[string][]string
	// fonts are the families of assets/fonts that the tests copy into the project. Then its
	// build uses no system font, and gives no message (doc 12).
	fonts []string
	// noScheme: the example needs no scheme (doc 12).
	noScheme bool
}

var examples = []example{
	{
		name: "article", minPages: 2, maxPages: 15,
		headings:  []string{"1.", "2.", "1.1."},
		equations: []string{"(1)"},
		captions:  map[string][]string{"figure": {"1", "2"}, "table": {"1"}, "scheme": {"1"}},
	},
	{
		name: "book", minPages: 8, maxPages: 40,
		headings:  []string{"1.", "1.1.", "2.", "2.1.", "2.1.1.", "{appendix} A"}, // INV-NUM-3
		equations: []string{"(2.1)"},
		captions: map[string][]string{
			"figure": {"1.1", "2.1"}, "table": {"2.1", "A.1", "C.1"}, "scheme": {"2.1"}, // INV-NUM-3
		},
	},
	{
		// The headings have no numbers. About 6 slides.
		name: "presentation", minPages: 5, maxPages: 8,
		equations: []string{"(1)"},
		captions:  map[string][]string{"figure": {"1"}, "table": {"1"}},
		fonts:     []string{"NotoSans", "NotoSansMono"},
		noScheme:  true,
	},
}

func exampleDir(name string) string {
	return filepath.Join("..", "..", "examples", name)
}

// copyExample copies an example without the build/ that the user may have there, and adds its
// fonts.
func copyExample(t *testing.T, name string) string {
	t.Helper()
	dir := copyProject(t, exampleDir(name))
	if err := os.RemoveAll(filepath.Join(dir, buildDir)); err != nil {
		t.Fatal(err)
	}
	ex := examples[slices.IndexFunc(examples, func(ex example) bool { return ex.name == name })]
	if len(ex.fonts) == 0 {
		return dir
	}
	for _, family := range ex.fonts {
		for file, data := range readTree(t, filepath.Join(libraryDir, family)) {
			writeFile(t, filepath.Join(dir, "fonts", family, file), data)
		}
	}
	const shipped, own = "\nfonts: { paths: [fonts] }\n", "\nfonts: { paths: [fonts], ignore_system: true }\n"
	config := filepath.Join(dir, "pgm.yml")
	text := readFile(t, config)
	if strings.Count(text, shipped) != 1 {
		t.Fatalf("pgm.yml of examples/%s does not have the line %q once (D-74)", name, strings.TrimSpace(shipped))
	}
	writeFile(t, config, strings.Replace(text, shipped, own, 1))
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
// The only message allowed is a missing font, because fonts can be missing on the machine. An
// example that ignores the system fonts has its own, so it gives no message.
func buildExample(t *testing.T, dir string) string {
	t.Helper()
	pgm := checkExample(t, dir).cfg.PGM
	pdf := filepath.Join(dir, buildDir, *pgm.Output.File)
	allowed := `(?:[^\n]+: warning W-FONT-MISSING: [^\n]+\n)*`
	if *pgm.Fonts.IgnoreSystem {
		allowed = ""
	}
	wantOutput(t, build(t, ExitOK, dir), allowed)
	return pdf
}

// Acceptance: all examples build to PDF, with every font embedded and a page count in the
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

// Acceptance: the text of the PDF has the expected numbers. The pages of {toc}, {lof} and
// {lot} repeat the numbers of headings and captions, so they are left out. A caption is
// searched with its caption_sep and its text, which a reference to the element does not have.
func TestIntegrationExamplesNumbers(t *testing.T) {
	realTypst(t)
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			dir := copyExample(t, ex.name)
			checked := checkExample(t, dir)
			out := strings.Join(withoutListings(t, checked, examplePages(t, dir)), "\f")
			text := " " + oneSpace(out)

			titles := headingTitles(checked.doc)
			for _, number := range ex.headings {
				number = strings.ReplaceAll(number, "{appendix}", checked.cfg.Labels.Kinds["appendix"])
				if !slices.ContainsFunc(titles, func(title string) bool {
					return strings.Contains(text, " "+number+" "+title)
				}) {
					t.Errorf("no heading has the number %q", number)
				}
			}
			for _, number := range ex.equations {
				if !regexp.MustCompile(`(?m) {3,}` + regexp.QuoteMeta(number) + `( {3,}|$)`).MatchString(out) {
					t.Errorf("no equation has the number %q", number)
				}
			}
			captions := captionTexts(t, checked.doc)
			layout := checked.cfg.Layout.Numbering
			for _, kind := range []struct {
				name string
				sep  *string
			}{
				{"figure", layout.Figure.CaptionSep},
				{"table", layout.Table.CaptionSep},
				{"scheme", layout.Scheme.CaptionSep},
			} {
				numbers := ex.captions[kind.name]
				if kind.name == "scheme" && ex.noScheme && len(captions["scheme"]) == 0 {
					continue
				}
				if len(numbers) == 0 || len(captions[kind.name]) != len(numbers) {
					t.Errorf("the captions of kind %s are %q, want one for each of the numbers %q, at least 1",
						kind.name, captions[kind.name], numbers)
					continue
				}
				for i, number := range numbers {
					want := oneSpace(checked.cfg.Labels.Kinds[kind.name] + " " + number + *kind.sep + captions[kind.name][i])
					if !strings.Contains(text, " "+want) {
						t.Errorf("no caption starts with %q", want)
					}
				}
			}
			if t.Failed() {
				t.Logf("text:\n%s", out)
			}
		})
	}
}

// Acceptance: an example has an ordered list with a typed start number, and the PDF shows it.
// A list directly after {continue} ignores its typed number (doc 05).
func TestIntegrationExamplesListStart(t *testing.T) {
	found := map[string][]*ir.List{}
	for _, ex := range examples {
		var before ir.Node // {continue} has no children, so its list is the next node
		for _, n := range nodesOf[ir.Node](checkExample(t, exampleDir(ex.name)).doc) {
			d, _ := before.(*ir.Directive)
			if list, ok := n.(*ir.List); ok && list.Ordered && list.Start != 1 && (d == nil || d.Name != "continue") {
				found[ex.name] = append(found[ex.name], list)
			}
			before = n
		}
	}
	if len(found) == 0 {
		t.Fatal("no example has an ordered list with a typed start number other than 1, not directly after {continue}")
	}
	realTypst(t)
	for name, lists := range found {
		t.Run(name, func(t *testing.T) {
			dir := copyExample(t, name)
			patterns := checkExample(t, dir).cfg.OrderedPatterns
			text := " " + oneSpace(strings.Join(examplePages(t, dir), "\f"))
			for _, list := range lists {
				item := leadingText(t, list.Children[0])
				// The pattern depends on the nesting level; each of them shows the number.
				if !slices.ContainsFunc(patterns, func(p numbering.Pattern) bool {
					return strings.Contains(text, " "+oneSpace(p.Format(numbering.Values{N: list.Start})+" "+item))
				}) {
					t.Errorf("%s: the PDF does not have the number %d before %q:\n%s", list.Pos, list.Start, item, text)
				}
			}
		})
	}
}

// Acceptance: an example cites an entry with crossref to a parent that is not cited, and the
// bibliography shows a field of the parent that the entry does not have.
func TestIntegrationExamplesCrossref(t *testing.T) {
	type inheritance struct {
		child, parent string
		values        []string // values that only the parent has
	}
	found := map[string][]inheritance{}
	for _, ex := range examples {
		checked := checkExample(t, copyExample(t, ex.name))
		cited := map[string]bool{}
		for _, c := range nodesOf[*ir.Citation](checked.doc) {
			for _, key := range c.Keys {
				cited[key] = true
			}
		}
		entries := bibFields(checked.cfg.BibFile)
		for child, fields := range entries {
			parent := fields["crossref"]
			if !cited[child] || cited[parent] || entries[parent] == nil {
				continue
			}
			in := inheritance{child: child, parent: parent}
			for name, value := range entries[parent] {
				// A number, such as a year, can also be in a date or a page number.
				if fields[name] == "" && regexp.MustCompile(`\pL{3}`).MatchString(value) && !inOtherEntry(entries, parent, value) {
					in.values = append(in.values, value)
				}
			}
			found[ex.name] = append(found[ex.name], in)
		}
	}
	if len(found) == 0 {
		t.Fatal("no example cites an entry with crossref to an entry that is not cited")
	}
	realTypst(t)
	for name, all := range found {
		t.Run(name, func(t *testing.T) {
			dir := copyExample(t, name)
			title := checkExample(t, dir).cfg.Labels.Bibliography
			// The title is a line of its own; a running header has more text on its line.
			_, list, ok := strings.Cut(linesOneSpace(strings.Join(examplePages(t, dir), "\n")), "\n"+title+"\n")
			if !ok {
				t.Fatalf("the PDF has no line %q", title)
			}
			list = oneSpace(list)
			for _, in := range all {
				if !slices.ContainsFunc(in.values, func(value string) bool { return strings.Contains(list, value) }) {
					t.Errorf("%s: the bibliography has none of the values %q, which only its parent %s has:\n%s",
						in.child, in.values, in.parent, list)
				}
			}
		})
	}
}

// inOtherEntry tells whether an entry other than key has value in a field.
func inOtherEntry(entries map[string]map[string]string, key, value string) bool {
	for other, fields := range entries {
		for _, v := range fields {
			if other != key && strings.Contains(v, value) {
				return true
			}
		}
	}
	return false
}

// bibFields returns the fields of the entries of a .bib file by key and by name in lower
// case. A field is on one line, as in the examples.
func bibFields(src []byte) map[string]map[string]string {
	field := regexp.MustCompile(`^\s*(\w+)\s*=\s*[{"](.*)[}"]\s*,?\s*$`)
	entries, lines := resolve.BibEntries(src, "refs.bib"), strings.Split(string(src), "\n")
	all := map[string]map[string]string{}
	for i, e := range entries {
		end := len(lines)
		if i+1 < len(entries) {
			end = entries[i+1].Pos.Line - 1
		}
		fields := map[string]string{}
		for _, line := range lines[e.Pos.Line-1 : end] {
			if m := field.FindStringSubmatch(line); m != nil {
				fields[strings.ToLower(m[1])] = oneSpace(strings.NewReplacer("{", "", "}", "").Replace(m[2]))
			}
		}
		all[e.Key] = fields
	}
	return all
}

// examplePages builds the example in dir and returns the text of every page of the PDF. The
// test is skipped without pdftotext.
func examplePages(t *testing.T, dir string) []string {
	t.Helper()
	tool, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext is not installed; the text of the PDF is not checked")
	}
	// -layout keeps the space between an equation and its number, so that a citation
	// or a reference, which can look the same, is not taken for the number.
	out, err := exec.Command(tool, "-layout", "-enc", "UTF-8", buildExample(t, dir), "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(out), "\f"), "\f")
}

// withoutListings leaves out the pages of {toc}, {lof} and {lot}: from the page with the
// title of the list to the page before the next heading of the document. It fails when it
// does not find them, so that a list is never searched by mistake.
func withoutListings(t *testing.T, checked *checkedProject, pages []string) []string {
	t.Helper()
	labels := checked.cfg.Labels
	titles := map[string]string{"toc": labels.Contents, "lof": labels.ListOfFigures, "lot": labels.ListOfTables}
	listing := make([]bool, len(pages))
	nodes := nodesOf[ir.Node](checked.doc)
	for i, n := range nodes {
		d, ok := n.(*ir.Directive)
		if !ok {
			continue
		}
		listTitle, ok := titles[d.Name]
		if !ok {
			continue
		}
		if listTitle == "" {
			t.Fatalf("{%s} has no title, so its pages cannot be found", d.Name)
		}
		first := slices.IndexFunc(pages, func(page string) bool {
			return strings.Contains("\n"+linesOneSpace(page)+"\n", "\n"+listTitle+"\n")
		})
		if first < 0 {
			t.Fatalf("{%s}: no page has the title %q", d.Name, listTitle)
		}
		next := slices.IndexFunc(nodes[i:], func(n ir.Node) bool { _, ok := n.(*ir.Heading); return ok })
		if next < 0 {
			t.Fatalf("{%s}: no heading follows, so the end of the list is not known", d.Name)
		}
		title := headingTitle(nodes[i+next].(*ir.Heading))
		if title == "" {
			t.Fatalf("{%s}: the next heading is not plain text", d.Name)
		}
		// The number of the heading can be missing. An entry of a list ends with a page number.
		length := slices.IndexFunc(pages[first:], func(page string) bool {
			return regexp.MustCompile(`(?m)(^| )` + regexp.QuoteMeta(title) + `$`).MatchString(linesOneSpace(page))
		})
		if length < 1 {
			t.Fatalf("{%s}: the heading %q is not on a page after page %d, where the list starts", d.Name, title, first+1)
		}
		for page := first; page < first+length; page++ {
			listing[page] = true
		}
	}
	var rest []string
	for i, page := range pages {
		if !listing[i] {
			rest = append(rest, page)
		}
	}
	return rest
}

// oneSpace replaces every run of white space with one space.
func oneSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// linesOneSpace is oneSpace for each line of s.
func linesOneSpace(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = oneSpace(line)
	}
	return strings.Join(lines, "\n")
}

// headingTitles returns the titles of the headings that are plain text.
func headingTitles(doc *ir.Document) []string {
	var titles []string
	for _, h := range nodesOf[*ir.Heading](doc) {
		if title := headingTitle(h); title != "" {
			titles = append(titles, title)
		}
	}
	return titles
}

// headingTitle returns the title of a heading that is plain text, otherwise "".
func headingTitle(h *ir.Heading) string {
	if len(h.Children) == 1 {
		if text, ok := h.Children[0].(*ir.Text); ok {
			return oneSpace(text.Value)
		}
	}
	return ""
}

// captionTexts returns the start of the captions of the numbered elements, by kind and in
// document order.
func captionTexts(t *testing.T, doc *ir.Document) map[string][]string {
	t.Helper()
	texts := map[string][]string{}
	for _, n := range nodesOf[ir.Node](doc) {
		switch n := n.(type) {
		case *ir.Figure:
			if n.Caption != nil && !n.Attrs.Unnumbered {
				texts[n.Kind()] = append(texts[n.Kind()], leadingText(t, n.Caption))
			}
		case *ir.Table:
			if n.Caption != nil && !n.Attrs.Unnumbered {
				texts["table"] = append(texts["table"], leadingText(t, n.Caption))
			}
		}
	}
	return texts
}

// leadingText returns the first text below n, up to a change of style, a formula or the like.
func leadingText(t *testing.T, n ir.Node) string {
	t.Helper()
	for _, text := range nodesOf[*ir.Text](n) {
		if s := oneSpace(text.Value); s != "" {
			return s
		}
	}
	t.Fatalf("%s: no text", n.Position())
	return ""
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
