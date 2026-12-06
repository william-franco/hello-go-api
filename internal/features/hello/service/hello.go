package service

import "strings"

// HelloService builds greeting messages.
type HelloService struct{}

// NewHelloService returns a HelloService.
func NewHelloService() *HelloService {
	return &HelloService{}
}

// Greet returns a greeting for name. Empty name uses "World".
func (s *HelloService) Greet(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "World"
	}
	return "Hello, " + name + "!"
}