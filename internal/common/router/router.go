package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/hello-go-api/internal/common/config"
	appmiddleware "github.com/william-franco/hello-go-api/internal/common/middleware"
	healthhandler "github.com/william-franco/hello-go-api/internal/features/health/handler"
	hellohandler "github.com/william-franco/hello-go-api/internal/features/hello/handler"
	helloservice "github.com/william-franco/hello-go-api/internal/features/hello/service"

	_ "github.com/william-franco/hello-go-api/docs"
)

// New builds the HTTP router with all routes.
func New() http.Handler {
	helloSvc := helloservice.NewHelloService()
	healthH := healthhandler.NewHealthHandler()
	helloH := hellohandler.NewHelloHandler(helloSvc)

	r := chi.NewRouter()
	log := appmiddleware.NewLogger()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(appmiddleware.CORS())
	r.Use(appmiddleware.AccessLog(log))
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