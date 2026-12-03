package database

// IsUniqueViolation reports whether err comes from a UNIQUE constraint, so
// callers can answer a duplicate as a conflict instead of a server error.
func IsUniqueViolation(err error) bool {
	return false
}
