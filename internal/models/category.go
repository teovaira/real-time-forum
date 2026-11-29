package models

// Category represents a forum category used to classify posts.
//
// Each category has a unique identifier, a display name, and a kind that
// groups it into one of four classification types: demographic, genre,
// theme, or discussion.
type Category struct {
	// ID is the unique identifier of the category.
	ID int64 `json:"id"`
	// Name is the display name of the category (e.g. "Shonen", "Action").
	Name string `json:"name"`
	// Kind classifies the category into one of four groups:
	// "demographic", "genre", "theme", or "discussion".
	Kind string `json:"kind"`
}
