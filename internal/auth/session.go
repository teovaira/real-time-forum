package auth

import (
	"database/sql"
	"errors"
	"net/http"
	"os"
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
	// One transaction, because two logins of the same user could otherwise
	// interleave their DELETE and INSERT and the second INSERT would hit the
	// UNIQUE user_id. The transaction starts with a write, so it takes the
	// write lock at once and a second login waits for it, up to the busy timeout.
	tx, err := db.Begin()
	if err != nil {
		return "", time.Time{}, err
	}
	// Rollback after a successful Commit does nothing, so one deferred call
	// covers every early return.
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
		return "", time.Time{}, err
	}

	token = uuid.NewString()
	now := time.Now()
	expiresAt = now.Add(sessionDuration)

	_, err = tx.Exec(
		"INSERT INTO sessions (token, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)",
		token, userID, clock.Format(now), clock.Format(expiresAt),
	)
	if err != nil {
		return "", time.Time{}, err
	}

	if err := tx.Commit(); err != nil {
		return "", time.Time{}, err
	}

	return token, expiresAt, nil
}

// GetSessionUser returns the user behind the request's session cookie, so
// handlers never read the cookie or the sessions table themselves.
//
// A missing cookie, an unknown token and an expired session all return
// (nil, nil): they mean a guest, not a failure. An error means the database
// failed, so a caller checks both values, treating nil as a guest and an error
// as a server fault.
func GetSessionUser(db *sql.DB, r *http.Request) (*models.User, error) {
	session, err := GetSession(db, r)
	if err != nil || session == nil {
		return nil, err
	}

	var (
		user      models.User
		createdAt string
	)
	err = db.QueryRow(`
		SELECT id, nickname, email, password_hash, first_name, last_name, age, gender, created_at
		FROM users
		WHERE id = ?`,
		session.UserID,
	).Scan(
		&user.ID, &user.Nickname, &user.Email, &user.PasswordHash,
		&user.FirstName, &user.LastName, &user.Age, &user.Gender, &createdAt,
	)
	if err != nil {
		return nil, err
	}

	user.CreatedAt, err = clock.Parse(createdAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetSession returns the unexpired session for the request's cookie. A caller
// that outlives the request needs it to know when the session expires.
//
// A missing cookie, an unknown token and an expired session all return
// (nil, nil): they mean a guest, not a failure. An error means the database
// failed, so a caller checks both values, treating nil as a guest and an error
// as a server fault.
func GetSession(db *sql.DB, r *http.Request) (*models.Session, error) {
	cookie, err := r.Cookie(models.SessionCookieName)
	if err != nil {
		return nil, nil
	}

	var (
		session              models.Session
		createdAt, expiresAt string
	)
	err = db.QueryRow(
		"SELECT token, user_id, created_at, expires_at FROM sessions WHERE token = ? AND expires_at > ?",
		cookie.Value, clock.NowString(),
	).Scan(&session.Token, &session.UserID, &createdAt, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	session.CreatedAt, err = clock.Parse(createdAt)
	if err != nil {
		return nil, err
	}
	session.ExpiresAt, err = clock.Parse(expiresAt)
	if err != nil {
		return nil, err
	}

	return &session, nil
}

// setSessionCookie hands the session to the browser. HttpOnly keeps the token
// from scripts, and SameSite=Strict keeps other sites from sending it. Secure is
// a setting, because a browser does not send a Secure cookie over plain HTTP,
// which local runs use.
func setSessionCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     models.SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   os.Getenv("SECURE_COOKIES") == "true",
		SameSite: http.SameSiteStrictMode,
	})
}

// DestroySession deletes the session for token, so a logged-out cookie is
// worthless even if a client keeps it.
func DestroySession(db *sql.DB, token string) error {
	_, err := db.Exec("DELETE FROM sessions WHERE token = ?", token)
	return err
}
