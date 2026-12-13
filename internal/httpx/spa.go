package httpx

import "net/http"

// SPAHandler serves the single page to GET and HEAD at the root. It answers
// every other request with a 404, so a mistyped path never receives HTML as if
// it had worked.
func SPAHandler(indexPath string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reading := r.Method == http.MethodGet || r.Method == http.MethodHead
		if !reading || r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, indexPath)
	})
}
