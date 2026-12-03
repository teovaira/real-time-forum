package auth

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

// ValidateRegistration returns a message for each invalid field, keyed by its
// JSON name; an empty map means the input is valid. It touches no database, so
// every rule can be tested on its own.
func ValidateRegistration(in RegisterInput) map[string]string {
	return map[string]string{"_": "not implemented"}
}
