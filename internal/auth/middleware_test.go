package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func TestWithUserPutsTheSessionUserInTheContext(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	want := testutil.CreateUser(t, db, "tester")
	session := testutil.LoginAs(t, db, want.ID)

	var (
		got   *models.User
		found bool
	)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, found = UserFromContext(r.Context())
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(session)

	WithUser(db)(next).ServeHTTP(httptest.NewRecorder(), r)

	if !found || got == nil {
		t.Fatal("expected the wrapped handler to find the logged-in user in the context")
	}
	if got.ID != want.ID {
		t.Errorf("user id = %d, want %d", got.ID, want.ID)
	}
}
