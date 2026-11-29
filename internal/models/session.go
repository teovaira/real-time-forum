package models

import "time"

// SessionCookieName is the cookie that carries the session token. It is shared
// so the code that sets the cookie and the code that reads it cannot drift.
const SessionCookieName = "session_token"

// Session is a logged-in user's cookie-backed session row. Token is the
// value stored in the session_token cookie; ExpiresAt is checked on every
// request so a stale row is treated as "no user" even before it is deleted.
// Token is never sent in JSON: a script that could read it from a response body
// would get past the cookie's HttpOnly flag.
type Session struct {
	Token     string    `json:"-"`
	UserID    int64     `json:"userId"`
	ExpiresAt time.Time `json:"expiresAt"`
	CreatedAt time.Time `json:"createdAt"`
}
