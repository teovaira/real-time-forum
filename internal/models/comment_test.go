package models_test

import (
	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
	"testing"
)

func TestCommentGolden(t *testing.T) {
	createdAt, err := clock.Parse("2026-12-01T10:05:00Z")
	if err != nil {
		t.Fatal(err)
	}
	comment := models.Comment{
		ID:         1,
		PostID:     1,
		UserID:     3,
		Author:     "bob",
		Body:       "My favorite anime is Naruto.",
		CreatedAt:  createdAt,
		Likes:      2,
		Dislikes:   0,
		MyReaction: models.NoReaction,
	}
	testutil.AssertGolden(t, "comment", comment)
}
