package config

import (
	"os"
	"strings"
)

// IsDevelopment reports whether APP_ENV is development.
func IsDevelopment() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "development")
}