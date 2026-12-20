package config

import (
	"errors"
	"path/filepath"
	"testing"
)

// fixture returns the path of a file under testdata/config.
func fixture(parts ...string) string {
	return filepath.Join(append([]string{"..", "..", "testdata", "config"}, parts...)...)
}

// loadAny calls the loader that matches kind and returns only the error,
// so tables can mix pgm.yml, layout.yml and styles.yml fixtures.
func loadAny(t *testing.T, kind, path string) error {
	t.Helper()
	switch kind {
	case "pgm":
		_, err := LoadPGM(path)
		return err
	case "layout":
		_, err := LoadLayout(path)
		return err
	case "styles":
		_, err := LoadStyles(path)
		return err
	}
	t.Fatalf("unknown loader kind %q", kind)
	return nil
}

// errorList unwraps the collected error list returned by a loader.
// Loaders must return a non-nil error whose concrete type is Errors.
func errorList(t *testing.T, err error) Errors {
	t.Helper()
	if err == nil {
		t.Fatal("expected config errors, got nil")
	}
	var list Errors
	if !errors.As(err, &list) {
		t.Fatalf("error is %T (%v), want config.Errors", err, err)
	}
	if len(list) == 0 {
		t.Fatal("config.Errors is empty")
	}
	return list
}

// findAt returns the error at line:col, or nil.
func findAt(list Errors, line, col int) *Error {
	for _, e := range list {
		if e.Line == line && e.Col == col {
			return e
		}
	}
	return nil
}

func ptr[T any](v T) *T { return &v }
