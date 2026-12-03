package auth

import (
	"database/sql"
	"errors"

	"real-time-forum/internal/models"
)

// CreateUser hashes the password and stores a new user. It is the one way to
// create an account, so no caller can store a plain password.
func CreateUser(db *sql.DB, in RegisterInput) (*models.User, error) {
	return nil, errors.New("not implemented")
}

// FindUserByIdentifier looks a user up by nickname or email, ignoring case,
// because either one can be used to log in.
func FindUserByIdentifier(db *sql.DB, identifier string) (*models.User, error) {
	return nil, errors.New("not implemented")
}
