package content

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"real-time-forum/internal/testutil"
)

func newPostTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db := testutil.NewTestDB(t)
	if _, err := db.Exec("DELETE FROM categories"); err != nil {
		t.Fatalf("clear seeded categories: %v", err)
	}
	return db
}

func insertPostTestCategory(t *testing.T, db *sql.DB, name, kind string) int64 {
	t.Helper()
	result, err := db.Exec("INSERT INTO categories (name, kind) VALUES (?, ?)", name, kind)
	if err != nil {
		t.Fatalf("insert category %q: %v", name, err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get category ID: %v", err)
	}
	return id
}

func insertPostFixture(t *testing.T, db *sql.DB, userID int64, title, body string, categoryIDs ...int64) int64 {
	t.Helper()
	result, err := db.Exec("INSERT INTO posts (user_id, title, body, created_at) VALUES (?, ?, ?, ?)", userID, title, body, "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("insert post: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get post ID: %v", err)
	}
	for _, categoryID := range categoryIDs {
		if _, err := db.Exec("INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)", id, categoryID); err != nil {
			t.Fatalf("insert post category: %v", err)
		}
	}
	return id
}

func TestCreatePost(t *testing.T) {
	t.Parallel()
	t.Run("successfully creates a post with category", func(t *testing.T) {
		db := newPostTestDB(t)
		userID := testutil.CreateUser(t, db, "marios").ID
		categoryID := insertPostTestCategory(t, db, "General", "discussion")

		postID, err := CreatePost(db, userID, "My first post", "This is the body", []int64{categoryID})
		if err != nil {
			t.Fatalf("CreatePost() unexpected error = %v", err)
		}

		if postID <= 0 {
			t.Errorf("CreatePost() returned post ID %d, want a positive ID", postID)
		}

		var title, body, createdAt string
		var dbUserID int64
		err = db.QueryRow("SELECT user_id, title, body, created_at FROM posts WHERE id = ?", postID).
			Scan(&dbUserID, &title, &body, &createdAt)
		if err != nil {
			t.Fatalf("failed to query created post: %v", err)
		}

		if dbUserID != userID {
			t.Errorf("post user_id = %d, want %d", dbUserID, userID)
		}
		if title != "My first post" {
			t.Errorf("post title = %q, want %q", title, "My first post")
		}
		if body != "This is the body" {
			t.Errorf("post body = %q, want %q", body, "This is the body")
		}
		if createdAt == "" {
			t.Error("post created_at is empty")
		}

		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM post_categories WHERE post_id = ? AND category_id = ?", postID, categoryID).
			Scan(&count)
		if err != nil {
			t.Fatalf("failed to query post category mapping: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 mapping in post_categories, got %d", count)
		}
	})

	t.Run("rejects empty or whitespace-only title", func(t *testing.T) {
		db := newPostTestDB(t)
		userID := testutil.CreateUser(t, db, "marios").ID
		categoryID := insertPostTestCategory(t, db, "General", "discussion")

		_, err := CreatePost(db, userID, "   ", "Valid body", []int64{categoryID})
		if err == nil {
			t.Fatal("CreatePost() expected error for empty title, got nil")
		}
	})

	t.Run("rejects empty or whitespace-only body", func(t *testing.T) {
		db := newPostTestDB(t)
		userID := testutil.CreateUser(t, db, "marios").ID
		categoryID := insertPostTestCategory(t, db, "General", "discussion")

		_, err := CreatePost(db, userID, "Valid Title", "", []int64{categoryID})
		if err == nil {
			t.Fatal("CreatePost() expected error for empty body, got nil")
		}
	})

	t.Run("rejects empty categories list", func(t *testing.T) {
		db := newPostTestDB(t)
		userID := testutil.CreateUser(t, db, "marios").ID

		_, err := CreatePost(db, userID, "Valid Title", "Valid body", []int64{})
		if err == nil {
			t.Fatal("CreatePost() expected error for empty categories list, got nil")
		}
	})

	t.Run("enforces foreign key for user_id", func(t *testing.T) {
		db := newPostTestDB(t)
		categoryID := insertPostTestCategory(t, db, "General", "discussion")

		_, err := CreatePost(db, 999_999, "Valid Title", "Valid body", []int64{categoryID})
		if err == nil {
			t.Fatal("CreatePost() expected error for non-existent user_id, got nil")
		}
		if !strings.Contains(err.Error(), "FOREIGN KEY") && !strings.Contains(err.Error(), "foreign key") {
			t.Errorf("CreatePost() expected foreign key error, got: %v", err)
		}
	})

	t.Run("enforces foreign key for category_id", func(t *testing.T) {
		db := newPostTestDB(t)
		userID := testutil.CreateUser(t, db, "marios").ID

		_, err := CreatePost(db, userID, "Valid Title", "Valid body", []int64{999_999})
		if err == nil {
			t.Fatal("CreatePost() expected error for non-existent category_id, got nil")
		}
		if !strings.Contains(err.Error(), "FOREIGN KEY") && !strings.Contains(err.Error(), "foreign key") {
			t.Errorf("CreatePost() expected foreign key error, got: %v", err)
		}
	})
}

func TestGetPost(t *testing.T) {
	t.Parallel()
	t.Run("successfully retrieves an existing post with categories", func(t *testing.T) {
		db := newPostTestDB(t)
		userID := testutil.CreateUser(t, db, "marios").ID
		categoryID1 := insertPostTestCategory(t, db, "Action", "genre")
		categoryID2 := insertPostTestCategory(t, db, "School", "theme")

		postID := insertPostFixture(t, db, userID, "Title", "Body", categoryID1, categoryID2)

		post, err := GetPost(db, postID)
		if err != nil {
			t.Fatalf("GetPost() unexpected error = %v", err)
		}

		if post.ID != postID {
			t.Errorf("post.ID = %d, want %d", post.ID, postID)
		}
		if post.UserID != userID {
			t.Errorf("post.UserID = %d, want %d", post.UserID, userID)
		}
		if post.Author != "marios" {
			t.Errorf("post.Author = %q, want %q", post.Author, "marios")
		}
		if post.Title != "Title" {
			t.Errorf("post.Title = %q, want %q", post.Title, "Title")
		}
		if post.Body != "Body" {
			t.Errorf("post.Body = %q, want %q", post.Body, "Body")
		}

		if len(post.Categories) != 0 {
			t.Errorf("expected 0 categories populated by default, got %d", len(post.Categories))
		}

		_, err = db.Exec(
			`INSERT INTO reactions (user_id, target_id, target_type, value, created_at)
			 VALUES (?, ?, ?, ?, ?)`,
			userID, postID, "post", 1, "2026-01-01T00:00:00Z",
		)
		if err != nil {
			t.Fatalf("failed to insert like reaction: %v", err)
		}

		otherUserID := testutil.CreateUser(t, db, "otheruser").ID
		_, err = db.Exec(
			`INSERT INTO reactions (user_id, target_id, target_type, value, created_at)
			 VALUES (?, ?, ?, ?, ?)`,
			otherUserID, postID, "post", -1, "2026-01-01T00:00:00Z",
		)
		if err != nil {
			t.Fatalf("failed to insert dislike reaction: %v", err)
		}

		postWithReactions, err := GetPost(db, postID)
		if err != nil {
			t.Fatalf("GetPost() with reactions unexpected error = %v", err)
		}

		if postWithReactions.Likes != 0 || postWithReactions.Dislikes != 0 {
			t.Errorf("expected 0 likes/dislikes by default, got Likes=%d, Dislikes=%d", postWithReactions.Likes, postWithReactions.Dislikes)
		}

	})

	t.Run("returns ErrNoRows for non-existent post", func(t *testing.T) {
		db := newPostTestDB(t)
		_, err := GetPost(db, 999_999)
		if !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("GetPost() error = %v, want sql.ErrNoRows", err)
		}
	})
}

func TestListPosts(t *testing.T) {
	t.Parallel()
	db := newPostTestDB(t)
	userID1 := testutil.CreateUser(t, db, "user1").ID
	userID2 := testutil.CreateUser(t, db, "user2").ID

	categoryID1 := insertPostTestCategory(t, db, "Action", "genre")
	categoryID2 := insertPostTestCategory(t, db, "Romance", "genre")

	postID1 := insertPostFixture(t, db, userID1, "Post 1", "Body 1", categoryID1)

	postID2 := insertPostFixture(t, db, userID2, "Post 2", "Body 2", categoryID2)

	postID3 := insertPostFixture(t, db, userID1, "Post 3", "Body 3", categoryID1, categoryID2)

	t.Run("lists all posts sorted by creation desc", func(t *testing.T) {
		posts, hasMore, err := ListPosts(db, PostFilter{Limit: 20})
		if err != nil {
			t.Fatalf("ListPosts() error = %v", err)
		}
		if hasMore {
			t.Error("hasMore = true, want false")
		}

		if len(posts) != 3 {
			t.Fatalf("ListPosts() returned %d posts, want 3", len(posts))
		}

		if posts[0].ID != postID3 || posts[1].ID != postID2 || posts[2].ID != postID1 {
			t.Errorf("ListPosts() order = [%d, %d, %d], want [%d, %d, %d]",
				posts[0].ID, posts[1].ID, posts[2].ID, postID3, postID2, postID1)
		}
	})

	t.Run("filters by category", func(t *testing.T) {
		posts, hasMore, err := ListPosts(db, PostFilter{Limit: 20, CategoryID: &categoryID1})
		if err != nil {
			t.Fatalf("ListPosts() error = %v", err)
		}
		if hasMore {
			t.Error("hasMore = true, want false")
		}

		if len(posts) != 2 {
			t.Fatalf("ListPosts() filtered by category returned %d posts, want 2", len(posts))
		}

		if posts[0].ID != postID3 || posts[1].ID != postID1 {
			t.Errorf("ListPosts() by category = [%d, %d], want [%d, %d]",
				posts[0].ID, posts[1].ID, postID3, postID1)
		}
	})

	t.Run("filters by author", func(t *testing.T) {
		posts, hasMore, err := ListPosts(db, PostFilter{Limit: 20, CreatedByUserID: &userID1})
		if err != nil {
			t.Fatalf("ListPosts() error = %v", err)
		}
		if hasMore {
			t.Error("hasMore = true, want false")
		}

		if len(posts) != 2 {
			t.Fatalf("ListPosts() filtered by author returned %d posts, want 2", len(posts))
		}

		if posts[0].ID != postID3 || posts[1].ID != postID1 {
			t.Errorf("ListPosts() by author = [%d, %d], want [%d, %d]",
				posts[0].ID, posts[1].ID, postID3, postID1)
		}
	})

	t.Run("filters by liked posts (when none are liked)", func(t *testing.T) {
		posts, hasMore, err := ListPosts(db, PostFilter{Limit: 20, LikedByUserID: &userID1})
		if err != nil {
			t.Fatalf("ListPosts() error = %v", err)
		}
		if hasMore {
			t.Error("hasMore = true, want false")
		}

		if len(posts) != 0 {
			t.Errorf("ListPosts() filtered by liked returned %d posts, want 0", len(posts))
		}
	})

	t.Run("filters by liked posts (when some are liked)", func(t *testing.T) {
		_, err := db.Exec(
			`INSERT INTO reactions (user_id, target_id, target_type, value, created_at)
			 VALUES (?, ?, ?, ?, ?)`,
			userID1, postID2, "post", 1, "2026-01-01T00:00:00Z",
		)
		if err != nil {
			t.Fatalf("failed to insert like reaction: %v", err)
		}

		posts, hasMore, err := ListPosts(db, PostFilter{Limit: 20, LikedByUserID: &userID1})
		if err != nil {
			t.Fatalf("ListPosts() error = %v", err)
		}
		if hasMore {
			t.Error("hasMore = true, want false")
		}

		if len(posts) != 1 {
			t.Fatalf("ListPosts() filtered by liked returned %d posts, want 1", len(posts))
		}

		if posts[0].ID != postID2 {
			t.Errorf("posts[0].ID = %d, want %d", posts[0].ID, postID2)
		}

	})
}

func TestCreatePostDeduplicatesCategories(t *testing.T) {
	t.Parallel()
	db := newPostTestDB(t)
	userID := testutil.CreateUser(t, db, "alice").ID
	a := insertPostTestCategory(t, db, "Action", "genre")
	b := insertPostTestCategory(t, db, "Fantasy", "genre")
	id, err := CreatePost(db, userID, "Title", "Body", []int64{a, b, a, b})
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM post_categories WHERE post_id = ?", id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("category mappings = %d, want 2", count)
	}
	for _, categoryID := range []int64{a, b} {
		if err := db.QueryRow("SELECT COUNT(*) FROM post_categories WHERE post_id = ? AND category_id = ?", id, categoryID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("category %d mappings = %d, want 1", categoryID, count)
		}
	}
}

func TestCreatePostRollsBackOnInvalidCategory(t *testing.T) {
	t.Parallel()
	db := newPostTestDB(t)
	userID := testutil.CreateUser(t, db, "alice").ID
	categoryID := insertPostTestCategory(t, db, "Action", "genre")
	if _, err := CreatePost(db, userID, "Title", "Body", []int64{categoryID, 999999}); err == nil {
		t.Fatal("expected invalid category error")
	}
	for _, table := range []string{"posts", "post_categories"} {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Errorf("%s contains %d rows after rollback, want 0", table, count)
		}
	}
}

func TestListPostsPagination(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		total, offset, want int
		more                bool
	}{
		{0, 0, 0, false}, {7, 0, 7, false}, {10, 0, 10, false}, {11, 0, 10, true}, {20, 0, 10, true}, {20, 10, 10, false}, {21, 10, 10, true}, {21, 20, 1, false}, {21, 21, 0, false}, {21, 30, 0, false},
	} {
		t.Run(fmt.Sprintf("total_%d_offset_%d", tc.total, tc.offset), func(t *testing.T) {
			db := newPostTestDB(t)
			userID := testutil.CreateUser(t, db, "alice").ID
			ids := make([]int64, 0, tc.total)
			for i := 0; i < tc.total; i++ {
				ids = append(ids, insertPostFixture(t, db, userID, fmt.Sprintf("Post %d", i), "Body"))
			}
			posts, more, err := ListPosts(db, PostFilter{Limit: 10, Offset: tc.offset})
			if err != nil {
				t.Fatal(err)
			}
			if len(posts) != tc.want {
				t.Fatalf("got %d posts, want %d", len(posts), tc.want)
			}
			if more != tc.more {
				t.Errorf("hasMore = %v, want %v", more, tc.more)
			}
			if posts == nil {
				t.Error("expected non-nil posts slice")
			}
			for i, p := range posts {
				if want := ids[tc.total-1-tc.offset-i]; p.ID != want {
					t.Errorf("post %d = %d, want %d", i, p.ID, want)
				}
			}
		})
	}
}

func TestListPostsPaginationAfterFiltering(t *testing.T) {
	t.Parallel()
	db := newPostTestDB(t)
	alice := testutil.CreateUser(t, db, "alice").ID
	bob := testutil.CreateUser(t, db, "bob").ID
	first := insertPostFixture(t, db, alice, "First", "Body")
	insertPostFixture(t, db, bob, "Other", "Body")
	second := insertPostFixture(t, db, alice, "Second", "Body")
	insertPostFixture(t, db, bob, "Other again", "Body")
	for _, tc := range []struct {
		offset int
		id     int64
		more   bool
	}{{0, second, true}, {1, first, false}} {
		posts, more, err := ListPosts(db, PostFilter{CreatedByUserID: &alice, Limit: 1, Offset: tc.offset})
		if err != nil {
			t.Fatal(err)
		}
		if len(posts) != 1 {
			t.Fatalf("offset %d: got %d posts, want 1", tc.offset, len(posts))
		}
		if posts[0].ID != tc.id || more != tc.more {
			t.Errorf("offset %d: got ID %d, hasMore %v; want %d, %v", tc.offset, posts[0].ID, more, tc.id, tc.more)
		}
	}
}

func TestCountComments(t *testing.T) {
	t.Parallel()
	db := newPostTestDB(t)
	userID := testutil.CreateUser(t, db, "alice").ID
	a := insertPostFixture(t, db, userID, "A", "Body")
	b := insertPostFixture(t, db, userID, "B", "Body")
	c := insertPostFixture(t, db, userID, "C", "Body")
	other := insertPostFixture(t, db, userID, "Other", "Body")
	for _, id := range []int64{a, a, a, b, other, other} {
		if _, err := db.Exec("INSERT INTO comments (post_id,user_id,body,created_at) VALUES (?,?,?,?)", id, userID, "Comment", "2026-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("counts only requested posts", func(t *testing.T) {
		got, err := CountComments(db, []int64{a, b, c, a})
		if err != nil {
			t.Fatal(err)
		}
		for id, want := range map[int64]int{a: 3, b: 1, c: 0} {
			if got[id] != want {
				t.Errorf("post %d count = %d, want %d", id, got[id], want)
			}
		}
		if _, ok := got[other]; ok {
			t.Error("unrequested post included")
		}
	})
	t.Run("empty input", func(t *testing.T) {
		got, err := CountComments(db, []int64{})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Errorf("got %v, want empty map", got)
		}
	})
	t.Run("no matching comments", func(t *testing.T) {
		got, err := CountComments(db, []int64{c})
		if err != nil {
			t.Fatal(err)
		}
		if got[c] != 0 {
			t.Errorf("count = %d, want 0", got[c])
		}
	})
}

func TestCountCommentsQueryError(t *testing.T) {
	t.Parallel()
	db := newPostTestDB(t)
	if _, err := db.Exec("DROP TABLE comments"); err != nil {
		t.Fatal(err)
	}
	if _, err := CountComments(db, []int64{1}); err == nil {
		t.Fatal("expected query error")
	}
}
func TestListPostsRejectsInvalidPagination(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)

	var categoryID int64
	err := db.QueryRow(
		"SELECT id FROM categories WHERE name = ?",
		"General",
	).Scan(&categoryID)
	if err != nil {
		t.Fatalf("get category ID: %v", err)
	}

	tests := []struct {
		name   string
		filter PostFilter
	}{
		{
			name:   "limit minus two",
			filter: PostFilter{Limit: -2},
		},
		{
			name:   "limit minus one",
			filter: PostFilter{Limit: -1},
		},
		{
			name:   "zero limit",
			filter: PostFilter{Limit: 0},
		},
		{
			name:   "negative offset",
			filter: PostFilter{Limit: 10, Offset: -1},
		},
		{
			name: "invalid limit with empty category",
			filter: PostFilter{
				CategoryID: &categoryID,
				Limit:      0,
			},
		},
		{
			name: "invalid offset with empty category",
			filter: PostFilter{
				CategoryID: &categoryID,
				Limit:      10,
				Offset:     -1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("ListPosts() panicked: %v", r)
				}
			}()

			_, _, err := ListPosts(db, tt.filter)
			if err == nil {
				t.Error("ListPosts() expected pagination error, got nil")
			}
		})
	}
}
func TestListPostsOrdersByCreationTime(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	userID := testutil.CreateUser(t, db, "alice").ID

	timestamps := []string{
		"2026-01-01T10:00:00Z",
		"2026-01-01T11:00:00Z",
		"2026-01-01T09:00:00Z",
	}

	var ids []int64

	for _, createdAt := range timestamps {
		result, err := db.Exec(
			`INSERT INTO posts (user_id, title, body, created_at)
			 VALUES (?, ?, ?, ?)`,
			userID, "Title", "Body", createdAt,
		)
		if err != nil {
			t.Fatalf("insert post: %v", err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("get post ID: %v", err)
		}

		ids = append(ids, id)
	}

	posts, _, err := ListPosts(db, PostFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListPosts() error = %v", err)
	}

	if len(posts) != 3 {
		t.Fatalf("returned %d posts, want 3", len(posts))
	}

	wantIDs := []int64{ids[1], ids[0], ids[2]}

	for i, post := range posts {
		if post.ID != wantIDs[i] {
			t.Errorf("post %d ID = %d, want %d", i, post.ID, wantIDs[i])
		}
	}
}
