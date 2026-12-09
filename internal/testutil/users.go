package testutil

import (
	"database/sql"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
)

// The columns a test rarely cares about get fixed values that satisfy the
// schema's NOT NULL and CHECK rules. Every test user shares one password, so a
// test that logs in does not have to look it up.
const (
	testPassword  = "password123"
	testFirstName = "Test"
	testLastName  = "User"
	testAge       = 30
	testGender    = "other"

	// testSessionLifetime is long enough that no test outlives its session.
	testSessionLifetime = 2 * time.Hour
)

// LoginAs starts a session for the user and returns the cookie a request
// carries to act as that user. It writes the session row itself because
// testutil cannot import auth, which owns sessions in the product. A user holds
// one session at a time, so a second call for the same user fails the test.
func LoginAs(t *testing.T, db *sql.DB, userID int64) *http.Cookie {
	t.Helper()

	token := uuid.NewString()
	now := time.Now()

	_, err := db.Exec(
		"INSERT INTO sessions (token, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)",
		token, userID, clock.Format(now), clock.Format(now.Add(testSessionLifetime)),
	)
	if err != nil {
		t.Fatalf("starting a session for user %d: %v", userID, err)
	}

	return &http.Cookie{Name: models.SessionCookieName, Value: token}
}

// CreateUser inserts a member with the given nickname and returns it. It
// writes the row itself because testutil cannot import auth, which owns user
// creation in the product.
func CreateUser(t *testing.T, db *sql.DB, nickname string) models.User {
	t.Helper()

	email := nickname + "@test.dev"
	now := clock.NowString()

	// The minimum cost keeps the suite fast; production hashing is a different
	// code path with its own cost.
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hashing the test password: %v", err)
	}

	result, err := db.Exec(
		`INSERT INTO users (nickname, email, password_hash, first_name, last_name, age, gender, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		nickname, email, string(hash), testFirstName, testLastName, testAge, testGender, now,
	)
	if err != nil {
		t.Fatalf("inserting user %q: %v", nickname, err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("reading the id of user %q: %v", nickname, err)
	}
	createdAt, err := clock.Parse(now)
	if err != nil {
		t.Fatalf("parsing the creation time %q: %v", now, err)
	}

	return models.User{
		ID:           id,
		Nickname:     nickname,
		Email:        email,
		PasswordHash: string(hash),
		FirstName:    testFirstName,
		LastName:     testLastName,
		Age:          testAge,
		Gender:       testGender,
		CreatedAt:    createdAt,
	}
}
