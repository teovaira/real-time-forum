package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"real-time-forum/internal/httpx"
	"real-time-forum/internal/models"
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

// createGoldenAccount stores the account self-user.json describes and returns
// it with the input that made it, which holds the password a login sends.
func createGoldenAccount(t *testing.T, db *sql.DB) (RegisterInput, *models.User) {
	t.Helper()

	// An earlier account gives alice the id the golden file holds.
	testutil.CreateUser(t, db, "bob")
	account := validRegistration()
	user, err := CreateUser(db, account)
	if err != nil {
		t.Fatalf("creating the account: %v", err)
	}
	return account, user
}

func TestLoginByEmail(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	account, _ := createGoldenAccount(t, db)

	// Another letter case than the stored one, as a user may type it.
	rec := login(t, db, LoginInput{Identifier: strings.ToUpper(account.Email), Password: account.Password})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	testutil.AssertGolden(t, "self-user", testutil.DecodeBody[any](t, rec))
}

func TestLoginByNickname(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	account, user := createGoldenAccount(t, db)

	rec := login(t, db, LoginInput{Identifier: account.Nickname, Password: account.Password})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	testutil.AssertGolden(t, "self-user", testutil.DecodeBody[any](t, rec))
	cookies := rec.Result().Cookies()
	// The literal name, because the page and the contract depend on it.
	if len(cookies) != 1 || cookies[0].Name != "session_token" {
		t.Fatalf("cookies = %v, want one session_token cookie", cookies)
	}
	var owner int64
	err := db.QueryRow("SELECT user_id FROM sessions WHERE token = ?", cookies[0].Value).Scan(&owner)
	if err != nil {
		t.Fatalf("reading the session of the cookie: %v", err)
	}
	if owner != user.ID {
		t.Errorf("the session belongs to user %d, want %d", owner, user.ID)
	}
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
