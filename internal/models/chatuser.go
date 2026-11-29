package models

import "time"

// ChatUser is one row of the viewer's chat list. LastMessageAt and
// LastMessageID are pointers because a pair that never talked has neither:
// null, not a zero value, says to order that user by nickname and to show no
// date. The id alone orders the others; the time is only displayed.
type ChatUser struct {
	ID            int64      `json:"id"`
	Nickname      string     `json:"nickname"`
	Online        bool       `json:"online"`
	LastMessageAt *time.Time `json:"lastMessageAt"`
	LastMessageID *int64     `json:"lastMessageId"`
	UnreadCount   int        `json:"unreadCount"`
}
