package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/hello-go-api/internal/infrastructure/config"
	"github.com/william-franco/hello-go-api/internal/infrastructure/http/handler"
	appmiddleware "github.com/william-franco/hello-go-api/internal/infrastructure/http/middleware"

	_ "github.com/william-franco/hello-go-api/docs"
)

// Handlers groups HTTP handlers for routing.
type Handlers struct {
	Health *handler.HealthHandler
	Hello  *handler.HelloHandler
}

// New builds the HTTP router from pre-wired handlers.
func New(h Handlers) http.Handler {
	r := chi.NewRouter()
	log := appmiddleware.NewLogger()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(appmiddleware.CORS())
	r.Use(appmiddleware.AccessLog(log))
	r.Use(middleware.Recoverer)

	r.Get("/health", h.Health.Get)
	if config.IsDevelopment() {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/hello", h.Hello.GetDefault)
		r.Get("/hello/{name}", h.Hello.GetByName)
	})

	return r
}