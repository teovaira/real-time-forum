// Package testutil holds the helpers that tests across the repository share, so
// no package keeps its own copy: a temporary database, users and sessions to
// act as, and JSON requests and responses. Of this repository's packages it
// imports only database, models and clock, and never app, so any package's
// tests can use it without an import cycle.
package testutil
