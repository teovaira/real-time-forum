package testutil

import (
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
)

func TestLoginAsStartsASessionThatLastsAtLeastAnHour(t *testing.T) {
	t.Parallel()

	// Far longer than any test, so no test sees its session expire.
	const minimumLifetime = time.Hour

	db := NewTestDB(t)
	user := CreateUser(t, db, "teo")

	LoginAs(t, db, user.ID)

	var stored string
	if err := db.QueryRow("SELECT expires_at FROM sessions WHERE user_id = ?", user.ID).Scan(&stored); err != nil {
		t.Fatalf("reading the session of user %d: %v", user.ID, err)
	}
	expiresAt, err := clock.Parse(stored)
	if err != nil {
		t.Fatalf("parsing expires_at %q: %v", stored, err)
	}
	if earliest := time.Now().Add(minimumLifetime); expiresAt.Before(earliest) {
		t.Errorf("session expires at %v, want no earlier than %v", expiresAt, earliest)
	}
}

func TestLoginAsReturnsTheCookieOfTheStoredSession(t *testing.T) {
	t.Parallel()

	db := NewTestDB(t)
	user := CreateUser(t, db, "teo")

	cookie := LoginAs(t, db, user.ID)

	var token string
	if err := db.QueryRow("SELECT token FROM sessions WHERE user_id = ?", user.ID).Scan(&token); err != nil {
		t.Fatalf("reading the session of user %d: %v", user.ID, err)
	}
	if token == "" {
		t.Fatal("stored session token is empty")
	}
	if cookie.Name != models.SessionCookieName {
		t.Errorf("cookie name = %q, want %q", cookie.Name, models.SessionCookieName)
	}
	if cookie.Value != token {
		t.Errorf("cookie value = %q, want the stored token %q", cookie.Value, token)
	}
}

func TestCreateUserHashesAtTheMinimumCost(t *testing.T) {
	t.Parallel()

	db := NewTestDB(t)

	user := CreateUser(t, db, "teo")

	cost, err := bcrypt.Cost([]byte(user.PasswordHash))
	if err != nil {
		t.Fatalf("reading the cost of the hash: %v", err)
	}
	if cost != bcrypt.MinCost {
		t.Errorf("bcrypt cost = %d, want the minimum %d", cost, bcrypt.MinCost)
	}
}

func TestCreateUserStoresAHashOfThePassword(t *testing.T) {
	t.Parallel()

	db := NewTestDB(t)

	user := CreateUser(t, db, "teo")

	var stored string
	if err := db.QueryRow("SELECT password_hash FROM users WHERE id = ?", user.ID).Scan(&stored); err != nil {
		t.Fatalf("reading the hash of user %d: %v", user.ID, err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored), []byte("password123")); err != nil {
		t.Errorf("stored hash does not match the password %q: %v", "password123", err)
	}
	if user.PasswordHash != stored {
		t.Errorf("returned hash %q differs from the stored hash %q", user.PasswordHash, stored)
	}
}

func TestCreateUserReturnsEveryStoredField(t *testing.T) {
	t.Parallel()

	db := NewTestDB(t)

	user := CreateUser(t, db, "teo")

	var stored models.User
	var createdAt string
	err := db.QueryRow(
		`SELECT id, nickname, email, password_hash, first_name, last_name, age, gender, created_at
		 FROM users WHERE id = ?`,
		user.ID,
	).Scan(&stored.ID, &stored.Nickname, &stored.Email, &stored.PasswordHash,
		&stored.FirstName, &stored.LastName, &stored.Age, &stored.Gender, &createdAt)
	if err != nil {
		t.Fatalf("reading user %d from the database: %v", user.ID, err)
	}
	if stored.CreatedAt, err = clock.Parse(createdAt); err != nil {
		t.Fatalf("parsing created_at %q: %v", createdAt, err)
	}

	// Times are compared as instants with Equal; == would also compare their
	// location and monotonic reading, which say nothing about the stored row.
	if !user.CreatedAt.Equal(stored.CreatedAt) {
		t.Errorf("returned CreatedAt %v, stored %v", user.CreatedAt, stored.CreatedAt)
	}
	returned := user
	returned.CreatedAt, stored.CreatedAt = time.Time{}, time.Time{}
	if returned != stored {
		t.Errorf("returned user differs from the stored row:\nreturned %+v\nstored   %+v", returned, stored)
	}
}

func TestCreateUserReturnsTheStoredUser(t *testing.T) {
	t.Parallel()

	db := NewTestDB(t)

	user := CreateUser(t, db, "teo")

	var nickname, email string
	err := db.QueryRow("SELECT nickname, email FROM users WHERE id = ?", user.ID).Scan(&nickname, &email)
	if err != nil {
		t.Fatalf("reading user %d from the database: %v", user.ID, err)
	}
	if user.Nickname != nickname || nickname != "teo" {
		t.Errorf("nickname: returned %q, stored %q, want %q", user.Nickname, nickname, "teo")
	}
	if user.Email != email || email != "teo@test.dev" {
		t.Errorf("email: returned %q, stored %q, want %q", user.Email, email, "teo@test.dev")
	}
}
