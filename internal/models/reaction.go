package models

// ReactionTarget identifies the type of content a reaction belongs to.
//
// A reaction can target either a forum post or a comment.
type ReactionTarget string

// ReactionValue represents the value of a user's reaction.
//
// A reaction can be a like, a dislike, or none.
type ReactionValue int

const (
	// TargetPost identifies a reaction directed at a post.
	TargetPost ReactionTarget = "post"
	// TargetComment identifies a reaction directed at a comment.
	TargetComment ReactionTarget = "comment"
	// Like represents a positive reaction with value 1.
	Like ReactionValue = 1
	// Dislike represents a negative reaction with value -1.
	Dislike ReactionValue = -1
	// NoReaction means the viewer has not reacted. It is never stored: it lets
	// a response say so with a number instead of a missing key.
	NoReaction ReactionValue = 0
)

// ReactionState is the answer to a like or dislike: the new totals and the
// viewer's own reaction, so the client can redraw without reloading the item.
type ReactionState struct {
	Likes      int           `json:"likes"`
	Dislikes   int           `json:"dislikes"`
	MyReaction ReactionValue `json:"myReaction"`
}
