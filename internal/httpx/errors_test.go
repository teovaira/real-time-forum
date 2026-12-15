package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"real-time-forum/internal/testutil"
)

func TestWriteErrorBodyMatchesGoldenEnvelope(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	WriteError(w, http.StatusNotFound, CodeNotFound, "post not found")

	testutil.AssertGolden(t, "error", testutil.DecodeBody[any](t, w))
}
