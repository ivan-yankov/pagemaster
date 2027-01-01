package cli

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Tests for task 037: the user documentation in docs/user/.
//
// Every fenced block there stands below a marker, which is not visible to the reader and says how
// the block is checked:
//
//	<!-- snippet: markdown -->                 content file of a new article project; builds without a message
//	<!-- snippet: markdown error=E-A-B -->     pgm check reports this code and no other
//	<!-- snippet: markdown warning=W-A-B -->   the same for a warning
//	<!-- snippet: yaml file=layout.yml -->     replaces the file of a new project; for pgm.yml only its keys
//	<!-- snippet: bibtex -->                   refs.bib of a project that cites every entry
//	<!-- snippet: sh -->                       commands, run one after the other in an empty directory
//	<!-- snippet: output -->                   what the block above it prints; "..." stands for any text
//	<!-- snippet: tree -->                     the files that pgm init creates, and nothing else
//	<!-- snippet: math-table column=2 -->      not a fenced block: every code span in the column is a formula
//
// markdown, yaml, sh and tree take project=book and project=presentation; sh with project= starts inside that project.
// sh takes exit=N, the exit code of its last command. yaml takes error= and warning= too.

var userDocsRoot = filepath.Join("..", "..", "docs", "user")

type snippet struct {
	line int
	kind string
	opts map[string]string
	text string
}

func (s snippet) project() string {
	if p := s.opts["project"]; p != "" {
		return p
	}
	return "article"
}

var (
	snippetMarker = regexp.MustCompile(`^<!-- snippet: ([a-z-]+)((?: [a-z]+=\S+)*) -->$`)
	fenceStart    = regexp.MustCompile("^(`{3,}|~{3,})")
	snippetOpts   = map[string][]string{
		"markdown":   {"project", "error", "warning"},
		"yaml":       {"project", "error", "warning", "file"},
		"bibtex":     {},
		"sh":         {"project", "exit"},
		"output":     {},
		"tree":       {"project"},
		"math-table": {"column"},
	}
)

// parseSnippets reads the marked blocks. A block without a marker, and a marker without a block,
// are errors, so that nothing in the docs is left unchecked.
func parseSnippets(text string) ([]snippet, error) {
	var out []snippet
	var marker *snippet
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if strings.HasPrefix(line, "<!-- snippet:") {
			if marker != nil {
				return nil, fmt.Errorf("line %d: a marker without a block", marker.line)
			}
			m := snippetMarker.FindStringSubmatch(line)
			if m == nil {
				return nil, fmt.Errorf("line %d: not a valid marker: %s", i+1, line)
			}
			allowed, ok := snippetOpts[m[1]]
			if !ok {
				return nil, fmt.Errorf("line %d: unknown kind %q", i+1, m[1])
			}
			marker = &snippet{line: i + 1, kind: m[1], opts: map[string]string{}}
			for _, opt := range strings.Fields(m[2]) {
				k, v, _ := strings.Cut(opt, "=")
				if !slices.Contains(allowed, k) {
					return nil, fmt.Errorf("line %d: %s has no option %q", i+1, m[1], k)
				}
				marker.opts[k] = v
			}
			continue
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		fence := fenceStart.FindString(strings.TrimLeft(line, " \t"))
		isTable := marker != nil && marker.kind == "math-table"
		if fence == "" && !isTable {
			if marker != nil {
				return nil, fmt.Errorf("line %d: a marker without a block", marker.line)
			}
			continue
		}
		if marker == nil {
			return nil, fmt.Errorf("line %d: a fenced block without a marker", i+1)
		}
		start := i
		if isTable {
			for i < len(lines) && strings.HasPrefix(lines[i], "|") {
				i++
			}
			marker.text = strings.Join(lines[start:i], "\n")
			if i-start < 3 {
				return nil, fmt.Errorf("line %d: no table below the marker", marker.line)
			}
		} else {
			for i++; i < len(lines) && strings.TrimRight(lines[i], " ") != fence; i++ {
			}
			if i == len(lines) {
				return nil, fmt.Errorf("line %d: the fenced block is not closed", start+1)
			}
			marker.text = strings.Join(lines[start+1:i], "\n") + "\n"
		}
		out = append(out, *marker)
		marker = nil
	}
	if marker != nil {
		return nil, fmt.Errorf("line %d: a marker without a block", marker.line)
	}
	return out, nil
}

func TestParseSnippets(t *testing.T) {
	got, err := parseSnippets("a\n\n<!-- snippet: yaml file=x.yml error=E-A-B -->\n\n````yaml\nk: 1\n```\n````\n")
	if err != nil || len(got) != 1 || got[0].text != "k: 1\n```\n" || got[0].opts["file"] != "x.yml" {
		t.Fatalf("got %+v, %v", got, err)
	}
	for name, text := range map[string]string{
		"no marker":      "```\nx\n```\n",
		"no block":       "<!-- snippet: sh -->\n\ntext\n",
		"marker at end":  "<!-- snippet: sh -->\n",
		"two markers":    "<!-- snippet: sh -->\n<!-- snippet: sh -->\n```\n```\n",
		"unknown kind":   "<!-- snippet: text -->\n```\nx\n```\n",
		"unknown option": "<!-- snippet: sh error=E-A-B -->\n```\nx\n```\n",
		"not closed":     "<!-- snippet: sh -->\n```\nx\n",
		"no table":       "<!-- snippet: math-table column=2 -->\ntext\n",
	} {
		if got, err := parseSnippets(text); err == nil {
			t.Errorf("%s: no error, got %+v", name, got)
		}
	}
}

// userDocs returns the pages of one language by file name.
func userDocs(t *testing.T, lang string) map[string]string {
	t.Helper()
	docs := readTree(t, filepath.Join(userDocsRoot, lang))
	if len(docs) == 0 {
		t.Fatalf("no user documentation for %s", lang)
	}
	return docs
}

func sortedNames[V any](m map[string]V) []string {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// Acceptance: every code snippet in the user docs is built or checked.
func TestUserDocsSnippets(t *testing.T) {
	for _, lang := range []string{"bg", "en"} {
		docs := userDocs(t, lang)
		for _, name := range sortedNames(docs) {
			snippets, err := parseSnippets(docs[name])
			if err != nil {
				t.Errorf("%s/%s: %v", lang, name, err)
				continue
			}
			if len(snippets) == 0 {
				t.Errorf("%s/%s has no snippets", lang, name)
			}
			printed, ok := "", false // of the snippet above
			for _, s := range snippets {
				t.Run(fmt.Sprintf("%s/%s:%d", lang, name, s.line), func(t *testing.T) {
					if s.kind == "output" {
						if !ok {
							t.Skip("the block above it was not run, or prints nothing that is checked")
						}
						wantPrinted(t, printed, s.text)
						return
					}
					printed, ok = "", false
					printed = runSnippet(t, lang, s)
					ok = true
				})
			}
		}
	}
}

// runSnippet checks one block and returns what the commands print.
func runSnippet(t *testing.T, lang string, s snippet) string {
	t.Helper()
	dir := filepath.Join(newRoot(t), "my-"+s.project())
	content := map[string]string{"article": "article.md", "book": "chapters/01-introduction.md", "presentation": "presentation.md"}[s.project()]
	if s.kind != "sh" || s.opts["project"] != "" {
		initOK(t, s.project(), dir, "--lang", lang)
	}
	switch s.kind {
	case "sh":
		return runShell(t, dir, s)
	case "tree":
		wantTree(t, dir, s.text)
		return ""
	case "markdown":
		if s.project() == "book" {
			// The other chapters may refer to labels of the replaced one.
			setKeys(t, dir, "content: ["+content+"]\n")
		}
		writeFile(t, filepath.Join(dir, content), s.text)
	case "yaml":
		file := s.opts["file"]
		if file == "" {
			t.Fatal("the marker has no file=")
		}
		if file == "pgm.yml" {
			setKeys(t, dir, s.text)
		} else {
			writeFile(t, filepath.Join(dir, file), s.text)
		}
	case "bibtex":
		writeFile(t, filepath.Join(dir, "refs.bib"), s.text)
		var text strings.Builder
		for _, m := range regexp.MustCompile(`(?m)^@\w+\{([^,\s]+),`).FindAllStringSubmatch(s.text, -1) {
			fmt.Fprintf(&text, "x [@%s]\n\n", m[1])
		}
		if text.Len() == 0 {
			t.Fatal("no entries")
		}
		writeFile(t, filepath.Join(dir, content), text.String()+"{bibliography}\n")
	case "math-table":
		writeFile(t, filepath.Join(dir, content), mathTable(t, s))
	}
	// A new presentation has no refs.bib.
	// The sample refs.bib of a project whose content cites nothing gives a warning that has
	// nothing to do with the block.
	if (s.kind == "markdown" || s.kind == "math-table") && s.project() != "presentation" && !strings.Contains(s.text, "[@") {
		writeFile(t, filepath.Join(dir, "refs.bib"), "")
	}
	return checkAndBuild(t, dir, s)
}

// checkAndBuild runs pgm check, and pgm build when the snippet has no error and Typst is there.
func checkAndBuild(t *testing.T, dir string, s snippet) string {
	t.Helper()
	code, stdout, stderr := run([]string{"check", dir}, testVersion)
	wantCode, want := ExitOK, []string{}
	if e := s.opts["error"]; e != "" {
		wantCode, want = ExitUser, append(want, e)
	}
	if w := s.opts["warning"]; w != "" {
		want = append(want, w)
	}
	got := regexp.MustCompile(`: (?:error|warning) ([EW]-[A-Z0-9-]+):`).FindAllStringSubmatch(stderr, -1)
	codes := []string{}
	for _, m := range got {
		if !slices.Contains(codes, m[1]) {
			codes = append(codes, m[1])
		}
	}
	slices.Sort(codes)
	slices.Sort(want)
	if code != wantCode || !slices.Equal(codes, want) || len(want) == 0 && stderr != "" {
		t.Fatalf("pgm check: exit code %d, codes %q; want %d, %q\n%s\n%s", code, codes, wantCode, want, stderr, s.text)
	}
	printed := strings.ReplaceAll(stdout+stderr, dir+string(filepath.Separator), "")
	if wantCode == ExitOK {
		realTypst(t)
		code, _, stderr := run([]string{"build", dir}, testVersion)
		rest := regexp.MustCompile(`(?m)^.*: warning W-FONT-MISSING: .*\n`).ReplaceAllString(stderr, "")
		if code != ExitOK || len(want) == 0 && rest != "" {
			t.Fatalf("pgm build: exit code %d\n%s\n%s", code, stderr, s.text)
		}
	}
	return printed
}

// setKeys replaces the top-level keys of pgm.yml that text has.
func setKeys(t *testing.T, dir, text string) {
	t.Helper()
	file := filepath.Join(dir, "pgm.yml")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	key := regexp.MustCompile(`^([a-z_]+):`)
	replaced := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		if m := key.FindStringSubmatch(line); m != nil {
			replaced[m[1]] = true
		}
	}
	var kept []string
	skip := false
	for _, line := range strings.Split(string(data), "\n") {
		if m := key.FindStringSubmatch(line); m != nil {
			skip = replaced[m[1]]
		}
		if !skip {
			kept = append(kept, line)
		}
	}
	// The snippet stands first, so that the positions of its errors are its own lines.
	writeFile(t, file, text+strings.Join(kept, "\n"))
}

var makeTarget = regexp.MustCompile(`^make ([a-z-]+)$`)

// runShell runs the commands of a block. It is no shell: it knows pgm, cd and comments. Two
// commands are looked up and not run: make, and pgm setup typst, which needs the network.
func runShell(t *testing.T, dir string, s snippet) (printed string) {
	t.Helper()
	cwd := filepath.Dir(dir)
	if s.opts["project"] != "" {
		cwd = dir
	}
	chdir(t, cwd)
	last := ExitOK
	for _, line := range strings.Split(s.text, "\n") {
		line, _, _ = strings.Cut(line, "  #")
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if last != ExitOK {
			t.Fatalf("exit code %d before %q\n%s", last, line, printed)
		}
		if m := makeTarget.FindStringSubmatch(line); m != nil {
			makefile, err := os.ReadFile(filepath.Join(repoRoot(t), "Makefile"))
			if err != nil || !strings.Contains(string(makefile), "\n"+m[1]+":") {
				t.Errorf("no make target %q (%v)", m[1], err)
			}
			continue
		}
		args := shellWords(t, line)
		switch {
		case args[0] == "cd" && len(args) == 2:
			cwd = filepath.Join(cwd, args[1])
			chdir(t, cwd)
		case line == "pgm setup typst":
			if code, _, stderr := run([]string{"help", "setup", "typst"}, testVersion); code != ExitOK {
				t.Errorf("%s: no such command: %s", line, stderr)
			}
		case args[0] == "pgm":
			if len(args) > 1 && slices.Contains([]string{"build", "fonts", "doctor"}, args[1]) {
				realTypst(t)
			}
			var stdout, stderr string
			last, stdout, stderr = run(args[1:], testVersion)
			printed = stdout + stderr
		default:
			t.Fatalf("the test cannot run %q", line)
		}
	}
	if want := s.opts["exit"]; fmt.Sprint(last) != want && (want != "" || last != ExitOK) {
		t.Fatalf("exit code %d, want %q\n%s", last, want, printed)
	}
	return printed
}

// repoDir is taken at the start, because tests change the working directory.
var repoDir, repoDirErr = filepath.Abs(filepath.Join("..", ".."))

func repoRoot(t *testing.T) string {
	t.Helper()
	if repoDirErr != nil {
		t.Fatal(repoDirErr)
	}
	return repoDir
}

func shellWords(t *testing.T, line string) []string {
	t.Helper()
	var words []string
	for _, w := range regexp.MustCompile(`"[^"]*"|[^\s"]+`).FindAllString(line, -1) {
		words = append(words, strings.Trim(w, `"`))
	}
	return words
}

// wantPrinted compares output with a block, in which "..." stands for any text and a line of
// only "..." for any lines.
func wantPrinted(t *testing.T, got, want string) {
	t.Helper()
	var re strings.Builder
	for _, line := range strings.SplitAfter(want, "\n") {
		if strings.TrimSpace(line) == "..." {
			re.WriteString(`(?:.*\n)*`)
			continue
		}
		re.WriteString(strings.ReplaceAll(regexp.QuoteMeta(line), `\.\.\.`, `.*`))
	}
	if !regexp.MustCompile(`^` + re.String() + `$`).MatchString(got) {
		t.Errorf("printed:\n%s\nthe docs say:\n%s", got, want)
	}
}

// wantTree compares a tree with the files of a project. One line is one name, two spaces are one
// level, a directory ends in "/", and "  # " starts a comment. The first line is the project.
func wantTree(t *testing.T, dir, text string) {
	t.Helper()
	var stack, got []string
	for i, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		line, _, _ = strings.Cut(line, "  # ")
		line = strings.TrimRight(line, " ")
		name := strings.TrimLeft(line, " ")
		level := (len(line) - len(name)) / 2
		if i == 0 {
			if name != filepath.Base(dir)+"/" {
				t.Errorf("the first line is %q, want %q", name, filepath.Base(dir)+"/")
			}
			continue
		}
		if level < 1 || level > len(stack)+1 {
			t.Fatalf("wrong indent: %q", line)
		}
		stack = append(stack[:level-1], strings.TrimSuffix(name, "/"))
		got = append(got, path.Join(stack...))
	}
	want := map[string]bool{}
	for name := range readTree(t, dir) {
		if path.Base(name) != ".gitkeep" {
			want[name] = true
		}
		for d := path.Dir(name); d != "."; d = path.Dir(d) {
			want[d] = true
		}
	}
	slices.Sort(got)
	if names := sortedNames(want); !slices.Equal(got, names) {
		t.Errorf("tree: %q\nproject: %q", got, names)
	}
}

// mathTable returns a document with the formulas of one column, counted from 1.
func mathTable(t *testing.T, s snippet) string {
	t.Helper()
	var column int
	if _, err := fmt.Sscan(s.opts["column"], &column); err != nil || column < 1 {
		t.Fatalf("column=%s: %v", s.opts["column"], err)
	}
	var out strings.Builder
	for _, row := range strings.Split(s.text, "\n")[2:] {
		cells := strings.Split(strings.Trim(row, "|"), "|")
		if len(cells) < column {
			t.Fatalf("no column %d: %s", column, row)
		}
		spans := regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(cells[column-1], -1)
		if len(spans) == 0 {
			t.Fatalf("no formula in column %d: %s", column, row)
		}
		for _, m := range spans {
			fmt.Fprintf(&out, "$%s$\n\n", strings.Trim(m[1], "$"))
		}
	}
	return out.String()
}

// Acceptance: bg/ and en/ have the same files and the same headings in the same order. Titles are
// translated, so the levels are compared, and the commands in the titles. The blocks are the same
// too.
func TestUserDocsSameStructure(t *testing.T) {
	bg, en := userDocs(t, "bg"), userDocs(t, "en")
	if a, b := sortedNames(bg), sortedNames(en); !slices.Equal(a, b) {
		t.Fatalf("files in bg: %q\nfiles in en: %q", a, b)
	}
	outline := func(name, text string) (out []string) {
		snippets, err := parseSnippets(text)
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
		// Lines inside a fenced block are no headings.
		fence := ""
		n := 0
		for _, line := range strings.Split(text, "\n") {
			f := fenceStart.FindString(line)
			switch {
			case fence != "":
				if strings.TrimRight(line, " ") == fence {
					fence = ""
				}
			case f != "":
				fence = f
			case strings.HasPrefix(line, "#"):
				level, _, _ := strings.Cut(line, " ")
				code := regexp.MustCompile("`[^`]+`").FindAllString(line, -1)
				out = append(out, level+" "+strings.Join(code, " "))
			case strings.HasPrefix(line, "<!-- snippet:") && n < len(snippets):
				out = append(out, line)
				n++
			}
		}
		return out
	}
	for name := range bg {
		if a, b := outline("bg/"+name, bg[name]), outline("en/"+name, en[name]); !slices.Equal(a, b) {
			t.Errorf("%s: headings and blocks differ\nbg: %q\nen: %q", name, a, b)
		}
	}
}

// Acceptance: no author hints and no internals in the user docs, and every error code and flag
// that they name exists.
func TestUserDocsText(t *testing.T) {
	forbidden := regexp.MustCompile(`TODO|INV-[A-Z]+|\bD-\d+\b|\bR-[A-Z]+-\d|\binternal/|docs/(?:design|implementation)|\.\./\.\./design|(?i:task \d{3}|задача \d{3})`)
	var source strings.Builder
	for name, data := range readTree(t, "..") {
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			source.WriteString(data)
		}
	}
	for _, command := range []string{"init", "add", "build", "check", "fonts", "doctor", "setup typst"} {
		_, stdout, _ := run(append(strings.Fields(command), "--help"), testVersion)
		source.WriteString(stdout)
	}
	for _, lang := range []string{"bg", "en"} {
		for name, text := range userDocs(t, lang) {
			for i, line := range strings.Split(text, "\n") {
				if m := forbidden.FindString(line); m != "" {
					t.Errorf("%s/%s:%d: %q does not belong in the user docs", lang, name, i+1, m)
				}
			}
			names := regexp.MustCompile("\\b[EW]-[A-Z]+(?:-[A-Z]+)+\\b|`--[a-z-]+").FindAllString(text, -1)
			for _, n := range names {
				if !strings.Contains(source.String(), strings.TrimPrefix(n, "`")) {
					t.Errorf("%s/%s: %s does not exist", lang, name, n)
				}
			}
		}
	}
}
