package auth

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
)

// sessionDuration is how long a session stays valid after login.
const sessionDuration = 2 * time.Hour

// CreateSession issues a session for userID, replacing any earlier one, because
// a user holds only one session at a time.
func CreateSession(db *sql.DB, userID int64) (token string, expiresAt time.Time, err error) {
	if _, err := db.Exec("DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
		return "", time.Time{}, err
	}

	token = uuid.NewString()
	now := time.Now()
	expiresAt = now.Add(sessionDuration)

	_, err = db.Exec(
		"INSERT INTO sessions (token, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)",
		token, userID, clock.Format(now), clock.Format(expiresAt),
	)
	if err != nil {
		return "", time.Time{}, err
	}

	return token, expiresAt, nil
}

// GetSessionUser returns the user behind the request's session cookie, so
// handlers never read the cookie or the sessions table themselves.
func GetSessionUser(db *sql.DB, r *http.Request) (*models.User, error) {
	return nil, errors.New("not implemented")
}

// GetSession returns the unexpired session for the request's cookie. A caller
// that outlives the request needs it to know when the session expires.
func GetSession(db *sql.DB, r *http.Request) (*models.Session, error) {
	return nil, errors.New("not implemented")
}

// DestroySession deletes the session for token, so a logged-out cookie is
// worthless even if a client keeps it.
func DestroySession(db *sql.DB, token string) error {
	return errors.New("not implemented")
}
