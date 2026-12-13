package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"real-time-forum/internal/models"
)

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
