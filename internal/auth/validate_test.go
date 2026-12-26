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

func TestValidateRegistrationChecksTheAge(t *testing.T) {
	t.Parallel()

	const message = "must be from 13 to 120"

	tests := []struct {
		name  string
		age   int
		valid bool
	}{
		{"youngest allowed", 13, true},
		{"oldest allowed", 120, true},
		{"one year too young", 12, false},
		{"one year too old", 121, false},
		{"missing", 0, false},
		{"negative", -20, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			in := validRegistration()
			in.Age = tt.age
			want := map[string]string{}
			if !tt.valid {
				want["age"] = message
			}

			if got := ValidateRegistration(in); !maps.Equal(got, want) {
				t.Errorf("ValidateRegistration() = %v, want %v", got, want)
			}
		})
	}
}

func TestValidateRegistrationChecksTheEmail(t *testing.T) {
	t.Parallel()

	const message = "must be a valid email of at most 254 characters, with no accented or non-English letters"
	const domain = "@test.dev"

	tests := []struct {
		name  string
		email string
		valid bool
	}{
		{"plain address", "alice@test.dev", true},
		{"dots and a plus", "a.li+ce@mail.test.dev", true},
		{"longest allowed", strings.Repeat("a", 254-len(domain)) + domain, true},
		{"one character too long", strings.Repeat("a", 255-len(domain)) + domain, false},
		{"empty", "", false},
		{"whitespace only", "   ", false},
		{"no at sign", "alice.test.dev", false},
		{"nothing before the at sign", domain, false},
		{"nothing after the at sign", "alice@", false},
		{"display name", "Alice <alice@test.dev>", false},
		{"angle brackets", "<alice@test.dev>", false},
		{"trailing comment", "alice@test.dev (Alice)", false},
		{"surrounding spaces", " alice@test.dev ", false},
		{"two addresses", "alice@test.dev, bob@test.dev", false},
		// The database ignores letter case for ASCII alone, so any other letter
		// would let two accounts differ only in case.
		{"accented letter before the at sign", "é@test.dev", false},
		{"Greek domain", "alice@τεστ.dev", false},
		{"invisible character", "ali\u200bce@test.dev", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			in := validRegistration()
			in.Email = tt.email
			want := map[string]string{}
			if !tt.valid {
				want["email"] = message
			}

			if got := ValidateRegistration(in); !maps.Equal(got, want) {
				t.Errorf("ValidateRegistration() = %v, want %v", got, want)
			}
		})
	}
}

func TestValidateRegistrationChecksThePassword(t *testing.T) {
	t.Parallel()

	const message = "must be 8 to 72 bytes"

	// A Greek letter takes 2 bytes and this emoji 4, so these cases tell a
	// limit in bytes from one in characters.
	tests := []struct {
		name     string
		password string
		valid    bool
	}{
		{"shortest allowed", strings.Repeat("a", 8), true},
		{"longest allowed", strings.Repeat("a", 72), true},
		{"spaces only", strings.Repeat(" ", 8), true},
		{"4 Greek letters are 8 bytes", strings.Repeat("λ", 4), true},
		{"18 emoji are 72 bytes", strings.Repeat("🙂", 18), true},
		{"empty", "", false},
		{"one byte short", strings.Repeat("a", 7), false},
		{"one byte too long", strings.Repeat("a", 73), false},
		{"37 Greek letters are 74 bytes", strings.Repeat("λ", 37), false},
		{"19 emoji are 76 bytes", strings.Repeat("🙂", 19), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			in := validRegistration()
			in.Password = tt.password
			want := map[string]string{}
			if !tt.valid {
				want["password"] = message
			}

			if got := ValidateRegistration(in); !maps.Equal(got, want) {
				t.Errorf("ValidateRegistration() = %v, want %v", got, want)
			}
		})
	}
}

// The mail parser's work grows with the square of a comment's length, so an
// over-long address must be refused without parsing it. The answer is the same
// either way; the allocations show whether the parser ran.
// Not parallel: allocations are counted for the whole process.
func TestValidateRegistrationRefusesAnOverlongEmailCheaply(t *testing.T) {
	in := validRegistration()
	in.Email = "alice@test.dev (" + strings.Repeat("a", 10_000) + ")"

	allocations := testing.AllocsPerRun(1, func() { ValidateRegistration(in) })

	if allocations > 1000 {
		t.Errorf("ValidateRegistration() made %v allocations, want at most 1000", allocations)
	}
}

func TestValidateRegistrationChecksTheGender(t *testing.T) {
	t.Parallel()

	const message = "must be male, female or other"

	tests := []struct {
		name   string
		gender string
		valid  bool
	}{
		{"male", "male", true},
		{"female", "female", true},
		{"other", "other", true},
		{"empty", "", false},
		{"capitalised", "Female", false},
		{"surrounding spaces", " male ", false},
		{"unknown word", "unknown", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			in := validRegistration()
			in.Gender = tt.gender
			want := map[string]string{}
			if !tt.valid {
				want["gender"] = message
			}

			if got := ValidateRegistration(in); !maps.Equal(got, want) {
				t.Errorf("ValidateRegistration() = %v, want %v", got, want)
			}
		})
	}
}

func TestValidateRegistrationChecksTheNames(t *testing.T) {
	t.Parallel()

	const message = "must be 1 to 50 characters"

	fields := []struct {
		key string
		set func(in *RegisterInput, value string)
	}{
		{"firstName", func(in *RegisterInput, value string) { in.FirstName = value }},
		{"lastName", func(in *RegisterInput, value string) { in.LastName = value }},
	}

	// A Greek letter takes 2 bytes, so the Greek cases tell a limit in
	// characters from one in bytes.
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{"one character", "a", true},
		{"longest allowed", strings.Repeat("a", 50), true},
		{"50 Greek letters", strings.Repeat("λ", 50), true},
		{"longest allowed between spaces", " " + strings.Repeat("a", 50) + " ", true},
		{"space inside", "Mary Jane", true},
		{"empty", "", false},
		{"whitespace only", " \t\n ", false},
		{"one character too long", strings.Repeat("a", 51), false},
		{"51 Greek letters", strings.Repeat("λ", 51), false},
	}

	for _, field := range fields {
		for _, tt := range tests {
			t.Run(field.key+" "+tt.name, func(t *testing.T) {
				t.Parallel()

				in := validRegistration()
				field.set(&in, tt.value)
				want := map[string]string{}
				if !tt.valid {
					want[field.key] = message
				}

				if got := ValidateRegistration(in); !maps.Equal(got, want) {
					t.Errorf("ValidateRegistration() = %v, want %v", got, want)
				}
			})
		}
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
