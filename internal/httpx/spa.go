package httpx

import "net/http"

// SPAHandler serves the single page at the root and answers unknown API paths
// with a JSON 404, so API clients never receive HTML.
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
