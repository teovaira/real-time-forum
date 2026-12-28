package content

import (
	"database/sql"
	"errors"

	"real-time-forum/internal/models"
)

// enrichPosts adds to each post what its own row does not hold: categories,
// reaction totals, the comment count and the viewer's reaction. It takes the
// whole page at once, so the feed and a single post are filled by the same code.
func enrichPosts(db *sql.DB, posts []models.Post, viewerID int64) error {
	return errors.New("not implemented")
}
