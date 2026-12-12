package application

import "github.com/william-franco/hello-go-api/internal/domain"

// HelloService handles greeting use cases.
type HelloService struct{}

// NewHelloService returns a HelloService.
func NewHelloService() *HelloService {
	return &HelloService{}
}

// Greet returns a greeting for name.
func (s *HelloService) Greet(name string) string {
	return domain.Greet(name)
}