package project

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ivan-yankov/pagemaster/internal/config"
)

const outputExt = ".pdf"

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
			if !isString(v) || validOutputName(v.Value) {
				return nil
			}
			return at(path, file.pos, config.CodeValue,
				fmt.Sprintf("output.file: %q is not a single file name that ends in %s", v.Value, outputExt),
				"use a file name such as report.pdf; the file is always written to build/")
		}
	}
	name := keys["name"]
	v := setValue(name.value)
	if v == nil || !isString(v) || validOutputName(v.Value+outputExt) {
		return nil
	}
	return at(path, name.pos, config.CodeValue,
		fmt.Sprintf("name: the default output name %q is not a single file name that ends in %s", v.Value+outputExt, outputExt),
		`use a name without "/" or "\", or set output.file`)
}

func validOutputName(name string) bool {
	return !strings.ContainsAny(name, `/\`) && strings.HasSuffix(name, outputExt) && name != outputExt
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
