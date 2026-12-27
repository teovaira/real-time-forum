package content

import (
	"database/sql"
	"net/http"

	"real-time-forum/internal/auth"
)

// RegisterRoutes mounts the post, category, comment and reaction routes on mux.
func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {
	mux.Handle("GET /api/categories", auth.RequireAuth(ListCategoriesHandler(db)))
	mux.Handle("GET /api/posts", auth.RequireAuth(ListPostsHandler(db)))
	mux.Handle("GET /api/posts/{id}", auth.RequireAuth(GetPostHandler(db)))
	mux.Handle("POST /api/posts", auth.RequireAuth(CreatePostHandler(db)))
}

// notImplemented answers 501, so a route without behavior is never mistaken
// for a working one.
func notImplemented() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not implemented", http.StatusNotImplemented)
	}
}
