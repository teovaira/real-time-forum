package content

import (
	"database/sql"
	"fmt"
	"strings"

	"real-time-forum/internal/models"
)

// ListCategories retrieves all forum categories from the database.
//
// The function queries the categories table and returns every stored category,
// including its ID, name, and kind.
//
// Parameters:
//   - db: An open SQLite database connection.
//
// Returns:
//   - A slice containing every category stored in the database.
//   - An error if the query, row scanning, or iteration fails.
func ListCategories(db *sql.DB) ([]models.Category, error) {
	var categories []models.Category
	rows, err := db.Query("SELECT id, name, kind FROM categories")
	if err != nil {
		return categories, fmt.Errorf("query categories: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var category models.Category
		err = rows.Scan(&category.ID, &category.Name, &category.Kind)
		if err != nil {
			return categories, fmt.Errorf("scan category row: %w", err)
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		return categories, fmt.Errorf("iterate category rows: %w", err)
	}
	if len(categories) == 0 {
		return []models.Category{}, nil
	}
	return categories, nil
}

// PostIDsInCategory retrieves the IDs of all posts assigned to a category.
//
// The function queries the post_categories table and returns the IDs of every
// post associated with the specified category.
//
// Parameters:
//   - db: An open SQLite database connection.
//   - categoryID: The ID of the category whose posts should be retrieved.
//
// Returns:
//   - A slice containing the IDs of all posts assigned to the category.
//   - An error if the query, row scanning, or iteration fails.
func PostIDsInCategory(db *sql.DB, categoryID int64) ([]int64, error) {
	var postIDs []int64
	rows, err := db.Query("SELECT post_id FROM post_categories WHERE category_id=?", categoryID)
	if err != nil {
		return postIDs, fmt.Errorf(
			"query post IDs for category %d: %w",
			categoryID,
			err,
		)
	}
	defer rows.Close()
	for rows.Next() {
		var postID int64
		err = rows.Scan(&postID)
		if err != nil {
			return postIDs, fmt.Errorf(
				"scan post ID for category %d: %w",
				categoryID,
				err,
			)
		}
		postIDs = append(postIDs, postID)
	}
	if err = rows.Err(); err != nil {
		return postIDs, fmt.Errorf(
			"iterate post ID rows for category %d: %w",
			categoryID,
			err,
		)
	}
	if len(postIDs) == 0 {
		return []int64{}, nil
	}
	return postIDs, nil
}

// PostCategories retrieves categories for a batch of post IDs.
//
// It queries the database for all category associations of the provided post IDs
// in a single query to avoid N+1 queries.
//
// Parameters:
//   - db: An open SQLite database connection.
//   - postIDs: A slice of post IDs to fetch categories for.
//
// Returns:
//   - A map associating each post ID with its corresponding category slice.
//   - An error if the database query fails.
func PostCategories(db *sql.DB, postIDs []int64) (map[int64][]models.Category, error) {
	if len(postIDs) == 0 {
		return map[int64][]models.Category{}, nil
	}

	var pcArgs []any
	var pcPlaceholders []string
	for _, id := range postIDs {
		pcPlaceholders = append(pcPlaceholders, "?")
		pcArgs = append(pcArgs, id)
	}

	pcQuery := "SELECT pc.post_id, c.id, c.name, c.kind FROM post_categories pc JOIN categories c ON pc.category_id = c.id WHERE pc.post_id IN (" + strings.Join(pcPlaceholders, ", ") + ")"

	rows, err := db.Query(pcQuery, pcArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	postCatMap := make(map[int64][]models.Category)
	for rows.Next() {
		var postID int64
		var cat models.Category
		if err := rows.Scan(&postID, &cat.ID, &cat.Name, &cat.Kind); err != nil {
			return nil, err
		}
		postCatMap[postID] = append(postCatMap[postID], cat)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Ensure every ID in postIDs is represented in the map, even if it has no categories.
	for _, id := range postIDs {
		if _, ok := postCatMap[id]; !ok {
			postCatMap[id] = []models.Category{}
		}
	}

	return postCatMap, nil
}
