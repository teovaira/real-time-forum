package chat

import "time"

// Frame is an outgoing WebSocket message. Type tells the client how to read
// Data.
type Frame struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

// The frame types, which the browser client uses with the same strings.
const (
	TypeMessageSend    = "message.send"
	TypeMessageNew     = "message.new"
	TypePresenceUpdate = "presence.update"
	TypeError          = "error"
)

// The limits of one connection.
const (
	// SendBufferSize is how many frames may wait for a client. A client whose
	// buffer is full is dropped, so it never blocks the hub.
	SendBufferSize = 256
	// WriteWait is the time allowed to write one frame.
	WriteWait = 10 * time.Second
	// PongWait is how long a silent connection is kept.
	PongWait = 60 * time.Second
	// PingPeriod must be shorter than PongWait, so a live client can answer in
	// time.
	PingPeriod = 54 * time.Second
	// MaxFrameBytes leaves room for the longest message body in multi-byte
	// characters.
	MaxFrameBytes = 16384
	// CloseSessionEnded tells a client that its session is over and that it
	// must not simply reconnect.
	CloseSessionEnded = 1008
)
