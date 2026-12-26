package content

import (
	"database/sql"
	"errors"
	"fmt"
	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
)

// ErrTargetNotFound reports a reaction on a post or comment that does not
// exist. The database cannot enforce that itself, because one column points at
// either table.
var ErrTargetNotFound = errors.New("reaction target not found")

// ReactionCounts stores the total number of likes and dislikes for a target.
//
// The structure is used by CountReactions to return aggregated reaction counts
// for posts or comments. Each map entry associates a target ID with its
// corresponding number of likes and dislikes.
type ReactionCounts struct {
	// Likes is the total number of positive reactions for the target.
	Likes int
	// Dislikes is the total number of negative reactions for the target.
	Dislikes int
}

// UpsertReaction inserts, updates, or removes a user's reaction for a target.
//
// If the user has no existing reaction for the specified target, a new reaction
// is inserted. If the existing reaction has the same value, it is removed. If
// the existing reaction has a different value, it is updated.
//
// Target existence verification and reaction mutation are performed within
// the same database transaction.
//
// Parameters:
//   - db: The database connection used to execute the transaction.
//   - target: The type of target being reacted to (post or comment).
//   - targetID: The identifier of the target receiving the reaction.
//   - userID: The identifier of the user performing the reaction.
//   - value: The reaction value to apply (like or dislike).
//
// Returns:
//   - Nil if the operation completes successfully.
//   - ErrTargetNotFound if the specified post or comment does not exist.
//   - An error if the target type is invalid or a database operation fails.
func UpsertReaction(db *sql.DB, target models.ReactionTarget, targetID int64, userID int64, value models.ReactionValue) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction for upsert reaction: %w", err)
	}
	defer tx.Rollback()
	err = checkTargetExists(tx, target, targetID)
	if err != nil {
		return err
	}
	var currentValue models.ReactionValue
	row := tx.QueryRow("SELECT value FROM reactions WHERE user_id=? AND target_id=? AND target_type=?", userID, targetID, target)
	err = row.Scan(&currentValue)

	if errors.Is(err, sql.ErrNoRows) {
		err = insertReaction(tx, target, targetID, userID, value)
	} else if err != nil {
		return fmt.Errorf("query current reaction for user %d and %s %d: %w", userID, target, targetID, err)
	} else if currentValue == value {
		err = deleteReaction(tx, target, targetID, userID)
	} else {
		err = updateReaction(tx, target, targetID, userID, value)
	}
	if err != nil {
		return err
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("commit transaction for upsert reaction: %w", err)
	}
	return nil
}

// insertReaction adds a new reaction row for a user and target.
func insertReaction(tx *sql.Tx, target models.ReactionTarget, targetID, userID int64, value models.ReactionValue) error {
	currentTime := clock.NowString()
	_, err := tx.Exec(
		"INSERT INTO reactions (user_id, target_id, target_type, value, created_at) VALUES (?, ?, ?, ?, ?)",
		userID, targetID, target, value, currentTime,
	)
	if err != nil {
		return fmt.Errorf("insert reaction for user %d and %s %d: %w", userID, target, targetID, err)
	}
	return nil
}

// deleteReaction removes an existing reaction row for a user and target.
func deleteReaction(tx *sql.Tx, target models.ReactionTarget, targetID, userID int64) error {
	_, err := tx.Exec(
		"DELETE FROM reactions WHERE user_id=? AND target_id=? AND target_type=?",
		userID, targetID, target,
	)
	if err != nil {
		return fmt.Errorf("delete reaction for user %d and %s %d: %w", userID, target, targetID, err)
	}
	return nil
}

// updateReaction changes the value of an existing reaction row.
func updateReaction(tx *sql.Tx, target models.ReactionTarget, targetID, userID int64, value models.ReactionValue) error {
	_, err := tx.Exec(
		"UPDATE reactions SET value=? WHERE user_id=? AND target_id=? AND target_type=?",
		value, userID, targetID, target,
	)
	if err != nil {
		return fmt.Errorf("update reaction for user %d and %s %d: %w", userID, target, targetID, err)
	}
	return nil
}

// CountReactions returns the number of likes and dislikes for each target.
//
// The function counts reactions for every target ID in the provided slice and
// returns the results as a map keyed by target ID.
//
// Parameters:
//   - db: The database connection used to execute the queries.
//   - target: The type of target whose reactions are counted (post or comment).
//   - ids: The target IDs whose reactions should be counted.
//
// Returns:
//   - A map associating each target ID with its corresponding reaction counts.
//   - An error if a database query fails.
func CountReactions(db *sql.DB, target models.ReactionTarget, ids []int64) (map[int64]ReactionCounts, error) {
	result := make(map[int64]ReactionCounts)
	for _, targetID := range ids {
		var counts ReactionCounts
		row := db.QueryRow("SELECT COUNT(*) FROM reactions WHERE target_id=? AND target_type=? AND value=?", targetID, target, models.Like)
		if err := row.Scan(&counts.Likes); err != nil {
			return result, fmt.Errorf("count likes for %s %d: %w", target, targetID, err)
		}
		row = db.QueryRow("SELECT COUNT(*) FROM reactions WHERE target_id=? AND target_type=? AND value=?", targetID, target, models.Dislike)
		if err := row.Scan(&counts.Dislikes); err != nil {
			return result, fmt.Errorf("count dislikes for %s %d: %w", target, targetID, err)
		}
		result[targetID] = counts
	}
	return result, nil
}

// PostIDsLikedByUser returns the IDs of all posts liked by a user.
//
// The function retrieves every post that has a positive reaction from the
// specified user. Only reactions targeting posts with a like value are
// included in the returned slice.
//
// Parameters:
//   - db: The database connection used to execute the query.
//   - userID: The ID of the user whose liked posts are retrieved.
//
// Returns:
//   - A slice containing the IDs of all posts liked by the user.
//   - An error if the database query or row iteration fails.
func PostIDsLikedByUser(db *sql.DB, userID int64) ([]int64, error) {
	var postIDs []int64
	rows, err := db.Query(
		"SELECT target_id FROM reactions WHERE user_id=? AND target_type=? AND value=?",
		userID, models.TargetPost, models.Like,
	)
	if err != nil {
		return []int64{}, fmt.Errorf("query liked post IDs for user %d: %w", userID, err)
	}
	defer rows.Close()
	for rows.Next() {
		var postID int64
		if err = rows.Scan(&postID); err != nil {
			return []int64{}, fmt.Errorf("scan liked post ID for user %d: %w", userID, err)
		}
		postIDs = append(postIDs, postID)
	}
	if err = rows.Err(); err != nil {
		return []int64{}, fmt.Errorf("iterate liked post rows for user %d: %w", userID, err)
	}
	if len(postIDs) == 0 {
		return []int64{}, nil
	}
	return postIDs, nil
}

// UserReactions returns a user's reactions to the specified posts or comments.
//
// The function retrieves the reaction value for each requested target ID and
// returns the results as a map keyed by target ID. Targets without a reaction
// from the specified user are omitted from the map.
//
// Parameters:
//   - db: The database connection used to execute the queries.
//   - target: The type of target whose reactions are retrieved (post or comment).
//   - ids: The target IDs whose reactions should be retrieved.
//   - userID: The ID of the user whose reactions are retrieved.
//
// Returns:
//   - A map associating target IDs with the user's corresponding reaction values.
//   - An error if a database query fails, along with any results collected so far.
func UserReactions(db *sql.DB, target models.ReactionTarget, ids []int64, userID int64) (map[int64]models.ReactionValue, error) {
	result := map[int64]models.ReactionValue{}
	for _, targetID := range ids {
		var value models.ReactionValue
		row := db.QueryRow("SELECT value FROM reactions WHERE user_id=? AND target_id=? AND target_type=?", userID, targetID, target)
		err := row.Scan(&value)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		} else if err != nil {
			return result, fmt.Errorf("scan user reaction for user %d and %s %d: %w", userID, target, targetID, err)
		}
		result[targetID] = value
	}
	return result, nil
}

// checkTargetExists verifies that the specified post or comment exists within
// the given transaction. It returns ErrTargetNotFound if the target does not
// exist, or an error if the target type is invalid or the database query fails.
func checkTargetExists(tx *sql.Tx, target models.ReactionTarget, targetID int64) error {
	var query string
	switch target {
	case models.TargetPost:
		query = "SELECT 1 FROM posts WHERE id=?"
	case models.TargetComment:
		query = "SELECT 1 FROM comments WHERE id=?"
	default:
		return fmt.Errorf("invalid reaction target: %s", target)
	}
	var exist int
	row := tx.QueryRow(query, targetID)
	err := row.Scan(&exist)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTargetNotFound
	} else if err != nil {
		return fmt.Errorf("check existence of %s %d: %w", target, targetID, err)
	}
	return nil
}
