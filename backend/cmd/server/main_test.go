package main

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewHandlerRoutes(t *testing.T) {
	static := t.TempDir()
	if err := os.WriteFile(filepath.Join(static, "index.html"), []byte("frontend"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		staticDir string
		path      string
		status    int
		body      string
	}{
		{"API without frontend", "", "/api/v1/health", http.StatusOK, `"ok"`},
		{"no frontend configured", "", "/", http.StatusNotFound, "not_found"},
		{"API with frontend", static, "/api/v1/health", http.StatusOK, `"ok"`},
		{"unknown API path stays JSON", static, "/api/nope", http.StatusNotFound, "not_found"},
		{"frontend", static, "/", http.StatusOK, "frontend"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			newHandler(slog.New(slog.DiscardHandler), tt.staticDir).ServeHTTP(response, request)

			if response.Code != tt.status || !strings.Contains(response.Body.String(), tt.body) {
				t.Errorf("GET %s = %d %q, want %d containing %q", tt.path, response.Code, response.Body, tt.status, tt.body)
			}
		})
	}
}
