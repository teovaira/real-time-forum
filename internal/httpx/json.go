package httpx

import (
	"encoding/json"
	"net/http"
)

// WriteJSON sends v as a JSON response, so every handler sets the same headers.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status line is already sent, so a failed write cannot become another
	// response: the client has gone away and there is nobody to tell.
	_ = json.NewEncoder(w).Encode(v)
}
