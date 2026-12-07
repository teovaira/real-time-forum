package testutil

import "testing"

func TestNewTestDBAppliesTheSchema(t *testing.T) {
	t.Parallel()

	db := NewTestDB(t)

	var tables int
	err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'users'").Scan(&tables)
	if err != nil {
		t.Fatalf("reading sqlite_master: %v", err)
	}
	if tables != 1 {
		t.Errorf("users tables in the test database = %d, want 1", tables)
	}
}
