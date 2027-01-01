package cli

import (
	"fmt"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/ivan-yankov/pagemaster/internal/config"
	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/project"
)

// Tests for task 033: the files of a new project (doc 11, "Structure created by ..."; D-54).

// wantMetadata checks the keys of pgm.yml that the arguments set. An empty author means that
// the key is null.
func wantMetadata(t *testing.T, dir, name, title, author, language string) {
	t.Helper()
	pgm, err := config.LoadPGM(filepath.Join(dir, "pgm.yml"))
	if err != nil {
		t.Errorf("pgm.yml: %v", err)
		return
	}
	for _, v := range []struct {
		key  string
		got  *string
		want string
	}{{"name", pgm.Name, name}, {"title", pgm.Title, title}, {"language", pgm.Language, language}} {
		if v.got == nil || *v.got != v.want {
			t.Errorf("%s = %s, want %q", v.key, deref(v.got), v.want)
		}
	}
	var want []string
	if author != "" {
		want = []string{author}
	}
	if !slices.Equal(pgm.Author, want) {
		t.Errorf("author = %q, want %q", pgm.Author, want)
	}
}

func deref(s *string) string {
	if s == nil {
		return "not set"
	}
	return `"` + *s + `"`
}

// yamlRoot returns the top-level keys of a YAML file, in order.
func yamlRoot(t *testing.T, src string) (keys []*yaml.Node) {
	t.Helper()
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		t.Fatalf("the file is not a mapping:\n%s", src)
	}
	for i := 0; i < len(doc.Content[0].Content); i += 2 {
		keys = append(keys, doc.Content[0].Content[i])
	}
	return keys
}

// yamlValue returns the value of a top-level key.
func yamlValue(t *testing.T, src, key string) *yaml.Node {
	t.Helper()
	var doc map[string]yaml.Node
	if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
		t.Fatal(err)
	}
	v, ok := doc[key]
	if !ok {
		t.Fatalf("there is no key %q in:\n%s", key, src)
	}
	return &v
}

// INV-INIT-5: the YAML files have short English comments for each top-level key, on the line of the
// key or directly above it, and a pointer to the user guide.
func TestINV_INIT_5(t *testing.T) {
	t.Parallel()
	comment := regexp.MustCompile(`(?:^|\s)#\s*(\S.*)$`)
	guide := regexp.MustCompile(`(?i)docs/user|user guide`)
	for _, typ := range initTypes {
		doc := filepath.Join(newRoot(t), "doc")
		initOK(t, typ, doc)
		for _, file := range []string{"pgm.yml", layoutFile, stylesFile} {
			t.Run(typ+"/"+file, func(t *testing.T) {
				src := readTree(t, doc)[file]
				lines := strings.Split(src, "\n")
				for _, key := range yamlRoot(t, src) {
					own := comment.MatchString(lines[key.Line-1])
					above := key.Line > 1 && strings.HasPrefix(lines[key.Line-2], "#") && comment.MatchString(lines[key.Line-2])
					if !own && !above {
						t.Errorf("line %d: no comment explains the key %q", key.Line, key.Value)
					}
				}
				var comments []string
				for _, line := range lines {
					if m := comment.FindStringSubmatch(line); m != nil {
						comments = append(comments, m[1])
						if strings.IndexFunc(m[1], func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) >= 0 {
							t.Errorf("the comment is not English: %s", m[1])
						}
					}
				}
				if !guide.MatchString(strings.Join(comments, "\n")) {
					t.Error("no comment points to the user guide (docs/user)")
				}
			})
		}
	}
}

var imageFile = regexp.MustCompile(`^figures/[^/]+\.(png|jpe?g|svg|gif|webp)$`)

// wantNewProjectFonts checks the value of fonts in the pgm.yml of a new project (INV-INIT-6).
func wantNewProjectFonts(t *testing.T, src string) {
	t.Helper()
	var got map[string]any
	if err := yamlValue(t, src, "fonts").Decode(&got); err != nil {
		t.Fatal(err)
	}
	if want := map[string]any{"paths": []any{"fonts"}, "ignore_system": true}; !reflect.DeepEqual(got, want) {
		t.Errorf("fonts = %v, want %v", got, want)
	}
}

// INV-INIT-6: pgm.yml has the keys, no content file has front matter, and the layout is the one
// of doc 11, with .gitkeep in empty directories. fonts/ has the embedded fonts and no .gitkeep.
func TestINV_INIT_6(t *testing.T) {
	t.Parallel()
	common := append([]string{".gitignore", "layout.yml", "pgm.yml", "styles.yml"}, sortedNames(embeddedFonts(t))...)
	bookContent := []string{"front/titlepage.md", "front/preface.md", "chapters/01-introduction.md",
		"chapters/02-methods.md", "appendices/a-supplement.md"}
	for _, tc := range []struct {
		typ     string
		files   []string // without the sample image
		images  int
		content []string
		bib     string // "": bibliography is null, and there is no refs.bib
	}{
		{"article", append([]string{"article.md", "refs.bib"}, common...), 1, []string{"article.md"}, "refs.bib"},
		{"presentation", append([]string{"presentation.md"}, common...), 1, []string{"presentation.md"}, ""},
		{"book", append(append([]string{"refs.bib", "figures/.gitkeep", "locales/.gitkeep", "templates/.gitkeep"}, bookContent...), common...), 0, bookContent, "refs.bib"},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			root := newRoot(t)
			doc, plain := filepath.Join(root, "doc"), filepath.Join(root, "plain")
			initOK(t, tc.typ, doc, "--name", "my-doc", "--title", "My title", "--author", "A. Author")
			files := readTree(t, doc)

			var names, images []string
			for name := range files {
				if imageFile.MatchString(name) {
					images = append(images, name)
				} else {
					names = append(names, name)
				}
			}
			slices.Sort(names)
			slices.Sort(tc.files)
			if !slices.Equal(names, tc.files) {
				t.Errorf("files:\n%q\nwant:\n%q", names, tc.files)
			}
			if len(images) != tc.images {
				t.Errorf("images = %q, want %d", images, tc.images)
			}
			if isDir(filepath.Join(doc, "build")) {
				t.Error("build/ was created; only pgm build creates it")
			}
			if !slices.Contains(strings.Split(files[".gitignore"], "\n"), "build/") {
				t.Errorf(".gitignore does not have the line build/:\n%s", files[".gitignore"])
			}

			wantMetadata(t, doc, "my-doc", "My title", "A. Author", "bg")
			pgm, err := config.LoadPGM(filepath.Join(doc, "pgm.yml"))
			if err != nil {
				t.Fatal(err)
			}
			if pgm.Template == nil || *pgm.Template != tc.typ {
				t.Errorf("template = %s, want %q", deref(pgm.Template), tc.typ)
			}
			if !slices.Equal(pgm.Content, tc.content) {
				t.Errorf("content = %q, want %q", pgm.Content, tc.content)
			}
			wantTag := "!!null"
			if tc.bib != "" {
				wantTag = "!!str"
			}
			if v := yamlValue(t, files["pgm.yml"], "bibliography"); v.Tag != wantTag || tc.bib != "" && v.Value != tc.bib {
				t.Errorf("bibliography = %s %q, want %s %q", v.Tag, v.Value, wantTag, tc.bib)
			}
			wantNewProjectFonts(t, files["pgm.yml"])
			for name, src := range files {
				first, _, _ := strings.Cut(src, "\n")
				if strings.HasSuffix(name, ".md") && strings.TrimRight(first, " \t\r") == "---" {
					t.Errorf("%s has front matter", name)
				}
			}

			// Without --author the key is there, and null.
			initOK(t, tc.typ, plain)
			if v := yamlValue(t, readTree(t, plain)["pgm.yml"], "author"); v.Tag != "!!null" {
				t.Errorf("author = %s %q without --author, want null", v.Tag, v.Value)
			}
		})
	}
}

// INV-INIT-6 and D-74 (a): the value of fonts is the same for every --template, built-in or local.
func TestInitFontsEveryTemplate(t *testing.T) {
	for _, typ := range initTypes {
		for _, template := range append([]string{"mytpl"}, initTypes...) {
			t.Run(typ+" with "+template, func(t *testing.T) {
				root := newCwd(t)
				writeFiles(t, root, localTemplate("templates/mytpl"))
				initOK(t, typ, "doc", "--template", template)
				wantNewProjectFonts(t, readTree(t, "doc")["pgm.yml"])
			})
		}
	}
}

// D-74 (c): a local type gets the pgm.yml of its own scaffold/, and init adds no key to it.
func TestInitLocalTypeConfig(t *testing.T) {
	const before = "# My config.\nname: "
	for _, tc := range []struct{ name, after string }{
		{"no fonts", "\nlanguage: en\ncontent: [main.md]\n"},
		{"fonts without ignore_system", "\nlanguage: en\ncontent: [main.md]\nfonts: { paths: [fonts] }\n"},
		{"ignore_system is false", "\nlanguage: en\ncontent: [main.md]\nfonts: { ignore_system: false }\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newCwd(t)
			writeFiles(t, root, map[string]string{
				"templates/mytpl/scaffold/pgm.yml": before + "{{name}}" + tc.after,
				"templates/mytpl/scaffold/main.md": "Text.\n",
			})
			for _, args := range [][]string{{"mytpl", "doc"}, {"mytpl", "other", "--template", "article"}} {
				initOK(t, args...)
				if got, want := readTree(t, args[1])["pgm.yml"], before+`"`+args[1]+`"`+tc.after; got != want {
					t.Errorf("pgm init %q: pgm.yml:\n%s\nwant:\n%s", args, got, want)
				}
			}
		})
	}
}

// Backlog 068: the comment above fonts does not say that the system fonts are used, and has both
// remedies for a font that is only on the system. Only the path and the key are fixed, not the words.
func TestInitFontsComment(t *testing.T) {
	t.Parallel()
	for _, typ := range initTypes {
		t.Run(typ, func(t *testing.T) {
			src := embeddedFiles(t, "templates/"+typ+"/scaffold")["pgm.yml"]
			above, _, ok := strings.Cut(src, "\nfonts:")
			if !ok {
				t.Fatalf("pgm.yml has no key fonts:\n%s", src)
			}
			lines := strings.Split(above, "\n")
			first := len(lines)
			for first > 0 && strings.HasPrefix(lines[first-1], "#") {
				first--
			}
			comment := strings.Join(lines[first:], "\n")
			if strings.Contains(comment, "system are used too") {
				t.Errorf("the comment says that the system fonts are used:\n%s", comment)
			}
			for _, s := range []string{"system", "fonts/", "ignore_system: false"} {
				if !strings.Contains(comment, s) {
					t.Errorf("the comment does not mention %q:\n%s", s, comment)
				}
			}
		})
	}
}

// parsedProject returns the blocks of each content file of a new project.
func parsedProject(t *testing.T, dir string) (doc *ir.Document, blocks map[string][]ir.Node) {
	t.Helper()
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	content, err := p.ParseContent()
	if err != nil {
		t.Fatal(err)
	}
	blocks = map[string][]ir.Node{}
	for _, n := range content.Doc.Children {
		file := n.Position().File
		blocks[file] = append(blocks[file], n)
	}
	return content.Doc, blocks
}

// nodesOf returns the nodes of type T in the trees, in source order.
func nodesOf[T ir.Node](nodes ...ir.Node) (out []T) {
	for _, n := range nodes {
		ir.Walk(n, func(n ir.Node) bool {
			if v, ok := n.(T); ok {
				out = append(out, v)
			}
			return true
		})
	}
	return out
}

// plainText joins the text below n. Anything that is not text is written as its type, so that it
// never equals the text of an argument.
func plainText(n ir.Node) string {
	var b strings.Builder
	ir.Walk(n, func(n ir.Node) bool {
		switch n := n.(type) {
		case *ir.Text:
			b.WriteString(n.Value)
		case *ir.Paragraph, *ir.Div:
		default:
			fmt.Fprintf(&b, "<%T>", n)
		}
		return true
	})
	return b.String()
}

func directives(nodes []ir.Node) (out []string) {
	for _, d := range nodesOf[*ir.Directive](nodes...) {
		out = append(out, strings.Join(append([]string{d.Name}, d.Args...), " "))
	}
	return out
}

func wantSome[T ir.Node](t *testing.T, what string, nodes []ir.Node, match func(T) bool) {
	t.Helper()
	if !slices.ContainsFunc(nodesOf[T](nodes...), match) {
		t.Errorf("the sample has no %s", what)
	}
}

func anyNode[T ir.Node](T) bool { return true }

func labelled(m *ir.MathDisplay) bool { return m.Attrs.ID != "" }

// wantFirst checks the directive at the start of a file.
func wantFirst(t *testing.T, file string, blocks []ir.Node, want string) {
	t.Helper()
	if len(blocks) == 0 {
		t.Errorf("%s has no content", file)
		return
	}
	if d, ok := blocks[0].(*ir.Directive); !ok || directives([]ir.Node{d})[0] != want {
		t.Errorf("%s does not start with {%s}", file, want)
	}
}

// wantOneBibliography checks doc 11: a sample with a citation has one {bibliography}.
func wantOneBibliography(t *testing.T, doc *ir.Document) {
	t.Helper()
	n := 0
	for _, d := range directives([]ir.Node{doc}) {
		if d == "bibliography" {
			n++
		}
	}
	if len(nodesOf[*ir.Citation](doc)) > 0 && n != 1 || n > 1 {
		t.Errorf("the sample has %d {bibliography}", n)
	}
}

// Doc 11, "Structure created by pgm init article": the elements of article.md.
func TestInitArticleSample(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(newRoot(t), "doc")
	initOK(t, "article", dir)
	doc, blocks := parsedProject(t, dir)
	sample := blocks["article.md"]
	wantSome(t, "heading", sample, anyNode[*ir.Heading])
	wantSome(t, "formula with a label", sample, labelled)
	wantSome(t, "reference", sample, anyNode[*ir.Ref])
	wantSome(t, "figure with a file in figures/", sample, func(f *ir.Figure) bool {
		return imageFile.MatchString(f.Path) && isFile(filepath.Join(dir, f.Path))
	})
	wantSome(t, "table", sample, anyNode[*ir.Table])
	wantSome(t, "citation", sample, anyNode[*ir.Citation])
	wantSome(t, "footnote", sample, anyNode[*ir.Footnote])
	wantOneBibliography(t, doc)
}

// Doc 11, "Structure created by pgm init presentation": the elements of presentation.md. The
// slides themselves are tested in presentation_test.go.
func TestInitPresentationSample(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(newRoot(t), "doc")
	initOK(t, "presentation", dir)
	doc, blocks := parsedProject(t, dir)
	sample := blocks["presentation.md"]
	for _, level := range []int{1, 2} {
		wantSome(t, fmt.Sprintf("heading of level %d", level), sample, func(h *ir.Heading) bool { return h.Level == level })
	}
	wantSome(t, "list", sample, anyNode[*ir.List])
	wantSome(t, "figure with a caption, a width and a file in figures/", sample, func(f *ir.Figure) bool {
		width := slices.ContainsFunc(f.Attrs.Pairs, func(a ir.Attr) bool { return a.Key == "width" })
		return f.Caption != nil && width && imageFile.MatchString(f.Path) && isFile(filepath.Join(dir, f.Path))
	})
	wantSome(t, "table", sample, anyNode[*ir.Table])
	wantSome(t, "code block", sample, anyNode[*ir.CodeBlock])
	wantSome(t, "formula", sample, anyNode[*ir.MathDisplay])
	if n := len(nodesOf[*ir.Citation](doc)); n > 0 {
		t.Errorf("the sample has %d citations, want none", n)
	}
	for _, d := range directives(sample) {
		if d == "bibliography" || d == "toc" {
			t.Errorf("the sample has {%s}", d)
		}
	}
}

// Doc 11, "Structure created by pgm init book": the elements of the content files.
func TestInitBookSample(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(newRoot(t), "doc")
	initOK(t, "book", dir)
	doc, blocks := parsedProject(t, dir)

	wantFirst(t, "front/preface.md", blocks["front/preface.md"], "pages format=roman start=1")
	if !slices.Contains(directives(blocks["front/preface.md"]), "toc") {
		t.Error("front/preface.md has no {toc}")
	}
	wantFirst(t, "chapters/01-introduction.md", blocks["chapters/01-introduction.md"], "pages format=arabic start=1")
	if len(blocks["chapters/01-introduction.md"]) < 2 {
		t.Error("chapters/01-introduction.md has no sample content")
	}

	methods := blocks["chapters/02-methods.md"]
	wantSome(t, "heading of level 1 in 02-methods.md", methods, func(h *ir.Heading) bool { return h.Level == 1 })
	wantSome(t, "heading of level 2 in 02-methods.md", methods, func(h *ir.Heading) bool { return h.Level == 2 })
	wantSome(t, "formula with a label in 02-methods.md", methods, labelled)
	if !slices.Contains(directives(methods), "continue") {
		t.Error("chapters/02-methods.md has no {continue}")
	}

	wantFirst(t, "appendices/a-supplement.md", blocks["appendices/a-supplement.md"], "appendix")
	wantOneBibliography(t, doc)
}

// D-54: the sample title page has the document title as a paragraph with its own style, not as a
// heading. Doc 11: a .titlepage block with title and author, and in a presentation the date line.
func TestInitTitlePage(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, title, author string }{
		{"plain", "My title", "A. Author"},
		// The arguments are text, not Markdown (the title in pgm.yml is printed literally too).
		{"emphasis", "The *best* of _all_ __worlds__", "*A*"},
		{"heading", "# Not a heading", "## B"},
		{"bullet", "- not a list", "+ C"},
		{"number", "1. Not a list", "2) D"},
		{"math", "Prices in $x$ and $$y$$", "$E$"},
		{"markers", "[a]{.idx} [@ref] ![i](p) [^n] | {toc}", "[@F]"},
		{"directive", "{pagebreak}", "{toc}"},
		{"fence", "::: {.titlepage}", ":::"},
		{"code", "`a` ```b", "`G`"},
		{"entity", "A &amp; B <b>", "&copy;"},
		{"backslash", `a\b \* c\`, `H\`},
		{"quote", "> not a quote", "> I"},
		{"table", "| a | b |", "|"},
		{"front matter", "---", "---"},
		{"Cyrillic", "Увод в „анализа“", "Иван Петров"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("book", func(t *testing.T) { wantTitlePage(t, "book", "front/titlepage.md", tc.title, tc.author, tc.author) })
			t.Run("presentation", func(t *testing.T) {
				wantTitlePage(t, "presentation", "presentation.md", tc.title, tc.author, tc.author, "YYYY-MM-DD")
			})
		})
	}
}

// wantTitlePage creates a project and checks the title page at the start of file: the title, then
// the paragraphs in after. In a book it is the whole file.
func wantTitlePage(t *testing.T, typ, file, title, author string, after ...string) {
	t.Helper()
	dir := filepath.Join(newRoot(t), "doc")
	initOK(t, typ, dir, "--name", "my-doc", "--title", title, "--author", author)
	_, all := parsedProject(t, dir)
	blocks := all[file]
	if len(blocks) == 0 || typ == "book" && len(blocks) != 1 {
		t.Fatalf("%s has %d blocks, want the .titlepage div, in a book nothing else", file, len(blocks))
	}
	page, ok := blocks[0].(*ir.Div)
	if !ok || !slices.Equal(page.Attrs.Classes, []string{"titlepage"}) {
		t.Fatalf("%s starts with %T, want a .titlepage div", file, blocks[0])
	}
	if len(nodesOf[*ir.Heading](page)) > 0 {
		t.Error("the title page has a heading (D-54)")
	}

	// The title is the only paragraph of a div with a style of its own.
	var classes []string
	for _, div := range nodesOf[*ir.Div](page) {
		if len(div.Children) == 1 && plainText(div) == title {
			classes = append(classes, div.Attrs.Classes...)
		}
	}
	if len(classes) != 1 {
		t.Fatalf("the title %q is in the divs %q, want one", title, classes)
	}
	base, err := config.Base()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := base.Styles.Styles[classes[0]]; ok || classes[0] == "columns" {
		t.Errorf("the title has the built-in class %q, not a style of its own", classes[0])
	}
	styles, err := config.LoadStyles(filepath.Join(dir, stylesFile))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := styles.Styles[classes[0]]; !ok {
		t.Errorf("styles.yml does not define the style %q of the title", classes[0])
	}

	// Title first, then the others, each in a paragraph of its own.
	var texts []string
	for _, p := range nodesOf[*ir.Paragraph](page) {
		texts = append(texts, plainText(p))
	}
	if want := append([]string{title}, after...); !slices.Equal(texts, want) {
		t.Errorf("the paragraphs of the title page are %q, want %q", texts, want)
	}
}

// yamlValues are texts that YAML reads as something else when they are not quoted.
var yamlValues = []string{
	`He said "hi"`, `it's`, `"quoted"`, `'quoted'`, "a: b", "a:", "# no comment", "a # b", "2026", "1.5", "0x1F", "1e3",
	"true", "no", "null", "~", "2026-12-23", "- item", "-", "? key", "[a, b]", "{a: b}", "{", "&a", "*a", "!tag", "%dir",
	"@at", "|", ">", "back\\slash \\n \\u0041", "Увод в анализа", " spaces ", "{{author}}", "{{name}} {{title}}", "---", "...",
}

// Values of --title, --author and --name reach pgm.yml unchanged and as strings (doc 04,
// Document metadata), and the project passes check (INV-INIT-4).
func TestInitQuotesMetadata(t *testing.T) {
	t.Parallel()
	for _, typ := range initTypes {
		for _, value := range yamlValues {
			t.Run(typ+"/"+strings.ReplaceAll(value, "/", "_"), func(t *testing.T) {
				t.Parallel()
				root := newRoot(t)
				for i, args := range [][]string{
					{"--name", "my-doc", "--title", value, "--author", value},
					{"--name", value}, // the title is the name
				} {
					if i == 1 && strings.Contains(value, `\`) {
						continue // not allowed in a name (doc 04, Output name)
					}
					dir := filepath.Join(root, []string{"titles", "names"}[i])
					initOK(t, append([]string{typ, dir}, args...)...)
					if i == 0 {
						wantMetadata(t, dir, "my-doc", value, value, "bg")
					} else {
						wantMetadata(t, dir, value, value, "", "bg")
					}
					wantChecked(t, dir)
				}
			})
		}
	}
}
