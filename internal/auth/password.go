package auth

import "golang.org/x/crypto/bcrypt"

// HashPassword returns a salted hash of password, so the database never holds
// the password itself. It returns an error for a password longer than 72
// bytes, because bcrypt would otherwise ignore the tail.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// maxPasswordBytes is how much of a password bcrypt reads. GenerateFromPassword
// refuses more, but CompareHashAndPassword silently ignores the tail.
const maxPasswordBytes = 72

// CheckPassword reports whether password matches hash. It returns only a bool
// so a caller cannot tell a client why a login failed. A password longer than
// 72 bytes never matches, because bcrypt would compare only its first 72.
func CheckPassword(hash, password string) bool {
	if len(password) > maxPasswordBytes {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
