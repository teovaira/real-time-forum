package app

import (
	"database/sql"
	"net/http"
	"path/filepath"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/chat"
	"real-time-forum/internal/content"
	"real-time-forum/internal/httpx"
)

// NewHandler mounts every route on one mux and returns it, so the server and
// the end-to-end tests run exactly the same wiring. webDir holds index.html and
// the static folder.
//
// The hub's DisconnectUser is passed to auth as its session-end callback, so a
// logout closes that user's sockets without auth importing chat.
func NewHandler(db *sql.DB, hub *chat.Hub, webDir string) http.Handler {
	mux := http.NewServeMux()

	auth.RegisterRoutes(mux, db, hub.DisconnectUser)
	content.RegisterRoutes(mux, db)
	chat.RegisterRoutes(mux, db, hub)
	mux.Handle("GET /ws", chat.ServeWS(hub, db))
	httpx.RegisterStaticRoutes(mux, filepath.Join(webDir, "static"))
	// Mounted without a method, so an unknown /api/ path of any method gets
	// the JSON 404 instead of the mux's plain 405.
	mux.Handle("/", httpx.SPAHandler(filepath.Join(webDir, "index.html")))

	// Each package wraps its own protected routes in auth.RequireAuth, so
	// WithUser is the only middleware applied here: it adds the user when
	// there is one and never blocks. RequireAuth at this layer would also
	// block login and registration.
	return auth.WithUser(db)(mux)
}
