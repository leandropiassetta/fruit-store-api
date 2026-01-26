package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fruit-store-api/internal/adapters/repositories/postgres"
	"fruit-store-api/internal/api/http/handlers/dto"
	"fruit-store-api/internal/domain"
	"fruit-store-api/internal/services"
)

// Mock implementations

type mockUserRepository struct {
	user     *domain.User
	users    []domain.User
	err      error
	notFound bool
}

func (m *mockUserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.notFound {
		return nil, errors.New("not found")
	}
	return m.user, nil
}

func (m *mockUserRepository) List(ctx context.Context) ([]domain.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.users, nil
}

func (m *mockUserRepository) Create(ctx context.Context, u *domain.User) error {
	if m.err != nil {
		return m.err
	}
	return nil
}

type mockPasswordHasher struct {
	err        error
	shouldFail bool
}

func (m *mockPasswordHasher) Hash(password string) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	return "hashed_" + password, nil
}

func (m *mockPasswordHasher) Compare(hash string, password string) bool {
	if m.shouldFail {
		return false
	}
	return true
}

type mockTokenProvider struct {
	token string
	ttl   int64
	err   error
}

func (m *mockTokenProvider) Generate(u *domain.User) (string, int64, error) {
	if m.err != nil {
		return "", 0, m.err
	}
	return m.token, m.ttl, nil
}

type mockFruitRepo struct {
	fruit    *domain.Fruit
	fruits   []domain.Fruit
	err      error
	notFound bool
	writeErr error
}

func (m *mockFruitRepo) Create(ctx context.Context, f *domain.Fruit) error {
	if m.writeErr != nil {
		return m.writeErr
	}
	if m.err != nil {
		return m.err
	}
	return nil
}

func (m *mockFruitRepo) GetByID(ctx context.Context, id string) (*domain.Fruit, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.notFound {
		return nil, postgres.ErrNotFound
	}
	return m.fruit, nil
}

func (m *mockFruitRepo) List(ctx context.Context) ([]domain.Fruit, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.fruits, nil
}

func (m *mockFruitRepo) Update(ctx context.Context, f *domain.Fruit) error {
	if m.err != nil {
		return m.err
	}
	return nil
}

func (m *mockFruitRepo) Delete(ctx context.Context, id string) error {
	if m.err != nil {
		return m.err
	}
	return nil
}

type mockUserWriter struct {
	err       error
	mockUsers []domain.User
}

func (m *mockUserWriter) Create(ctx context.Context, u *domain.User) error {
	if m.err != nil {
		return m.err
	}
	return nil
}

func (m *mockUserWriter) List(ctx context.Context) ([]domain.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.mockUsers, nil
}

type mockPublisher struct {
	err error
}

func (m *mockPublisher) PublishUserCreated(ctx context.Context, id string, username string, role string) error {
	if m.err != nil {
		return m.err
	}
	return nil
}

// AuthHandler tests

func TestAuthHandler_Login_Success(t *testing.T) {
	mockRepo := &mockUserRepository{
		user: &domain.User{
			ID:           "1",
			Username:     "admin",
			PasswordHash: "hashed_password",
			Role:         domain.RoleAdmin,
		},
	}
	mockHasher := &mockPasswordHasher{}
	mockProvider := &mockTokenProvider{token: "valid_token", ttl: 3600}

	authService := services.NewAuthService(
		services.WithUserRepo(mockRepo),
		services.WithPasswordHasher(mockHasher),
		services.WithTokenProvider(mockProvider),
	)
	handler := NewAuthHandler(authService)

	body := dto.LoginRequest{
		Username: "admin",
		Password: "password",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var respWrapper struct {
		Data dto.LoginResponse `json:"data"`
	}
	json.NewDecoder(w.Body).Decode(&respWrapper)

	if respWrapper.Data.AccessToken != "valid_token" {
		t.Fatalf("expected token 'valid_token', got %s", respWrapper.Data.AccessToken)
	}
}

func TestAuthHandler_Login_InvalidMethod(t *testing.T) {
	authService := services.NewAuthService()
	handler := NewAuthHandler(authService)

	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", w.Code)
	}
}

func TestAuthHandler_Login_InvalidJSON(t *testing.T) {
	authService := services.NewAuthService()
	handler := NewAuthHandler(authService)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestAuthHandler_Login_MissingUsername(t *testing.T) {
	authService := services.NewAuthService()
	handler := NewAuthHandler(authService)

	body := dto.LoginRequest{
		Username: "",
		Password: "password",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestAuthHandler_Login_MissingPassword(t *testing.T) {
	authService := services.NewAuthService()
	handler := NewAuthHandler(authService)

	body := dto.LoginRequest{
		Username: "admin",
		Password: "",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	mockRepo := &mockUserRepository{
		user: &domain.User{
			ID:           "1",
			Username:     "admin",
			PasswordHash: "hashed_password",
			Role:         domain.RoleAdmin,
		},
	}
	mockHasher := &mockPasswordHasher{shouldFail: true}
	mockProvider := &mockTokenProvider{token: "valid_token", ttl: 3600}

	authService := services.NewAuthService(
		services.WithUserRepo(mockRepo),
		services.WithPasswordHasher(mockHasher),
		services.WithTokenProvider(mockProvider),
	)
	handler := NewAuthHandler(authService)

	body := dto.LoginRequest{
		Username: "admin",
		Password: "wrongpass",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestAuthHandler_Login_ServiceError(t *testing.T) {
	mockRepo := &mockUserRepository{err: errors.New("db error")}

	authService := services.NewAuthService(
		services.WithUserRepo(mockRepo),
	)
	handler := NewAuthHandler(authService)

	body := dto.LoginRequest{
		Username: "admin",
		Password: "password",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}

// FruitHandler tests

func TestFruitHandler_Create_Success(t *testing.T) {
	mockRepo := &mockFruitRepo{}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	body := dto.CreateFruitRequest{
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/fruits", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", w.Code)
	}
}

func TestFruitHandler_Create_InvalidBody(t *testing.T) {
	mockRepo := &mockFruitRepo{}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	req := httptest.NewRequest(http.MethodPost, "/fruits", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestFruitHandler_Create_ValidationError(t *testing.T) {
	mockRepo := &mockFruitRepo{}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	body := dto.CreateFruitRequest{
		Name:            "",
		Price:           1.5,
		QuantityInStock: 100,
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/fruits", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestFruitHandler_Create_ServiceError(t *testing.T) {
	mockRepo := &mockFruitRepo{err: errors.New("create failed")}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	body := dto.CreateFruitRequest{
		Name:            "Apple",
		Price:           1.5,
		QuantityInStock: 100,
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/fruits", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	// Infrastructure errors (like DB errors) should return 500, not 400
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}

func TestFruitHandler_List_Success(t *testing.T) {
	fruits := []domain.Fruit{
		{ID: "1", Name: "Apple", Price: 1.5, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: "2", Name: "Banana", Price: 0.8, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}
	mockRepo := &mockFruitRepo{fruits: fruits}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	req := httptest.NewRequest(http.MethodGet, "/fruits", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var respWrapper map[string]interface{}
	json.NewDecoder(w.Body).Decode(&respWrapper)

	data := respWrapper["data"].([]interface{})
	if len(data) != 2 {
		t.Fatalf("expected 2 fruits, got %d", len(data))
	}
}

func TestFruitHandler_List_Empty(t *testing.T) {
	mockRepo := &mockFruitRepo{fruits: []domain.Fruit{}}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	req := httptest.NewRequest(http.MethodGet, "/fruits", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestFruitHandler_List_Error(t *testing.T) {
	mockRepo := &mockFruitRepo{err: errors.New("list failed")}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	req := httptest.NewRequest(http.MethodGet, "/fruits", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}

func TestFruitHandler_GetByID_Success(t *testing.T) {
	fruit := &domain.Fruit{
		ID:    "1",
		Name:  "Apple",
		Price: 1.5,
	}
	mockRepo := &mockFruitRepo{fruit: fruit}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	req := httptest.NewRequest(http.MethodGet, "/fruits/1", nil)
	w := httptest.NewRecorder()

	handler.GetByID(w, req, "1")

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestFruitHandler_GetByID_NotFound(t *testing.T) {
	mockRepo := &mockFruitRepo{notFound: true}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	req := httptest.NewRequest(http.MethodGet, "/fruits/999", nil)
	w := httptest.NewRecorder()

	handler.GetByID(w, req, "999")

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}
}

func TestFruitHandler_Update_Success(t *testing.T) {
	mockRepo := &mockFruitRepo{}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	body := dto.UpdateFruitRequest{
		Name:            "Apple Updated",
		Price:           2.0,
		QuantityInStock: 50,
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPut, "/fruits/1", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Update(w, req, "1")

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", w.Code)
	}
}

func TestFruitHandler_Update_ValidationError(t *testing.T) {
	mockRepo := &mockFruitRepo{}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	body := dto.UpdateFruitRequest{
		Name:            "",
		Price:           2.0,
		QuantityInStock: 50,
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPut, "/fruits/1", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Update(w, req, "1")

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestFruitHandler_Delete_Success(t *testing.T) {
	mockRepo := &mockFruitRepo{}
	fruitService := services.NewFruitService(services.WithFruitRepo(mockRepo))
	handler := NewFruitHandler(fruitService)

	req := httptest.NewRequest(http.MethodDelete, "/fruits/1", nil)
	w := httptest.NewRecorder()

	handler.Delete(w, req, "1")

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", w.Code)
	}
}

// UsersHandler tests

func TestUsersHandler_Create_Success(t *testing.T) {
	mockWriter := &mockUserWriter{}
	mockHasher := &mockPasswordHasher{}
	mockPublisher := &mockPublisher{}

	userService := services.NewUserService(
		services.WithUserWriter(mockWriter),
		services.WithHasher(mockHasher),
		services.WithPublisher(mockPublisher),
	)
	handler := NewUsersHandler(userService)

	body := dto.CreateUserRequest{
		Username: "testuser",
		Password: "password123",
		Role:     "user",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", w.Code)
	}
}

func TestUsersHandler_Create_InvalidJSON(t *testing.T) {
	userService := services.NewUserService()
	handler := NewUsersHandler(userService)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader([]byte("invalid")))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestUsersHandler_Create_ValidationError(t *testing.T) {
	mockWriter := &mockUserWriter{}
	mockHasher := &mockPasswordHasher{}
	mockPublisher := &mockPublisher{}

	userService := services.NewUserService(
		services.WithUserWriter(mockWriter),
		services.WithHasher(mockHasher),
		services.WithPublisher(mockPublisher),
	)
	handler := NewUsersHandler(userService)

	body := dto.CreateUserRequest{
		Username: "",
		Password: "password123",
		Role:     "user",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestUsersHandler_Create_Conflict(t *testing.T) {
	mockWriter := &mockUserWriter{err: services.ErrUserAlreadyExists}
	mockHasher := &mockPasswordHasher{}
	mockPublisher := &mockPublisher{}

	userService := services.NewUserService(
		services.WithUserWriter(mockWriter),
		services.WithHasher(mockHasher),
		services.WithPublisher(mockPublisher),
	)
	handler := NewUsersHandler(userService)

	body := dto.CreateUserRequest{
		Username: "existing",
		Password: "password123",
		Role:     "user",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", w.Code)
	}
}

func TestUsersHandler_Create_ServerError(t *testing.T) {
	mockWriter := &mockUserWriter{err: errors.New("db error")}
	mockHasher := &mockPasswordHasher{}
	mockPublisher := &mockPublisher{}

	userService := services.NewUserService(
		services.WithUserWriter(mockWriter),
		services.WithHasher(mockHasher),
		services.WithPublisher(mockPublisher),
	)
	handler := NewUsersHandler(userService)

	body := dto.CreateUserRequest{
		Username: "testuser",
		Password: "password123",
		Role:     "user",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}

func TestUsersHandler_List_Success(t *testing.T) {
	users := []domain.User{
		{ID: "1", Username: "user1", Role: domain.RoleUser},
		{ID: "2", Username: "admin1", Role: domain.RoleAdmin},
	}
	mockWriter := &mockUserWriter{}
	mockWriter.mockUsers = users

	userService := services.NewUserService(services.WithUserWriter(mockWriter))
	handler := NewUsersHandler(userService)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var respWrapper map[string]interface{}
	json.NewDecoder(w.Body).Decode(&respWrapper)

	data := respWrapper["data"].([]interface{})
	if len(data) != 2 {
		t.Fatalf("expected 2 users, got %d", len(data))
	}
}

func TestUsersHandler_List_Empty(t *testing.T) {
	mockWriter := &mockUserWriter{mockUsers: []domain.User{}}

	userService := services.NewUserService(services.WithUserWriter(mockWriter))
	handler := NewUsersHandler(userService)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestUsersHandler_List_Error(t *testing.T) {
	mockWriter := &mockUserWriter{err: errors.New("db error")}

	userService := services.NewUserService(services.WithUserWriter(mockWriter))
	handler := NewUsersHandler(userService)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}
