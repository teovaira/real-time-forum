package database

import (
	"database/sql"
	"errors"

	_ "github.com/mattn/go-sqlite3"
)

// Connect opens the SQLite database at path. Opening goes through here so that
// every connection in the pool gets the same settings.
func Connect(path string) (*sql.DB, error) {
	return sql.Open("sqlite3", "file:"+path+"?_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000")
}

// Init creates the schema. It is safe to run on every start, so the server
// needs no separate setup step.
func Init(db *sql.DB) error {
	return errors.New("not implemented")
}
