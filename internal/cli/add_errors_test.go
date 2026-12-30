package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

// Tests for task 034: refused arguments and projects (doc 09, "Output and errors of pgm add").
// addFails checks every case for INV-ADD-1.

// Usage errors are found first (doc 11, Order of work), so they do not need a project.
func TestAddUsageErrors(t *testing.T) {
	root := newCwd(t)
	refuse := func(t *testing.T, args ...string) (message string) {
		t.Helper()
		stderr := addFails(t, root, ExitUsage, args...)
		message, _, _ = strings.Cut(stderr, "\n")
		if !strings.HasPrefix(message, "pgm: ") {
			t.Errorf("pgm add %q: stderr does not start with a message:\n%s", args, stderr)
		}
		if code := errorCode.FindString(stderr); code != "" {
			t.Errorf("pgm add %q: a usage error has no code, got %s", args, code)
		}
		if strings.IndexFunc(stderr, func(r rune) bool { return r != '\n' && unicode.IsControl(r) }) >= 0 {
			t.Errorf("pgm add %q: stderr has a raw control character: %q", args, stderr)
		}
		return message
	}
	for _, args := range [][]string{
		{}, {"chapter"}, {"appendix"}, {"chapter", "a", "b"}, {"section", "a"}, {"Chapter", "a"}, {"chapters", "a"},
		{"", "a"}, {"getting-started"}, {"--gone", "chapter", "a"}, {"chapter", "--gone", "a"}, {"chapter", "a", "--gone"},
		{"chapter", "--strict", "a"},
	} {
		refuse(t, args...)
	}
	for _, slug := range []string{
		"", "Intro", "gettingStarted", "a_b", "a--b", "a-", "-", "a b", " a", "a.md", "a/b", "../a", "/a", `a\b`, "увод", "é", "a\n", "a\x1b", "٣",
	} {
		for _, kind := range []string{"chapter", "appendix"} {
			message := refuse(t, kind, slug)
			if !strings.Contains(message, "hyphen") || !strings.Contains(message, "getting-started") {
				t.Errorf("slug %q: the message gives no rule or no example:\n%s", slug, message)
			}
		}
	}
	refuse(t, "chapter", "-a") // read as a flag

	t.Run("before the project is read", func(t *testing.T) {
		root := addProject(t, map[string]string{"pgm.yml": "[\n"})
		if stderr := addFails(t, root, ExitUsage, "chapter", "Bad"); strings.Contains(stderr, "E-CFG") {
			t.Errorf("the project was read:\n%s", stderr)
		}
	})
}

// -h works in every place that doc 09 names, without a project, and the command is in the command list.
func TestAddHelp(t *testing.T) {
	root := newCwd(t)
	for _, args := range [][]string{{"-h"}, {"--help"}, {"chapter", "-h"}, {"appendix", "-h"}} {
		code, stdout, stderr := runAdd(t, args...)
		if code != ExitOK || stderr != "" || !strings.Contains(stdout, "\nUsage: pgm add chapter|appendix <slug>\n") {
			t.Errorf("pgm add %q: exit code = %d, stdout = %q, stderr = %q, want the help and exit code 0", args, code, stdout, stderr)
		}
	}
	if len(readTree(t, root)) != 0 {
		t.Error("-h wrote a file")
	}
	if _, stdout, _ := run([]string{"help"}, testVersion); !regexp.MustCompile(`(?m)^  add +\S`).MatchString(stdout) {
		t.Errorf("pgm help does not list add:\n%s", stdout)
	}
}

// Errors of loading and parsing are printed as by `pgm check`, without the warnings (doc 11, Order
// of work, step 2).
func TestAddProjectErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		code  string
	}{
		{"invalid YAML", map[string]string{"pgm.yml": "content: [\n"}, "E-CFG-SYNTAX"},
		{"unknown key", map[string]string{"pgm.yml": contentConfig("main.md") + "gone: 1\n", "main.md": "a\n"}, "E-CFG-"},
		{"content is not a list", map[string]string{"pgm.yml": "content: main.md\n", "main.md": "a\n"}, "E-CFG-TYPE"},
		{"missing content files", map[string]string{"pgm.yml": contentConfig("gone.md", "lost.md")}, "E-PRJ-MISSING-FILE"},
		{"file in build", map[string]string{"pgm.yml": contentConfig("build/a.md"), "build/a.md": "a\n"}, "E-PRJ-BUILD-PATH"},
		{"source errors in two files", map[string]string{"pgm.yml": contentConfig("z.md", "a.md"),
			"z.md": "---\nother: x\n---\n{gone}\n", "a.md": "*a\n\n{lost}\n"}, "E-SRC-DIRECTIVE"},
		{"front matter in a later file", map[string]string{"pgm.yml": contentConfig("a.md", "b.md"), "a.md": "a\n", "b.md": emptyFront}, "E-SRC-FRONT-MATTER"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := addProject(t, tc.files)
			_, _, checked := run([]string{"check"}, testVersion)
			var want strings.Builder
			for _, l := range strings.SplitAfter(checked, "\n") {
				if !strings.Contains(l, ": warning W-") {
					want.WriteString(l)
				}
			}
			if !strings.Contains(want.String(), tc.code) {
				t.Fatalf("pgm check does not report %s:\n%s", tc.code, checked)
			}
			for _, kind := range []string{"chapter", "appendix"} {
				if got := addFails(t, root, ExitUser, kind, "new"); got != want.String() {
					t.Errorf("pgm add %s: stderr:\n%s\nwant, as by pgm check:\n%s", kind, got, want.String())
				}
			}
		})
	}

	t.Run("no project", func(t *testing.T) {
		root := newCwd(t)
		wantOutput(t, addFails(t, root, ExitUser, "chapter", "new"), `pgm\.yml: error E-PRJ-NO-CONFIG: [^\n]+\n`)
	})
	t.Run("parent directories are not searched", func(t *testing.T) {
		root := addProject(t, map[string]string{"chapters/01-a.md": "a\n"})
		chdir(t, filepath.Join(root, "chapters"))
		wantOutput(t, addFails(t, root, ExitUser, "chapter", "new"), `pgm\.yml: error E-PRJ-NO-CONFIG: [^\n]+\n`)
	})
}

// addErrorCase is a project in which `pgm add <kind> new` finds one error.
type addErrorCase struct {
	name, kind string
	files      map[string]string
	links      map[string]string
	want       string // regular expression for the whole of stderr
}

func addErrorCases() []addErrorCase {
	shape := func(name, config string, place string) addErrorCase {
		return addErrorCase{name: name, kind: "chapter", files: map[string]string{
			"pgm.yml": config, "main.md": "a\n", "two words.md": "b\n", "app.md": appendixFile,
		}, want: addMessage(place, "E-ADD-CONTENT", hintAddShape)}
	}
	doc := func(a, b string) map[string]string {
		return map[string]string{"pgm.yml": contentConfig("a.md", "b.md"), "a.md": a, "b.md": b}
	}
	main := func(files map[string]string) map[string]string {
		files["pgm.yml"], files["main.md"] = contentConfig("main.md"), "a\n"
		return files
	}
	before := func(place string) string { return addMessage(place, "E-ADD-CONTENT", hintAddBefore) }
	front := func(place string) string { return addMessage(place, "E-ADD-CONTENT", hintAddFront) }
	write := func(place, hint string) string { return addMessage(place, "E-ADD-WRITE", hint) }

	cases := []addErrorCase{
		shape("flow list", "name: doc\ncontent: [main.md]\n", `pgm\.yml:2`),
		shape("flow list over several lines", "name: doc\ncontent: [\n  main.md,\n]\n", `pgm\.yml:2`),
		shape("empty flow list", "content: []\nname: doc\n", `pgm\.yml:1`),
		shape("empty content", "name: doc\n\ncontent:\ntitle: a\n", `pgm\.yml:3`),
		shape("null content", "name: doc\ncontent: null\n", `pgm\.yml:2`),
		shape("tilde content", "name: doc\ncontent: ~\n", `pgm\.yml:2`),
		shape("missing content", "name: doc\n", `pgm\.yml`),
		shape("last item over several lines, quoted", "content:\n  - main.md\n  - \"two\n    words.md\"\n", `pgm\.yml:3`),
		shape("last item over several lines, plain", "content:\n  - main.md\n  - two\n    words.md\n", `pgm\.yml:3`),
		// The item starts at the hyphen; its value is one line below.
		shape("last item below its hyphen", "content:\n  -\n    main.md\n", `pgm\.yml:[23]`),
		shape("last item is a block scalar", "content:\n  - >-\n    main.md\n", `pgm\.yml:2`),
		shape("item before the appendix over several lines", "content:\n  - two\n    words.md\n  - app.md\n", `pgm\.yml:2`),

		{"text before the appendix", "chapter", doc("a\n", "text\n\n{appendix}\n"), nil, before(`b\.md:3`)},
		{"directive before the appendix", "chapter", doc("a\n", "{pagebreak}\n{appendix}\n"), nil, before(`b\.md:2`)},
		{"text before the appendix in the first file", "chapter", doc("# A\n\n{appendix}\n", "b\n"), nil, before(`a\.md:3`)},
		{"text before the first of two", "chapter", doc("a\n\n{appendix}\n", appendixFile), nil, before(`a\.md:3`)},
		{"front matter before the appendix", "chapter", doc("---\nother: x\n---\n\n{appendix}\n", "b\n"), nil, front(`a\.md:5`)},
		{"empty front matter before the appendix", "chapter", doc(emptyFront+"{appendix}\n", "b\n"), nil, front(`a\.md:3`)},

		{"after 999", "chapter", main(map[string]string{"chapters/999-a.md": "a\n"}), nil, addMessage("chapters", "E-ADD-NUMBER", hintAddNumber)},
		{"after z", "appendix", main(map[string]string{"appendices/z-a.md": "a\n"}), nil, addMessage("appendices", "E-ADD-NUMBER", hintAddLetter)},
		{"after Z", "appendix", main(map[string]string{"appendices/Z-a.md": "a\n"}), nil, addMessage("appendices", "E-ADD-NUMBER", hintAddLetter)},

		{"chapters is a file", "chapter", main(map[string]string{"chapters": "a\n"}), nil, write("chapters", hintAddInTheWay)},
		{"appendices is a file", "appendix", main(map[string]string{"appendices": "a\n"}), nil, write("appendices", hintAddInTheWay)},
		{"chapters is a link", "chapter", main(map[string]string{"real/01-a.md": "a\n"}), map[string]string{"chapters": "real"}, write("chapters", hintAddLink)},
		{"appendices is a link", "appendix", main(map[string]string{"real/a-a.md": "a\n"}), map[string]string{"appendices": "real"}, write("appendices", hintAddLink)},
		{"chapters is a link to a missing directory", "chapter", main(map[string]string{}), map[string]string{"chapters": "gone"}, write("chapters", hintAddLink)},
		{"pgm.yml is a link", "appendix", map[string]string{"real.yml": contentConfig("main.md"), "main.md": "a\n"},
			map[string]string{"pgm.yml": "real.yml"}, write(`pgm\.yml`, hintAddLink)},
	}
	// The rules for the shape of content are the same for an appendix.
	for _, c := range cases[:11] {
		c.kind = "appendix"
		cases = append(cases, c)
	}
	return cases
}

// setup writes the project of the case into a new working directory.
func (c addErrorCase) setup(t *testing.T) (root string) {
	t.Helper()
	root = newCwd(t)
	writeFiles(t, root, c.files)
	linkIn(t, root, c.links)
	return root
}

// Acceptance: every E-ADD-* case has the position and the hint of doc 09.
func TestAddErrors(t *testing.T) {
	for _, tc := range addErrorCases() {
		t.Run(tc.kind+" "+tc.name, func(t *testing.T) {
			root := tc.setup(t)
			wantOutput(t, addFails(t, root, ExitUser, tc.kind, "new"), tc.want)
		})
	}
}

// INV-ADD-1: an error that the checks find changes nothing, not even the time of a file.
func TestINV_ADD_1(t *testing.T) {
	for _, tc := range addErrorCases() {
		t.Run(tc.kind+" "+tc.name, func(t *testing.T) {
			root := tc.setup(t)
			times := func() map[string]string {
				out := map[string]string{}
				for name := range snapshot(t, root) {
					st, err := os.Lstat(filepath.Join(root, name))
					if err != nil {
						t.Fatal(err)
					}
					out[name] = st.Mode().String() + " " + st.ModTime().String()
				}
				return out
			}
			before := times()
			addFails(t, root, ExitUser, tc.kind, "new")
			wantUnchanged(t, before, times())
		})
	}
}

// Doc 09: a path that cannot be read or created is E-ADD-WRITE, and nothing is left behind.
func TestAddPermissions(t *testing.T) {
	notRoot(t)
	const file = "chapters/01-a.md"
	for _, tc := range []struct {
		name, path string
		mode       os.FileMode
		place      string
	}{
		{"pgm.yml is read-only", "pgm.yml", 0o444, `pgm\.yml`},
		{"chapters cannot be read", "chapters", 0o300, `chapters`},
		{"chapters is read-only", "chapters", 0o555, `chapters(/02-new\.md)?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := addProject(t, map[string]string{file: "a\n"})
			before := snapshot(t, root)
			chmod(t, tc.path, tc.mode)
			code, stdout, stderr := runAdd(t, "chapter", "new")
			chmod(t, tc.path, 0o755) // the snapshot must read it
			if code != ExitUser || stdout != "" {
				t.Errorf("exit code = %d, want %d; stdout = %q, want empty", code, ExitUser, stdout)
			}
			wantOutput(t, stderr, addMessage(tc.place, "E-ADD-WRITE", hintAddPermission))
			wantUnchanged(t, before, snapshot(t, root))
		})
	}

	t.Run("chapters cannot be created", func(t *testing.T) {
		root := addProject(t, nil)
		chmod(t, root, 0o555)
		wantOutput(t, addFails(t, root, ExitUser, "chapter", "new"), addMessage(`chapters(/01-new\.md)?`, "E-ADD-WRITE", hintAddPermission))
	})
}

// INV-ADD-6 with real permissions: the content file can be created, but pgm.yml cannot be
// replaced, because its directory is read-only. The other cases are in internal/scaffold.
func TestAddCannotReplaceConfig(t *testing.T) {
	notRoot(t)
	root := addProject(t, map[string]string{"chapters/01-a.md": "a\n"})
	chmod(t, root, 0o555)
	wantOutput(t, addFails(t, root, ExitUser, "chapter", "new"), addMessage(`pgm\.yml`, "E-ADD-WRITE", hintAddPermission))
}
