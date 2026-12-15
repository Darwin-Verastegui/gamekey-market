// Package web contains helpers shared by all HTTP handlers: JSON responses
// and the consistent error shape agreed in SPEC §7.
package web

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// ErrorResponse is the single error shape used by the whole API:
//
//	{ "error": { "code": "...", "message": "..." } }
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteJSON writes v as JSON with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		// The response is already partially written; log instead of panicking.
		slog.Error("encode json response", "error", err)
	}
}

// WriteError writes an error using the standard error shape.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, ErrorResponse{Error: ErrorBody{Code: code, Message: message}})
}
