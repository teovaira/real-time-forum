package auth

import (
	"context"
	"database/sql"
	"net/http"

	"real-time-forum/internal/models"
)

// WithUser returns middleware that puts the session's user, if any, in the
// request context. It never blocks a request; RequireAuth does that.
func WithUser(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return notImplemented()
	}
}

// UserFromContext returns the user stored by WithUser. The bool is false for a
// request without a valid session.
func UserFromContext(ctx context.Context) (*models.User, bool) {
	return nil, false
}

// RequireAuth rejects a request without a user with a JSON 401, so the client
// can show the login page itself.
func RequireAuth(next http.Handler) http.Handler {
	return notImplemented()
}

// notImplemented answers 501 and never calls the wrapped handler, so a
// protected route stays closed.
func notImplemented() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not implemented", http.StatusNotImplemented)
	}
}
