package models_test

import (
	"testing"

	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func TestSelfUserGolden(t *testing.T) {
	t.Parallel()

	testutil.AssertGolden(t, "self-user", models.SelfUser{
		ID:        2,
		Nickname:  "alice",
		Email:     "alice@test.dev",
		FirstName: "Alice",
		LastName:  "Johnson",
		Age:       25,
		Gender:    "female",
	})
}
