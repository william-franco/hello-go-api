package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewRouter_Swagger_Development(t *testing.T) {
	t.Setenv("APP_ENV", "development")

	r := NewRouter()
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("swagger status = %d, want 200", rec.Code)
	}
}

func TestNewRouter_Swagger_Production_NotExposed(t *testing.T) {
	t.Setenv("APP_ENV", "production")

	r := NewRouter()
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("swagger status = %d, want 404", rec.Code)
	}
}

func TestNewRouter_Swagger_DefaultEnv_NotExposed(t *testing.T) {
	t.Setenv("APP_ENV", "")

	r := NewRouter()
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("swagger status = %d, want 404", rec.Code)
	}
}