package content

import (
	"database/sql"
	"errors"
	"net/http"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/httpx"
	"real-time-forum/internal/models"
)

// categoryList is the body of a category listing: an object, not a bare array,
// like every other list the API answers with.
type categoryList struct {
	Categories []models.Category `json:"categories"`
}

// ListCategoriesHandler serves every category, so the client builds the post
// form and the filters from the stored list instead of a copy of its own.
func ListCategoriesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		categories, err := ListCategories(db)
		if err != nil {
			httpx.WriteInternal(w, err, "content: listing the categories")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, categoryList{Categories: categories})
	}
}

// ListPostsHandler serves one filtered page of the feed, with each post's
// counts and the viewer's reactions included, so a page needs no request per
// post.
func ListPostsHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}

// GetPostHandler serves one post, so a post opened from a link loads without
// the feed.
func GetPostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		postID, err := httpx.PathInt64(r, "id")
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, httpx.CodeBadRequest, err.Error())
			return
		}

		post, err := GetPost(db, postID)
		if errors.Is(err, sql.ErrNoRows) {
			httpx.WriteError(w, http.StatusNotFound, httpx.CodeNotFound, "post not found")
			return
		}
		if err != nil {
			httpx.WriteInternal(w, err, "content: reading a post")
			return
		}

		// RequireAuth has let the request through, so there is a user.
		user, _ := auth.UserFromContext(r.Context())
		posts := []models.Post{*post}
		if err := enrichPosts(db, posts, user.ID); err != nil {
			httpx.WriteInternal(w, err, "content: filling in a post")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, posts[0])
	}
}

// CreatePostHandler validates and stores a post by the logged-in user. The
// author comes from the session, never from the request body, so nobody can
// post as someone else.
func CreatePostHandler(db *sql.DB) http.HandlerFunc {
	return notImplemented()
}
