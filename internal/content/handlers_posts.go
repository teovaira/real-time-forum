package content

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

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

// The longest title and body a post may have, in characters.
const (
	maxPostTitleRunes = 150
	maxPostBodyRunes  = 5000
)

// invalidFields returns a message for every field of the input that cannot be
// stored, so a form can mark them all at once. CreatePost cannot do this: it
// has no length limits and reports no field. known holds the stored categories.
func (in postInput) invalidFields(known []models.Category) map[string]string {
	fields := map[string]string{}

	if n := utf8.RuneCountInString(in.Title); n < 1 || n > maxPostTitleRunes {
		fields["title"] = fmt.Sprintf("must be 1 to %d characters", maxPostTitleRunes)
	}
	if n := utf8.RuneCountInString(in.Body); n < 1 || n > maxPostBodyRunes {
		fields["body"] = fmt.Sprintf("must be 1 to %d characters", maxPostBodyRunes)
	}

	stored := make(map[int64]bool, len(known))
	for _, category := range known {
		stored[category.ID] = true
	}
	unknown := slices.ContainsFunc(in.CategoryIDs, func(id int64) bool { return !stored[id] })
	if len(in.CategoryIDs) == 0 || unknown {
		fields["categoryIds"] = "choose at least one existing category"
	}

	return fields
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

		// Not r.URL.Query(), which drops a pair it cannot decode: the feed would
		// answer as if it had never been sent. The parse error quotes the
		// client's input, so it is not sent back.
		query, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, httpx.CodeBadRequest, "malformed query string")
			return
		}
		filter, err := ParsePostQuery(query, user.ID)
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

		// RequireAuth has let the request through, so there is a user.
		user, _ := auth.UserFromContext(r.Context())
		post, err := loadPost(db, postID, user.ID)
		if errors.Is(err, sql.ErrNoRows) {
			httpx.WriteError(w, http.StatusNotFound, httpx.CodeNotFound, "post not found")
			return
		}
		if err != nil {
			httpx.WriteInternal(w, err, "content: reading a post")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, post)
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

		// Lengths are those of the text as it will be stored.
		input.Title = strings.TrimSpace(input.Title)
		input.Body = strings.TrimSpace(input.Body)
		categories, err := ListCategories(db)
		if err != nil {
			httpx.WriteInternal(w, err, "content: checking the categories of a new post")
			return
		}
		if fields := input.invalidFields(categories); len(fields) > 0 {
			httpx.WriteValidationError(w, fields)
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
		post, err := loadPost(db, postID, user.ID)
		if err != nil {
			httpx.WriteInternal(w, err, "content: reading a new post")
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, post)
	}
}

// loadPost reads one post as a viewer sees it. The error wraps sql.ErrNoRows
// when there is no such post.
func loadPost(db *sql.DB, postID, viewerID int64) (models.Post, error) {
	post, err := GetPost(db, postID)
	if err != nil {
		return models.Post{}, err
	}
	posts := []models.Post{*post}
	if err := enrichPosts(db, posts, viewerID); err != nil {
		return models.Post{}, err
	}

	return posts[0], nil
}
