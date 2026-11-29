package models

import "time"

// Message is one private message. It carries the sender's nickname so a client
// can show it without a second request. ImageURL is nil for a text-only
// message and is sent as null, so the key is always present.
type Message struct {
	ID             int64     `json:"id"`
	SenderID       int64     `json:"senderId"`
	SenderNickname string    `json:"senderNickname"`
	ReceiverID     int64     `json:"receiverId"`
	Body           string    `json:"body"`
	ImageURL       *string   `json:"imageUrl"`
	CreatedAt      time.Time `json:"createdAt"`
}
