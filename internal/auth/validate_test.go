package auth

import (
	"maps"
	"strings"
	"testing"
)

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

func TestValidateRegistrationChecksTheNickname(t *testing.T) {
	t.Parallel()

	const message = "must be 3 to 20 letters, digits or underscores"

	tests := []struct {
		name     string
		nickname string
		valid    bool
	}{
		{"shortest allowed", "abc", true},
		{"longest allowed", strings.Repeat("a", 20), true},
		{"every kind of character", "Az_09", true},
		{"empty", "", false},
		{"one character short", "ab", false},
		{"one character too long", strings.Repeat("a", 21), false},
		{"whitespace only", "   ", false},
		{"space inside", "al ice", false},
		{"surrounding spaces", " alice ", false},
		{"trailing newline", "alice\n", false},
		{"hyphen", "al-ice", false},
		{"Greek letters", "Τέος", false},
		{"emoji", "alice🙂", false},
		{"SQL metacharacters", "a';--", false},
		{"HTML", "<b>alice</b>", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			in := validRegistration()
			in.Nickname = tt.nickname
			want := map[string]string{}
			if !tt.valid {
				want["nickname"] = message
			}

			if got := ValidateRegistration(in); !maps.Equal(got, want) {
				t.Errorf("ValidateRegistration() = %v, want %v", got, want)
			}
		})
	}
}
