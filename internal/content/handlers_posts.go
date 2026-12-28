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

// postList is the body of one page of the feed. HasMore says whether to offer
// the next page, so the client does not have to ask for it to find out.
type postList struct {
	Posts   []models.Post `json:"posts"`
	HasMore bool          `json:"hasMore"`
}

// postInput is what a client may send to create a post. It is not models.Post,
// which would let the client set the author and the counts too.
type postInput struct {
	Title       string  `json:"title"`
	Body        string  `json:"body"`
	CategoryIDs []int64 `json:"categoryIds"`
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
	return func(w http.ResponseWriter, r *http.Request) {
		// RequireAuth has let the request through, so there is a user.
		user, _ := auth.UserFromContext(r.Context())

		filter, err := ParsePostQuery(r.URL.Query(), user.ID)
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, httpx.CodeBadRequest, err.Error())
			return
		}

		posts, hasMore, err := ListPosts(db, filter)
		if err != nil {
			httpx.WriteInternal(w, err, "content: listing posts")
			return
		}
		if err := enrichPosts(db, posts, user.ID); err != nil {
			httpx.WriteInternal(w, err, "content: filling in posts")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, postList{Posts: posts, HasMore: hasMore})
	}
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
	return func(w http.ResponseWriter, r *http.Request) {
		var input postInput
		if !httpx.DecodeJSON(w, r, &input) {
			return
		}

		// RequireAuth has let the request through, so there is a user.
		user, _ := auth.UserFromContext(r.Context())
		postID, err := CreatePost(db, user.ID, input.Title, input.Body, input.CategoryIDs)
		if err != nil {
			httpx.WriteInternal(w, err, "content: creating a post")
			return
		}

		// Read back, so the answer holds what was stored: the trimmed text, the
		// creation time and the categories.
		post, err := GetPost(db, postID)
		if err != nil {
			httpx.WriteInternal(w, err, "content: reading a new post")
			return
		}
		posts := []models.Post{*post}
		if err := enrichPosts(db, posts, user.ID); err != nil {
			httpx.WriteInternal(w, err, "content: filling in a new post")
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, posts[0])
	}
}
