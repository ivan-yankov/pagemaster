package config

import (
	"fmt"
	"slices"
	"strings"
)

const keyPDFStandard = "output.pdf_standard"

// checkPDFStandard checks the string v at key against the values of
// output.pdf_standard (doc 04). Typst knows more standards, and lists of them,
// so its own check is too weak. A null never comes here. Other keys accept
// every string. Like the checks in numbering.go it returns an error without a
// position; the loader adds it.
func checkPDFStandard(key, v string) *Error {
	allowed := []string{"a-2b", "a-2u", "a-3b", "a-3u", "a-4"}
	if key != keyPDFStandard || slices.Contains(allowed, v) {
		return nil
	}
	return &Error{
		Code: CodeValue, Message: fmt.Sprintf("%s: value %q is not allowed", key, v),
		Hint: "use null (plain PDF, without quotes) or one of " + strings.Join(allowed, ", "),
	}
}
