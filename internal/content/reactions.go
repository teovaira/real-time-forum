package content

import (
	"database/sql"
	"errors"

	"real-time-forum/internal/models"
)

// ErrTargetNotFound reports a reaction on a post or comment that does not
// exist. The database cannot enforce that itself, because one column points at
// either table.
var ErrTargetNotFound = errors.New("reaction target not found")

// ReactionCounts holds the likes and dislikes of one post or comment.
type ReactionCounts struct {
	Likes    int
	Dislikes int
}

// UpsertReaction applies a user's like or dislike to a post or comment,
// replacing or removing the one already there. It returns ErrTargetNotFound
// when the post or comment does not exist.
func UpsertReaction(db *sql.DB, target models.ReactionTarget, targetID int64, userID int64, value models.ReactionValue) error {
	return errors.New("not implemented")
}

// CountReactions returns the totals of several posts or comments at once.
func CountReactions(db *sql.DB, target models.ReactionTarget, ids []int64) (map[int64]ReactionCounts, error) {
	return nil, errors.New("not implemented")
}

// UserReactions returns one user's own reactions to several posts or comments,
// so a client can show which button is active.
func UserReactions(db *sql.DB, target models.ReactionTarget, ids []int64, userID int64) (map[int64]models.ReactionValue, error) {
	return nil, errors.New("not implemented")
}

// PostIDsLikedByUser returns the posts a user liked, for filtering the feed.
func PostIDsLikedByUser(db *sql.DB, userID int64) ([]int64, error) {
	return nil, errors.New("not implemented")
}
