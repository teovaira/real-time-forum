package content

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/httpx"
	"real-time-forum/internal/testutil"
)

// newContentHandler mounts the content routes behind the session middleware, as
// the app does, so a test goes through the route and its login check.
func newContentHandler(db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	RegisterRoutes(mux, db)

	return auth.WithUser(db)(mux)
}

func TestPostRoutesRefuseAGuest(t *testing.T) {
	t.Parallel()

	handler := newContentHandler(testutil.NewTestDB(t))

	tests := []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/api/categories"},
		{method: http.MethodGet, path: "/api/posts"},
		{method: http.MethodGet, path: "/api/posts/1"},
		{method: http.MethodPost, path: "/api/posts"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, testutil.NewJSONRequest(t, tt.method, tt.path, nil, nil))

			testutil.AssertError(t, rec, http.StatusUnauthorized, httpx.CodeUnauthorized)
		})
	}
}
