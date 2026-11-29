package models

import "time"

// User is a registered forum member. PasswordHash never holds the raw
// password — only bcrypt's output — so a database leak does not expose
// plaintext credentials.
type User struct {
	ID           int64     `json:"id"`
	Nickname     string    `json:"nickname"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	FirstName    string    `json:"firstName"`
	LastName     string    `json:"lastName"`
	Age          int       `json:"age"`
	Gender       string    `json:"gender"`
	CreatedAt    time.Time `json:"createdAt"`
}

// PublicUser is what one member may see about another. It has no email field,
// so a handler cannot leak an address by forgetting to blank it.
type PublicUser struct {
	ID        int64  `json:"id"`
	Nickname  string `json:"nickname"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Age       int    `json:"age"`
	Gender    string `json:"gender"`
}

// SelfUser is what a member sees about their own account: the only response
// shape that carries an email address.
type SelfUser struct {
	ID        int64  `json:"id"`
	Nickname  string `json:"nickname"`
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Age       int    `json:"age"`
	Gender    string `json:"gender"`
}
