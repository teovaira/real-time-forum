package auth

import (
	"context"
	"database/sql"
	"net/http"

	"real-time-forum/internal/httpx"
	"real-time-forum/internal/models"
)

// contextKey is unexported so no other package can build a key equal to
// userContextKey; a plain string key could collide with another package's.
type contextKey int

// userContextKey is the only key WithUser writes and UserFromContext reads, so
// the context is reachable only through this package's functions.
const userContextKey contextKey = 0

// WithUser returns middleware that puts the session's user, if any, in the
// request context. It never blocks a guest; RequireAuth does that. A failed
// session lookup is a server fault, not a guest, so it answers a 500: a 401
// would make the client log the user out during a database outage.
func WithUser(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, err := GetSessionUser(db, r)
			if err != nil {
				httpx.WriteInternal(w, err, "auth: looking up the session")
				return
			}
			if user != nil {
				r = r.WithContext(context.WithValue(r.Context(), userContextKey, user))
			}
			next.ServeHTTP(w, r)
		})
	}
}

// UserFromContext returns the user stored by WithUser. The bool is false for a
// request without a valid session.
func UserFromContext(ctx context.Context) (*models.User, bool) {
	user, ok := ctx.Value(userContextKey).(*models.User)
	return user, ok
}

// RequireAuth rejects a request without a user with a JSON 401, so the client
// can show the login page itself.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, ok := UserFromContext(r.Context()); ok && user != nil {
			next.ServeHTTP(w, r)
			return
		}
		httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized, "authentication required")
	})
}

// notImplemented answers 501 and never calls the wrapped handler, so a
// protected route stays closed.
func notImplemented() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not implemented", http.StatusNotImplemented)
	}
}
