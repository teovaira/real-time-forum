package content

import (
	"database/sql"
	"net/http"

	"real-time-forum/internal/models"
)

// ReactHandler applies one reaction value to one kind of target, so a single
// handler serves every like and dislike route.
func ReactHandler(db *sql.DB, target models.ReactionTarget, value models.ReactionValue) http.HandlerFunc {
	return notImplemented()
}
