package services

import (
	"context"
	"errors"
	"time"

	"fruit-store-api/internal/domain"
	"fruit-store-api/internal/logger"
	"fruit-store-api/internal/ports"

	"github.com/google/uuid"
)

var (
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrInvalidRole       = errors.New("invalid role")
	ErrInvalidUsername   = errors.New("invalid username")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrHashingFailed     = errors.New("password hashing failed")
)

type UserService struct {
	writer    ports.UserWriterRepository
	hasher    ports.PasswordHasher
	publisher ports.EventPublisher
}

type UserServiceOpt func(*UserService)

func WithUserWriter(w ports.UserWriterRepository) UserServiceOpt {
	return func(s *UserService) { s.writer = w }
}
func WithHasher(h ports.PasswordHasher) UserServiceOpt {
	return func(s *UserService) { s.hasher = h }
}
func WithPublisher(p ports.EventPublisher) UserServiceOpt {
	return func(s *UserService) { s.publisher = p }
}

func NewUserService(opts ...UserServiceOpt) *UserService {
	s := &UserService{}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *UserService) Create(ctx context.Context, username, password string, role domain.Role) (*domain.User, error) {
	if s.writer == nil || s.hasher == nil || s.publisher == nil {
		logger.Error(ctx, "user_service_not_configured")
		return nil, errors.New("user service not configured")
	}

	logger.Debug(ctx, "user_service.create_started", logger.String("username", username), logger.String("role", string(role)))

	if username == "" {
		logger.Debug(ctx, "user_service.invalid_username_empty")
		return nil, ErrInvalidUsername
	}
	if password == "" {
		logger.Debug(ctx, "user_service.invalid_password_empty")
		return nil, ErrInvalidPassword
	}
	if !role.IsValid() {
		logger.Debug(ctx, "user_service.invalid_role", logger.String("role", string(role)))
		return nil, ErrInvalidRole
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		logger.Error(ctx, "user_service.password_hash_failed", logger.String("username", username), logger.Any("error", err))
		return nil, ErrHashingFailed
	}

	now := time.Now()
	u := &domain.User{
		ID:           uuid.NewString(),
		Username:     username,
		PasswordHash: hash,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	logger.Debug(ctx, "user_service.persisting_user", logger.String("user_id", u.ID), logger.String("username", u.Username))

	if err := s.writer.Create(ctx, u); err != nil {
		if errors.Is(err, ErrUserAlreadyExists) {
			logger.Warn(ctx, "user_service.user_already_exists", logger.String("username", username))
			return nil, ErrUserAlreadyExists
		}
		logger.Error(ctx, "user_service.persist_failed", logger.String("user_id", u.ID), logger.Any("error", err))
		return nil, err
	}

	logger.Debug(ctx, "user_service.publishing_event", logger.String("user_id", u.ID), logger.String("username", u.Username))

	if err := s.publisher.PublishUserCreated(ctx, u.ID, u.Username, string(u.Role)); err != nil {
		logger.Error(ctx, "user_service.publish_failed", logger.String("user_id", u.ID), logger.Any("error", err))
		// Log the error but don't fail - the user was created successfully
	}

	logger.Info(ctx, "user_service.user_created", logger.String("user_id", u.ID), logger.String("username", u.Username), logger.String("role", string(u.Role)))

	return u, nil
}

func (s *UserService) List(ctx context.Context) ([]domain.User, error) {
	if s.writer == nil {
		logger.Error(ctx, "user_service_not_configured")
		return nil, errors.New("user service not configured")
	}

	logger.Debug(ctx, "user_service.list_started")

	users, err := s.writer.List(ctx)
	if err != nil {
		logger.Error(ctx, "user_service.list_failed", logger.Any("error", err))
		return nil, err
	}

	logger.Debug(ctx, "user_service.list_completed", logger.Int("total", len(users)))
	return users, nil
}
