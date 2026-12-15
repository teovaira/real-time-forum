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
