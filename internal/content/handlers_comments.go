package content

import (
	"database/sql"
	"net/http"
)

// ListCommentsHandler serves the comments of a post. It is a separate route so
// comments load only when a post is opened.
func ListCommentsHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}

// CreateCommentHandler validates and stores a comment by the logged-in user. The
// author comes from the session, never from the request body, so nobody can
// comment as someone else.
func CreateCommentHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}
