package models_test

import (
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
	"testing"
)

func TestReactionStateGolden(t *testing.T) {
	reaction := models.ReactionState{
		Likes:      5,
		Dislikes:   2,
		MyReaction: models.NoReaction,
	}
	testutil.AssertGolden(t, "reaction-state", reaction)
}
