package httpx

import (
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"real-time-forum/internal/testutil"
)

type decodeTarget struct {
	Title string `json:"title"`
}

func TestPathInt64ReadsTheNamedValue(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/api/posts/42", nil)
	req.SetPathValue("id", "42")

	got, err := PathInt64(req, "id")

	if err != nil {
		t.Fatalf("PathInt64 error = %v, want nil", err)
	}
	if got != 42 {
		t.Errorf("PathInt64 = %d, want 42", got)
	}
}

func TestPathInt64AcceptsTheInt64Maximum(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/api/posts/x", nil)
	req.SetPathValue("id", "9223372036854775807")

	got, err := PathInt64(req, "id")

	if err != nil {
		t.Fatalf("PathInt64 error = %v, want nil", err)
	}
	if got != math.MaxInt64 {
		t.Errorf("PathInt64 = %d, want %d", got, int64(math.MaxInt64))
	}
}

func TestPathInt64ErrorNamesTheParameterOnly(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/api/posts/x", nil)
	req.SetPathValue("id", "abc")

	_, err := PathInt64(req, "id")

	if err == nil || err.Error() != "id must be an integer" {
		t.Errorf("PathInt64 error = %v, want %q", err, "id must be an integer")
	}
}

func TestPathInt64RejectsAValueThatIsNotAnInteger(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
	}{
		{"text", "abc"},
		{"empty", ""},
		{"fraction", "4.2"},
		{"hex", "0x2A"},
		{"one past the int64 maximum", "9223372036854775808"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, "/api/posts/x", nil)
			req.SetPathValue("id", tt.value)

			if got, err := PathInt64(req, "id"); err == nil {
				t.Errorf("PathInt64(%q) = %d, want an error", tt.value, got)
			}
		})
	}
}

func TestQueryIntUsesTheDefaultWhenTheParameterIsAbsent(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/api/posts", nil)

	got, err := QueryInt(req, "limit", 20, 1, 100)

	if err != nil {
		t.Fatalf("QueryInt error = %v, want nil", err)
	}
	if got != 20 {
		t.Errorf("QueryInt = %d, want the default 20", got)
	}
}

func TestQueryIntReadsAValueInsideTheBounds(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/api/posts?limit=50", nil)

	got, err := QueryInt(req, "limit", 20, 1, 100)

	if err != nil {
		t.Fatalf("QueryInt error = %v, want nil", err)
	}
	if got != 50 {
		t.Errorf("QueryInt = %d, want 50", got)
	}
}

func TestQueryIntRejectsAValueOutsideTheBounds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query string
	}{
		{"one below lo", "limit=0"},
		{"negative", "limit=-5"},
		{"one above hi", "limit=101"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, "/api/posts?"+tt.query, nil)

			if got, err := QueryInt(req, "limit", 20, 1, 100); err == nil {
				t.Errorf("QueryInt(%q) = %d, want an error", tt.query, got)
			}
		})
	}
}

func TestQueryIntRejectsAValueThatIsNotAnInteger(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query string
	}{
		{"text", "limit=abc"},
		{"present but empty", "limit="},
		{"fraction", "limit=1.5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, "/api/posts?"+tt.query, nil)

			if got, err := QueryInt(req, "limit", 20, 1, 100); err == nil {
				t.Errorf("QueryInt(%q) = %d, want an error", tt.query, got)
			}
		})
	}
}

func TestQueryIntErrorForANonIntegerNamesTheParameterOnly(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/api/posts?limit=abc", nil)

	_, err := QueryInt(req, "limit", 20, 1, 100)

	if err == nil || err.Error() != "limit must be an integer" {
		t.Errorf("QueryInt error = %v, want %q", err, "limit must be an integer")
	}
}

func TestQueryIntErrorForAnOutOfRangeValueNamesTheBounds(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/api/posts?limit=101", nil)

	_, err := QueryInt(req, "limit", 20, 1, 100)

	if err == nil || err.Error() != "limit must be between 1 and 100" {
		t.Errorf("QueryInt error = %v, want %q", err, "limit must be between 1 and 100")
	}
}

func TestQueryIntAcceptsTheBoundsThemselves(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query string
		want  int
	}{
		{"lo", "limit=1", 1},
		{"hi", "limit=100", 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, "/api/posts?"+tt.query, nil)

			got, err := QueryInt(req, "limit", 20, 1, 100)

			if err != nil {
				t.Fatalf("QueryInt(%q) error = %v, want nil", tt.query, err)
			}
			if got != tt.want {
				t.Errorf("QueryInt(%q) = %d, want %d", tt.query, got, tt.want)
			}
		})
	}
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
		{"json with a malformed parameter", "application/json; charset"},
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

func TestDecodeJSONRejectsABodyThatIsNotAValidObject(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{"empty", ""},
		{"truncated", `{"title":`},
		{"wrong value type", `{"title":5}`},
		{"array instead of object", `["hello"]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodPost, "/api/posts", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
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

func TestDecodeJSONRejectsDataAfterTheObject(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{"text", `{"title":"hello"} garbage`},
		{"second object", `{"title":"hello"}{"title":"bye"}`},
		{"empty second object", `{"title":"hello"}{}`},
		{"extra closing brace", `{"title":"hello"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodPost, "/api/posts", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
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

func TestDecodeJSONRejectsABodyOverOneMebibyte(t *testing.T) {
	t.Parallel()

	const limit = 1 << 20
	// The padding makes the whole body exactly one byte over the limit.
	padding := limit + 1 - len(`{"title":""}`)
	body := decodeTarget{Title: strings.Repeat("a", padding)}
	req := testutil.NewJSONRequest(t, http.MethodPost, "/api/posts", body, nil)
	if req.ContentLength != limit+1 {
		t.Fatalf("test body is %d bytes, want %d", req.ContentLength, limit+1)
	}
	w := httptest.NewRecorder()

	var got decodeTarget
	ok := DecodeJSON(w, req, &got)

	if ok {
		t.Error("DecodeJSON = true, want false")
	}
	testutil.AssertError(t, w, http.StatusBadRequest, CodeBadRequest)
}

func TestDecodeJSONCountsTheBytesAfterTheObjectTowardsTheLimit(t *testing.T) {
	t.Parallel()

	const limit = 1 << 20
	object := `{"title":"hello"}`
	// Spaces are valid after the object, so only the size can refuse this body.
	body := object + strings.Repeat(" ", limit+1-len(object))
	req := httptest.NewRequest(http.MethodPost, "/api/posts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	var got decodeTarget
	ok := DecodeJSON(w, req, &got)

	if ok {
		t.Error("DecodeJSON = true, want false")
	}
	testutil.AssertError(t, w, http.StatusBadRequest, CodeBadRequest)
}

func TestDecodeJSONAcceptsSpacesAfterTheObjectUpToTheLimit(t *testing.T) {
	t.Parallel()

	const limit = 1 << 20
	object := `{"title":"hello"}`
	body := object + strings.Repeat(" ", limit-len(object))
	req := httptest.NewRequest(http.MethodPost, "/api/posts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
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

func TestDecodeJSONAcceptsABodyOfExactlyOneMebibyte(t *testing.T) {
	t.Parallel()

	const limit = 1 << 20
	padding := limit - len(`{"title":""}`)
	body := decodeTarget{Title: strings.Repeat("a", padding)}
	req := testutil.NewJSONRequest(t, http.MethodPost, "/api/posts", body, nil)
	if req.ContentLength != limit {
		t.Fatalf("test body is %d bytes, want %d", req.ContentLength, limit)
	}
	w := httptest.NewRecorder()

	var got decodeTarget
	ok := DecodeJSON(w, req, &got)

	if !ok {
		t.Fatalf("DecodeJSON = false, want true; response: %d %s", w.Code, w.Body.String())
	}
	if len(got.Title) != padding {
		t.Errorf("title length = %d, want %d", len(got.Title), padding)
	}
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
