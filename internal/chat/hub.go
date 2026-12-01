package chat

import (
	"context"

	"real-time-forum/internal/models"
)

// The build fails here if *Hub stops satisfying either interface, instead of
// where the hub is wired in.
var (
	_ Presence  = (*Hub)(nil)
	_ Deliverer = (*Hub)(nil)
)

// Hub tracks the connected clients and routes frames to them. One goroutine
// owns that state, so it needs no lock.
type Hub struct{}

// NewHub returns a hub. Run must be started for it to do any work.
func NewHub() *Hub {
	return &Hub{}
}

// Run serves the hub until ctx is cancelled. It is the only goroutine that may
// touch the client map.
func (h *Hub) Run(ctx context.Context) {
}

// OnlineUserIDs returns a copy of who is connected, safe to read from any
// goroutine.
func (h *Hub) OnlineUserIDs() map[int64]bool {
	return nil
}

// Deliver sends a new message to every connection of its sender and receiver, so
// all their tabs stay in step.
func (h *Hub) Deliver(msg *models.Message) {
}

// DisconnectUser closes every connection of a user whose session ended.
func (h *Hub) DisconnectUser(userID int64) {
}
