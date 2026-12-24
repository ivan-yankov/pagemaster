package typst

import (
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// platformFile matches the file names that Go builds on some platforms only.
var platformFile = regexp.MustCompile(`_(linux|darwin|windows|freebsd|unix|amd64|arm64|386|arm)\.go$`)

// platformCode describes the platform-specific code in a Go file.
func platformCode(name string, src []byte) ([]string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	var found []string
	if platformFile.MatchString(name) {
		found = append(found, "file name")
	}
	for _, group := range file.Comments {
		for _, c := range group.List {
			if group.Pos() < file.Package && constraint.IsGoBuild(c.Text) {
				found = append(found, c.Text)
			}
		}
	}
	local := ""
	for _, imp := range file.Imports {
		if path, _ := strconv.Unquote(imp.Path.Value); path == "runtime" {
			local = "runtime"
			if imp.Name != nil {
				local = imp.Name.Name
			}
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && (sel.Sel.Name == "GOOS" || sel.Sel.Name == "GOARCH") {
			if x, ok := sel.X.(*ast.Ident); ok && local != "" && x.Name == local {
				found = append(found, "runtime."+sel.Sel.Name)
			}
		}
		return true
	})
	return found, nil
}

func TestPlatformCodeDetection(t *testing.T) {
	for _, tc := range []struct {
		name, file, src string
		want            bool
	}{
		{"none", "a.go", "package a\n\n// runtime.GOOS\nvar x = \"runtime.GOOS\"\n", false},
		{"GOOS", "a.go", "package a\n\nimport \"runtime\"\n\nvar x = runtime.GOOS\n", true},
		{"GOARCH, renamed import", "a.go", "package a\n\nimport rt \"runtime\"\n\nvar x = rt.GOARCH\n", true},
		{"build constraint", "a.go", "//go:build linux\n\npackage a\n", true},
		{"file name", "a_darwin.go", "package a\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := platformCode(tc.file, []byte(tc.src))
			if err != nil {
				t.Fatal(err)
			}
			if (len(got) > 0) != tc.want {
				t.Errorf("found %q, want platform code: %t", got, tc.want)
			}
		})
	}
}

// Platform-specific code exists only in internal/fonts and internal/typst
// (doc 01, doc 02).
func TestPlatformCodeOnlyInFontsAndTypst(t *testing.T) {
	root := filepath.Join("..", "..")
	checked := 0
	for _, top := range []string{"assets", "cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() && (rel == "internal/fonts" || rel == "internal/typst") {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			found, err := platformCode(rel, src)
			if len(found) > 0 {
				t.Errorf("%s has platform-specific code: %s", rel, strings.Join(found, ", "))
			}
			checked++
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if checked < 10 {
		t.Errorf("only %d files checked; the test does not see the code", checked)
	}
}
