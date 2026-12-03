package httpx

import "net/http"

// RegisterStaticRoutes serves the files in dir under /static/, which holds the
// scripts and styles the page loads.
func RegisterStaticRoutes(mux *http.ServeMux, dir string) {
}
