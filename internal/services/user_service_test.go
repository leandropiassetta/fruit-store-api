package services

import (
	"context"
	"errors"
	"testing"

	"fruit-store-api/internal/adapters/security"
	"fruit-store-api/internal/domain"
)

type mockUserWriter struct {
	shouldFail     bool
	shouldFailList bool
	users          map[string]*domain.User
}

func (m *mockUserWriter) Create(ctx context.Context, u *domain.User) error {
	if m.shouldFail {
		return errors.New("write failed")
	}
	if u.Username == "existing" {
		return ErrUserAlreadyExists
	}
	m.users[u.Username] = u
	return nil
}

func (m *mockUserWriter) List(ctx context.Context) ([]domain.User, error) {
	if m.shouldFailList {
		return nil, errors.New("list failed")
	}
	result := make([]domain.User, 0, len(m.users))
	for _, u := range m.users {
		result = append(result, *u)
	}
	return result, nil
}

type mockPublisher struct {
	shouldFail bool
}

func (m *mockPublisher) PublishUserCreated(ctx context.Context, userID, username, role string) error {
	if m.shouldFail {
		return errors.New("publish failed")
	}
	return nil
}

func TestUserService_Create_Success(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User)}
	hasher := security.NewBcryptHasher()
	publisher := &mockPublisher{}

	svc := NewUserService(
		WithUserWriter(writer),
		WithHasher(hasher),
		WithPublisher(publisher),
	)

	user, err := svc.Create(context.Background(), "testuser", "password123", domain.RoleUser)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if user == nil {
		t.Fatalf("expected user to be created")
	}

	if user.Username != "testuser" {
		t.Fatalf("expected username testuser, got %s", user.Username)
	}

	if user.Role != domain.RoleUser {
		t.Fatalf("expected role user, got %s", user.Role)
	}
}

func TestUserService_Create_InvalidUsername(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User)}
	hasher := security.NewBcryptHasher()
	publisher := &mockPublisher{}

	svc := NewUserService(
		WithUserWriter(writer),
		WithHasher(hasher),
		WithPublisher(publisher),
	)

	_, err := svc.Create(context.Background(), "", "password123", domain.RoleUser)
	if err == nil || !errors.Is(err, ErrInvalidUsername) {
		t.Fatalf("expected ErrInvalidUsername, got %v", err)
	}
}

func TestUserService_Create_InvalidPassword(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User)}
	hasher := security.NewBcryptHasher()
	publisher := &mockPublisher{}

	svc := NewUserService(
		WithUserWriter(writer),
		WithHasher(hasher),
		WithPublisher(publisher),
	)

	_, err := svc.Create(context.Background(), "testuser", "", domain.RoleUser)
	if err == nil || !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("expected ErrInvalidPassword, got %v", err)
	}
}

func TestUserService_Create_InvalidRole(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User)}
	hasher := security.NewBcryptHasher()
	publisher := &mockPublisher{}

	svc := NewUserService(
		WithUserWriter(writer),
		WithHasher(hasher),
		WithPublisher(publisher),
	)

	_, err := svc.Create(context.Background(), "testuser", "password123", "invalid_role")
	if err == nil || !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}
}

func TestUserService_Create_UserAlreadyExists(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User)}
	hasher := security.NewBcryptHasher()
	publisher := &mockPublisher{}

	svc := NewUserService(
		WithUserWriter(writer),
		WithHasher(hasher),
		WithPublisher(publisher),
	)

	_, err := svc.Create(context.Background(), "existing", "password123", domain.RoleUser)
	if err == nil || !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}
}

func TestUserService_Create_NotConfigured(t *testing.T) {
	svc := NewUserService()

	_, err := svc.Create(context.Background(), "testuser", "password123", domain.RoleUser)
	if err == nil {
		t.Fatalf("expected error for unconfigured service")
	}
}

func TestUserService_Create_NilWriter(t *testing.T) {
	hasher := security.NewBcryptHasher()
	publisher := &mockPublisher{}

	svc := NewUserService(
		WithHasher(hasher),
		WithPublisher(publisher),
	)

	_, err := svc.Create(context.Background(), "testuser", "password123", domain.RoleUser)
	if err == nil {
		t.Fatalf("expected error when writer is nil")
	}
}

func TestUserService_Create_NilHasher(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User)}
	publisher := &mockPublisher{}

	svc := NewUserService(
		WithUserWriter(writer),
		WithPublisher(publisher),
	)

	_, err := svc.Create(context.Background(), "testuser", "password123", domain.RoleUser)
	if err == nil {
		t.Fatalf("expected error when hasher is nil")
	}
}

func TestUserService_Create_NilPublisher(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User)}
	hasher := security.NewBcryptHasher()

	svc := NewUserService(
		WithUserWriter(writer),
		WithHasher(hasher),
	)

	_, err := svc.Create(context.Background(), "testuser", "password123", domain.RoleUser)
	if err == nil {
		t.Fatalf("expected error when publisher is nil")
	}
}

func TestUserService_Create_AdminRole(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User)}
	hasher := security.NewBcryptHasher()
	publisher := &mockPublisher{}

	svc := NewUserService(
		WithUserWriter(writer),
		WithHasher(hasher),
		WithPublisher(publisher),
	)

	user, err := svc.Create(context.Background(), "adminuser", "password123", domain.RoleAdmin)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if user.Role != domain.RoleAdmin {
		t.Fatalf("expected role admin, got %s", user.Role)
	}
}

func TestUserService_Create_WriteError(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User), shouldFail: true}
	hasher := security.NewBcryptHasher()
	publisher := &mockPublisher{}

	svc := NewUserService(
		WithUserWriter(writer),
		WithHasher(hasher),
		WithPublisher(publisher),
	)

	_, err := svc.Create(context.Background(), "testuser", "password123", domain.RoleUser)
	if err == nil {
		t.Fatalf("expected write error")
	}
}

func TestUserService_List_Success(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User)}
	hasher := security.NewBcryptHasher()
	publisher := &mockPublisher{}

	writer.users["user1"] = &domain.User{
		ID:       "1",
		Username: "user1",
		Role:     domain.RoleUser,
	}
	writer.users["user2"] = &domain.User{
		ID:       "2",
		Username: "user2",
		Role:     domain.RoleAdmin,
	}

	svc := NewUserService(
		WithUserWriter(writer),
		WithHasher(hasher),
		WithPublisher(publisher),
	)

	users, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
}

func TestUserService_List_Empty(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User)}
	hasher := security.NewBcryptHasher()
	publisher := &mockPublisher{}

	svc := NewUserService(
		WithUserWriter(writer),
		WithHasher(hasher),
		WithPublisher(publisher),
	)

	users, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(users) != 0 {
		t.Fatalf("expected 0 users, got %d", len(users))
	}
}

func TestUserService_List_NotConfigured(t *testing.T) {
	svc := NewUserService()

	_, err := svc.List(context.Background())
	if err == nil {
		t.Fatalf("expected error for unconfigured service")
	}
}

func TestUserService_List_Error(t *testing.T) {
	writer := &mockUserWriter{users: make(map[string]*domain.User), shouldFailList: true}
	hasher := security.NewBcryptHasher()
	publisher := &mockPublisher{}

	svc := NewUserService(
		WithUserWriter(writer),
		WithHasher(hasher),
		WithPublisher(publisher),
	)

	_, err := svc.List(context.Background())
	if err == nil {
		t.Fatalf("expected list error")
	}
}
