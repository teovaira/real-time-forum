package testutil

import (
	"database/sql"
	"testing"

	"real-time-forum/internal/models"
)

// CreateUser inserts a member with the given nickname and returns it. It
// writes the row itself because testutil cannot import auth, which owns user
// creation in the product.
func CreateUser(t *testing.T, db *sql.DB, nickname string) models.User {
	t.Helper()

	t.Fatal("not implemented")
	return models.User{}
}
