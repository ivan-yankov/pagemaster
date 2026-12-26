package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

// Tests for task 054: files in build/ cannot be used in pgm.yml (doc 11, "Referenced
// paths"; doc 04, "Project error codes"; D-58).

const (
	codeBuildPath = "E-PRJ-BUILD-PATH"
	buildPathHint = "move the file out of build/ and fix the path; pgm overwrites and deletes files there"
)

// pathKeys are the keys of pgm.yml that name files. source has %s for the path.
var pathKeys = []struct {
	name, ext, source string
	line, col         int
}{
	{"content", ".md", "language: en\ncontent: ['%s']\n", 2, 1},
	{"bibliography", ".bib", "content: [main.md]\nlanguage: en\nbibliography: '%s'\n", 3, 1},
	{"bibliography_style", ".csl", "content: [main.md]\nbibliography_style: '%s'\n", 2, 1},
}

// symlink creates a link, or skips the test where that is not possible.
func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create a symbolic link: %v", err)
	}
}

// realTempDir returns a temporary directory without symbolic links in its path.
func realTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// chdir changes the working directory for the rest of the test. PWD is set as a
// shell does it, so the working directory can be a symbolic link.
func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PWD", dir)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(old); err != nil {
			t.Fatalf("restore working directory: %v", err)
		}
	})
}

// buildPathTree writes root/project with files in and around its build/, and links
// to them. In the names of the cases * stands for the extension of the key.
func buildPathTree(t *testing.T) (root string) {
	t.Helper()
	root = realTempDir(t)
	p := filepath.Join(root, "project")
	writeFile(t, filepath.Join(p, "main.md"), "text\n")
	for _, key := range pathKeys {
		for _, name := range []string{
			"project/x", "project/build/x", "project/build/sub/x", "project/build/..x", "project/build.d/x",
			"project/builds/x", "project/..build/x", "project/chapters/x", "project/chapters/build/x",
			"other/build/x", "shared/x",
		} {
			writeFile(t, filepath.Join(root, filepath.FromSlash(name))+key.ext, "text\n")
		}
		symlink(t, filepath.Join("build", "x"+key.ext), filepath.Join(p, "link"+key.ext))
		symlink(t, "link"+key.ext, filepath.Join(p, "second"+key.ext))
		symlink(t, filepath.Join(p, "build", "x"+key.ext), filepath.Join(root, "shared", "link"+key.ext))
		symlink(t, filepath.Join("..", "x"+key.ext), filepath.Join(p, "build", "out"+key.ext))
		symlink(t, filepath.Join("chapters", "x"+key.ext), filepath.Join(p, "good"+key.ext))
		symlink(t, "build", filepath.Join(p, "dir"+key.ext))
	}
	symlink(t, "build", filepath.Join(p, "linked"))
	symlink(t, filepath.Join("..", "project"), filepath.Join(root, "shared", "project"))
	symlink(t, "chapters", filepath.Join(p, "goodlinked"))
	symlink(t, "project", filepath.Join(root, "projectlink"))
	return root
}

// projectDirs are the ways to name root/project on the command line. An empty cwd is
// the directory of the test.
var projectDirs = []struct{ name, cwd, dir string }{
	{"absolute", "", "ROOT/project"},
	{"dot", "ROOT/project", "."},
	{"relative", "ROOT", "project"},
	{"relative with ..", "ROOT/project/chapters", "../../project/"},
	{"symbolic link", "", "ROOT/projectlink"},
	{"relative symbolic link", "ROOT", "projectlink"},
	{"dot in a symbolic link", "ROOT/projectlink", "."},
}

// runPathCases loads the project for every path, key and way to name the project.
func runPathCases(t *testing.T, root string, paths []string, check func(t *testing.T, path string, line, col int, err error)) {
	t.Helper()
	inRoot := func(s string) string {
		return filepath.FromSlash(strings.ReplaceAll(s, "ROOT", filepath.ToSlash(root)))
	}
	for _, d := range projectDirs {
		t.Run(d.name, func(t *testing.T) {
			if d.cwd != "" {
				chdir(t, inRoot(d.cwd))
			}
			for _, key := range pathKeys {
				for _, path := range paths {
					t.Run(key.name+" "+path, func(t *testing.T) {
						path := strings.ReplaceAll(strings.ReplaceAll(path, "*", key.ext), "ROOT", filepath.ToSlash(root))
						if key.name == "bibliography_style" && !strings.HasSuffix(path, key.ext) {
							return // a style name, not a path
						}
						writeFile(t, filepath.Join(root, "project", ConfigFile), fmt.Sprintf(key.source, path))
						_, err := Load(inRoot(d.dir))
						check(t, path, key.line, key.col, err)
					})
				}
			}
		})
	}
}

// wantPathError checks that err is one error of the code at line:col that names path.
func wantPathError(t *testing.T, err error, code, path string, line, col int) {
	t.Helper()
	list := errorList(t, err)
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1:\n%v", len(list), list)
	}
	e := list[0]
	if e.Code != code || filepath.Base(e.File) != ConfigFile || e.Line != line || e.Col != col {
		t.Errorf("got %v, want %s at pgm.yml:%d:%d", e, code, line, col)
	}
	if !strings.Contains(e.Message, path) {
		t.Errorf("Message = %q does not name the path %q as written", e.Message, path)
	}
	if code == codeBuildPath && e.Hint != buildPathHint {
		t.Errorf("Hint = %q\nwant   %q", e.Hint, buildPathHint)
	}
}

// Every spelling of a path into build/ is the same error, also when there is no such file.
func TestLoadBuildPath(t *testing.T) {
	root := buildPathTree(t)
	runPathCases(t, root, []string{
		"build/x*", "./build/x*", "build//x*", "chapters/../build/x*", "../project/build/x*",
		"build/sub/x*", "build/..x*",
		"ROOT/project/build/x*", "ROOT/project/chapters/../build/x*", "ROOT/projectlink/build/x*",
		// Through symbolic links.
		"link*", "second*", "../shared/link*", "ROOT/shared/link*",
		"linked/x*", "linked/sub/x*", "../shared/project/build/x*", "ROOT/shared/project/linked/x*",
		// A link in build/ to a file outside: the path as written counts.
		"build/out*",
		// Missing files.
		"build/gone*", "./build/gone*", "chapters/../build/gone*", "build/gone/gone*",
		"ROOT/project/build/gone*", "ROOT/projectlink/build/gone*", "linked/gone*", "linked/sub/gone*",
	}, func(t *testing.T, path string, line, col int, err error) {
		wantPathError(t, err, codeBuildPath, path, line, col)
	})
}

// Paths that only look like paths into build/ stay valid.
func TestLoadBuildPathNeighbours(t *testing.T) {
	root := buildPathTree(t)
	runPathCases(t, root, []string{
		"x*", "builds/x*", "build.d/x*", "..build/x*", "chapters/build/x*", "../other/build/x*", "build/../x*",
		"ROOT/project/x*", "ROOT/project/chapters/build/x*", "ROOT/other/build/x*", "ROOT/projectlink/builds/x*",
		"good*", "goodlinked/x*", "goodlinked/build/x*",
	}, func(t *testing.T, _ string, _, _ int, err error) {
		if err != nil {
			t.Errorf("Load: %v, want no error", err)
		}
	})
}

// build itself, also through a link, is a directory; a missing file next to build/ is an
// ordinary missing file.
func TestLoadBuildPathStaysMissing(t *testing.T) {
	root := buildPathTree(t)
	runPathCases(t, root, []string{
		"build", "./build", "build/", "chapters/../build", "ROOT/project/build", "linked", "dir*",
		"gone*", "builds/gone*", "chapters/build/gone*", "../other/build/gone*", "gone/build/x*",
	}, func(t *testing.T, path string, line, col int, err error) {
		wantPathError(t, err, CodeMissingFile, path, line, col)
	})
}

// Before the first build there is no build/.
func TestLoadBuildPathWithoutBuildDir(t *testing.T) {
	dir := realTempDir(t)
	writeFile(t, filepath.Join(dir, "main.md"), "text\n")
	for _, key := range pathKeys {
		for path, code := range map[string]string{
			"build/gone" + key.ext:                          codeBuildPath,
			"./build/gone" + key.ext:                        codeBuildPath,
			filepath.ToSlash(dir) + "/build/gone" + key.ext: codeBuildPath,
			"builds/gone" + key.ext:                         CodeMissingFile,
		} {
			t.Run(key.name+" "+path, func(t *testing.T) {
				writeFile(t, filepath.Join(dir, ConfigFile), fmt.Sprintf(key.source, path))
				_, err := Load(dir)
				wantPathError(t, err, code, path, key.line, key.col)
			})
		}
	}
}

// The files of a project whose own directory is named build are not in its build/.
func TestLoadProjectNamedBuild(t *testing.T) {
	root := realTempDir(t)
	dir := filepath.Join(root, "build")
	writeFile(t, filepath.Join(dir, "main.md"), "text\n")
	for _, key := range pathKeys {
		for _, name := range []string{"x", "build/x"} {
			writeFile(t, filepath.Join(dir, filepath.FromSlash(name))+key.ext, "text\n")
		}
		for path, inBuild := range map[string]bool{
			"x": false, "../build/x": false, filepath.ToSlash(dir) + "/x": false,
			"build/x": true, "../build/build/x": true, filepath.ToSlash(dir) + "/build/x": true,
		} {
			path += key.ext
			t.Run(key.name+" "+path, func(t *testing.T) {
				writeFile(t, filepath.Join(dir, ConfigFile), fmt.Sprintf(key.source, path))
				_, err := Load(dir)
				if inBuild {
					wantPathError(t, err, codeBuildPath, path, key.line, key.col)
				} else if err != nil {
					t.Errorf("Load: %v, want no error", err)
				}
			})
		}
	}
}

// When build is a symbolic link, the path as written still counts, but a file in the
// target that is reached by another path is no error of Load.
func TestLoadBuildIsSymlink(t *testing.T) {
	root := realTempDir(t)
	dir := filepath.Join(root, "project")
	writeFile(t, filepath.Join(dir, "main.md"), "text\n")
	symlink(t, filepath.Join("..", "target"), filepath.Join(dir, "build"))
	for _, key := range pathKeys {
		writeFile(t, filepath.Join(root, "target", "x")+key.ext, "text\n")
		symlink(t, filepath.Join("..", "target", "x"+key.ext), filepath.Join(dir, "link"+key.ext))
		for path, inBuild := range map[string]bool{
			"build/x": true, "build/gone": true, filepath.ToSlash(dir) + "/build/x": true,
			"../target/x": false, "link": false, filepath.ToSlash(root) + "/target/x": false,
		} {
			path += key.ext
			t.Run(key.name+" "+path, func(t *testing.T) {
				writeFile(t, filepath.Join(dir, ConfigFile), fmt.Sprintf(key.source, path))
				_, err := Load(dir)
				if inBuild {
					wantPathError(t, err, codeBuildPath, path, key.line, key.col)
				} else if err != nil {
					t.Errorf("Load: %v, want no error", err)
				}
			})
		}
	}
}

// One error per file, in content order, together with the other errors of pgm.yml (doc
// 01, "Error policy"), also when pgm.yml does not decode.
func TestLoadBuildPathsWithOtherErrors(t *testing.T) {
	const files = "name: a/b\ncontent: [build/z.md, gone.md, main.md, ./build/a.md, build/gone.md]\n" +
		"bibliography: build/refs.bib\nbibliography_style: build/own.csl\n"
	want := []struct {
		line       int
		code, text string
	}{
		{2, config.CodeValue, "a/b.pdf"},
		{3, codeBuildPath, `"build/z.md"`},
		{3, CodeMissingFile, `"gone.md"`},
		{3, codeBuildPath, `"./build/a.md"`},
		{3, codeBuildPath, `"build/gone.md"`},
		{4, codeBuildPath, `"build/refs.bib"`},
		{5, codeBuildPath, `"build/own.csl"`},
	}
	for _, tc := range []struct{ name, first, code string }{
		{"valid keys", "language: en\n", ""},
		{"unknown key", "titel: x\n", config.CodeUnknownKey},
		{"unknown template", "template: nosuch\n", config.CodeValue},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, name := range []string{"main.md", "build/z.md", "build/a.md", "build/refs.bib", "build/own.csl"} {
				writeFile(t, filepath.Join(dir, filepath.FromSlash(name)), "text\n")
			}
			writeFile(t, filepath.Join(dir, ConfigFile), tc.first+files)
			_, err := Load(dir)
			list := errorList(t, err)
			if tc.code != "" {
				if list[0].Line != 1 || list[0].Code != tc.code {
					t.Errorf("first error = %v, want %s on line 1", list[0], tc.code)
				}
				list = list[1:]
			}
			if len(list) != len(want) {
				t.Fatalf("got %d errors, want %d:\n%v", len(list), len(want), list)
			}
			for i, w := range want {
				if e := list[i]; e.Line != w.line || e.Code != w.code || !strings.Contains(e.Message, w.text) {
					t.Errorf("error %d = %v\nwant %s on line %d with %s", i, e, w.code, w.line, w.text)
				}
			}
		})
	}
}

// Every step of a chain of links counts, not only the path as written and the final file:
// pgm would replace a link in build/. A step in build/ need not exist.
func TestLoadBuildPathLinkSteps(t *testing.T) {
	root := buildPathTree(t) // build/out* is a link to ../x*
	p := filepath.Join(root, "project")
	for _, key := range pathKeys {
		symlink(t, filepath.Join("build", "out"+key.ext), filepath.Join(p, "step"+key.ext))
		// Relative and absolute links in one chain.
		symlink(t, filepath.Join("..", "project", "step"+key.ext), filepath.Join(root, "shared", "hop"+key.ext))
		symlink(t, filepath.Join(root, "shared", "hop"+key.ext), filepath.Join(p, "chain"+key.ext))
		symlink(t, filepath.Join("build", "gone"+key.ext), filepath.Join(p, "gonelink"+key.ext))
		symlink(t, "gonelink"+key.ext, filepath.Join(p, "gonesecond"+key.ext))
		symlink(t, filepath.Join(p, "build", "gone", "gone"+key.ext), filepath.Join(root, "shared", "gonedeep"+key.ext))
	}
	symlink(t, filepath.Join("..", "chapters"), filepath.Join(p, "build", "outdir"))
	symlink(t, filepath.Join("build", "outdir"), filepath.Join(p, "stepdir"))
	runPathCases(t, root, []string{
		"step*", "chain*", "../shared/hop*", "ROOT/shared/hop*", "ROOT/projectlink/step*",
		"linked/out*", "ROOT/shared/project/linked/out*",
		"build/outdir/x*", "linked/outdir/x*", "stepdir/x*",
		"gonelink*", "gonesecond*", "../shared/gonedeep*",
	}, func(t *testing.T, path string, line, col int, err error) {
		wantPathError(t, err, codeBuildPath, path, line, col)
	})
}

// Links that never lead into build/ stay valid, however long the chain is.
func TestLoadBuildPathLinkStepsOutside(t *testing.T) {
	root := buildPathTree(t)
	p := filepath.Join(root, "project")
	for _, key := range pathKeys {
		symlink(t, filepath.Join("..", "project", "good"+key.ext), filepath.Join(root, "shared", "far"+key.ext))
		symlink(t, filepath.Join(root, "shared", "far"+key.ext), filepath.Join(p, "far"+key.ext))
		symlink(t, filepath.Join("goodlinked", "build", "x"+key.ext), filepath.Join(p, "nested"+key.ext))
		symlink(t, filepath.Join("builds", "x"+key.ext), filepath.Join(p, "builds"+key.ext))
	}
	runPathCases(t, root, []string{
		"far*", "../shared/far*", "ROOT/projectlink/far*", "nested*", "builds*",
	}, func(t *testing.T, _ string, _, _ int, err error) {
		if err != nil {
			t.Errorf("Load: %v, want no error", err)
		}
	})
}

// Before the first build a path is in build/ by the same rule as after it.
func TestLoadBuildPathLinksWithoutBuildDir(t *testing.T) {
	root := realTempDir(t)
	p := filepath.Join(root, "project")
	writeFile(t, filepath.Join(p, "main.md"), "text\n")
	writeFile(t, filepath.Join(p, "chapters", "a.md"), "text\n") // the working directory of a case
	symlink(t, "project", filepath.Join(root, "projectlink"))
	symlink(t, p, filepath.Join(root, "shared", "project"))
	symlink(t, "build", filepath.Join(p, "linked"))
	for _, key := range pathKeys {
		symlink(t, filepath.Join("build", "gone"+key.ext), filepath.Join(p, "gonelink"+key.ext))
		symlink(t, "gonelink"+key.ext, filepath.Join(p, "gonesecond"+key.ext))
		symlink(t, filepath.Join("builds", "gone"+key.ext), filepath.Join(p, "outside"+key.ext))
	}
	for _, tc := range []struct {
		code  string
		paths []string
	}{
		{codeBuildPath, []string{
			"gonelink*", "gonesecond*", "linked/gone*", "../shared/project/build/gone*",
			"ROOT/projectlink/build/gone*", "ROOT/shared/project/build/gone*", "ROOT/shared/project/build/gone/gone*",
		}},
		{CodeMissingFile, []string{"outside*", "ROOT/projectlink/gone*", "ROOT/projectlink/builds/gone*"}},
	} {
		t.Run(tc.code, func(t *testing.T) {
			runPathCases(t, root, tc.paths, func(t *testing.T, path string, line, col int, err error) {
				wantPathError(t, err, tc.code, path, line, col)
			})
		})
	}
	if _, err := os.Lstat(filepath.Join(p, "build")); !os.IsNotExist(err) {
		t.Errorf("Lstat(build) = %v, want no such file", err)
	}
}

// A loop of links ends with an error. It is a missing file, unless a step is in build/.
func TestLoadBuildPathLinkLoop(t *testing.T) {
	dir := realTempDir(t)
	writeFile(t, filepath.Join(dir, "main.md"), "text\n")
	writeFile(t, filepath.Join(dir, "build", "body.typ"), "text\n")
	for _, key := range pathKeys {
		for link, target := range map[string]string{
			"a": "b", "b": "a", "self": "self", "abs": filepath.Join(dir, "abs"),
			"in": filepath.Join("build", "in"), "build/in": filepath.Join("..", "in"),
		} {
			symlink(t, target+key.ext, filepath.Join(dir, filepath.FromSlash(link))+key.ext)
		}
		for path, code := range map[string]string{
			"a" + key.ext: CodeMissingFile, "self" + key.ext: CodeMissingFile, "abs" + key.ext: CodeMissingFile,
			"a" + key.ext + "/x" + key.ext: CodeMissingFile,
			"in" + key.ext:                 codeBuildPath,
		} {
			t.Run(key.name+" "+path, func(t *testing.T) {
				writeFile(t, filepath.Join(dir, ConfigFile), fmt.Sprintf(key.source, path))
				done := make(chan error, 1)
				go func() {
					_, err := Load(dir)
					done <- err
				}()
				select {
				case err := <-done:
					wantPathError(t, err, code, path, key.line, key.col)
				case <-time.After(10 * time.Second):
					t.Fatal("Load does not end")
				}
			})
		}
	}
}

// When build is a symbolic link, its target is not build/, also through more links and for
// a missing file.
func TestLoadBuildIsSymlinkOtherPaths(t *testing.T) {
	root := buildPathTree(t)
	p := filepath.Join(root, "project")
	if err := os.Rename(filepath.Join(p, "build"), filepath.Join(root, "target")); err != nil {
		t.Fatal(err)
	}
	symlink(t, filepath.Join("..", "target"), filepath.Join(p, "build"))
	symlink(t, filepath.Join("..", "target"), filepath.Join(p, "targetdir"))
	for _, key := range pathKeys {
		symlink(t, filepath.Join("targetdir", "x"+key.ext), filepath.Join(p, "one"+key.ext))
		symlink(t, filepath.Join(p, "one"+key.ext), filepath.Join(p, "two"+key.ext))
	}
	runPathCases(t, root, []string{
		"../target/x*", "../target/sub/x*", "ROOT/target/x*", "targetdir/x*", "one*", "two*",
	}, func(t *testing.T, _ string, _, _ int, err error) {
		if err != nil {
			t.Errorf("Load: %v, want no error", err)
		}
	})
	runPathCases(t, root, []string{"../target/gone*", "targetdir/gone*"},
		func(t *testing.T, path string, line, col int, err error) {
			wantPathError(t, err, CodeMissingFile, path, line, col)
		})
}

// ignoresCase reports whether the file system of dir ignores the case of names.
func ignoresCase(t *testing.T, dir string) bool {
	t.Helper()
	probe := filepath.Join(dir, "case-probe")
	writeFile(t, probe, "")
	defer os.Remove(probe)
	_, err := os.Stat(filepath.Join(dir, "CASE-PROBE"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return err == nil
}

// Where the file system ignores case, Build/ is build/.
func TestLoadBuildPathIgnoresCase(t *testing.T) {
	root := buildPathTree(t)
	if !ignoresCase(t, root) {
		t.Skip("the temporary directory is on a case-sensitive file system; set TMPDIR to a directory where case is ignored")
	}
	p := filepath.Join(root, "project")
	for _, key := range pathKeys {
		symlink(t, filepath.Join("Build", "x"+key.ext), filepath.Join(p, "caselink"+key.ext))
	}
	runPathCases(t, root, []string{
		"Build/x*", "./BUILD/x*", "chapters/../Build/x*", "Build/sub/x*", "Build/out*", "Build/gone*",
		"ROOT/project/Build/x*", "ROOT/projectlink/BUILD/x*", "caselink*",
	}, func(t *testing.T, path string, line, col int, err error) {
		wantPathError(t, err, codeBuildPath, path, line, col)
	})
	runPathCases(t, root, []string{"Build"}, func(t *testing.T, path string, line, col int, err error) {
		wantPathError(t, err, CodeMissingFile, path, line, col)
	})
}

// Where case counts, Build/ is another directory than build/.
func TestLoadBuildPathOtherCase(t *testing.T) {
	root := buildPathTree(t)
	if ignoresCase(t, root) {
		t.Skip("the temporary directory is on a file system that ignores case, so Build/ is build/")
	}
	p := filepath.Join(root, "project")
	for _, key := range pathKeys {
		writeFile(t, filepath.Join(p, "Build", "x"+key.ext), "text\n")
		symlink(t, filepath.Join("Build", "x"+key.ext), filepath.Join(p, "caselink"+key.ext))
	}
	runPathCases(t, root, []string{"Build/x*", "ROOT/projectlink/Build/x*", "caselink*"},
		func(t *testing.T, _ string, _, _ int, err error) {
			if err != nil {
				t.Errorf("Load: %v, want no error", err)
			}
		})
	runPathCases(t, root, []string{"Build/gone*"}, func(t *testing.T, path string, line, col int, err error) {
		wantPathError(t, err, CodeMissingFile, path, line, col)
	})
}
