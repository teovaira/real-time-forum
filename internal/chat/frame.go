package chat

import (
	"database/sql"

	"real-time-forum/internal/httpx"
	"real-time-forum/internal/models"
)

// Deliverer sends a saved message to the people in it. The frame handler depends
// on this and not on the hub, so it can be tested with a fake.
type Deliverer interface {
	Deliver(msg *models.Message)
}

// HandleFrame acts on one frame sent by a client. It returns nil on success and
// otherwise the error frame to send back; it never touches the connection.
func HandleFrame(db *sql.DB, d Deliverer, senderID int64, raw []byte) *Frame {
	return &Frame{
		Type: TypeError,
		Data: struct {
			Code    httpx.ErrorCode `json:"code"`
			Message string          `json:"message"`
		}{httpx.CodeInternal, "not implemented"},
	}
}
