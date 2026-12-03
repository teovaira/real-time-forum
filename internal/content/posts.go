package content

import (
	"database/sql"
	"errors"

	"real-time-forum/internal/models"
)

// PostFilter narrows and pages a post listing. A nil pointer means that filter
// is not applied.
type PostFilter struct {
	CategoryID      *int64
	CreatedByUserID *int64
	LikedByUserID   *int64
	Limit           int
	Offset          int
}

// CreatePost stores a post with its categories and returns its ID.
func CreatePost(db *sql.DB, userID int64, title, body string, categoryIDs []int64) (int64, error) {
	return 0, errors.New("not implemented")
}

// GetPost returns one post. A missing post gives an error wrapping
// sql.ErrNoRows, so a caller checks it with errors.Is to tell it apart from a
// database failure.
func GetPost(db *sql.DB, postID int64) (*models.Post, error) {
	return nil, errors.New("not implemented")
}

// ListPosts returns one page of posts matching f. hasMore tells a client
// whether to offer another page.
func ListPosts(db *sql.DB, f PostFilter) (posts []models.Post, hasMore bool, err error) {
	return nil, false, errors.New("not implemented")
}

// CountComments returns the number of comments of several posts at once, so a
// page of posts does not need one query per post.
func CountComments(db *sql.DB, postIDs []int64) (map[int64]int, error) {
	return nil, errors.New("not implemented")
}
