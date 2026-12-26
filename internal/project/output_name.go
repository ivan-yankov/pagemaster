package project

import (
	"fmt"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

const (
	outputExt = ".pdf"
	// maxOutputName is the longest output name in bytes, with outputExt. It
	// does not depend on the platform, so pgm check gives the same result
	// everywhere (D-58).
	maxOutputName = 255
)

// checkOutputName checks the output name, set or default (doc 04, "Output
// name"). It reads the YAML nodes and not the decoded config, so it also works
// when pgm.yml has decode errors. A value of the wrong type is skipped, because
// strict decoding reports it.
func checkOutputName(path string, keys map[string]entry) *config.Error {
	if output := setValue(keys["output"].value); output != nil {
		if output.Kind != yaml.MappingNode {
			return nil // unknown whether the file was meant to be set
		}
		file := mappingEntries(output)["file"]
		if v := setValue(file.value); v != nil {
			if !isString(v) {
				return nil
			}
			problem := outputNameProblem(v.Value)
			if problem == "" {
				return nil
			}
			return at(path, file.pos, config.CodeValue,
				fmt.Sprintf("output.file: %q %s", v.Value, problem),
				fmt.Sprintf("use a file name such as report.pdf, without control characters and at most %d bytes long; the file is always written to build/", maxOutputName))
		}
	}
	name := keys["name"]
	v := setValue(name.value)
	if v == nil || !isString(v) {
		return nil
	}
	problem := outputNameProblem(v.Value + outputExt)
	if problem == "" {
		return nil
	}
	return at(path, name.pos, config.CodeValue,
		fmt.Sprintf("name: the default output name %q %s", v.Value+outputExt, problem),
		fmt.Sprintf(`use a name without "/", "\" or control characters and at most %d bytes long, or set output.file`, maxOutputName-len(outputExt)))
}

// outputNameProblem returns why name, with its extension, cannot be the output
// name, or "" when it can. It is the whole rule of doc 04, "Output name"; for a
// name that breaks several rules it returns the first problem.
func outputNameProblem(name string) string {
	switch {
	case strings.ContainsAny(name, `/\`) || !strings.HasSuffix(name, outputExt) || name == outputExt:
		return "is not a single file name that ends in " + outputExt
	case strings.ContainsFunc(name, isControlOrLineSeparator):
		return "contains a control character or a line separator"
	case len(name) > maxOutputName:
		return fmt.Sprintf("is %d bytes long, more than %d", len(name), maxOutputName)
	}
	return ""
}

func isControlOrLineSeparator(r rune) bool {
	return unicode.IsControl(r) || r == '\u2028' || r == '\u2029'
}

// setValue follows an alias and returns nil for a missing or null value, which
// both count as not set (doc 04, "Files").
func setValue(n *yaml.Node) *yaml.Node {
	if n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	if n == nil || n.Kind == yaml.ScalarNode && n.Tag == "!!null" {
		return nil
	}
	return n
}

func isString(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.Tag == "!!str"
}
