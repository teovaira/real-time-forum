package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"real-time-forum/internal/httpx"
	"real-time-forum/internal/models"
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

// assertRefused fails the test if a refused registration still set a cookie or
// left the database with other than wantUsers accounts.
func assertRefused(t *testing.T, db *sql.DB, rec *httptest.ResponseRecorder, wantUsers int) {
	t.Helper()

	if cookies := rec.Result().Cookies(); len(cookies) != 0 {
		t.Errorf("got %d cookies, want none", len(cookies))
	}
	var users int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&users); err != nil {
		t.Fatalf("counting the users: %v", err)
	}
	if users != wantUsers {
		t.Errorf("got %d users, want %d", users, wantUsers)
	}
}

func TestRegisterHandlerRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	in := validRegistration()
	// The two fields the golden file names.
	in.Nickname = "ab"
	in.Password = "short"

	rec := register(t, db, in)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
	}
	testutil.AssertGolden(t, "error-validation", testutil.DecodeBody[any](t, rec))
	assertRefused(t, db, rec, 0)
}

func TestRegisterHandlerTrimsNicknameEmailAndNamesButNotThePassword(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	in := validRegistration()
	in.Nickname = "  alice "
	in.Email = "\talice@test.dev\n"
	in.FirstName = " Alice "
	in.LastName = " Johnson "
	in.Password = " password123 "

	rec := register(t, db, in)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	got := testutil.DecodeBody[models.SelfUser](t, rec)
	want := models.SelfUser{
		ID: got.ID, Nickname: "alice", Email: "alice@test.dev",
		FirstName: "Alice", LastName: "Johnson", Age: 25, Gender: "female",
	}
	if got != want {
		t.Errorf("user = %+v, want %+v", got, want)
	}
	var hash string
	if err := db.QueryRow("SELECT password_hash FROM users WHERE id = ?", got.ID).Scan(&hash); err != nil {
		t.Fatalf("reading the password hash: %v", err)
	}
	if !CheckPassword(hash, in.Password) {
		t.Error("the password was changed before it was hashed")
	}
}

func TestRegisterHandlerRejectsATakenNickname(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	testutil.CreateUser(t, db, "alice")
	in := validRegistration()
	// Another letter case and another email: only the nickname collides.
	in.Nickname = "ALICE"
	in.Email = "other@test.dev"

	rec := register(t, db, in)

	testutil.AssertError(t, rec, http.StatusConflict, httpx.CodeConflict)
	if got := errorMessage(t, rec); got != "nickname already taken" {
		t.Errorf("message = %q, want %q", got, "nickname already taken")
	}
	assertRefused(t, db, rec, 1)
}

func TestRegisterHandlerRejectsATakenEmail(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	// Its email is bob@test.dev.
	testutil.CreateUser(t, db, "bob")
	in := validRegistration()
	// Another letter case and another nickname: only the email collides.
	in.Email = "BOB@test.dev"

	rec := register(t, db, in)

	testutil.AssertError(t, rec, http.StatusConflict, httpx.CodeConflict)
	if got := errorMessage(t, rec); got != "email already taken" {
		t.Errorf("message = %q, want %q", got, "email already taken")
	}
	assertRefused(t, db, rec, 1)
}

func TestRegisterHandlerAnswersACleanErrorWhenTheDatabaseFails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		table     string
		wantUsers int
	}{
		{"the user cannot be stored", "users", 0},
		// The account stays: the user can log in with it.
		{"the session cannot be stored", "sessions", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := testutil.NewTestDB(t)
			// The table name comes from the cases above, and a trigger's name
			// takes no placeholder.
			_, err := db.Exec("CREATE TRIGGER fail BEFORE INSERT ON " + tt.table +
				" BEGIN SELECT RAISE(ABORT, 'secret detail'); END")
			if err != nil {
				t.Fatalf("creating the trigger: %v", err)
			}

			rec := register(t, db, validRegistration())

			testutil.AssertError(t, rec, http.StatusInternalServerError, httpx.CodeInternal)
			if strings.Contains(rec.Body.String(), "secret detail") {
				t.Errorf("body = %s, want no database detail", rec.Body.String())
			}
			assertRefused(t, db, rec, tt.wantUsers)
		})
	}
}

// Each case is one step from valid input, so a handler that answers the error
// but carries on would store the account.
func TestRegisterHandlerStoresNothingForARefusedRequest(t *testing.T) {
	t.Parallel()

	in := validRegistration()
	unknownField := map[string]any{
		"nickname": in.Nickname, "age": in.Age, "gender": in.Gender,
		"firstName": in.FirstName, "lastName": in.LastName,
		"email": in.Email, "password": in.Password,
		"role": "admin",
	}
	shortPassword := validRegistration()
	shortPassword.Password = "short"

	tests := []struct {
		name   string
		body   any
		status int
		code   httpx.ErrorCode
	}{
		{"an unknown field", unknownField, http.StatusBadRequest, httpx.CodeBadRequest},
		{"one invalid field", shortPassword, http.StatusUnprocessableEntity, httpx.CodeValidation},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := testutil.NewTestDB(t)

			rec := register(t, db, tt.body)

			testutil.AssertError(t, rec, tt.status, tt.code)
			assertRefused(t, db, rec, 0)
		})
	}
}

// errorMessage returns the message of the error envelope in rec.
func errorMessage(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()

	return testutil.DecodeBody[struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}](t, rec).Error.Message
}

// DecodeJSON accepts null and leaves the input empty, so the field rules are
// what must refuse it.
func TestRegisterHandlerRejectsANullBody(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)

	rec := register(t, db, json.RawMessage("null"))

	testutil.AssertError(t, rec, http.StatusUnprocessableEntity, httpx.CodeValidation)
	assertRefused(t, db, rec, 0)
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

// `make dev` sets the variable to false, which must not turn the flag on.
// Not parallel: t.Setenv forbids it.
func TestRegisterHandlerLeavesTheCookieInsecureWhenSetToFalse(t *testing.T) {
	t.Setenv("SECURE_COOKIES", "false")

	rec := register(t, testutil.NewTestDB(t), validRegistration())

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	if cookies[0].Secure {
		t.Errorf("cookie = %q, want no Secure", cookies[0].Raw)
	}
}

// Not parallel: t.Setenv forbids it.
func TestRegisterHandlerLogsTheNewUserIn(t *testing.T) {
	t.Setenv("SECURE_COOKIES", "")
	db := testutil.NewTestDB(t)
	// An earlier account, so a session for the first user would not resolve to
	// the new one.
	testutil.CreateUser(t, db, "bob")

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
