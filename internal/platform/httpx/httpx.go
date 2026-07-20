package httpx

import (
	"encoding/json"
	"net/http"
)

// JSON writes data as a JSON response with the given status code.
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

// Error writes a JSON error body: {"error": msg}.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}

// FieldError is one validation failure. Shape matches the admin UI contract
// ({field, message}) used from Fase 2 onward.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError writes 422 with all field errors at once.
func ValidationError(w http.ResponseWriter, errs []FieldError) {
	JSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": errs})
}
