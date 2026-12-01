package content

import (
	"database/sql"
	"net/http"
)

// ListCommentsHandler serves the comments of a post.
func ListCommentsHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}

// CreateCommentHandler validates and stores a comment by the logged-in user.
func CreateCommentHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}
