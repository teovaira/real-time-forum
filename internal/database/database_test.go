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

func TestInitCreatesTheSchema(t *testing.T) {
	t.Parallel()

	db := openTemp(t)

	if err := Init(db); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	var tables int
	err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'users'").Scan(&tables)
	if err != nil {
		t.Fatalf("reading sqlite_master: %v", err)
	}
	if tables != 1 {
		t.Errorf("users tables after Init() = %d, want 1", tables)
	}
}

func TestConnectWaitsForALockedDatabase(t *testing.T) {
	t.Parallel()

	const wantMillis = 5000

	db := openTemp(t)

	var millis int
	if err := db.QueryRow("PRAGMA busy_timeout").Scan(&millis); err != nil {
		t.Fatalf("reading busy_timeout: %v", err)
	}
	if millis != wantMillis {
		t.Errorf("PRAGMA busy_timeout = %d, want %d", millis, wantMillis)
	}
}

func TestConnectUsesWriteAheadLogging(t *testing.T) {
	t.Parallel()

	db := openTemp(t)

	var mode string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatalf("reading journal_mode: %v", err)
	}
	if mode != "wal" {
		t.Errorf("PRAGMA journal_mode = %q, want %q", mode, "wal")
	}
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
