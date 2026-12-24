package auth

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"real-time-forum/internal/testutil"
)

// register sends body to RegisterHandler and returns what it answered.
func register(t *testing.T, db *sql.DB, body any) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	RegisterHandler(db).ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/register", body, nil))
	return rec
}

func TestRegisterHandlerAnswersCreatedWithTheNewUser(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	// An earlier account gives the new one the id the golden file holds.
	testutil.CreateUser(t, db, "bob")

	rec := register(t, db, validRegistration())

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	// Decoded into any, so a key SelfUser does not have would be seen.
	testutil.AssertGolden(t, "self-user", testutil.DecodeBody[any](t, rec))
}
