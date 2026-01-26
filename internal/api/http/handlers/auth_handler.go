package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"fruit-store-api/internal/api/http/handlers/dto"
	"fruit-store-api/internal/httpx"
	"fruit-store-api/internal/logger"
	"fruit-store-api/internal/services"
)

type AuthHandler struct {
	auth *services.AuthService
}

func NewAuthHandler(auth *services.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if r.Method != http.MethodPost {
		logger.Warn(ctx, "invalid_http_method",
			logger.String("method", r.Method),
			logger.String("expected", "POST"),
		)
		httpx.WriteError(w, http.StatusMethodNotAllowed, httpx.ErrCodeMethodNotAllowed, "method not allowed", nil)
		return
	}

	var req dto.LoginRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		logger.Debug(ctx, "invalid_json_body", logger.Any("error", err))
		httpx.WriteError(w, http.StatusBadRequest, httpx.ErrCodeValidation, "invalid json body", nil)
		return
	}

	if req.Username == "" || req.Password == "" {
		logger.Debug(ctx, "missing_required_fields",
			logger.Bool("username_empty", req.Username == ""),
			logger.Bool("password_empty", req.Password == ""),
		)
		httpx.WriteError(w, http.StatusBadRequest, httpx.ErrCodeValidation, "username and password are required", nil)
		return
	}

	logger.Debug(ctx, "login_attempt", logger.String("username", req.Username))

	token, exp, err := h.auth.Login(ctx, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			logger.Info(ctx, "login_failed_invalid_credentials", logger.String("username", req.Username))
			httpx.WriteError(w, http.StatusUnauthorized, httpx.ErrCodeUnauthorized, "invalid credentials", nil)
			return
		}
		logger.Error(ctx, "login_failed", logger.Any("error", err), logger.String("username", req.Username))
		httpx.WriteError(w, http.StatusInternalServerError, httpx.ErrCodeInternalServer, "internal server error", nil)
		return
	}

	logger.Info(ctx, "login_success", logger.String("username", req.Username))

	httpx.WriteSuccess(w, http.StatusOK, dto.LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   exp,
	})
}
