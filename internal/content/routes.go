package content

import (
	"database/sql"
	"net/http"
)

// RegisterRoutes mounts the post, category, comment and reaction routes on mux.
func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {
}

// notImplemented answers 501, so a route without behavior is never mistaken
// for a working one.
func notImplemented() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not implemented", http.StatusNotImplemented)
	}
}
