package auth

import (
	"database/sql"
	"net/http"
)

// SessionEndFunc is called when a user's session ends, on logout or when a new
// login replaces it. It is a function type so auth does not depend on whoever
// has to react.
type SessionEndFunc func(userID int64)

// RegisterRoutes mounts the account routes on mux.
func RegisterRoutes(mux *http.ServeMux, db *sql.DB, onSessionEnd SessionEndFunc) {
	mux.Handle("POST /api/register", RegisterHandler(db))
}
