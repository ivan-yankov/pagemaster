package config

import (
	"fmt"
	"reflect"
	"strings"
)

// The check functions below hold the rules of the page layout keys (doc 06,
// Page layouts). Like those in numbering.go they return errors without a
// position; the loader adds it.

const (
	keyColumns     = "layout.columns"
	keyPageLayouts = "layout.page_layouts"
)

// DefaultPageLayout is the reserved name that selects the document's own
// layout, so no entry of page_layouts can have it (doc 06).
const DefaultPageLayout = "default"

// checkColumns checks the integer v at key, in the document's own layout or in
// an entry of page_layouts. Other keys accept every integer.
func checkColumns(key string, v int) *Error {
	inEntry := strings.HasPrefix(key, keyPageLayouts+".") && strings.HasSuffix(key, ".columns")
	if key != keyColumns && !inEntry || v >= 1 {
		return nil
	}
	return &Error{
		Code: CodeValue, Message: fmt.Sprintf("%s: value %d is not allowed", key, v),
		Hint: "use a whole number, 1 or more",
	}
}

// checkEntryName checks the name of an entry of the map at key. Other maps
// accept every name.
func checkEntryName(key, name string) *Error {
	if key != keyPageLayouts || name != DefaultPageLayout {
		return nil
	}
	return &Error{
		Code: CodeValue, Message: fmt.Sprintf("%s: the name %q is reserved for the document's own layout", key, name),
		Hint: "rename the entry, or set page, margins and layout.columns of the document instead",
	}
}

// fillPageLayouts gives every value that an entry of page_layouts does not set
// the value of the document's own layout (doc 06). l is the merged layout,
// owned by the caller; the entries share no memory with it afterwards. It must
// run before the lengths are converted, so that each one is converted once.
func fillPageLayouts(l *Layout) {
	if l.Layout == nil {
		return
	}
	own := &PageLayout{Columns: l.Layout.Columns, Page: l.Page, Margins: l.Margins}
	for name, entry := range l.Layout.PageLayouts {
		filled := &PageLayout{}
		merge(reflect.ValueOf(filled).Elem(), reflect.ValueOf(own).Elem())
		merge(reflect.ValueOf(filled).Elem(), reflect.ValueOf(entry).Elem())
		l.Layout.PageLayouts[name] = filled
	}
}
