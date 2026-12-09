// Package testutil holds the helpers that tests across the repository share, so
// no package keeps its own copy: a temporary database, users and sessions to
// act as, and JSON requests and responses. Of this repository's packages it
// imports only database, models and clock, and never app, to keep import
// cycles out. The one limit: a test compiled into database, models or clock
// itself cannot import it, because testutil imports those packages. An
// external test package of theirs, such as models_test, can.
package testutil
