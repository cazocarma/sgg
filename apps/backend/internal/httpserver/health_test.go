package httpserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"sgg-backend/internal/config"
)

func TestHealthOK(t *testing.T) {
	gin := New(config.Config{APIToken: "tok"}, nil)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	gin.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status got %d want 200", w.Code)
	}
	var body map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body["status"] != "ok" {
		t.Fatalf("body got %v", body)
	}
}

func TestPingRequiresToken(t *testing.T) {
	gin := New(config.Config{APIToken: "tok"}, nil)
	w := httptest.NewRecorder()
	gin.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("ping sin token got %d want 401", w.Code)
	}
}
