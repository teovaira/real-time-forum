package auth

import "testing"

// validRegistration returns input that passes every rule, so a test changes
// only the field it is about.
func validRegistration() RegisterInput {
	return RegisterInput{
		Nickname:  "alice",
		Age:       25,
		Gender:    "female",
		FirstName: "Alice",
		LastName:  "Johnson",
		Email:     "alice@test.dev",
		Password:  "password123",
	}
}

func TestValidateRegistrationAcceptsValidInput(t *testing.T) {
	t.Parallel()

	got := ValidateRegistration(validRegistration())
	if len(got) != 0 {
		t.Errorf("ValidateRegistration() = %v, want no errors", got)
	}
}
