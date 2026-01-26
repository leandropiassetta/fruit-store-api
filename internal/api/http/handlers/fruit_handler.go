package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	postgresrepo "fruit-store-api/internal/adapters/repositories/postgres"
	"fruit-store-api/internal/api/http/handlers/dto"
	"fruit-store-api/internal/domain"
	"fruit-store-api/internal/httpx"
	"fruit-store-api/internal/logger"
	"fruit-store-api/internal/services"
)

type FruitHandler struct {
	service *services.FruitService
}

func NewFruitHandler(s *services.FruitService) *FruitHandler {
	return &FruitHandler{service: s}
}

// POST /fruits (admin)
func (h *FruitHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req dto.CreateFruitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Debug(ctx, "invalid_fruit_body", logger.Any("error", err))
		httpx.WriteError(w, http.StatusBadRequest, httpx.ErrCodeValidation, "invalid request body", nil)
		return
	}

	f := &domain.Fruit{
		ID:              uuid.NewString(),
		Name:            req.Name,
		Price:           req.Price,
		QuantityInStock: req.QuantityInStock,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}

	logger.Debug(ctx, "creating_fruit", logger.String("name", f.Name), logger.Any("price", f.Price), logger.Int("quantity", f.QuantityInStock))

	if err := h.service.Create(ctx, f); err != nil {
		// Check if it's a validation error from domain.Fruit.Validate()
		if isValidationError(err) {
			logger.Debug(ctx, "fruit_validation_failed", logger.String("fruit_id", f.ID), logger.String("name", f.Name), logger.Any("error", err))
			httpx.WriteError(w, http.StatusBadRequest, httpx.ErrCodeValidation, err.Error(), nil)
			return
		}
		// Otherwise, it's an infrastructure error
		logger.Error(ctx, "fruit_creation_failed", logger.String("fruit_id", f.ID), logger.String("name", f.Name), logger.Any("error", err))
		httpx.WriteError(w, http.StatusInternalServerError, httpx.ErrCodeInternalServer, "internal server error", nil)
		return
	}

	logger.Info(ctx, "fruit_created", logger.String("fruit_id", f.ID), logger.String("name", f.Name))

	// Set Location header (REST best practice)
	w.Header().Set("Location", "/fruits/"+f.ID)

	// Return created resource
	httpx.WriteSuccess(w, http.StatusCreated, dto.FruitResponse{
		ID:              f.ID,
		Name:            f.Name,
		Price:           f.Price,
		QuantityInStock: f.QuantityInStock,
		CreatedAt:       f.CreatedAt,
		UpdatedAt:       f.UpdatedAt,
	})
}

// GET /fruits (admin, user) — com cache
func (h *FruitHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	logger.Debug(ctx, "listing_fruits")

	fruits, err := h.service.List(ctx)
	if err != nil {
		logger.Error(ctx, "fruit_list_failed", logger.Any("error", err))
		httpx.WriteError(w, http.StatusInternalServerError, httpx.ErrCodeInternalServer, "internal server error", nil)
		return
	}

	logger.Debug(ctx, "fruits_listed", logger.Int("total", len(fruits)))

	resp := make([]dto.FruitResponse, 0, len(fruits))
	for _, f := range fruits {
		resp = append(resp, dto.FruitResponse{
			ID:              f.ID,
			Name:            f.Name,
			Price:           f.Price,
			QuantityInStock: f.QuantityInStock,
			CreatedAt:       f.CreatedAt,
			UpdatedAt:       f.UpdatedAt,
		})
	}

	httpx.WriteSuccess(w, http.StatusOK, resp)
}

// GET /fruits/{id} (admin, user)
func (h *FruitHandler) GetByID(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()

	logger.Debug(ctx, "getting_fruit", logger.String("fruit_id", id))

	f, err := h.service.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, postgresrepo.ErrNotFound) {
			logger.Debug(ctx, "fruit_not_found", logger.String("fruit_id", id))
			httpx.WriteError(w, http.StatusNotFound, httpx.ErrCodeNotFound, "fruit not found", nil)
			return
		}
		logger.Error(ctx, "get_fruit_failed", logger.String("fruit_id", id), logger.Any("error", err))
		httpx.WriteError(w, http.StatusInternalServerError, httpx.ErrCodeInternalServer, "internal server error", nil)
		return
	}

	logger.Debug(ctx, "fruit_retrieved", logger.String("fruit_id", id), logger.String("name", f.Name))

	resp := dto.FruitResponse{
		ID:              f.ID,
		Name:            f.Name,
		Price:           f.Price,
		QuantityInStock: f.QuantityInStock,
		CreatedAt:       f.CreatedAt,
		UpdatedAt:       f.UpdatedAt,
	}

	httpx.WriteSuccess(w, http.StatusOK, resp)
}

// PUT /fruits/{id} (admin)
func (h *FruitHandler) Update(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()

	var req dto.UpdateFruitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Debug(ctx, "invalid_fruit_update_body", logger.String("fruit_id", id), logger.Any("error", err))
		httpx.WriteError(w, http.StatusBadRequest, httpx.ErrCodeValidation, "invalid request body", nil)
		return
	}

	f := &domain.Fruit{
		ID:              id,
		Name:            req.Name,
		Price:           req.Price,
		QuantityInStock: req.QuantityInStock,
		UpdatedAt:       time.Now().UTC(),
	}

	logger.Debug(ctx, "updating_fruit", logger.String("fruit_id", id), logger.String("name", f.Name))

	if err := h.service.Update(ctx, f); err != nil {
		if errors.Is(err, postgresrepo.ErrNotFound) {
			logger.Debug(ctx, "fruit_not_found_for_update", logger.String("fruit_id", id))
			httpx.WriteError(w, http.StatusNotFound, httpx.ErrCodeNotFound, "fruit not found", nil)
			return
		}
		// Check if it's a validation error from domain.Fruit.Validate()
		if isValidationError(err) {
			logger.Debug(ctx, "fruit_validation_failed", logger.String("fruit_id", id), logger.Any("error", err))
			httpx.WriteError(w, http.StatusBadRequest, httpx.ErrCodeValidation, err.Error(), nil)
			return
		}
		// Otherwise, it's an infrastructure error
		logger.Error(ctx, "fruit_update_failed", logger.String("fruit_id", id), logger.Any("error", err))
		httpx.WriteError(w, http.StatusInternalServerError, httpx.ErrCodeInternalServer, "internal server error", nil)
		return
	}

	logger.Info(ctx, "fruit_updated", logger.String("fruit_id", id), logger.String("name", f.Name))

	w.WriteHeader(http.StatusNoContent)
}

// DELETE /fruits/{id} (admin)
func (h *FruitHandler) Delete(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()

	logger.Debug(ctx, "deleting_fruit", logger.String("fruit_id", id))

	if err := h.service.Delete(ctx, id); err != nil {
		if errors.Is(err, postgresrepo.ErrNotFound) {
			logger.Debug(ctx, "fruit_not_found_for_delete", logger.String("fruit_id", id))
			httpx.WriteError(w, http.StatusNotFound, httpx.ErrCodeNotFound, "fruit not found", nil)
			return
		}
		logger.Error(ctx, "fruit_delete_failed", logger.String("fruit_id", id), logger.Any("error", err))
		httpx.WriteError(w, http.StatusInternalServerError, httpx.ErrCodeInternalServer, "internal server error", nil)
		return
	}

	logger.Info(ctx, "fruit_deleted", logger.String("fruit_id", id))

	w.WriteHeader(http.StatusNoContent)
}

// isValidationError checks if an error is from domain validation (fruit name, price, quantity)
// These errors are caused by invalid input data, not infrastructure issues
func isValidationError(err error) bool {
	if err == nil {
		return false
	}
	// Validation errors from domain.Fruit.Validate():
	// - "fruit name is required"
	// - "fruit price must be greater than 0"
	// - "fruit quantity cannot be negative"
	errMsg := err.Error()
	return errMsg == "fruit name is required" ||
		errMsg == "fruit price must be greater than 0" ||
		errMsg == "fruit quantity cannot be negative"
}
