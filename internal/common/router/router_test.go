package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNew_Swagger_Development(t *testing.T) {
	t.Setenv("APP_ENV", "development")

	r := New()
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("swagger status = %d, want 200", rec.Code)
	}
}

func TestNew_Swagger_Production_NotExposed(t *testing.T) {
	t.Setenv("APP_ENV", "production")

	r := New()
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("swagger status = %d, want 404", rec.Code)
	}
}

func TestNew_Swagger_DefaultEnv_NotExposed(t *testing.T) {
	t.Setenv("APP_ENV", "")

	r := New()
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("swagger status = %d, want 404", rec.Code)
	}
}