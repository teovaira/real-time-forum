package testutil

import (
	"database/sql"
	"testing"
)

// NewTestDB returns a database with the schema applied, stored in a temporary
// file and closed when the test ends. A file, not :memory:, because every
// pooled connection would get its own empty in-memory database.
func NewTestDB(t *testing.T) *sql.DB {
	t.Helper()

	t.Fatal("not implemented")
	return nil
}
