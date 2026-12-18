package auth

import (
	"testing"
	"time"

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
