package httpx

import (
	"encoding/json"
	"net/http"
)

// WriteJSON sends v as a JSON response, so every handler sets the same headers.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status line is already sent, so a failed Encode cannot become another
	// response. It fails when the client has gone away, or before writing
	// anything when v holds a value JSON cannot represent, such as a channel;
	// callers pass plain structs, maps and slices, which never do.
	_ = json.NewEncoder(w).Encode(v)
}
