package models

import "time"

// SessionCookieName is the cookie that carries the session token. It is shared
// so the code that sets the cookie and the code that reads it cannot drift.
const SessionCookieName = "session_token"

// Session is a logged-in user's cookie-backed session row. Token is the
// value stored in the session_token cookie; ExpiresAt is checked on every
// request so a stale row is treated as "no user" even before it is deleted.
type Session struct {
	Token     string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}
