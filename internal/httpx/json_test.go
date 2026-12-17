package httpx

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"real-time-forum/internal/testutil"
)

func TestWriteJSONSendsStatusAndBody(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	WriteJSON(w, http.StatusCreated, map[string]int{"id": 7})

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusCreated)
	}
	var got map[string]int
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("body %q is not JSON: %v", w.Body.String(), err)
	}
	if got["id"] != 7 {
		t.Errorf("body = %v, want id 7", got)
	}
}

func TestWriteJSONAnswersAnInternalErrorWhenTheValueCannotBeEncoded(t *testing.T) {
	captureLog(t)

	w := httptest.NewRecorder()
	// JSON has no NaN, so encoding this value fails.
	WriteJSON(w, http.StatusOK, math.NaN())

	testutil.AssertError(t, w, http.StatusInternalServerError, CodeInternal)
}

func TestWriteJSONLogsWhyTheValueCannotBeEncoded(t *testing.T) {
	logged := captureLog(t)

	WriteJSON(httptest.NewRecorder(), http.StatusOK, math.NaN())

	for _, want := range []string{"encoding the response", "NaN"} {
		if !strings.Contains(logged.String(), want) {
			t.Errorf("log = %q, want it to contain %q", logged.String(), want)
		}
	}
}

func TestWriteJSONDeclaresJSONContentType(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	WriteJSON(w, http.StatusOK, map[string]int{"id": 7})

	// Result holds the headers as they were sent; w.Header() would also show
	// one set after WriteHeader, which a real server drops.
	if got, want := w.Result().Header.Get("Content-Type"), "application/json"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
}
