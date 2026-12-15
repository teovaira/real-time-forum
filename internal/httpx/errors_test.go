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

func TestWriteErrorSendsTheGivenStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status int
		code   ErrorCode
	}{
		{"bad request", http.StatusBadRequest, CodeBadRequest},
		{"unauthorized", http.StatusUnauthorized, CodeUnauthorized},
		{"not found", http.StatusNotFound, CodeNotFound},
		{"conflict", http.StatusConflict, CodeConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			w := httptest.NewRecorder()
			WriteError(w, tt.status, tt.code, "message")

			if w.Code != tt.status {
				t.Errorf("status = %d, want %d", w.Code, tt.status)
			}
		})
	}
}
