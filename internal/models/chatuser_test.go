package models_test

import (
	"encoding/json"
	"strings"
	"testing"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func TestChatUserGolden(t *testing.T) {
	t.Parallel()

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

// A user with no messages must still send both keys: the client tells them
// apart from the others by null, and a missing key is not null in JavaScript.
func TestChatUserWithoutMessagesSendsNull(t *testing.T) {
	t.Parallel()

	encoded, err := json.Marshal(models.ChatUser{ID: 4, Nickname: "carol"})
	if err != nil {
		t.Fatal(err)
	}

	for _, field := range []string{`"lastMessageAt":null`, `"lastMessageId":null`} {
		if !strings.Contains(string(encoded), field) {
			t.Errorf("encoded = %s, want it to contain %s", encoded, field)
		}
	}
}
