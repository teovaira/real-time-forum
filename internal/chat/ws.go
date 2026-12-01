package chat

import (
	"database/sql"
	"net/http"
)

// ServeWS upgrades a request with a valid session to a WebSocket and registers
// the connection with hub.
func ServeWS(hub *Hub, db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not implemented", http.StatusNotImplemented)
	})
}
