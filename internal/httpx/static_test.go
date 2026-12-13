package httpx

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRegisterStaticRoutes(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "style.css"), []byte("body{color:red}"), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	mux := http.NewServeMux()
	RegisterStaticRoutes(mux, dir)

	req := httptest.NewRequest(http.MethodGet, "/static/style.css", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	want := "body{color:red}"
	if got := w.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestRegisterStaticRoutesMissingFile(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	RegisterStaticRoutes(mux, t.TempDir())

	req := httptest.NewRequest(http.MethodGet, "/static/missing.css", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
	}
}

// This mux holds only the static route, so it answers 405 itself. A mux that
// also has a "/" handler hands the request to that handler instead.
func TestRegisterStaticRoutesMethodNotAllowed(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "style.css"), []byte("body{color:red}"), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	mux := http.NewServeMux()
	RegisterStaticRoutes(mux, dir)

	req := httptest.NewRequest(http.MethodPost, "/static/style.css", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", w.Code, http.StatusMethodNotAllowed)
	}
}
