package models_test

import (
	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
	"testing"
)

func TestPostGolden(t *testing.T) {
	createdAt, err := clock.Parse("2026-12-01T10:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	post := models.Post{
		ID:           1,
		UserID:       2,
		Author:       "alice",
		Title:        "Favorite anime",
		Body:         "What is your favorite anime?",
		CreatedAt:    createdAt,
		Categories:   []models.Category{{ID: 1, Name: "Shonen", Kind: "demographic"}},
		Likes:        5,
		Dislikes:     2,
		CommentCount: 3,
		MyReaction:   models.Like,
	}
	testutil.AssertGolden(t, "post", post)
}
