package domain

import "strings"

// Greet builds a greeting for name. Empty or whitespace-only name uses "World".
func Greet(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "World"
	}
	return "Hello, " + name + "!"
}