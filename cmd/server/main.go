// Package main is the forum server's entry point. It reads the configuration,
// opens the database, starts the chat hub and serves the handler that app
// builds.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"real-time-forum/internal/app"
	"real-time-forum/internal/chat"
	"real-time-forum/internal/database"
)

// lookupEnv returns the value of the environment variable named key, falling
// back to fallback when that variable is unset or empty. An empty value is
// treated as unset because an exported but blank PORT would otherwise build
// the listen address ":", binding an arbitrary free port instead of 8080.
func lookupEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// main exits with the error that stopped the server. Only main exits, because
// os.Exit skips deferred calls: run returns instead, so its defers still run.
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run serves until the server stops and returns why. index.html and the static
// files are read from the relative path "web", so the server runs from the
// repository root, as `make run` and the Docker image both do.
func run() error {
	port := lookupEnv("PORT", "8080")
	dbPath := lookupEnv("DB_PATH", "./forum.db")

	db, err := database.Connect(dbPath)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer db.Close()

	if err := database.Init(db); err != nil {
		return fmt.Errorf("initialize schema: %w", err)
	}

	hub := chat.NewHub()
	go hub.Run(context.Background())

	srv := newServer(":"+port, app.NewHandler(db, hub, "web"))

	log.Printf("listening on http://localhost:%s", port)
	return srv.ListenAndServe()
}

// readHeaderTimeout bounds how long a client may take to send its request
// headers. It is the only server timeout: a read or write timeout would also
// limit request bodies and responses, which nothing here needs.
const readHeaderTimeout = 5 * time.Second

// newServer builds the HTTP server, so its settings can be tested without
// opening a port.
func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: readHeaderTimeout}
}
