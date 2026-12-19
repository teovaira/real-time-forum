package content

import (
	"database/sql"
	"strings"
	"testing"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func insertCommentTestPost(t *testing.T, db *sql.DB, userID int64) int64 {
	t.Helper()

	result, err := db.Exec(
		`INSERT INTO posts (user_id, title, body, created_at)
		 VALUES (?, ?, ?, ?)`,
		userID, "Title", "Body", "2026-01-01T00:00:00Z",
	)
	if err != nil {
		t.Fatalf("insert test post: %v", err)
	}

	postID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get test post ID: %v", err)
	}

	return postID
}

func insertCommentTestRow(
	t *testing.T,
	db *sql.DB,
	postID, userID int64,
	body, createdAt string,
) int64 {
	t.Helper()

	result, err := db.Exec(
		`INSERT INTO comments (post_id, user_id, body, created_at)
		 VALUES (?, ?, ?, ?)`,
		postID, userID, body, createdAt,
	)
	if err != nil {
		t.Fatalf("insert test comment: %v", err)
	}

	commentID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get test comment ID: %v", err)
	}

	return commentID
}

func TestCreateComment(t *testing.T) {
	t.Parallel()

	t.Run("successfully creates a comment", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		userID := testutil.CreateUser(t, db, "marios").ID
		postID := insertCommentTestPost(t, db, userID)

		commentID, err := CreateComment(
			db, postID, userID, "  My first comment  ",
		)
		if err != nil {
			t.Fatalf("CreateComment() unexpected error = %v", err)
		}

		if commentID <= 0 {
			t.Errorf("comment ID = %d, want positive ID", commentID)
		}

		var dbPostID, dbUserID int64
		var body, createdAt string

		err = db.QueryRow(
			`SELECT post_id, user_id, body, created_at
			 FROM comments WHERE id = ?`,
			commentID,
		).Scan(&dbPostID, &dbUserID, &body, &createdAt)
		if err != nil {
			t.Fatalf("query created comment: %v", err)
		}

		if dbPostID != postID {
			t.Errorf("post_id = %d, want %d", dbPostID, postID)
		}
		if dbUserID != userID {
			t.Errorf("user_id = %d, want %d", dbUserID, userID)
		}
		if body != "My first comment" {
			t.Errorf("body = %q, want %q", body, "My first comment")
		}
		if _, err := clock.Parse(createdAt); err != nil {
			t.Errorf("invalid created_at: %v", err)
		}
	})

	t.Run("rejects empty or whitespace-only body", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		userID := testutil.CreateUser(t, db, "marios").ID
		postID := insertCommentTestPost(t, db, userID)

		for _, body := range []string{"", "   "} {
			_, err := CreateComment(db, postID, userID, body)
			if err == nil || !strings.Contains(err.Error(), "comment body") {
				t.Errorf("expected validation error for %q, got %v", body, err)
			}
		}
	})

	t.Run("enforces foreign key for post_id", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		userID := testutil.CreateUser(t, db, "marios").ID

		_, err := CreateComment(db, 999_999, userID, "Valid comment")
		if err == nil {
			t.Fatal("expected error for non-existent post_id")
		}

		if !strings.Contains(strings.ToLower(err.Error()), "foreign key") {
			t.Errorf("expected foreign key error, got %v", err)
		}
	})

	t.Run("enforces foreign key for user_id", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		userID := testutil.CreateUser(t, db, "marios").ID
		postID := insertCommentTestPost(t, db, userID)

		_, err := CreateComment(db, postID, 999_999, "Valid comment")
		if err == nil {
			t.Fatal("expected error for non-existent user_id")
		}

		if !strings.Contains(strings.ToLower(err.Error()), "foreign key") {
			t.Errorf("expected foreign key error, got %v", err)
		}
	})
}

func TestListComments(t *testing.T) {
	t.Parallel()

	t.Run("returns empty non-nil slice when there are no comments", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		userID := testutil.CreateUser(t, db, "alice").ID
		postID := insertCommentTestPost(t, db, userID)

		comments, err := ListComments(db, postID)
		if err != nil {
			t.Fatalf("ListComments() error = %v", err)
		}

		if comments == nil || len(comments) != 0 {
			t.Errorf("expected empty non-nil slice, got %v", comments)
		}
	})

	t.Run("returns comments sorted by creation time and ID", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		userID1 := testutil.CreateUser(t, db, "user1").ID
		userID2 := testutil.CreateUser(t, db, "user2").ID
		postID := insertCommentTestPost(t, db, userID1)

		laterID := insertCommentTestRow(
			t, db, postID, userID2,
			"Later comment", "2026-01-01T10:05:00Z",
		)

		firstID := insertCommentTestRow(
			t, db, postID, userID1,
			"First comment", "2026-01-01T10:00:00Z",
		)

		secondID := insertCommentTestRow(
			t, db, postID, userID2,
			"Second comment", "2026-01-01T10:00:00Z",
		)

		comments, err := ListComments(db, postID)
		if err != nil {
			t.Fatalf("ListComments() error = %v", err)
		}

		if len(comments) != 3 {
			t.Fatalf("returned %d comments, want 3", len(comments))
		}

		wantIDs := []int64{firstID, secondID, laterID}
		wantAuthors := []string{"user1", "user2", "user2"}

		for i, comment := range comments {
			if comment.ID != wantIDs[i] {
				t.Errorf("comment %d ID = %d, want %d",
					i, comment.ID, wantIDs[i])
			}

			if comment.Author != wantAuthors[i] {
				t.Errorf("comment %d author = %q, want %q",
					i, comment.Author, wantAuthors[i])
			}
		}
	})

	t.Run("excludes comments belonging to other posts", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		userID := testutil.CreateUser(t, db, "alice").ID

		postID := insertCommentTestPost(t, db, userID)
		otherPostID := insertCommentTestPost(t, db, userID)

		commentID := insertCommentTestRow(
			t, db, postID, userID,
			"Expected comment", "2026-01-01T10:00:00Z",
		)

		insertCommentTestRow(
			t, db, otherPostID, userID,
			"Other comment", "2026-01-01T10:01:00Z",
		)

		comments, err := ListComments(db, postID)
		if err != nil {
			t.Fatalf("ListComments() error = %v", err)
		}

		if len(comments) != 1 {
			t.Fatalf("returned %d comments, want 1", len(comments))
		}

		if comments[0].ID != commentID {
			t.Errorf("comment ID = %d, want %d", comments[0].ID, commentID)
		}
	})

	t.Run("does not populate reaction fields", func(t *testing.T) {
		db := testutil.NewTestDB(t)
		userID1 := testutil.CreateUser(t, db, "user1").ID
		userID2 := testutil.CreateUser(t, db, "user2").ID
		postID := insertCommentTestPost(t, db, userID1)

		commentID1 := insertCommentTestRow(
			t, db, postID, userID1,
			"First comment", "2026-01-01T10:00:00Z",
		)

		commentID2 := insertCommentTestRow(
			t, db, postID, userID2,
			"Second comment", "2026-01-01T10:01:00Z",
		)

		_, err := db.Exec(
			`INSERT INTO reactions
			 (user_id, target_id, target_type, value, created_at)
			 VALUES (?, ?, ?, ?, ?)`,
			userID1, commentID1, models.TargetComment,
			models.Like, "2026-01-01T10:02:00Z",
		)
		if err != nil {
			t.Fatalf("insert like reaction: %v", err)
		}

		_, err = db.Exec(
			`INSERT INTO reactions
			 (user_id, target_id, target_type, value, created_at)
			 VALUES (?, ?, ?, ?, ?)`,
			userID2, commentID2, models.TargetComment,
			models.Dislike, "2026-01-01T10:02:00Z",
		)
		if err != nil {
			t.Fatalf("insert dislike reaction: %v", err)
		}

		comments, err := ListComments(db, postID)
		if err != nil {
			t.Fatalf("ListComments() error = %v", err)
		}

		if len(comments) != 2 {
			t.Fatalf("returned %d comments, want 2", len(comments))
		}

		for _, comment := range comments {
			if comment.Likes != 0 ||
				comment.Dislikes != 0 ||
				comment.MyReaction != models.NoReaction {
				t.Errorf("reaction fields unexpectedly populated: %+v", comment)
			}
		}
	})
}
