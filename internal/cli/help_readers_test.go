package cli

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Tests of the readers in help_doc_test.go: every broken doc and every broken help is found, so
// the tests in help_test.go cannot pass without checking anything.

const sampleReference = `# 09. CLI

## Command reference

Form of a default:

| Default | Used for |
|---|---|
| ` + "`off`" + ` | text |

### ` + "`pgm demo`" + `

Purpose: show a demo in ` + "`demo/`" + `

Usage: ` + "`pgm demo [flags]`" + `

| Flag | Default | Meaning |
|---|---|---|
| ` + "`--lang <language>`" + ` | ` + "`bg`" + ` | the language, for example ` + "`bg`" + ` |
| ` + "`--title <text>`" + ` | none: the name | the title |
| ` + "`--force`" + ` | off | overwrite files |

| Exit code | Meaning |
|---|---|
| 0 | shown |
| 2 | usage error |

Example: ` + "`pgm demo --force`" + `

### ` + "`pgm tool run`" + `

Purpose: run the tool

Usage: ` + "`pgm tool run`" + `

This command has no flags.

| Exit code | Meaning |
|---|---|
| 0 | done |

Example: ` + "`pgm tool run`" + `

### ` + "`pgm later`" + ` (not available)

Future.

## Help

### ` + "`pgm not a command section`" + `
`

const (
	sampleFlags = `Flags:
  --lang <language>   the language, for example
                      bg (default: bg)
  --title <text>      the title (default: none: the name)
  --force             overwrite files (default: off)

`
	sampleHelp = `show a demo in demo/

Usage: pgm demo [flags]

  text   about the arguments

` + sampleFlags + `Exit codes:
  0   shown
  2   usage error

Example:
  pgm demo --force
`
	sampleHelpNoFlags = `run the tool

Usage: pgm tool run

This command has no flags.

Exit codes:
  0   done

Example: pgm tool run
`
)

func sampleDocs(t *testing.T) []commandDoc {
	t.Helper()
	docs, err := parseCommandReference(sampleReference)
	if err != nil {
		t.Fatal(err)
	}
	return docs
}

// broken returns a sample with a change. It fails when the sample does not have the text old.
func broken(t *testing.T, sample, old, new string) string {
	t.Helper()
	if !strings.Contains(sample, old) {
		t.Fatalf("the sample does not contain %q", old)
	}
	return strings.Replace(sample, old, new, 1)
}

func TestParseCommandReference(t *testing.T) {
	want := []commandDoc{
		{name: "demo", purpose: "show a demo in demo/", usage: "pgm demo [flags]",
			flags: []flagDoc{
				{name: "--lang", value: "<language>", def: "bg", fixed: true, meaning: "the language, for example bg"},
				{name: "--title", value: "<text>", def: "none: the name", meaning: "the title"},
				{name: "--force", def: "off", meaning: "overwrite files"},
			},
			codes: []codeDoc{{0, "shown"}, {2, "usage error"}}, example: "pgm demo --force"},
		{name: "tool run", purpose: "run the tool", usage: "pgm tool run", codes: []codeDoc{{0, "done"}}, example: "pgm tool run"},
		{name: "later", unavailable: true},
	}
	if got := sampleDocs(t); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// A missing part, or a part of another form, is an error.
func TestParseCommandReferenceErrors(t *testing.T) {
	const (
		flagHead = "| Flag | Default | Meaning |\n|---|---|---|\n"
		flagRows = "| `--lang <language>` | `bg` | the language, for example `bg` |\n" +
			"| `--title <text>` | none: the name | the title |\n| `--force` | off | overwrite files |\n"
		codeHead = "| Exit code | Meaning |\n|---|---|\n"
		codeRows = "| 0 | shown |\n| 2 | usage error |\n"
		purpose  = "Purpose: show a demo in `demo/`\n\n"
		usage    = "Usage: `pgm demo [flags]`\n\n"
		example  = "Example: `pgm demo --force`\n"
	)
	for _, tc := range []struct{ name, old, new string }{
		{"no reference", "## Command reference", "## Commands"},
		{"no sections", sampleReference[strings.Index(sampleReference, "### "):], ""},
		{"no available command", sampleReference[strings.Index(sampleReference, "### "):strings.Index(sampleReference, "### `pgm later")], ""},
		{"heading without backticks", "### `pgm demo`", "### pgm demo"},
		{"heading with arguments", "### `pgm demo`", "### `pgm demo [dir]`"},
		{"other mark", "(not available)", "(future)"},
		{"no text for a command that is not available", "Future.\n", ""},
		{"two sections for a command", "### `pgm later`", "### `pgm demo`"},
		{"no purpose", purpose, ""},
		{"empty purpose", purpose, "Purpose: \n\n"},
		{"purpose in two lines", "show a demo in", "show a demo\nin"},
		{"no usage", usage, ""},
		{"usage without backticks", usage, "Usage: pgm demo [flags]\n\n"},
		{"usage of another command", usage, "Usage: `pgm demos`\n\n"},
		{"no flag table", flagHead + flagRows + "\n", ""},
		{"flag table without rows", flagHead + flagRows, flagHead},
		{"other header of the flags", flagHead, "| Flag | Meaning | Default |\n|---|---|---|\n"},
		{"flag table without separator", flagHead, "| Flag | Default | Meaning |\n"},
		{"flag without backticks", "`--force` |", "--force |"},
		{"flag row without default", "| `--force` | off |", "| `--force` |"},
		{"flag row with an empty default", "| `--force` | off |", "| `--force` |  |"},
		{"flag twice", "`--title <text>`", "`--lang <text>`"},
		{"off in backticks", "| off |", "| `off` |"},
		{"off for a flag with a value", "none: the name", "off"},
		{"default without a form", "none: the name", "the name"},
		{"none without text", "none: the name", "none"},
		{"other sentence for no flags", noFlagsSentence, "No flags."},
		{"no sentence for no flags", noFlagsSentence + "\n\n", ""},
		{"no exit codes", codeHead + codeRows + "\n", ""},
		{"exit code table without rows", codeHead + codeRows, codeHead},
		{"other header of the exit codes", "| Exit code | Meaning |", "| Code | Meaning |"},
		{"exit code is not a number", "| 2 | usage error |", "| two | usage error |"},
		{"exit codes not in order", codeRows, "| 2 | usage error |\n| 0 | shown |\n"},
		{"exit code twice", codeRows, codeRows + "| 2 | usage error |\n"},
		{"no example", example + "\n", ""},
		{"example without backticks", example, "Example: pgm demo --force\n"},
		{"example of another command", example, "Example: `pgm tool run`\n"},
		{"parts in another order", purpose + usage, usage + purpose},
		{"other text in the section", example, example + "\nMore.\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if docs, err := parseCommandReference(broken(t, sampleReference, tc.old, tc.new)); err == nil {
				t.Errorf("no error, got %+v", docs)
			}
		})
	}
}

// Both directions between the command table and doc 09.
func TestPairCommands(t *testing.T) {
	docs := sampleDocs(t)
	pairs, err := pairCommands([]string{"demo", "tool", "help"}, docs)
	if err != nil || len(pairs) != 2 || pairs["demo"].name != "demo" || pairs["tool"].name != "tool run" {
		t.Errorf("pairs = %+v, error = %v", pairs, err)
	}
	for _, tc := range []struct {
		name  string
		table []string
		docs  []commandDoc
	}{
		{"section without a command", []string{"demo", "help"}, docs},
		{"command without a section", []string{"demo", "tool", "new", "help"}, docs},
		{"command that is not available", []string{"demo", "tool", "later", "help"}, docs},
		{"two sections for a command", []string{"demo", "tool", "help"}, append(slices.Clone(docs), commandDoc{name: "tool stop"})},
		{"section for help", []string{"demo", "tool", "help"}, append(slices.Clone(docs), commandDoc{name: "help"})},
	} {
		if _, err := pairCommands(tc.table, tc.docs); err == nil {
			t.Errorf("%s: no error", tc.name)
		}
	}
}

// Whatever is missing or different in the help is found.
func TestCompareHelp(t *testing.T) {
	docs := sampleDocs(t)
	demo, tool := docs[0], docs[1]
	for _, good := range []struct {
		doc  commandDoc
		help string
	}{
		{demo, sampleHelp},
		{tool, sampleHelpNoFlags},
		{demo, broken(t, sampleHelp, "overwrite files (default: off)", "off; overwrite files")},
	} {
		if problems := compareHelp(good.doc, good.help); len(problems) > 0 {
			t.Errorf("good help of %s: %q", good.doc.name, problems)
		}
	}
	const (
		force = "  --force             overwrite files (default: off)\n"
		codes = "Exit codes:\n  0   shown\n  2   usage error\n"
	)
	for _, tc := range []struct{ name, old, new string }{
		{"empty", sampleHelp, ""},
		{"only the usage line", sampleHelp, "Usage: pgm demo [flags]\n"},
		{"no purpose", "show a demo in demo/\n\n", ""},
		{"other purpose", "show a demo", "shows a demo"},
		{"no usage", "Usage: pgm demo [flags]\n", ""},
		{"other usage", "pgm demo [flags]", "pgm demo"},
		{"flag removed", force, ""},
		{"flag added", force, force + "  --more              more (default: off)\n"},
		{"flag without its placeholder", "--title <text>", "--title"},
		{"flags in another order", sampleFlags, "Flags:\n" + force + strings.TrimPrefix(strings.Replace(sampleFlags, force, "", 1), "Flags:\n")},
		{"other meaning", "the title", "a title"},
		{"no default", " (default: off)", ""},
		{"default only in the meaning", " (default: bg)", ""},
		{"other default", "(default: bg)", "(default: en)"},
		{"longer default", "(default: bg)", "(default: bg or en)"},
		{"no flags at all", sampleFlags, ""},
		{"says that it has no flags", sampleFlags, noFlagsSentence + "\n\n"},
		{"exit code removed", "  2   usage error\n", ""},
		{"exit code added", "  2   usage error\n", "  2   usage error\n  4   internal error\n"},
		{"other meaning of an exit code", "shown", "not shown"},
		{"no exit codes", codes, ""},
		{"no example", "Example:\n  pgm demo --force\n", ""},
		{"other example", "pgm demo --force", "pgm demo"},
		{"two examples", "pgm demo --force", "pgm demo --force\n  pgm demo"},
		{"example before the exit codes", "Exit codes:", "Example: pgm demo --force\n\nExit codes:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if len(compareHelp(demo, broken(t, sampleHelp, tc.old, tc.new))) == 0 {
				t.Error("no difference found")
			}
		})
	}
	if len(compareHelp(tool, broken(t, sampleHelpNoFlags, noFlagsSentence+"\n\n", ""))) == 0 {
		t.Error("a missing sentence for no flags was not found")
	}
}
