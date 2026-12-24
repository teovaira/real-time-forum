package auth

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"real-time-forum/internal/testutil"
)

// register sends body to RegisterHandler and returns what it answered.
func register(t *testing.T, db *sql.DB, body any) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	RegisterHandler(db).ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/register", body, nil))
	return rec
}

func TestRegisterHandlerAnswersCreatedWithTheNewUser(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	// An earlier account gives the new one the id the golden file holds.
	testutil.CreateUser(t, db, "bob")

	rec := register(t, db, validRegistration())

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	// Decoded into any, so a key SelfUser does not have would be seen.
	testutil.AssertGolden(t, "self-user", testutil.DecodeBody[any](t, rec))
}

// Not parallel: t.Setenv forbids it.
func TestRegisterHandlerMarksTheCookieSecureWhenConfigured(t *testing.T) {
	t.Setenv("SECURE_COOKIES", "true")

	rec := register(t, testutil.NewTestDB(t), validRegistration())

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	if !cookies[0].Secure {
		t.Errorf("cookie = %q, want Secure", cookies[0].Raw)
	}
}

// Not parallel: t.Setenv forbids it.
func TestRegisterHandlerLogsTheNewUserIn(t *testing.T) {
	t.Setenv("SECURE_COOKIES", "")
	db := testutil.NewTestDB(t)

	rec := register(t, db, validRegistration())

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != "session_token" {
		t.Errorf("cookie name = %q, want %q", cookie.Name, "session_token")
	}
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" || cookie.Secure {
		t.Errorf("cookie = %q, want HttpOnly, SameSite=Strict, Path=/ and no Secure", cookie.Raw)
	}
	if left := time.Until(cookie.Expires); left < sessionDuration-time.Minute || left > sessionDuration {
		t.Errorf("cookie expires in %v, want about %v", left, sessionDuration)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	user, err := GetSessionUser(db, req)
	if err != nil {
		t.Fatalf("GetSessionUser() error = %v", err)
	}
	if user == nil || user.Nickname != validRegistration().Nickname {
		t.Error("the cookie does not resolve to the new user")
	}
}
