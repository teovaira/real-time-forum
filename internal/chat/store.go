package chat

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"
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
		return nil, fmt.Errorf("save message: %w", err)
	}
	// Looked up here because the foreign key error does not say which of the
	// two ids is missing.
	var found int64
	err = db.QueryRow("SELECT id FROM users WHERE id = ?", receiverID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrReceiverNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("save message: %w", err)
	}

	now := clock.NowString()
	createdAt, err := clock.Parse(now)
	if err != nil {
		return nil, fmt.Errorf("save message: %w", err)
	}

	result, err := db.Exec(
		"INSERT INTO messages (sender_id, receiver_id, body, created_at) VALUES (?, ?, ?, ?)",
		senderID, receiverID, body, now,
	)
	if err != nil {
		return nil, fmt.Errorf("save message: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("save message: %w", err)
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
// reports whether older messages remain. A limit below 1 is an error, because it
// can only come from a mistake in the calling code.
func ListMessages(db *sql.DB, userA, userB, beforeID int64, limit int) ([]models.Message, bool, error) {
	if limit < 1 {
		return nil, false, fmt.Errorf("message page limit %d is below 1", limit)
	}

	// Every id is below the largest one, so the latest page needs no query of
	// its own.
	if beforeID == 0 {
		beforeID = math.MaxInt64
	}

	// One SELECT per direction, so each can read an index in id order. A
	// single SELECT with OR would have to sort the whole conversation.
	rows, err := db.Query(`
		SELECT m.id, m.sender_id, u.nickname, m.receiver_id, m.body, m.created_at
		FROM messages m JOIN users u ON u.id = m.sender_id
		WHERE m.sender_id = ? AND m.receiver_id = ? AND m.id < ?
		UNION ALL
		SELECT m.id, m.sender_id, u.nickname, m.receiver_id, m.body, m.created_at
		FROM messages m JOIN users u ON u.id = m.sender_id
		WHERE m.sender_id = ? AND m.receiver_id = ? AND m.id < ?
		ORDER BY 1 DESC
		LIMIT ?`,
		// One more than asked for, to learn whether older messages remain.
		userA, userB, beforeID, userB, userA, beforeID, limit+1,
	)
	if err != nil {
		return nil, false, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()

	messages := []models.Message{}
	for rows.Next() {
		var (
			msg       models.Message
			createdAt string
		)
		err := rows.Scan(&msg.ID, &msg.SenderID, &msg.SenderNickname, &msg.ReceiverID, &msg.Body, &createdAt)
		if err != nil {
			return nil, false, fmt.Errorf("list messages: %w", err)
		}
		msg.CreatedAt, err = clock.Parse(createdAt)
		if err != nil {
			return nil, false, fmt.Errorf("list messages: %w", err)
		}
		messages = append(messages, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, false, fmt.Errorf("list messages: %w", err)
	}

	hasMore := len(messages) > limit
	if hasMore {
		messages = messages[:limit]
	}
	// Read newest first to get the latest page, shown oldest first.
	slices.Reverse(messages)

	return messages, hasMore, nil
}

// MarkConversationRead marks what otherID sent to viewerID as read, so the
// unread count stays cleared after a reload. A message that was already read
// keeps its first read time.
func MarkConversationRead(db *sql.DB, viewerID, otherID int64) error {
	_, err := db.Exec(
		"UPDATE messages SET read_at = ? WHERE sender_id = ? AND receiver_id = ? AND read_at IS NULL",
		clock.NowString(), otherID, viewerID,
	)
	if err != nil {
		return fmt.Errorf("mark conversation read: %w", err)
	}

	return nil
}
