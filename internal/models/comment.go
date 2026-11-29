package models

import "time"

// Comment represents a comment on a forum post.
// It contains metadata about the comment author, parent post, creation time,
// content, likes/dislikes counts and the viewer's own reaction.
type Comment struct {
	ID         int64         `json:"id"`
	PostID     int64         `json:"postId"`
	UserID     int64         `json:"userId"`
	Author     string        `json:"author"`
	Body       string        `json:"body"`
	CreatedAt  time.Time     `json:"createdAt"`
	Likes      int           `json:"likes"`
	Dislikes   int           `json:"dislikes"`
	MyReaction ReactionValue `json:"myReaction"`
}
