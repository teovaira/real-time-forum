package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"real-time-forum/internal/testutil"
)

type decodeTarget struct {
	Title string `json:"title"`
}

func TestDecodeJSONRejectsAWrongContentType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		contentType string
	}{
		{"plain text", "text/plain"},
		{"url-encoded form", "application/x-www-form-urlencoded"},
		{"missing", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := testutil.NewJSONRequest(t, http.MethodPost, "/api/posts", decodeTarget{Title: "hello"}, nil)
			if tt.contentType == "" {
				req.Header.Del("Content-Type")
			} else {
				req.Header.Set("Content-Type", tt.contentType)
			}
			w := httptest.NewRecorder()

			var got decodeTarget
			ok := DecodeJSON(w, req, &got)

			if ok {
				t.Error("DecodeJSON = true, want false")
			}
			testutil.AssertError(t, w, http.StatusBadRequest, CodeBadRequest)
		})
	}
}

func TestDecodeJSONRejectsAnUnknownField(t *testing.T) {
	t.Parallel()

	body := map[string]any{"title": "hello", "admin": true}
	req := testutil.NewJSONRequest(t, http.MethodPost, "/api/posts", body, nil)
	w := httptest.NewRecorder()

	var got decodeTarget
	ok := DecodeJSON(w, req, &got)

	if ok {
		t.Error("DecodeJSON = true, want false")
	}
	testutil.AssertError(t, w, http.StatusBadRequest, CodeBadRequest)
}

func TestDecodeJSONAcceptsAContentTypeWithACharset(t *testing.T) {
	t.Parallel()

	req := testutil.NewJSONRequest(t, http.MethodPost, "/api/posts", decodeTarget{Title: "hello"}, nil)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	w := httptest.NewRecorder()

	var got decodeTarget
	ok := DecodeJSON(w, req, &got)

	if !ok {
		t.Fatalf("DecodeJSON = false, want true; response: %d %s", w.Code, w.Body.String())
	}
	if got.Title != "hello" {
		t.Errorf("title = %q, want %q", got.Title, "hello")
	}
}
