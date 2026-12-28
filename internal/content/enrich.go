package content

import (
	"database/sql"
	"fmt"

	"real-time-forum/internal/models"
)

// enrichPosts adds to each post what its own row does not hold: categories,
// reaction totals, the comment count and the viewer's reaction. It takes the
// whole page at once, so the feed and a single post are filled by the same code.
func enrichPosts(db *sql.DB, posts []models.Post, viewerID int64) error {
	ids := make([]int64, len(posts))
	for i, post := range posts {
		ids[i] = post.ID
	}

	categories, err := PostCategories(db, ids)
	if err != nil {
		return fmt.Errorf("reading post categories: %w", err)
	}
	counts, err := CountReactions(db, models.TargetPost, ids)
	if err != nil {
		return fmt.Errorf("counting post reactions: %w", err)
	}
	mine, err := UserReactions(db, models.TargetPost, ids, viewerID)
	if err != nil {
		return fmt.Errorf("reading the viewer's reactions: %w", err)
	}
	comments, err := CountComments(db, ids)
	if err != nil {
		return fmt.Errorf("counting post comments: %w", err)
	}

	// A post without comments or without a reaction from the viewer has no
	// entry, and the zero value a map then gives is the right answer.
	for i := range posts {
		id := posts[i].ID
		posts[i].Categories = categories[id]
		posts[i].Likes = counts[id].Likes
		posts[i].Dislikes = counts[id].Dislikes
		posts[i].MyReaction = mine[id]
		posts[i].CommentCount = comments[id]
	}

	return nil
}
