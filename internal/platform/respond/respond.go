package respond

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Abhishek2095/interview/internal/platform/apperr"
	"github.com/Abhishek2095/interview/pkg/logger"
)

// JSON writes v as a JSON response with the given HTTP status code.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck // best-effort response write
}

// Error maps apperr types to HTTP status codes and writes a JSON error response.
// For unrecognized errors it logs the error and returns 500.
func Error(w http.ResponseWriter, err error, log logger.Logger) {
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		JSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, apperr.ErrValidation):
		JSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	default:
		log.Error("internal error", "error", err)
		JSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}
