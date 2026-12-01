package database

import (
	"database/sql"
	"errors"
)

// Connect opens the SQLite database at path. Opening goes through here so that
// every connection in the pool gets the same settings.
func Connect(path string) (*sql.DB, error) {
	return nil, errors.New("not implemented")
}

// Init creates the schema. It is safe to run on every start, so the server
// needs no separate setup step.
func Init(db *sql.DB) error {
	return errors.New("not implemented")
}
