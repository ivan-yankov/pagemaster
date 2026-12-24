package config

import "fmt"

// The check functions below hold the rules of layout.toc (doc 06). Like those
// in numbering.go they return errors without a position; the loader adds it.

const (
	keyTOCDepth  = "layout.toc.depth"
	keyTOCLeader = "layout.toc.leader"
)

// maxTOCDepth is the number of entry styles, toc_1 to toc_3 (D-45).
const maxTOCDepth = 3

// checkTOCDepth checks the integer v at key. Other keys accept every integer.
func checkTOCDepth(key string, v int) *Error {
	if key != keyTOCDepth || v >= 1 && v <= maxTOCDepth {
		return nil
	}
	return &Error{
		Code: CodeValue, Message: fmt.Sprintf("%s: value %d is not allowed", key, v),
		Hint: fmt.Sprintf("use a whole number from 1 to %d", maxTOCDepth),
	}
}

// checkTOCLeader checks the string v at key. Other keys accept every string.
func checkTOCLeader(key, v string) *Error {
	if key != keyTOCLeader || v == "dots" || v == "none" {
		return nil
	}
	return &Error{
		Code: CodeValue, Message: fmt.Sprintf("%s: value %q is not allowed", key, v),
		Hint: "use dots or none",
	}
}
