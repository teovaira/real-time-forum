package auth

import (
	"database/sql"
	"net/http"
)

// SessionEndFunc is called when a user's earlier session ends: on logout, and on
// each login, which replaces any session the user had. It is a function type so
// auth does not depend on whoever has to react.
type SessionEndFunc func(userID int64)

// RegisterRoutes mounts the account routes on mux.
func RegisterRoutes(mux *http.ServeMux, db *sql.DB, onSessionEnd SessionEndFunc) {
	mux.Handle("POST /api/register", RegisterHandler(db))
	mux.Handle("POST /api/login", LoginHandler(db, onSessionEnd))
	// Open to guests: logging out without a session is not an error.
	mux.Handle("POST /api/logout", LogoutHandler(db, onSessionEnd))
	mux.Handle("GET /api/me", RequireAuth(MeHandler()))
}
