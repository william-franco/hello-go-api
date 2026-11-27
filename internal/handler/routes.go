package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/hello-go-api/internal/config"
	applog "github.com/william-franco/hello-go-api/internal/middleware"
	"github.com/william-franco/hello-go-api/internal/service"

	_ "github.com/william-franco/hello-go-api/docs"
)

// NewRouter builds the HTTP router with all routes.
func NewRouter() http.Handler {
	helloSvc := service.NewHelloService()
	healthH := NewHealthHandler()
	helloH := NewHelloHandler(helloSvc)

	r := chi.NewRouter()
	log := applog.NewLogger()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(applog.CORS())
	r.Use(applog.AccessLog(log))
	r.Use(middleware.Recoverer)

	r.Get("/health", healthH.Get)
	if config.IsDevelopment() {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/hello", helloH.GetDefault)
		r.Get("/hello/{name}", helloH.GetByName)
	})

	return r
}