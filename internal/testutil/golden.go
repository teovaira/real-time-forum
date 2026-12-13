package testutil

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// goldenIndent is the indentation of the golden files.
const goldenIndent = "    "

// AssertGolden fails the test unless v, marshalled to JSON, matches the golden
// file testdata/contracts/<name>.json at the repository root. The golden files
// are the shapes the Go and JavaScript sides agree on, so a Go change that
// alters a shared shape fails here before it can break the other side. The
// comparison is on decoded JSON, so whitespace and key order in a
// hand-written file never fail a test; only a different key or value does.
func AssertGolden(t *testing.T, name string, v any) {
	t.Helper()
	t.Fatal("AssertGolden: not implemented")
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
