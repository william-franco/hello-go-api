package dto

// HealthResponse is the JSON body for GET /health.
type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

// HelloResponse is the JSON body for hello endpoints.
type HelloResponse struct {
	Message string `json:"message" example:"Hello, World!"`
}