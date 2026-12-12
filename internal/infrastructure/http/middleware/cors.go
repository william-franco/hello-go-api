package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/cors"

	"github.com/william-franco/hello-go-api/internal/infrastructure/config"
)

func parseOrigins(s string) []string {
	parts := strings.Split(s, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			origins = append(origins, p)
		}
	}
	return origins
}

// CORS returns Chi CORS middleware based on APP_ENV and CORS_ALLOWED_ORIGINS.
func CORS() func(http.Handler) http.Handler {
	allowedMethods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	allowedHeaders := []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"}

	if config.IsDevelopment() {
		return cors.Handler(cors.Options{
			AllowedOrigins:   []string{"*"},
			AllowedMethods:   allowedMethods,
			AllowedHeaders:   allowedHeaders,
			AllowCredentials: false,
			MaxAge:           300,
		})
	}

	return cors.Handler(cors.Options{
		AllowedOrigins:   parseOrigins(os.Getenv("CORS_ALLOWED_ORIGINS")),
		AllowedMethods:   allowedMethods,
		AllowedHeaders:   allowedHeaders,
		AllowCredentials: false,
		MaxAge:           300,
	})
}