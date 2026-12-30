package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Readers for the tests of the help (task 060; D-68): one for the Command reference of doc 09, one
// for the output of `pgm <command> --help`, and the comparison of both. They are strict, so that
// another form of the doc or of the help is an error and not a check of nothing. Their own tests
// are in help_readers_test.go.

// commandDoc is one command section of doc 09. The texts have no backticks.
type commandDoc struct {
	name        string // without "pgm", for example "setup typst"
	unavailable bool   // marked "(not available)"; the other fields are empty
	purpose     string
	usage       string
	flags       []flagDoc // empty: the doc says that the command has no flags
	codes       []codeDoc
	example     string
}

type flagDoc struct {
	name    string // with "--"
	value   string // placeholder with "<>"; empty for a flag without a value
	def     string // as in the doc, without backticks
	fixed   bool   // def is a value of the flag, not "off" or "none: ..."
	meaning string
}

func (f flagDoc) spec() string { return strings.TrimSpace(f.name + " " + f.value) }

type codeDoc struct {
	code    int
	meaning string
}

const noFlagsSentence = "This command has no flags."

var (
	docHeading = regexp.MustCompile("^`pgm ([a-z]+(?: [a-z]+)*)`( \\(not available\\))?$")
	docCode    = regexp.MustCompile("^`([^`]+)`$")
	docFlag    = regexp.MustCompile("^`(--[a-z][a-z-]*)(?: (<[^<>`]+>))?`$")
	docNone    = regexp.MustCompile(`^none: \S`)
)

// parseCommandReference reads the section "Command reference" of doc 09.
func parseCommandReference(text string) ([]commandDoc, error) {
	const start = "\n## Command reference\n"
	if strings.Count(text, start) != 1 {
		return nil, errors.New(`the doc must have one section "## Command reference"`)
	}
	_, reference, _ := strings.Cut(text, start)
	reference, _, _ = strings.Cut(reference, "\n## ")

	var docs []commandDoc
	available := 0
	for _, section := range strings.Split(reference, "\n### ")[1:] {
		heading, body, _ := strings.Cut(section, "\n")
		doc, err := parseCommandSection(heading, body)
		if err != nil {
			return nil, fmt.Errorf("section %q: %w", heading, err)
		}
		if slices.ContainsFunc(docs, func(d commandDoc) bool { return d.name == doc.name }) {
			return nil, fmt.Errorf("two sections for pgm %s", doc.name)
		}
		if !doc.unavailable {
			available++
		}
		docs = append(docs, doc)
	}
	if available == 0 {
		return nil, errors.New("the Command reference has no section of an available command")
	}
	return docs, nil
}

func parseCommandSection(heading, body string) (doc commandDoc, err error) {
	m := docHeading.FindStringSubmatch(heading)
	if m == nil {
		return doc, errors.New("the heading is not a command in backticks")
	}
	doc.name, doc.unavailable = m[1], m[2] != ""
	if doc.unavailable {
		if strings.TrimSpace(body) == "" {
			return doc, errors.New("no text")
		}
		return doc, nil
	}
	parts := strings.Split(strings.Trim(body, "\n"), "\n\n")
	if len(parts) != 5 {
		return doc, fmt.Errorf("%d parts below the heading, want 5: purpose, usage, flags, exit codes, example", len(parts))
	}

	purpose, ok := strings.CutPrefix(parts[0], "Purpose: ")
	if !ok || strings.TrimSpace(purpose) == "" || strings.Contains(purpose, "\n") {
		return doc, fmt.Errorf("not a purpose line: %q", parts[0])
	}
	doc.purpose = plain(purpose)
	if doc.usage, err = commandLine(parts[1], "Usage: ", doc.name); err != nil {
		return doc, err
	}

	if parts[2] != noFlagsSentence {
		rows, err := parseTable(parts[2], "Flag", "Default", "Meaning")
		if err != nil {
			return doc, err
		}
		for _, row := range rows {
			f, err := parseFlagRow(row)
			if err != nil {
				return doc, err
			}
			if slices.ContainsFunc(doc.flags, func(g flagDoc) bool { return g.name == f.name }) {
				return doc, fmt.Errorf("two rows for %s", f.name)
			}
			doc.flags = append(doc.flags, f)
		}
	}

	rows, err := parseTable(parts[3], "Exit code", "Meaning")
	if err != nil {
		return doc, err
	}
	for i, row := range rows {
		code, err := strconv.Atoi(row[0])
		if err != nil {
			return doc, fmt.Errorf("exit code %q is not a number", row[0])
		}
		if i > 0 && code <= doc.codes[i-1].code {
			return doc, fmt.Errorf("exit code %d is not in ascending order", code)
		}
		doc.codes = append(doc.codes, codeDoc{code, plain(row[1])})
	}
	doc.example, err = commandLine(parts[4], "Example: ", doc.name)
	return doc, err
}

func parseFlagRow(row []string) (flagDoc, error) {
	m := docFlag.FindStringSubmatch(row[0])
	if m == nil {
		return flagDoc{}, fmt.Errorf("not a flag: %q", row[0])
	}
	f := flagDoc{name: m[1], value: m[2], def: plain(row[1]), fixed: docCode.MatchString(row[1]), meaning: plain(row[2])}
	switch {
	case f.value == "" && row[1] != "off":
		return f, fmt.Errorf("%s takes no value, so its default must be off, not %q", f.name, row[1])
	case f.value != "" && !f.fixed && !docNone.MatchString(row[1]):
		return f, fmt.Errorf("%s: the default %q has none of the forms of doc 09", f.name, row[1])
	}
	return f, nil
}

// commandLine reads a line with a prefix and one command line in backticks.
func commandLine(line, prefix, name string) (string, error) {
	rest, ok := strings.CutPrefix(line, prefix)
	m := docCode.FindStringSubmatch(rest)
	if !ok || m == nil || strings.Contains(line, "\n") {
		return "", fmt.Errorf("%q is not %q and a command in backticks", line, prefix)
	}
	if m[1] != "pgm "+name && !strings.HasPrefix(m[1], "pgm "+name+" ") {
		return "", fmt.Errorf("%q is not a command line of pgm %s", m[1], name)
	}
	return m[1], nil
}

// parseTable returns the cells of the rows of a table, which must have at least one.
func parseTable(text string, header ...string) ([][]string, error) {
	lines := strings.Split(text, "\n")
	head := "| " + strings.Join(header, " | ") + " |"
	if len(lines) < 3 || lines[0] != head || lines[1] != "|"+strings.Repeat("---|", len(header)) {
		return nil, fmt.Errorf("not a table with the header %q and at least one row:\n%s", head, text)
	}
	var rows [][]string
	for _, line := range lines[2:] {
		inner, ok1 := strings.CutPrefix(line, "| ")
		inner, ok2 := strings.CutSuffix(inner, " |")
		cells := strings.Split(inner, " | ")
		if !ok1 || !ok2 || len(cells) != len(header) {
			return nil, fmt.Errorf("not a row of the table %q: %q", head, line)
		}
		for _, cell := range cells {
			if strings.TrimSpace(cell) != cell || cell == "" || strings.Contains(cell, "|") {
				return nil, fmt.Errorf("bad cell %q in %q", cell, line)
			}
		}
		rows = append(rows, cells)
	}
	return rows, nil
}

// plain is a text of the doc as the help prints it.
func plain(s string) string { return strings.ReplaceAll(s, "`", "") }

// pairCommands finds the section of every command of the command table, by the first word: the
// table has "setup", the doc has "setup typst". "help" has no section (doc 09, Help).
func pairCommands(table []string, docs []commandDoc) (map[string]commandDoc, error) {
	pairs := map[string]commandDoc{}
	for _, doc := range docs {
		word, _, _ := strings.Cut(doc.name, " ")
		inTable := slices.Contains(table, word)
		switch _, twice := pairs[word]; {
		case word == "help":
			return nil, errors.New("doc 09 has a section for help")
		case doc.unavailable && inTable:
			return nil, fmt.Errorf("pgm %s is in the command table, but doc 09 marks it as not available", word)
		case doc.unavailable:
		case !inTable:
			return nil, fmt.Errorf("pgm %s is in doc 09, but not in the command table", doc.name)
		case twice:
			return nil, fmt.Errorf("two sections of doc 09 for the command %q", word)
		default:
			pairs[word] = doc
		}
	}
	for _, name := range table {
		if _, ok := pairs[name]; !ok && name != "help" {
			return nil, fmt.Errorf("pgm %s is in the command table, but has no section in doc 09", name)
		}
	}
	return pairs, nil
}

// commandHelp is the output of `pgm <command> --help`.
type commandHelp struct {
	purpose string
	usage   string
	noFlags bool // the help has noFlagsSentence
	flags   []helpRow
	codes   []helpRow
	example string
}

// helpRow is a flag or an exit code with the text beside it, on one line.
type helpRow struct{ key, text string }

var (
	helpFlagRow     = regexp.MustCompile(`^(--[a-z][a-z-]*(?: <[^<>]+>)?)(?:\s+(\S.*))?$`)
	helpCodeRow     = regexp.MustCompile(`^(\d+)\s+(\S.*)$`)
	helpCodeHeading = regexp.MustCompile(`(?i)^exit codes?\b.*:$`)
)

// parseHelp reads the help of a command in the order of doc 09. The form is free where doc 09 is:
//
//	<purpose>
//	Usage: <usage>
//	any text, for example about the arguments
//	one row per flag, or noFlagsSentence
//	Exit codes:
//	one row per exit code
//	Example: <example>
//
// Blank lines do not count. A row starts with the flag or the exit code; a line that is indented
// deeper than the start of the row continues it. The example may be on its own line.
func parseHelp(text string) (commandHelp, error) {
	const (
		inPurpose = iota
		inUsage
		inFlags
		inCodes
		inExample
	)
	var h commandHelp
	var row *helpRow // the last row, while lines may continue it
	state, indent := inPurpose, 0
	for _, line := range strings.Split(text, "\n") {
		s := strings.Join(strings.Fields(line), " ")
		if s == "" {
			row = nil
			continue
		}
		depth := len(line) - len(strings.TrimLeft(line, " "))
		if row != nil && depth > indent {
			row.text = strings.TrimSpace(row.text + " " + s)
			continue
		}
		row = nil
		usage, isUsage := strings.CutPrefix(line, "Usage: ")
		example, isExample := strings.CutPrefix(s, "Example:")
		flag := helpFlagRow.FindStringSubmatch(s)
		code := helpCodeRow.FindStringSubmatch(s)
		switch {
		case state == inPurpose && h.purpose == "" && !isUsage:
			h.purpose = line
		case state == inPurpose && h.purpose != "" && isUsage:
			h.usage, state = usage, inUsage
		case state == inUsage && s == noFlagsSentence:
			h.noFlags, state = true, inFlags
		case (state == inUsage || state == inFlags && !h.noFlags) && flag != nil:
			h.flags, state = append(h.flags, helpRow{flag[1], flag[2]}), inFlags
			row, indent = &h.flags[len(h.flags)-1], depth
		case state == inFlags && helpCodeHeading.MatchString(s):
			state = inCodes
		case state == inUsage && !isUsage && !isExample && !helpCodeHeading.MatchString(s):
			// Text about the arguments, or a heading of the flags.
		case state == inCodes && code != nil:
			h.codes = append(h.codes, helpRow{code[1], code[2]})
			row, indent = &h.codes[len(h.codes)-1], depth
		case state == inCodes && len(h.codes) > 0 && isExample:
			h.example, state = strings.TrimSpace(example), inExample
		case state == inExample && h.example == "":
			h.example = s
		default:
			return h, fmt.Errorf("line %q is not in the order purpose, usage, flags, exit codes, example", line)
		}
	}
	if state != inExample || h.example == "" {
		return h, errors.New("the help ends before the example")
	}
	return h, nil
}

// compareHelp returns every difference between a section of doc 09 and the help of the command.
func compareHelp(doc commandDoc, stdout string) (problems []string) {
	problem := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	h, err := parseHelp(stdout)
	if err != nil {
		return []string{err.Error()}
	}
	for _, text := range []struct{ part, got, want string }{
		{"purpose", h.purpose, doc.purpose}, {"usage", h.usage, doc.usage}, {"example", h.example, doc.example},
	} {
		if text.got != text.want {
			problem("%s = %q, want %q", text.part, text.got, text.want)
		}
	}
	if h.noFlags != (len(doc.flags) == 0) {
		problem("the help says %q: %t, want %t", noFlagsSentence, h.noFlags, len(doc.flags) == 0)
	}

	var got, want []string
	for _, row := range h.flags {
		got = append(got, row.key)
	}
	for _, f := range doc.flags {
		want = append(want, f.spec())
	}
	if !slices.Equal(got, want) {
		problem("flags = %q, want %q", got, want)
	} else {
		for i, f := range doc.flags {
			if !f.describedBy(h.flags[i].text) {
				problem("%s: text = %q, want the meaning %q and the default %q", f.name, h.flags[i].text, f.meaning, f.def)
			}
		}
	}

	var wantCodes []helpRow
	for _, c := range doc.codes {
		wantCodes = append(wantCodes, helpRow{strconv.Itoa(c.code), c.meaning})
	}
	if !slices.Equal(h.codes, wantCodes) {
		problem("exit codes = %q, want %q", h.codes, wantCodes)
	}
	return problems
}

// describedBy reports whether text is the meaning and the default, in either order, with only
// punctuation and the word "default" added: "<meaning> (default: <default>)". The meaning is taken
// out first, because it may contain the default, as "bg" in the meaning of --lang.
func (f flagDoc) describedBy(text string) bool {
	before, after, ok := strings.Cut(text, f.meaning)
	return ok && regexp.MustCompile(`^\W*(?:default\b\W*)?`+regexp.QuoteMeta(f.def)+`\W*$`).MatchString(before+" "+after)
}

// readCommandReference returns the command sections of doc 09. It must be called before a test
// changes the working directory.
func readCommandReference(t *testing.T) []commandDoc {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "design", "09-cli.md"))
	if err != nil {
		t.Fatal(err)
	}
	docs, err := parseCommandReference(string(data))
	if err != nil {
		t.Fatalf("docs/design/09-cli.md: %v", err)
	}
	return docs
}
