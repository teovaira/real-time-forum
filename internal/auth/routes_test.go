package auth

import (
	"net/http"
	"net/http/httptest"
	"slices"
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

// The app relies on this wiring to close the sockets of an ended session.
func TestRegisterRoutesPassesTheSessionEndOn(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	var reported []int64
	mux := http.NewServeMux()
	RegisterRoutes(mux, db, func(userID int64) { reported = append(reported, userID) })

	rec := httptest.NewRecorder()
	body := LoginInput{Identifier: "alice", Password: "password123"}
	mux.ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/login", body, nil))
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("login set %d cookies, want 1; status %d", len(cookies), rec.Code)
	}
	logout := testutil.NewJSONRequest(t, http.MethodPost, "/api/logout", nil, cookies[0])
	mux.ServeHTTP(httptest.NewRecorder(), logout)

	if want := []int64{alice.ID, alice.ID}; !slices.Equal(reported, want) {
		t.Errorf("reported users %v, want %v: once at login, once at logout", reported, want)
	}
}

// A guest may log out, and neither action is reachable with a GET, which a mere
// link could send.
func TestRegisterRoutesOpensLogoutToGuestsAndRefusesGet(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	mux := http.NewServeMux()
	RegisterRoutes(mux, db, func(int64) {})
	handler := WithUser(db)(mux)

	tests := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodPost, "/api/logout", http.StatusNoContent},
		{http.MethodGet, "/api/logout", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/login", http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, testutil.NewJSONRequest(t, tt.method, tt.path, nil, nil))

		if rec.Code != tt.want {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, rec.Code, tt.want)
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
