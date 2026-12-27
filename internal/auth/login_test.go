package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"real-time-forum/internal/httpx"
	"real-time-forum/internal/testutil"
)

// login sends body to LoginHandler and returns what it answered.
func login(t *testing.T, db *sql.DB, body any) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	handler := LoginHandler(db, func(int64) {})
	handler.ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/login", body, nil))
	return rec
}

// Every failure answers with the same bytes, so the response never says whether
// an account exists.
func TestLoginUnknownIdentifier(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	testutil.CreateUser(t, db, "alice")

	const want = `{"error":{"code":"invalid_credentials","message":"wrong nickname, email or password"}}`

	tests := []struct {
		name string
		body any
	}{
		{"wrong password", LoginInput{Identifier: "alice", Password: "wrong-password"}},
		{"unknown nickname", LoginInput{Identifier: "nobody", Password: "password123"}},
		{"unknown email", LoginInput{Identifier: "nobody@test.dev", Password: "password123"}},
		{"empty fields", LoginInput{}},
		{"null body", json.RawMessage("null")},
	}

	for _, tt := range tests {
		rec := login(t, db, tt.body)

		testutil.AssertError(t, rec, http.StatusUnauthorized, httpx.CodeInvalidCredentials)
		if got := rec.Body.String(); got != want {
			t.Errorf("%s: body = %s, want %s", tt.name, got, want)
		}
		if cookies := rec.Result().Cookies(); len(cookies) != 0 {
			t.Errorf("%s: got %d cookies, want none", tt.name, len(cookies))
		}
	}

	var sessions int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&sessions); err != nil {
		t.Fatalf("counting the sessions: %v", err)
	}
	if sessions != 0 {
		t.Errorf("got %d sessions, want none", sessions)
	}
}
