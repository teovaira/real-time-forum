package testutil

import (
	"database/sql"
	"testing"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
)

// The columns a test rarely cares about get fixed values that satisfy the
// schema's NOT NULL and CHECK rules.
const (
	testFirstName = "Test"
	testLastName  = "User"
	testAge       = 30
	testGender    = "other"
)

// CreateUser inserts a member with the given nickname and returns it. It
// writes the row itself because testutil cannot import auth, which owns user
// creation in the product.
func CreateUser(t *testing.T, db *sql.DB, nickname string) models.User {
	t.Helper()

	email := nickname + "@test.dev"
	now := clock.NowString()

	result, err := db.Exec(
		`INSERT INTO users (nickname, email, password_hash, first_name, last_name, age, gender, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		nickname, email, "", testFirstName, testLastName, testAge, testGender, now,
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
		ID:        id,
		Nickname:  nickname,
		Email:     email,
		FirstName: testFirstName,
		LastName:  testLastName,
		Age:       testAge,
		Gender:    testGender,
		CreatedAt: createdAt,
	}
}
