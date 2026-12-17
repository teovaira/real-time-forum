package httpx

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"real-time-forum/internal/testutil"
)

func TestSPAHandlerServesIndexAtRoot(t *testing.T) {
	t.Parallel()

	indexPath := filepath.Join(t.TempDir(), "index.html")
	want := "<!doctype html><title>forum</title>"
	if err := os.WriteFile(indexPath, []byte(want), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	SPAHandler(indexPath).ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}
	if got := w.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestSPAHandlerAnswersHeadAtRoot(t *testing.T) {
	t.Parallel()

	indexPath := filepath.Join(t.TempDir(), "index.html")
	if err := os.WriteFile(indexPath, []byte("index"), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	w := httptest.NewRecorder()
	SPAHandler(indexPath).ServeHTTP(w, httptest.NewRequest(http.MethodHead, "/", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestSPAHandlerAnswers404ForOtherPaths(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	indexPath := filepath.Join(dir, "index.html")
	for _, name := range []string{"index.html", "secret.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
			t.Fatalf("write test file: %v", err)
		}
	}
	handler := SPAHandler(indexPath)

	tests := []struct {
		name   string
		target string
	}{
		{name: "unknown path", target: "/nope"},
		{name: "file beside the index page", target: "/secret.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.target, nil))

			if w.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
			}
		})
	}
}

func TestSPAHandlerAnswers404ForOtherMethods(t *testing.T) {
	t.Parallel()

	indexPath := filepath.Join(t.TempDir(), "index.html")
	if err := os.WriteFile(indexPath, []byte("index"), 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	handler := SPAHandler(indexPath)

	methods := []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			t.Parallel()

			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(method, "/", nil))

			if w.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
			}
		})
	}
}

func TestSPAHandlerAnswersAPlain404ForAPathThatOnlyStartsLikeTheAPI(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	SPAHandler(filepath.Join(t.TempDir(), "index.html")).
		ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/apiary", nil))

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusNotFound)
	}
	if got := w.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Errorf("Content-Type = %q, want the plain-text 404", got)
	}
}

func TestSPAHandlerAnswersAJSON404ForAPIPaths(t *testing.T) {
	t.Parallel()

	handler := SPAHandler(filepath.Join(t.TempDir(), "index.html"))

	tests := []struct {
		name   string
		method string
		target string
	}{
		{"unknown path", http.MethodGet, "/api/nope"},
		{"wrong method on a known path", http.MethodDelete, "/api/posts"},
		{"unknown path with a body method", http.MethodPost, "/api/nope"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(tt.method, tt.target, nil))

			testutil.AssertError(t, w, http.StatusNotFound, CodeNotFound)
		})
	}
}
