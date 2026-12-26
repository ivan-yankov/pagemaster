package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Tests for task 031: pgm check and pgm build with images that cannot be used (doc 03,
// Figures, Image file; doc 04, Project error codes; D-59). All forms of paths are tested in
// internal/project/images_test.go.

const imageOutsideHint = "keep the image and the content file that uses it in the project directory, or link to the image there"

// linkIn creates links in dir from their slash-separated paths and targets.
func linkIn(t *testing.T, dir string, links map[string]string) {
	t.Helper()
	for link, target := range links {
		path := filepath.Join(dir, filepath.FromSlash(link))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.FromSlash(target), path); err != nil {
			t.Skipf("cannot create a symbolic link: %v", err)
		}
	}
}

// Acceptance: a missing image, an image in build/ and an image outside the project are one
// error each, at the ! of the figure, in pgm check and in pgm build. Nothing is written, and
// Typst is not run.
func TestImageFileRejected(t *testing.T) {
	build := regexp.QuoteMeta("(hint: " + buildPathHint + ")")
	outside := regexp.QuoteMeta("(hint: " + imageOutsideHint + ")")
	for _, tc := range []struct{ name, content, path, code, hint string }{
		{"missing", "main.md", "gone.png", "E-PRJ-MISSING-FILE", `\(hint: .+\)`},
		{"directory", "main.md", "img", "E-PRJ-MISSING-FILE", `\(hint: .+\)`},
		{"outside", "main.md", "../other/pic.png", "E-PRJ-IMAGE-OUTSIDE", outside},
		{"outside and missing", "main.md", "../other/gone.png", "E-PRJ-IMAGE-OUTSIDE", outside},
		{"build", "main.md", "build/pic.png", "E-PRJ-BUILD-PATH", build},
		{"build and missing", "main.md", "build/gone.png", "E-PRJ-BUILD-PATH", build},
		{"build through a link", "main.md", "link.png", "E-PRJ-BUILD-PATH", build},
		{"build through a linked directory", "main.md", "linked/pic.png", "E-PRJ-BUILD-PATH", build},
		// The project has files with the names of the images.
		{"outside content file", "../other/01.md", "pic.png", "E-PRJ-IMAGE-OUTSIDE", outside},
		{"outside content file that points into the project", "../other/01.md", "../project/pic.png", "E-PRJ-IMAGE-OUTSIDE", outside},
		{"outside content file that points into build", "../other/01.md", "../project/build/pic.png", "E-PRJ-BUILD-PATH", build},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newProject(t, map[string]string{
				"pgm.yml": "language: en\ncontent: [" + tc.content + "]\n",
				"pic.png": redPNG(t, 50, 10), "img/pic.png": redPNG(t, 50, 10), "build/pic.png": redPNG(t, 50, 10), "other/pic.png": redPNG(t, 50, 10),
			})
			root := filepath.Dir(dir)
			writeFile(t, filepath.Join(root, "other", "pic.png"), redPNG(t, 100, 10))
			writeFile(t, filepath.Join(dir, filepath.FromSlash(tc.content)), "text\n\n- ![alfa]("+tc.path+"){width=50%}\n")
			linkIn(t, dir, map[string]string{"link.png": "build/pic.png", "linked": "build"})
			want := regexp.QuoteMeta(tc.content) + `:3:3: error ` + tc.code + `: [^\n]*` + regexp.QuoteMeta(tc.path) + `[^\n]* ` + tc.hint + `\n`
			wantRejected(t, root, dir, want)
		})
	}
}

// The errors of the images are reported together with the other errors of the document and
// its warnings, in the usual order.
func TestImageErrorsWithOthers(t *testing.T) {
	dir := newProject(t, map[string]string{
		"pgm.yml": "language: en\ncontent: [b.md, a.md]\n",
		"b.md":    "See {@fig:gone}.\n\n![x](gone.png)\n\n```nolang\nx\n```\n\n![x](build/gone.png)\n",
		"a.md":    "![x](gone.png)\n",
	})
	want := []docDiag{
		docErr("a.md", 1, 1, "E-PRJ-MISSING-FILE", "gone.png"),
		docErr("b.md", 1, 5, "E-REF-UNKNOWN", ""),
		docErr("b.md", 3, 1, "E-PRJ-MISSING-FILE", "gone.png"),
		docWarn("b.md", 5, 1, "W-SRC-CODE-LANG", "nolang"),
		docErr("b.md", 9, 1, "E-PRJ-BUILD-PATH", "build/gone.png"),
	}
	code, _, stderr := run([]string{"check", dir}, testVersion)
	if code != ExitUser {
		t.Errorf("exit code = %d, want %d", code, ExitUser)
	}
	wantDocDiags(t, stderr, want)
	noTypst(t)
	if got := build(t, ExitUser, dir); got != stderr {
		t.Errorf("pgm build prints\n%s\npgm check\n%s", got, stderr)
	}
}

// Acceptance: a symbolic link inside the project to an image outside of it builds, and the
// image is the one that the link names. So does a linked directory.
func TestIntegrationImageThroughLink(t *testing.T) {
	realTypst(t)
	dir := elementProject(t, "![alfa](img/link.png)\n\n![bravo](linked/pic.png)\n", noFooter, map[string]string{"pic.png": redPNG(t, 50, 10)})
	writeFile(t, filepath.Join(filepath.Dir(dir), "other", "pic.png"), redPNG(t, 100, 10))
	linkIn(t, dir, map[string]string{"img/link.png": "../../other/pic.png", "linked": "../other"})
	if code, _, stderr := run([]string{"check", dir}, testVersion); code != ExitOK || stderr != "" {
		t.Errorf("pgm check: exit code = %d, stderr = %q", code, stderr)
	}
	wantLines(t, printed(t, dir, "document.pdf"), "Figure 0.1. alfa", "Figure 0.2. bravo")
	images := redBoxes(renderBuild(t, dir))
	if len(images) != 2 {
		t.Fatalf("%d images, want 2", len(images))
	}
	for i, b := range images {
		wantPixels(t, fmt.Sprintf("width of image %d", i+1), b.right-b.left, 100)
	}
}

// The content of an image is not checked: a damaged file passes pgm check, and is an error of
// Typst at the line of the figure in pgm build (doc 03, Figures).
func TestIntegrationDamagedImage(t *testing.T) {
	realTypst(t)
	dir := elementProject(t, "text\n\n![alfa](bad.png)\n", noFooter, map[string]string{"bad.png": "no image"})
	if code, _, stderr := run([]string{"check", dir}, testVersion); code != ExitOK || stderr != "" {
		t.Errorf("pgm check: exit code = %d, stderr = %q, want no messages", code, stderr)
	}
	if stderr := build(t, ExitUser, dir); !strings.HasPrefix(stderr, "main.md:3: error E-TYPST-COMPILE: ") {
		t.Errorf("stderr = %q, want E-TYPST-COMPILE at main.md:3", stderr)
	}
}
