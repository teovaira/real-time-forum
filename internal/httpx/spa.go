package httpx

import (
	"net/http"
	"strings"
)

const (
	apiPrefix       = "/api/"
	notFoundMessage = "not found"
)

// SPAHandler serves the single page to GET and HEAD at the root. A request
// under /api/ that no other route matched gets the not_found error envelope,
// because the client parses every failure there as JSON. Any other request
// gets a plain 404, so a mistyped path never receives HTML as if it had worked.
func SPAHandler(indexPath string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The client reads every failure under /api/ as the error envelope, so
		// a plain-text 404 would break its JSON parsing.
		if strings.HasPrefix(r.URL.Path, apiPrefix) {
			WriteError(w, http.StatusNotFound, CodeNotFound, notFoundMessage)
			return
		}
		reading := r.Method == http.MethodGet || r.Method == http.MethodHead
		if !reading || r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, indexPath)
	})
}
