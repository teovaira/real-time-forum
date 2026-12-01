package httpx

import (
	"errors"
	"net/http"
)

// DecodeJSON reads the request body into dst. A false result means the error
// response is already written and the handler must only return. Requiring a
// JSON content type is also part of the CSRF defence.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	return false
}

// PathInt64 reads the named path value as an ID, so handlers parse IDs alike.
func PathInt64(r *http.Request, name string) (int64, error) {
	return 0, errors.New("not implemented")
}

// QueryInt reads the named query parameter, using def when it is absent and
// keeping the result within min and max so a client cannot ask for an
// unbounded page.
func QueryInt(r *http.Request, name string, def, min, max int) (int, error) {
	return 0, errors.New("not implemented")
}
