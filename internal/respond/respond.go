package respond

import (
	"encoding/json"
	"net/http"

	"github.com/dhanush0x96c/desafio/internal/api"
)

// JSON writes v as a JSON response with the given status code.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Error writes a standardised ErrorResponse with the given status, code, and message.
func Error(w http.ResponseWriter, status int, code string, message string) {
	JSON(w, status, api.ErrorResponse{
		Code:    code,
		Message: message,
	})
}

// ValidationError writes a 400 Bad Request with field-level details.
func ValidationError(w http.ResponseWriter, details map[string]any) {
	JSON(w, http.StatusBadRequest, api.ErrorResponse{
		Code:    "validation_error",
		Message: "Request validation failed",
		Details: &details,
	})
}
