package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/william-franco/hello-go-api/internal/application"
	"github.com/william-franco/hello-go-api/internal/application/dto"
	"github.com/william-franco/hello-go-api/internal/infrastructure/http/httputil"
)

// HelloHandler serves hello endpoints.
type HelloHandler struct {
	svc *application.HelloService
}

// NewHelloHandler returns a HelloHandler.
func NewHelloHandler(svc *application.HelloService) *HelloHandler {
	return &HelloHandler{svc: svc}
}

// GetDefault handles GET /api/v1/hello.
//
// @Summary      Default greeting
// @Description  Returns Hello, World!
// @Tags         hello
// @Produce      json
// @Success      200  {object}  dto.HelloResponse
// @Router       /hello [get]
func (h *HelloHandler) GetDefault(w http.ResponseWriter, r *http.Request) {
	h.writeHello(w, "")
}

// GetByName handles GET /api/v1/hello/{name}.
//
// @Summary      Personalized greeting
// @Description  Returns a greeting for the given name
// @Tags         hello
// @Produce      json
// @Param        name  path  string  true  "Name to greet"
// @Success      200   {object}  dto.HelloResponse
// @Router       /hello/{name} [get]
func (h *HelloHandler) GetByName(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	h.writeHello(w, name)
}

func (h *HelloHandler) writeHello(w http.ResponseWriter, name string) {
	httputil.WriteJSON(w, http.StatusOK, dto.HelloResponse{Message: h.svc.Greet(name)})
}