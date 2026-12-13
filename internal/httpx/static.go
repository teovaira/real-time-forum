package httpx

import "net/http"

// RegisterStaticRoutes serves the files in dir under /static/, which holds the
// scripts and styles the page loads.
func RegisterStaticRoutes(mux *http.ServeMux, dir string) {
	fileServer := http.FileServer(http.Dir(dir))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))
}
