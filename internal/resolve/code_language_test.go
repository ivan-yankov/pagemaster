package resolve

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/ir"
	"github.com/ivan-yankov/pagemaster/internal/md"
)

// Tests for task 031: the warning for an unknown language of a code block (doc 03, Code
// blocks; D-59).

const (
	codeUnknownLang = "W-SRC-CODE-LANG"
	codeLangHint    = `use a language name that Typst knows, such as "python", or remove the name`
)

// codeWarnings returns the warnings of a document without errors.
func codeWarnings(t *testing.T, src string) []string {
	t.Helper()
	_, res, errs := checkFiles(t, "", file("main.md", src))
	wantPlaces(t, errs, nil)
	for _, w := range res.Warnings {
		if w.Hint != codeLangHint {
			t.Errorf("hint = %q\nwant   %q", w.Hint, codeLangHint)
		}
	}
	wantHints(t, res.Warnings)
	return places(res.Warnings)
}

// Acceptance: a language that Typst does not know is a warning at the opening fence, one per
// block, in document order and wherever the block stands. A block without a language has none.
func TestCodeLanguageWarning(t *testing.T) {
	const src = "```nolang\na\n```\n\n~~~ golang extra words\nb\n~~~\n\n```\nc\n```\n\n- ```text\n  d\n  ```\n\n" +
		"::: {.abstract}\n  ```shell\n  e\n  ```\n:::\n\n> ```console\n> f\n> ```\n\n```python\ng\n```\n\n```nolang\nh\n```\n\n`nolang`\n\n```{=typst}\ni\n```\n"
	_, res, errs := checkFiles(t, "", file("a.md", src), file("b.md", "text\n\n```foo\n```\n"))
	wantPlaces(t, errs, nil)
	wantPlaces(t, res.Warnings, []string{
		at("a.md:1:1", codeUnknownLang), at("a.md:5:1", codeUnknownLang), at("a.md:13:3", codeUnknownLang), at("a.md:18:3", codeUnknownLang),
		at("a.md:23:3", codeUnknownLang), at("a.md:31:1", codeUnknownLang), at("b.md:3:1", codeUnknownLang),
	})
	for i, lang := range []string{"nolang", "golang", "text", "shell", "console", "nolang", "foo"} {
		if i >= len(res.Warnings) {
			break
		}
		if want := `unknown code language "` + lang + `"; the block is printed as plain text`; res.Warnings[i].Message != want {
			t.Errorf("message = %q\nwant      %q", res.Warnings[i].Message, want)
		}
		if res.Warnings[i].Hint != codeLangHint {
			t.Errorf("hint = %q\nwant   %q", res.Warnings[i].Hint, codeLangHint)
		}
	}
}

// Every name of the list for the pinned Typst that is one word gives no warning, in any case of
// its letters. typst-languages.txt is a copy of spike/031-footnotes-code/out/languages.txt.
func TestKnownCodeLanguages(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "typst-languages.txt"))
	if err != nil {
		t.Fatal(err)
	}
	names := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(names) != 641 {
		t.Fatalf("%d names, want the 641 of doc 03", len(names))
	}
	var lower, upper strings.Builder
	words := 0
	for _, name := range names {
		if strings.Contains(name, " ") {
			continue // it can never match one word
		}
		words++
		lower.WriteString("```" + name + "\nx\n```\n\n")
		upper.WriteString("```" + strings.ToUpper(name) + "\nx\n```\n\n")
	}
	for name, src := range map[string]string{"as in the list": lower.String(), "upper case": upper.String()} {
		t.Run(name, func(t *testing.T) {
			c, err := md.ParseFiles([]md.File{file("main.md", src)})
			if err != nil {
				t.Fatal(err)
			}
			if len(c.Doc.Children) != words {
				t.Fatalf("the source has %d blocks, want %d", len(c.Doc.Children), words)
			}
			if got := codeWarnings(t, src); len(got) > 0 {
				t.Errorf("%d known languages give a warning, first %v", len(got), got[0])
			}
		})
	}
}

// Names that Typst does not know, some of them close to known ones (the check of the spike).
func TestUnknownCodeLanguages(t *testing.T) {
	for _, name := range []string{
		"foo", "golang", "text", "shell", "console", "csharp", "jsonc", "python2", "source.python", "text.plain",
		"boundary_begin", "powershell", "mermaid", "octave", "none", ".py", "plain", "питон",
	} {
		t.Run(name, func(t *testing.T) {
			if got := codeWarnings(t, "```"+name+"\nx\n```\n"); len(got) != 1 || got[0] != at("main.md:1:1", codeUnknownLang) {
				t.Errorf("warnings = %v, want one %s at main.md:1:1", got, codeUnknownLang)
			}
		})
	}
}

// A block whose info string is the error E-SRC-RAW has no second message.
func TestCodeLanguageAfterRawError(t *testing.T) {
	doc := &ir.Document{Pos: ir.Pos{File: "main.md", Line: 1, Col: 1}}
	for i, lang := range []string{"{=html}", "{.python}", "{ =typst }", "{", "nolang"} {
		doc.Children = append(doc.Children, &ir.CodeBlock{Pos: ir.Pos{File: "main.md", Line: 4*i + 1, Col: 1}, Lang: lang, Text: "x\n"})
	}
	res, err := Check(doc, ir.NewLabels(), nil, testConfig(t, "en", []string{"{n}"}), Options{})
	if err != nil {
		t.Fatal(err)
	}
	wantPlaces(t, res.Warnings, []string{at("main.md:17:1", codeUnknownLang)})
}
