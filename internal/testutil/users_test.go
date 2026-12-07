package testutil

import "testing"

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
