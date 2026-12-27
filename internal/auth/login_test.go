package auth

import (
	"database/sql"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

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

// The whole body is compared, because a handler that carried on after the 400
// would write a second answer behind the first.
func TestLoginRefusesAMalformedBodyWithOneAnswer(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader("{"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	LoginHandler(testutil.NewTestDB(t), func(int64) {}).ServeHTTP(rec, req)

	testutil.AssertError(t, rec, http.StatusBadRequest, httpx.CodeBadRequest)
	const want = `{"error":{"code":"bad_request","message":"request body is not valid"}}`
	if got := rec.Body.String(); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

// Registration stores trimmed values, so a stray space typed at login must not
// refuse the account.
func TestLoginTrimsTheIdentifier(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	testutil.CreateUser(t, db, "alice")

	rec := login(t, db, LoginInput{Identifier: " \talice \n", Password: "password123"})

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
}

// The password was stored as typed, spaces included, so login must compare it
// as typed.
func TestLoginDoesNotTrimThePassword(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	account := validRegistration()
	account.Password = "  spaced password  "
	if _, err := CreateUser(db, account); err != nil {
		t.Fatalf("creating the account: %v", err)
	}

	rec := login(t, db, LoginInput{Identifier: account.Nickname, Password: account.Password})

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
}

// Login is open to anyone and a body may be 1 MiB, so an identifier longer than
// any account can have is refused before it is looked up.
func TestLoginRefusesAnIdentifierLongerThanAnEmail(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	// Registration would refuse these nicknames. Stored directly, they show
	// whether the lookup ran: it would find them.
	longest := strings.Repeat("a", maxEmailLength)
	tooLong := strings.Repeat("b", maxEmailLength+1)
	testutil.CreateUser(t, db, longest)
	testutil.CreateUser(t, db, tooLong)

	tests := []struct {
		name       string
		identifier string
		want       int
	}{
		// The length counts after trimming.
		{"the longest, with spaces around it", "  " + longest + "  ", http.StatusOK},
		{"one byte too long", tooLong, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		rec := login(t, db, LoginInput{Identifier: tt.identifier, Password: "password123"})

		if rec.Code != tt.want {
			t.Errorf("%s: status = %d, want %d", tt.name, rec.Code, tt.want)
		}
	}
}

// An unknown identifier that answers faster than a wrong password would show
// which accounts exist. Not parallel, so no other test of this package competes
// for the processor while it measures.
func TestLoginSpendsTheSameWorkOnAnUnknownIdentifier(t *testing.T) {
	db := testutil.NewTestDB(t)
	// CreateUser hashes at the production cost, as the dummy hash must.
	account := validRegistration()
	if _, err := CreateUser(db, account); err != nil {
		t.Fatalf("creating the account: %v", err)
	}

	// The fastest of several runs, so one slow run does not decide the test.
	fastest := func(identifier string) time.Duration {
		best := time.Duration(math.MaxInt64)
		for range 3 {
			start := time.Now()
			login(t, db, LoginInput{Identifier: identifier, Password: "wrong-password"})
			best = min(best, time.Since(start))
		}
		return best
	}
	known, unknown := fastest(account.Nickname), fastest("nobody")

	// A wide margin: without bcrypt the unknown one is many times faster.
	if unknown < known/2 {
		t.Errorf("unknown identifier took %v, wrong password %v; want at least half as long", unknown, known)
	}
}

// The timing test only catches a dummy that is much too cheap; a dearer one
// would reveal unknown identifiers just as well.
func TestDummyPasswordHashCostsWhatARealOneDoes(t *testing.T) {
	t.Parallel()

	hashed, err := HashPassword("password123")
	if err != nil {
		t.Fatalf("hashing a password: %v", err)
	}
	want, err := bcrypt.Cost([]byte(hashed))
	if err != nil {
		t.Fatalf("reading the cost of a real hash: %v", err)
	}
	got, err := bcrypt.Cost([]byte(dummyPasswordHash))
	if err != nil {
		t.Fatalf("reading the cost of the dummy hash: %v", err)
	}

	if got != want {
		t.Errorf("dummy hash cost = %d, want %d", got, want)
	}
}

// Whoever reacts closes what the replaced session had open. It runs after the new
// session is stored and before the browser hears of it, so nothing opened with
// the new session can be closed by mistake.
func TestLoginReportsTheEndedSessionBeforeItAnswers(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "alice")
	// The session this login replaces.
	earlier := testutil.LoginAs(t, db, user.ID)

	rec := httptest.NewRecorder()
	var reported []int64
	handler := LoginHandler(db, func(userID int64) {
		reported = append(reported, userID)

		// One session, and not the earlier one: a count alone would not tell
		// them apart.
		var token string
		if err := db.QueryRow("SELECT token FROM sessions WHERE user_id = ?", userID).Scan(&token); err != nil {
			t.Errorf("reading the session: %v", err)
		}
		if token == earlier.Value {
			t.Error("the earlier session was not yet replaced when its end was reported")
		}
		if rec.Header().Get("Content-Type") != "" || rec.Body.Len() != 0 {
			t.Error("the response was already being written when the session end was reported")
		}
	})

	body := LoginInput{Identifier: "alice", Password: "password123"}
	handler.ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/login", body, nil))

	if !slices.Equal(reported, []int64{user.ID}) {
		t.Errorf("reported users %v, want [%d] once", reported, user.ID)
	}
}

// Otherwise anyone who knows a nickname could close that member's connections
// with a wrong password.
func TestLoginReportsNothingWhenItFails(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	testutil.CreateUser(t, db, "alice")
	handler := LoginHandler(db, func(userID int64) {
		t.Errorf("reported user %d after a failed login", userID)
	})

	for _, identifier := range []string{"alice", "nobody"} {
		body := LoginInput{Identifier: identifier, Password: "wrong-password"}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/login", body, nil))

		testutil.AssertError(t, rec, http.StatusUnauthorized, httpx.CodeInvalidCredentials)
	}
}

// A database failure is a server fault: a 401 would tell the user that a correct
// password is wrong.
func TestLoginAnswersInternalErrorWhenTheDatabaseFails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		fail func(t *testing.T, db *sql.DB)
	}{
		{"the user lookup", func(t *testing.T, db *sql.DB) {
			if err := db.Close(); err != nil {
				t.Fatalf("closing the database: %v", err)
			}
		}},
		{"storing the session", func(t *testing.T, db *sql.DB) {
			// Reads keep working, so only the insert of the session fails.
			_, err := db.Exec(`CREATE TRIGGER refuse_sessions BEFORE INSERT ON sessions
				BEGIN SELECT RAISE(ABORT, 'refused'); END`)
			if err != nil {
				t.Fatalf("creating the trigger: %v", err)
			}
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := testutil.NewTestDB(t)
			testutil.CreateUser(t, db, "alice")
			tt.fail(t, db)

			rec := login(t, db, LoginInput{Identifier: "alice", Password: "password123"})

			testutil.AssertError(t, rec, http.StatusInternalServerError, httpx.CodeInternal)
			if cookies := rec.Result().Cookies(); len(cookies) != 0 {
				t.Errorf("got %d cookies, want none", len(cookies))
			}
		})
	}
}

func TestLogoutDestroysSession(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	cookie := testutil.LoginAs(t, db, alice.ID)
	// Someone else's session, so a logout that deletes too much is caught.
	bob := testutil.CreateUser(t, db, "bob")
	testutil.LoginAs(t, db, bob.ID)

	rec := httptest.NewRecorder()
	handler := LogoutHandler(db, func(int64) {})
	handler.ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/logout", nil, cookie))

	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("answered %d %q, want %d with no body", rec.Code, rec.Body.String(), http.StatusNoContent)
	}

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want the one that clears the session", len(cookies))
	}
	// A browser drops the cookie only if the name and path match the stored one.
	cleared := cookies[0]
	if cleared.Name != "session_token" || cleared.Value != "" || cleared.MaxAge >= 0 || cleared.Path != "/" {
		t.Errorf("cookie = %v, want an expired, empty session_token for /", cleared)
	}
	if !cleared.HttpOnly || cleared.SameSite != http.SameSiteStrictMode {
		t.Errorf("cookie = %v, want HttpOnly and SameSite=Strict", cleared)
	}

	var owners []int64
	rows, err := db.Query("SELECT user_id FROM sessions")
	if err != nil {
		t.Fatalf("reading the sessions: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var owner int64
		if err := rows.Scan(&owner); err != nil {
			t.Fatalf("reading a session: %v", err)
		}
		owners = append(owners, owner)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("reading the sessions: %v", err)
	}
	if !slices.Equal(owners, []int64{bob.ID}) {
		t.Errorf("sessions are left for users %v, want only %d", owners, bob.ID)
	}
}

// The session must be gone first, or a socket closed by the report could
// reconnect with it.
func TestLogoutReportsTheEndedSession(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	// An earlier account, so the reported id cannot be right by accident.
	testutil.CreateUser(t, db, "bob")
	alice := testutil.CreateUser(t, db, "alice")
	cookie := testutil.LoginAs(t, db, alice.ID)

	var reported []int64
	handler := LogoutHandler(db, func(userID int64) {
		reported = append(reported, userID)

		var sessions int
		if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&sessions); err != nil {
			t.Errorf("counting the sessions: %v", err)
		}
		if sessions != 0 {
			t.Errorf("got %d sessions when reported, want none", sessions)
		}
	})
	handler.ServeHTTP(httptest.NewRecorder(), testutil.NewJSONRequest(t, http.MethodPost, "/api/logout", nil, cookie))

	if !slices.Equal(reported, []int64{alice.ID}) {
		t.Errorf("reported users %v, want [%d] once", reported, alice.ID)
	}
}

// Logging out twice is not an error, and with nobody logged in there is nobody
// to report.
func TestLogoutWithoutAValidSession(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	_, err := db.Exec(
		"INSERT INTO sessions (token, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)",
		"expired-token", alice.ID, "2000-01-01T00:00:00Z", "2000-01-01T02:00:00Z",
	)
	if err != nil {
		t.Fatalf("storing an expired session: %v", err)
	}
	handler := LogoutHandler(db, func(userID int64) {
		t.Errorf("reported user %d, want no report", userID)
	})

	// A form on another site arrives without the SameSite=Strict cookie, so
	// clearing it then would let any site log the user out.
	tests := []struct {
		name        string
		cookie      *http.Cookie
		wantCleared int
	}{
		{"no cookie", nil, 0},
		{"unknown token", &http.Cookie{Name: models.SessionCookieName, Value: "unknown-token"}, 1},
		{"expired session", &http.Cookie{Name: models.SessionCookieName, Value: "expired-token"}, 1},
	}

	for _, tt := range tests {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/logout", nil, tt.cookie))

		if rec.Code != http.StatusNoContent {
			t.Errorf("%s: status = %d, want %d", tt.name, rec.Code, http.StatusNoContent)
		}
		cookies := rec.Result().Cookies()
		if len(cookies) != tt.wantCleared {
			t.Errorf("%s: got %d cookies, want %d", tt.name, len(cookies), tt.wantCleared)
		} else if tt.wantCleared == 1 && cookies[0].MaxAge >= 0 {
			t.Errorf("%s: cookies = %v, want the one that clears the session", tt.name, cookies)
		}
	}

	// An expired row is of no use to anyone, so logout removes it too.
	var sessions int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&sessions); err != nil {
		t.Fatalf("counting the sessions: %v", err)
	}
	if sessions != 0 {
		t.Errorf("got %d sessions, want the expired one deleted", sessions)
	}
}

// The session is still alive, so the answer must not say it ended, and the
// browser keeps the cookie to try again.
func TestLogoutAnswersInternalErrorWhenTheDatabaseFails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		fail func(t *testing.T, db *sql.DB)
	}{
		{"the session lookup", func(t *testing.T, db *sql.DB) {
			if err := db.Close(); err != nil {
				t.Fatalf("closing the database: %v", err)
			}
		}},
		{"deleting the session", func(t *testing.T, db *sql.DB) {
			_, err := db.Exec(`CREATE TRIGGER keep_sessions BEFORE DELETE ON sessions
				BEGIN SELECT RAISE(ABORT, 'refused'); END`)
			if err != nil {
				t.Fatalf("creating the trigger: %v", err)
			}
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := testutil.NewTestDB(t)
			alice := testutil.CreateUser(t, db, "alice")
			cookie := testutil.LoginAs(t, db, alice.ID)
			tt.fail(t, db)

			rec := httptest.NewRecorder()
			handler := LogoutHandler(db, func(userID int64) {
				t.Errorf("reported user %d, want no report", userID)
			})
			handler.ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/logout", nil, cookie))

			testutil.AssertError(t, rec, http.StatusInternalServerError, httpx.CodeInternal)
			if cookies := rec.Result().Cookies(); len(cookies) != 0 {
				t.Errorf("got %d cookies, want the session cookie left alone", len(cookies))
			}
		})
	}
}

// The page asks this on load, to learn who is logged in.
func TestMeAnswersTheLoggedInUser(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	_, user := createGoldenAccount(t, db)
	cookie := testutil.LoginAs(t, db, user.ID)

	rec := httptest.NewRecorder()
	// Behind WithUser, which puts the session's user where the handler reads it.
	WithUser(db)(MeHandler()).ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodGet, "/api/me", nil, cookie))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	testutil.AssertGolden(t, "self-user", testutil.DecodeBody[any](t, rec))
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
		{"over-long identifier", LoginInput{Identifier: strings.Repeat("a", maxEmailLength+1), Password: "password123"}},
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
