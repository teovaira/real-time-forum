// Package chat owns private messaging: storing messages, the routes that list
// users and history, and the WebSocket path that delivers messages and presence
// live. The two sides meet through the Presence and Deliverer interfaces, so
// each can be tested without the other.
package chat
