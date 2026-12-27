package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"real-time-forum/internal/testutil"
)

// Login and logout are open to anyone; me needs a session.
func TestRegisterRoutesMountsLoginLogoutAndMe(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	mux := http.NewServeMux()
	RegisterRoutes(mux, db, func(int64) {})
	// As the app wraps it: RequireAuth reads the user WithUser stores.
	handler := WithUser(db)(mux)

	// The order matters: logout ends the session "me logged in" needs.
	cookie := testutil.LoginAs(t, db, alice.ID)
	tests := []struct {
		name   string
		method string
		path   string
		body   any
		cookie *http.Cookie
		want   int
	}{
		{"me as a guest", http.MethodGet, "/api/me", nil, nil, http.StatusUnauthorized},
		{"me logged in", http.MethodGet, "/api/me", nil, cookie, http.StatusOK},
		{"logout", http.MethodPost, "/api/logout", nil, cookie, http.StatusNoContent},
		{"login", http.MethodPost, "/api/login", LoginInput{Identifier: "alice", Password: "password123"}, nil, http.StatusOK},
	}

	for _, tt := range tests {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, testutil.NewJSONRequest(t, tt.method, tt.path, tt.body, tt.cookie))

		if rec.Code != tt.want {
			t.Errorf("%s: status = %d, want %d; body: %s", tt.name, rec.Code, tt.want, rec.Body.String())
		}
	}
}

func TestRegisterRoutesMountsRegistration(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	RegisterRoutes(mux, testutil.NewTestDB(t), func(int64) {})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/register", validRegistration(), nil))

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
}
