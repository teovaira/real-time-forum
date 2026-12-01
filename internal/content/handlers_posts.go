package content

import (
	"database/sql"
	"net/http"
)

// ListCategoriesHandler serves every category.
func ListCategoriesHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}

// ListPostsHandler serves one filtered page of the feed.
func ListPostsHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}

// GetPostHandler serves one post.
func GetPostHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}

// CreatePostHandler validates and stores a post by the logged-in user.
func CreatePostHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}
