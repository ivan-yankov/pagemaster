package cli

import (
	"bytes"
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ivan-yankov/pagemaster/internal/typst"
)

// Tests for task 060: the help of every command (doc 09, Command reference and Help; D-68). The
// commands come from commands(), the texts from doc 09, and the flags from the flag sets that the
// commands parse with. The readers are in help_doc_test.go.

// tableCommand is a command of the command table with its section of doc 09.
type tableCommand struct {
	name string // in the command table, for example "setup"
	doc  commandDoc
}

// words returns the command as arguments of pgm, for example "setup", "typst".
func (c tableCommand) words() []string { return strings.Fields(c.doc.name) }

// tableCommands returns every command of the command table except help, in its order. It fails
// when the table and doc 09 do not have the same commands. Call it before chdir.
func tableCommands(t *testing.T) []tableCommand {
	t.Helper()
	var names []string
	for _, c := range commands() {
		names = append(names, c.name)
	}
	pairs, err := pairCommands(names, readCommandReference(t))
	if err != nil {
		t.Fatal(err)
	}
	var out []tableCommand
	for _, name := range names {
		if name != "help" {
			out = append(out, tableCommand{name, pairs[name]})
		}
	}
	return out
}

// helpForms returns every way to ask for the help of c, also by its first word only.
func (c tableCommand) helpForms() [][]string {
	var forms [][]string
	for _, words := range [][]string{c.words(), {c.name}} {
		forms = append(forms, append(slices.Clone(words), "--help"), append(slices.Clone(words), "-h"), append([]string{"help"}, words...))
	}
	return forms
}

// helpOutput runs pgm, which must print to stdout only and exit with 0.
func helpOutput(t *testing.T, args ...string) string {
	t.Helper()
	code, stdout, stderr := run(args, testVersion)
	if code != ExitOK || stdout == "" || stderr != "" {
		t.Errorf("pgm %q: exit code = %d, stdout = %q, stderr = %q; want help on stdout and exit code %d", args, code, stdout, stderr, ExitOK)
	}
	return stdout
}

// runWithFlags runs pgm with a release that cannot be downloaded, and returns the flag sets that
// the command parsed with.
func runWithFlags(args []string) (code int, stdout, stderr string, sets []*flag.FlagSet) {
	var out, errb bytes.Buffer
	code = dispatch(env{
		stdout: &out, stderr: &errb, version: testVersion,
		release: typst.Release{BaseURL: "http://127.0.0.1:1", Platform: "linux/amd64",
			Assets: map[string]typst.Asset{"linux/amd64": {Target: "none", SHA256: strings.Repeat("0", 64)}}},
		onFlags: func(fs *flag.FlagSet) { sets = append(sets, fs) },
	}, args)
	return code, out.String(), errb.String(), sets
}

// definedFlags returns the flags of a flag set by their name with "--".
func definedFlags(fs *flag.FlagSet) map[string]*flag.Flag {
	out := map[string]*flag.Flag{}
	fs.VisitAll(func(f *flag.Flag) { out["--"+f.Name] = f })
	return out
}

// flagNames returns the names of the flags in the rows of a help.
func flagNames(h commandHelp) []string {
	var names []string
	for _, row := range h.flags {
		name, _, _ := strings.Cut(row.key, " ")
		names = append(names, name)
	}
	return names
}

// Acceptance: --help prints purpose, usage, flags with defaults, exit codes and example, in the
// order and with the texts of doc 09; a command without flags says so. That a missing flag or exit
// code, or another form of doc 09, fails here is tested in help_readers_test.go.
func TestHelpMatchesDoc(t *testing.T) {
	for _, c := range tableCommands(t) {
		t.Run(c.name, func(t *testing.T) {
			stdout := helpOutput(t, append(c.words(), "--help")...)
			for _, problem := range compareHelp(c.doc, stdout) {
				t.Error(problem)
			}
			if t.Failed() {
				t.Logf("help:\n%s", stdout)
			}
		})
	}
}

// Acceptance: -h, --help and `pgm help <command>` print the same text.
func TestHelpForms(t *testing.T) {
	for _, c := range tableCommands(t) {
		t.Run(c.name, func(t *testing.T) {
			forms := c.helpForms()
			want := helpOutput(t, forms[0]...)
			for _, form := range forms[1:] {
				if got := helpOutput(t, form...); got != want {
					t.Errorf("pgm %q:\n%s\nwant the text of pgm %q:\n%s", form, got, forms[0], want)
				}
			}
		})
	}
}

// Acceptance: the four forms of doc 09 for setup give the same text, also with -h before typst.
func TestHelpSetup(t *testing.T) {
	want := helpOutput(t, "setup", "typst", "--help")
	if !strings.Contains(want, "Usage: pgm setup typst\n") {
		t.Errorf("not the help of pgm setup typst:\n%s", want)
	}
	for _, args := range [][]string{{"setup", "--help"}, {"help", "setup"}, {"help", "setup", "typst"}, {"setup", "-h", "typst"}} {
		if got := helpOutput(t, args...); got != want {
			t.Errorf("pgm %q:\n%s\nwant:\n%s", args, got, want)
		}
	}
}

// Acceptance: an unknown command or too many arguments of `pgm help` are usage errors that name
// the argument. A command that is not available is unknown.
func TestHelpUsageErrors(t *testing.T) {
	type usageCase struct {
		args []string
		says string
	}
	cases := []usageCase{
		{[]string{"help", "nosuch"}, "nosuch"},
		{[]string{"help", "build", "extra"}, "extra"},
		{[]string{"help", "setup", "nosuch"}, "nosuch"},
		{[]string{"help", "setup", "typst", "extra"}, "extra"},
		{[]string{"help", "help", "extra"}, "extra"},
	}
	for _, doc := range readCommandReference(t) {
		if doc.unavailable {
			cases = append(cases, usageCase{[]string{doc.name}, doc.name}, usageCase{[]string{"help", doc.name}, doc.name})
		}
	}
	for _, tc := range cases {
		code, stdout, stderr := run(tc.args, testVersion)
		if code != ExitUsage || stdout != "" {
			t.Errorf("pgm %q: exit code = %d, stdout = %q; want %d and nothing", tc.args, code, stdout, ExitUsage)
		}
		if message, _, _ := strings.Cut(stderr, "\n"); !strings.Contains(message, strconv.Quote(tc.says)) {
			t.Errorf("pgm %q: the message does not name %q: %q", tc.args, tc.says, message)
		}
	}
}

// Acceptance: the command list has every available command in the order of doc 09 with the purpose
// of its help, then help, and ends with how to get the help of one command. `pgm help` has no help
// of its own.
func TestHelpCommandList(t *testing.T) {
	stdout := helpOutput(t, "help")
	for _, args := range [][]string{{"-h"}, {"--help"}, {"help", "help"}, {"help", "-h"}, {"help", "--help"}} {
		if got := helpOutput(t, args...); got != stdout {
			t.Errorf("pgm %q:\n%s\nwant the command list:\n%s", args, got, stdout)
		}
	}

	var want []string
	for _, doc := range readCommandReference(t) {
		if !doc.unavailable {
			want = append(want, doc.name+" "+doc.purpose)
		}
	}
	// The entries are the first lines that are indented; the rest follows them.
	var got []string
	rest := ""
	for _, line := range strings.SplitAfter(stdout, "\n") {
		if rest == "" && strings.HasPrefix(line, "  ") {
			got = append(got, strings.Join(strings.Fields(line), " "))
		} else if len(got) > 0 {
			rest += line
		}
	}
	if len(got) == 0 || !strings.HasPrefix(got[len(got)-1], "help ") {
		t.Fatalf("the list does not end with help:\n%s", stdout)
	}
	if got = got[:len(got)-1]; !slices.Equal(got, want) {
		t.Errorf("commands:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, s := range []string{"pgm help <command>", "pgm <command> --help"} {
		if !strings.Contains(rest, s) {
			t.Errorf("the text after the list does not contain %q:\n%s", s, rest)
		}
	}
}

// Acceptance: help works outside a project and without Typst, and writes no file.
func TestHelpWithoutProject(t *testing.T) {
	all := tableCommands(t)
	root := newCwd(t)
	noTypst(t)
	for _, c := range all {
		for _, form := range c.helpForms() {
			if stdout := helpOutput(t, form...); !strings.HasPrefix(stdout, c.doc.purpose+"\n") {
				t.Errorf("pgm %q does not print the help:\n%s", form, stdout)
			}
		}
	}
	helpOutput(t, "help")
	for _, dir := range []string{root, os.Getenv("PGM_HOME")} {
		if files := snapshot(t, dir); len(files) != 1 { // the directory itself
			t.Errorf("the help wrote files: %q", files)
		}
	}
}

var flagInText = regexp.MustCompile(`(?:^|[^\w-])(--?[a-z][a-z-]*)`)

// Acceptance: the help and doc 09 have the flags that the command defines, and no other flag is
// named anywhere in the help. The defaults are those of the flags.
func TestHelpMatchesFlagSet(t *testing.T) {
	for _, c := range tableCommands(t) {
		t.Run(c.name, func(t *testing.T) {
			_, stdout, _, sets := runWithFlags(append(c.words(), "-h"))
			if len(sets) == 0 {
				t.Fatal("env.onFlags saw no flag set")
			}
			help, err := parseHelp(stdout)
			if err != nil {
				t.Errorf("%v\nhelp:\n%s", err, stdout)
			}
			for _, fs := range sets {
				defined := definedFlags(fs)
				for name := range defined {
					if !slices.Contains(flagNames(help), name) {
						t.Errorf("the command defines %s, but its help has no row for it", name)
					}
					if !slices.ContainsFunc(c.doc.flags, func(d flagDoc) bool { return d.name == name }) {
						t.Errorf("the command defines %s, but doc 09 does not have it", name)
					}
				}
				for _, m := range flagInText.FindAllStringSubmatch(stdout, -1) {
					if defined[m[1]] == nil {
						t.Errorf("the help names %s, but the command does not define it", m[1])
					}
				}
				for _, doc := range c.doc.flags {
					f := defined[doc.name]
					if f == nil {
						t.Errorf("doc 09 has %s, but the command does not define it", doc.name)
						continue
					}
					want := "" // no fixed default
					switch {
					case doc.fixed:
						want = doc.def
					case doc.value == "":
						want = "false"
					}
					if f.DefValue != want {
						t.Errorf("%s: DefValue = %q, want %q for the default %q of doc 09", doc.name, f.DefValue, want, doc.def)
					}
					b, ok := f.Value.(interface{ IsBoolFlag() bool })
					if isBool := ok && b.IsBoolFlag(); isBool != (doc.value == "") {
						t.Errorf("%s: is a flag without a value = %t, but doc 09 has the placeholder %q", doc.name, isBool, doc.value)
					}
				}
			}
		})
	}
}

// Acceptance: the example of each command is parsed without a usage error. The examples run in a
// temporary project, without Typst and with a release that cannot be downloaded, so some of them
// end with another error, but with an exit code of doc 09.
func TestHelpExamples(t *testing.T) {
	for _, c := range tableCommands(t) {
		t.Run(c.name, func(t *testing.T) {
			addProject(t, nil)
			noTypst(t)
			// TestHelpMatchesDoc compares the example of the doc with that of the help.
			if strings.ContainsAny(c.doc.example, "\"'\\$") {
				t.Fatalf("this test cannot split the example %q into arguments", c.doc.example)
			}
			code, stdout, stderr, sets := runWithFlags(strings.Fields(c.doc.example)[1:])
			if code == ExitUsage || !slices.ContainsFunc(c.doc.codes, func(d codeDoc) bool { return d.code == code }) {
				t.Errorf("%s: exit code = %d, want one of %v without a usage error\n%s%s", c.doc.example, code, c.doc.codes, stdout, stderr)
			}
			// A normal run parses with the same flags as -h.
			if len(sets) == 0 {
				t.Error("env.onFlags saw no flag set")
			}
			for _, fs := range sets {
				if n := len(definedFlags(fs)); n != len(c.doc.flags) {
					t.Errorf("%s: parsed with %d flags, doc 09 has %d", c.doc.example, n, len(c.doc.flags))
				}
			}
		})
	}
}

// Acceptance: the texts of a command are written in one place. No purpose and no usage stands
// twice in the string literals of the package. A usage without arguments is only the name of the
// command, which other messages may contain.
func TestHelpTextsInOnePlace(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var literals []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				literals = append(literals, s)
			}
			return true
		})
	}
	if len(literals) == 0 {
		t.Fatal("no string literals found")
	}
	for _, c := range tableCommands(t) {
		texts := []string{c.doc.purpose}
		if c.doc.usage != "pgm "+c.doc.name {
			texts = append(texts, c.doc.usage)
		}
		for _, text := range texts {
			n := 0
			for _, s := range literals {
				n += strings.Count(s, text)
			}
			if n > 1 {
				t.Errorf("pgm %s: %q is written %d times in the package, want once", c.doc.name, text, n)
			}
		}
	}
}
