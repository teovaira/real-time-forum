package testutil

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"real-time-forum/internal/models"
)

// AssertGolden fails a test by stopping it, so it is checked from outside: the
// test binary runs itself again in a temporary module, where a failure is an
// exit status and -update can rewrite files that belong to no one.
func TestAssertGoldenInAnotherModule(t *testing.T) {
	const helperEnv = "TESTUTIL_GOLDEN_HELPER"
	if os.Getenv(helperEnv) != "" {
		AssertGolden(t, "category", models.Category{ID: 1, Name: "Shonen", Kind: "demographic"})
		return
	}
	t.Parallel()

	root := t.TempDir()
	contracts := filepath.Join(root, "testdata", "contracts")
	// Two levels below go.mod, as a package of this repository is.
	pkg := filepath.Join(root, "internal", "pkg")
	for _, dir := range []string{contracts, pkg} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		filepath.Join(root, "go.mod"):             "module golden\n",
		filepath.Join(contracts, "category.json"): `{"id":1,"name":"Seinen","kind":"demographic"}`,
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	assert := func(args ...string) (string, error) {
		args = append([]string{"-test.run=^TestAssertGoldenInAnotherModule$"}, args...)
		cmd := exec.Command(os.Args[0], args...)
		cmd.Dir = pkg
		cmd.Env = append(os.Environ(), helperEnv+"=1")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	if out, err := assert(); err == nil || !strings.Contains(out, "does not match") {
		t.Fatalf("a mismatch: err = %v, want a failing test, output:\n%s", err, out)
	}
	if out, err := assert("-update"); err != nil {
		t.Fatalf("-update: %v, output:\n%s", err, out)
	}
	if out, err := assert(); err != nil {
		t.Fatalf("after -update: %v, output:\n%s", err, out)
	}
}

func TestCompareGoldenIgnoresWhitespaceAndKeyOrder(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	golden := `{ "kind":"demographic",
		"name":"Shonen",    "id":1 }`
	if err := os.WriteFile(filepath.Join(dir, "category.json"), []byte(golden), 0o600); err != nil {
		t.Fatal(err)
	}

	category := models.Category{ID: 1, Name: "Shonen", Kind: "demographic"}

	if err := compareGolden(dir, "category", category); err != nil {
		t.Errorf("compareGolden() = %v, want nil", err)
	}
}

func TestWriteGoldenUsesTheStandardLayout(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	category := models.Category{ID: 1, Name: "Shonen", Kind: "demographic"}

	if err := writeGolden(dir, "category", category); err != nil {
		t.Fatalf("writeGolden() = %v, want nil", err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "category.json"))
	if err != nil {
		t.Fatal(err)
	}
	// Four spaces, keys in struct order and a final newline.
	want := "{\n    \"id\": 1,\n    \"name\": \"Shonen\",\n    \"kind\": \"demographic\"\n}\n"
	if string(got) != want {
		t.Errorf("written file = %q, want %q", got, want)
	}
}

func TestCompareGoldenReportsAMissingFile(t *testing.T) {
	t.Parallel()

	err := compareGolden(t.TempDir(), "category", models.Category{})
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("compareGolden() = %v, want fs.ErrNotExist", err)
	}
}

func TestCompareGoldenReportsAKeyOnOneSideOnly(t *testing.T) {
	t.Parallel()

	category := models.Category{ID: 1, Name: "Shonen", Kind: "demographic"}
	complete := `{"id":1,"name":"Shonen","kind":"demographic"}`
	tests := []struct {
		name, golden string
		value        any
	}{
		{"the value has a key the file lacks", `{"id":1,"name":"Shonen"}`, category},
		{"the file has a key the value lacks", `{"id":1,"name":"Shonen","kind":"demographic","color":null}`, category},
		{"the value sends null for a key the file lacks", complete,
			map[string]any{"id": 1, "name": "Shonen", "kind": "demographic", "color": nil}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "category.json"), []byte(tt.golden), 0o600); err != nil {
				t.Fatal(err)
			}

			if err := compareGolden(dir, "category", tt.value); err == nil {
				t.Error("compareGolden() = nil, want a mismatch error")
			}
		})
	}
}

func TestCompareGoldenReportsBothSidesOfAMismatch(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	golden := `{"id":1,"name":"Seinen","kind":"demographic"}`
	if err := os.WriteFile(filepath.Join(dir, "category.json"), []byte(golden), 0o600); err != nil {
		t.Fatal(err)
	}

	category := models.Category{ID: 1, Name: "Shonen", Kind: "demographic"}

	err := compareGolden(dir, "category", category)
	if err == nil {
		t.Fatal("compareGolden() = nil, want a mismatch error")
	}
	// The space after the colon and the indent show each side was re-indented.
	for _, side := range []string{"\n    \"name\": \"Seinen\"", "\n    \"name\": \"Shonen\""} {
		if !strings.Contains(err.Error(), side) {
			t.Errorf("error does not show %q:\n%v", side, err)
		}
	}
}
