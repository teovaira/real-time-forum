package database

import "testing"

func TestIsUniqueViolationDetectsADuplicate(t *testing.T) {
	t.Parallel()

	db := newDB(t)
	if err := insertUser(db, "teo", "teo@test.dev", 30, "male"); err != nil {
		t.Fatalf("inserting the first user: %v", err)
	}

	err := insertUser(db, "teo", "other@test.dev", 30, "male")

	if !IsUniqueViolation(err) {
		t.Errorf("IsUniqueViolation(%v) = false, want true", err)
	}
}
