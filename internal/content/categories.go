package content

import (
	"database/sql"
	"errors"

	"real-time-forum/internal/models"
)

// ListCategories returns every category, so a client can offer them as choices
// and filters.
func ListCategories(db *sql.DB) ([]models.Category, error) {
	return nil, errors.New("not implemented")
}

// PostIDsInCategory returns the posts that belong to a category, for filtering
// the feed.
func PostIDsInCategory(db *sql.DB, categoryID int64) ([]int64, error) {
	return nil, errors.New("not implemented")
}

// PostCategories returns the categories of several posts at once, so a page of
// posts does not need one query per post.
func PostCategories(db *sql.DB, postIDs []int64) (map[int64][]models.Category, error) {
	return nil, errors.New("not implemented")
}
