package auth

import (
	"strings"
	"testing"
	"time"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func TestFindUserByIdentifierMatchesNicknameOrEmailInAnyCase(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	// A second account, so a query that returns just any row is caught.
	testutil.CreateUser(t, db, "bob")
	want := testutil.CreateUser(t, db, "alice")

	for _, identifier := range []string{"alice", "ALICE", "alice@test.dev", "Alice@Test.DEV"} {
		got, err := FindUserByIdentifier(db, identifier)
		if err != nil {
			t.Fatalf("FindUserByIdentifier(%q) error = %v", identifier, err)
		}
		if got == nil || *got != want {
			t.Errorf("FindUserByIdentifier(%q) did not return alice with every field", identifier)
		}
	}
}

func TestFindUserByIdentifierReturnsNilForNoMatch(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	testutil.CreateUser(t, db, "alice")

	// The last two would match alice if the input were read as SQL or as a LIKE
	// pattern.
	for _, identifier := range []string{"nobody", "", "' OR 1=1 --", "a%"} {
		got, err := FindUserByIdentifier(db, identifier)
		if err != nil {
			t.Errorf("FindUserByIdentifier(%q) error = %v, want none", identifier, err)
		}
		if got != nil {
			t.Errorf("FindUserByIdentifier(%q) returned a user, want none", identifier)
		}
	}
}

// CreateUser does not validate, but it must not store an account whose password
// could not be hashed.
func TestCreateUserStoresNothingForAPasswordItCannotHash(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	in := validRegistration()
	in.Password = strings.Repeat("a", 73)

	if _, err := CreateUser(db, in); err == nil {
		t.Error("CreateUser() error = nil, want one for a 73-byte password")
	}

	var users int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&users); err != nil {
		t.Fatalf("counting the users: %v", err)
	}
	if users != 0 {
		t.Errorf("got %d users, want none", users)
	}
}

// Failure messages here never print a models.User: it holds the password hash.
func TestCreateUserStoresTheUserAndReturnsIt(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	in := validRegistration()

	got, err := CreateUser(db, in)
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	var (
		stored    models.User
		createdAt string
	)
	err = db.QueryRow(`
		SELECT id, nickname, email, password_hash, first_name, last_name, age, gender, created_at
		FROM users`,
	).Scan(
		&stored.ID, &stored.Nickname, &stored.Email, &stored.PasswordHash,
		&stored.FirstName, &stored.LastName, &stored.Age, &stored.Gender, &createdAt,
	)
	if err != nil {
		t.Fatalf("reading the stored user: %v", err)
	}
	stored.CreatedAt, err = clock.Parse(createdAt)
	if err != nil {
		t.Fatalf("parsing the stored creation time %q: %v", createdAt, err)
	}

	gotFields := models.SelfUser{
		ID: stored.ID, Nickname: stored.Nickname, Email: stored.Email,
		FirstName: stored.FirstName, LastName: stored.LastName,
		Age: stored.Age, Gender: stored.Gender,
	}
	wantFields := models.SelfUser{
		ID: stored.ID, Nickname: in.Nickname, Email: in.Email,
		FirstName: in.FirstName, LastName: in.LastName,
		Age: in.Age, Gender: in.Gender,
	}
	if gotFields != wantFields {
		t.Errorf("stored user = %+v, want %+v", gotFields, wantFields)
	}
	if !CheckPassword(stored.PasswordHash, in.Password) {
		t.Error("the stored hash does not match the password")
	}
	if age := time.Since(stored.CreatedAt); age < 0 || age > time.Minute {
		t.Errorf("stored creation time = %v, want about now", stored.CreatedAt)
	}
	if *got != stored {
		t.Error("CreateUser() returned a user that differs from the stored one")
	}
}
