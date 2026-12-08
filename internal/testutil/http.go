package testutil

import (
	"net/http"
	"testing"
)

// NewJSONRequest builds a request to pass to a handler's ServeHTTP in a test.
// A non-nil body is marshalled to JSON; a nil body sends none. A non-nil
// cookie is attached, which is how a test acts as a logged-in user.
//
// It builds an incoming server request, which an http.Client refuses to send,
// so end-to-end tests against a live server build their own. A body that is
// not valid JSON cannot come out of marshalling; a test that needs one builds
// its request with httptest.NewRequest directly.
func NewJSONRequest(t *testing.T, method, path string, body any, cookie *http.Cookie) *http.Request {
	t.Helper()

	t.Fatal("not implemented")
	return nil
}
