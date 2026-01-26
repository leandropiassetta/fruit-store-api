package httpx

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse representa um erro padronizado em JSON
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contém detalhes do erro
type ErrorDetail struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// SuccessResponse representa uma resposta de sucesso genérica
type SuccessResponse struct {
	Data interface{} `json:"data,omitempty"`
}

// WriteJSON escreve uma resposta JSON com status code
func WriteJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// WriteError escreve uma resposta de erro padronizada em JSON
func WriteError(w http.ResponseWriter, status int, code, message string, details interface{}) {
	resp := ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
	WriteJSON(w, status, resp)
}

// WriteSuccess escreve uma resposta de sucesso em JSON
func WriteSuccess(w http.ResponseWriter, status int, data interface{}) {
	resp := SuccessResponse{Data: data}
	WriteJSON(w, status, resp)
}

// Common error codes
const (
	ErrCodeValidation       = "VALIDATION_ERROR"
	ErrCodeUnauthorized     = "UNAUTHORIZED"
	ErrCodeForbidden        = "FORBIDDEN"
	ErrCodeNotFound         = "NOT_FOUND"
	ErrCodeConflict         = "CONFLICT"
	ErrCodeMethodNotAllowed = "METHOD_NOT_ALLOWED"
	ErrCodeInternalServer   = "INTERNAL_SERVER_ERROR"
)
