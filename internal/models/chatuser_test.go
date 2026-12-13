package models_test

import (
	"testing"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func TestChatUserGolden(t *testing.T) {
	lastMessageAt, err := clock.Parse("2026-12-01T10:10:00Z")
	if err != nil {
		t.Fatal(err)
	}
	lastMessageID := int64(25)

	testutil.AssertGolden(t, "chat-user", models.ChatUser{
		ID:            3,
		Nickname:      "bob",
		Online:        true,
		LastMessageAt: &lastMessageAt,
		LastMessageID: &lastMessageID,
		UnreadCount:   2,
	})
}
