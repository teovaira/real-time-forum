package testutil

import "testing"

// AssertGolden fails the test unless v, marshalled to JSON, matches the golden
// file testdata/contracts/<name>.json at the repository root. The golden files
// are the shapes the Go and JavaScript sides agree on, so a Go change that
// alters a shared shape fails here before it can break the other side. The
// comparison is on decoded JSON, so whitespace and key order in a
// hand-written file never fail a test; only a different key or value does.
func AssertGolden(t *testing.T, name string, v any) {
	t.Helper()
	t.Fatal("AssertGolden: not implemented")
}
