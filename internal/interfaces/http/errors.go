package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"git.ninjainfosys.com/dcc/internal/domain/notice"
	"git.ninjainfosys.com/dcc/internal/infrastructure/logger"
	"git.ninjainfosys.com/dcc/internal/infrastructure/validation"
)

// ErrorResponse represents the structure of an HTTP error response
type ErrorResponse struct {
	Error   string                       `json:"error"`
	Code    string                       `json:"code"`
	Details []validation.ValidationError `json:"details,omitempty"`
}

// HandleError writes a structured error response to the HTTP client
func HandleError(w http.ResponseWriter, err error, log *logger.Logger) {
	var statusCode int
	var code string
	var message string
	var details []validation.ValidationError

	switch {
	case errors.Is(err, notice.ErrNoticeNotFound):
		statusCode = http.StatusNotFound
		code = "NOT_FOUND"
		message = "Notice not found"
	case errors.Is(err, notice.ErrInvalidNoticeID):
		statusCode = http.StatusBadRequest
		code = "INVALID_ID"
		message = "Invalid notice ID"
	case errors.Is(err, notice.ErrInvalidNoticeData):
		statusCode = http.StatusBadRequest
		code = "INVALID_DATA"
		message = "Invalid notice data"
	default:
		if validationErrs, ok := err.(validation.ValidationErrors); ok {
			statusCode = http.StatusBadRequest
			code = "VALIDATION_ERROR"
			message = "Validation failed"
			details = validationErrs
		} else {
			log.Error("Unhandled error", "error", err)
			statusCode = http.StatusInternalServerError
			code = "INTERNAL_ERROR"
			message = "Internal server error"
		}
	}

	response := ErrorResponse{
		Error:   message,
		Code:    code,
		Details: details,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// WriteJSON writes any JSON response with a given status code
func WriteJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}
