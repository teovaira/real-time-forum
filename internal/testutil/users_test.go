package testutil

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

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
