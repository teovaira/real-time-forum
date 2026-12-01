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

// ListUsersHandler serves the chat list, ordered and with each user's online
// state, so the client draws it as received and refetches it after a
// reconnect instead of rebuilding it from events.
func ListUsersHandler(db *sql.DB, p Presence) http.HandlerFunc {
	return notImplemented()
}

// ListMessagesHandler serves one page of a conversation, so opening it loads
// only the latest messages and scrolling up fetches older ones.
func ListMessagesHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}

// MarkReadHandler marks a conversation as read, so its unread count stays
// cleared after a reload.
func MarkReadHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}
