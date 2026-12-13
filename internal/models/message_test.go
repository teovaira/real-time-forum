package models_test

import (
	"testing"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func TestMessageGolden(t *testing.T) {
	t.Parallel()

	createdAt, err := clock.Parse("2026-12-01T10:10:00Z")
	if err != nil {
		t.Fatal(err)
	}

	testutil.AssertGolden(t, "message", models.Message{
		ID:             25,
		SenderID:       3,
		SenderNickname: "bob",
		ReceiverID:     2,
		Body:           "Did you watch the new episode?",
		CreatedAt:      createdAt,
	})
}
