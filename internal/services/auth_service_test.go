package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"fruit-store-api/internal/adapters/auth"
	"fruit-store-api/internal/adapters/repositories/memory"
	"fruit-store-api/internal/adapters/security"
	"fruit-store-api/internal/domain"
	"fruit-store-api/internal/services"

	"golang.org/x/crypto/bcrypt"
)

func TestAuthService_Login_Success(t *testing.T) {
	repo := memory.NewUserRepo()
	hasher := security.NewBcryptHasher()
	jwtp := auth.NewJWTProvider("secret", time.Hour)

	hashBytes, err := bcrypt.GenerateFromPassword([]byte("123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("bcrypt hash: %v", err)
	}

	err = repo.Create(context.Background(), &domain.User{
		ID:           "1",
		Username:     "admin",
		PasswordHash: string(hashBytes),
		Role:         domain.RoleAdmin,
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	svc := services.NewAuthService(
		services.WithUserRepo(repo),
		services.WithPasswordHasher(hasher),
		services.WithTokenProvider(jwtp),
	)

	token, exp, err := svc.Login(context.Background(), "admin", "123")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if token == "" {
		t.Fatalf("expected token, got empty")
	}
	if exp != 3600 {
		t.Fatalf("expected exp=3600, got %d", exp)
	}
}

func TestAuthService_Login_InvalidCredentials(t *testing.T) {
	repo := memory.NewUserRepo()
	hasher := security.NewBcryptHasher()
	jwtp := auth.NewJWTProvider("secret", time.Hour)

	hashBytes, _ := bcrypt.GenerateFromPassword([]byte("123"), bcrypt.DefaultCost)
	repo.Create(context.Background(), &domain.User{
		ID:           "1",
		Username:     "admin",
		PasswordHash: string(hashBytes),
		Role:         domain.RoleAdmin,
	})

	svc := services.NewAuthService(
		services.WithUserRepo(repo),
		services.WithPasswordHasher(hasher),
		services.WithTokenProvider(jwtp),
	)

	// wrong password
	_, _, err := svc.Login(context.Background(), "admin", "wrongpass")
	if err == nil || !errors.Is(err, services.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	repo := memory.NewUserRepo()
	hasher := security.NewBcryptHasher()
	jwtp := auth.NewJWTProvider("secret", time.Hour)

	svc := services.NewAuthService(
		services.WithUserRepo(repo),
		services.WithPasswordHasher(hasher),
		services.WithTokenProvider(jwtp),
	)

	_, _, err := svc.Login(context.Background(), "nonexistent", "123")
	if err == nil || !errors.Is(err, services.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Login_NotConfigured(t *testing.T) {
	svc := services.NewAuthService()

	_, _, err := svc.Login(context.Background(), "admin", "123")
	if err == nil {
		t.Fatalf("expected error for unconfigured service")
	}
}

func TestAuthService_Login_NilUserRepo(t *testing.T) {
	hasher := security.NewBcryptHasher()
	jwtp := auth.NewJWTProvider("secret", time.Hour)

	svc := services.NewAuthService(
		services.WithPasswordHasher(hasher),
		services.WithTokenProvider(jwtp),
	)

	_, _, err := svc.Login(context.Background(), "admin", "123")
	if err == nil {
		t.Fatalf("expected error when user repo is nil")
	}
}

func TestAuthService_Login_NilHasher(t *testing.T) {
	repo := memory.NewUserRepo()
	jwtp := auth.NewJWTProvider("secret", time.Hour)

	hashBytes, _ := bcrypt.GenerateFromPassword([]byte("123"), bcrypt.DefaultCost)
	repo.Create(context.Background(), &domain.User{
		ID:           "1",
		Username:     "admin",
		PasswordHash: string(hashBytes),
		Role:         domain.RoleAdmin,
	})

	svc := services.NewAuthService(
		services.WithUserRepo(repo),
		services.WithTokenProvider(jwtp),
	)

	_, _, err := svc.Login(context.Background(), "admin", "123")
	if err == nil {
		t.Fatalf("expected error when hasher is nil")
	}
}

func TestAuthService_Login_NilTokenProvider(t *testing.T) {
	repo := memory.NewUserRepo()
	hasher := security.NewBcryptHasher()

	hashBytes, _ := bcrypt.GenerateFromPassword([]byte("123"), bcrypt.DefaultCost)
	repo.Create(context.Background(), &domain.User{
		ID:           "1",
		Username:     "admin",
		PasswordHash: string(hashBytes),
		Role:         domain.RoleAdmin,
	})

	svc := services.NewAuthService(
		services.WithUserRepo(repo),
		services.WithPasswordHasher(hasher),
	)

	_, _, err := svc.Login(context.Background(), "admin", "123")
	if err == nil {
		t.Fatalf("expected error when token provider is nil")
	}
}

func TestAuthService_Login_TokenGenerationError(t *testing.T) {
	repo := memory.NewUserRepo()
	hasher := security.NewBcryptHasher()
	badTokenProvider := &mockTokenProvider{shouldFail: true}

	hashBytes, _ := bcrypt.GenerateFromPassword([]byte("123"), bcrypt.DefaultCost)
	repo.Create(context.Background(), &domain.User{
		ID:           "1",
		Username:     "admin",
		PasswordHash: string(hashBytes),
		Role:         domain.RoleAdmin,
	})

	svc := services.NewAuthService(
		services.WithUserRepo(repo),
		services.WithPasswordHasher(hasher),
		services.WithTokenProvider(badTokenProvider),
	)

	_, _, err := svc.Login(context.Background(), "admin", "123")
	if err == nil {
		t.Fatalf("expected token generation error")
	}
}

// Mock implementations for testing
type mockTokenProvider struct {
	shouldFail bool
}

func (m *mockTokenProvider) Generate(u *domain.User) (string, int64, error) {
	if m.shouldFail {
		return "", 0, errors.New("token generation failed")
	}
	return "token", 3600, nil
}
