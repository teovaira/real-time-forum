package chat

import (
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"real-time-forum/internal/clock"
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
// is saved even when the receiver is offline. The body is stored as given, so
// that its rules live in one place: pass what ValidateMessageBody returned.
// It returns ErrSelfMessage or ErrReceiverNotFound when the receiver is refused.
func SaveMessage(db *sql.DB, senderID, receiverID int64, body string) (*models.Message, error) {
	if senderID == receiverID {
		return nil, ErrSelfMessage
	}

	// Everything that is read comes before the insert, so a failed read cannot
	// report an error for a message that is already stored.
	var nickname string
	err := db.QueryRow("SELECT nickname FROM users WHERE id = ?", senderID).Scan(&nickname)
	if err != nil {
		return nil, err
	}
	// Looked up here because the foreign key error does not say which of the
	// two ids is missing.
	var found int64
	err = db.QueryRow("SELECT id FROM users WHERE id = ?", receiverID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrReceiverNotFound
	}
	if err != nil {
		return nil, err
	}

	now := clock.NowString()
	createdAt, err := clock.Parse(now)
	if err != nil {
		return nil, err
	}

	result, err := db.Exec(
		"INSERT INTO messages (sender_id, receiver_id, body, created_at) VALUES (?, ?, ?, ?)",
		senderID, receiverID, body, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &models.Message{
		ID:             id,
		SenderID:       senderID,
		SenderNickname: nickname,
		ReceiverID:     receiverID,
		Body:           body,
		CreatedAt:      createdAt,
	}, nil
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
