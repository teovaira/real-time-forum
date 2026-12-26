package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"real-time-forum/internal/testutil"
)

func TestRegisterRoutesMountsRegistration(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	RegisterRoutes(mux, testutil.NewTestDB(t), func(int64) {})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, testutil.NewJSONRequest(t, http.MethodPost, "/api/register", validRegistration(), nil))

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
}
