package testutil

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// goldenIndent matches the hand-written golden files, so rewriting one with
// -update does not reindent it.
const goldenIndent = "    "

// update exists only in the test binaries of packages that import testutil, so
// go test fails on it in any other package: run it on one package at a time.
var update = flag.Bool("update", false, "rewrite the golden files instead of comparing")

// AssertGolden fails the test unless v, marshalled to JSON, matches the golden
// file testdata/contracts/<name>.json at the repository root. The golden files
// are the shapes the Go and JavaScript sides agree on, so a Go change that
// alters a shared shape fails here before it can break the other side. The
// comparison is on decoded JSON, so whitespace and key order in a
// hand-written file never fail a test; only a different key or value does.
// Run with -update, it rewrites the file from v instead, which is only for an
// agreed change to the shape.
func AssertGolden(t *testing.T, name string, v any) {
	t.Helper()

	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("finding the repository root: %v", err)
	}
	dir := filepath.Join(root, "testdata", "contracts")
	check := compareGolden
	if *update {
		check = writeGolden
	}
	if err := check(dir, name, v); err != nil {
		t.Fatal(err)
	}
}

// writeGolden replaces <dir>/<name>.json with v, so that an agreed change to a
// shape is written in the same layout every time and its diff shows only the
// change.
func writeGolden(dir, name string, v any) error {
	text, err := json.MarshalIndent(v, "", goldenIndent)
	if err != nil {
		return fmt.Errorf("marshalling the value: %w", err)
	}
	path := filepath.Join(dir, name+".json")
	// Readable by everyone, like any other file in the repository.
	if err := os.WriteFile(path, append(text, '\n'), 0o644); err != nil {
		return fmt.Errorf("writing the golden file: %w", err)
	}

	return nil
}

// moduleRoot returns the nearest directory at or above the working directory
// that holds go.mod. go test runs each package from its own directory, so a
// path relative to it would differ from one caller to the next.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod above the working directory")
		}
		dir = parent
	}
}

// compareGolden returns why v does not match <dir>/<name>.json, or nil when it
// does. It takes the directory and returns an error, so the tests of the
// failure cases can use their own files and need no failing *testing.T.
func compareGolden(dir, name string, v any) error {
	path := filepath.Join(dir, name+".json")
	file, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading the golden file: %w", err)
	}
	encoded, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshalling the value: %w", err)
	}

	// Decoding both sides into any drops whitespace and key order.
	var want, got any
	if err := json.Unmarshal(file, &want); err != nil {
		return fmt.Errorf("decoding %s: %w", path, err)
	}
	if err := json.Unmarshal(encoded, &got); err != nil {
		return fmt.Errorf("decoding the value: %w", err)
	}
	if reflect.DeepEqual(want, got) {
		return nil
	}

	wantText, err := json.MarshalIndent(want, "", goldenIndent)
	if err != nil {
		return fmt.Errorf("indenting %s: %w", path, err)
	}
	gotText, err := json.MarshalIndent(got, "", goldenIndent)
	if err != nil {
		return fmt.Errorf("indenting the value: %w", err)
	}

	return fmt.Errorf("value does not match %s\nfile:\n%s\nvalue:\n%s", path, wantText, gotText)
}
