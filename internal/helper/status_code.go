package helper

import (
	"encoding/json"
	"net/http"
)

// Standard HTTP status codes used across API responses.
const (
	StatusOK                  = http.StatusOK                  // 200
	StatusCreated             = http.StatusCreated             // 201
	StatusNoContent           = http.StatusNoContent           // 204
	StatusBadRequest          = http.StatusBadRequest          // 400
	StatusUnauthorized        = http.StatusUnauthorized        // 401
	StatusForbidden           = http.StatusForbidden           // 403
	StatusNotFound            = http.StatusNotFound            // 404
	StatusMethodNotAllowed    = http.StatusMethodNotAllowed    // 405
	StatusConflict            = http.StatusConflict            // 409
	StatusUnprocessableEntity = http.StatusUnprocessableEntity // 422
	StatusTooManyRequests     = http.StatusTooManyRequests     // 429
	StatusInternalServerError = http.StatusInternalServerError // 500
	StatusBadGateway          = http.StatusBadGateway          // 502
	StatusServiceUnavailable  = http.StatusServiceUnavailable  // 503
)

// APIResponse is the standard JSON envelope returned to clients.
// Timestamp is always serialized in UTC+7 (WIBTime).
type APIResponse struct {
	Success    bool          `json:"success"`
	StatusCode int           `json:"status_code"`
	Status     string        `json:"status"`
	Message    string        `json:"message"`
	Data       any           `json:"data,omitempty"`
	Error      *ErrorPayload `json:"error,omitempty"`
	Timestamp  WIBTime       `json:"timestamp"`
}

// ErrorPayload provides clear, client-safe error details.
type ErrorPayload struct {
	Category string `json:"category"`
	Endpoint string `json:"endpoint,omitempty"`
	Detail   any    `json:"detail,omitempty"`
}

// StatusLabel returns a human-readable label for common HTTP status codes.
func StatusLabel(code int) string {
	switch code {
	case StatusOK:
		return "OK"
	case StatusCreated:
		return "CREATED"
	case StatusNoContent:
		return "NO_CONTENT"
	case StatusBadRequest:
		return "BAD_REQUEST"
	case StatusUnauthorized:
		return "UNAUTHORIZED"
	case StatusForbidden:
		return "FORBIDDEN"
	case StatusNotFound:
		return "NOT_FOUND"
	case StatusMethodNotAllowed:
		return "METHOD_NOT_ALLOWED"
	case StatusConflict:
		return "CONFLICT"
	case StatusUnprocessableEntity:
		return "UNPROCESSABLE_ENTITY"
	case StatusTooManyRequests:
		return "TOO_MANY_REQUESTS"
	case StatusInternalServerError:
		return "INTERNAL_SERVER_ERROR"
	case StatusBadGateway:
		return "BAD_GATEWAY"
	case StatusServiceUnavailable:
		return "SERVICE_UNAVAILABLE"
	default:
		if text := http.StatusText(code); text != "" {
			return text
		}
		return "UNKNOWN_STATUS"
	}
}

// WriteJSON writes an arbitrary payload as JSON with the given HTTP status code.
func WriteJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

// RespondSuccess sends a 200 OK JSON response with UTC+7 timestamp.
func RespondSuccess(w http.ResponseWriter, message string, data any) {
	WriteJSON(w, StatusOK, APIResponse{
		Success:    true,
		StatusCode: StatusOK,
		Status:     StatusLabel(StatusOK),
		Message:    message,
		Data:       data,
		Timestamp:  NowWIBTime(),
	})
}

// RespondCreated sends a 201 Created JSON response with UTC+7 timestamp.
func RespondCreated(w http.ResponseWriter, message string, data any) {
	WriteJSON(w, StatusCreated, APIResponse{
		Success:    true,
		StatusCode: StatusCreated,
		Status:     StatusLabel(StatusCreated),
		Message:    message,
		Data:       data,
		Timestamp:  NowWIBTime(),
	})
}

// RespondError sends a structured error response for any status code (400, 403, 404, 422, 500, etc.).
func RespondError(w http.ResponseWriter, statusCode int, category, message, endpoint string, detail any) {
	WriteJSON(w, statusCode, APIResponse{
		Success:    false,
		StatusCode: statusCode,
		Status:     StatusLabel(statusCode),
		Message:    message,
		Error: &ErrorPayload{
			Category: category,
			Endpoint: endpoint,
			Detail:   detail,
		},
		Timestamp: NowWIBTime(),
	})
}

// Shortcut helpers for common client/server error status codes.

func BadRequest(w http.ResponseWriter, message, endpoint string, detail any) {
	RespondError(w, StatusBadRequest, string(ErrCategoryBadRequest), message, endpoint, detail)
}

func Unauthorized(w http.ResponseWriter, message, endpoint string) {
	RespondError(w, StatusUnauthorized, string(ErrCategoryUnauthorized), message, endpoint, nil)
}

func Forbidden(w http.ResponseWriter, message, endpoint string) {
	RespondError(w, StatusForbidden, string(ErrCategoryForbidden), message, endpoint, nil)
}

func NotFound(w http.ResponseWriter, message, endpoint string) {
	RespondError(w, StatusNotFound, string(ErrCategoryNotFound), message, endpoint, nil)
}

func Conflict(w http.ResponseWriter, message, endpoint string, detail any) {
	RespondError(w, StatusConflict, string(ErrCategoryDatabase), message, endpoint, detail)
}

func UnprocessableEntity(w http.ResponseWriter, message, endpoint string, detail any) {
	RespondError(w, StatusUnprocessableEntity, string(ErrCategoryValidation), message, endpoint, detail)
}

func TooManyRequests(w http.ResponseWriter, message, endpoint string) {
	RespondError(w, StatusTooManyRequests, string(ErrCategoryRateLimit), message, endpoint, nil)
}

func InternalServerError(w http.ResponseWriter, message, endpoint string) {
	RespondError(w, StatusInternalServerError, string(ErrCategoryRuntime), message, endpoint, nil)
}
