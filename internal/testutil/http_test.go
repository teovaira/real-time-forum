package testutil

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"real-time-forum/internal/models"
)

func TestDecodeBodyReadsTheRecordedJSON(t *testing.T) {
	t.Parallel()

	type member struct {
		Nickname string `json:"nickname"`
	}
	rec := httptest.NewRecorder()
	rec.WriteString(`{"nickname":"teo"}`)

	got := DecodeBody[member](t, rec)

	if got.Nickname != "teo" {
		t.Errorf("decoded nickname = %q, want %q", got.Nickname, "teo")
	}
}

func TestCheckErrorAcceptsTheMatchingEnvelope(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	rec.WriteHeader(http.StatusNotFound)
	rec.WriteString(`{"error":{"code":"not_found","message":"post not found"}}`)

	if err := checkError(rec, http.StatusNotFound, "not_found"); err != nil {
		t.Errorf("checkError = %v, want nil", err)
	}
}

func TestCheckErrorRejectsAWrongStatus(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	rec.WriteHeader(http.StatusBadRequest)
	rec.WriteString(`{"error":{"code":"not_found","message":"post not found"}}`)

	if err := checkError(rec, http.StatusNotFound, "not_found"); err == nil {
		t.Error("checkError = nil, want an error for status 400 when 404 is expected")
	}
}

func TestCheckErrorRejectsAWrongCode(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	rec.WriteHeader(http.StatusNotFound)
	rec.WriteString(`{"error":{"code":"bad_request","message":"post not found"}}`)

	if err := checkError(rec, http.StatusNotFound, "not_found"); err == nil {
		t.Error("checkError = nil, want an error for code bad_request when not_found is expected")
	}
}

func TestCheckErrorRejectsABodyThatIsNotJSON(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	rec.WriteHeader(http.StatusNotFound)
	rec.WriteString("404 page not found\n")

	err := checkError(rec, http.StatusNotFound, "not_found")

	if err == nil || !strings.Contains(err.Error(), "not an error envelope") {
		t.Errorf("checkError = %v, want an error saying the body is not an error envelope", err)
	}
}

func TestNewJSONRequestWithoutABodySendsNone(t *testing.T) {
	t.Parallel()

	req := NewJSONRequest(t, http.MethodGet, "/api/me", nil, nil)

	got, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("reading the request body: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("request body = %q, want none", got)
	}
}

func TestNewJSONRequestAttachesTheCookie(t *testing.T) {
	t.Parallel()

	cookie := &http.Cookie{Name: models.SessionCookieName, Value: "token-123"}

	req := NewJSONRequest(t, http.MethodGet, "/api/me", nil, cookie)

	got, err := req.Cookie(models.SessionCookieName)
	if err != nil {
		t.Fatalf("reading the session cookie from the request: %v", err)
	}
	if got.Value != cookie.Value {
		t.Errorf("cookie value = %q, want %q", got.Value, cookie.Value)
	}
}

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
