package testutil

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// NewJSONRequest builds a request to pass to a handler's ServeHTTP in a test,
// with body marshalled to JSON and declared as such, the one content type the
// handlers accept. A nil body sends none, as a GET has none; marshalling nil
// would send the text null. A non-nil cookie is attached, which is how a test
// acts as a logged-in user.
//
// It builds an incoming server request, which an http.Client refuses to send,
// so end-to-end tests against a live server build their own. A body that is
// not valid JSON cannot come out of marshalling; a test that needs one builds
// its request with httptest.NewRequest directly.
func NewJSONRequest(t *testing.T, method, path string, body any, cookie *http.Cookie) *http.Request {
	t.Helper()

	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshalling the request body: %v", err)
		}
		payload = bytes.NewReader(encoded)
	}

	req := httptest.NewRequest(method, path, payload)
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}

	return req
}

// DecodeBody decodes the JSON body a handler wrote to rec into a T, so a test
// asserts on typed values and not on raw text.
func DecodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var decoded T
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("decoding the response body %q: %v", rec.Body.String(), err)
	}

	return decoded
}
