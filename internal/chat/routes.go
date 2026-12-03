package chat

import (
	"database/sql"
	"net/http"
)

// RegisterRoutes mounts the chat list and message routes on mux. The WebSocket
// route is not among them; ServeWS provides that handler.
func RegisterRoutes(mux *http.ServeMux, db *sql.DB, p Presence) {
}

// notImplemented answers 501, so a route without behavior is never mistaken
// for a working one.
func notImplemented() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not implemented", http.StatusNotImplemented)
	}
}
