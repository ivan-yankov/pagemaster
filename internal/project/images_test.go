package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Tests for task 031: the image files of figures (doc 03, Figures, Image file; doc 04,
// Project error codes; doc 11, Referenced paths; D-59). What pgm check and pgm build print is
// tested in internal/cli/image_files_test.go.

const (
	codeImageOutside = "E-PRJ-IMAGE-OUTSIDE"
	imageOutsideHint = "keep the image and the content file that uses it in the project directory, or link to the image there"
)

// imageTree writes root/project and root/other with images and links, and returns root.
func imageTree(t *testing.T) (root string) {
	t.Helper()
	root = realTempDir(t)
	for _, name := range []string{
		"project/a.png", "project/a b (1).png", "project/img/a.png", "project/chapters/a.png", "project/chapters/build/a.png",
		"project/build/a.png", "project/build/sub/a.png", "project/builds/a.png", "project/dir.png/x",
		"other/a.png", "other/build/a.png",
	} {
		writeFile(t, filepath.Join(root, filepath.FromSlash(name)), "image")
	}
	p := filepath.Join(root, "project")
	for link, target := range map[string]string{
		"project/outside.png":       "../other/a.png",      // allowed
		"project/outside":           "../other",            // allowed, also for the files in it
		"project/gone.png":          "nothing.png",         // a link to nothing
		"project/outside-gone.png":  "../other/gone.png",   // the same outside
		"project/inbuild.png":       "build/a.png",         //
		"project/inbuild":           "build",               //
		"project/twice.png":         "inbuild.png",         //
		"project/good.png":          "img/a.png",           //
		"project/build/link.png":    "../a.png",            // in build/, whatever its target is
		"project/through-build.png": "build/link.png",      // through build/ to a file that is not there
		"projectlink":               "project",             //
		"other/back":                p,                     //
		"project/chapters/up.png":   "../../other/a.png",   //
		"project/loop.png":          "loop.png",            //
		"project/absolute.png":      root + "/other/a.png", //
	} {
		symlink(t, filepath.FromSlash(target), filepath.Join(root, filepath.FromSlash(link)))
	}
	return root
}

// checkImages loads root/project with one content file and returns the errors of its images.
// name is its path in pgm.yml, and file its place below root.
func checkImages(t *testing.T, root, dir, name, file, src string) error {
	t.Helper()
	writeFile(t, filepath.Join(root, filepath.FromSlash(file)), src)
	writeFile(t, filepath.Join(root, "project", ConfigFile), "language: en\ncontent: ['"+name+"']\n")
	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c, err := p.ParseContent()
	if err != nil {
		t.Fatal(err)
	}
	return p.CheckImages(c.Doc)
}

// Acceptance: a missing image, one in build/ and one outside the project are errors at the !
// of the figure. The first rule that applies gives the only error. The path is that relative
// to the content file.
func TestCheckImages(t *testing.T) {
	const ok = ""
	type imageCase struct{ path, code string }
	inProject := []imageCase{
		{"a.png", ok},
		{"a b (1).png", ok},
		{"/img/a.png", ok}, // relative to the content file, like any path
		{"./img/../a.png", ok},
		{"chapters/build/a.png", ok}, // another directory with the name build
		{"builds/a.png", ok},
		{"good.png", ok},
		{"outside.png", ok},
		{"outside/a.png", ok},
		{"outside/build/a.png", ok},
		{"absolute.png", ok},

		{"missing.png", CodeMissingFile},
		{"img/missing.png", CodeMissingFile},
		{"nodir/a.png", CodeMissingFile},
		{"a.png/x", CodeMissingFile},
		{"dir.png", CodeMissingFile},
		{"img", CodeMissingFile},
		{"gone.png", CodeMissingFile},
		{"outside-gone.png", CodeMissingFile},
		{"outside/gone.png", CodeMissingFile},
		{"loop.png", CodeMissingFile},
		{"build", CodeMissingFile}, // the directory itself is not in build/

		{"../other/a.png", codeImageOutside},
		{"/../other/a.png", codeImageOutside},
		{"img/../../other/a.png", codeImageOutside},
		{"../other/missing.png", codeImageOutside}, // before the rule for missing files
		{"../other", codeImageOutside},
		{"../other/build/a.png", codeImageOutside},
		{"../a.png", codeImageOutside},

		{"build/a.png", codeBuildPath},
		{"./build/sub/a.png", codeBuildPath},
		{"img/../build/a.png", codeBuildPath},
		{"build/missing.png", codeBuildPath}, // before the rule for missing files
		{"build/link.png", codeBuildPath},
		{"inbuild.png", codeBuildPath},
		{"twice.png", codeBuildPath},
		{"through-build.png", codeBuildPath},
		{"inbuild/a.png", codeBuildPath},
		{"inbuild/missing.png", codeBuildPath},
	}
	inChapters := []imageCase{
		{"a.png", ok},
		{"../a.png", ok},
		{"build/a.png", ok},
		{"up.png", ok},
		{"img/a.png", CodeMissingFile}, // it is in the project directory, not next to the file
		{"../build/a.png", codeBuildPath},
		{"../../other/a.png", codeImageOutside},
	}
	root := imageTree(t)
	abs := filepath.ToSlash(root)
	for _, d := range projectDirs {
		for _, content := range []struct {
			name, file string
			cases      []imageCase
		}{
			{"main.md", "project/main.md", inProject},
			{"./main.md", "project/main.md", inProject},
			{abs + "/project/main.md", "project/main.md", inProject},
			{abs + "/projectlink/main.md", "project/main.md", inProject},
			{"chapters/01.md", "project/chapters/01.md", inChapters},
			{abs + "/project/chapters/01.md", "project/chapters/01.md", inChapters},
		} {
			t.Run(d.name+", "+strings.ReplaceAll(content.name, abs, "ROOT"), func(t *testing.T) {
				if d.cwd != "" {
					chdir(t, filepath.FromSlash(strings.ReplaceAll(d.cwd, "ROOT", abs)))
				}
				// All cases in one document, so the order and the number of the errors are tested too.
				var src strings.Builder
				var want []imageCase
				var lines []int
				for i, c := range content.cases {
					fmt.Fprintf(&src, "- ![x](%s)\n\n", c.path)
					if c.code != ok {
						want, lines = append(want, c), append(lines, 2*i+1)
					}
				}
				dir := filepath.FromSlash(strings.ReplaceAll(d.dir, "ROOT", abs))
				err := checkImages(t, root, dir, content.name, content.file, src.String())
				if err == nil {
					t.Fatalf("no errors, want %d", len(want))
				}
				got := map[int]string{}
				last := 0
				for _, e := range errorList(t, err) {
					if e.File != content.name || e.Col != 3 || e.Line <= last {
						t.Errorf("%v: want it at the ! in %s, after line %d", e, content.name, last)
					}
					last = e.Line
					got[e.Line] = e.Code
					if e.Hint == "" || strings.Contains(e.Hint, "\n") {
						t.Errorf("%v: hint = %q, want one line", e, e.Hint)
					}
					if e.Code == codeBuildPath && e.Hint != buildPathHint {
						t.Errorf("hint = %q\nwant   %q", e.Hint, buildPathHint)
					}
					if e.Code == codeImageOutside && e.Hint != imageOutsideHint {
						t.Errorf("hint = %q\nwant   %q", e.Hint, imageOutsideHint)
					}
					if i := (e.Line - 1) / 2; i < len(content.cases) && !strings.Contains(e.Message, strings.TrimPrefix(content.cases[i].path, "/")) {
						t.Errorf("%v: the message does not name the path %q", e, content.cases[i].path)
					}
				}
				for i, c := range want {
					if got[lines[i]] != c.code {
						t.Errorf("%q gives %q, want %s", c.path, got[lines[i]], c.code)
					}
					delete(got, lines[i])
				}
				for line, code := range got {
					t.Errorf("%q gives %s, want no error", content.cases[(line-1)/2].path, code)
				}
			})
		}
	}
}

// Acceptance: a content file outside the project cannot have images: neither one next to it,
// although the project has a file with the same name, nor one in the project. Only a path into
// build/ is another error, because that rule comes first.
func TestCheckImagesOfOutsideContent(t *testing.T) {
	root := imageTree(t)
	abs := filepath.ToSlash(root)
	for _, d := range projectDirs {
		if d.cwd != "" {
			continue // the command line does not matter for the rules here
		}
		for _, name := range []string{"../other/01.md", abs + "/other/01.md"} {
			for path, code := range map[string]string{
				"a.png":                    codeImageOutside,
				"missing.png":              codeImageOutside,
				"../project/a.png":         codeImageOutside,
				"../project/missing.png":   codeImageOutside,
				"../project/build/a.png":   codeBuildPath,
				"back/build/a.png":         codeBuildPath, // through a link
				"../projectlink/a.png":     codeImageOutside,
				"../project/inbuild/a.png": codeBuildPath,
			} {
				t.Run(d.name+", "+strings.ReplaceAll(name, abs, "ROOT")+", "+path, func(t *testing.T) {
					dir := filepath.FromSlash(strings.ReplaceAll(d.dir, "ROOT", abs))
					err := checkImages(t, root, dir, name, "other/01.md", "text\n\n![x]("+path+")\n")
					if err == nil {
						t.Fatalf("no error, want %s", code)
					}
					list := errorList(t, err)
					if len(list) != 1 || list[0].Code != code || list[0].File != name || list[0].Line != 3 || list[0].Col != 1 {
						t.Errorf("got %v, want one %s at %s:3:1", list, code, name)
					}
				})
			}
		}
	}
}

// Without a build/ directory a path into it is the same error, and a document without errors
// gives nil. Every figure of the document is checked, wherever it stands.
func TestCheckImagesEverywhere(t *testing.T) {
	root := imageTree(t)
	if err := os.RemoveAll(filepath.Join(root, "project", "build")); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "project")
	src := "::: {.abstract}\n![](build/a.png)\n:::\n\n- text\n\n  - ![x](build/a.png){#sch:x width=50%}\n\n> ![](missing.png){-}\n\n" +
		"::: {.titlepage}\n::: {.columns n=2}\n![](missing.png)\n:::\n:::\n"
	list := errorList(t, checkImages(t, root, dir, "main.md", "project/main.md", src))
	var got []string
	for _, e := range list {
		got = append(got, fmt.Sprintf("%d:%d %s", e.Line, e.Col, e.Code))
	}
	want := []string{"2:1 " + codeBuildPath, "7:5 " + codeBuildPath, "9:3 " + CodeMissingFile, "13:1 " + CodeMissingFile}
	if strings.Join(got, ", ") != strings.Join(want, ", ") {
		t.Errorf("got  %v\nwant %v", got, want)
	}
	if err := checkImages(t, root, dir, "main.md", "project/main.md", "![x](a.png)\n\ntext\n"); err != nil {
		t.Errorf("a valid image gives %v", err)
	}
}
