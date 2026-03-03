package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/dhanush0x96c/desafio/internal/api"
)

// Health handles GET /health and returns the service health status.
func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(api.HealthResponse{Status: api.Ok})
}
