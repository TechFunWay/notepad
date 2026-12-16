package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"notepad/fnos"
)

func TestDualEntryRouteIsolation(t *testing.T) {
	webDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<html>notepad</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	direct := Setup(t.TempDir(), webDir, fnos.Config{})
	gateway := Setup(t.TempDir(), webDir, fnos.Config{Enabled: true, Prefix: "/app/techfunway-notepad"})
	for _, tc := range []struct {
		name    string
		handler http.Handler
		path    string
		want    int
	}{
		{"direct root", direct, "/", http.StatusOK},
		{"direct health", direct, "/api/health", http.StatusOK},
		{"direct fnos login absent", direct, "/api/auth/fnos/login", http.StatusNotFound},
		{"direct fnos entry absent", direct, "/fnos-entry.html", http.StatusNotFound},
		{"direct unknown api", direct, "/api/not-a-route", http.StatusNotFound},
		{"direct gateway prefix blocked", direct, "/app/techfunway-notepad/api/health", http.StatusNotFound},
		{"gateway bare api blocked", gateway, "/api/health", http.StatusNotFound},
		{"gateway health", gateway, "/app/techfunway-notepad/api/health", http.StatusOK},
		{"gateway root", gateway, "/app/techfunway-notepad/", http.StatusOK},
		{"gateway outside blocked", gateway, "/admin", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.want {
				t.Fatalf("status=%d body=%s, want %d", w.Code, w.Body.String(), tc.want)
			}
		})
	}
}
