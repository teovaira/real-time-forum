package main

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Started from the wrong folder, the server would listen and answer 404 for
// every page, so it has to refuse and say which file it looked for.
func TestRunFailsWithoutTheIndexPage(t *testing.T) {
	// Tests run in this package's folder, where there is no web/index.html.
	// The invalid port makes run return instead of serving if the check is gone.
	t.Setenv("PORT", "-1")
	t.Setenv("DB_PATH", filepath.Join(t.TempDir(), "forum.db"))

	err := run()

	if err == nil || !strings.Contains(err.Error(), "web/index.html") {
		t.Errorf("run() error = %v, want one naming web/index.html", err)
	}
}

func TestRunCreatesNoDatabaseWithoutTheIndexPage(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "forum.db")
	t.Setenv("PORT", "-1")
	t.Setenv("DB_PATH", dbPath)

	if err := run(); err == nil {
		t.Fatal("run() error = nil, want a refusal to start")
	}

	if _, err := os.Stat(dbPath); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stat database error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestLookupEnv(t *testing.T) {
	t.Run("returns the fallback when the variable is unset", func(t *testing.T) {
		if got := lookupEnv("FORUM_TEST_UNSET", "8080"); got != "8080" {
			t.Errorf("lookupEnv() = %q, want %q", got, "8080")
		}
	})

	t.Run("returns the environment value when it is set", func(t *testing.T) {
		t.Setenv("FORUM_TEST_PORT", "9999")

		if got := lookupEnv("FORUM_TEST_PORT", "8080"); got != "9999" {
			t.Errorf("lookupEnv() = %q, want %q", got, "9999")
		}
	})

	// An exported but blank PORT would otherwise build the listen address
	// ":" and bind an arbitrary free port instead of the intended one.
	t.Run("returns the fallback when the variable is set but empty", func(t *testing.T) {
		t.Setenv("FORUM_TEST_EMPTY", "")

		if got := lookupEnv("FORUM_TEST_EMPTY", "8080"); got != "8080" {
			t.Errorf("lookupEnv() = %q, want %q", got, "8080")
		}
	})
}

// Without a header timeout, a client that sends its headers one byte at a time
// holds a connection open for as long as it likes.
func TestNewServerSetsReadHeaderTimeout(t *testing.T) {
	t.Parallel()

	srv := newServer(":0", http.NotFoundHandler())

	if srv.ReadHeaderTimeout <= 0 {
		t.Errorf("ReadHeaderTimeout = %v, want a positive duration", srv.ReadHeaderTimeout)
	}
}
