package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func TestCreateSessionReturnsATokenAndATwoHourExpiry(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")

	token, expiresAt, err := CreateSession(db, user.ID)
	if err != nil {
		t.Fatalf("CreateSession returned an error: %v", err)
	}
	if token == "" {
		t.Fatal("CreateSession returned an empty token")
	}

	wantExpiry := time.Now().Add(2 * time.Hour)
	if expiresAt.Before(wantExpiry.Add(-time.Minute)) || expiresAt.After(wantExpiry.Add(time.Minute)) {
		t.Errorf("expiresAt = %v, want roughly %v (2h from now)", expiresAt, wantExpiry)
	}
}

func TestCreateSessionReplacesTheUsersEarlierSession(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")

	token1, _, err := CreateSession(db, user.ID)
	if err != nil {
		t.Fatalf("CreateSession returned an error: %v", err)
	}

	token2, _, err := CreateSession(db, user.ID)
	if err != nil {
		t.Fatalf("second CreateSession returned an error: %v", err)
	}
	if token1 == token2 {
		t.Fatal("expected a new token on the second call")
	}

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM sessions WHERE user_id = ?", user.ID).Scan(&count)
	if err != nil {
		t.Fatalf("failed to count sessions: %v", err)
	}
	if count != 1 {
		t.Errorf("expected exactly 1 session row for user %d, got %d", user.ID, count)
	}

	var tokenInDB string
	err = db.QueryRow("SELECT token FROM sessions WHERE user_id = ?", user.ID).Scan(&tokenInDB)
	if err != nil {
		t.Fatalf("failed to read token: %v", err)
	}
	if tokenInDB != token2 {
		t.Errorf("expected the surviving session to hold the second token, got %q", tokenInDB)
	}
}

func TestCreateSessionKeepsOtherUsersSessions(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	bob := testutil.CreateUser(t, db, "bob")

	bobToken, _, err := CreateSession(db, bob.ID)
	if err != nil {
		t.Fatalf("CreateSession for bob returned an error: %v", err)
	}

	// Alice logging in twice replaces her own session, and must leave bob's alone.
	for range 2 {
		if _, _, err := CreateSession(db, alice.ID); err != nil {
			t.Fatalf("CreateSession for alice returned an error: %v", err)
		}
	}

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM sessions WHERE token = ?", bobToken).Scan(&count)
	if err != nil {
		t.Fatalf("failed to count bob's sessions: %v", err)
	}
	if count != 1 {
		t.Errorf("expected bob's session to survive alice's logins, found %d rows", count)
	}
}

func TestCreateSessionForAnUnknownUserFailsAndLeavesTheDatabaseWritable(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")

	const unknownUserID = 9999
	if _, _, err := CreateSession(db, unknownUserID); err == nil {
		t.Fatal("expected an error for a user that does not exist, got nil")
	}

	// A transaction left open would still hold the write lock, so this login
	// would wait for it and fail with "database is locked".
	if _, _, err := CreateSession(db, user.ID); err != nil {
		t.Errorf("a login after a failed one returned an error: %v", err)
	}
}

func TestCreateSessionKeepsTheEarlierSessionWhenTheInsertFails(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")

	token, _, err := CreateSession(db, user.ID)
	if err != nil {
		t.Fatalf("CreateSession returned an error: %v", err)
	}

	// The trigger fails only the INSERT, so the DELETE before it succeeds and
	// the test can see whether the transaction undoes it.
	_, err = db.Exec(`CREATE TRIGGER fail_session_insert BEFORE INSERT ON sessions
		BEGIN SELECT RAISE(ABORT, 'insert refused'); END`)
	if err != nil {
		t.Fatalf("failed to create the trigger: %v", err)
	}

	if _, _, err := CreateSession(db, user.ID); err == nil {
		t.Fatal("expected an error when the insert fails, got nil")
	}

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM sessions WHERE token = ?", token).Scan(&count)
	if err != nil {
		t.Fatalf("failed to count sessions: %v", err)
	}
	if count != 1 {
		t.Errorf("expected the earlier session to survive a failed login, found %d rows", count)
	}
}

func TestCreateSessionReturnsAnErrorAndNoTokenWhenTheDatabaseFails(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")
	if err := db.Close(); err != nil {
		t.Fatalf("failed to close the database: %v", err)
	}

	token, _, err := CreateSession(db, user.ID)
	if err == nil {
		t.Error("expected an error when the database fails, got nil")
	}
	if token != "" {
		t.Errorf("expected no token with the error, got %q", token)
	}
}

func TestCreateSessionSucceedsForConcurrentLoginsOfOneUser(t *testing.T) {
	t.Parallel()

	const logins = 50

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")

	// Every goroutine waits on start, so the logins begin at the same moment
	// and interleave as they would when one user logs in from several tabs.
	start := make(chan struct{})
	errs := make(chan error, logins)
	var wg sync.WaitGroup
	for range logins {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, _, err := CreateSession(db, user.ID)
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)

	failed := 0
	var firstErr error
	for err := range errs {
		if err != nil {
			failed++
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	if failed > 0 {
		t.Errorf("%d of %d concurrent logins failed, first error: %v", failed, logins, firstErr)
	}

	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM sessions WHERE user_id = ?", user.ID).Scan(&count)
	if err != nil {
		t.Fatalf("failed to count sessions: %v", err)
	}
	if count != 1 {
		t.Errorf("expected exactly 1 session row for user %d, got %d", user.ID, count)
	}
}

func TestCreateSessionStoresTimestampsInUTC(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")

	token, _, err := CreateSession(db, user.ID)
	if err != nil {
		t.Fatalf("CreateSession returned an error: %v", err)
	}

	var createdAt, expiresAt string
	err = db.QueryRow(
		"SELECT created_at, expires_at FROM sessions WHERE token = ?", token,
	).Scan(&createdAt, &expiresAt)
	if err != nil {
		t.Fatalf("failed to read the session row: %v", err)
	}

	// Expiry is checked by comparing expires_at as text, which only orders
	// correctly when every row carries the same zone; created_at is stored the
	// same way.
	for _, column := range []struct{ name, value string }{
		{"created_at", createdAt},
		{"expires_at", expiresAt},
	} {
		if !strings.HasSuffix(column.value, "Z") {
			t.Errorf("%s = %q, want a UTC timestamp ending in Z", column.name, column.value)
		}
	}
}

func TestGetSessionUserReturnsTheUserOfAValidSession(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	want := testutil.CreateUser(t, db, "tester")
	session := testutil.LoginAs(t, db, want.ID)

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	// The cookie name is written out here on purpose: every browser that
	// already holds a session keeps it under this literal, so a change to the
	// constant must break this test.
	r.AddCookie(&http.Cookie{Name: "session_token", Value: session.Value})

	got, err := GetSessionUser(db, r)
	if err != nil {
		t.Fatalf("GetSessionUser returned an error: %v", err)
	}
	if got == nil {
		t.Fatal("expected a user, got nil")
	}
	if *got != want {
		t.Errorf("user = %+v, want %+v", *got, want)
	}
}

func TestGetSessionUserReturnsTheUserOfTheCookieAmongSeveralUsers(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	testutil.CreateUser(t, db, "alice")
	bob := testutil.CreateUser(t, db, "bob")
	bobSession := testutil.LoginAs(t, db, bob.ID)

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(bobSession)

	got, err := GetSessionUser(db, r)
	if err != nil {
		t.Fatalf("GetSessionUser returned an error: %v", err)
	}
	if got == nil {
		t.Fatal("expected a user, got nil")
	}
	if got.ID != bob.ID || got.Nickname != "bob" {
		t.Errorf("user = %d %q, want bob %d", got.ID, got.Nickname, bob.ID)
	}
}

func TestGetSessionReturnsTheSessionOfAValidCookie(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")
	token, expiresAt, err := CreateSession(db, user.ID)
	if err != nil {
		t.Fatalf("CreateSession returned an error: %v", err)
	}

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: token})

	got, err := GetSession(db, r)
	if err != nil {
		t.Fatalf("GetSession returned an error: %v", err)
	}
	if got == nil {
		t.Fatal("expected a session, got nil")
	}
	if got.Token != token {
		t.Errorf("Token = %q, want %q", got.Token, token)
	}
	if got.UserID != user.ID {
		t.Errorf("UserID = %d, want %d", got.UserID, user.ID)
	}
	// The row keeps whole seconds, so the expiry read back is the one
	// CreateSession returned with its fraction dropped.
	if want := expiresAt.Truncate(time.Second); !got.ExpiresAt.Equal(want) {
		t.Errorf("ExpiresAt = %v, want %v", got.ExpiresAt, want)
	}
	// Both sides are checked: a creation time in the future, such as the
	// expiry read into the wrong field, must fail too.
	if age := time.Since(got.CreatedAt); age < 0 || age > time.Minute {
		t.Errorf("CreatedAt = %v, want a time within the last minute", got.CreatedAt)
	}
}

func TestGetSessionWithoutACookieReturnsNoSessionAndNoError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	got, err := GetSession(db, r)
	if err != nil {
		t.Fatalf("expected no error for a missing cookie, got: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil session for a missing cookie, got %+v", got)
	}
}

func TestGetSessionWithAnUnknownTokenReturnsNoSessionAndNoError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	// A live session exists, so a lookup that ignored the token would find it.
	user := testutil.CreateUser(t, db, "tester")
	testutil.LoginAs(t, db, user.ID)

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "no-such-token"})

	got, err := GetSession(db, r)
	if err != nil {
		t.Fatalf("expected no error for an unknown token, got: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil session for an unknown token, got %+v", got)
	}
}

func TestGetSessionWithAnExpiredSessionReturnsNoSessionAndNoError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")
	session := testutil.LoginAs(t, db, user.ID)

	// The row stays in the table: an expired session must be ignored even
	// before anything deletes it.
	past := clock.Format(time.Now().Add(-time.Hour))
	if _, err := db.Exec("UPDATE sessions SET expires_at = ? WHERE token = ?", past, session.Value); err != nil {
		t.Fatalf("failed to backdate the session: %v", err)
	}

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(session)

	got, err := GetSession(db, r)
	if err != nil {
		t.Fatalf("expected no error for an expired session, got: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil session for an expired session, got %+v", got)
	}
}

func TestGetSessionComparesTheExpiryWithTheCurrentTime(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		expiresIn   time.Duration
		wantSession bool
	}{
		{name: "a session with a minute left is valid", expiresIn: time.Minute, wantSession: true},
		{name: "a session that expired a minute ago is not", expiresIn: -time.Minute, wantSession: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := testutil.NewTestDB(t)
			user := testutil.CreateUser(t, db, "tester")
			session := testutil.LoginAs(t, db, user.ID)

			expiresAt := clock.Format(time.Now().Add(tt.expiresIn))
			if _, err := db.Exec("UPDATE sessions SET expires_at = ? WHERE token = ?", expiresAt, session.Value); err != nil {
				t.Fatalf("failed to set the expiry: %v", err)
			}

			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.AddCookie(session)

			got, err := GetSession(db, r)
			if err != nil {
				t.Fatalf("GetSession returned an error: %v", err)
			}
			if (got != nil) != tt.wantSession {
				t.Errorf("session = %+v, want a session: %v", got, tt.wantSession)
			}
		})
	}
}

func TestGetSessionReturnsAnErrorWhenTheDatabaseFails(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("failed to close the database: %v", err)
	}

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "any-token"})

	got, err := GetSession(db, r)
	if err == nil {
		t.Error("expected an error when the database fails, got nil")
	}
	if got != nil {
		t.Errorf("expected nil session with the error, got %+v", got)
	}
}

func TestGetSessionUserReturnsAnErrorWhenTheDatabaseFails(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("failed to close the database: %v", err)
	}

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "any-token"})

	got, err := GetSessionUser(db, r)
	if err == nil {
		t.Error("expected an error when the database fails, got nil")
	}
	if got != nil {
		t.Errorf("expected nil user with the error, got %+v", got)
	}
}

func TestGetSessionUserReturnsAnErrorWhenTheUserQueryFails(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")
	session := testutil.LoginAs(t, db, user.ID)

	// Only the second query breaks: the session row is still readable, so
	// GetSession succeeds and the failure comes from the users lookup.
	if _, err := db.Exec("ALTER TABLE users RENAME TO users_gone"); err != nil {
		t.Fatalf("failed to break the users table: %v", err)
	}

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(session)

	got, err := GetSessionUser(db, r)
	if err == nil {
		t.Error("expected an error when the users query fails, got nil")
	}
	if got != nil {
		t.Errorf("expected nil user with the error, got %+v", got)
	}
}

func TestGetSessionUserWithoutACookieReturnsNoUserAndNoError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	got, err := GetSessionUser(db, r)
	if err != nil {
		t.Fatalf("expected no error for a missing cookie, got: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil user for a missing cookie, got %+v", got)
	}
}

func TestGetSessionUserWithAnUnknownTokenReturnsNoUserAndNoError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	// A live session exists, so a lookup that ignored the token would find it.
	user := testutil.CreateUser(t, db, "tester")
	testutil.LoginAs(t, db, user.ID)

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: models.SessionCookieName, Value: "no-such-token"})

	got, err := GetSessionUser(db, r)
	if err != nil {
		t.Fatalf("expected no error for an unknown token, got: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil user for an unknown token, got %+v", got)
	}
}

func TestGetSessionUserWithAnExpiredSessionReturnsNoUserAndNoError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")
	session := testutil.LoginAs(t, db, user.ID)

	// The row stays in the table: an expired session must be ignored even
	// before anything deletes it.
	past := clock.Format(time.Now().Add(-time.Hour))
	if _, err := db.Exec("UPDATE sessions SET expires_at = ? WHERE token = ?", past, session.Value); err != nil {
		t.Fatalf("failed to backdate the session: %v", err)
	}

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(session)

	got, err := GetSessionUser(db, r)
	if err != nil {
		t.Fatalf("expected no error for an expired session, got: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil user for an expired session, got %+v", got)
	}
}

func TestDestroySessionMakesTheTokenStopResolving(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")
	session := testutil.LoginAs(t, db, user.ID)

	if err := DestroySession(db, session.Value); err != nil {
		t.Fatalf("DestroySession returned an error: %v", err)
	}

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(session)

	got, err := GetSessionUser(db, r)
	if err != nil {
		t.Fatalf("GetSessionUser returned an error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil user after DestroySession, got %+v", got)
	}
}

func TestDestroySessionKeepsOtherUsersSessions(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	bob := testutil.CreateUser(t, db, "bob")
	aliceSession := testutil.LoginAs(t, db, alice.ID)
	bobSession := testutil.LoginAs(t, db, bob.ID)

	if err := DestroySession(db, aliceSession.Value); err != nil {
		t.Fatalf("DestroySession returned an error: %v", err)
	}

	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM sessions WHERE token = ?", bobSession.Value).Scan(&count)
	if err != nil {
		t.Fatalf("failed to count bob's sessions: %v", err)
	}
	if count != 1 {
		t.Errorf("expected bob's session to survive alice's logout, found %d rows", count)
	}
}

func TestDestroySessionReturnsAnErrorWhenTheDatabaseFails(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("failed to close the database: %v", err)
	}

	if err := DestroySession(db, "any-token"); err == nil {
		t.Error("expected an error when the database fails, got nil")
	}
}

func TestDestroySessionOfAnUnknownTokenIsNotAnError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)

	// Logout must work even when the session already expired or was replaced.
	if err := DestroySession(db, "no-such-token"); err != nil {
		t.Errorf("destroying an unknown token should not error, got: %v", err)
	}
}
