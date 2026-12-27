package auth

import (
	"database/sql"
	"errors"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
)

// CreateUser hashes the password and stores a new user. It is the one way to
// create an account, so no caller can store a plain password. It neither
// validates nor trims, so the caller passes valid, trimmed input.
func CreateUser(db *sql.DB, in RegisterInput) (*models.User, error) {
	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, err
	}

	createdAt := clock.NowString()
	result, err := db.Exec(
		`INSERT INTO users (nickname, email, password_hash, first_name, last_name, age, gender, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		in.Nickname, in.Email, hash, in.FirstName, in.LastName, in.Age, in.Gender, createdAt,
	)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Nickname:     in.Nickname,
		Email:        in.Email,
		PasswordHash: hash,
		FirstName:    in.FirstName,
		LastName:     in.LastName,
		Age:          in.Age,
		Gender:       in.Gender,
	}
	if user.ID, err = result.LastInsertId(); err != nil {
		return nil, err
	}
	// Parsed back from the stored text, so the returned time equals the one a
	// later read gives: the column keeps whole seconds.
	if user.CreatedAt, err = clock.Parse(createdAt); err != nil {
		return nil, err
	}
	return user, nil
}

// FindUserByIdentifier looks a user up by nickname or email, ignoring case,
// because either one can be used to log in.
//
// No match returns (nil, nil). An error means the database failed, so a caller
// checks both values.
func FindUserByIdentifier(db *sql.DB, identifier string) (*models.User, error) {
	// Both columns are COLLATE NOCASE, so = ignores case. Only one row can
	// match: an email holds an @ and a nickname cannot.
	user, err := scanUser(db.QueryRow(
		"SELECT "+userColumns+" FROM users WHERE nickname = ? OR email = ?",
		identifier, identifier,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return user, err
}

// selfUser is what a member is told about their own account. It copies field by
// field, so a new field of User is not sent until someone adds it here.
func selfUser(user *models.User) models.SelfUser {
	return models.SelfUser{
		ID:        user.ID,
		Nickname:  user.Nickname,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Age:       user.Age,
		Gender:    user.Gender,
	}
}

// userColumns is every column of a user, in the order scanUser reads them.
const userColumns = "id, nickname, email, password_hash, first_name, last_name, age, gender, created_at"

// scanUser reads one row of userColumns.
func scanUser(row *sql.Row) (*models.User, error) {
	var (
		user      models.User
		createdAt string
	)
	err := row.Scan(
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
