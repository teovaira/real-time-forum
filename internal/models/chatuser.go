package models

import "time"

// ChatUser is one row of the viewer's chat list. LastMessageAt and
// LastMessageID are pointers because a pair that never talked has neither, and
// the client needs null, not a zero value, to order those users by nickname.
type ChatUser struct {
	ID            int64      `json:"id"`
	Nickname      string     `json:"nickname"`
	Online        bool       `json:"online"`
	LastMessageAt *time.Time `json:"lastMessageAt"`
	LastMessageID *int64     `json:"lastMessageId"`
	UnreadCount   int        `json:"unreadCount"`
}
