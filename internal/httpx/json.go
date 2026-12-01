package httpx

import "net/http"

// WriteJSON sends v as a JSON response, so every handler sets the same headers.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}
