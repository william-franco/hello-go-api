package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/william-franco/hello-go-api/internal/features/hello/dto"
	"github.com/william-franco/hello-go-api/internal/features/hello/service"
)

func newHelloTestRouter() http.Handler {
	svc := service.NewHelloService()
	h := NewHelloHandler(svc)
	r := chi.NewRouter()
	r.Get("/api/v1/hello", h.GetDefault)
	r.Get("/api/v1/hello/{name}", h.GetByName)
	return r
}

func TestHelloHandler_GetDefault(t *testing.T) {
	router := newHelloTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/hello", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body dto.HelloResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Message != "Hello, World!" {
		t.Fatalf("message = %q, want %q", body.Message, "Hello, World!")
	}
}

func TestHelloHandler_GetByName(t *testing.T) {
	router := newHelloTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/hello/Ana", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body dto.HelloResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Message != "Hello, Ana!" {
		t.Fatalf("message = %q, want %q", body.Message, "Hello, Ana!")
	}
}