package database

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// openTemp connects to a fresh database file. A file, not :memory:, because
// every pooled connection would get its own empty in-memory database.
func openTemp(t *testing.T) *sql.DB {
	t.Helper()

	db, err := Connect(filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatalf("Connect() error = %v", err)
	}
	t.Cleanup(func() { db.Close() })

	return db
}

func TestConnectEnablesForeignKeys(t *testing.T) {
	t.Parallel()

	db := openTemp(t)

	var enabled int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&enabled); err != nil {
		t.Fatalf("reading foreign_keys: %v", err)
	}
	if enabled != 1 {
		t.Errorf("PRAGMA foreign_keys = %d, want 1", enabled)
	}
}
