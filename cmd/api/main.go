package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	appmiddleware "github.com/william-franco/hello-go-api/internal/common/middleware"
	"github.com/william-franco/hello-go-api/internal/common/router"
)

// @title           Hello Go API
// @version         1.0
// @description     Minimal REST API with health and hello endpoints.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    https://github.com/william-franco/hello-go-api

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8090
// @BasePath  /api/v1
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	logger := appmiddleware.NewLogger()
	logger.Info("server start", slog.String("addr", addr))
	if err := http.ListenAndServe(addr, router.New()); err != nil {
		logger.Error("server stopped", slog.Any("err", err))
		os.Exit(1)
	}
}