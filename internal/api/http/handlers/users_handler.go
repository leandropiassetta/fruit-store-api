package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"fruit-store-api/internal/api/http/handlers/dto"
	"fruit-store-api/internal/domain"
	"fruit-store-api/internal/httpx"
	"fruit-store-api/internal/logger"
	"fruit-store-api/internal/services"
)

type UsersHandler struct {
	service *services.UserService
}

func NewUsersHandler(s *services.UserService) *UsersHandler {
	return &UsersHandler{service: s}
}

// POST /users (admin)
func (h *UsersHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req dto.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Debug(ctx, "invalid_user_body", logger.Any("error", err))
		httpx.WriteError(w, http.StatusBadRequest, httpx.ErrCodeValidation, "invalid request body", nil)
		return
	}

	logger.Debug(ctx, "creating_user", logger.String("username", req.Username), logger.String("role", req.Role))

	u, err := h.service.Create(ctx, req.Username, req.Password, domain.Role(req.Role))
	if err != nil {
		logger.Warn(ctx, "user_creation_failed", logger.String("username", req.Username), logger.Any("error", err))

		// Validation errors (bad request)
		if errors.Is(err, services.ErrInvalidUsername) ||
			errors.Is(err, services.ErrInvalidPassword) ||
			errors.Is(err, services.ErrInvalidRole) {
			httpx.WriteError(w, http.StatusBadRequest, httpx.ErrCodeValidation, "invalid request parameters", nil)
			return
		}

		// Conflict errors (duplicate resource)
		if errors.Is(err, services.ErrUserAlreadyExists) {
			httpx.WriteError(w, http.StatusConflict, httpx.ErrCodeConflict, "username already exists", nil)
			return
		}

		// Infrastructure errors (server error)
		if errors.Is(err, services.ErrHashingFailed) {
			httpx.WriteError(w, http.StatusInternalServerError, httpx.ErrCodeInternalServer, "internal server error", nil)
			return
		}

		// Generic server error for any other DB/persistence errors
		httpx.WriteError(w, http.StatusInternalServerError, httpx.ErrCodeInternalServer, "internal server error", nil)
		return
	}

	logger.Info(ctx, "user_created", logger.String("user_id", u.ID), logger.String("username", u.Username), logger.String("role", string(u.Role)))

	httpx.WriteSuccess(w, http.StatusCreated, dto.UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		Role:      string(u.Role),
		CreatedAt: u.CreatedAt.Format(time.RFC3339),
		UpdatedAt: u.UpdatedAt.Format(time.RFC3339),
	})
}

// GET /users (admin)
func (h *UsersHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	logger.Debug(ctx, "listing_users")

	users, err := h.service.List(ctx)
	if err != nil {
		logger.Error(ctx, "user_list_failed", logger.Any("error", err))
		httpx.WriteError(w, http.StatusInternalServerError, httpx.ErrCodeInternalServer, "internal server error", nil)
		return
	}

	logger.Debug(ctx, "users_listed", logger.Int("total", len(users)))

	resp := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, dto.UserResponse{
			ID:        u.ID,
			Username:  u.Username,
			Role:      string(u.Role),
			CreatedAt: u.CreatedAt.Format(time.RFC3339),
			UpdatedAt: u.UpdatedAt.Format(time.RFC3339),
		})
	}

	httpx.WriteSuccess(w, http.StatusOK, resp)
}
