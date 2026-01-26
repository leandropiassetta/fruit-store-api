package services

import (
	"context"
	"errors"

	"fruit-store-api/internal/logger"
	"fruit-store-api/internal/ports"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type AuthService struct {
	users  ports.UserRepository
	hasher ports.PasswordHasher
	tokens ports.TokenProvider
}

type AuthServiceOpt func(*AuthService)

func WithUserRepo(r ports.UserRepository) AuthServiceOpt {
	return func(s *AuthService) { s.users = r }
}
func WithPasswordHasher(h ports.PasswordHasher) AuthServiceOpt {
	return func(s *AuthService) { s.hasher = h }
}
func WithTokenProvider(t ports.TokenProvider) AuthServiceOpt {
	return func(s *AuthService) { s.tokens = t }
}

func NewAuthService(opts ...AuthServiceOpt) *AuthService {
	s := &AuthService{}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *AuthService) Login(ctx context.Context, username, password string) (token string, expiresIn int64, err error) {
	if s.users == nil || s.hasher == nil || s.tokens == nil {
		logger.Error(ctx, "auth_service_not_configured")
		return "", 0, errors.New("auth service not configured")
	}

	logger.Debug(ctx, "auth_service.login_started", logger.String("username", username))

	u, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		logger.Debug(ctx, "auth_service.user_not_found", logger.String("username", username), logger.Any("error", err))
		return "", 0, ErrInvalidCredentials
	}

	if !s.hasher.Compare(u.PasswordHash, password) {
		logger.Info(ctx, "auth_service.invalid_password", logger.String("username", username))
		return "", 0, ErrInvalidCredentials
	}

	tok, exp, err := s.tokens.Generate(u)
	if err != nil {
		logger.Error(ctx, "auth_service.token_generation_failed", logger.String("username", username), logger.Any("error", err))
		return "", 0, err
	}

	logger.Info(ctx, "auth_service.token_generated", logger.String("username", username), logger.Int64("expires_in", exp))
	return tok, exp, nil
}
