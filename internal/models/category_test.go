package models_test

import (
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
	"testing"
)

func TestCategoryGolden(t *testing.T) {
	category := models.Category{
		ID:   1,
		Name: "Shonen",
		Kind: "demographic",
	}
	testutil.AssertGolden(t, "category", category)
}
