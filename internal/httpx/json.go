package httpx

import (
	"encoding/json"
	"net/http"
)

// WriteJSON sends v as a JSON response, so every handler sets the same headers.
// A v that JSON cannot represent is logged and answered with a 500.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	// Encoding comes before the status, which can be sent only once: a failure
	// here can still become a 500.
	body, err := json.Marshal(v)
	if err != nil {
		// This calls WriteJSON again, but only once: the error envelope holds
		// nothing but strings, which always encode.
		WriteInternal(w, err, "encoding the response")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// A failed write means the client has gone away, so nobody is left to tell.
	_, _ = w.Write(body)
}
