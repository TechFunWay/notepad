package cmd

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStripGatewayHeaders(t *testing.T) {
	handler := stripGatewayHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for name := range r.Header {
			t.Fatalf("direct request retained header %s", name)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	req.Header.Set("X-Trim-Userid", "1")
	req.Header.Set("X-Trim-Username", "forged")
	req.Header.Set("X-Trim-Isadmin", "true")
	req.Header.Set("X-Trim-Custom", "forged")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d", w.Code)
	}
}
