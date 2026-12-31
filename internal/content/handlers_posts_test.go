package content

import (
	"cmp"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"real-time-forum/internal/httpx"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func TestCreatePostHandler(t *testing.T) {
	t.Parallel()

	db := newPostTestDB(t)
	alice := testutil.CreateUser(t, db, "alice").ID
	action := insertPostTestCategory(t, db, "Action", "genre")
	cookie := testutil.LoginAs(t, db, alice)

	rec := httptest.NewRecorder()
	newContentHandler(db).ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/posts", map[string]any{
		"title": "  First  ",
		"body":  "\n Hello \n",
		// A category picked twice is stored once.
		"categoryIds": []int64{action, action},
	}, cookie))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	got := testutil.DecodeBody[models.Post](t, rec)
	stored, err := GetPost(db, got.ID)
	if err != nil {
		t.Fatalf("read the created post: %v", err)
	}
	want := models.Post{
		ID:         stored.ID,
		UserID:     alice,
		Author:     "alice",
		Title:      "First",
		Body:       "Hello",
		CreatedAt:  stored.CreatedAt,
		Categories: []models.Category{{ID: action, Name: "Action", Kind: "genre"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("post = %#v, want %#v", got, want)
	}
	if stored.Title != want.Title || stored.Body != want.Body || stored.UserID != alice {
		t.Errorf("stored post = %#v, want the trimmed text by user %d", stored, alice)
	}
}

// The server stores text as written: the page shows it as text, never as markup,
// so escaping it here would put the escape codes on screen.
func TestCreatePostHandlerKeepsMarkupAsWritten(t *testing.T) {
	t.Parallel()

	const (
		title = `<b>Tom & Jerry</b>`
		body  = `<script>alert("x")</script>'; DROP TABLE posts; --`
	)
	db := newPostTestDB(t)
	action := insertPostTestCategory(t, db, "Action", "genre")
	cookie := testutil.LoginAs(t, db, testutil.CreateUser(t, db, "alice").ID)

	rec := httptest.NewRecorder()
	newContentHandler(db).ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/posts",
		map[string]any{"title": title, "body": body, "categoryIds": []int64{action}}, cookie))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	got := testutil.DecodeBody[models.Post](t, rec)
	if got.Title != title || got.Body != body {
		t.Errorf("title, body = %q, %q, want %q, %q", got.Title, got.Body, title, body)
	}
}

func TestCreatePostHandlerRefusesABadBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "not JSON", body: `{`},
		{name: "a value of the wrong type", body: `{"title": 1, "body": "Hello", "categoryIds": [1]}`},
		// The author is the session's user, so no field may name one.
		{name: "an author", body: `{"title": "First", "body": "Hello", "categoryIds": [1], "userId": 99}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newPostTestDB(t)
			insertPostTestCategory(t, db, "Action", "genre")
			cookie := testutil.LoginAs(t, db, testutil.CreateUser(t, db, "alice").ID)

			req := httptest.NewRequest(http.MethodPost, "/api/posts", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			newContentHandler(db).ServeHTTP(rec, req)

			testutil.AssertError(t, rec, http.StatusBadRequest, httpx.CodeBadRequest)
			var posts int
			if err := db.QueryRow("SELECT COUNT(*) FROM posts").Scan(&posts); err != nil {
				t.Fatalf("count the posts: %v", err)
			}
			if posts != 0 {
				t.Errorf("stored posts = %d, want 0", posts)
			}
		})
	}
}

func TestCreatePostHandlerValidatesTheFields(t *testing.T) {
	t.Parallel()

	const (
		titleError    = "must be 1 to 150 characters"
		bodyError     = "must be 1 to 5000 characters"
		categoryError = "choose at least one existing category"
	)
	// post is a valid request with one field replaced.
	post := func(field string, value any) map[string]any {
		body := map[string]any{"title": "First", "body": "Hello", "categoryIds": []int64{1}}
		body[field] = value
		return body
	}
	allFields := map[string]string{"title": titleError, "body": bodyError, "categoryIds": categoryError}

	tests := []struct {
		name   string
		body   any
		fields map[string]string // nil means the post is accepted
	}{
		{name: "an empty title", body: post("title", ""), fields: map[string]string{"title": titleError}},
		{name: "a blank title", body: post("title", " \n\t "), fields: map[string]string{"title": titleError}},
		// A no-break space and an ideographic space are blank too.
		{name: "a title of unicode spaces", body: post("title", "\u00a0\u3000"), fields: map[string]string{"title": titleError}},
		{name: "a body of unicode spaces", body: post("body", "\u00a0\u3000"), fields: map[string]string{"body": bodyError}},
		{name: "a title of one character", body: post("title", "α")},
		{name: "a body of one character", body: post("body", "🎌")},
		// Greek and emoji take several bytes each, so these count characters.
		{name: "the longest title", body: post("title", " "+strings.Repeat("α", 150)+" ")},
		{name: "a title too long", body: post("title", strings.Repeat("α", 151)), fields: map[string]string{"title": titleError}},
		{name: "a blank body", body: post("body", "   "), fields: map[string]string{"body": bodyError}},
		{name: "the longest body", body: post("body", strings.Repeat("🎌", 5000))},
		{name: "a body too long", body: post("body", strings.Repeat("🎌", 5001)), fields: map[string]string{"body": bodyError}},
		{name: "no category", body: post("categoryIds", []int64{}), fields: map[string]string{"categoryIds": categoryError}},
		{name: "an unknown category", body: post("categoryIds", []int64{999}), fields: map[string]string{"categoryIds": categoryError}},
		{name: "one unknown category among known ones", body: post("categoryIds", []int64{1, 999}), fields: map[string]string{"categoryIds": categoryError}},
		{name: "an empty object", body: map[string]any{}, fields: allFields},
		{name: "null", body: json.RawMessage("null"), fields: allFields},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newPostTestDB(t)
			insertPostTestCategory(t, db, "Action", "genre") // gets id 1
			cookie := testutil.LoginAs(t, db, testutil.CreateUser(t, db, "alice").ID)

			rec := httptest.NewRecorder()
			newContentHandler(db).ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/posts", tt.body, cookie))

			wantPosts := 1
			if tt.fields == nil {
				if rec.Code != http.StatusCreated {
					t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
				}
			} else {
				wantPosts = 0
				testutil.AssertError(t, rec, http.StatusUnprocessableEntity, httpx.CodeValidation)
				got := testutil.DecodeBody[struct {
					Error struct {
						Fields map[string]string `json:"fields"`
					} `json:"error"`
				}](t, rec).Error.Fields
				if !reflect.DeepEqual(got, tt.fields) {
					t.Errorf("fields = %v, want %v", got, tt.fields)
				}
			}
			var posts int
			if err := db.QueryRow("SELECT COUNT(*) FROM posts").Scan(&posts); err != nil {
				t.Fatalf("count the posts: %v", err)
			}
			if posts != wantPosts {
				t.Errorf("stored posts = %d, want %d", posts, wantPosts)
			}
		})
	}
}

func TestCreatePostHandlerHidesADatabaseError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		sabotage string // SQL that makes one step of creating a post fail
	}{
		{name: "checking the categories fails", sabotage: "DROP TABLE categories"},
		{name: "storing it fails", sabotage: "DROP TABLE post_categories"},
		{
			name: "reading it back fails",
			// The insert succeeds, but leaves a time that cannot be read.
			sabotage: "CREATE TRIGGER spoil AFTER INSERT ON posts BEGIN UPDATE posts SET created_at = 'never'; END",
		},
		{name: "filling it in fails", sabotage: "DROP TABLE reactions"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newPostTestDB(t)
			insertPostTestCategory(t, db, "Action", "genre") // gets id 1
			cookie := testutil.LoginAs(t, db, testutil.CreateUser(t, db, "alice").ID)
			if _, err := db.Exec(tt.sabotage); err != nil {
				t.Fatalf("break the database: %v", err)
			}

			rec := httptest.NewRecorder()
			body := map[string]any{"title": "First", "body": "Hello", "categoryIds": []int64{1}}
			newContentHandler(db).ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/posts", body, cookie))

			testutil.AssertError(t, rec, http.StatusInternalServerError, httpx.CodeInternal)
			const generic = `"message":"internal server error"`
			if got := rec.Body.String(); !strings.Contains(got, generic) {
				t.Errorf("body = %s, want only the generic message", got)
			}
		})
	}
}

func TestListPostsHandler(t *testing.T) {
	t.Parallel()

	db := newPostTestDB(t)
	alice := testutil.CreateUser(t, db, "alice").ID
	bob := testutil.CreateUser(t, db, "bob").ID
	action := insertPostTestCategory(t, db, "Action", "genre")
	news := insertPostTestCategory(t, db, "News", "discussion")
	// Both have the same stored time, so the higher id counts as the newer.
	firstID := insertPostFixture(t, db, alice, "First", "Hello", action)
	secondID := insertPostFixture(t, db, bob, "Second", "Again", news)
	if _, err := CreateComment(db, firstID, alice, "a comment"); err != nil {
		t.Fatalf("create comment: %v", err)
	}
	if err := UpsertReaction(db, models.TargetPost, firstID, bob, models.Like); err != nil {
		t.Fatalf("like the post: %v", err)
	}
	// Bob reads: one post is his, and he liked the other.
	cookie := testutil.LoginAs(t, db, bob)
	handler := newContentHandler(db)

	createdAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	first := models.Post{
		ID: firstID, UserID: alice, Author: "alice", Title: "First", Body: "Hello", CreatedAt: createdAt,
		Categories: []models.Category{{ID: action, Name: "Action", Kind: "genre"}},
		Likes:      1, CommentCount: 1, MyReaction: models.Like,
	}
	second := models.Post{
		ID: secondID, UserID: bob, Author: "bob", Title: "Second", Body: "Again", CreatedAt: createdAt,
		Categories: []models.Category{{ID: news, Name: "News", Kind: "discussion"}},
	}

	get := func(t *testing.T, query string) *httptest.ResponseRecorder {
		t.Helper()

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodGet, "/api/posts"+query, nil, cookie))
		return rec
	}

	pages := []struct {
		name    string
		query   string
		posts   []models.Post
		hasMore bool
	}{
		{name: "every post, newest first", query: "", posts: []models.Post{second, first}},
		{name: "a first page with more behind it", query: "?limit=1", posts: []models.Post{second}, hasMore: true},
		{name: "the last page", query: "?limit=1&offset=1", posts: []models.Post{first}},
		{name: "one category", query: "?category=" + strconv.FormatInt(action, 10), posts: []models.Post{first}},
		{name: "the viewer's posts", query: "?filter=mine", posts: []models.Post{second}},
		{name: "the posts the viewer liked", query: "?filter=liked", posts: []models.Post{first}},
		// Each alone keeps one post, and not the same one.
		{name: "a category and a filter together", query: "?category=" + strconv.FormatInt(action, 10) + "&filter=mine", posts: []models.Post{}},
		// An empty list, not nil, so that it is [] in JSON.
		{name: "no matching post", query: "?category=999", posts: []models.Post{}},
	}
	for _, tt := range pages {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := get(t, tt.query)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
			}
			got := testutil.DecodeBody[struct {
				Posts   []models.Post `json:"posts"`
				HasMore bool          `json:"hasMore"`
			}](t, rec)
			if !reflect.DeepEqual(got.Posts, tt.posts) {
				t.Errorf("posts = %#v, want %#v", got.Posts, tt.posts)
			}
			if got.HasMore != tt.hasMore {
				t.Errorf("hasMore = %t, want %t", got.HasMore, tt.hasMore)
			}
		})
	}

	for _, query := range []string{"?limit=0", "?category=action"} {
		t.Run("refuses "+query, func(t *testing.T) {
			t.Parallel()

			testutil.AssertError(t, get(t, query), http.StatusBadRequest, httpx.CodeBadRequest)
		})
	}

	// A pair that cannot be decoded must not be dropped, leaving the feed to
	// answer as if it had never been sent.
	for _, query := range []string{"?filter=%ZZ", "?limit=%ZZ", "?category=%ZZ", "?filter=ZZ;"} {
		t.Run("refuses the malformed "+query, func(t *testing.T) {
			t.Parallel()

			rec := get(t, query)
			body := rec.Body.String()

			testutil.AssertError(t, rec, http.StatusBadRequest, httpx.CodeBadRequest)
			if strings.Contains(body, "ZZ") {
				t.Errorf("body = %s, want the input not repeated", body)
			}
		})
	}
}

func TestGetPostHandler(t *testing.T) {
	t.Parallel()

	db := newPostTestDB(t)
	alice := testutil.CreateUser(t, db, "alice").ID
	bob := testutil.CreateUser(t, db, "bob").ID
	action := insertPostTestCategory(t, db, "Action", "genre")
	postID := insertPostFixture(t, db, alice, "First", "Hello", action)
	if _, err := CreateComment(db, postID, alice, "a comment"); err != nil {
		t.Fatalf("create comment: %v", err)
	}
	if err := UpsertReaction(db, models.TargetPost, postID, bob, models.Like); err != nil {
		t.Fatalf("like the post: %v", err)
	}
	// Bob reads, so the post's author and its viewer differ.
	cookie := testutil.LoginAs(t, db, bob)
	handler := newContentHandler(db)

	get := func(t *testing.T, id string) *httptest.ResponseRecorder {
		t.Helper()

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodGet, "/api/posts/"+id, nil, cookie))
		return rec
	}

	t.Run("a stored post with everything a page shows", func(t *testing.T) {
		t.Parallel()

		rec := get(t, strconv.FormatInt(postID, 10))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		want := models.Post{
			ID:           postID,
			UserID:       alice,
			Author:       "alice",
			Title:        "First",
			Body:         "Hello",
			CreatedAt:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			Categories:   []models.Category{{ID: action, Name: "Action", Kind: "genre"}},
			Likes:        1,
			CommentCount: 1,
			MyReaction:   models.Like,
		}
		if got := testutil.DecodeBody[models.Post](t, rec); !reflect.DeepEqual(got, want) {
			t.Errorf("post = %#v, want %#v", got, want)
		}
	})

	refused := []struct {
		name   string
		id     string
		status int
		code   httpx.ErrorCode
	}{
		{name: "an id with no post", id: "999", status: http.StatusNotFound, code: httpx.CodeNotFound},
		{name: "a negative id", id: "-1", status: http.StatusNotFound, code: httpx.CodeNotFound},
		{name: "an id that is not a number", id: "abc", status: http.StatusBadRequest, code: httpx.CodeBadRequest},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			testutil.AssertError(t, get(t, tt.id), tt.status, tt.code)
		})
	}
}

func TestPostReadHandlersHideADatabaseError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		path     string
		sabotage string // SQL that makes one step of the read fail
		stored   bool   // whether a post exists, with id 1
	}{
		// Without the posts table the read fails before it could find a post, so
		// those two cases need none stored.
		{name: "reading one post fails", path: "/api/posts/1", sabotage: "DROP TABLE posts"},
		{name: "listing posts fails", path: "/api/posts", sabotage: "DROP TABLE posts"},
		{name: "reading the categories fails", path: "/api/posts/1", sabotage: "DROP TABLE post_categories", stored: true},
		{
			name: "counting the reactions fails",
			path: "/api/posts/1",
			// Another user's reaction whose value overflows when worked out. The
			// counts filter on every value; the viewer's own read skips the row.
			sabotage: `DROP TABLE reactions;
				CREATE TABLE spoiled (v INTEGER);
				INSERT INTO spoiled VALUES (-9223372036854775808);
				CREATE VIEW reactions AS
				SELECT 99 AS user_id, 1 AS target_id, 'post' AS target_type, abs(v) AS value FROM spoiled`,
			stored: true,
		},
		{
			name: "reading the viewer's reaction fails",
			path: "/api/posts/1",
			// A value that is not a number: the counts skip it, so only the read
			// of the viewer's own reaction fails.
			sabotage: `PRAGMA ignore_check_constraints = ON;
				INSERT INTO reactions (user_id, target_id, target_type, value, created_at)
				VALUES (1, 1, 'post', 'x', '2026-01-01T00:00:00Z')`,
			stored: true,
		},
		{name: "counting the comments fails", path: "/api/posts/1", sabotage: "DROP TABLE comments", stored: true},
		{name: "filling in a page fails", path: "/api/posts", sabotage: "DROP TABLE reactions", stored: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newPostTestDB(t)
			userID := testutil.CreateUser(t, db, "alice").ID
			cookie := testutil.LoginAs(t, db, userID)
			if tt.stored {
				insertPostFixture(t, db, userID, "First", "Hello")
			}
			if _, err := db.Exec(tt.sabotage); err != nil {
				t.Fatalf("break the database: %v", err)
			}

			rec := httptest.NewRecorder()
			req := testutil.NewJSONRequest(t, http.MethodGet, tt.path, nil, cookie)
			newContentHandler(db).ServeHTTP(rec, req)

			testutil.AssertError(t, rec, http.StatusInternalServerError, httpx.CodeInternal)
			const generic = `"message":"internal server error"`
			if body := rec.Body.String(); !strings.Contains(body, generic) {
				t.Errorf("body = %s, want only the generic message", body)
			}
		})
	}
}

func TestListCategoriesHandlerHidesADatabaseError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	cookie := testutil.LoginAs(t, db, testutil.CreateUser(t, db, "alice").ID)
	// Only the handler's table goes: closing the database would make the session
	// lookup answer the 500, before the handler runs.
	if _, err := db.Exec("DROP TABLE categories"); err != nil {
		t.Fatalf("drop the categories table: %v", err)
	}

	rec := httptest.NewRecorder()
	req := testutil.NewJSONRequest(t, http.MethodGet, "/api/categories", nil, cookie)
	newContentHandler(db).ServeHTTP(rec, req)

	testutil.AssertError(t, rec, http.StatusInternalServerError, httpx.CodeInternal)
	if body := rec.Body.String(); strings.Contains(body, "no such table") {
		t.Errorf("body = %s, want no database error in it", body)
	}
}

func TestListCategoriesHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		stored []models.Category // the ids are those a fresh table gives
		want   []models.Category
	}{
		{
			name: "every stored category",
			stored: []models.Category{
				{Name: "Action", Kind: "genre"},
				{Name: "News", Kind: "discussion"},
			},
			want: []models.Category{
				{ID: 1, Name: "Action", Kind: "genre"},
				{ID: 2, Name: "News", Kind: "discussion"},
			},
		},
		{name: "no categories as an empty list", want: []models.Category{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newPostTestDB(t)
			for _, category := range tt.stored {
				insertPostTestCategory(t, db, category.Name, category.Kind)
			}
			cookie := testutil.LoginAs(t, db, testutil.CreateUser(t, db, "alice").ID)

			rec := httptest.NewRecorder()
			req := testutil.NewJSONRequest(t, http.MethodGet, "/api/categories", nil, cookie)
			newContentHandler(db).ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
			}
			got := testutil.DecodeBody[struct {
				Categories []models.Category `json:"categories"`
			}](t, rec).Categories
			// The list has no promised order.
			slices.SortFunc(got, func(a, b models.Category) int { return cmp.Compare(a.ID, b.ID) })
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("categories = %#v, want %#v", got, tt.want)
			}
		})
	}
}
