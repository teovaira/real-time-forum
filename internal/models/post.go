package models

import "time"

// Post represents a forum post created by a user.
// It holds metadata about the author, title, content, creation time, categories,
// and the counts a feed shows without further requests. MyReaction is the
// viewer's own reaction, so the same post differs between viewers.
type Post struct {
	ID           int64         `json:"id"`
	UserID       int64         `json:"userId"`
	Author       string        `json:"author"`
	Title        string        `json:"title"`
	Body         string        `json:"body"`
	CreatedAt    time.Time     `json:"createdAt"`
	Categories   []Category    `json:"categories"`
	Likes        int           `json:"likes"`
	Dislikes     int           `json:"dislikes"`
	CommentCount int           `json:"commentCount"`
	MyReaction   ReactionValue `json:"myReaction"`
}
