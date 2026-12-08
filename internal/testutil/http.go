package testutil

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// NewJSONRequest builds a request to pass to a handler's ServeHTTP in a test,
// with body marshalled to JSON.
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

	return httptest.NewRequest(method, path, bytes.NewReader(payload))
}
