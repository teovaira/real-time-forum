package testutil

import (
	"database/sql"
	"path/filepath"
	"testing"

	"real-time-forum/internal/database"
)

// NewTestDB returns a database with the schema applied, stored in a temporary
// file and closed when the test ends. A file, not :memory:, because every
// pooled connection would get its own empty in-memory database.
func NewTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := database.Connect(filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatalf("connecting the test database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("closing the test database: %v", err)
		}
	})

	if err := database.Init(db); err != nil {
		t.Fatalf("applying the schema: %v", err)
	}

	return db
}
