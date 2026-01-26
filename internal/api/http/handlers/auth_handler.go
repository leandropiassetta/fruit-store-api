package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"fruit-store-api/internal/api/http/handlers/dto"
	"fruit-store-api/internal/logger"
	"fruit-store-api/internal/services"
)

type AuthHandler struct {
	auth *services.AuthService
}

func NewAuthHandler(auth *services.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if r.Method != http.MethodPost {
		logger.Warn(ctx, "invalid_http_method",
			logger.String("method", r.Method),
			logger.String("expected", "POST"),
		)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req dto.LoginRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		logger.Debug(ctx, "invalid_json_body", logger.Any("error", err))
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json"})
		return
	}

	if req.Username == "" || req.Password == "" {
		logger.Debug(ctx, "missing_required_fields",
			logger.Bool("username_empty", req.Username == ""),
			logger.Bool("password_empty", req.Password == ""),
		)
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "username and password are required"})
		return
	}

	logger.Debug(ctx, "login_attempt", logger.String("username", req.Username))

	token, exp, err := h.auth.Login(ctx, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			logger.Info(ctx, "login_failed_invalid_credentials", logger.String("username", req.Username))
			writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "invalid credentials"})
			return
		}
		logger.Error(ctx, "login_failed", logger.Any("error", err), logger.String("username", req.Username))
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}

	logger.Info(ctx, "login_success", logger.String("username", req.Username))

	writeJSON(w, http.StatusOK, dto.LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   exp,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
