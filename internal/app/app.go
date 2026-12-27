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
// logout or a new login closes that user's sockets without auth importing chat.
func NewHandler(db *sql.DB, hub *chat.Hub, webDir string) http.Handler {
	mux := http.NewServeMux()

	auth.RegisterRoutes(mux, db, hub.DisconnectUser)
	content.RegisterRoutes(mux, db)
	chat.RegisterRoutes(mux, db, hub)
	mux.Handle("GET /ws", chat.ServeWS(hub, db))
	httpx.RegisterStaticRoutes(mux, filepath.Join(webDir, "static"))
	// Mounted without a method, so it matches every method: the mux never
	// answers 405. Apart from the mux's own redirects, every request no other
	// route matches, a wrong method on a known path included, reaches
	// SPAHandler, which answers it with a 404 unless it is a GET or HEAD for
	// "/". Under /api/ that 404 is the JSON error envelope.
	mux.Handle("/", httpx.SPAHandler(filepath.Join(webDir, "index.html")))

	// A package that registers protected routes wraps them in auth.RequireAuth
	// itself, so WithUser is the only middleware applied here: it adds the user
	// when there is one and lets a guest through. It stops a request only when
	// the session lookup fails, with a 500. RequireAuth at this layer would also
	// block login and registration.
	return auth.WithUser(db)(mux)
}
