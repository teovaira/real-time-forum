package content

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
)

// PostFilter narrows and pages a post listing. A nil pointer means that filter
// is not applied.
type PostFilter struct {
	CategoryID      *int64
	CreatedByUserID *int64
	LikedByUserID   *int64
	Limit           int
	Offset          int
}

// CreatePost creates a new forum post with categories.
//
// It validates that the title, body, and category list are not empty. It uses
// a database transaction to ensure both the post and its category relations
// are successfully inserted.
//
// Parameters:
//   - db: An open SQLite database connection.
//   - userID: The ID of the author.
//   - title: The title of the post.
//   - body: The content body of the post.
//   - categoryIDs: A slice of category IDs to associate with this post.
//
// Returns:
//   - The newly created post's ID.
//   - An error if any database operation or validation fails.
func CreatePost(db *sql.DB, userID int64, title, body string, categoryIDs []int64) (int64, error) {
	trimmedTitle := strings.TrimSpace(title)
	trimmedBody := strings.TrimSpace(body)

	if trimmedTitle == "" {
		return 0, errors.New("title cannot be empty or whitespace only")
	}
	if trimmedBody == "" {
		return 0, errors.New("body cannot be empty or whitespace only")
	}
	if len(categoryIDs) == 0 {
		return 0, errors.New("at least one category must be selected")
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin create post tx: %w", err)
	}
	defer tx.Rollback()

	createdAt := clock.NowString()

	stmt, err := tx.Prepare("INSERT INTO posts (user_id, title, body, created_at) VALUES (?, ?, ?, ?)")
	if err != nil {
		return 0, fmt.Errorf("prepare insert post stmt: %w", err)
	}
	defer stmt.Close()

	result, err := stmt.Exec(userID, trimmedTitle, trimmedBody, createdAt)
	if err != nil {
		return 0, fmt.Errorf("exec insert post: %w", err)
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get insert post last id: %w", err)
	}

	pcStmt, err := tx.Prepare("INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)")
	if err != nil {
		return 0, fmt.Errorf("prepare insert post category stmt: %w", err)
	}
	defer pcStmt.Close()
	seen := make(map[int64]bool)
	for _, categoryID := range categoryIDs {
		if seen[categoryID] {
			continue
		}
		_, err = pcStmt.Exec(postID, categoryID)
		if err != nil {
			return 0, fmt.Errorf("exec insert post_category (post %d, category %d): %w", postID, categoryID, err)
		}
		seen[categoryID] = true
	}

	if err = tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit create post tx: %w", err)
	}

	return postID, nil
}

// GetPost retrieves a single post by ID.
//
// It joins the posts table with the users table to fetch the author's username.
// It does not populate categories or reaction counts; that logic is decoupled
// to be called at the handler level.
//
// Parameters:
//   - db: An open SQLite database connection.
//   - postID: The ID of the post to retrieve.
//
// Returns:
//   - The Post matching the ID, or nil if not found.
//   - sql.ErrNoRows if no post matches postID, or a database error on failure.
func GetPost(db *sql.DB, postID int64) (*models.Post, error) {
	var post models.Post
	var createdAtStr string

	err := db.QueryRow(
		`SELECT p.id, p.user_id, u.nickname, p.title, p.body, p.created_at
		 FROM posts p
		 JOIN users u ON p.user_id = u.id
		 WHERE p.id = ?`,
		postID,
	).Scan(&post.ID, &post.UserID, &post.Author, &post.Title, &post.Body, &createdAtStr)

	if err != nil {
		return nil, fmt.Errorf("query post %d: %w", postID, err)
	}

	post.CreatedAt, err = clock.Parse(createdAtStr)
	if err != nil {
		return nil, fmt.Errorf("parse post %d created_at %q: %w", postID, createdAtStr, err)
	}

	return &post, nil
}

// ListPosts retrieves a list of posts matching the filter.
//
// It queries posts and joins with the users table. It does not populate categories
// or reaction counts; that logic is decoupled to be called at the handler level.
// Posts are ordered by created_at DESC.
//
// Parameters:
//   - db: An open SQLite database connection.
//   - filter: The criteria to filter the post list.
//
// Returns:
//   - A slice of Posts matching the filter, or empty slice if none match.
//   - An error if any database operations fail.
func ListPosts(db *sql.DB, filter PostFilter) (posts []models.Post, hasMore bool, err error) {
	if filter.Limit < 1 || filter.Offset < 0 {
		return nil, false, fmt.Errorf("limit must be positive and offset must be non-negative")
	}
	var query string
	var args []any
	var conditions []string
	// Base query
	query = `SELECT p.id, p.user_id, u.nickname, p.title, p.body, p.created_at
			 FROM posts p
			 JOIN users u ON p.user_id = u.id`

	if filter.CreatedByUserID != nil {
		conditions = append(conditions, "p.user_id = ?")
		args = append(args, *filter.CreatedByUserID)
	}

	if filter.CategoryID != nil {
		postIDs, err := PostIDsInCategory(db, *filter.CategoryID)
		if err != nil {
			return nil, false, fmt.Errorf("get post IDs in category %d: %w", *filter.CategoryID, err)
		}
		if len(postIDs) == 0 {
			return []models.Post{}, false, nil
		}
		// Construct IN clause
		var placeholders []string
		for _, id := range postIDs {
			placeholders = append(placeholders, "?")
			args = append(args, id)
		}
		conditions = append(conditions, "p.id IN ("+strings.Join(placeholders, ", ")+")")
	}

	if filter.LikedByUserID != nil {
		postIDs, err := PostIDsLikedByUser(db, *filter.LikedByUserID)
		if err != nil {
			return nil, false, fmt.Errorf("get post IDs liked by user %d: %w", *filter.LikedByUserID, err)
		}
		if len(postIDs) == 0 {
			return []models.Post{}, false, nil
		}
		// Construct IN clause
		var placeholders []string
		for _, id := range postIDs {
			placeholders = append(placeholders, "?")
			args = append(args, id)
		}
		conditions = append(conditions, "p.id IN ("+strings.Join(placeholders, ", ")+")")
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY p.created_at DESC, p.id DESC"
	query += " LIMIT ? OFFSET ?"
	args = append(args, filter.Limit+1, filter.Offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, false, fmt.Errorf("query list posts: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var post models.Post
		var createdAtStr string
		err = rows.Scan(&post.ID, &post.UserID, &post.Author, &post.Title, &post.Body, &createdAtStr)
		if err != nil {
			return nil, false, fmt.Errorf("scan post row: %w", err)
		}
		post.CreatedAt, err = clock.Parse(createdAtStr)
		if err != nil {
			return nil, false, fmt.Errorf("parse list post created_at %q: %w", createdAtStr, err)
		}
		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return nil, false, fmt.Errorf("iterate list post rows: %w", err)
	}

	if len(posts) > filter.Limit {
		posts = posts[:filter.Limit]
		hasMore = true
	}
	if len(posts) == 0 {
		return []models.Post{}, hasMore, nil
	}

	return posts, hasMore, nil
}

// CountComments retrieves the number of comments associated with multiple posts.
//
// The function counts comments for the specified post IDs in a single database
// query to avoid executing a separate query for each post. Posts without comments
// are not included in the resulting map. Empty input returns an empty map
// without executing a database query.
//
// Parameters:
//   - db: An open SQLite database connection.
//   - postIDs: A slice of post IDs whose comments should be counted.
//
// Returns:
//   - A map associating post IDs with their corresponding comment counts.
//   - An error if the database query, row scanning, or iteration fails.
func CountComments(db *sql.DB, postIDs []int64) (map[int64]int, error) {
	comments := make(map[int64]int)
	if len(postIDs) == 0 {
		return comments, nil
	}
	placeholders := make([]string, len(postIDs))
	args := make([]any, len(postIDs))
	for i, id := range postIDs {
		args[i] = id
		placeholders[i] = "?"
	}
	query := "SELECT post_id,COUNT(*) FROM comments WHERE post_id IN (" + (strings.Join(placeholders, ", ")) + ") GROUP BY post_id"
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query comment counts: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var postID int64
		var count int
		if err := rows.Scan(&postID, &count); err != nil {
			return nil, fmt.Errorf("scan comment count: %w", err)
		}
		comments[postID] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate comment count rows: %w", err)
	}
	return comments, nil
}
