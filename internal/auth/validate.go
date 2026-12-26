package auth

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"
)

// maxNameLength is the longest first or last name, in characters.
const maxNameLength = 50

// minAge and maxAge repeat the database's CHECK on age, so a value outside it
// gets a message for its field instead of failing the insert.
const (
	minAge = 13
	maxAge = 120
)

// maxEmailLength is the longest address that mail delivery can carry.
const maxEmailLength = 254

// minPasswordBytes is the shortest password an account accepts.
const minPasswordBytes = 8

// nicknamePattern allows ASCII only: the database ignores letter case for ASCII
// alone, so this keeps two nicknames from differing only in case.
var nicknamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,20}$`)

// RegisterInput is the body of a registration request.
type RegisterInput struct {
	Nickname  string `json:"nickname"`
	Age       int    `json:"age"`
	Gender    string `json:"gender"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

// isBareAddress reports whether email is an address and nothing else.
// ParseAddress reads a mail header, so it also accepts a display name or a
// comment, and only an input that is the address itself may be stored.
func isBareAddress(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email
}

// isASCII reports whether s holds ASCII characters only.
func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// ValidateRegistration returns a message for each invalid field, keyed by its
// JSON name; an empty map means the input is valid. It touches no database, so
// every rule can be tested on its own.
func ValidateRegistration(in RegisterInput) map[string]string {
	errs := map[string]string{}
	if !nicknamePattern.MatchString(in.Nickname) {
		errs["nickname"] = "must be 3 to 20 letters, digits or underscores"
	}
	// The length comes first: the parser's work grows with the square of a
	// comment's length, and a request body may be 1 MiB. ASCII only, because the
	// database ignores letter case for ASCII alone.
	if len(in.Email) > maxEmailLength || !isASCII(in.Email) || !isBareAddress(in.Email) {
		errs["email"] = "must be a valid email of at most 254 characters, with no accented or non-English letters"
	}
	// len counts bytes, which is what bcrypt limits.
	if len(in.Password) < minPasswordBytes || len(in.Password) > maxPasswordBytes {
		errs["password"] = "must be 8 to 72 bytes"
	}
	for field, name := range map[string]string{"firstName": in.FirstName, "lastName": in.LastName} {
		length := utf8.RuneCountInString(strings.TrimSpace(name))
		if length == 0 || length > maxNameLength {
			errs[field] = "must be 1 to 50 characters"
		}
	}
	if in.Age < minAge || in.Age > maxAge {
		errs["age"] = "must be from 13 to 120"
	}
	// The exact values of the database's CHECK on gender.
	switch in.Gender {
	case "male", "female", "other":
	default:
		errs["gender"] = "must be male, female or other"
	}
	return errs
}
