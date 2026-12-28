package response

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

// ProblemDetails represents an RFC 7807 Problem Details response
type ProblemDetails struct {
	Type     string         `json:"type"`
	Title    string         `json:"title"`
	Status   int            `json:"status"`
	Detail   string         `json:"detail,omitempty"`
	Instance string         `json:"instance"`
	TraceID  string         `json:"trace_id,omitempty"`
	Errors   map[string]any `json:"errors,omitempty"`
}

// JSON writes a JSON response
func JSON(w http.ResponseWriter, r *http.Request, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", middleware.GetReqID(r.Context()))
	w.WriteHeader(status)

	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// Error writes an RFC 7807 Problem Details error response
func Error(w http.ResponseWriter, r *http.Request, status int, errorType string, detail string, errors map[string]any) {
	problemType := "https://api.chainflowtrading.com/problems/" + errorType

	problem := ProblemDetails{
		Type:     problemType,
		Title:    http.StatusText(status),
		Status:   status,
		Detail:   detail,
		Instance: r.URL.Path,
		TraceID:  middleware.GetReqID(r.Context()),
		Errors:   errors,
	}

	JSON(w, r, status, problem)
}

// Created writes a 201 Created response with Location header
func Created(w http.ResponseWriter, r *http.Request, location string, data any) {
	w.Header().Set("Location", location)
	JSON(w, r, http.StatusCreated, data)
}

// NoContent writes a 204 No Content response
func NoContent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Request-ID", middleware.GetReqID(r.Context()))
	w.WriteHeader(http.StatusNoContent)
}

// BadRequest writes a 400 Bad Request error
func BadRequest(w http.ResponseWriter, r *http.Request, detail string, errors map[string]any) {
	Error(w, r, http.StatusBadRequest, "bad_request", detail, errors)
}

// Unauthorized writes a 401 Unauthorized error
func Unauthorized(w http.ResponseWriter, r *http.Request, detail string) {
	Error(w, r, http.StatusUnauthorized, "unauthorized", detail, nil)
}

// Forbidden writes a 403 Forbidden error
func Forbidden(w http.ResponseWriter, r *http.Request, detail string) {
	Error(w, r, http.StatusForbidden, "forbidden", detail, nil)
}

// NotFound writes a 404 Not Found error
func NotFound(w http.ResponseWriter, r *http.Request, detail string) {
	Error(w, r, http.StatusNotFound, "not_found", detail, nil)
}

// Conflict writes a 409 Conflict error
func Conflict(w http.ResponseWriter, r *http.Request, detail string) {
	Error(w, r, http.StatusConflict, "conflict", detail, nil)
}

// InternalServerError writes a 500 Internal Server Error
func InternalServerError(w http.ResponseWriter, r *http.Request, detail string) {
	Error(w, r, http.StatusInternalServerError, "internal_server_error", detail, nil)
}
