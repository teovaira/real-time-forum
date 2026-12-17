package httpx

import (
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
)

const (
	jsonMediaType      = "application/json"
	maxBodyBytes       = 1 << 20
	invalidBodyMessage = "request body is not valid"
)

// DecodeJSON reads the request body into dst. A false result means the error
// response is already written and the handler must only return. A body needs
// the Content-Type application/json, at most 1 MiB, no unknown fields and
// nothing after the JSON value. With SameSite=Strict cookies that is the CSRF
// defence: a plain HTML form from another site cannot send that content type.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	// Parsing, not comparing the raw header, lets "application/json;
	// charset=utf-8" through while a form's content type still fails.
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != jsonMediaType {
		WriteError(w, http.StatusBadRequest, CodeBadRequest, "content type must be "+jsonMediaType)
		return false
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	// A key the target has no field for is refused. That keeps a client from
	// setting a field only when dst is an input struct holding just the fields
	// the client may send; a model such as Post also has userId and likes.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		WriteError(w, http.StatusBadRequest, CodeBadRequest, invalidBodyMessage)
		return false
	}
	// Decode stops after one value, so bytes behind it would be ignored and
	// would never count towards the size limit. Only io.EOF means none are
	// left; decoder.More misses a stray closing brace and a read error.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		WriteError(w, http.StatusBadRequest, CodeBadRequest, invalidBodyMessage)
		return false
	}

	return true
}

// PathInt64 reads the named path value as an ID, so handlers parse IDs alike.
func PathInt64(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		// strconv's text quotes the client's input, so a handler could not send
		// it back as the error message.
		return 0, fmt.Errorf("%s must be an integer", name)
	}

	return id, nil
}

// QueryInt reads the named query parameter, using def when it is absent and
// checking it against lo and hi so a client cannot ask for an unbounded page.
func QueryInt(r *http.Request, name string, def, lo, hi int) (int, error) {
	if !r.URL.Query().Has(name) {
		return def, nil
	}

	value, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil {
		// strconv's text quotes the client's input, so a handler could not send
		// it back as the error message.
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	if value < lo || value > hi {
		return 0, fmt.Errorf("%s must be between %d and %d", name, lo, hi)
	}

	return value, nil
}
