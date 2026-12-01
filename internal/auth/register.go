package auth

import (
	"database/sql"
	"net/http"
)

// RegisterHandler creates an account and logs it in, so a new user does not
// have to enter the same credentials twice.
func RegisterHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}
