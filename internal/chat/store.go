package chat

import (
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"real-time-forum/internal/models"
)

// MaxMessageBodyLen is the longest message accepted, counted in characters so
// that Greek or emoji text gets the same room as ASCII.
const MaxMessageBodyLen = 2000

// The reasons SaveMessage refuses a receiver, so callers can answer each one
// differently.
var (
	ErrReceiverNotFound = errors.New("receiver not found")
	ErrSelfMessage      = errors.New("message to yourself")
)

// ValidateMessageBody returns the trimmed body, or an error when it is empty or
// too long.
func ValidateMessageBody(body string) (string, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return "", errors.New("message body is empty")
	}
	if utf8.RuneCountInString(body) > MaxMessageBodyLen {
		return "", errors.New("message body is too long")
	}
	return body, nil
}

// SaveMessage stores a message and returns it as it will be delivered. A message
// is saved even when the receiver is offline.
func SaveMessage(db *sql.DB, senderID, receiverID int64, body string) (*models.Message, error) {
	return nil, errors.New("not implemented")
}

// ListMessages returns up to limit messages between two users that are older
// than beforeID, oldest first; a beforeID of 0 means the latest ones. The bool
// reports whether older messages remain.
func ListMessages(db *sql.DB, userA, userB, beforeID int64, limit int) ([]models.Message, bool, error) {
	return nil, false, errors.New("not implemented")
}

// MarkConversationRead marks what otherID sent to viewerID as read, so unread
// counts survive a reload.
func MarkConversationRead(db *sql.DB, viewerID, otherID int64) error {
	return errors.New("not implemented")
}
