package httpx

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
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

// captureLog redirects the standard logger into the returned buffer until the
// test ends. The logger is global, so a test that uses it must not be parallel.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(previous) })

	return &buf
}

func TestWriteInternalSendsAnInternalErrorEnvelope(t *testing.T) {
	captureLog(t)

	w := httptest.NewRecorder()
	WriteInternal(w, errors.New("disk on fire"), "listing posts")

	testutil.AssertError(t, w, http.StatusInternalServerError, CodeInternal)
}

func TestWriteInternalKeepsTheErrorOutOfTheResponse(t *testing.T) {
	captureLog(t)

	w := httptest.NewRecorder()
	WriteInternal(w, errors.New("disk on fire"), "listing posts")

	for _, secret := range []string{"disk on fire", "listing posts"} {
		if strings.Contains(w.Body.String(), secret) {
			t.Errorf("body = %q, must not contain %q", w.Body.String(), secret)
		}
	}
}

func TestWriteInternalLogsTheErrorAndItsContext(t *testing.T) {
	logged := captureLog(t)

	WriteInternal(httptest.NewRecorder(), errors.New("disk on fire"), "listing posts")

	for _, want := range []string{"disk on fire", "listing posts"} {
		if !strings.Contains(logged.String(), want) {
			t.Errorf("log = %q, want it to contain %q", logged.String(), want)
		}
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
