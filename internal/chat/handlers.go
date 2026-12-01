package chat

import (
	"database/sql"
	"net/http"
)

// Presence tells who is connected. The handlers depend on this and not on the
// hub, so they can be tested with a fake.
type Presence interface {
	OnlineUserIDs() map[int64]bool
}

// ListUsersHandler serves the chat list with each user's online state.
func ListUsersHandler(db *sql.DB, p Presence) http.HandlerFunc {
	return notImplemented()
}

// ListMessagesHandler serves one page of a conversation.
func ListMessagesHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}

// MarkReadHandler marks a conversation as read.
func MarkReadHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}
