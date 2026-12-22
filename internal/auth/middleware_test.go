package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"real-time-forum/internal/httpx"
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

func TestRequireAuthCallsTheHandlerForALoggedInUser(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")
	session := testutil.LoginAs(t, db, user.ID)

	var called bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(session)
	rec := httptest.NewRecorder()

	WithUser(db)(RequireAuth(next)).ServeHTTP(rec, r)

	if !called {
		t.Error("expected RequireAuth to call the wrapped handler when a user is logged in")
	}
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("response = %d %q, want the handler's 204 with an empty body", rec.Code, rec.Body.String())
	}
}

func TestRequireAuthAnswersUnauthorizedWithoutASession(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)

	var called bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	WithUser(db)(RequireAuth(next)).ServeHTTP(rec, r)

	if called {
		t.Error("expected RequireAuth to block a request without a session")
	}
	testutil.AssertError(t, rec, http.StatusUnauthorized, httpx.CodeUnauthorized)
}

func TestRequireAuthAnswersUnauthorizedForANilUserInTheContext(t *testing.T) {
	t.Parallel()

	var called bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	var noUser *models.User
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r = r.WithContext(context.WithValue(r.Context(), userContextKey, noUser))
	rec := httptest.NewRecorder()

	RequireAuth(next).ServeHTTP(rec, r)

	if called {
		t.Error("expected RequireAuth to block a nil user")
	}
	testutil.AssertError(t, rec, http.StatusUnauthorized, httpx.CodeUnauthorized)
}

func TestWithUserAnswersInternalErrorWhenTheDatabaseFails(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "tester")
	session := testutil.LoginAs(t, db, user.ID)
	if err := db.Close(); err != nil {
		t.Fatalf("failed to close the database: %v", err)
	}

	var called bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(session)
	rec := httptest.NewRecorder()

	WithUser(db)(next).ServeHTTP(rec, r)

	if called {
		t.Error("expected WithUser to stop the request when the session lookup fails")
	}
	testutil.AssertError(t, rec, http.StatusInternalServerError, httpx.CodeInternal)
}

func TestWithUserLetsAGuestReachTheHandlerWithNoUser(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)

	var called, found bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		_, found = UserFromContext(r.Context())
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)

	WithUser(db)(next).ServeHTTP(httptest.NewRecorder(), r)

	if !called {
		t.Fatal("expected WithUser to call the wrapped handler for a guest")
	}
	if found {
		t.Error("expected no user in the context for a request without a session")
	}
}

func TestWithUserLetsAGuestReachTheHandlerWhenTheDatabaseFails(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("failed to close the database: %v", err)
	}

	var called bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	WithUser(db)(next).ServeHTTP(rec, r)

	if !called {
		t.Errorf("expected a guest without a cookie to reach the handler, got status %d", rec.Code)
	}
}
