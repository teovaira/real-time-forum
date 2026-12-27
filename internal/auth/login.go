package auth

import (
	"database/sql"
	"net/http"
	"strings"

	"real-time-forum/internal/httpx"
	"real-time-forum/internal/models"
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

// dummyPasswordHash stands in for the hash of an account that does not exist, so
// an unknown identifier costs the same bcrypt check as a wrong password. Its
// cost must stay the one HashPassword uses.
const dummyPasswordHash = "$2a$10$qdXUb6L1tDQsIrs93wtfF.IHtH5ib0t1slh/6a0YthvJ/V8oQK9ly"

// LoginHandler starts a session, which replaces any earlier one, and calls
// onSessionEnd so whatever is still open under the earlier one can be closed. It
// calls it on every successful login, also when there was no earlier session.
func LoginHandler(db *sql.DB, onSessionEnd SessionEndFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in LoginInput
		if !httpx.DecodeJSON(w, r, &in) {
			return
		}

		// Trimmed as registration trims the nickname and email. The password
		// stays as typed, because it was stored that way.
		identifier := strings.TrimSpace(in.Identifier)

		// No nickname or email is longer than maxEmailLength, so the quick
		// answer says nothing about which accounts exist.
		if len(identifier) > maxEmailLength {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeInvalidCredentials, loginFailedMessage)
			return
		}

		user, err := FindUserByIdentifier(db, identifier)
		if err != nil {
			httpx.WriteInternal(w, err, "auth: looking up the user to log in")
			return
		}
		hash := dummyPasswordHash
		if user != nil {
			hash = user.PasswordHash
		}
		// The password is checked before user, or bcrypt would be skipped for an
		// unknown identifier. user is still checked: a password that matches the
		// dummy hash logs nobody in.
		if !CheckPassword(hash, in.Password) || user == nil {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeInvalidCredentials, loginFailedMessage)
			return
		}

		token, expiresAt, err := CreateSession(db, user.ID)
		if err != nil {
			httpx.WriteInternal(w, err, "auth: starting the session")
			return
		}
		// Before the response: once the browser has the new cookie it may open a
		// connection, which this call would then close.
		onSessionEnd(user.ID)
		// Before WriteJSON: headers set after the status is sent are lost.
		setSessionCookie(w, token, expiresAt)

		httpx.WriteJSON(w, http.StatusOK, selfUser(user))
	}
}

// LogoutHandler ends the session named by the request's cookie and clears that
// cookie, and calls onSessionEnd if the session was still valid. A request
// without a valid session gets the same 204; one without a cookie gets no
// clearing header either.
func LogoutHandler(db *sql.DB, onSessionEnd SessionEndFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// No DecodeJSON: a logout has no body, and it would refuse an empty one.
		// Looked up before it is deleted, because DestroySession does not say
		// whose session it was. If the user logs in again between the two,
		// onSessionEnd also closes what the new login opened.
		session, err := GetSession(db, r)
		if err != nil {
			httpx.WriteInternal(w, err, "auth: looking up the session to end")
			return
		}
		// By the cookie and not by session, so an expired row is deleted too.
		if cookie, err := r.Cookie(models.SessionCookieName); err == nil {
			// On failure the session may still be alive, so the cookie stays
			// for another try.
			if err := DestroySession(db, cookie.Value); err != nil {
				httpx.WriteInternal(w, err, "auth: ending the session")
				return
			}
			// Only for a request that sent the cookie: a form on another site
			// sends none, and must not make the browser drop it.
			clearSessionCookie(w)
		}
		if session != nil {
			onSessionEnd(session.UserID)
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// MeHandler returns the logged-in user, so the page can tell on load whether to
// show the forum or the login form. It must be mounted behind RequireAuth, which
// guarantees the user it reads.
func MeHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, _ := UserFromContext(r.Context())
		httpx.WriteJSON(w, http.StatusOK, selfUser(user))
	}
}
