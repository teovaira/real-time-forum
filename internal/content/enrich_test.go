package content

import (
	"reflect"
	"testing"

	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func TestEnrichPosts(t *testing.T) {
	t.Parallel()

	db := newPostTestDB(t)
	alice := testutil.CreateUser(t, db, "alice").ID
	bob := testutil.CreateUser(t, db, "bob").ID
	carol := testutil.CreateUser(t, db, "carol").ID

	action := insertPostTestCategory(t, db, "Action", "genre")
	first := insertPostFixture(t, db, alice, "First", "body", action)
	second := insertPostFixture(t, db, alice, "Second", "body")

	for _, body := range []string{"one", "two"} {
		if _, err := CreateComment(db, first, bob, body); err != nil {
			t.Fatalf("create comment: %v", err)
		}
	}
	reactions := []struct {
		post, user int64
		value      models.ReactionValue
	}{
		{post: first, user: alice, value: models.Like},
		{post: first, user: bob, value: models.Dislike},
		{post: first, user: carol, value: models.Like},
		{post: second, user: bob, value: models.Dislike},
	}
	for _, r := range reactions {
		if err := UpsertReaction(db, models.TargetPost, r.post, r.user, r.value); err != nil {
			t.Fatalf("react to post %d: %v", r.post, err)
		}
	}

	firstCategories := []models.Category{{ID: action, Name: "Action", Kind: "genre"}}

	tests := []struct {
		name   string
		viewer int64
		mine   []models.ReactionValue // on the first and the second post
	}{
		{name: "a viewer who reacted to one post", viewer: alice, mine: []models.ReactionValue{models.Like, models.NoReaction}},
		{name: "a viewer who reacted to both", viewer: bob, mine: []models.ReactionValue{models.Dislike, models.Dislike}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			posts := []models.Post{{ID: first}, {ID: second}}
			if err := enrichPosts(db, posts, tt.viewer); err != nil {
				t.Fatalf("enrichPosts() error = %v, want none", err)
			}

			want := []models.Post{
				{ID: first, Categories: firstCategories, Likes: 2, Dislikes: 1, CommentCount: 2, MyReaction: tt.mine[0]},
				// An empty list, not nil, so that it is [] in JSON.
				{ID: second, Categories: []models.Category{}, Dislikes: 1, MyReaction: tt.mine[1]},
			}
			if !reflect.DeepEqual(posts, want) {
				t.Errorf("posts = %#v, want %#v", posts, want)
			}
		})
	}
}
