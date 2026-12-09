package database

import (
	"errors"

	"github.com/mattn/go-sqlite3"
)

// IsUniqueViolation reports whether err comes from a UNIQUE constraint, so
// callers can answer a duplicate as a conflict instead of a server error.
func IsUniqueViolation(err error) bool {
	// The driver's typed code is matched, not the message text, which a driver
	// update could reword without any compile error.
	var sqliteErr sqlite3.Error
	return errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique
}
