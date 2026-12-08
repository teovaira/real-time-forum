package testutil

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

func TestNewJSONRequestDeclaresItsBodyAsJSON(t *testing.T) {
	t.Parallel()

	req := NewJSONRequest(t, http.MethodPost, "/api/posts", map[string]any{"title": "hello"}, nil)

	if got := req.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
}

func TestNewJSONRequestCarriesTheMethodPathAndBody(t *testing.T) {
	t.Parallel()

	body := map[string]any{"title": "hello", "categoryIds": []any{float64(1), float64(2)}}

	req := NewJSONRequest(t, http.MethodPost, "/api/posts", body, nil)

	if req.Method != http.MethodPost {
		t.Errorf("method = %q, want %q", req.Method, http.MethodPost)
	}
	if req.URL.Path != "/api/posts" {
		t.Errorf("path = %q, want %q", req.URL.Path, "/api/posts")
	}
	var got map[string]any
	if err := json.NewDecoder(req.Body).Decode(&got); err != nil {
		t.Fatalf("decoding the request body: %v", err)
	}
	if !reflect.DeepEqual(got, body) {
		t.Errorf("request body = %v, want %v", got, body)
	}
}
