package content

import (
	"database/sql"
	"errors"
	"sort"
	"testing"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func newReactionTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db := testutil.NewTestDB(t)
	author := testutil.CreateUser(t, db, "fixtureauthor").ID
	// Posts and comments share these IDs so that queries using the wrong
	// target type can be detected by the tests.
	for _, id := range []int64{10, 20, 30, 40, 50} {
		if _, err := db.Exec("INSERT INTO posts (id,user_id,title,body,created_at) VALUES (?,?,?,?,?)", id, author, "Title", "Body", "2026-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("INSERT INTO comments (id,post_id,user_id,body,created_at) VALUES (?,?,?,?,?)", id, id, author, "Comment", "2026-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func insertTestReaction(
	t *testing.T,
	db *sql.DB,
	userID int64,
	targetID int64,
	target models.ReactionTarget,
	value models.ReactionValue,
) int64 {
	t.Helper()

	result, err := db.Exec(
		`INSERT INTO reactions (
                        user_id,
                        target_id,
                        target_type,
                        value,
                        created_at
                ) VALUES (?, ?, ?, ?, ?)`,
		userID,
		targetID,
		target,
		value,
		"2026-01-01T00:00:00Z",
	)
	if err != nil {
		t.Fatalf("insert test reaction: %v", err)
	}

	reactionID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get reaction ID: %v", err)
	}

	return reactionID
}

func reactionRow(
	t *testing.T,
	db *sql.DB,
	userID int64,
	targetID int64,
	target models.ReactionTarget,
) (int64, models.ReactionValue, string, bool) {
	t.Helper()

	var reactionID int64
	var value models.ReactionValue
	var createdAt string

	err := db.QueryRow(
		`SELECT id, value, created_at
                FROM reactions
                WHERE user_id = ?
                  AND target_id = ?
                  AND target_type = ?`,
		userID,
		targetID,
		target,
	).Scan(&reactionID, &value, &createdAt)

	if err == sql.ErrNoRows {
		return 0, 0, "", false
	}

	if err != nil {
		t.Fatalf("query reaction row: %v", err)
	}

	return reactionID, value, createdAt, true
}

func reactionCount(t *testing.T, db *sql.DB) int {
	t.Helper()

	var count int

	if err := db.QueryRow(`SELECT COUNT(*) FROM reactions`).Scan(&count); err != nil {
		t.Fatalf("count reactions: %v", err)
	}

	return count
}

func TestUpsertReactionInsertsLike(t *testing.T) {
	db := newReactionTestDB(t)
	userID := testutil.CreateUser(t, db, "reactor1").ID

	err := UpsertReaction(
		db,
		models.TargetPost,
		10,
		userID,
		models.Like,
	)
	if err != nil {
		t.Fatalf("UpsertReaction() error = %v, want nil", err)
	}

	_, value, createdAt, exists := reactionRow(
		t,
		db,
		userID,
		10,
		models.TargetPost,
	)

	if !exists {
		t.Fatal("reaction does not exist after inserting a like")
	}

	if value != models.Like {
		t.Errorf("reaction value = %d, want %d", value, models.Like)
	}

	if _, err := clock.Parse(createdAt); err != nil {
		t.Errorf("invalid reaction created_at: %v", err)
	}
}

func TestUpsertReactionInsertsDislike(t *testing.T) {
	db := newReactionTestDB(t)
	userID := testutil.CreateUser(t, db, "reactor1").ID

	err := UpsertReaction(
		db,
		models.TargetPost,
		10,
		userID,
		models.Dislike,
	)
	if err != nil {
		t.Fatalf("UpsertReaction() error = %v, want nil", err)
	}

	_, value, _, exists := reactionRow(
		t,
		db,
		userID,
		10,
		models.TargetPost,
	)

	if !exists {
		t.Fatal("reaction does not exist after inserting a dislike")
	}

	if value != models.Dislike {
		t.Errorf("reaction value = %d, want %d", value, models.Dislike)
	}
}

func TestUpsertReactionRemovesSameReaction(t *testing.T) {
	db := newReactionTestDB(t)
	userID := testutil.CreateUser(t, db, "reactor1").ID

	if err := UpsertReaction(
		db,
		models.TargetPost,
		10,
		userID,
		models.Like,
	); err != nil {
		t.Fatalf("first UpsertReaction() error = %v", err)
	}

	if err := UpsertReaction(
		db,
		models.TargetPost,
		10,
		userID,
		models.Like,
	); err != nil {
		t.Fatalf("second UpsertReaction() error = %v", err)
	}

	_, _, _, exists := reactionRow(
		t,
		db,
		userID,
		10,
		models.TargetPost,
	)

	if exists {
		t.Fatal("same reaction was not removed")
	}
}

func TestUpsertReactionChangesLikeToDislike(t *testing.T) {
	db := newReactionTestDB(t)
	userID := testutil.CreateUser(t, db, "reactor1").ID

	if err := UpsertReaction(
		db,
		models.TargetPost,
		10,
		userID,
		models.Like,
	); err != nil {
		t.Fatalf("insert like: %v", err)
	}

	originalID, _, originalCreatedAt, exists := reactionRow(
		t,
		db,
		userID,
		10,
		models.TargetPost,
	)
	if !exists {
		t.Fatal("like does not exist before update")
	}

	if err := UpsertReaction(
		db,
		models.TargetPost,
		10,
		userID,
		models.Dislike,
	); err != nil {
		t.Fatalf("change like to dislike: %v", err)
	}

	updatedID, value, updatedCreatedAt, exists := reactionRow(
		t,
		db,
		userID,
		10,
		models.TargetPost,
	)
	if !exists {
		t.Fatal("reaction does not exist after update")
	}

	if value != models.Dislike {
		t.Errorf("reaction value = %d, want %d", value, models.Dislike)
	}

	if updatedCreatedAt != originalCreatedAt {
		t.Errorf("created_at changed from %q to %q", originalCreatedAt, updatedCreatedAt)
	}
	if updatedID != originalID {
		t.Errorf(
			"reaction ID changed from %d to %d; want update in place",
			originalID,
			updatedID,
		)
	}

	if reactionCount(t, db) != 1 {
		t.Fatalf("reaction count = %d, want 1", reactionCount(t, db))
	}
}

func TestUpsertReactionChangesDislikeToLike(t *testing.T) {
	db := newReactionTestDB(t)
	userID := testutil.CreateUser(t, db, "reactor1").ID

	if err := UpsertReaction(
		db,
		models.TargetComment,
		20,
		userID,
		models.Dislike,
	); err != nil {
		t.Fatalf("insert dislike: %v", err)
	}

	if err := UpsertReaction(
		db,
		models.TargetComment,
		20,
		userID,
		models.Like,
	); err != nil {
		t.Fatalf("change dislike to like: %v", err)
	}

	_, value, _, exists := reactionRow(
		t,
		db,
		userID,
		20,
		models.TargetComment,
	)

	if !exists {
		t.Fatal("reaction does not exist after update")
	}

	if value != models.Like {
		t.Errorf("reaction value = %d, want %d", value, models.Like)
	}
}

func TestUpsertReactionKeepsPostAndCommentTargetsSeparate(t *testing.T) {
	db := newReactionTestDB(t)
	userID := testutil.CreateUser(t, db, "reactor1").ID

	if err := UpsertReaction(
		db,
		models.TargetPost,
		10,
		userID,
		models.Like,
	); err != nil {
		t.Fatalf("react to post: %v", err)
	}

	if err := UpsertReaction(
		db,
		models.TargetComment,
		10,
		userID,
		models.Dislike,
	); err != nil {
		t.Fatalf("react to comment: %v", err)
	}

	if reactionCount(t, db) != 2 {
		t.Fatalf("reaction count = %d, want 2", reactionCount(t, db))
	}
}

func TestUpsertReactionKeepsUsersSeparate(t *testing.T) {
	db := newReactionTestDB(t)
	firstUserID := testutil.CreateUser(t, db, "reactor1").ID
	secondUserID := testutil.CreateUser(t, db, "reactor2").ID

	if err := UpsertReaction(
		db,
		models.TargetPost,
		10,
		firstUserID,
		models.Like,
	); err != nil {
		t.Fatalf("first user reaction: %v", err)
	}

	if err := UpsertReaction(
		db,
		models.TargetPost,
		10,
		secondUserID,
		models.Dislike,
	); err != nil {
		t.Fatalf("second user reaction: %v", err)
	}

	if reactionCount(t, db) != 2 {
		t.Fatalf("reaction count = %d, want 2", reactionCount(t, db))
	}
}

func TestUpsertReactionRejectsInvalidValue(t *testing.T) {
	db := newReactionTestDB(t)
	userID := testutil.CreateUser(t, db, "reactor1").ID

	err := UpsertReaction(
		db,
		models.TargetPost,
		10,
		userID,
		models.ReactionValue(5),
	)
	if err == nil {
		t.Fatal("UpsertReaction() error = nil, want invalid-value error")
	}

	if reactionCount(t, db) != 0 {
		t.Fatalf("reaction count = %d, want 0", reactionCount(t, db))
	}
}

func TestUpsertReactionRejectsInvalidTarget(t *testing.T) {
	db := newReactionTestDB(t)
	userID := testutil.CreateUser(t, db, "reactor1").ID

	err := UpsertReaction(
		db,
		models.ReactionTarget("invalid"),
		10,
		userID,
		models.Like,
	)
	if err == nil {
		t.Fatal("UpsertReaction() error = nil, want invalid-target error")
	}

	if reactionCount(t, db) != 0 {
		t.Fatalf("reaction count = %d, want 0", reactionCount(t, db))
	}
}

func TestUpsertReactionReturnsDatabaseError(t *testing.T) {
	db := newReactionTestDB(t)
	userID := testutil.CreateUser(t, db, "reactor1").ID

	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	err := UpsertReaction(
		db,
		models.TargetPost,
		10,
		userID,
		models.Like,
	)
	if err == nil {
		t.Fatal("UpsertReaction() error = nil, want database error")
	}
}
func TestUpsertReactionTouchesOnlyItsOwnRow(t *testing.T) {
	db := newReactionTestDB(t)
	alice := testutil.CreateUser(t, db, "alice").ID
	bob := testutil.CreateUser(t, db, "bob").ID

	// Each neighbour differs from alice's post 10 in one key column, so a query
	// that drops that column reaches it.
	neighbours := []struct {
		user, id int64
		target   models.ReactionTarget
	}{
		{bob, 10, models.TargetPost},
		{alice, 20, models.TargetPost},
		{alice, 10, models.TargetComment},
	}
	for _, n := range neighbours {
		insertTestReaction(t, db, n.user, n.id, n.target, models.Dislike)
	}

	for _, step := range []struct {
		name       string
		send, want models.ReactionValue
	}{
		{"insert", models.Dislike, models.Dislike},
		{"update", models.Like, models.Like},
		{"delete", models.Like, models.NoReaction},
	} {
		if err := UpsertReaction(db, models.TargetPost, 10, alice, step.send); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if _, got, _, _ := reactionRow(t, db, alice, 10, models.TargetPost); got != step.want {
			t.Errorf("%s: value = %d, want %d", step.name, got, step.want)
		}
		for _, n := range neighbours {
			if _, got, _, _ := reactionRow(t, db, n.user, n.id, n.target); got != models.Dislike {
				t.Errorf("%s: neighbour user %d %s %d = %d, want dislike", step.name, n.user, n.target, n.id, got)
			}
		}
	}

	counts, err := CountReactions(db, models.TargetPost, []int64{10})
	if err != nil {
		t.Fatal(err)
	}
	if want := (ReactionCounts{Dislikes: 1}); counts[10] != want {
		t.Errorf("counts = %+v, want %+v", counts[10], want)
	}
}
func TestCountReactionsCountsLikesAndDislikesForPosts(t *testing.T) {
	db := newReactionTestDB(t)

	firstUserID := testutil.CreateUser(t, db, "reactor1").ID
	secondUserID := testutil.CreateUser(t, db, "reactor2").ID
	thirdUserID := testutil.CreateUser(t, db, "reactor3").ID

	insertTestReaction(
		t,
		db,
		firstUserID,
		10,
		models.TargetPost,
		models.Like,
	)
	insertTestReaction(
		t,
		db,
		secondUserID,
		10,
		models.TargetPost,
		models.Like,
	)
	insertTestReaction(
		t,
		db,
		thirdUserID,
		10,
		models.TargetPost,
		models.Dislike,
	)
	insertTestReaction(
		t,
		db,
		firstUserID,
		20,
		models.TargetPost,
		models.Dislike,
	)

	got, err := CountReactions(
		db,
		models.TargetPost,
		[]int64{10, 20},
	)
	if err != nil {
		t.Fatalf("CountReactions() error = %v, want nil", err)
	}

	if got[10].Likes != 2 {
		t.Errorf("post 10 likes = %d, want 2", got[10].Likes)
	}

	if got[10].Dislikes != 1 {
		t.Errorf("post 10 dislikes = %d, want 1", got[10].Dislikes)
	}

	if got[20].Likes != 0 {
		t.Errorf("post 20 likes = %d, want 0", got[20].Likes)
	}

	if got[20].Dislikes != 1 {
		t.Errorf("post 20 dislikes = %d, want 1", got[20].Dislikes)
	}
}

func TestCountReactionsCountsCommentsSeparately(t *testing.T) {
	db := newReactionTestDB(t)

	firstUserID := testutil.CreateUser(t, db, "reactor1").ID
	secondUserID := testutil.CreateUser(t, db, "reactor2").ID

	insertTestReaction(
		t,
		db,
		firstUserID,
		10,
		models.TargetPost,
		models.Like,
	)
	insertTestReaction(
		t,
		db,
		secondUserID,
		10,
		models.TargetComment,
		models.Dislike,
	)

	got, err := CountReactions(
		db,
		models.TargetComment,
		[]int64{10},
	)
	if err != nil {
		t.Fatalf("CountReactions() error = %v, want nil", err)
	}

	if got[10].Likes != 0 {
		t.Errorf("comment 10 likes = %d, want 0", got[10].Likes)
	}

	if got[10].Dislikes != 1 {
		t.Errorf("comment 10 dislikes = %d, want 1", got[10].Dislikes)
	}
}

func TestCountReactionsReturnsZeroCountsForTargetsWithoutReactions(
	t *testing.T,
) {
	db := newReactionTestDB(t)

	got, err := CountReactions(
		db,
		models.TargetPost,
		[]int64{10},
	)
	if err != nil {
		t.Fatalf("CountReactions() error = %v, want nil", err)
	}

	if got[10].Likes != 0 {
		t.Errorf("post 10 likes = %d, want 0", got[10].Likes)
	}

	if got[10].Dislikes != 0 {
		t.Errorf("post 10 dislikes = %d, want 0", got[10].Dislikes)
	}
}

func TestCountReactionsReturnsEmptyMapForEmptyIDs(t *testing.T) {
	db := newReactionTestDB(t)

	got, err := CountReactions(
		db,
		models.TargetPost,
		nil,
	)
	if err != nil {
		t.Fatalf("CountReactions() error = %v, want nil", err)
	}

	if len(got) != 0 {
		t.Fatalf("CountReactions() returned %d entries, want 0", len(got))
	}
}

func TestCountReactionsReturnsQueryError(t *testing.T) {
	db := newReactionTestDB(t)

	if _, err := db.Exec(`DROP TABLE reactions`); err != nil {
		t.Fatalf("drop reactions table: %v", err)
	}

	got, err := CountReactions(
		db,
		models.TargetPost,
		[]int64{10},
	)
	if err == nil {
		t.Fatal("CountReactions() error = nil, want an error")
	}

	if len(got) != 0 {
		t.Errorf("CountReactions() returned %d entries, want 0", len(got))
	}
}

func TestPostIDsLikedByUserReturnsLikedPostIDs(t *testing.T) {
	db := newReactionTestDB(t)

	userID := testutil.CreateUser(t, db, "reactor1").ID
	otherUserID := testutil.CreateUser(t, db, "reactor2").ID

	insertTestReaction(
		t,
		db,
		userID,
		10,
		models.TargetPost,
		models.Like,
	)
	insertTestReaction(
		t,
		db,
		userID,
		20,
		models.TargetPost,
		models.Like,
	)
	insertTestReaction(
		t,
		db,
		userID,
		30,
		models.TargetPost,
		models.Dislike,
	)
	insertTestReaction(
		t,
		db,
		userID,
		40,
		models.TargetComment,
		models.Like,
	)
	insertTestReaction(
		t,
		db,
		otherUserID,
		50,
		models.TargetPost,
		models.Like,
	)

	got, err := PostIDsLikedByUser(db, userID)
	if err != nil {
		t.Fatalf("PostIDsLikedByUser() error = %v, want nil", err)
	}

	sort.Slice(got, func(i int, j int) bool {
		return got[i] < got[j]
	})

	want := []int64{10, 20}

	if len(got) != len(want) {
		t.Fatalf(
			"PostIDsLikedByUser() returned %d IDs, want %d",
			len(got),
			len(want),
		)
	}

	for index := range want {
		if got[index] != want[index] {
			t.Errorf(
				"PostIDsLikedByUser()[%d] = %d, want %d",
				index,
				got[index],
				want[index],
			)
		}
	}
}

func TestPostIDsLikedByUserReturnsEmptyWhenUserHasNoLikes(t *testing.T) {
	db := newReactionTestDB(t)
	userID := testutil.CreateUser(t, db, "reactor1").ID

	got, err := PostIDsLikedByUser(db, userID)
	if err != nil {
		t.Fatalf("PostIDsLikedByUser() error = %v, want nil", err)
	}

	if len(got) != 0 {
		t.Fatalf("PostIDsLikedByUser() returned %d IDs, want 0", len(got))
	}
}

func TestPostIDsLikedByUserReturnsQueryError(t *testing.T) {
	db := newReactionTestDB(t)

	if _, err := db.Exec(`DROP TABLE reactions`); err != nil {
		t.Fatalf("drop reactions table: %v", err)
	}

	got, err := PostIDsLikedByUser(db, 1)
	if err == nil {
		t.Fatal("PostIDsLikedByUser() error = nil, want an error")
	}

	if len(got) != 0 {
		t.Errorf("PostIDsLikedByUser() returned %d IDs, want 0", len(got))
	}
}
func TestUpsertReactionUnknownTarget(t *testing.T) {
	for _, target := range []models.ReactionTarget{models.TargetPost, models.TargetComment} {
		t.Run(string(target), func(t *testing.T) {
			db := newReactionTestDB(t)
			userID := testutil.CreateUser(t, db, "alice").ID
			// Create a target only in the opposite table to catch type confusion.
			const missingID int64 = 999999
			if target == models.TargetPost {
				if _, err := db.Exec("INSERT INTO comments (id,post_id,user_id,body,created_at) VALUES (?,?,?,?,?)", missingID, 10, userID, "Comment", "2026-01-01T00:00:00Z"); err != nil {
					t.Fatal(err)
				}
			} else {
				if _, err := db.Exec("INSERT INTO posts (id,user_id,title,body,created_at) VALUES (?,?,?,?,?)", missingID, userID, "Title", "Body", "2026-01-01T00:00:00Z"); err != nil {
					t.Fatal(err)
				}
			}
			insertTestReaction(t, db, userID, 10, models.TargetPost, models.Like)
			err := UpsertReaction(db, target, missingID, userID, models.Like)
			if !errors.Is(err, ErrTargetNotFound) {
				t.Errorf("UpsertReaction() error = %v, want ErrTargetNotFound", err)
			}
			if got := reactionCount(t, db); got != 1 {
				t.Errorf("reaction count = %d, want 1", got)
			}
			_, value, _, exists := reactionRow(t, db, userID, 10, models.TargetPost)
			if !exists || value != models.Like {
				t.Error("existing reaction changed")
			}
			if _, _, _, exists := reactionRow(t, db, userID, missingID, target); exists {
				t.Error("reaction inserted for missing target")
			}
		})
	}
}

func TestUserReactions(t *testing.T) {
	db := newReactionTestDB(t)
	alice := testutil.CreateUser(t, db, "alice").ID
	bob := testutil.CreateUser(t, db, "bob").ID
	insertTestReaction(t, db, alice, 10, models.TargetPost, models.Like)
	insertTestReaction(t, db, alice, 20, models.TargetPost, models.Dislike)
	insertTestReaction(t, db, bob, 30, models.TargetPost, models.Like)
	insertTestReaction(t, db, alice, 40, models.TargetPost, models.Like)
	insertTestReaction(t, db, alice, 10, models.TargetComment, models.Dislike)
	for _, tc := range []struct {
		target models.ReactionTarget
		want   map[int64]models.ReactionValue
	}{
		{models.TargetPost, map[int64]models.ReactionValue{10: models.Like, 20: models.Dislike}},
		{models.TargetComment, map[int64]models.ReactionValue{10: models.Dislike}},
	} {
		t.Run(string(tc.target), func(t *testing.T) {
			got, err := UserReactions(db, tc.target, []int64{10, 20, 30, 10}, alice)
			if err != nil {
				t.Fatal(err)
			}
			for id, want := range tc.want {
				value, ok := got[id]
				if !ok {
					t.Errorf("missing reaction for target %d", id)
					continue
				}
				if value != want {
					t.Errorf("target %d reaction = %v, want %v", id, value, want)
				}
			}
			for id := range got {
				if _, ok := tc.want[id]; !ok {
					t.Errorf("unexpected target %d", id)
				}
			}
		})
	}
	t.Run("empty IDs", func(t *testing.T) {
		got, err := UserReactions(db, models.TargetPost, nil, alice)
		if err != nil || len(got) != 0 {
			t.Errorf("got %v, %v; want empty result and nil error", got, err)
		}
	})
}

func TestUserReactionsReturnsQueryError(t *testing.T) {
	db := newReactionTestDB(t)
	userID := testutil.CreateUser(t, db, "alice").ID
	if _, err := db.Exec("DROP TABLE reactions"); err != nil {
		t.Fatal(err)
	}
	if _, err := UserReactions(db, models.TargetPost, []int64{10}, userID); err == nil {
		t.Fatal("expected query error")
	}
}

func TestListPostsLikedFilter(t *testing.T) {
	for _, liked := range []bool{false, true} {
		name := "no liked posts"
		if liked {
			name = "one liked post"
		}
		t.Run(name, func(t *testing.T) {
			db := newPostTestDB(t)
			userID := testutil.CreateUser(t, db, "alice").ID
			otherID := testutil.CreateUser(t, db, "bob").ID
			categoryID := insertPostTestCategory(t, db, "Action", "genre")
			postID := insertPostFixture(t, db, otherID, "First", "Body", categoryID)
			otherPostID := insertPostFixture(t, db, otherID, "Second", "Body", categoryID)
			insertTestReaction(t, db, otherID, otherPostID, models.TargetPost, models.Like)
			insertTestReaction(t, db, userID, otherPostID, models.TargetPost, models.Dislike)
			if liked {
				insertTestReaction(t, db, userID, postID, models.TargetPost, models.Like)
			}
			posts, hasMore, err := ListPosts(db, PostFilter{LikedByUserID: &userID, Limit: 20})
			if err != nil {
				t.Fatal(err)
			}
			if hasMore {
				t.Error("hasMore = true, want false")
			}
			want := 0
			if liked {
				want = 1
			}
			if len(posts) != want {
				t.Fatalf("got %d posts, want %d", len(posts), want)
			}
			if liked && posts[0].ID != postID {
				t.Errorf("post ID = %d, want %d", posts[0].ID, postID)
			}
		})
	}
}
