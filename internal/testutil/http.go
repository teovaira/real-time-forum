package testutil

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// NewJSONRequest builds a request to pass to a handler's ServeHTTP in a test,
// with body marshalled to JSON and declared as such, the one content type the
// handlers accept. A non-nil cookie is attached, which is how a test acts as a
// logged-in user.
//
// It builds an incoming server request, which an http.Client refuses to send,
// so end-to-end tests against a live server build their own. A body that is
// not valid JSON cannot come out of marshalling; a test that needs one builds
// its request with httptest.NewRequest directly.
func NewJSONRequest(t *testing.T, method, path string, body any, cookie *http.Cookie) *http.Request {
	t.Helper()

	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshalling the request body: %v", err)
	}

	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}

	return req
}
