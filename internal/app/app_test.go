package app_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"real-time-forum/internal/app"
	"real-time-forum/internal/chat"
	"real-time-forum/internal/httpx"
	"real-time-forum/internal/testutil"
)

// newWebDir builds a web folder of its own, so these tests do not depend on the
// real page or assets.
func newWebDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "static"), 0o755); err != nil {
		t.Fatalf("create static folder: %v", err)
	}
	files := map[string]string{
		"index.html":       "index page",
		"static/style.css": "body{color:red}",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return dir
}

func TestNewHandlerServesThePage(t *testing.T) {
	t.Parallel()

	handler := app.NewHandler(testutil.NewTestDB(t), chat.NewHub(), newWebDir(t))

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}
	if got, want := w.Body.String(), "index page"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestNewHandlerServesStaticFiles(t *testing.T) {
	t.Parallel()

	handler := app.NewHandler(testutil.NewTestDB(t), chat.NewHub(), newWebDir(t))

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/static/style.css", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}
	if got, want := w.Body.String(), "body{color:red}"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestNewHandlerAnswersAJSON404ForAnUnroutedAPIRequest(t *testing.T) {
	t.Parallel()

	handler := app.NewHandler(testutil.NewTestDB(t), chat.NewHub(), newWebDir(t))

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/posts", nil))

	testutil.AssertError(t, w, http.StatusNotFound, httpx.CodeNotFound)
}

// An empty body is refused with a 422 only if the request reaches the
// registration handler.
func TestNewHandlerMountsRegistration(t *testing.T) {
	t.Parallel()

	handler := app.NewHandler(testutil.NewTestDB(t), chat.NewHub(), newWebDir(t))

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, testutil.NewJSONRequest(t, http.MethodPost, "/api/register", map[string]any{}, nil))

	testutil.AssertError(t, w, http.StatusUnprocessableEntity, httpx.CodeValidation)
}

// The "/" mount takes every method, so the page handler answers this request.
// Were it mounted for GET only, the router would answer 405, and API calls with
// other methods would never reach the handler either.
func TestNewHandlerAnswers404ForAWrongMethod(t *testing.T) {
	t.Parallel()

	handler := app.NewHandler(testutil.NewTestDB(t), chat.NewHub(), newWebDir(t))

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/static/style.css", nil))

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
	}
}
