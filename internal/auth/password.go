package auth

import "errors"

// HashPassword returns a salted hash of password, so the database never holds
// the password itself.
func HashPassword(password string) (string, error) {
	return "", errors.New("not implemented")
}

// CheckPassword reports whether password matches hash. It returns only a bool
// so a caller cannot tell a client why a login failed.
func CheckPassword(hash, password string) bool {
	return false
}
