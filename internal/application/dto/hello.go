package dto

// HelloResponse is the JSON body for hello endpoints.
type HelloResponse struct {
	Message string `json:"message" example:"Hello, World!"`
}