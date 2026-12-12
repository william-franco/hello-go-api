package app

import (
	"net/http"

	"github.com/william-franco/hello-go-api/internal/application"
	"github.com/william-franco/hello-go-api/internal/infrastructure/http/handler"
	"github.com/william-franco/hello-go-api/internal/infrastructure/http/router"
)

// BuildRouter wires dependencies and returns the HTTP handler.
func BuildRouter() http.Handler {
	helloSvc := application.NewHelloService()
	return router.New(router.Handlers{
		Health: &handler.HealthHandler{},
		Hello:  handler.NewHelloHandler(helloSvc),
	})
}