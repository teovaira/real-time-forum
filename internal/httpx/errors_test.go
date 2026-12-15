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

func TestWriteValidationErrorBodyMatchesGoldenEnvelope(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	WriteValidationError(w, map[string]string{
		"nickname": "must be 3 to 20 letters, digits or underscores",
		"password": "must be 8 to 72 bytes",
	})

	testutil.AssertGolden(t, "error-validation", testutil.DecodeBody[any](t, w))
}

func TestWriteValidationErrorSendsUnprocessableEntity(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	WriteValidationError(w, map[string]string{"nickname": "required"})

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want %d", w.Code, http.StatusUnprocessableEntity)
	}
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
