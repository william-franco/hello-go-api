package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func TestAccessLog_JSON(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(AccessLog(log))
	r.Get("/api/v1/hello", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/hello", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	line := strings.TrimSpace(buf.String())
	var entry map[string]any
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("json log: %v, line=%q", err, line)
	}
	if entry["msg"] != "access" {
		t.Fatalf("msg = %v", entry["msg"])
	}
	if entry["path"] != "/api/v1/hello" {
		t.Fatalf("path = %v", entry["path"])
	}
	status, ok := entry["status"].(float64)
	if !ok || int(status) != http.StatusOK {
		t.Fatalf("status = %v", entry["status"])
	}
}