package testutil

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"real-time-forum/internal/models"
)

func TestAssertGoldenFindsTheContractsFromAPackageDirectory(t *testing.T) {
	t.Parallel()

	AssertGolden(t, "category", models.Category{ID: 1, Name: "Shonen", Kind: "demographic"})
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
