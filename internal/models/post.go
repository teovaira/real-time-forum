package models

import "time"

// Post represents a forum post created by a user.
// It holds metadata about the author, title, content, creation time, categories,
// and likes/dislikes counts.
type Post struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"userId"`
	Author     string     `json:"author"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	CreatedAt  time.Time  `json:"createdAt"`
	Categories []Category `json:"categories"`
	Likes      int        `json:"likes"`
	Dislikes   int        `json:"dislikes"`
}
