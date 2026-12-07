package testutil

import (
	"database/sql"
	"testing"
)

func TestNewTestDBClosesTheDatabaseWhenTheTestEnds(t *testing.T) {
	t.Parallel()

	var db *sql.DB
	t.Run("creates the database", func(t *testing.T) {
		db = NewTestDB(t)
	})

	if err := db.Ping(); err == nil {
		t.Error("database still open after the test that created it ended")
	}
}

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
