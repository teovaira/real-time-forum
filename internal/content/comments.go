package content

import (
	"database/sql"
	"errors"

	"real-time-forum/internal/models"
)

// CreateComment stores a comment on a post and returns its ID.
func CreateComment(db *sql.DB, postID, userID int64, body string) (int64, error) {
	return 0, errors.New("not implemented")
}

// ListComments returns the comments of a post, so they are loaded only when the
// post is opened.
func ListComments(db *sql.DB, postID int64) ([]models.Comment, error) {
	return nil, errors.New("not implemented")
}
