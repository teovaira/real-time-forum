package auth

import (
	"database/sql"
	"net/http"

	"real-time-forum/internal/httpx"
)

// LoginInput is the body of a login request. Identifier is a nickname or an
// email.
type LoginInput struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

// loginFailedMessage is the answer to every failed login, so it never says
// which part was wrong.
const loginFailedMessage = "wrong nickname, email or password"

// LoginHandler starts a session and reports the replaced one through
// onSessionEnd, so whatever is still open under it can be closed.
func LoginHandler(db *sql.DB, onSessionEnd SessionEndFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeInvalidCredentials, loginFailedMessage)
	}
}

// LogoutHandler ends the session, clears the cookie and calls onSessionEnd.
func LogoutHandler(db *sql.DB, onSessionEnd SessionEndFunc) http.HandlerFunc {
	return notImplemented()
}

// MeHandler returns the logged-in user, so the page can tell on load whether to
// show the forum or the login form.
func MeHandler() http.HandlerFunc {
	return notImplemented()
}
