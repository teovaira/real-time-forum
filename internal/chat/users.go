package chat

import (
	"database/sql"
	"errors"

	"real-time-forum/internal/models"
)

// ListChatUsers returns everyone but the viewer, in chat list order: by latest
// message, then by nickname for users never talked to. online marks who is
// connected, so the database layer needs no knowledge of sockets.
func ListChatUsers(db *sql.DB, viewerID int64, online map[int64]bool) ([]models.ChatUser, error) {
	return nil, errors.New("not implemented")
}
